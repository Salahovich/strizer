package clean

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Salahovich/strizer/internal/disk"
)

func TestGuardOfWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip()
	}
	g := NewGuard(disk.Places{
		Home: `C:\Users\me`, Local: `C:\Users\me\AppData\Local`, Roaming: `C:\Users\me\AppData\Roaming`, Downloads: `D:\Loads`,
		Windows: `C:\Windows`, ProgramData: `C:\ProgramData`, Programs: []string{`C:\Program Files`, `C:\Program Files (x86)`}, Drive: `C:\`,
	}, `C:\Users\me\AppData\Roaming\Strizer`)
	for path, allowed := range map[string]bool{
		`C:\`: false, `D:\`: false, `D:`: false, ``: false, `film.mp4`: false, `\\server\share\film.mp4`: false,
		`C:\Users`: false, `C:\Users\me`: false, `c:\users\ME`: false, `C:\Users\me\AppData`: false,
		`C:\Users\me\AppData\Local`: false, `C:\Users\me\AppData\Local\Temp`: false, `D:\Loads`: false,
		`C:\Windows`: false, `C:\Windows\System32`: false, `C:\Windows\Temp`: false, `C:\Windows\..\Windows\System32`: false,
		`C:\Windows\Temp\..\System32\a.dll`: false, `C:\Windows\Temporary`: false, `C:\Program Files\Steam`: false,
		`C:\pagefile.sys`: false, `D:\System Volume Information`: false, `D:\$RECYCLE.BIN`: false,
		`C:\Users\me\.ssh`: false, `C:\Users\me\.ssh\id_rsa`: false, `C:\Users\me\AppData\Roaming\Strizer\settings.json`: false,
		`C:\Windows\SoftwareDistribution`: false, `C:\ProgramData\Microsoft`: false,

		`C:\Windows\Temp\a.tmp`: true, `C:\Windows\MEMORY.DMP`: true, `C:\Windows\SoftwareDistribution\Download\x`: true,
		`C:\Program Files (x86)\Steam\steamapps\shadercache\12`: true,
		`C:\Users\me\AppData\Local\Temp\a`:                      true, `D:\Loads\setup.exe`: true, `D:\films\a.mp4`: true,
		`C:\Users\me\.sshx`: true, `C:\WindowsOld\a`: true,
	} {
		if err := g.Check(path); (err == nil) != allowed {
			t.Errorf("%q: allowed %v, want %v", path, err == nil, allowed)
		}
	}
}

func write(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("something"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestEraseLeavesWhatALinkLeadsTo(t *testing.T) {
	folder := t.TempDir()
	precious := write(t, filepath.Join(folder, "outside", "precious.txt"))
	cache := filepath.Join(folder, "cache")
	write(t, filepath.Join(cache, "deep", "er", "a"))
	link := filepath.Join(cache, "link")
	makeLink(t, filepath.Dir(precious), link)
	e := NewEraser()
	e.Erase(context.Background(), cache)
	if left, why := e.Left(); left != 0 {
		t.Error(left, why)
	}
	if _, err := os.Lstat(cache); !os.IsNotExist(err) {
		t.Error("the cache is still there")
	}
	if _, err := os.Stat(precious); err != nil {
		t.Fatal("what was behind the link is gone")
	}
}

func TestAWayThatBecameALinkIsRefused(t *testing.T) {
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	precious := write(t, filepath.Join(folder, "outside", "a.txt"))
	link := filepath.Join(folder, "cache")
	makeLink(t, filepath.Dir(precious), link)
	g := NewGuard(disk.Places{Home: filepath.Join(folder, "home")})
	if g.CheckWay(filepath.Join(link, "a.txt")) == nil {
		t.Error("the way leads through a link")
	}
	if err := g.CheckWay(precious); err != nil {
		t.Error(err)
	}
}
