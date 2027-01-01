// Package engine owns what is known about the drives. It knows nothing about
// the window, so it can be tested alone.
package engine

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Salahovich/strizer/internal/clean"
	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/store"
)

// Problems that a person can read.
var (
	ErrNotScanned = errors.New("Scan this drive first.")
	ErrBusy       = errors.New("Strizer is still busy with this drive.")
	ErrOld        = errors.New("The drive has changed in between. Look at the list again.")
	ErrGone       = errors.New("It is not there any more.")
)

// Engine can be used by many at once.
type Engine struct {
	places   disk.Places
	guard    *clean.Guard
	store    *store.Store
	version  string
	volumes  func() []model.Volume
	devices  func([]model.Volume) []model.Device
	programs func() []disk.Program
	// elevate deletes what only an administrator can, after Windows has asked the person.
	elevate func(names []string) error
	// changed is called after every change of the state.
	changed func()
	// onAlert is called when a drive crosses a storage threshold.
	onAlert func(model.Alert)

	mu       sync.Mutex
	settings model.Settings
	results  map[string]*result
	jobs     []*job
	alerts   []model.Alert
	silenced map[string]time.Time
	revision int

	// judging lets only one at a time change what is found on a drive.
	judging sync.Mutex
	asking  sync.Mutex
	asked   asked
}

type job struct {
	model.Job
	cancel context.CancelFunc
	// ended is closed when it is over.
	ended chan struct{}
	// look brings the numbers up to date.
	look func(*model.Job)
}

// Options are what an engine needs. Tests have their own drives and places.
type Options struct {
	Folder  string
	Version string
	Places  disk.Places
	Volumes func() []model.Volume
	// Devices are what the drives are on. Without it, each drive is a device of its own.
	Devices func([]model.Volume) []model.Device
	// Programs are those of this computer, unless something else is given.
	Programs func() []disk.Program
	// Elevate is for what only an administrator can delete. Without it, that stays.
	Elevate func(names []string) error
	Changed func()
	OnAlert func(model.Alert)
}

// Open begins with the settings of the last time, and without a scan.
func Open(o Options) (*Engine, error) {
	kept, err := store.Open(o.Folder)
	if err != nil {
		return nil, err
	}
	if o.Changed == nil {
		o.Changed = func() {}
	}
	if o.Programs == nil {
		o.Programs = disk.Programs
	}
	return &Engine{
		programs: o.Programs, elevate: o.Elevate, onAlert: o.OnAlert,
		places: o.Places, guard: clean.NewGuard(o.Places, o.Folder), store: kept, version: o.Version,
		volumes: o.Volumes, devices: o.Devices, changed: o.Changed, settings: kept.Settings(),
		results: map[string]*result{}, alerts: []model.Alert{}, silenced: map[string]time.Time{},
	}, nil
}

// State is what the window shows all the time.
func (e *Engine) State() model.State {
	volumes := e.volumes()
	devices := e.devicesOf(volumes)
	e.mu.Lock()
	defer e.mu.Unlock()
	state := model.State{
		Volumes: volumes, Devices: devices, Jobs: []model.Job{}, Alerts: slices.Clone(e.alerts),
		Settings: e.settings, Version: e.version,
	}
	if state.Alerts == nil {
		state.Alerts = []model.Alert{}
	}
	for i := range volumes {
		if r := e.results[volumes[i].ID]; r != nil {
			volumes[i].ScannedAt, volumes[i].Revision = r.tree.At.UnixMilli(), r.revision
			volumes[i].Safe, volumes[i].Look = r.safe, r.look
			volumes[i].Compared, volumes[i].Opinions = r.compared, r.undecided()
		}
	}
	for _, j := range e.jobs {
		if j.look != nil {
			j.look(&j.Job)
		}
		state.Jobs = append(state.Jobs, j.Job)
	}
	return state
}

// begin allows one job of a kind for a drive, and nothing else while files are deleted.
func (e *Engine) begin(ctx context.Context, kind, volume string, look func(*model.Job)) (context.Context, func(), error) {
	ctx, _, done, err := e.beginJob(ctx, kind, volume, look)
	return ctx, done, err
}

