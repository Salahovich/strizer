package engine

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/leads"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/scan"
)

// Leads are what looks odd on a drive, and somebody should think about.
func (e *Engine) Leads(volume string) ([]leads.Lead, error) {
	r, err := e.result(volume)
	if err != nil {
		return nil, err
	}
	programs := e.Programs()
	e.mu.Lock()
	defer e.mu.Unlock()
	return leads.Look(leads.Input{
		Tree: r.tree, Kind: r.kind, Places: e.places, Programs: programs, Now: time.Now(),
		Known: func(id scan.ID) bool { return r.owner[id] != nil },
	}), nil
}

// Describe is what the lists say about some files, by their number.
func (e *Engine) Describe(volume string, files []scan.ID) ([]model.File, error) {
	r, err := e.result(volume)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	list := []model.File{}
	for _, id := range r.there(files) {
		list = append(list, e.describe(r, r.tree.Info(id)))
	}
	return list, nil
}

// Close is everything that names, sizes and dates tell about one file or folder.
type Close struct {
	model.File
	// Finding is the title of the one that it belongs to.
	Finding string
	// Is says what kind of project it is, and In the one around it.
	Is, In string
	// Endings are what takes the most in it.
	Endings []Ending
	// Beside are things next to it with a similar name.
	Beside []model.File
	// Months is how much of it was last changed within a month, half a year, two years, and before.
	Ages [4]int64
	// Biggest are the biggest files in it, at any depth.
	Biggest []model.File
	// Program is an installed one that seems to belong to it.
	Program bool
}

// Ending is how much files of one kind take together.
type Ending struct {
	Name  string
	Size  int64
	Files int
}

const mostClose = 6

// LookClosely tells about one path what a list has no room for.
func (e *Engine) LookClosely(path string) (Close, error) {
	volume, at, err := e.At(path)
	if err != nil {
		return Close{}, err
	}
	r, err := e.result(volume)
	if err != nil {
		return Close{}, err
	}
	id, info := scan.ID(at), r.tree.Info(scan.ID(at))
	c := Close{Is: r.project(id), Program: leads.Installed(info.Name, e.Programs())}
	for up := r.tree.Parent(id); up > 0 && c.In == ""; up = r.tree.Parent(up) {
		if kind := r.project(up); kind != "" {
			c.In = r.tree.Path(up) + ", " + kind
		}
	}
	endings, biggest, now := map[string]Ending{}, []scan.Info{}, time.Now()
	count := func(file scan.Info) {
		name := cmp.Or(strings.ToLower(filepath.Ext(file.Name)), "no ending")
		endings[name] = Ending{name, endings[name].Size + file.Alloc, endings[name].Files + 1}
		c.Ages[age(now.Sub(file.Changed))] += file.Alloc
		biggest = append(biggest, file)
		if len(biggest) > 400 {
			biggest = largest(biggest, mostClose)
		}
	}
	if info.IsDir() {
		r.tree.Walk(id, func(one scan.Info) bool {
			if !one.IsDir() {
				count(one)
			}
			return true
		})
	} else {
		count(info)
	}
	for _, one := range endings {
		c.Endings = append(c.Endings, one)
	}
	slices.SortFunc(c.Endings, func(a, b Ending) int { return cmp.Compare(b.Size, a.Size) })
	c.Endings = c.Endings[:min(len(c.Endings), mostClose)]
	beside := []scan.Info{}
	if stem := leads.Stem(info.Name, info.IsDir()); stem != "" && id > 0 {
		for _, other := range r.tree.Children(r.tree.Parent(id)) {
			// An archive and the folder that came out of it belong together, too.
			mine, theirs := strings.TrimSuffix(stem, filepath.Ext(stem)), leads.Stem(other.Name, other.IsDir())
			if other.ID != id && strings.TrimSuffix(theirs, filepath.Ext(theirs)) == mine {
				beside = append(beside, other)
			}
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	c.File = e.describe(r, info)
	if f := r.owned(id); f != nil {
		c.Finding = f.Title
	}
	for _, other := range largest(beside, mostClose) {
		c.Beside = append(c.Beside, e.describe(r, other))
	}
	if info.IsDir() {
		for _, file := range largest(biggest, mostClose) {
			c.Biggest = append(c.Biggest, e.describe(r, file))
		}
	}
	return c, nil
}

func largest(list []scan.Info, most int) []scan.Info {
	list = biggest(list)
	return list[:min(len(list), most)]
}

func age(since time.Duration) int {
	const day = 24 * time.Hour
	switch {
	case since < 30*day:
		return 0
	case since < 182*day:
		return 1
	case since < 730*day:
		return 2
	}
	return 3
}

func (r *result) project(id scan.ID) string {
	kind := ""
	for _, child := range r.tree.Children(id) {
		// Everything can be a repository, so what else it is says more.
		if is := leads.Marker(child.Name); is != "" && (kind == "" || strings.Contains(kind, "Git")) {
			kind = is
		}
	}
	return kind
}

// Cover says how much of the files on a drive somebody has an opinion about
// who has opened some folders, and what are the biggest ones left. What a rule
// or a recommendation is about counts, and so does what is too small to matter.
func (e *Engine) Cover(volume string, opened map[int32]bool) (part float64, left []model.File, err error) {
	r, err := e.result(volume)
	if err != nil {
		return 0, nil, err
	}
	top := r.tree.Info(0)
	little := max(100<<20, top.Alloc/500)
	e.mu.Lock()
	defer e.mu.Unlock()
	judged := map[scan.ID]bool{}
	for _, o := range r.opinions {
		for _, id := range o.files {
			judged[id] = true
		}
	}
	closed := []scan.Info{}
	var missing int64
	var look func(folder scan.Info)
	look = func(folder scan.Info) {
		if !opened[int32(folder.ID)] {
			if folder.ID != 0 {
				closed = append(closed, folder)
			}
			missing += folder.Alloc
			return
		}
		for _, child := range r.tree.Children(folder.ID) {
			if !child.IsDir() || child.Alloc < little || judged[child.ID] || r.owner[child.ID] != nil {
				continue
			}
			switch kind := r.kind[child.ID]; kind {
			case kinds.Windows, kinds.Programs, kinds.Games, kinds.Bin:
				if kind != kinds.Programs || r.tree.Parent(child.ID) != 0 {
					continue
				}
			}
			look(child)
		}
	}
	look(top)
	for _, folder := range largest(closed, 8) {
		left = append(left, e.describe(r, folder))
	}
	return 1 - float64(missing)/float64(max(1, top.Alloc)), left, nil
}
