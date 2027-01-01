package engine

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/store"
)

func TestTrendsForecastFromSnapshotsAndRecentFiles(t *testing.T) {
	root := t.TempDir()
	drive := filepath.Join(root, "drive")
	if err := os.MkdirAll(filepath.Join(drive, "Projects"), 0o700); err != nil {
		t.Fatal(err)
	}
	// Write a recent 12 MB file so recent-file detection picks it up.
	big := make([]byte, 12<<20)
	if err := os.WriteFile(filepath.Join(drive, "Projects", "bundle.bin"), big, 0o600); err != nil {
		t.Fatal(err)
	}

	const gb = int64(1 << 30)
	total, free := 100*gb, 20*gb // 80 GB used
	eng, err := Open(Options{
		Folder: filepath.Join(root, "data"),
		Places: disk.Places{Home: root},
		Volumes: func() []model.Volume {
			return []model.Volume{{ID: drive, Name: "Data", Total: total, Free: free}}
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Seed 4 days of snapshots growing +2 GB/day (74 -> 76 -> 78 -> 80 GB today).
	now := time.Now()
	for daysAgo, usedGB := range map[int]int64{3: 74, 2: 76, 1: 78} {
		at := now.AddDate(0, 0, -daysAgo)
		if err := eng.store.AddSizes(drive, store.Sizes{
			At:    at.UnixMilli(),
			Total: total,
			Used:  usedGB * gb,
			Free:  total - usedGB*gb,
		}); err != nil {
			t.Fatal(err)
		}
	}

	if err := eng.Scan(context.Background(), drive); err != nil {
		t.Fatal(err)
	}

	trends := eng.Trends()
	if len(trends) != 1 {
		t.Fatalf("expected 1 volume trend, got %d", len(trends))
	}
	tr := trends[0]
	if tr.RateSource != "snapshots" {
		t.Fatalf("expected snapshots rate source, got %q", tr.RateSource)
	}
	if len(tr.Points) != 4 {
		t.Fatalf("expected 4 points, got %d", len(tr.Points))
	}
	// ~2 GB/day growth -> ~5 days to 90% (90 GB) and ~10 days to 100% (100 GB).
	if tr.DailyRate < gb || tr.DailyRate > 3*gb {
		t.Fatalf("expected ~2 GB/day rate, got %d", tr.DailyRate)
	}
	if tr.DaysToWarn < 4 || tr.DaysToWarn > 6 {
		t.Fatalf("expected ~5 days to 90%%, got %d", tr.DaysToWarn)
	}
	if tr.DaysToFull < 9 || tr.DaysToFull > 11 {
		t.Fatalf("expected ~10 days to full, got %d", tr.DaysToFull)
	}
	if len(tr.RecentFiles) != 1 || tr.RecentFiles[0].Name != "bundle.bin" {
		t.Fatalf("expected bundle.bin in recent files, got %+v", tr.RecentFiles)
	}
}
