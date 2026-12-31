package clean

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// A junction needs no rights, unlike a symbolic link.
func makeLink(t *testing.T, to, at string) {
	t.Helper()
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", at, to).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
}

func TestEraseGoesOnAfterAFileInUse(t *testing.T) {
	folder := t.TempDir()
	busy := write(t, filepath.Join(folder, "cache", "busy"))
	free := write(t, filepath.Join(folder, "cache", "free"))
	readOnly := write(t, filepath.Join(folder, "cache", "readonly"))
	if err := os.Chmod(readOnly, 0o400); err != nil {
		t.Fatal(err)
	}
	name, _ := windows.UTF16PtrFromString(busy)
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	e := NewEraser()
	e.Erase(context.Background(), filepath.Join(folder, "cache"))
	left, why := e.Left()
	if left != 1 || len(why) != 1 || why[0] != "A program is using it. Close the program and try again." {
		t.Error(left, why)
	}
	for path, stays := range map[string]bool{busy: true, free: false, readOnly: false} {
		if _, err := os.Lstat(path); (err == nil) != stays {
			t.Errorf("%s: there %v", path, err == nil)
		}
	}
}
