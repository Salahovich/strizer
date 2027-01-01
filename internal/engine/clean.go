package engine

import (
	"context"
	"errors"
	"os"
	"slices"
	"time"

	"github.com/Salahovich/strizer/internal/clean"
	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/rules"
	"github.com/Salahovich/strizer/internal/scan"
)

// item is one file or folder that has to go.
type item struct {
	id    scan.ID
	path  string
	how   model.How
	info  scan.Info
	title string
	group string
	// single is for what the person has picked itself. It has to be the same as in the scan.
	single bool
}

type order struct {
	items  []item
	chosen map[scan.ID]bool
	plan   model.Plan
	// bin is true when the recycle bin is to be emptied.
	bin bool
	// admin are the findings that only an administrator can delete.
	admin []*rules.Found
}

// order turns numbers into paths. Nothing gets into it that the guard refuses.
func (e *Engine) order(r *result, choice model.Choice) (*order, error) {
	running := disk.Running()
	e.mu.Lock()
	defer e.mu.Unlock()
	if choice.Revision != r.revision {
		return nil, ErrOld
	}
	o := &order{chosen: map[scan.ID]bool{}, plan: model.Plan{Open: []string{}, Refused: []string{}, Last: []string{}}}
	add := func(id scan.ID, how model.How, title, group string, single bool) {
		if !r.tree.Valid(id) || r.within(id, o.chosen) {
			return
		}
		path, info := r.tree.Path(id), r.tree.Info(id)
		if e.guard.Check(path) != nil || single && info.Flags.Has(scan.Cloud) {
			o.plan.Refused = append(o.plan.Refused, path)
			return
		}
		o.chosen[id] = true
		o.items = append(o.items, item{id, path, how, info, title, group, single})
	}
	for _, from := range choice.Findings {
		at := slices.IndexFunc(r.findings, func(f *rules.Found) bool { return f.ID == from.Finding })
		if at < 0 {
			return nil, ErrOld
		}
		f := r.findings[at]
		if f.How == model.Advice || f.Verdict == model.Keep {
			return nil, errors.New("Strizer cannot delete this itself: " + f.Title)
		}
		if f.Admin && !disk.Admin() {
			if e.elevate == nil {
				return nil, errors.New("Only an administrator can delete this: " + f.Title)
			}
			// It goes as a whole, because the one who deletes it only gets its name.
			o.admin = append(o.admin, f)
			o.plan.Items++
			o.plan.Admin += f.Size
			o.plan.ForGood += f.Size
			o.plan.Files += f.Files
			continue
		}
		o.plan.Open = append(o.plan.Open, open(f, running)...)
		for _, n := range from.Places {
			if n < 0 || n >= len(f.Take) {
				return nil, ErrOld
			}
			o.plan.Items++
			if f.ID == "bin" {
				o.bin = true
				o.plan.ForGood += f.Size
				o.plan.Files += f.Files
				continue
			}
			for _, id := range f.Take[n] {
				// A copy only goes when it and the one that stays are still what they were.
				add(id, f.How, f.Title, f.Group, isCopies(f.ID))
			}
		}
	}
	// Folders first, so that a file in one of them does not count twice.
	files := slices.Clone(choice.Files)
	slices.Sort(files)
	for _, id := range files {
		how := model.Recycle
		if choice.ForGood {
			how = model.Delete
		}
		o.plan.Items++
		add(scan.ID(id), how, "", "Files", true)
	}
	for _, one := range o.items {
		o.plan.Files += one.info.Files
		if one.how == model.Recycle {
			o.plan.Recycled += one.info.Alloc
		} else {
			o.plan.ForGood += one.info.Alloc
		}
	}
	o.plan.Last = append(o.plan.Last, r.lastOnes(o.chosen)...)
	return o, nil
}

// Plan says what would happen, without doing anything.
func (e *Engine) Plan(choice model.Choice) (model.Plan, error) {
	r, err := e.result(choice.Volume)
	if err != nil {
		return model.Plan{}, err
	}
	o, err := e.order(r, choice)
	if err != nil {
		return model.Plan{}, err
	}
	return o.plan, nil
}

