// Package leads finds what looks odd on a drive, but what no rule can judge:
// several versions of the same thing, data of programs that are gone, and so
// on. An agent follows the leads and decides what each of them is.
package leads

import (
	"cmp"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/scan"
)

const (
	// small is what is not worth a look.
	small = 20 << 20
	// some is the smallest lead, and much the smallest folder that is one only because of its age.
	some, much = 50 << 20, 300 << 20
	mostOfKind = 12
	long       = 365 * 24 * time.Hour
)

// Lead is a reason to look at some files and folders.
type Lead struct {
	Kind string
	Why  string
	IDs  []scan.ID
	Size int64
}

// Input is what the search needs to know about a drive.
type Input struct {
	Tree     *scan.Tree
	Kind     []uint8
	Places   disk.Places
	Programs []disk.Program
	// Known tells whether a rule has judged something already, or whether nobody may delete it.
	Known func(scan.ID) bool
	Now   time.Time
}

// Why each kind of lead is one.
var reasons = map[string]string{
	"versions":  "Names that only differ in a version, a date or a word like copy. Usually only the newest is needed.",
	"unpacked":  "An archive next to a folder with the same name. One of the two is probably enough.",
	"output":    "What a build has made in a project. The next build makes it again, except for signed or published versions.",
	"dumps":     "Logs, memory dumps and recordings of problems. Rarely needed after the problem is solved.",
	"leftovers": "Data in the folders for programs, but no installed program has this name. The program may be gone, or only be called something else.",
	"forgotten": "Nothing in here has changed for more than a year.",
	"images":    "Images of drives, installers of systems and backups. Often kept after they were used once.",
}

// Look returns the biggest leads of each kind.
func Look(in Input) []Lead {
	s := &search{Input: in, homes: map[scan.ID]bool{}, found: map[string][]Lead{}}
	for _, path := range append([]string{in.Places.Local, in.Places.Roaming, in.Places.ProgramData}, in.Places.Programs...) {
		if id, ok := in.Tree.Find(path); ok && path != "" && id != 0 {
			s.homes[id] = true
		}
	}
	s.visit(in.Tree.Info(0), false, false)
	list := []Lead{}
	for _, kind := range []string{"versions", "unpacked", "leftovers", "output", "images", "dumps", "forgotten"} {
		found := s.found[kind]
		slices.SortFunc(found, func(a, b Lead) int { return cmp.Compare(b.Size, a.Size) })
		list = append(list, found[:min(len(found), mostOfKind)]...)
	}
	return list
}

type search struct {
	Input
	// homes are the folders in which every program has one of its own.
	homes map[scan.ID]bool
	found map[string][]Lead
}

func (s *search) add(kind string, least int64, files ...scan.Info) {
	lead := Lead{Kind: kind, Why: reasons[kind]}
	for _, file := range files {
		lead.Size += file.Alloc
		lead.IDs = append(lead.IDs, file.ID)
	}
	if lead.Size >= least {
		s.found[kind] = append(s.found[kind], lead)
	}
}

// visit looks at what is in a folder. Project is true below something that a build tool works in,
// and old when a folder further up is a lead because of its age.
func (s *search) visit(folder scan.Info, project, old bool) {
	all := s.Tree.Children(folder.ID)
	project = project || slices.ContainsFunc(all, func(c scan.Info) bool { return Marker(c.Name) != "" })
	list := slices.DeleteFunc(all, func(c scan.Info) bool {
		return c.Alloc < small || c.Flags.Has(scan.Link|scan.Cloud|scan.Twin) || s.Known(c.ID)
	})
	s.versions(list)
	s.unpacked(list)
	for _, child := range list {
		name := strings.ToLower(child.Name)
		kind := s.Kind[child.ID]
		if !child.IsDir() {
			switch ending := filepath.Ext(name); {
			case kind == kinds.Windows || kind == kinds.Programs || kind == kinds.Games:
			case slices.Contains(dumps, ending):
				s.add("dumps", some, child)
			case slices.Contains(images, ending):
				s.add("images", some, child)
			}
			continue
		}
		if kind == kinds.Windows || kind == kinds.Games || kind == kinds.Bin || packages[name] {
			continue
		}
		if s.homes[folder.ID] && !s.homes[child.ID] && !shared[name] && !Installed(child.Name, s.Programs) {
			s.add("leftovers", some, child)
		}
		if project && outputs[name] {
			s.add("output", some, child)
			continue
		}
		aged := !old && !s.homes[child.ID] && kind != kinds.Programs && s.Now.Sub(child.Changed) > long
		if aged {
			s.add("forgotten", much, child)
		}
		if kind != kinds.Programs || s.homes[child.ID] || folder.ID == 0 {
			s.visit(child, project, old || aged)
		}
	}
}

