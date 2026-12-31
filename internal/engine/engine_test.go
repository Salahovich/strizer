package engine

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/model"
)

// world is a drive that is only a folder, with a home in it.
type world struct {
	*testing.T
	root   string
	places disk.Places
	engine *Engine
	// folder is where the engine keeps its files.
	folder string
}

func newWorld(t *testing.T) *world {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	join := filepath.Join
	home := join(root, "home")
	places := disk.Places{
		Home: home, Local: join(home, "AppData", "Local"), Roaming: join(home, "AppData", "Roaming"),
		Downloads: join(home, "Downloads"), Windows: join(root, "Windows"), ProgramData: join(root, "ProgramData"),
		Programs: []string{join(root, "Program Files")}, Drive: root,
	}
	w := &world{T: t, root: root, places: places, folder: t.TempDir()}
	w.engine, err = Open(Options{Folder: w.folder, Places: places, Volumes: func() []model.Volume { return []model.Volume{{ID: root}} }})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// file writes one that was last changed some days ago.
func (w *world) file(path, content string, days int) string {
	w.Helper()
	path = filepath.Join(w.root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		w.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		w.Fatal(err)
	}
	at := time.Now().AddDate(0, 0, -days)
	if err := os.Chtimes(path, at, at); err != nil {
		w.Fatal(err)
	}
	return path
}

func (w *world) scan() {
	w.Helper()
	if err := w.engine.Scan(context.Background(), w.root); err != nil {
		w.Fatal(err)
	}
}

func (w *world) id(path string) int32 {
	w.Helper()
	_, id, err := w.engine.At(path)
	if err != nil {
		w.Fatal(path, err)
	}
	return id
}

func (w *world) choice() model.Choice {
	return model.Choice{Volume: w.root, Revision: w.engine.results[w.root].revision}
}

func (w *world) finding(id string) (model.Finding, bool) {
	list, err := w.engine.Findings(w.root)
	if err != nil {
		w.Fatal(err)
	}
	at := slices.IndexFunc(list, func(f model.Finding) bool { return f.ID == id })
	if at < 0 {
		return model.Finding{}, false
	}
	return list[at], true
}

func there(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

var big = strings.Repeat("strizer ", 300_000)

func TestCleaningOnlyTakesWhatWasChosen(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the places are those of Windows")
	}
	w := newWorld(t)
	old := w.file("home/AppData/Local/Temp/old/a.bin", big, 9)
	fresh := w.file("home/AppData/Local/Temp/fresh.bin", big, 0)
	mixed := w.file("home/AppData/Local/Temp/mixed/new.bin", big, 0)
	w.file("home/AppData/Local/Temp/mixed/old.bin", big, 9)
	settings := w.file("home/AppData/Roaming/Chat/settings.json", "{}", 9)
	cache := w.file("home/AppData/Roaming/Chat/Cache/data_1", big, 0)
	w.file("home/AppData/Roaming/Chat/GPUCache/data_1", big, 0)
	notCache := w.file("home/AppData/Roaming/Photos/Cache/mine.jpg", big, 9)
	w.scan()

	temp, ok := w.finding("temp")
	if !ok || temp.Verdict != model.Safe || temp.Files != 1 {
		t.Fatalf("temporary files: %+v", temp)
	}
	apps, ok := w.finding("apps")
	if !ok || len(apps.Places) != 1 || filepath.Base(apps.Places[0].Path) != "Chat" {
		t.Fatalf("caches of apps: %+v", apps)
	}
	choice := w.choice()
	choice.Findings = []model.PlacesFrom{{Finding: "temp", Places: []int{0}}, {Finding: "apps", Places: []int{0}}}
	result, err := w.engine.Clean(context.Background(), choice)
	if err != nil || result.Left != 0 || result.Files != 3 || result.Recycled != 0 || result.Freed < 3*int64(len(big)) {
		t.Fatalf("%+v %v", result, err)
	}
	for path, stays := range map[string]bool{old: false, cache: false, fresh: true, mixed: true, settings: true, notCache: true} {
		if there(path) != stays {
			t.Errorf("%s: there %v, want %v", path, !stays, stays)
		}
	}
	if _, ok := w.finding("temp"); ok {
		t.Error("the finding is still in the list")
	}
	if past := w.engine.History(); len(past) != 2 {
		t.Errorf("history: %+v", past)
	}
	// The numbers belong to a list that is old now.
	if _, err := w.engine.Clean(context.Background(), choice); err != ErrOld {
		t.Errorf("an old choice: %v", err)
	}
}

func TestProjectsAreOnlyOfferedWhenLeftAlone(t *testing.T) {
	w := newWorld(t)
	module := func(project string, days int, more ...string) string {
		w.file(project+"/package.json", "{}", days)
		return w.file(project+"/node_modules/left/index.js", big+big+big+big+big+big+big+big+big+big, 0)
	}
	module("code/old", 100)
	module("code/busy", 3)
	w.file("code/loose/node_modules/x/index.js", big+big+big+big+big+big+big+big+big+big, 100)
	module("Program Files/tool", 300)
	module("home/.vscode/extensions/one", 300)
	w.scan()
	found, ok := w.finding("modules")
	if !ok || len(found.Places) != 1 || filepath.Base(found.Places[0].Path) != "old" {
		t.Fatalf("%+v", found)
	}
	if found.Verdict != model.Look {
		t.Error("a project is for the person to decide")
	}
}

func TestTwins(t *testing.T) {
	w := newWorld(t)
	keep := w.file("media/film.mp4", big, 50)
	copied := w.file("home/Downloads/film (1).mp4", big, 50)
	w.file("media/other.mp4", strings.Replace(big, "strizer", "STRIZER", 1), 50)
	middle := []byte(big)
	middle[500_000] = '!'
	w.file("media/nearly.mp4", string(middle), 50)
	w.file("Program Files/a/film.mp4", big, 50)
	w.scan()
	if err := w.engine.Compare(context.Background(), w.root); err != nil {
		t.Fatal(err)
	}
	list, err := w.engine.Twins(w.root)
	if err != nil || len(list.Groups) != 1 || len(list.Groups[0].Files) != 2 {
		t.Fatalf("%+v %v", list, err)
	}
	if first := list.Groups[0].Files[0]; !first.Keep || first.Path != keep {
		t.Errorf("keeps %s", first.Path)
	}

	choice := w.choice()
	choice.ForGood = true
	choice.Files = []int32{w.id(keep), w.id(copied)}
	if plan, err := w.engine.Plan(choice); err != nil || len(plan.Last) != 1 {
		t.Errorf("no warning about the last copy: %+v %v", plan, err)
	}

	// The copy that stays is another file by now, so the only good one must not go.
	w.file("media/film.mp4", "something else", 0)
	choice.Files = []int32{w.id(copied)}
	if result, err := w.engine.Clean(context.Background(), choice); err != nil || result.Left != 1 || !there(copied) {
		t.Errorf("%+v %v", result, err)
	}
}

func TestWhatHasChangedSinceTheScanStays(t *testing.T) {
	w := newWorld(t)
	path := w.file("media/notes.zip", big, 90)
	w.scan()
	w.file("media/notes.zip", big+"more", 0)
	choice := w.choice()
	choice.ForGood, choice.Files = true, []int32{w.id(path)}
	if result, err := w.engine.Clean(context.Background(), choice); err != nil || result.Left != 1 || !there(path) {
		t.Errorf("%+v %v", result, err)
	}
}

func TestProtectedFilesAreRefused(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the places are those of Windows")
	}
	w := newWorld(t)
	system := w.file("Windows/System32/kernel.dll", big, 900)
	key := w.file("home/.ssh/id_ed25519", big, 900)
	w.scan()
	choice := w.choice()
	choice.ForGood = true
	choice.Files = []int32{w.id(system), w.id(key), w.id(filepath.Dir(key)), w.id(w.places.Home), w.id(w.places.Windows)}
	result, err := w.engine.Clean(context.Background(), choice)
	if err != nil || result.Files != 0 || !there(system) || !there(key) {
		t.Fatalf("%+v %v", result, err)
	}
	if _, err := w.engine.Advise("Tester", tip(model.Safe, system)); err == nil {
		t.Error("an agent may recommend to delete a part of Windows")
	}
}

func TestSizesAddUp(t *testing.T) {
	w := newWorld(t)
	w.file("a/one.zip", big, 1)
	path := w.file("a/b/two.mp4", big, 1)
	if err := os.Link(path, filepath.Join(w.root, "a", "again.mp4")); err != nil {
		t.Fatal(err)
	}
	w.scan()
	folder, err := w.engine.Folder(w.root, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := int64(2 * len(big)); folder.Self.Size < want || folder.Self.Size > want+64<<10 {
		t.Errorf("a file with two names counts twice: %d, want about %d", folder.Self.Size, want)
	}
	overview, _ := w.engine.Overview(w.root)
	var sum int64
	for _, usage := range overview.Usage {
		sum += usage.Size
	}
	if sum != folder.Self.Size {
		t.Errorf("the kinds are %d, the drive is %d", sum, folder.Self.Size)
	}
}
