package engine

import (
	"cmp"
	"context"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/dupes"
	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/rules"
	"github.com/Salahovich/strizer/internal/scan"
	"github.com/Salahovich/strizer/internal/store"
)

const (
	// noted is the smallest folder whose size is kept to compare it later.
	noted = 64 << 20
	// grown is how much more a folder has to have to be worth a line.
	grown     = 64 << 20
	mostGrown = 12
)

// result is what is known about one drive. Its tree has a lock of its own, and the engine guards the rest.
type result struct {
	volume string
	tree   *scan.Tree
	kind   []uint8
	// revision changes with the numbers of the findings.
	revision int

	findings []*rules.Found
	// owner is the finding that takes something, and gone how much of a folder can go.
	owner map[scan.ID]*rules.Found
	goes  map[scan.ID]int64
	usage []model.Usage
	safe  int64
	look  int64

	twins    []dupes.Group
	compared bool
	// enough is true when the person has stopped the comparison.
	enough   bool
	opinions []opinion
	grown    []model.Growth
	since    int64
}

// Scan reads a drive and then looks for everything that the rules know.
func (e *Engine) Scan(ctx context.Context, volume string) error {
	progress := &scan.Progress{}
	used := usedSpace(volume)
	ctx, done, err := e.begin(ctx, "scan", volume, func(j *model.Job) {
		bytes := progress.Bytes.Load()
		if used > 0 {
			bytes = min(bytes, used*98/100)
		}
		j.Files, j.Bytes, j.Place, j.Total = progress.Files.Load(), bytes, progress.Place(), used
	})
	if err != nil {
		return err
	}
	defer done()
	_, err = e.scanDrive(ctx, volume, progress, 0)
	return err
}

func usedSpace(volume string) int64 {
	if total, free := disk.Space(volume); total > 0 {
		return max(1, total-free)
	}
	return 0
}

// scanDrive reads a drive into a result and commits it. When maxWorkers > 0, it caps concurrency.
func (e *Engine) scanDrive(ctx context.Context, volume string, progress *scan.Progress, maxWorkers int) (*result, error) {
	var (
		tree *scan.Tree
		err  error
	)
	if maxWorkers > 0 {
		tree, err = scan.RunWith(ctx, volume, progress, maxWorkers)
	} else {
		tree, err = scan.Run(ctx, volume, progress)
	}
	if err != nil {
		return nil, err
	}
	r := &result{volume: volume, tree: tree, kind: kinds.Sort(tree, e.places)}
	e.compare(r)
	e.judge(r)
	e.mu.Lock()
	r.remember(e.store.Opinions(volume))
	e.results[volume] = r
	e.mu.Unlock()
	// A scan needs far more memory than its result, and the next one may be days away.
	go debug.FreeOSMemory()
	return r, nil
}

// judge asks the rules, and sums up what they say.
func (e *Engine) judge(r *result) {
	e.judging.Lock()
	defer e.judging.Unlock()
	e.sum(r, e.take(r, rules.Look(r.tree, e.places, e.Settings().UnusedDays)), true)
}

