package leads

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/scan"
)

func TestStemsOfVersions(t *testing.T) {
	for _, same := range [][2]string{
		{"Shop-Setup-0.1.0.exe", "Shop-Setup-0.2.0.exe"}, {"report.pdf", "report (1).pdf"}, {"report.zip", "report - Copy.zip"},
		{"studio-ui", "studio-ui-w2"}, {"data_backup", "data"}, {"node-v18.2.0-x64.msi", "node-v20.1.0-x64.msi"}, {"dump-2024-01-02.sql", "dump-2025-03-04.sql"},
	} {
		folder := filepath.Ext(same[0]) == ""
		if a, b := Stem(same[0], folder), Stem(same[1], folder); a != b || a == "" {
			t.Errorf("%q and %q: %q and %q", same[0], same[1], a, b)
		}
	}
	for _, other := range [][2]string{{"DJI_0412.mov", "DJI_0413.mov"}, {"photos.zip", "videos.zip"}, {"a1.bin", "a2.bin"}} {
		if a, b := Stem(other[0], false), Stem(other[1], false); a == b && a != "" {
			t.Errorf("%q and %q are the same", other[0], other[1])
		}
	}
}

func TestInstalled(t *testing.T) {
	programs := []disk.Program{{Name: "Visual Studio Code 1.99", Publisher: "Microsoft Corporation"}, {Name: "GIMP 3.0", Folder: `C:\Program Files\GIMP 3`}}
	for folder, want := range map[string]bool{"GIMP": true, "Visual Studio Code": true, "Blender Foundation": false, "OldChat": false} {
		if Installed(folder, programs) != want {
			t.Errorf("%s: not %v", folder, want)
		}
	}
}

func TestLeads(t *testing.T) {
	root := t.TempDir()
	make := func(path string, days int) {
		path = filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte{}, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(path, 60<<20); err != nil {
			t.Fatal(err)
		}
		at := time.Now().AddDate(0, 0, -days)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	make("work/app-1.0.zip", 9)
	make("work/app-2.0.zip", 3)
	make("work/fonts.zip", 9)
	make("work/fonts/a.bin", 9)
	make("shop/package.json", 9)
	make("shop/dist/bundle.bin", 9)
	make("home/Local/OldChat/data.bin", 9)
	make("home/Local/GIMP/data.bin", 9)
	make("work/crash.dmp", 9)
	tree, err := scan.Run(t.Context(), root, &scan.Progress{})
	if err != nil {
		t.Fatal(err)
	}
	if tree.Info(0).Alloc == 0 {
		t.Skip("files without content take no space on this drive")
	}
	places := disk.Places{Local: filepath.Join(root, "home", "Local")}
	found := map[string][]string{}
	for _, lead := range Look(Input{
		Tree: tree, Kind: kinds.Sort(tree, places), Places: places, Programs: []disk.Program{{Name: "GIMP 3"}},
		Known: func(scan.ID) bool { return false }, Now: time.Now(),
	}) {
		for _, id := range lead.IDs {
			found[lead.Kind] = append(found[lead.Kind], tree.Name(id))
		}
	}
	for kind, want := range map[string][]string{
		"versions": {"app-2.0.zip", "app-1.0.zip"}, "unpacked": {"fonts.zip", "fonts"}, "output": {"dist"}, "leftovers": {"OldChat"}, "dumps": {"crash.dmp"},
	} {
		if !slices.Equal(found[kind], want) {
			t.Errorf("%s: %v, want %v", kind, found[kind], want)
		}
	}
}
