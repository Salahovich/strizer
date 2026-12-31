// Package rules knows what programs leave on a drive: what it is, whether it
// comes back, and what happens without it.
package rules

import (
	"cmp"
	"slices"

	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/scan"
)

const day = 24 * time.Hour

// Rule describes one thing that takes space. Its texts are for people.
type Rule struct {
	id, title, group string
	verdict          model.Verdict
	how              model.How
	what, effect     string

	// paths can begin with a name such as {local}, and * is any one folder.
	paths []string
	// inside leaves the folder itself, and takes what is in it.
	inside bool
	// days leaves out what has changed since then.
	days int
	// find is for what has no fixed place.
	find func(*search) []spot

	apps    []string
	admin   bool
	command string
	// least is the smallest size worth a line.
	least int64
}

// spot is a place, with what has to go for it.
type spot struct {
	path scan.ID
	take []scan.ID
}

// Found is a finding, and the files and folders behind each of its places.
type Found struct {
	model.Finding
	Take [][]scan.ID
	// Apps are the programs that use it.
	Apps []string
}

// Look finds everything that the rules know on a drive, biggest first.
func Look(tree *scan.Tree, places disk.Places, unusedDays int) []*Found {
	now := tree.At
	if now.IsZero() {
		now = time.Now()
	}
	s := &search{
		tree: tree, places: places, unused: time.Duration(unusedDays) * day, now: now,
		taken: map[scan.ID]bool{}, around: map[scan.ID]bool{},
	}
	found := []*Found{}
	for _, rule := range all() {
		if f := s.apply(rule); f != nil {
			found = append(found, f)
		}
	}
	slices.SortStableFunc(found, func(a, b *Found) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), cmp.Compare(a.ID, b.ID))
	})
	return found
}

type search struct {
	tree   *scan.Tree
	places disk.Places
	unused time.Duration
	now    time.Time
	// taken belongs to a rule already, and around are the folders that such a thing is in.
	taken, around map[scan.ID]bool
}

func (s *search) apply(rule Rule) *Found {
	var spots []spot
	for _, path := range rule.paths {
		for _, id := range s.glob(path) {
			spots = append(spots, spot{path: id, take: []scan.ID{id}})
		}
	}
	if rule.find != nil {
		spots = append(spots, rule.find(s)...)
	}
	// Process spots in deterministic path order so claiming never depends on scan worker order.
	slices.SortStableFunc(spots, func(a, b spot) int {
		pa, pb := s.tree.Path(a.path), s.tree.Path(b.path)
		return cmp.Or(cmp.Compare(strings.ToLower(pa), strings.ToLower(pb)), cmp.Compare(pa, pb))
	})
	f := &Found{Apps: rule.apps, Finding: model.Finding{
		ID: rule.id, Title: rule.title, Group: rule.group, Verdict: rule.verdict, How: rule.how,
		What: rule.what, Effect: rule.effect, Command: rule.command, Admin: rule.admin, Places: []model.Place{},
	}}
	for _, spot := range spots {
		if rule.inside {
			spot.take = s.inside(spot.take)
		}
		if rule.days > 0 {
			spot.take = s.older(spot.take, time.Duration(rule.days)*day)
		}
		s.add(f, spot)
	}
	if f.Size < max(rule.least, 1<<20) {
		return nil
	}
	f.Sort()
	return f
}

// add claims what a place takes, so that nothing counts twice.
func (s *search) add(f *Found, spot spot) {
	place := model.Place{Path: s.tree.Path(spot.path)}
	take := []scan.ID{}
	slices.SortStableFunc(spot.take, func(a, b scan.ID) int {
		pa, pb := s.tree.Path(a), s.tree.Path(b)
		return cmp.Or(cmp.Compare(strings.ToLower(pa), strings.ToLower(pb)), cmp.Compare(pa, pb))
	})
	for i := 0; i < len(spot.take); i++ {
		id := spot.take[i]
		if s.claimed(id) {
			continue
		}
		if s.around[id] {
			// A part of it belongs to another rule. The rest is still there to take.
			spot.take = append(spot.take, s.inside([]scan.ID{id})...)
			continue
		}
		s.claim(id)
		info := s.tree.Info(id)
		place.Size += info.Alloc
		place.Files += info.Files
		place.Changed = max(place.Changed, info.Changed.UnixMilli())
		take = append(take, id)
	}
	if place.Size == 0 {
		return
	}
	f.Size += place.Size
	f.Files += place.Files
	f.Places = append(f.Places, place)
	f.Take = append(f.Take, take)
}

func (s *search) claimed(id scan.ID) bool {
	for ; id >= 0; id = s.tree.Parent(id) {
		if s.taken[id] {
			return true
		}
	}
	return false
}

func (s *search) claim(id scan.ID) {
	s.taken[id] = true
	for id = s.tree.Parent(id); id >= 0 && !s.around[id]; id = s.tree.Parent(id) {
		s.around[id] = true
	}
}

// Sort puts the biggest place first.
func (f *Found) Sort() {
	order := make([]int, len(f.Places))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		pa, pb := f.Places[a].Path, f.Places[b].Path
		return cmp.Or(cmp.Compare(f.Places[b].Size, f.Places[a].Size), cmp.Compare(strings.ToLower(pa), strings.ToLower(pb)), cmp.Compare(pa, pb))
	})
	places, take := make([]model.Place, len(order)), make([][]scan.ID, len(order))
	for to, from := range order {
		places[to], take[to] = f.Places[from], f.Take[from]
	}
	f.Places, f.Take = places, take
}

func (s *search) inside(folders []scan.ID) []scan.ID {
	var list []scan.ID
	for _, folder := range folders {
		children := s.tree.Children(folder)
		slices.SortFunc(children, func(a, b scan.Info) int {
			return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Name, b.Name))
		})
		for _, child := range children {
			list = append(list, child.ID)
		}
	}
	return list
}

func (s *search) older(list []scan.ID, than time.Duration) []scan.ID {
	return slices.DeleteFunc(slices.Clone(list), func(id scan.ID) bool {
		info := s.tree.Info(id)
		// An empty folder has no time of its own here, and it takes no space either.
		return info.Files == 0 || s.now.Sub(info.Changed) < than
	})
}

// glob finds the folders and files that a path of a rule stands for.
func (s *search) glob(path string) []scan.ID {
	name, rest, _ := strings.Cut(strings.TrimPrefix(path, "{"), "}")
	base := map[string]string{
		"home": s.places.Home, "local": s.places.Local, "roaming": s.places.Roaming, "downloads": s.places.Downloads,
		"cache": s.places.Cache, "windows": s.places.Windows, "data": s.places.ProgramData, "drive": s.places.Drive, "root": s.tree.Root,
	}[name]
	if base == "" {
		return nil
	}
	start, ok := s.tree.Find(base)
	if !ok {
		return nil
	}
	at := []scan.ID{start}
	for _, part := range strings.Split(strings.Trim(rest, "/"), "/") {
		var next []scan.ID
		for _, folder := range at {
			if !strings.Contains(part, "*") {
				if id, ok := s.tree.Child(folder, part); ok {
					next = append(next, id)
				}
				continue
			}
			for _, child := range s.tree.Children(folder) {
				if matches(part, child.Name) {
					next = append(next, child.ID)
				}
			}
		}
		at = next
	}
	return at
}

// matches knows one star, at any place in the name.
func matches(pattern, name string) bool {
	before, after, _ := strings.Cut(strings.ToLower(pattern), "*")
	name = strings.ToLower(name)
	return len(name) >= len(before)+len(after) && strings.HasPrefix(name, before) && strings.HasSuffix(name, after)
}
