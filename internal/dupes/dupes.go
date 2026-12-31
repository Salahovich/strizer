// Package dupes finds files with the same content, and says which one to keep.
package dupes

import (
	"cmp"
	"context"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/scan"
)

// piece is how much is read from the beginning, the middle and the end, before a file is read as a whole.
const piece = 64 << 10

// Group has files with the same content. The first one is the one to keep.
type Group struct {
	Size  int64
	Files []scan.ID
}

// Progress can be read during the search.
type Progress struct {
	Files, Bytes, Total atomic.Int64
	// quick and whole keep the two passes separate so Part never jumps backwards.
	quickBytes, quickTotal atomic.Int64
	wholeBytes, wholeTotal atomic.Int64
	phase                  atomic.Int32
}

// Part returns monotonic completion in [0, 1].
func (p *Progress) Part() float64 {
	if p.phase.Load() == 0 {
		total := p.quickTotal.Load()
		if total <= 0 {
			return 0
		}
		return 0.5 * min(1, float64(p.quickBytes.Load())/float64(total))
	}
	total := p.wholeTotal.Load()
	if total <= 0 {
		return 1
	}
	return 0.5 + 0.5*min(1, float64(p.wholeBytes.Load())/float64(total))
}

type file struct {
	id      scan.ID
	path    string
	size    int64
	changed time.Time
	key     [sha256.Size]byte
}

// Find compares the files of the person. Programs are left out, because their copies are there on purpose.
func Find(ctx context.Context, tree *scan.Tree, kind []uint8, places disk.Places, least int64, p *Progress) ([]Group, error) {
	return FindWith(ctx, tree, kind, places, least, p, min(4, runtime.NumCPU()))
}

// FindWith compares files using at most maxWorkers concurrent readers.
func FindWith(ctx context.Context, tree *scan.Tree, kind []uint8, places disk.Places, least int64, p *Progress, maxWorkers int) ([]Group, error) {
	if maxWorkers < 1 {
		maxWorkers = 1
	}
	part := belongs(tree, places)
	bySize := map[int64][]scan.ID{}
	tree.Each(func(id scan.ID, size, _ int64, flags scan.Flags) {
		// Reading a file that is only in the cloud would download it.
		if size < max(least, 1) || flags.Has(scan.Cloud|scan.Link|scan.Twin) || part[id] == 1 {
			return
		}
		switch kind[id] {
		case kinds.Windows, kinds.Games, kinds.AppData, kinds.Developer, kinds.Bin:
			return
		}
		bySize[size] = append(bySize[size], id)
	})
	var files []*file
	for size, ids := range bySize {
		// Of programs, only installers that lie around are compared.
		ids = slices.DeleteFunc(ids, func(id scan.ID) bool {
			return kind[id] == kinds.Programs && (kind[tree.Parent(id)] == kinds.Programs || !ends([]byte(tree.Name(id)), ".exe"))
		})
		if len(ids) < 2 {
			continue
		}
		for _, id := range ids {
			files = append(files, &file{id: id, path: tree.Path(id), size: size, changed: tree.Info(id).Changed})
			n := min(size, 3*piece)
			p.Total.Add(n)
			p.quickTotal.Add(n)
		}
	}
	alike := read(ctx, files, p, maxWorkers, quick)
	for _, f := range alike {
		if f.size > 3*piece {
			p.Total.Add(f.size)
			p.wholeTotal.Add(f.size)
		}
	}
	p.phase.Store(1)
	same := read(ctx, alike, p, maxWorkers, whole)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	groups := []Group{}
	slices.SortFunc(same, func(a, b *file) int {
		return cmp.Or(cmp.Compare(b.size, a.size), slices.Compare(a.key[:], b.key[:]), better(a, b, places), cmp.Compare(a.path, b.path))
	})
	for i, f := range same {
		if i > 0 && same[i-1].size == f.size && same[i-1].key == f.key {
			last := &groups[len(groups)-1]
			last.Files = append(last.Files, f.id)
			continue
		}
		groups = append(groups, Group{Size: f.size, Files: []scan.ID{f.id}})
	}
	slices.SortStableFunc(groups, func(a, b Group) int {
		return cmp.Compare(b.Size*int64(len(b.Files)-1), a.Size*int64(len(a.Files)-1))
	})
	return groups, nil
}