// Clean deletes what the person has chosen.
func (e *Engine) Clean(ctx context.Context, choice model.Choice) (model.Result, error) {
	r, err := e.result(choice.Volume)
	if err != nil {
		return model.Result{}, err
	}
	o, err := e.order(r, choice)
	if err != nil {
		return model.Result{}, err
	}
	// Nobody has to wait for a comparison. It begins again afterwards.
	if comparing := e.running("twins", choice.Volume); comparing != nil {
		comparing.cancel()
		<-comparing.ended
	}
	eraser := clean.NewEraser()
	ctx, done, err := e.begin(ctx, "clean", choice.Volume, func(j *model.Job) {
		j.Files, j.Bytes, j.Total = eraser.Files.Load(), eraser.Bytes.Load(), o.plan.ForGood+o.plan.Recycled
	})
	if err != nil {
		return model.Result{}, err
	}
	defer done()

	result := model.Result{Why: []string{}}
	past := map[string]*model.Past{}
	e.asAdmin(r, o, eraser, &result, past)
	for _, one := range o.items {
		if ctx.Err() != nil {
			break
		}
		e.remove(ctx, r, o, one, eraser)
		size, files := settle(r.tree, one.id)
		if files == 0 && size == 0 {
			continue
		}
		if one.how == model.Recycle {
			result.Recycled += size
		} else {
			result.Freed += size
		}
		result.Files += files
		note(past, r.volume, one, size, files)
	}
	if o.bin && ctx.Err() == nil {
		e.emptyBin(r, eraser, &result, past)
	}
	left, why := eraser.Left()
	result.Left, result.Why = left, append(result.Why, why...)
	lines := []model.Past{}
	for _, line := range past {
		lines = append(lines, *line)
	}
	slices.SortFunc(lines, func(a, b model.Past) int { return int(max(-1, min(1, b.Size-a.Size))) })
	err = e.store.AddPast(lines)
	e.judge(r)
	e.EvaluateAlerts(time.Now())
	return result, err
}

func (e *Engine) remove(ctx context.Context, r *result, o *order, one item, eraser *clean.Eraser) {
	if err := errors.Join(e.guard.Check(one.path), e.guard.CheckWay(one.path)); err != nil {
		eraser.Miss(err)
		return
	}
	if one.single && !unchanged(r.tree, one.id) {
		eraser.Miss(errors.New("It has changed since the scan. Scan the drive again."))
		return
	}
	if one.single && !r.hasTwin(one.id, o.chosen) {
		eraser.Miss(errors.New("The copy that should stay has changed or is gone."))
		return
	}
	if one.how != model.Recycle {
		eraser.Erase(ctx, one.path)
		return
	}
	if err := disk.Recycle(one.path); err != nil {
		eraser.Miss(err)
		return
	}
	eraser.Files.Add(int64(one.info.Files))
	eraser.Bytes.Add(one.info.Alloc)
}

// asAdmin comes first, while the person is still there to answer Windows.
func (e *Engine) asAdmin(r *result, o *order, eraser *clean.Eraser, result *model.Result, past map[string]*model.Past) {
	if len(o.admin) == 0 {
		return
	}
	names := []string{}
	for _, f := range o.admin {
		names = append(names, f.ID)
	}
	if err := e.elevate(names); err != nil {
		eraser.Miss(err)
	}
	for _, f := range o.admin {
		for _, take := range f.Take {
			for _, id := range take {
				size, files := settle(r.tree, id)
				if files == 0 && size == 0 {
					continue
				}
				result.Freed += size
				result.Files += files
				note(past, r.volume, item{title: f.Title, group: f.Group, how: f.How}, size, files)
			}
		}
	}
}

func (e *Engine) emptyBin(r *result, eraser *clean.Eraser, result *model.Result, past map[string]*model.Past) {
	id, ok := r.tree.Child(0, "$Recycle.Bin")
	if err := disk.EmptyBin(r.volume); err != nil {
		eraser.Miss(err)
		return
	}
	if !ok {
		return
	}
	for _, child := range r.tree.Children(id) {
		size, files := settle(r.tree, child.ID)
		result.Freed += size
		result.Files += files
		note(past, r.volume, item{title: "Recycle bin", group: "System", how: model.Delete}, size, files)
	}
}

// settle takes out of the tree what is not on the drive any more, and says how much that was.
func settle(tree *scan.Tree, id scan.ID) (size int64, files int) {
	info := tree.Info(id)
	if _, err := os.Lstat(tree.Path(id)); errors.Is(err, os.ErrNotExist) {
		tree.Remove(id)
		return info.Alloc, info.Files
	}
	if !info.IsDir() || info.Flags.Has(scan.Link) {
		return 0, 0
	}
	for _, child := range tree.Children(id) {
		s, f := settle(tree, child.ID)
		size += s
		files += f
	}
	return size, files
}

func note(past map[string]*model.Past, volume string, one item, size int64, files int) {
	title := one.title
	if title == "" {
		title = one.path
	}
	line := past[title]
	if line == nil {
		line = &model.Past{At: time.Now().UnixMilli(), Title: title, How: one.how, Volume: volume, Group: one.group}
		past[title] = line
	}
	line.Size += size
	line.Files += files
}
