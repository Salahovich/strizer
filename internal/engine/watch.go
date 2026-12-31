package engine

import (
	"context"
	"fmt"
	"math"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/strizer/internal/dupes"
	"github.com/Salahovich/strizer/internal/kinds"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/scan"
)

const (
	// watchSpaceTick checks disk free space lightly without scanning files.
	watchSpaceTick = 5 * time.Minute
	// alertCooldown prevents repeating a dismissed alert for the same drive too soon.
	alertCooldown = 6 * time.Hour
	// gentleScanWorkers keeps background scanning light on CPU and disk I/O.
	gentleScanWorkers  = 2
	gentleDupesWorkers = 1
)

// Watch runs gently in the background while Strizer is running. It periodically checks
// disk fullness and runs a low-concurrency normal scan (never heavy threads, never AI)
// to alert the user when a drive crosses configured thresholds.
func (e *Engine) Watch(ctx context.Context) {
	ticker := time.NewTicker(watchSpaceTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		settings := e.Settings()
		if !settings.Monitor {
			e.EvaluateAlerts(time.Now())
			continue
		}
		e.watchStep(ctx, settings)
	}
}

func (e *Engine) watchStep(ctx context.Context, settings model.Settings) {
	now := time.Now()
	// First check free-space thresholds instantly via OS volume info.
	e.EvaluateAlerts(now)
	if e.Busy() {
		return
	}
	interval := time.Duration(max(15, settings.WatchMinutes)) * time.Minute
	state := e.State()
	// Scan internal drives sequentially with low concurrency if stale or over fullness threshold.
	for _, v := range state.Volumes {
		if ctx.Err() != nil || e.Busy() {
			return
		}
		if v.Removable || v.Total <= 0 {
			continue
		}
		due := v.ScannedAt == 0 || now.Sub(time.UnixMilli(v.ScannedAt)) >= interval
		usedPct := percentUsed(v.Total, v.Free)
		urgent := settings.AlertFullPercent > 0 && usedPct >= settings.AlertFullPercent &&
			(v.ScannedAt == 0 || now.Sub(time.UnixMilli(v.ScannedAt)) >= 15*time.Minute)
		if !due && !urgent {
			continue
		}
		_ = e.ScanGentle(ctx, v.ID)
		e.EvaluateAlerts(time.Now())
	}
}

