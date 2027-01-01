package engine

import (
	"cmp"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/scan"
	"github.com/Salahovich/strizer/internal/store"
)

const (
	recentWindowDays = 30
	mostRecentFiles  = 15
	maxForecastDays  = 3650
	minRecentFile    = 10 << 20 // 10 MB
)

// Trends builds storage growth trajectories, forecasts, and recent heavy drivers per drive.
func (e *Engine) Trends() []model.VolumeTrend {
	volumes := e.volumes()
	now := time.Now()
	list := make([]model.VolumeTrend, 0, len(volumes))
	for _, v := range volumes {
		if v.Total <= 0 {
			continue
		}
		list = append(list, e.trendOf(v, now))
	}
	return list
}

func (e *Engine) trendOf(v model.Volume, now time.Time) model.VolumeTrend {
	used := max(0, v.Total-v.Free)
	snaps := e.store.AllSizes(v.ID)
	e.mu.Lock()
	r := e.results[v.ID]
	var safe, look, since int64
	var grown []model.Growth
	if r != nil {
		safe, look, since = r.safe, r.look, r.since
		grown = append([]model.Growth{}, r.grown...)
	}
	e.mu.Unlock()
	if grown == nil {
		grown = []model.Growth{}
	}

	points := buildPoints(v, used, snaps, now)
	rate, source, weekChange, baseAt := computeRate(points, used, now)
	if since == 0 {
		since = baseAt
	}

	recentFiles := []model.File{}
	var recentBytes int64
	if r != nil {
		recentFiles, recentBytes = e.recentActivity(r, now)
	}
	if source == "none" && recentBytes > 0 {
		rate = recentBytes / recentWindowDays
		source = "recent"
		weekChange = rate * 7
		if since == 0 {
			since = now.AddDate(0, 0, -recentWindowDays).UnixMilli()
		}
	}

	daysToWarn := estimateDays(used, v.Total*9/10, rate)
	daysToFull := estimateDays(used, v.Total, rate)
	proj30 := clampUsed(used+rate*30, v.Total)
	proj90 := clampUsed(used+rate*90, v.Total)
	gain := 0
	if rate > 0 && safe > 0 {
		gain = min(maxForecastDays, int(math.Round(float64(safe)/float64(rate))))
	}

	return model.VolumeTrend{
		Volume:         v.ID,
		Name:           v.Name,
		Total:          v.Total,
		Used:           used,
		Free:           v.Free,
		Safe:           safe,
		Look:           look,
		Points:         points,
		DailyRate:      rate,
		RateSource:     source,
		WeekChange:     weekChange,
		Since:          since,
		DaysToWarn:     daysToWarn,
		DaysToFull:     daysToFull,
		Projected30:    proj30,
		Projected90:    proj90,
		RunwayGainDays: gain,
		Grown:          grown,
		RecentFiles:    recentFiles,
	}
}

// buildPoints turns daily snapshots + current live reading into a chronological curve.
// Older snapshots without a stored Used field are reconstructed from top-level folder deltas.
func buildPoints(v model.Volume, currentUsed int64, snaps []store.Sizes, now time.Time) []model.TrendPoint {
	latestTopSum := int64(0)
	if len(snaps) > 0 {
		latestTopSum = topLevelSum(v.ID, snaps[len(snaps)-1].Folders)
	}
	todayKey := now.Format("2006-01-02")
	points := make([]model.TrendPoint, 0, len(snaps)+1)
	for _, s := range snaps {
		dayKey := time.UnixMilli(s.At).Format("2006-01-02")
		if dayKey == todayKey {
			continue
		}
		total := v.Total
		if s.Total > 0 {
			total = s.Total
		}
		used := s.Used
		if used <= 0 {
			delta := topLevelSum(v.ID, s.Folders) - latestTopSum
			used = clampUsed(currentUsed+delta, total)
		}
		points = append(points, model.TrendPoint{
			At: s.At, Used: used, Total: total, Free: max(0, total-used),
		})
	}
	points = append(points, model.TrendPoint{
		At: now.UnixMilli(), Used: currentUsed, Total: v.Total, Free: v.Free,
	})
	return points
}

// topLevelSum sums only direct children of volume root so nested folders are never double-counted.
func topLevelSum(volume string, folders map[string]int64) int64 {
	root := filepath.Clean(volume)
	if !strings.HasSuffix(root, string(filepath.Separator)) {
		root += string(filepath.Separator)
	}
	var sum int64
	for path, size := range folders {
		rel := strings.TrimPrefix(filepath.Clean(path), root)
		if rel != "" && rel != filepath.Clean(path) && !strings.ContainsRune(rel, filepath.Separator) {
			sum += size
		}
	}
	return sum
}

func computeRate(points []model.TrendPoint, currentUsed int64, now time.Time) (rate int64, source string, weekChange int64, since int64) {
	if len(points) < 2 {
		return 0, "none", 0, 0
	}
	first := points[0]
	spanDays := float64(points[len(points)-1].At-first.At) / float64(24*time.Hour/time.Millisecond)
	if spanDays < 0.25 {
		return 0, "none", 0, first.At
	}

	// Ordinary least-squares regression of Used (bytes) against days since first snapshot.
	n := float64(len(points))
	var sumX, sumY, sumXX, sumXY float64
	for _, p := range points {
		x := float64(p.At-first.At) / float64(24*time.Hour/time.Millisecond)
		y := float64(p.Used)
		sumX += x
		sumY += y
		sumXX += x * x
		sumXY += x * y
	}
	denom := n*sumXX - sumX*sumX
	if denom > 0 {
		rate = int64(math.Round((n*sumXY - sumX*sumY) / denom))
	}

	weekCutoff := now.AddDate(0, 0, -7).UnixMilli()
	base := first
	for _, p := range points[:len(points)-1] {
		if p.At <= weekCutoff {
			base = p
		}
	}
	weekChange = currentUsed - base.Used
	return rate, "snapshots", weekChange, base.At
}

func estimateDays(used, target, rate int64) int {
	if used >= target {
		return 0
	}
	if rate <= 0 {
		return -1
	}
	days := int(math.Ceil(float64(target-used) / float64(rate)))
	if days > maxForecastDays {
		return -1
	}
	return days
}

func clampUsed(used, total int64) int64 {
	return min(max(0, used), total)
}

func (e *Engine) recentActivity(r *result, now time.Time) ([]model.File, int64) {
	cutoff := now.AddDate(0, 0, -recentWindowDays)
	type entry struct {
		id    scan.ID
		alloc int64
	}
	var found []entry
	var totalBytes int64
	r.tree.Each(func(id scan.ID, _, alloc int64, flags scan.Flags) {
		if flags.Has(scan.Dir) || flags.Has(scan.Cloud) || alloc < 1<<20 {
			return
		}
		k := kinds.Key(r.kind[id])
		if k == "system" || k == "bin" {
			return
		}
		info := r.tree.Info(id)
		if info.Changed.Before(cutoff) {
			return
		}
		totalBytes += alloc
		if alloc >= minRecentFile {
			found = append(found, entry{id: id, alloc: alloc})
		}
	})
	slices.SortFunc(found, func(a, b entry) int { return cmp.Compare(b.alloc, a.alloc) })
	limit := min(len(found), mostRecentFiles)
	e.mu.Lock()
	defer e.mu.Unlock()
	list := make([]model.File, 0, limit)
	for _, one := range found[:limit] {
		if r.tree.Valid(one.id) {
			list = append(list, e.describe(r, r.tree.Info(one.id)))
		}
	}
	return list, totalBytes
}
