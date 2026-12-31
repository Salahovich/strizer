package engine

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Salahovich/strizer/internal/model"
)

func TestScanAndCompareAreDeterministic(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("uses Windows rule paths")
	}
	w := newWorld(t)
	// Hardlinks crossing between a rule folder and a normal folder used to pick
	// whichever goroutine visited first.
	a := w.file("home/AppData/Local/Temp/old-a.bin", big, 10)
	b := w.file("home/AppData/Local/Temp/old-b.bin", big, 10)
	if err := os.MkdirAll(filepath.Join(w.root, "keep"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(a, filepath.Join(w.root, "keep", "a-link.bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(b, filepath.Join(w.root, "zzz", "b-link.bin")); err != nil {
		if err := os.MkdirAll(filepath.Join(w.root, "zzz"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(b, filepath.Join(w.root, "zzz", "b-link.bin")); err != nil {
			t.Fatal(err)
		}
	}
	// Duplicates and multiple findings of equal size.
	w.file("media/video.mp4", big, 40)
	w.file("home/Downloads/video (1).mp4", big, 40)
	w.file("archive/copy.mp4", big, 35)
	w.file("home/AppData/Local/go-build/item.o", big, 5)

	type snap struct {
		safe, look int64
		ids        string
	}
	take := func() snap {
		if err := w.engine.ScanComplete(context.Background(), w.root); err != nil {
			t.Fatal(err)
		}
		v := w.engine.State().Volumes[0]
		list, err := w.engine.Findings(w.root)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, f := range list {
			b.WriteString(f.ID)
			b.WriteByte(':')
			for _, p := range f.Places {
				b.WriteString(p.Path)
				b.WriteByte(',')
			}
			b.WriteByte(';')
		}
		return snap{safe: v.Safe, look: v.Look, ids: b.String()}
	}
	first := take()
	if first.safe == 0 || first.look == 0 {
		t.Fatalf("expected findings, got %+v", first)
	}
	for i := range 8 {
		got := take()
		if got != first {
			t.Fatalf("run %d differed:\n got: %+v\nwant: %+v", i+1, got, first)
		}
	}
}

func TestBackgroundMonitorThresholdsAndDismissal(t *testing.T) {
	w := newWorld(t)
	var notified []model.Alert
	free := int64(5 << 30)
	total := int64(100 << 30)
	w.engine.volumes = func() []model.Volume {
		return []model.Volume{{ID: w.root, Total: total, Free: free}}
	}
	w.engine.onAlert = func(a model.Alert) { notified = append(notified, a) }
	w.file("home/AppData/Local/Temp/old.bin", big, 10)

	// Gentle scan runs cleanly and populates results.
	if err := w.engine.ScanGentle(context.Background(), w.root); err != nil {
		t.Fatal(err)
	}
	// 95% full crosses the default 90% threshold.
	now := time.Now()
	fresh := w.engine.EvaluateAlerts(now)
	if len(fresh) != 1 || fresh[0].Kind != "full" || fresh[0].UsedPct != 95 {
		t.Fatalf("expected full alert, got %+v", fresh)
	}
	if len(notified) != 1 {
		t.Fatalf("expected 1 notification, got %d", len(notified))
	}
	// Evaluating again does not re-notify.
	if again := w.engine.EvaluateAlerts(now.Add(time.Minute)); len(again) != 0 {
		t.Fatalf("should not re-notify: %+v", again)
	}
	// Dismissing hides the alert and silences it during cooldown.
	w.engine.DismissAlert(fresh[0].ID)
	if len(w.engine.State().Alerts) != 0 {
		t.Fatal("alert still active after dismiss")
	}
	if again := w.engine.EvaluateAlerts(now.Add(time.Hour)); len(again) != 0 {
		t.Fatalf("silenced alert fired early: %+v", again)
	}
	// Once free space recovers, the silence resets so a future drop alerts again.
	free = 40 << 30
	w.engine.EvaluateAlerts(now.Add(2 * time.Hour))
	free = 5 << 30
	if refired := w.engine.EvaluateAlerts(now.Add(3 * time.Hour)); len(refired) != 1 {
		t.Fatalf("expected alert to fire again after recovery, got %+v", refired)
	}
	// Turning monitoring off clears alerts.
	s := w.engine.Settings()
	s.Monitor = false
	if err := w.engine.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	if len(w.engine.State().Alerts) != 0 {
		t.Fatal("alerts should clear when Monitor is false")
	}
}

func TestAiFindingsNeverDuplicateRulesFindings(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("uses Windows rule paths")
	}
	w := newWorld(t)
	tempFile := w.file("home/AppData/Local/Temp/old.bin", big, 10)
	tempDir := filepath.Dir(tempFile)
	hiber := w.file("hiberfil.sys", big, 10)
	dupKeep := w.file("media/film.mp4", big, 40)
	dupCopy := w.file("home/Downloads/film (1).mp4", big, 40)
	novel := w.file("projects/old-export.zip", big+"unique-novel-export", 40)
	_ = dupKeep
	w.scan()

	// 1. Direct rule file refused.
	if _, err := w.engine.Advise("Claude Code", tip(model.Safe, tempFile)); err == nil {
		t.Error("AI was allowed to recommend a file already in rules")
	}
	// 2. Parent folder whose contents are claimed by an inside:true rule refused.
	if _, err := w.engine.Advise("Claude Code", tip(model.Look, tempDir)); err == nil {
		t.Error("AI was allowed to recommend Temp folder already covered by rules")
	}
	// 3. Better kept rule file refused even with verdict=keep.
	if _, err := w.engine.Advise("Claude Code", tip(model.Keep, hiber)); err == nil {
		t.Error("AI was allowed to duplicate a Better kept rule")
	}
	// 4. Novel file accepted.
	if _, err := w.engine.Advise("Claude Code", tip(model.Look, novel)); err != nil {
		t.Fatalf("novel file refused: %v", err)
	}
	// 5. Opinion saved before duplicate comparison disappears once duplicates rule covers it.
	if _, err := w.engine.Advise("Claude Code", tip(model.Look, dupCopy)); err != nil {
		t.Fatalf("expected pre-compare opinion to save: %v", err)
	}
	if err := w.engine.Compare(context.Background(), w.root); err != nil {
		t.Fatal(err)
	}
	ops, err := w.engine.Opinions(w.root)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) != 1 || ops[0].Paths[0] != novel {
		t.Fatalf("expected only novel AI opinion after rules cover duplicate, got %+v", ops)
	}
}
