package rules

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/scan"
)

// webCaches are what every browser engine writes, also the ones inside of apps.
var webCaches = []string{"Cache", "Code Cache", "GPUCache", "GrShaderCache", "ShaderCache", "DawnCache", "DawnGraphiteCache", "DawnWebGPUCache", "GraphiteDawnCache"}

// webCache finds the caches in a profile. It has to look like one, because "Cache" alone can be anything.
func (s *search) webCache(profile scan.ID) []scan.ID {
	var found []scan.ID
	for _, name := range webCaches {
		if id, ok := s.tree.Child(profile, name); ok && s.tree.Info(id).IsDir() {
			found = append(found, id)
		}
	}
	if _, engine := s.tree.Child(profile, "GPUCache"); engine {
		return found
	}
	if _, engine := s.tree.Child(profile, "Code Cache"); engine {
		return found
	}
	return nil
}

// browsers finds the caches of browsers that are made like Chrome.
func browsers(paths ...string) func(*search) []spot {
	return func(s *search) []spot {
		var spots []spot
		for _, path := range paths {
			for _, profiles := range s.glob(path) {
				take := s.webCache(profiles)
				for _, profile := range s.tree.Children(profiles) {
					if profile.IsDir() {
						take = append(take, s.webCache(profile.ID)...)
					}
				}
				if len(take) > 0 {
					spots = append(spots, spot{profiles, take})
				}
			}
		}
		return spots
	}
}

// apps finds the caches of apps that are made with a browser engine.
func apps(s *search) []spot {
	var spots []spot
	for _, path := range []string{"{roaming}/*", "{roaming}/*/*", "{roaming}/*/Partitions/*", "{local}/*", "{local}/*/EBWebView/*", "{local}/*/*/EBWebView/*", "{local}/Packages/*/LocalCache/Roaming/*", "{local}/Packages/*/LocalCache/Microsoft/*/EBWebView/*"} {
		for _, folder := range s.glob(path) {
			if take := s.webCache(folder); len(take) > 0 {
				spots = append(spots, spot{folder, take})
			}
		}
	}
	return spots
}

// offline finds what websites keep in browsers, and in apps that are made with one.
func offline(s *search) []spot {
	var spots []spot
	for _, path := range []string{
		"{local}/*/User Data/*", "{local}/*/*/User Data/*", "{roaming}/*", "{roaming}/*/Partitions/*", "{local}/*/EBWebView/*",
		"{local}/Packages/*/LocalCache/Microsoft/*/EBWebView/*",
	} {
		for _, storage := range s.glob(path + "/Service Worker/CacheStorage") {
			profile := s.tree.Parent(s.tree.Parent(storage))
			spots = append(spots, spot{profile, s.inside([]scan.ID{storage})})
		}
	}
	return spots
}

// updaters finds installers that apps have used to update themselves.
func updaters(s *search) []spot {
	var spots []spot
	for _, folder := range s.glob("{local}/*-updater") {
		if take := s.inside([]scan.ID{folder}); len(take) > 0 {
			spots = append(spots, spot{folder, take})
		}
	}
	return spots
}

// project is something that a build tool makes again, and how to recognise it.
type project struct {
	folder string
	// beside is a file next to it, and in is one inside of it.
	beside []string
	in     string
}

// inProjects finds folders of build tools in projects that nobody has touched for a while.
func inProjects(kinds ...project) func(*search) []spot {
	return func(s *search) []spot {
		names := map[string]project{}
		wanted := map[string]bool{}
		for _, kind := range kinds {
			names[kind.folder] = kind
			wanted[kind.folder] = true
		}
		var spots []spot
		for _, id := range s.tree.Named(wanted) {
			if s.inProgram(id) || s.claimed(id) || s.nested(id, wanted) {
				continue
			}
			home := s.tree.Parent(id)
			if s.proves(names[s.tree.Name(id)], id, home) && s.now.Sub(s.touched(home, wanted)) >= s.unused {
				spots = append(spots, spot{home, []scan.ID{id}})
			}
		}
		return spots
	}
}

// inProgram is for folders that belong to an installed program, which would break.
func (s *search) inProgram(id scan.ID) bool {
	path := s.tree.Path(id)
	for _, folder := range append([]string{s.places.Windows, s.places.ProgramData, s.places.Local, s.places.Roaming, filepath.Join(s.places.Home, "AppData")}, s.places.Programs...) {
		if folder != "" && len(path) > len(folder) && scan.SameName(path[:len(folder)], folder) {
			return true
		}
	}
	// Tools keep themselves in folders with a dot, such as .vscode, and what is in the recycle bin counts there.
	for id = s.tree.Parent(id); id > 0; id = s.tree.Parent(id) {
		if name := s.tree.Name(id); strings.HasPrefix(name, ".") && !strings.HasPrefix(name, ".t3") || strings.HasPrefix(name, "$") ||
			strings.EqualFold(name, "steamapps") {
			return true
		}
	}
	return false
}

func (s *search) nested(id scan.ID, names map[string]bool) bool {
	for id = s.tree.Parent(id); id > 0; id = s.tree.Parent(id) {
		if names[s.tree.Name(id)] {
			return true
		}
	}
	return false
}

func (s *search) proves(kind project, id, home scan.ID) bool {
	if kind.in != "" {
		_, ok := s.tree.Child(id, kind.in)
		return ok
	}
	for _, child := range s.tree.Children(home) {
		for _, name := range kind.beside {
			if matches(name, child.Name) {
				return true
			}
		}
	}
	return false
}

// touched is when somebody has last changed a project, without what its tools have written.
func (s *search) touched(home scan.ID, tools map[string]bool) (last time.Time) {
	for _, child := range s.tree.Children(home) {
		if !tools[child.Name] && child.Changed.After(last) {
			last = child.Changed
		}
	}
	return last
}

// games finds a folder of every Steam library on the drive.
func games(name string) func(*search) []spot {
	return func(s *search) []spot {
		var spots []spot
		for _, library := range s.tree.Named(map[string]bool{"steamapps": true}) {
			if id, ok := s.tree.Child(library, name); ok {
				if take := s.inside([]scan.ID{id}); len(take) > 0 {
					spots = append(spots, spot{id, take})
				}
			}
		}
		return spots
	}
}

// downloads finds files with one of the endings that have been in the downloads folder for a while.
func downloads(age time.Duration, endings ...string) func(*search) []spot {
	return func(s *search) []spot {
		folder, ok := s.tree.Find(s.places.Downloads)
		if !ok {
			return nil
		}
		var spots []spot
		s.tree.Walk(folder, func(info scan.Info) bool {
			if info.IsDir() {
				// An installer in a folder with other files is a part of something.
				return false
			}
			for _, ending := range endings {
				if strings.EqualFold(filepath.Ext(info.Name), ending) && s.now.Sub(info.Changed) >= age && !info.Flags.Has(scan.Cloud) {
					spots = append(spots, spot{info.ID, []scan.ID{info.ID}})
				}
			}
			return true
		})
		return spots
	}
}

// disks finds the drives of virtual machines.
func disks(s *search) []spot {
	var spots []spot
	s.tree.Each(func(id scan.ID, size, alloc int64, flags scan.Flags) {
		if alloc >= 1<<30 {
			spots = append(spots, spot{id, []scan.ID{id}})
		}
	})
	kept := spots[:0]
	for _, one := range spots {
		switch strings.ToLower(filepath.Ext(s.tree.Name(one.path))) {
		case ".vhdx", ".vhd", ".vmdk", ".vdi", ".qcow2":
			kept = append(kept, one)
		}
	}
	return kept
}
