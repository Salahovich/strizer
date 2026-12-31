package engine

import (
	"context"
	"os"
	"slices"
	"strconv"

	"github.com/Salahovich/strizer/internal/dupes"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/rules"
	"github.com/Salahovich/strizer/internal/scan"
)

const mostTwins = 500

// Compare looks for files with the same content, and adds them to the findings.
// When somebody else does it already, it waits for them.
func (e *Engine) Compare(ctx context.Context, volume string) error {
	r, err := e.result(volume)
	if err != nil {
		return err
	}
	if other := e.running("twins", volume); other != nil {
		select {
		case <-other.ended:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	progress := &dupes.Progress{}
	ctx, done, err := e.begin(ctx, "twins", volume, func(j *model.Job) {
		const scale = 10_000
		j.Files, j.Bytes, j.Total = progress.Files.Load(), int64(min(0.99, progress.Part())*scale), scale
	})
	if err != nil {
		return err
	}
	defer done()
	return e.compareResult(ctx, r, progress, 0)
}

// compareResult finds duplicates for r and commits them to findings. When maxWorkers > 0, it caps concurrency.
func (e *Engine) compareResult(ctx context.Context, r *result, progress *dupes.Progress, maxWorkers int) error {
	var (
		groups []dupes.Group
		err    error
	)
	if maxWorkers > 0 {
		groups, err = dupes.FindWith(ctx, r.tree, r.kind, e.places, e.Settings().TwinSize, progress, maxWorkers)
	} else {
		groups, err = dupes.Find(ctx, r.tree, r.kind, e.places, e.Settings().TwinSize, progress)
	}
	if err != nil {
		return err
	}
	e.judging.Lock()
	defer e.judging.Unlock()
	e.mu.Lock()
	anew := slices.ContainsFunc(r.findings, func(f *rules.Found) bool { return isCopies(f.ID) })
	r.twins, r.compared, r.enough = groups, true, false
	found := r.findings
	e.mu.Unlock()
	e.sum(r, e.take(r, found), anew)
	return nil
}

// TwinList is nil when nobody has compared the files yet.
type TwinList struct {
	Compared bool          `json:"compared"`
	Groups   []model.Twins `json:"groups"`
	// Extra is what all copies but one take, also of the groups that are left out.
	Extra int64 `json:"extra"`
}

// Twins lists the groups that waste the most space first.
func (e *Engine) Twins(volume string) (TwinList, error) {
	r, err := e.result(volume)
	if err != nil {
		return TwinList{}, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	list := TwinList{Compared: r.compared, Groups: []model.Twins{}}
	for i, group := range r.twins {
		there := r.there(group.Files)
		if len(there) < 2 {
			continue
		}
		list.Extra += group.Size * int64(len(there)-1)
		if len(list.Groups) >= mostTwins {
			continue
		}
		twins := model.Twins{ID: strconv.Itoa(i), Size: group.Size}
		for n, id := range there {
			file := e.describe(r, r.tree.Info(id))
			twins.Files = append(twins.Files, model.Twin{File: file, Keep: n == 0})
		}
		list.Groups = append(list.Groups, twins)
	}
	return list, nil
}

func (r *result) there(files []scan.ID) (left []scan.ID) {
	for _, id := range files {
		if r.tree.Valid(id) {
			left = append(left, id)
		}
	}
	return left
}

// lastOnes are chosen files whose copies are all chosen, too.
func (r *result) lastOnes(chosen map[scan.ID]bool) (paths []string) {
	for _, group := range r.twins {
		there, going := r.there(group.Files), 0
		for _, id := range there {
			if r.within(id, chosen) {
				going++
			}
		}
		if len(there) > 1 && going == len(there) {
			paths = append(paths, r.tree.Path(there[0]))
		}
	}
	return paths
}

// hasTwin looks on the drive whether a copy that stays is still the same as during the scan.
// It is true for a file that has never had one.
func (r *result) hasTwin(id scan.ID, chosen map[scan.ID]bool) bool {
	for _, group := range r.twins {
		mine, stays, there := false, false, 0
		for _, other := range group.Files {
			if other == id {
				mine = true
				continue
			}
			if r.within(other, chosen) || !r.tree.Valid(other) {
				continue
			}
			there++
			stays = stays || unchanged(r.tree, other)
		}
		if mine {
			// The person has been warned when no copy is to stay.
			return stays || there == 0
		}
	}
	return true
}

func (r *result) within(id scan.ID, chosen map[scan.ID]bool) bool {
	for ; id >= 0; id = r.tree.Parent(id) {
		if chosen[id] {
			return true
		}
	}
	return false
}

func unchanged(tree *scan.Tree, id scan.ID) bool {
	info := tree.Info(id)
	now, err := os.Lstat(tree.Path(id))
	return err == nil && (info.IsDir() && now.IsDir() || now.Size() == info.Size && now.ModTime().Unix() == info.Changed.Unix())
}
