// Package clean is the only one that deletes anything. Whatever asks for it,
// the guard has the last word.
package clean

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Salahovich/strizer/internal/disk"
)

// Guard knows what must never be deleted, whoever asks and whatever a rule says.
type Guard struct {
	// pillars stay, although what is in them may go.
	pillars []string
	// closed folders stay with everything in them, except for what is in open.
	closed []string
	open   []string
}

// NewGuard also protects the folders of Strizer itself.
func NewGuard(p disk.Places, own ...string) *Guard {
	g := &Guard{closed: own}
	join := filepath.Join
	for _, name := range []string{"Desktop", "Documents", "Pictures", "Music", "Videos", "Downloads", "OneDrive", "AppData", ".config", ".cache", ".local"} {
		g.pillars = append(g.pillars, join(p.Home, name))
	}
	g.pillars = append(g.pillars, p.Home, p.Local, p.Roaming, p.Downloads)
	for _, name := range []string{".ssh", ".gnupg", ".password-store", ".aws", ".kube", ".azure"} {
		g.closed = append(g.closed, join(p.Home, name))
	}
	if runtime.GOOS == "windows" {
		g.windows(p)
	} else {
		g.linux()
	}
	return g
}

func (g *Guard) windows(p disk.Places) {
	join := filepath.Join
	for _, name := range []string{"Microsoft", "Packages", "Programs", "Temp"} {
		g.pillars = append(g.pillars, join(p.Local, name))
	}
	g.pillars = append(g.pillars, join(p.Roaming, "Microsoft"), join(p.Home, "AppData", "LocalLow"))
	g.closed = append(g.closed, p.Windows, p.ProgramData)
	g.closed = append(g.closed, p.Programs...)
	g.open = append(g.open,
		join(p.Windows, "Temp"),
		join(p.Windows, "Minidump"),
		join(p.Windows, "MEMORY.DMP"),
		join(p.Windows, "LiveKernelReports"),
		join(p.Windows, "SoftwareDistribution", "Download"),
		join(p.Windows, "ServiceProfiles", "NetworkService", "AppData", "Local", "Microsoft", "Windows", "DeliveryOptimization", "Cache"),
		join(p.ProgramData, "Microsoft", "Windows", "WER"),
	)
	for _, programs := range p.Programs {
		games := join(programs, "Steam", "steamapps")
		g.open = append(g.open, join(games, "shadercache"), join(games, "downloading"))
	}
}

func (g *Guard) linux() {
	for _, name := range []string{"bin", "boot", "dev", "etc", "lib", "lib32", "lib64", "opt", "proc", "root", "run", "sbin", "snap", "sys", "usr", "var"} {
		g.closed = append(g.closed, "/"+name)
	}
	g.open = append(g.open, "/var/cache/apt/archives", "/var/tmp", "/var/lib/systemd/coredump", "/var/crash")
	g.pillars = append(g.pillars, "/home", "/tmp", "/mnt", "/media", "/srv")
}

// Files at the top of a drive that belong to the system, and folders that no drive can do without.
var tops = []string{
	"pagefile.sys", "swapfile.sys", "hiberfil.sys", "bootmgr", "BOOTNXT", "Boot", "EFI", "Recovery",
	"System Volume Information", "$Recycle.Bin", "Users", "Windows", "Program Files", "Program Files (x86)", "ProgramData",
	"lost+found",
}

// ErrProtected is for what Strizer never deletes.
var ErrProtected = errors.New("Strizer never deletes this, because the system or your account needs it.")

// Check returns an error when a path must stay.
func (g *Guard) Check(path string) error {
	if !filepath.IsAbs(path) || path != filepath.Clean(path) || strings.HasPrefix(path, `\\`) {
		return ErrProtected
	}
	parent, name := filepath.Dir(path), filepath.Base(path)
	if parent == path {
		return ErrProtected
	}
	if filepath.Dir(parent) == parent {
		for _, top := range tops {
			if strings.EqualFold(top, name) {
				return ErrProtected
			}
		}
	}
	for _, pillar := range g.pillars {
		if within(pillar, path) {
			return ErrProtected
		}
	}
	for _, closed := range g.closed {
		// Neither the folder around it, nor something in it.
		if within(closed, path) || within(path, closed) && !g.opened(path) {
			return ErrProtected
		}
	}
	return nil
}

// opened is for what is in an open folder. The folder itself stays, but a file can be open itself.
func (g *Guard) opened(path string) bool {
	for _, open := range g.open {
		if within(path, open) && (!same(path, open) || filepath.Ext(open) != "") {
			return true
		}
	}
	return false
}

// CheckWay makes sure that no folder on the way to it has become a link to
// another place since the scan.
func (g *Guard) CheckWay(path string) error {
	for folder := filepath.Dir(path); filepath.Dir(folder) != folder; folder = filepath.Dir(folder) {
		link, err := isLink(folder)
		if err != nil {
			return errors.New("It is not there any more.")
		}
		if link {
			return errors.New("A folder on the way to it is a link now. Scan the drive again.")
		}
	}
	return nil
}

func same(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// within tells whether path is the folder, or something in it.
func within(path, folder string) bool {
	if folder == "" || len(path) < len(folder) || !same(path[:len(folder)], folder) {
		return false
	}
	return len(path) == len(folder) || path[len(folder)] == filepath.Separator || folder[len(folder)-1] == filepath.Separator
}
