package clean

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
)

// Eraser deletes for good. What is in use stays, and the rest goes anyway.
type Eraser struct {
	// Files and Bytes are what is gone so far.
	Files, Bytes atomic.Int64

	mu   sync.Mutex
	left int
	why  map[string]bool
	free chan struct{}
}

// NewEraser starts at nothing.
func NewEraser() *Eraser {
	return &Eraser{why: map[string]bool{}, free: make(chan struct{}, max(4, runtime.NumCPU()))}
}

// Left is how many files are still there, with the reasons.
func (e *Eraser) Left() (count int, why []string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for reason := range e.why {
		why = append(why, reason)
	}
	return e.left, why
}

// Miss notes something that could not be deleted.
func (e *Eraser) Miss(err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.left++
	e.why[Reason(err)] = true
}

// Reason says why a file is still there.
func Reason(err error) string {
	switch {
	case inUse(err):
		return "A program is using it. Close the program and try again."
	case errors.Is(err, fs.ErrPermission):
		return "Only an administrator can delete it."
	case errors.Is(err, context.Canceled):
		return "You stopped it."
	}
	var problem *fs.PathError
	if errors.As(err, &problem) {
		return "The system did not allow it: " + problem.Err.Error() + "."
	}
	return err.Error()
}

// Erase deletes a file or a folder with everything in it. Of a link, only the link goes.
func (e *Eraser) Erase(ctx context.Context, path string) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		e.Miss(err)
		return
	}
	if info.IsDir() {
		e.folder(ctx, path)
		return
	}
	e.file(path, info.Size())
}

func (e *Eraser) file(path string, size int64) {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		e.Miss(err)
		return
	}
	e.Files.Add(1)
	e.Bytes.Add(size)
}

func (e *Eraser) folder(ctx context.Context, path string) {
	if ctx.Err() != nil {
		e.Miss(ctx.Err())
		return
	}
	if runtime.GOOS != "windows" {
		// Some caches, such as the one of Go, do not even let their owner delete.
		_ = os.Chmod(path, 0o700)
	}
	list, err := os.ReadDir(path)
	if err != nil {
		e.Miss(err)
		return
	}
	var below sync.WaitGroup
	for _, item := range list {
		child := filepath.Join(path, item.Name())
		// A junction or another link is no folder here, so nothing behind it is touched.
		if !item.IsDir() {
			var size int64
			if info, err := item.Info(); err == nil && info.Mode().IsRegular() {
				size = info.Size()
			}
			e.file(child, size)
			continue
		}
		select {
		case e.free <- struct{}{}:
			below.Go(func() {
				defer func() { <-e.free }()
				e.folder(ctx, child)
			})
		default:
			e.folder(ctx, child)
		}
	}
	below.Wait()
	// Something is still in it when a file could not be deleted, and that has been counted.
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		if rest, readErr := os.ReadDir(path); readErr == nil && len(rest) == 0 {
			e.Miss(err)
		}
	}
}