// read gives each file a key, and returns those that share theirs with another one.
func read(ctx context.Context, files []*file, p *Progress, maxWorkers int, key func(context.Context, *file, *Progress) error) []*file {
	next := make(chan *file)
	good := make([]*file, 0, len(files))
	var mu sync.Mutex
	var group sync.WaitGroup
	for range maxWorkers {
		group.Go(func() {
			for f := range next {
				if key(ctx, f, p) != nil {
					continue
				}
				p.Files.Add(1)
				mu.Lock()
				good = append(good, f)
				mu.Unlock()
			}
		})
	}
	for _, f := range files {
		if ctx.Err() != nil {
			break
		}
		next <- f
	}
	close(next)
	group.Wait()
	type mark struct {
		size int64
		key  [sha256.Size]byte
	}
	count := map[mark]int{}
	for _, f := range good {
		count[mark{f.size, f.key}]++
	}
	return slices.DeleteFunc(good, func(f *file) bool { return count[mark{f.size, f.key}] < 2 })
}

func quick(_ context.Context, f *file, p *Progress) error {
	source, err := os.Open(f.path)
	if err != nil {
		return err
	}
	defer source.Close()
	sum := sha256.New()
	at := []int64{0, f.size/2 - piece/2, f.size - piece}
	if f.size <= 3*piece {
		n, err := io.Copy(sum, source)
		p.Bytes.Add(n)
		p.quickBytes.Add(n)
		if err != nil || n != f.size {
			return cmp.Or(err, io.ErrUnexpectedEOF)
		}
		sum.Sum(f.key[:0])
		return nil
	}
	buffer := make([]byte, piece)
	for _, offset := range at {
		if _, err := source.ReadAt(buffer, offset); err != nil {
			return err
		}
		sum.Write(buffer)
		p.Bytes.Add(piece)
		p.quickBytes.Add(piece)
	}
	sum.Sum(f.key[:0])
	return nil
}

func whole(ctx context.Context, f *file, p *Progress) error {
	// The first look has read all of a small one.
	if f.size <= 3*piece {
		return nil
	}
	source, err := os.Open(f.path)
	if err != nil {
		return err
	}
	defer source.Close()
	sum := sha256.New()
	buffer := make([]byte, 1<<20)
	var done int64
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, err := source.Read(buffer)
		sum.Write(buffer[:n])
		done += int64(n)
		p.Bytes.Add(int64(n))
		p.wholeBytes.Add(int64(n))
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	// It has changed since the scan.
	if done != f.size {
		return io.ErrUnexpectedEOF
	}
	sum.Sum(f.key[:0])
	return nil
}

// copied is how systems and browsers call a second one.
var copied = regexp.MustCompile(`(?i)(\(\d+\)|[ _-]copy( ?\(?\d+\)?)?|^copy of .*|[ _-]نسخة.*)$`)

// LooksCopied tells whether a name says that the file is a copy.
func LooksCopied(name string) bool {
	return copied.MatchString(strings.TrimSpace(strings.TrimSuffix(name, filepath.Ext(name))))
}

// better sorts the file first that somebody has put away with care.
func better(a, b *file, places disk.Places) int {
	return cmp.Or(
		cmp.Compare(untidy(a.path, places), untidy(b.path, places)),
		a.changed.Compare(b.changed),
		cmp.Compare(len(a.path), len(b.path)),
	)
}

func untidy(path string, places disk.Places) (points int) {
	if LooksCopied(filepath.Base(path)) {
		points += 4
	}
	small := strings.ToLower(path)
	for folder, worth := range map[string]int{places.Downloads: 2, filepath.Join(places.Home, "Desktop"): 1} {
		if folder != "" && strings.HasPrefix(small, strings.ToLower(folder)+string(filepath.Separator)) {
			points += worth
		}
	}
	for _, word := range []string{"temp", "tmp", "backup", "old", "copy"} {
		if strings.Contains(strings.ToLower(filepath.Base(filepath.Dir(path))), word) {
			points += 2
			break
		}
	}
	return points
}