var (
	dumps    = []string{".log", ".dmp", ".mdmp", ".etl", ".hprof", ".core", ".trace", ".har", ".pcap", ".pcapng", ".evtx"}
	images   = []string{".iso", ".img", ".wim", ".esd", ".bak", ".tib", ".gho", ".dump", ".sql", ".ova", ".vbk", ".mrimg"}
	outputs  = set("dist build out output target release debug bin obj .next .nuxt .output .turbo .parcel-cache .svelte-kit coverage intermediates deriveddata __pycache__ .cache storybook-static cmakefiles")
	packages = set("node_modules site-packages .venv venv vendor .git")
	// shared belong to the system or to many programs, so their name says nothing.
	shared = set("microsoft packages temp programs google windows windowsapps comms connecteddevicesplatform publishers virtualstore common files internet explorer microsoft.net reference assemblies npm npm-cache pip local low mozilla nvidia intel amd modifiablewindowsapps d3dscache crashdumps assembly history ssh regid.1991-06.com.microsoft usoshared usoprivate softwaredistribution",
		"package cache", "common files", "windows defender", "windows nt", "internet explorer", "reference assemblies", "microsoft sdks", "windows kits", "nvidia corporation", "microsoft onedrive")
	markers = map[string]string{
		".git": "a Git repository", "package.json": "a JavaScript project", "go.mod": "a Go project", "cargo.toml": "a Rust project",
		"pyproject.toml": "a Python project", "requirements.txt": "a Python project", "pom.xml": "a Java project",
		"build.gradle": "a Gradle project", "build.gradle.kts": "a Gradle project", "settings.gradle": "a Gradle project", "settings.gradle.kts": "a Gradle project",
		"cmakelists.txt": "a C++ project", "pubspec.yaml": "a Flutter project", "composer.json": "a PHP project", "gemfile": "a Ruby project",
		"docker-compose.yml": "a Docker project", "project.godot": "a Godot project", "projectsettings": "a Unity project",
	}
)

func set(words string, names ...string) map[string]bool {
	all := map[string]bool{}
	for _, name := range append(strings.Fields(words), names...) {
		all[name] = true
	}
	return all
}

// Marker says what a folder is when something with this name is in it.
func Marker(name string) string {
	if kind := markers[strings.ToLower(name)]; kind != "" {
		return kind
	}
	if strings.EqualFold(filepath.Ext(name), ".sln") || strings.EqualFold(filepath.Ext(name), ".csproj") {
		return "a .NET project"
	}
	return ""
}

func (s *search) unpacked(list []scan.Info) {
	folders := map[string]scan.Info{}
	for _, one := range list {
		if one.IsDir() {
			folders[strings.ToLower(one.Name)] = one
		}
	}
	for _, one := range list {
		name := strings.ToLower(one.Name)
		if one.IsDir() || kinds.OfName(name) != kinds.Archives {
			continue
		}
		name = strings.TrimSuffix(strings.TrimSuffix(name, filepath.Ext(name)), ".tar")
		if folder, ok := folders[name]; ok {
			s.add("unpacked", some, one, folder)
		}
	}
}

func (s *search) versions(list []scan.Info) {
	alike := map[string][]scan.Info{}
	for _, one := range list {
		if stem := Stem(one.Name, one.IsDir()); stem != "" {
			alike[stem] = append(alike[stem], one)
		}
	}
	for _, group := range alike {
		if len(group) > 1 {
			slices.SortFunc(group, func(a, b scan.Info) int { return b.Changed.Compare(a.Changed) })
			s.add("versions", some, group...)
		}
	}
}

var (
	copied  = regexp.MustCompile(`\s*\(\d+\)|[-_. ]*\b(copy( of)?|kopie|backup|bak|old|orig|original|previous|final|latest)\b[-_. ]*\d*`)
	numbers = regexp.MustCompile(`[-_. ]*\b[vrw]?\d+([._-]\d+)*([._-]?(alpha|beta|rc|pre)[._-]?\d*)?\b`)
	edges   = regexp.MustCompile(`^[-_. ]+|[-_. ]+$`)
)

// Stem is a name without what makes a version or a copy of it. Things with the same one belong together.
func Stem(name string, folder bool) string {
	name = strings.ToLower(name)
	ending, kind := "", kinds.Other
	if !folder {
		ending, kind = filepath.Ext(name), kinds.OfName(name)
		name = strings.TrimSuffix(name, ending)
	}
	name = copied.ReplaceAllString(strings.ReplaceAll(name, "_", "-"), "")
	switch kind {
	case kinds.Pictures, kinds.Videos, kinds.Music:
		// Cameras and albums count, so a number is no version there.
	default:
		name = numbers.ReplaceAllString(name, "")
	}
	name = edges.ReplaceAllString(name, "")
	if len(name) < 3 {
		return ""
	}
	return name + ending
}

// Installed tells whether a program with a name like that of a folder is on the computer.
func Installed(folder string, programs []disk.Program) bool {
	wanted := plain(folder)
	if len(wanted) < 3 {
		return true
	}
	for _, program := range programs {
		for _, name := range []string{program.Name, program.Publisher} {
			name = plain(name)
			if name != "" && (strings.Contains(name, wanted) || len(name) > 3 && strings.Contains(wanted, name)) {
				return true
			}
		}
		if program.Folder != "" && strings.Contains(plain(program.Folder), wanted) {
			return true
		}
	}
	return false
}

func plain(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r > 127 {
			return r
		}
		return -1
	}, strings.ToLower(name))
}
