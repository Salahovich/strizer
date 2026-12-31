package dupes

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/scan"
)

func TestFindsCopiesAndKeepsTheBestOne(t *testing.T) {
	root := t.TempDir()
	same := bytes.Repeat([]byte("the same "), 60_000)
	// As big as the others, with one other letter where only a full comparison sees it.
	other := bytes.Clone(same)
	other[100_000]++
	for name, content := range map[string][]byte{
		"film.mov": same, "film (1).mov": same, "another.mov": other,
		"shop/node_modules/a/film.mov": same, "tool/.venv/film.mov": same,
		// A game that was unpacked, one with its program above the data, and a repository.
		"games/old/engine.dll": {1}, "games/old/data/b.dat": same, "games/other/play.EXE": {1}, "games/other/rez/a.dat": same,
		"code/.git/HEAD": {1}, "code/assets/film.mov": same,
		// Installers next to each other are no program.
		"installers/setup.exe": bytes.Repeat([]byte{7}, 5000), "installers/setup (1).exe": bytes.Repeat([]byte{7}, 5000),
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tree, err := scan.Run(t.Context(), root, &scan.Progress{})
	if err != nil {
		t.Fatal(err)
	}
	groups, err := Find(t.Context(), tree, make([]uint8, tree.Len()), disk.Places{}, 1000, &Progress{})
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 || len(groups[0].Files) != 2 || len(groups[1].Files) != 2 {
		t.Fatalf("found %v", groups)
	}
	if name := tree.Info(groups[0].Files[0]).Name; name != "film.mov" {
		t.Errorf("wants to keep %s", name)
	}
	if name := tree.Info(groups[1].Files[0]).Name; name != "setup.exe" {
		t.Errorf("wants to keep %s", name)
	}
}
