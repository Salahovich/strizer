package engine

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/advise"
	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/rules"
	"github.com/Salahovich/strizer/internal/scan"
)

const (
	mostInFolder = 200
	mostLarge    = 300
	// The map has this many folders, and this many things in each.
	mostTiles, mostInTile = 48, 16
)

// owned is the finding that something belongs to.
func (r *result) owned(id scan.ID) *rules.Found {
	for ; id >= 0; id = r.tree.Parent(id) {
		if f := r.owner[id]; f != nil {
			return f
		}
	}
	return nil
}

// goable is how much of something the findings would delete.
func (r *result) goable(info scan.Info) int64 {
	if f := r.owned(info.ID); f != nil {
		if f.How == model.Advice || f.Verdict == model.Keep {
			return 0
		}
		return info.Alloc
	}
	return r.goes[info.ID]
}

// describe has to be called with the lock of the engine.
func (e *Engine) describe(r *result, info scan.Info) model.File {
	path := r.tree.Path(info.ID)
	about := advise.About{Info: info, Path: path, Kind: r.kind[info.ID], Protected: e.guard.Check(path) != nil, Downloads: e.places.Downloads}
	if f := r.owned(info.ID); f != nil {
		about.Finding = &f.Finding
	}
	file := model.File{
		ID: int32(info.ID), Name: info.Name, Path: path, Size: info.Alloc, Files: info.Files, Changed: milli(info.Changed),
		Kind: kinds.Key(r.kind[info.ID]), Folder: info.IsDir(), Go: r.goable(info),
		Fixed: about.Protected || info.Flags.Has(scan.Cloud),
	}
	file.Verdict, file.Reason = advise.Of(about, e.settings.UnusedDays, time.Now())
	if info.IsDir() && about.Finding == nil && !about.Protected && file.Go > 0 && file.Go < file.Size {
		file.Verdict, file.Reason = model.Keep, "Parts of it can go. Open it to see which."
	}
	return file
}

func biggest(list []scan.Info) []scan.Info {
	list = slices.DeleteFunc(list, func(info scan.Info) bool { return info.Alloc == 0 })
	slices.SortFunc(list, func(a, b scan.Info) int { return cmp.Compare(b.Alloc, a.Alloc) })
	return list
}

// Folder shows what is in one, the biggest first.
func (e *Engine) Folder(volume string, id int32) (model.Folder, error) {
	r, err := e.result(volume)
	if err != nil {
		return model.Folder{}, err
	}
	at := scan.ID(id)
	if !r.tree.Valid(at) {
		return model.Folder{}, ErrGone
	}
	list := biggest(r.tree.Children(at))
	e.mu.Lock()
	defer e.mu.Unlock()
	folder := model.Folder{Self: e.describe(r, r.tree.Info(at)), Count: len(list), Way: []model.Step{}, List: []model.File{}}
	for step := at; step >= 0; step = r.tree.Parent(step) {
		folder.Way = append(folder.Way, model.Step{ID: int32(step), Name: r.tree.Name(step)})
	}
	slices.Reverse(folder.Way)
	for i, info := range list {
		if i >= mostInFolder {
			folder.Rest += info.Alloc
			continue
		}
		folder.List = append(folder.List, e.describe(r, info))
	}
	for i := range min(len(folder.List), mostTiles) {
		one := &folder.List[i]
		if !one.Folder {
			continue
		}
		inside := biggest(r.tree.Children(scan.ID(one.ID)))
		for _, info := range inside[:min(len(inside), mostInTile)] {
			one.Children = append(one.Children, model.File{
				ID: int32(info.ID), Name: info.Name, Size: info.Alloc, Folder: info.IsDir(), Go: r.goable(info), Kind: kinds.Key(r.kind[info.ID]),
			})
		}
	}
	return folder, nil
}

// Large lists the biggest files that pass a filter.
func (e *Engine) Large(volume string, filter model.Filter) ([]model.File, error) {
	r, err := e.result(volume)
	if err != nil {
		return nil, err
	}
	type big struct {
		id    scan.ID
		alloc int64
	}
	var found []big
	r.tree.Each(func(id scan.ID, _, alloc int64, _ scan.Flags) {
		if alloc >= max(filter.Least, 1<<20) && (filter.Kind == "" || kinds.Key(r.kind[id]) == filter.Kind) {
			found = append(found, big{id, alloc})
		}
	})
	slices.SortFunc(found, func(a, b big) int { return cmp.Compare(b.alloc, a.alloc) })
	limit := mostLarge
	if filter.Limit > 0 {
		limit = min(filter.Limit, mostLarge)
	}
	text := strings.ToLower(filter.Text)
	before := time.Now().AddDate(0, 0, -filter.Days)
	list := []model.File{}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, one := range found {
		if len(list) >= limit {
			break
		}
		if !r.tree.Valid(one.id) {
			continue
		}
		info := r.tree.Info(one.id)
		if filter.Under > 0 && !r.below(one.id, scan.ID(filter.Under)) {
			continue
		}
		if filter.Days > 0 && info.Changed.After(before) {
			continue
		}
		if text != "" && !strings.Contains(strings.ToLower(r.tree.Path(one.id)), text) {
			continue
		}
		list = append(list, e.describe(r, info))
	}
	return list, nil
}

func (r *result) below(id, folder scan.ID) bool {
	for ; id >= 0; id = r.tree.Parent(id) {
		if id == folder {
			return true
		}
	}
	return false
}

// PathOf is for opening something. The window only knows numbers.
func (e *Engine) PathOf(volume string, id int32) (string, error) {
	r, err := e.result(volume)
	if err != nil {
		return "", err
	}
	if !r.tree.Valid(scan.ID(id)) {
		return "", ErrGone
	}
	return r.tree.Path(scan.ID(id)), nil
}

// At finds the number of a path, and the drive that it is on.
func (e *Engine) At(path string) (volume string, id int32, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	// The longest root that fits, because on Linux every path begins with /.
	for root, r := range e.results {
		if at, ok := r.tree.Find(path); ok && len(root) > len(volume) {
			volume, id = root, int32(at)
		}
	}
	if volume == "" {
		return "", 0, ErrGone
	}
	return volume, id, nil
}
