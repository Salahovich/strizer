// Package app connects the engine to the window. It decides nothing itself.
package app

import (
	"context"
	"errors"
	"io"
	"log"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/Salahovich/strizer/internal/agent"
	"github.com/Salahovich/strizer/internal/clean"
	"github.com/Salahovich/strizer/internal/desk"
	"github.com/Salahovich/strizer/internal/disk"
	"github.com/Salahovich/strizer/internal/engine"
	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/review"
	"github.com/Salahovich/strizer/internal/update"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// Service has the calls that the interface can make. The TypeScript side is
// frontend/src/backend/engine.ts.
type Service struct {
	engine   *engine.Engine
	desk     *desk.Desk
	apps     *agent.Apps
	updater  *update.Updater
	notifier *notifications.NotificationService
	hidden   func() bool
	// cache is the folder of the socket and of the agents that work for Strizer.
	cache string
	door  io.Closer
	// dirty wakes the one who tells the window about changes.
	dirty chan struct{}
	// fresh wakes the one who compares files.
	fresh chan struct{}
	stop  context.CancelFunc
	life  context.Context
	// asked is when the window has asked for the last analysis.
	asked atomic.Int64
}

// New keeps the settings in folder, and what is not worth a backup in cache.
func New(folder, cache, program, version string, notifier *notifications.NotificationService) (*Service, error) {
	s := &Service{cache: cache, notifier: notifier, dirty: make(chan struct{}, 1), fresh: make(chan struct{}, 1)}
	s.life, s.stop = context.WithCancel(context.Background())
	var err error
	s.engine, err = engine.Open(engine.Options{
		Folder: folder, Version: version, Places: disk.Here(), Volumes: disk.Volumes, Devices: disk.Devices,
		Elevate: clean.Elevate, Changed: s.changed, OnAlert: s.alert,
	})
	if err != nil {
		return nil, err
	}
	s.desk = desk.New(s.engine, s.changed)
	s.apps = agent.NewApps(cache, program, agent.Here())
	s.updater = s.newUpdater(program, version)
	return s, nil
}

// ServiceStartup is called by Wails before the window opens, and only in the Strizer that stays.
func (s *Service) ServiceStartup(context.Context, application.ServiceOptions) (err error) {
	go s.tell()
	go s.compare()
	go s.engine.Watch(s.life)
	go s.updater.Watch(s.life)
	if s.door, err = agent.Listen(s.cache, s.desk.Answer); err != nil {
		// Everything else works without agents.
		log.Println("agents cannot reach Strizer:", err)
	}
	return nil
}

func (s *Service) alert(a model.Alert) {
	if s.notifier == nil || !s.engine.Settings().NotifyDesktop {
		return
	}
	if err := s.notifier.SendNotification(notifications.NotificationOptions{
		ID: a.ID, Title: a.Title, Body: a.Detail,
	}); err != nil {
		log.Println("could not show storage alert:", err)
	}
}

// ServiceShutdown is called by Wails when the app quits.
func (s *Service) ServiceShutdown() error {
	s.stop()
	s.updater.ApplyOnQuit()
	if s.door != nil {
		return s.door.Close()
	}
	return nil
}

// forgotten is how long a Strizer without a window waits for the next question.
const forgotten = 30 * time.Minute

// QuitWhenForgotten ends a Strizer that an agent has started, once nobody needs
// it any more. Without a window, the person would not know that it is there.
func (s *Service) QuitWhenForgotten(shown func() bool) {
	pulse := time.NewTicker(time.Minute)
	defer pulse.Stop()
	for {
		select {
		case <-s.life.Done():
			return
		case <-pulse.C:
		}
		if shown() {
			return
		}
		if s.desk.Quiet() > forgotten && !s.engine.Busy() {
			application.Get().Quit()
			return
		}
	}
}

func (s *Service) changed() { wake(s.dirty) }

func wake(who chan struct{}) {
	select {
	case who <- struct{}{}:
	default:
	}
}

// compare looks for duplicates on drives that were read, one after the other.
// It reads many files, so it waits until nobody waits for a scan any more.
func (s *Service) compare() {
	for {
		select {
		case <-s.life.Done():
			return
		case <-s.fresh:
		}
		for _, volume := range s.engine.Uncompared() {
			if err := stopped(s.engine.Compare(s.life, volume)); err != nil && !errors.Is(err, engine.ErrBusy) {
				log.Println("cannot compare files:", err)
			}
		}
	}
}

// tell sends the state after a change, and four times a second while something
// runs. It also notices when a drive is plugged in.
func (s *Service) tell() {
	const pace, rest = 250 * time.Millisecond, 3 * time.Second
	for {
		wait := rest
		if s.engine.Busy() {
			wait = pace
		}
		select {
		case <-s.life.Done():
			return
		case <-s.dirty:
			time.Sleep(20 * time.Millisecond)
		case <-time.After(wait):
			if wait == rest && !s.engine.Moved() {
				continue
			}
		}
		application.Get().Event.Emit("state", s.engine.State())
	}
}

// State is what the window shows all the time.
func (s *Service) State() model.State { return s.engine.State() }

// Scan returns when the drive has been read and duplicates checked. To stop it is no error.
func (s *Service) Scan(volume string) error {
	return stopped(s.engine.ScanComplete(s.life, volume))
}

// ScanAll returns when the drives of all devices have been read and compared.
func (s *Service) ScanAll(again bool) error {
	return stopped(s.engine.ScanAllComplete(s.life, again))
}

// DismissAlert hides an active storage alert.
func (s *Service) DismissAlert(id string) { s.engine.DismissAlert(id) }

// Compare returns when all files have been compared.
func (s *Service) Compare(volume string) error { return stopped(s.engine.Compare(s.life, volume)) }

// Stop ends a job.
func (s *Service) Stop(kind, volume string) { s.engine.Stop(kind, volume) }

func stopped(err error) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

// Overview and the calls below are explained in the engine.
func (s *Service) Overview(volume string) (model.Overview, error)  { return s.engine.Overview(volume) }
func (s *Service) Findings(volume string) ([]model.Finding, error) { return s.engine.Findings(volume) }
func (s *Service) Opinions(volume string) ([]model.Opinion, error) { return s.engine.Opinions(volume) }
func (s *Service) Dismiss(volume, id string) error                 { return s.engine.Dismiss(volume, id) }
func (s *Service) Plan(choice model.Choice) (model.Plan, error)    { return s.engine.Plan(choice) }
func (s *Service) Clean(choice model.Choice) (model.Result, error) {
	defer wake(s.fresh)
	return s.engine.Clean(s.life, choice)
}
func (s *Service) History() []model.Past     { return s.engine.History() }
func (s *Service) ForgetHistory() error      { return s.engine.ForgetHistory() }
func (s *Service) Trends() []model.VolumeTrend { return s.engine.Trends() }
func (s *Service) SaveSettings(settings model.Settings) error {
	defer wake(s.fresh)
	return s.engine.SaveSettings(settings)
}
func (s *Service) Folder(volume string, id int32) (model.Folder, error) {
	return s.engine.Folder(volume, id)
}
func (s *Service) Large(volume string, filter model.Filter) ([]model.File, error) {
	return s.engine.Large(volume, filter)
}

// Show opens the folder of something, with it selected.
func (s *Service) Show(volume string, id int32) error {
	path, err := s.engine.PathOf(volume, id)
	if err != nil {
		return err
	}
	return show(path)
}

// ShowPlace does so for a place of a finding.
func (s *Service) ShowPlace(volume, path string) error {
	if _, _, err := s.engine.At(path); err != nil {
		return err
	}
	return show(path)
}

// Agents is what the settings show about them.
type Agents struct {
	Apps      []agent.App       `json:"apps"`
	Reviewers []review.Reviewer `json:"reviewers"`
	// Steps are what agents did in their own apps.
	Steps []model.Act `json:"steps"`
	// Program and Arguments are for apps that Strizer does not know.
	Program   string   `json:"program"`
	Arguments []string `json:"arguments"`
}

// Agents tells which ones there are, and what they did.
func (s *Service) Agents() Agents {
	return Agents{
		Apps: s.apps.List(), Reviewers: review.Reviewers(), Steps: s.desk.Steps(),
		Program: s.apps.Program(), Arguments: agent.Arguments(""),
	}
}

// Reviews are the last analysis of each drive.
func (s *Service) Reviews() []model.Review { return s.desk.Reviews() }

// Connect adds Strizer to an app with agents, and Disconnect takes it out again.
func (s *Service) Connect(app string) error    { return s.apps.SetUp(app) }
func (s *Service) Disconnect(app string) error { return s.apps.Disconnect(app) }

// Review lets the agent of the settings look at some drives, one after the other,
// because it would mix them up. It returns when the agent is done. How it went is
// in Reviews, also when it went wrong. The time is when the window has asked. A call that arrives
// twice must not cost the person twice.
func (s *Service) Review(volumes []string, note string, at int64) error {
	if s.asked.Swap(at) == at {
		return nil
	}
	settings := s.engine.Settings()
	if !settings.Agents {
		return errors.New("Agents are switched off. You can switch them on in the settings.")
	}
	if s.door == nil {
		return errors.New("Agents cannot reach Strizer right now. Close it, open it again, and try once more.")
	}
	who, err := review.Named(settings.Agent)
	if err != nil {
		return errors.New("Choose an agent in the settings first.")
	}
	// Every drive has its job from the start, so all of them can be stopped at once.
	turns := make([]context.Context, len(volumes))
	for i, volume := range volumes {
		ctx, done, err := s.engine.Begin(s.life, "review", volume)
		if err != nil {
			return err
		}
		defer done()
		turns[i] = ctx
	}
	inTurn(turns, func(i int) {
		s.desk.Begin(volumes[i], who.ID, who.Name, note)
		words, err := s.review(turns[i], who.ID, volumes[i], note)
		s.desk.End(volumes[i], words, err)
	})
	return nil
}

// inTurn does the drives one after the other. Stopping any of them ends the row: the stops
// arrive one by one, and the next drive must not begin before its own stop is here.
func inTurn(turns []context.Context, do func(int)) {
	for i, turn := range turns {
		if turn.Err() != nil {
			return
		}
		do(i)
		if turn.Err() != nil {
			return
		}
	}
}

func (s *Service) review(ctx context.Context, reviewer, volume, note string) (string, error) {
	for _, one := range s.engine.State().Volumes {
		if one.ID == volume && one.ScannedAt == 0 {
			if err := s.engine.Scan(ctx, volume); err != nil {
				return "", err
			}
			wake(s.fresh)
		}
	}
	return review.Run(ctx, reviewer, review.Job{
		Drive: volume, Note: note, Program: s.apps.Program(), Folder: filepath.Join(s.cache, "review"),
		Thinks: func(thought string) { s.desk.Thinks(volume, thought) },
		Spends: func(spent model.Spent) { s.desk.Spends(volume, spent) },
	})
}
