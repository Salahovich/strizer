// Package scan reads what is on a drive and keeps it as a tree that is small
// enough for millions of files.
package scan

import (
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Flags say what is special about a file or a folder.
type Flags uint16

const (
	Dir Flags = 1 << iota
	// Link leads to another place, so what is there does not count here.
	Link
	// Cloud files are only here in name. Reading one downloads it.
	Cloud
	// Twin is another name of a file that has been counted already.
	Twin
	System
	// Denied folders could not be read.
	Denied
	// Gone has been removed since the scan.
	Gone
)

// ID is the place of a file or folder in its tree. 0 is the top.
type ID int32

// None is no file at all.
const None ID = -1

type node struct {
	size  int64 // the bytes that it has
	alloc int64 // the bytes that it takes on the drive
	name  uint32
	// changed is in seconds since 1970. Of a folder, it is the newest of what is inside.
	changed uint32
	parent  ID
	first   ID // the children are next to each other
	count   int32
	files   int32
	length  uint16
	flags   Flags
}

// Tree is one scan. It can be read by many at once, and only Remove changes it.
type Tree struct {
	Root string
	// At is when the scan has ended, and Took how long it was.
	At   time.Time
	Took time.Duration

	mu    sync.RWMutex
	nodes []node
	names []byte
}

// Info is a copy of what is known about a file or folder.
type Info struct {
	ID      ID
	Name    string
	Size    int64
	Alloc   int64
	Files   int
	Changed time.Time
	Flags   Flags
}

func (i Info) IsDir() bool { return i.Flags&Dir != 0 }

// Has tells whether any of the flags is there.
func (f Flags) Has(any Flags) bool { return f&any != 0 }

// Len is the number of files and folders.
func (t *Tree) Len() int { return len(t.nodes) }

func (t *Tree) name(id ID) string {
	n := &t.nodes[id]
	return string(t.names[n.name : n.name+uint32(n.length)])
}

// Name is the last part of the path.
func (t *Tree) Name(id ID) string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.name(id)
}

// Path is where it is on this computer.
func (t *Tree) Path(id ID) string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.path(id)
}

func (t *Tree) path(id ID) string {
	if id == 0 {
		return t.Root
	}
	parts := []string{}
	for ; id > 0; id = t.nodes[id].parent {
		parts = append(parts, t.name(id))
	}
	whole := strings.TrimSuffix(t.Root, string(filepath.Separator))
	for i := len(parts) - 1; i >= 0; i-- {
		whole += string(filepath.Separator) + parts[i]
	}
	return whole
}

func (t *Tree) info(id ID) Info {
	n := &t.nodes[id]
	return Info{
		ID: id, Name: t.name(id), Size: n.size, Alloc: n.alloc, Files: int(n.files),
		Changed: time.Unix(int64(n.changed), 0), Flags: n.flags,
	}
}

// Info tells what is known. It is a copy, so it does not change later.
func (t *Tree) Info(id ID) Info {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.info(id)
}

// Parent is None for the top.
func (t *Tree) Parent(id ID) ID {
	if id == 0 {
		return None
	}
	return t.nodes[id].parent
}

// Valid tells whether there is such a file, and it has not been removed.
func (t *Tree) Valid(id ID) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return id >= 0 && int(id) < len(t.nodes) && !t.gone(id)
}

func (t *Tree) gone(id ID) bool {
	for ; id >= 0; id = t.nodes[id].parent {
		if t.nodes[id].flags.Has(Gone) {
			return true
		}
	}
	return false
}

// Children are the files and folders directly in a folder.
func (t *Tree) Children(id ID) []Info {
	t.mu.RLock()
	defer t.mu.RUnlock()
	n := t.nodes[id]
	list := make([]Info, 0, n.count)
	for child := n.first; child < n.first+ID(n.count); child++ {
		if !t.nodes[child].flags.Has(Gone) {
			list = append(list, t.info(child))
		}
	}
	return list
}

// Child finds one by its name. Windows does not care about capitals.
func (t *Tree) Child(id ID, name string) (ID, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	n := t.nodes[id]
	for child := n.first; child < n.first+ID(n.count); child++ {
		if !t.nodes[child].flags.Has(Gone) && SameName(t.name(child), name) {
			return child, true
		}
	}
	return None, false
}

// SameName compares names like the system does.
func SameName(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// Find looks for a path. It is not found when it is on another drive or was not there.
func (t *Tree) Find(path string) (ID, bool) {
	relative, ok := t.below(path)
	if !ok {
		return None, false
	}
	at := ID(0)
	for _, part := range strings.Split(relative, string(filepath.Separator)) {
		if part == "" {
			continue
		}
		next, ok := t.Child(at, part)
		if !ok {
			return None, false
		}
		at = next
	}
	return at, true
}

// below cuts the root from a path.
func (t *Tree) below(path string) (string, bool) {
	path = filepath.Clean(path)
	root := filepath.Clean(t.Root)
	if len(path) < len(root) || !SameName(path[:len(root)], root) {
		return "", false
	}
	rest := path[len(root):]
	if rest != "" && !strings.HasSuffix(root, string(filepath.Separator)) && rest[0] != filepath.Separator {
		return "", false
	}
	return rest, true
}

// Walk calls visit for everything below a folder, parents first. It leaves out
// what is in a folder when visit returns false for it.
func (t *Tree) Walk(from ID, visit func(Info) bool) {
	for _, child := range t.Children(from) {
		if visit(child) && child.IsDir() {
			t.Walk(child.ID, visit)
		}
	}
}

// Each calls visit for all files, in no order. It is the fastest way to see all of them.
func (t *Tree) Each(visit func(id ID, size, alloc int64, flags Flags)) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	for id := range t.nodes {
		if n := &t.nodes[id]; !n.flags.Has(Dir | Gone) {
			visit(ID(id), n.size, n.alloc, n.flags)
		}
	}
}

// Remove takes something out of the tree, after it is gone from the drive.
func (t *Tree) Remove(id ID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if id <= 0 || t.gone(id) {
		return
	}
	n := &t.nodes[id]
	n.flags |= Gone
	t.shrink(n.parent, n.size, n.alloc, n.files)
}

func (t *Tree) shrink(id ID, size, alloc int64, files int32) {
	for ; id >= 0; id = t.nodes[id].parent {
		n := &t.nodes[id]
		n.size -= size
		n.alloc -= alloc
		n.files -= files
	}
}

// Named returns all folders with one of the names, outer ones first.
func (t *Tree) Named(names map[string]bool) []ID {
	t.mu.RLock()
	defer t.mu.RUnlock()
	var found []ID
	for id := range t.nodes {
		n := &t.nodes[id]
		if n.flags.Has(Dir) && !n.flags.Has(Link|Gone) && names[string(t.names[n.name:n.name+uint32(n.length)])] && !t.gone(ID(id)) {
			found = append(found, ID(id))
		}
	}
	return found
}

// Sort gives everything a kind. A folder passes its kind on, and decide can
// give a part of it another one. Parents come before their children.
func (t *Tree) Sort(decide func(id ID, name []byte, flags Flags, above uint8) uint8) []uint8 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	kinds := make([]uint8, len(t.nodes))
	for id := range t.nodes {
		n, above := &t.nodes[id], uint8(0)
		if id > 0 {
			above = kinds[n.parent]
		}
		kinds[id] = decide(ID(id), t.names[n.name:n.name+uint32(n.length)], n.flags, above)
	}
	return kinds
}