// sum adds up what the findings say. The numbers of the places only have to be
// new when old findings have changed. More findings do not change the others.
func (e *Engine) sum(r *result, found []*rules.Found, anew bool) {
	owner, goes := map[scan.ID]*rules.Found{}, map[scan.ID]int64{}
	var safe, look int64
	const looks, isSafe, isLook = 0, 1, 2
	marks := map[scan.ID]uint8{}
	for _, f := range found {
		mark := uint8(looks)
		if f.How != model.Advice && f.Verdict == model.Safe {
			mark, safe = isSafe, safe+f.Size
		} else if f.How != model.Advice && f.Verdict == model.Look {
			mark, look = isLook, look+f.Size
		}
		for _, take := range f.Take {
			for _, id := range take {
				owner[id], marks[id] = f, mark
				if mark == looks {
					continue
				}
				size := r.tree.Info(id).Alloc
				for ; id >= 0; id = r.tree.Parent(id) {
					goes[id] += size
				}
			}
		}
	}
	mark := r.tree.Sort(func(id scan.ID, _ []byte, _ scan.Flags, above uint8) uint8 {
		if m, ok := marks[id]; ok {
			return m
		}
		return above
	})
	sums := make([]model.Usage, len(kinds.All)+1)
	r.tree.Each(func(id scan.ID, _, alloc int64, _ scan.Flags) {
		sum := &sums[r.kind[id]]
		sum.Size += alloc
		sum.Files++
		switch mark[id] {
		case isSafe:
			sum.Safe += alloc
		case isLook:
			sum.Look += alloc
		}
	})
	usage := []model.Usage{}
	for _, kind := range kinds.All {
		if one := sums[kind]; one.Size > 0 {
			one.Kind, one.Name = kinds.Key(kind), kinds.Name(kind)
			usage = append(usage, one)
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if anew {
		e.revision++
		r.revision = e.revision
	}
	r.findings, r.owner, r.goes, r.usage, r.safe, r.look = found, owner, goes, usage, safe, look
}

// compare finds the folders that have grown since an earlier scan, and keeps the sizes for later.
func (e *Engine) compare(r *result) {
	total, free := disk.Space(r.volume)
	now := store.Sizes{At: time.Now().UnixMilli(), Total: total, Used: max(0, total-free), Free: free, Folders: map[string]int64{}}
	var note func(id scan.ID)
	note = func(id scan.ID) {
		for _, child := range r.tree.Children(id) {
			if child.IsDir() && child.Alloc >= noted {
				now.Folders[r.tree.Path(child.ID)] = child.Alloc
				note(child.ID)
			}
		}
	}
	note(0)
	before, ok := e.store.SizesBefore(r.volume, time.Now())
	_ = e.store.AddSizes(r.volume, now)
	if !ok {
		return
	}
	r.since = before.At
	by := map[string]int64{}
	for path, size := range now.Folders {
		// One that was too small to be noted has grown by a little less than all of it.
		if more := size - before.Folders[path]; more >= grown {
			by[path] = more
		}
	}
	for path, more := range by {
		// The folder inside says more, when it is the reason.
		inside := false
		for other, part := range by {
			if strings.HasPrefix(other, path+string(filepath.Separator)) && part*10 >= more*7 {
				inside = true
				break
			}
		}
		if id, ok := r.tree.Find(path); ok && !inside {
			r.grown = append(r.grown, model.Growth{ID: int32(id), Path: path, Size: now.Folders[path], By: more})
		}
	}
	slices.SortFunc(r.grown, func(a, b model.Growth) int { return cmp.Compare(b.By, a.By) })
	r.grown = r.grown[:min(len(r.grown), mostGrown)]
}

// Overview is the picture of a drive.
func (e *Engine) Overview(volume string) (model.Overview, error) {
	r, err := e.result(volume)
	if err != nil {
		return model.Overview{}, err
	}
	top := r.tree.Info(0)
	total, free := disk.Space(volume)
	e.mu.Lock()
	defer e.mu.Unlock()
	return model.Overview{
		Usage: r.usage, Hidden: max(0, total-free-top.Alloc), Files: top.Files, Seconds: r.tree.Took.Seconds(),
		Grown: append([]model.Growth{}, r.grown...), Since: r.since,
	}, nil
}

// Findings are what the rules have found, with the programs that are open right now.
func (e *Engine) Findings(volume string) ([]model.Finding, error) {
	r, err := e.result(volume)
	if err != nil {
		return nil, err
	}
	running := disk.Running()
	e.mu.Lock()
	defer e.mu.Unlock()
	list := make([]model.Finding, 0, len(r.findings))
	for _, f := range r.findings {
		one := f.Finding
		one.Open = open(f, running)
		list = append(list, one)
	}
	return list, nil
}

var programs = map[string]string{
	"chrome.exe": "Chrome", "msedge.exe": "Edge", "brave.exe": "Brave", "vivaldi.exe": "Vivaldi", "opera.exe": "Opera",
	"firefox.exe": "Firefox", "zen.exe": "Zen", "steam.exe": "Steam",
	"idea64.exe": "IntelliJ IDEA", "goland64.exe": "GoLand", "pycharm64.exe": "PyCharm", "webstorm64.exe": "WebStorm",
	"rider64.exe": "Rider", "clion64.exe": "CLion", "phpstorm64.exe": "PhpStorm",
}

func open(f *rules.Found, running map[string]bool) (names []string) {
	for _, app := range f.Apps {
		if running[app] {
			names = append(names, cmp.Or(programs[app], app))
		}
	}
	return names
}