func (e *Engine) beginJob(ctx context.Context, kind, volume string, look func(*model.Job)) (context.Context, *job, func(), error) {
	e.mu.Lock()
	for _, other := range e.jobs {
		if other.Volume == volume && (other.Kind == kind || kind != "review" && other.Kind != "review") {
			e.mu.Unlock()
			return nil, nil, nil, ErrBusy
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	one := &job{Job: model.Job{Kind: kind, Volume: volume}, cancel: cancel, look: look, ended: make(chan struct{})}
	e.jobs = append(e.jobs, one)
	e.mu.Unlock()
	e.changed()
	var once sync.Once
	return ctx, one, func() {
		once.Do(func() {
			cancel()
			e.mu.Lock()
			e.jobs = slices.DeleteFunc(e.jobs, func(other *job) bool { return other == one })
			e.mu.Unlock()
			close(one.ended)
			e.changed()
		})
	}, nil
}

func (e *Engine) setJobKind(one *job, kind string) {
	e.mu.Lock()
	one.Kind = kind
	e.mu.Unlock()
	e.changed()
}

// Begin is for a job that somebody else does, such as an agent.
func (e *Engine) Begin(ctx context.Context, kind, volume string) (context.Context, func(), error) {
	return e.begin(ctx, kind, volume, nil)
}

// Busy tells whether something runs that needs the window to be told how far it is.
func (e *Engine) Busy() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.jobs) > 0
}

// Stop ends the jobs of a kind. The files are not compared again by themselves after that.
func (e *Engine) Stop(kind, volume string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if r := e.results[volume]; r != nil && kind == "twins" {
		r.enough = true
	}
	for _, one := range e.jobs {
		if one.Kind == kind && one.Volume == volume {
			one.cancel()
		}
	}
}

// running is a job of a kind for a drive, or nil.
func (e *Engine) running(kind, volume string) *job {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, one := range e.jobs {
		if one.Kind == kind && one.Volume == volume {
			return one
		}
	}
	return nil
}

// Settings are a copy.
func (e *Engine) Settings() model.Settings {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.settings
}

// SaveSettings also looks again at what a new choice changes.
func (e *Engine) SaveSettings(settings model.Settings) error {
	settings.UnusedDays = min(max(settings.UnusedDays, 7), 3650)
	settings.TwinSize = min(max(settings.TwinSize, 1<<10), 1<<40)
	if settings.WatchMinutes == 0 {
		settings.WatchMinutes = 60
	}
	settings.WatchMinutes = min(max(settings.WatchMinutes, 15), 1440)
	settings.AlertFullPercent = min(max(settings.AlertFullPercent, 0), 99)
	settings.AlertCleanGB = min(max(settings.AlertCleanGB, 0), 500)
	if err := e.store.SaveSettings(settings); err != nil {
		return err
	}
	e.mu.Lock()
	again := settings.UnusedDays != e.settings.UnusedDays
	compare := settings.TwinSize != e.settings.TwinSize
	e.settings = settings
	results := []*result{}
	for _, r := range e.results {
		results = append(results, r)
		if compare {
			r.compared, r.enough = false, false
		}
	}
	e.mu.Unlock()
	if again {
		for _, r := range results {
			e.judge(r)
		}
	}
	e.EvaluateAlerts(time.Now())
	e.changed()
	return nil
}

func (e *Engine) result(volume string) (*result, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if r := e.results[volume]; r != nil {
		return r, nil
	}
	return nil, ErrNotScanned
}

// LastReviews are the last ones of agents, one for each drive.
func (e *Engine) LastReviews() map[string]model.Review { return e.store.Reviews() }

// KeepReview saves one for later.
func (e *Engine) KeepReview(review model.Review) error { return e.store.SaveReview(review) }

// Programs are those that are installed.
func (e *Engine) Programs() []disk.Program { return e.programs() }

// History is what was deleted, with partition inferred for older entries that predate Volume.
func (e *Engine) History() []model.Past {
	past := e.store.Past()
	volumes := e.volumes()
	for i := range past {
		if past[i].Volume != "" {
			continue
		}
		best := ""
		title := strings.ToLower(past[i].Title)
		for _, v := range volumes {
			root := strings.ToLower(v.ID)
			if strings.HasPrefix(title, root) && len(v.ID) > len(best) {
				best = v.ID
			}
		}
		if best != "" {
			past[i].Volume = best
		}
	}
	return past
}

// ForgetHistory empties it.
func (e *Engine) ForgetHistory() error { return e.store.ForgetPast() }

func milli(at time.Time) int64 { return max(0, at.UnixMilli()) }
