package scan

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// entry is one line of a folder, as the system gives it.
type entry struct {
	name    string
	size    int64
	alloc   int64
	changed int64
	// file is the same for all names of one file, and 0 when the system has no such number.
	file  uint64
	flags Flags
}

// Progress can be read while the scan runs.
type Progress struct {
	Files, Bytes atomic.Int64
	// place is the folder that is read right now.
	place atomic.Pointer[string]
}

// Place is one of the folders that are read right now.
func (p *Progress) Place() string {
	if place := p.place.Load(); place != nil {
		return *place
	}
	return ""
}

type builder struct {
	tree     *Tree
	progress *Progress

	mu    sync.Mutex
	ready *sync.Cond
	// waiting has the folders nobody has read yet, and busy counts who is reading one.
	waiting []task
	busy    int
	files   []uint64
	stopped bool
}

type task struct {
	id   ID
	path string
}

// workers is more than there are processors, because reading folders is mostly waiting.
func workers() int { return max(8, min(32, runtime.NumCPU()*2)) }

// Run reads everything below root. It never follows a link out of it.
func Run(ctx context.Context, root string, progress *Progress) (*Tree, error) {
	return RunWith(ctx, root, progress, workers())
}

// RunWith reads everything below root using at most maxWorkers concurrent readers.
func RunWith(ctx context.Context, root string, progress *Progress, maxWorkers int) (*Tree, error) {
	start := time.Now()
	root = filepath.Clean(root)
	prepare()
	if maxWorkers < 1 {
		maxWorkers = 1
	}
	b := &builder{tree: &Tree{Root: root}, progress: progress}
	b.ready = sync.NewCond(&b.mu)
	b.add(None, "", []entry{{name: root, flags: Dir}})
	stop := context.AfterFunc(ctx, func() {
		b.mu.Lock()
		b.stopped = true
		b.mu.Unlock()
		b.ready.Broadcast()
	})
	defer stop()

	var group sync.WaitGroup
	for range maxWorkers {
		group.Go(b.work)
	}
	group.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if b.tree.nodes[0].flags.Has(Denied) {
		return nil, errors.New("Strizer cannot read " + root + ".")
	}
	b.markTwins()
	b.sumUp()
	b.tree.At = time.Now()
	b.tree.Took = time.Since(start)
	return b.tree, nil
}

func (b *builder) work() {
	reader := newReader()
	var entries []entry
	for {
		b.mu.Lock()
		for len(b.waiting) == 0 && b.busy > 0 && !b.stopped {
			b.ready.Wait()
		}
		if len(b.waiting) == 0 || b.stopped {
			b.mu.Unlock()
			b.ready.Broadcast()
			return
		}
		// The last one first keeps the list short.
		next := b.waiting[len(b.waiting)-1]
		b.waiting = b.waiting[:len(b.waiting)-1]
		b.busy++
		b.mu.Unlock()

		b.progress.place.Store(&next.path)
		var err error
		entries, err = reader.read(next.path, entries[:0])
		b.note(entries)

		b.mu.Lock()
		if err != nil && len(entries) == 0 {
			b.tree.nodes[next.id].flags |= Denied
		}
		b.add(next.id, next.path, entries)
		b.busy--
		b.mu.Unlock()
		b.ready.Broadcast()
	}
}

func (b *builder) note(entries []entry) {
	var files, bytes int64
	for _, e := range entries {
		if !e.flags.Has(Dir) {
			files++
			bytes += e.alloc
		}
	}
	b.progress.Files.Add(files)
	b.progress.Bytes.Add(bytes)
}

// add puts the content of a folder into the tree. Children always come after their parent.
func (b *builder) add(parent ID, path string, entries []entry) {
	t := b.tree
	first := ID(len(t.nodes))
	if parent != None {
		t.nodes[parent].first = first
		t.nodes[parent].count = int32(len(entries))
	}
	for i, e := range entries {
		t.nodes = append(t.nodes, node{
			size: e.size, alloc: e.alloc, changed: uint32(max(0, e.changed)), parent: parent,
			name: uint32(len(t.names)), length: uint16(len(e.name)), flags: e.flags,
		})
		t.names = append(t.names, e.name...)
		b.files = append(b.files, e.file)
		if e.flags.Has(Dir) && !e.flags.Has(Link) {
			below := e.name
			if parent != None {
				below = strings.TrimSuffix(path, string(filepath.Separator)) + string(filepath.Separator) + e.name
			}
			b.waiting = append(b.waiting, task{first + ID(i), below})
		}
	}
}

// markTwins lets a file with several names count once. Windows keeps most of
// its own files like that, and they would be counted two or three times.
// Hardlinked copies are ordered by path so the canonical copy is deterministic
// across runs regardless of worker goroutine scheduling.
func (b *builder) markTwins() {
	t := b.tree
	order := make([]ID, 0, len(t.nodes))
	for id := range t.nodes {
		if b.files[id] != 0 && !t.nodes[id].flags.Has(Dir) {
			order = append(order, ID(id))
		}
	}
	slices.SortFunc(order, func(x, y ID) int {
		return cmp.Compare(b.files[x], b.files[y])
	})
	for start := 0; start < len(order); {
		end := start + 1
		for end < len(order) && b.files[order[end]] == b.files[order[start]] {
			end++
		}
		if end-start > 1 {
			group := order[start:end]
			slices.SortFunc(group, func(x, y ID) int {
				px, py := t.path(x), t.path(y)
				return cmp.Or(cmp.Compare(strings.ToLower(px), strings.ToLower(py)), cmp.Compare(px, py))
			})
			for _, id := range group[1:] {
				n := &t.nodes[id]
				n.flags |= Twin
				n.size, n.alloc = 0, 0
			}
		}
		start = end
	}
	b.files = nil
}

// sumUp gives every folder the size of what is inside. Going backwards, all children are done before their parent.
func (b *builder) sumUp() {
	t := b.tree
	for id := len(t.nodes) - 1; id > 0; id-- {
		n := &t.nodes[id]
		if !n.flags.Has(Dir) {
			n.files = 1
		} else if n.files == 0 && n.flags.Has(Link) {
			continue
		}
		parent := &t.nodes[n.parent]
		parent.size += n.size
		parent.alloc += n.alloc
		parent.files += n.files
		parent.changed = max(parent.changed, n.changed)
	}
}
