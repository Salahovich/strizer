// Package structure has no code, only tests that keep the project in order.
package structure

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	root = "../.."
	// most is how many lines a file may have. One that needs more has more than one job.
	most = 350
)

// ours calls do with each file of the project with one of these endings.
func ours(t *testing.T, folder string, endings []string, do func(name string, content []byte)) {
	t.Helper()
	skipped := []string{".git", ".task", "bin", "bindings", "dist", "node_modules", "testdata"}
	err := filepath.WalkDir(filepath.Join(root, folder), func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if slices.Contains(skipped, entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !slices.Contains(endings, filepath.Ext(name)) {
			return nil
		}
		content, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, name)
		do(filepath.ToSlash(relative), content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestNoFileIsTooLong(t *testing.T) {
	endings := []string{".go", ".ts", ".tsx", ".js", ".mjs", ".css", ".html", ".md", ".nsi"}
	ours(t, ".", endings, func(name string, content []byte) {
		if lines := bytes.Count(content, []byte("\n")); lines > most {
			t.Errorf("%s has %d lines, more than %d", name, lines, most)
		}
	})
}

// The engine can run without a window, and only the outer packages know Wails.
func TestTheEngineDoesNotKnowTheWindow(t *testing.T) {
	outer := []string{"internal/app"}
	ours(t, "internal", []string{".go"}, func(name string, content []byte) {
		folder := path.Dir(name)
		if slices.Contains(outer, folder) || folder == "internal/structure" {
			return
		}
		for _, forbidden := range []string{`"github.com/wailsapp/`, `/internal/app"`} {
			if bytes.Contains(content, []byte(forbidden)) {
				t.Errorf("%s imports %s", name, strings.Trim(forbidden, `"`))
			}
		}
	})
}

// Agents only look and advise. What they reach has no way to change a file of the person.
func TestAgentsCannotReachAnythingThatDeletes(t *testing.T) {
	never := map[string][]string{
		"internal/desk":   {`/internal/clean"`, `"os"`, `"os/exec"`, `"syscall"`, `"golang.org/x/sys`},
		"internal/agent":  {`/internal/clean"`, `/internal/engine"`},
		"internal/review": {`/internal/clean"`, `/internal/engine"`},
		"internal/leads":  {`/internal/clean"`, `"os"`, `"os/exec"`},
	}
	seen := 0
	ours(t, "internal", []string{".go"}, func(name string, content []byte) {
		for _, forbidden := range never[path.Dir(name)] {
			if !strings.HasSuffix(name, "_test.go") && bytes.Contains(content, []byte(forbidden)) {
				t.Errorf("%s imports %s", name, strings.Trim(forbidden, `"`))
			}
		}
		if name != "internal/desk/desk.go" {
			return
		}
		_, after, _ := strings.Cut(string(content), "type Drives interface {")
		reach, _, _ := strings.Cut(after, "\n}")
		for _, line := range regexp.MustCompile(`(?m)^\t([A-Z]\w*)\(`).FindAllStringSubmatch(reach, -1) {
			seen++
			if !slices.Contains(harmless, line[1]) {
				t.Errorf("agents can reach %s. Make sure that it changes no file, then add it here", line[1])
			}
		}
	})
	if seen != len(harmless) {
		t.Errorf("agents reach %d calls of the engine, not %d", seen, len(harmless))
	}
}

// harmless are the calls of the engine that agents can reach. None of them changes a file on a drive.
var harmless = strings.Fields(`Settings State Scan Compare Overview Findings Programs Leads Describe LookClosely Cover
	Folder Large Twins At Advise DismissBefore LastReviews KeepReview`)

// What a folder of the interface may use besides itself. Pages use shared parts, never the other way around.
var layers = map[string][]string{
	"lib":      {"backend"},
	"backend":  {"lib"},
	"icons":    {"lib", "backend"},
	"ui":       {"lib", "backend", "icons"},
	"files":    {"lib", "backend", "icons", "ui"},
	"overview": {"lib", "backend", "icons", "ui", "clean", "agents"},
	"clean":    {"lib", "backend", "icons", "ui"},
	"explore":  {"lib", "backend", "icons", "ui", "files"},
	"settings": {"lib", "backend", "icons", "ui", "agents"},
	"agents":   {"lib", "backend", "icons", "ui"},
	"history":  {"lib", "backend", "icons", "ui"},
	"trends":   {"lib", "backend", "icons", "ui"},
	"app":      {"lib", "backend", "icons", "ui", "overview", "explore", "trends", "agents", "history", "settings"},
}

func TestTheInterfaceKeepsItsLayers(t *testing.T) {
	const source = "frontend/src/"
	imported := regexp.MustCompile(`from '(\.[^']*)'`)
	ours(t, source, []string{".ts", ".tsx"}, func(name string, content []byte) {
		folder, _, inFolder := strings.Cut(strings.TrimPrefix(name, source), "/")
		if !inFolder || strings.Contains(name, ".test.") {
			return
		}
		allowed, known := layers[folder]
		if !known {
			t.Errorf("the folder of %s has no place among the layers", name)
			return
		}
		for _, match := range imported.FindAllSubmatch(content, -1) {
			other, _, _ := strings.Cut(strings.TrimPrefix(path.Join(path.Dir(name), string(match[1])), source), "/")
			if other != folder && !slices.Contains(allowed, other) {
				t.Errorf("%s must not use %s", name, other)
			}
		}
	})
}
