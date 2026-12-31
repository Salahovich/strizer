package scan

import (
	"os"
	"syscall"
)

type reader struct{}

func newReader() *reader { return &reader{} }

func prepare() {}

// read stays on the drive it began on, so /proc and other drives do not count.
func (r *reader) read(path string, into []entry) ([]entry, error) {
	var folder syscall.Stat_t
	if err := syscall.Lstat(path, &folder); err != nil {
		return into, err
	}
	list, err := os.ReadDir(path)
	for _, item := range list {
		var stat syscall.Stat_t
		if syscall.Lstat(path+"/"+item.Name(), &stat) != nil {
			continue
		}
		e := entry{name: item.Name(), size: stat.Size, alloc: stat.Blocks * 512, changed: stat.Mtim.Sec}
		switch stat.Mode & syscall.S_IFMT {
		case syscall.S_IFDIR:
			e.flags |= Dir
			e.size, e.alloc, e.changed = 0, 0, 0
			if stat.Dev != folder.Dev {
				e.flags |= Link
			}
		case syscall.S_IFLNK:
			e.flags |= Link
		}
		if stat.Nlink > 1 {
			e.file = stat.Ino
		}
		into = append(into, e)
	}
	return into, err
}
