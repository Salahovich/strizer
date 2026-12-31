package engine

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Salahovich/strizer/internal/dupes"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/scan"
)

// asked are the devices, and the drives that there were at that time.
type asked struct {
	drives string
	list   []model.Device
}

func drivesOf(volumes []model.Volume) string {
	names := make([]string, len(volumes))
	for i, volume := range volumes {
		names[i] = volume.ID
	}
	return strings.Join(names, "\n")
}

// devicesOf only asks the system again when a drive has come or gone. Each
// drive is on one of them, so that the sums of all devices are those of all drives.
func (e *Engine) devicesOf(volumes []model.Volume) []model.Device {
	drives := drivesOf(volumes)
	e.asking.Lock()
	defer e.asking.Unlock()
	if e.asked.list != nil && e.asked.drives == drives {
		return e.asked.list
	}
	list := []model.Device{}
	if e.devices != nil {
		list = append(list, e.devices(volumes)...)
	}
	known := map[string]bool{}
	for _, device := range list {
		for _, part := range device.Parts {
			known[part.Volume] = true
		}
	}
	for _, volume := range volumes {
		if !known[volume.ID] {
			list = append(list, model.Device{ID: volume.ID, Kind: "other", Size: volume.Total, Parts: []model.Part{{Volume: volume.ID, Size: volume.Total}}})
		}
	}
	e.asked = asked{drives, list}
	return list
}

// Moved tells whether a drive was plugged in or taken out since the last look.
func (e *Engine) Moved() bool {
	drives := drivesOf(e.volumes())
	e.asking.Lock()
	defer e.asking.Unlock()
	return e.asked.list != nil && e.asked.drives != drives
}

// ScanAll reads the drives of all devices. Two drives of one device take turns,
// because a disk that has to move its head back and forth is much slower. What
// was read already is only read again when again is true, and what can be taken
// out is left to the person.
func (e *Engine) ScanAll(ctx context.Context, again bool) error {
	state := e.State()
	wanted := map[string]bool{}
	for _, volume := range state.Volumes {
		wanted[volume.ID] = again && volume.ScannedAt > 0 || volume.ScannedAt == 0 && !volume.Removable
	}
	problems := make([]error, len(state.Devices))
	var group sync.WaitGroup
	for i, device := range state.Devices {
		group.Go(func() {
			for _, part := range device.Parts {
				if !wanted[part.Volume] || ctx.Err() != nil {
					continue
				}
				// The person may have opened it in the meantime, which reads it at once.
				if _, err := e.result(part.Volume); err == nil && !again {
					continue
				}
				// One that is stopped or busy does not keep the others from being read.
				if err := e.Scan(ctx, part.Volume); err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, ErrBusy) {
					problems[i] = cmp.Or(problems[i], err)
				}
			}
		})
	}
	group.Wait()
	return errors.Join(problems...)
}

// Uncompared are the drives whose files were not compared yet. There are none
// while a drive is read, because that is what the person waits for.
func (e *Engine) Uncompared() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	list := []string{}
	for _, one := range e.jobs {
		if one.Kind == "scan" {
			return list
		}
	}
	for volume, r := range e.results {
		if !r.compared && !r.enough && !slices.ContainsFunc(e.jobs, func(one *job) bool { return one.Volume == volume && one.Kind != "review" }) {
			list = append(list, volume)
		}
	}
	slices.Sort(list)
	return list
}

// track keeps one monotonic progress bar across both scan (0..80%) and duplicate check (80..99%).
type track struct {
	volume string
	used   int64
	stage  atomic.Int32 // 0 = scan, 1 = twins
	scan   *scan.Progress
	twins  *dupes.Progress
	ctx    context.Context
	job    *job
	done   func()
	result *result
}

