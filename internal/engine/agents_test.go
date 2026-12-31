package engine

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Salahovich/strizer/internal/model"
)

func tip(verdict model.Verdict, paths ...string) model.Tip {
	return model.Tip{Title: "Something", Paths: paths, Verdict: verdict, Why: "  It looks\nuseless. ", Certain: true}
}

func TestAgentsOnlyAdvise(t *testing.T) {
	w := newWorld(t)
	path := w.file("media/raw.mov", big, 200)
	other := w.file("media/second.mov", big, 200)
	w.scan()
	if _, err := w.engine.Advise("Tester", tip(model.Look, path, other)); err != nil {
		t.Fatal(err)
	}
	list, err := w.engine.Opinions(w.root)
	if err != nil || len(list) != 1 || list[0].Why != "It looks useless." || len(list[0].Files) != 2 || !there(path) {
		t.Fatalf("%+v %v", list, err)
	}
	if _, err := w.engine.Advise("Tester", tip(model.Look, filepath.Dir(path))); err == nil {
		t.Error("the same file can count twice")
	}
	if _, err := w.engine.Advise("Tester", tip(model.Keep, path)); err != nil {
		t.Error("an agent cannot change its mind:", err)
	}
	// Another start of Strizer has the same folder, and nothing else.
	again, err := Open(Options{Folder: w.folder, Places: w.places, Volumes: w.engine.volumes})
	if err != nil {
		t.Fatal(err)
	}
	w.engine = again
	w.scan()
	if list, _ := w.engine.Opinions(w.root); len(list) != 1 || list[0].Verdict != model.Keep || list[0].Files[0].Path != path {
		t.Errorf("after a restart: %+v", list)
	}
	if err := w.engine.DismissBefore(w.root, "Tester", time.Now().Add(time.Second)); err != nil || w.engine.State().Volumes[0].Opinions != 0 {
		t.Error("the opinion is still there", err)
	}
}

func TestRashAdviceIsTempered(t *testing.T) {
	w := newWorld(t)
	w.file("work/shop/.git/config", big, 400)
	w.file("work/shop/main.bin", big, 400)
	w.file("home/AppData/Roaming/Chat/messages.db", big, 400)
	for path, reason := range map[string]string{
		w.file("films/wedding.mov", big, 900):                                      "only the owner",
		filepath.Join(w.root, "work"):                                              "Git repository",
		w.file("build/today.bin", big, 0):                                          "last two days",
		w.file("machines/linux.vhdx", big, 400):                                    "virtual machine",
		filepath.Join(w.root, "home", "AppData", "Roaming", "Chat"):                "an app keeps its data",
		filepath.Dir(w.file("exports/holiday/a.jpg", strings.Repeat(big, 6), 400)): "pictures",
		w.file("old/engine-1.0.bin", big, 400):                                     "",
	} {
		w.scan()
		note, err := w.engine.Advise("Tester", tip(model.Safe, path))
		if runtime.GOOS != "windows" && strings.Contains(path, "AppData") {
			continue
		}
		if err != nil || (reason == "") != (note == "") || !strings.Contains(note, reason) {
			t.Errorf("%s: %q %v", path, note, err)
		}
	}
	guess := tip(model.Safe, filepath.Join(w.root, "old", "engine-1.0.bin"))
	guess.Certain = false
	if note, err := w.engine.Advise("Tester", guess); err != nil || !strings.Contains(note, "not certain") {
		t.Error(note, err)
	}
}

func TestCoverGrowsWithWhatWasOpened(t *testing.T) {
	w := newWorld(t)
	huge := strings.Repeat(big, 50)
	w.file("a/b/one.bin", huge, 9)
	w.file("c/two.bin", huge, 9)
	w.scan()
	opened := map[int32]bool{}
	before, _, err := w.engine.Cover(w.root, opened)
	if err != nil || before != 0 {
		t.Fatal(before, err)
	}
	opened[0] = true
	_, left, _ := w.engine.Cover(w.root, opened)
	if len(left) != 2 {
		t.Fatalf("left: %+v", left)
	}
	opened[w.id(filepath.Join(w.root, "c"))] = true
	half, _, _ := w.engine.Cover(w.root, opened)
	if half < 0.49 || half > 0.51 {
		t.Error("covered", half)
	}
	if _, err := w.engine.Advise("Tester", tip(model.Look, filepath.Join(w.root, "a"))); err != nil {
		t.Fatal(err)
	}
	if all, left, _ := w.engine.Cover(w.root, opened); all != 1 || len(left) != 0 {
		t.Error("covered", all, left)
	}
}

func TestLookClosely(t *testing.T) {
	w := newWorld(t)
	w.file("shop/package.json", "{}", 9)
	path := w.file("shop/dist/shop-1.0.zip", big, 800)
	w.file("shop/dist/shop-2.0.zip", big, 9)
	w.scan()
	c, err := w.engine.LookClosely(path)
	if err != nil || len(c.Beside) != 1 || c.Beside[0].Name != "shop-2.0.zip" || !strings.Contains(c.In, "JavaScript") || c.Ages[3] == 0 {
		t.Errorf("%+v %v", c, err)
	}
}