// ScanGentle runs a low-concurrency normal scan + duplicate check on one drive without
// showing a foreground progress bar or spawning heavy threads. Never runs AI.
func (e *Engine) ScanGentle(ctx context.Context, volume string) error {
	if e.Busy() {
		return ErrBusy
	}
	tree, err := scan.RunWith(ctx, volume, &scan.Progress{}, gentleScanWorkers)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	r := &result{volume: volume, tree: tree, kind: kinds.Sort(tree, e.places)}
	e.compare(r)
	e.judge(r)
	// Run gentle single-threaded duplicate comparison before committing so numbers stay complete.
	if groups, err := dupes.FindWith(ctx, r.tree, r.kind, e.places, e.Settings().TwinSize, &dupes.Progress{}, gentleDupesWorkers); err == nil {
		r.twins, r.compared = groups, true
		e.sum(r, e.take(r, r.findings), false)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	e.mu.Lock()
	// Do not overwrite if a foreground job started on this drive while we worked.
	busy := slices.ContainsFunc(e.jobs, func(j *job) bool { return j.Volume == volume && j.Kind != "review" })
	if !busy {
		r.remember(e.store.Opinions(volume))
		e.results[volume] = r
	}
	e.mu.Unlock()
	if !busy {
		e.changed()
	}
	go debug.FreeOSMemory()
	return nil
}

// EvaluateAlerts checks all internal drives against configured thresholds and updates active alerts.
func (e *Engine) EvaluateAlerts(now time.Time) []model.Alert {
	settings := e.Settings()
	if !settings.Monitor {
		e.mu.Lock()
		had := len(e.alerts) > 0
		e.alerts = []model.Alert{}
		e.mu.Unlock()
		if had {
			e.changed()
		}
		return nil
	}
	state := e.State()
	active := map[string]model.Alert{}
	for _, v := range state.Volumes {
		if v.Removable || v.Total <= 0 {
			continue
		}
		if alert, ok := checkVolumeThreshold(v, settings, now); ok {
			active[alert.ID] = alert
		}
	}

	e.mu.Lock()
	prev := map[string]model.Alert{}
	for _, a := range e.alerts {
		prev[a.ID] = a
	}
	// Clear silence for any alert whose condition has resolved.
	for id := range e.silenced {
		if _, still := active[id]; !still {
			delete(e.silenced, id)
		}
	}
	next := make([]model.Alert, 0, len(active))
	var fresh []model.Alert
	changed := false
	for _, v := range state.Volumes {
		for _, kind := range []string{"full", "clean"} {
			id := v.ID + ":" + kind
			alert, ok := active[id]
			if !ok {
				continue
			}
			if until, muted := e.silenced[id]; muted && now.Before(until) {
				continue
			}
			old, existed := prev[id]
			if existed {
				// Preserve original timestamp, refresh live numbers.
				alert.At = old.At
				if old.Title != alert.Title || old.Detail != alert.Detail || old.Safe != alert.Safe || old.Free != alert.Free {
					changed = true
				}
			} else {
				fresh = append(fresh, alert)
				changed = true
			}
			next = append(next, alert)
		}
	}
	if len(next) != len(e.alerts) {
		changed = true
	}
	e.alerts = next
	notify := e.onAlert
	e.mu.Unlock()

	if changed {
		e.changed()
	}
	if notify != nil {
		for _, alert := range fresh {
			notify(alert)
		}
	}
	return fresh
}

// DismissAlert hides an alert and silences it until the cooldown passes or the drive recovers.
func (e *Engine) DismissAlert(id string) {
	e.mu.Lock()
	e.alerts = slices.DeleteFunc(e.alerts, func(a model.Alert) bool { return a.ID == id })
	e.silenced[id] = time.Now().Add(alertCooldown)
	e.mu.Unlock()
	e.changed()
}

func checkVolumeThreshold(v model.Volume, s model.Settings, now time.Time) (model.Alert, bool) {
	usedPct := percentUsed(v.Total, v.Free)
	name := shortDrive(v.ID)
	if s.AlertFullPercent > 0 && usedPct >= s.AlertFullPercent {
		detail := fmt.Sprintf("Only %s free left", humanBytes(v.Free))
		if v.Safe > 0 {
			detail = fmt.Sprintf("%s free — %s is safe to delete", humanBytes(v.Free), humanBytes(v.Safe))
		}
		return model.Alert{
			ID: v.ID + ":full", Volume: v.ID, Kind: "full",
			Title:   fmt.Sprintf("%s is %d%% full", name, usedPct),
			Detail:  detail,
			UsedPct: usedPct, Free: v.Free, Safe: v.Safe, At: now.UnixMilli(),
		}, true
	}
	if s.AlertCleanGB > 0 && v.ScannedAt > 0 && v.Safe >= int64(s.AlertCleanGB)<<30 {
		return model.Alert{
			ID: v.ID + ":clean", Volume: v.ID, Kind: "clean",
			Title:   fmt.Sprintf("%s safe to delete on %s", humanBytes(v.Safe), name),
			Detail:  fmt.Sprintf("%s free of %s — review and free up space", humanBytes(v.Free), humanBytes(v.Total)),
			UsedPct: usedPct, Free: v.Free, Safe: v.Safe, At: now.UnixMilli(),
		}, true
	}
	return model.Alert{}, false
}

func percentUsed(total, free int64) int {
	if total <= 0 {
		return 0
	}
	pct := int(math.Round(float64(total-free) * 100 / float64(total)))
	return min(100, max(0, pct))
}

func shortDrive(id string) string {
	return strings.TrimSuffix(id, `\`)
}

func humanBytes(n int64) string {
	const kb, mb, gb, tb = 1 << 10, 1 << 20, 1 << 30, 1 << 40
	switch {
	case n >= tb:
		return fmt.Sprintf("%.1f TB", float64(n)/tb)
	case n >= gb:
		return fmt.Sprintf("%.1f GB", float64(n)/gb)
	case n >= mb:
		return fmt.Sprintf("%.0f MB", float64(n)/mb)
	case n >= kb:
		return fmt.Sprintf("%.0f KB", float64(n)/kb)
	default:
		return fmt.Sprintf("%d B", n)
	}
}