func (t *track) look(j *model.Job) {
	total := max(t.used, 10_000)
	j.Total = total
	if t.stage.Load() == 0 {
		frac := 0.0
		if t.used > 0 {
			frac = min(0.98, float64(t.scan.Bytes.Load())/float64(t.used))
		}
		j.Files, j.Place = t.scan.Files.Load(), t.scan.Place()
		j.Bytes = int64(float64(total) * 0.80 * frac)
		return
	}
	frac := min(0.99, t.twins.Part())
	j.Files, j.Place = t.twins.Files.Load(), ""
	j.Bytes = int64(float64(total) * (0.80 + 0.19*frac))
}

func (e *Engine) startTrack(ctx context.Context, volume string, fallback int64) (*track, error) {
	used := usedSpace(volume)
	if used <= 0 {
		used = max(fallback, 10_000)
	}
	t := &track{volume: volume, used: used, scan: &scan.Progress{}, twins: &dupes.Progress{}}
	jobCtx, one, done, err := e.beginJob(ctx, "scan", volume, t.look)
	if err != nil {
		return nil, err
	}
	t.ctx, t.job, t.done = jobCtx, one, done
	return t, nil
}

// ScanComplete scans a single drive and compares its duplicates in one continuous job.
func (e *Engine) ScanComplete(ctx context.Context, volume string) error {
	t, err := e.startTrack(ctx, volume, 0)
	if err != nil {
		return err
	}
	defer t.done()
	r, err := e.scanDrive(t.ctx, volume, t.scan, 0)
	if err != nil {
		return err
	}
	t.stage.Store(1)
	e.setJobKind(t.job, "twins")
	if err := e.compareResult(t.ctx, r, t.twins, 0); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	e.EvaluateAlerts(time.Now())
	return nil
}

// ScanAllComplete scans all internal drives (or rescans scanned drives when again is true)
// and compares their duplicates with upfront jobs so progress is monotonic and never flashes
// partial totals before finishing.
func (e *Engine) ScanAllComplete(ctx context.Context, again bool) error {
	state := e.State()
	byVolume := map[string]model.Volume{}
	wanted := map[string]bool{}
	for _, v := range state.Volumes {
		byVolume[v.ID] = v
		wanted[v.ID] = again && v.ScannedAt > 0 || v.ScannedAt == 0 && !v.Removable
	}
	// Reserve all jobs upfront so the total progress denominator never jumps mid-scan.
	tracks := map[string]*track{}
	order := []string{}
	for _, device := range state.Devices {
		for _, part := range device.Parts {
			if !wanted[part.Volume] {
				continue
			}
			if _, err := e.result(part.Volume); err == nil && !again {
				continue
			}
			v := byVolume[part.Volume]
			t, err := e.startTrack(ctx, part.Volume, max(0, v.Total-v.Free))
			if err != nil {
				continue
			}
			tracks[part.Volume] = t
			order = append(order, part.Volume)
		}
	}
	defer func() {
		for _, t := range tracks {
			t.done()
		}
	}()
	problems := make([]error, len(state.Devices))
	var group sync.WaitGroup
	for i, device := range state.Devices {
		group.Go(func() {
			for _, part := range device.Parts {
				t := tracks[part.Volume]
				if t == nil {
					continue
				}
				if t.ctx.Err() != nil {
					t.done()
					continue
				}
				r, err := e.scanDrive(t.ctx, part.Volume, t.scan, 0)
				if err != nil {
					t.done()
					if !errors.Is(err, context.Canceled) && !errors.Is(err, ErrBusy) {
						problems[i] = cmp.Or(problems[i], err)
					}
					continue
				}
				t.result = r
				t.stage.Store(1)
				e.setJobKind(t.job, "twins")
			}
		})
	}
	group.Wait()
	// Compare duplicates sequentially after scans so disk I/O stays smooth.
	for _, volume := range order {
		t := tracks[volume]
		if t == nil || t.result == nil {
			continue
		}
		if t.ctx.Err() == nil {
			if err := e.compareResult(t.ctx, t.result, t.twins, 0); err != nil && !errors.Is(err, context.Canceled) {
				problems = append(problems, err)
			}
		}
		t.done()
	}
	e.EvaluateAlerts(time.Now())
	return errors.Join(problems...)
}
