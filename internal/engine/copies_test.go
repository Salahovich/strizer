package engine

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Salahovich/strizer/internal/model"
)

func (w *world) compare() {
	w.Helper()
	if err := w.engine.Compare(context.Background(), w.root); err != nil {
		w.Fatal(err)
	}
}

func TestCopiesAreFindings(t *testing.T) {
	w := newWorld(t)
	keep := w.file("media/film.mp4", big, 50)
	copied := w.file("home/Downloads/film.mp4", big, 50)
	second := w.file("media/film (1).mp4", big, 40)
	apart := w.file("archive/holiday.mp4", big, 30)
	w.scan()
	if _, ok := w.finding("copies"); ok {
		t.Error("copies are known before anybody has compared the files")
	}
	before := w.choice()
	w.compare()
	extra, ok := w.finding("copies")
	if !ok || extra.Verdict != model.Safe || extra.How != model.Recycle || len(extra.Places) != 2 {
		t.Fatalf("%+v", extra)
	}
	for _, place := range extra.Places {
		if place.Path != copied && place.Path != second || place.Stays == nil || place.Stays.Path != keep {
			t.Errorf("%+v", place)
		}
	}
	if other, ok := w.finding("copies-apart"); !ok || other.Verdict != model.Look || len(other.Places) != 1 || other.Places[0].Path != apart {
		t.Errorf("%+v", other)
	}
	// What the person has picked before still means the same.
	if now := w.choice(); now.Revision != before.Revision {
		t.Error("more findings have made the picks old")
	}
	if safe := w.engine.State().Volumes[0].Safe; safe != extra.Size {
		t.Errorf("%d can go safely, want %d", safe, extra.Size)
	}

	// All copies at once are worth a warning, and a changed file saves its copy.
	choice := w.choice()
	choice.Findings = []model.PlacesFrom{{Finding: "copies", Places: []int{0, 1}}, {Finding: "copies-apart", Places: []int{0}}}
	if plan, err := w.engine.Plan(choice); err != nil || len(plan.Last) != 0 || plan.Files != 3 {
		t.Errorf("%+v %v", plan, err)
	}
	choice.Files = []int32{w.id(keep)}
	if plan, err := w.engine.Plan(choice); err != nil || len(plan.Last) != 1 {
		t.Errorf("no warning about the last copy: %+v %v", plan, err)
	}
	choice.Files = nil
	w.file("media/film.mp4", "something else", 0)
	if result, err := w.engine.Clean(context.Background(), choice); err != nil || result.Left != 3 || !there(copied) || !there(second) || !there(apart) {
		t.Errorf("%+v %v", result, err)
	}
}

func TestACopyThatAnotherFindingHasCountsOnce(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the rule for installers is one of Windows")
	}
	w := newWorld(t)
	large := strings.Repeat(big, 6)
	w.file("home/Downloads/setup.exe", large, 90)
	w.file("home/Downloads/setup (1).exe", large, 90)
	w.scan()
	w.compare()
	list, _ := w.engine.Findings(w.root)
	var sum int64
	for _, one := range list {
		if isCopies(one.ID) {
			t.Errorf("counted again: %+v", one)
		}
		sum += one.Size
	}
	volume := w.engine.State().Volumes[0]
	if len(list) == 0 || sum != volume.Safe+volume.Look {
		t.Errorf("%d findings, %d in them, %d of the drive", len(list), sum, volume.Safe+volume.Look)
	}
}

func TestAllDrivesAreReadAndOnOneDevice(t *testing.T) {
	w := newWorld(t)
	w.file("a/one.zip", big, 1)
	other := w.root + string(filepath.Separator) + "a"
	stick := w.root + string(filepath.Separator) + "stick"
	w.engine.volumes = func() []model.Volume {
		return []model.Volume{{ID: w.root, Total: 10}, {ID: other, Total: 20}, {ID: stick, Total: 5, Removable: true}}
	}
	w.engine.devices = func([]model.Volume) []model.Device {
		return []model.Device{{ID: "disk0", Size: 30, Parts: []model.Part{{Volume: w.root}, {Volume: other}}}}
	}
	if err := w.engine.ScanAll(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	state := w.engine.State()
	if len(state.Devices) != 2 || state.Devices[1].Parts[0].Volume != stick {
		t.Errorf("%+v", state.Devices)
	}
	if state.Volumes[0].ScannedAt == 0 || state.Volumes[1].ScannedAt == 0 || state.Volumes[2].ScannedAt != 0 {
		t.Errorf("%+v", state.Volumes)
	}
	if left := w.engine.Uncompared(); len(left) != 2 {
		t.Error("to compare:", left)
	}
	w.engine.Stop("twins", other)
	if left := w.engine.Uncompared(); len(left) != 1 || left[0] != w.root {
		t.Error("compares again what the person has stopped:", left)
	}
}

func TestDeletingDoesNotWaitForAComparison(t *testing.T) {
	w := newWorld(t)
	path := w.file("media/notes.zip", big, 90)
	w.scan()
	ctx, done, err := w.engine.Begin(context.Background(), "twins", w.root)
	if err != nil {
		t.Fatal(err)
	}
	go func() { <-ctx.Done(); done() }()
	choice := w.choice()
	choice.ForGood, choice.Files = true, []int32{w.id(path)}
	end := make(chan error, 1)
	go func() { _, err := w.engine.Clean(context.Background(), choice); end <- err }()
	select {
	case err := <-end:
		if err != nil || there(path) {
			t.Error(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("it waits")
	}
}
