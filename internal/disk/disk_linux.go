package disk

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/Salahovich/strizer/internal/model"
)

// mounts are the drives that are mounted, and where. One that is mounted twice only counts once.
func mounts() map[string]string {
	list := map[string]string{}
	file, err := os.Open("/proc/self/mounts")
	if err != nil {
		return list
	}
	defer file.Close()
	for lines := bufio.NewScanner(file); lines.Scan(); {
		parts := strings.Fields(lines.Text())
		if len(parts) < 3 || !strings.HasPrefix(parts[0], "/dev/") || list[parts[0]] != "" || parts[2] == "squashfs" {
			continue
		}
		root := strings.ReplaceAll(parts[1], `\040`, " ")
		if !strings.HasPrefix(root, "/boot") && !strings.HasPrefix(root, "/snap") {
			list[parts[0]] = root
		}
	}
	return list
}

// Volumes are the mounted drives.
func Volumes() []model.Volume {
	list := []model.Volume{}
	for source, root := range mounts() {
		volume := model.Volume{ID: root, Name: filepath.Base(source), Removable: strings.HasPrefix(root, "/media") || strings.HasPrefix(root, "/run/media")}
		if volume.Total, volume.Free = Space(root); volume.Total > 0 {
			list = append(list, volume)
		}
	}
	slices.SortFunc(list, func(a, b model.Volume) int { return cmp.Compare(a.ID, b.ID) })
	return list
}

// Space is the size of a drive, and how much of it is free.
func Space(root string) (total, free int64) {
	var stat syscall.Statfs_t
	if syscall.Statfs(root, &stat) != nil {
		return 0, 0
	}
	return int64(stat.Blocks) * stat.Bsize, int64(stat.Bavail) * stat.Bsize
}

// Here are the places of the person who runs Strizer.
func Here() Places {
	p := Places{Home: home(), Drive: "/"}
	p.Local, _ = os.UserCacheDir()
	p.Cache = p.Local
	p.Roaming, _ = os.UserConfigDir()
	p.Downloads = filepath.Join(p.Home, "Downloads")
	return p
}

// Admin tells whether Strizer runs as root.
func Admin() bool { return os.Geteuid() == 0 }

// Running are the names of the programs that are open, in small letters.
func Running() map[string]bool {
	found := map[string]bool{}
	names, _ := filepath.Glob("/proc/[0-9]*/comm")
	for _, name := range names {
		if text, err := os.ReadFile(name); err == nil {
			found[strings.ToLower(strings.TrimSpace(string(text)))] = true
		}
	}
	return found
}

func trash() string {
	if data := os.Getenv("XDG_DATA_HOME"); data != "" {
		return filepath.Join(data, "Trash")
	}
	return filepath.Join(home(), ".local", "share", "Trash")
}

// Recycle moves something to the trash, the way that file managers do.
func Recycle(path string) error {
	folder := trash()
	for _, name := range []string{"files", "info"} {
		if err := os.MkdirAll(filepath.Join(folder, name), 0o700); err != nil {
			return err
		}
	}
	name := filepath.Base(path)
	note := fmt.Sprintf("[Trash Info]\nPath=%s\nDeletionDate=%s\n", (&url.URL{Path: path}).EscapedPath(), time.Now().Format("2006-01-02T15:04:05"))
	for i := 1; ; i++ {
		info, err := os.OpenFile(filepath.Join(folder, "info", name+".trashinfo"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errors.Is(err, os.ErrExist) {
			name = fmt.Sprintf("%s.%d", filepath.Base(path), i)
			continue
		}
		if err != nil {
			return err
		}
		_, err = info.WriteString(note)
		if err = errors.Join(err, info.Close()); err == nil {
			err = os.Rename(path, filepath.Join(folder, "files", name))
		}
		if err != nil {
			_ = os.Remove(info.Name())
			return errors.New("It could not be moved to the trash. It may be on another drive.")
		}
		return nil
	}
}

// EmptyBin deletes what is in the trash.
func EmptyBin(string) error {
	return errors.Join(os.RemoveAll(filepath.Join(trash(), "files")), os.RemoveAll(filepath.Join(trash(), "info")))
}
