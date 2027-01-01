package app

import (
	"fmt"
	"log"

	"github.com/Salahovich/strizer/internal/model"
	"github.com/Salahovich/strizer/internal/update"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

func (s *Service) newUpdater(program, version string) *update.Updater {
	return update.New(update.Options{
		Current:    version,
		Program:    program,
		CacheDir:   s.cache,
		AutoUpdate: func() bool { return s.engine.Settings().AutoUpdate },
		OnChange: func(status model.UpdateStatus) {
			if a := application.Get(); a != nil {
				a.Event.Emit("update", status)
			}
		},
		OnReady: s.notifyUpdateReady,
	})
}

// SetHidden registers a predicate reporting whether the main window is currently hidden.
func (s *Service) SetHidden(fn func() bool) {
	s.hidden = fn
}

func (s *Service) notifyUpdateReady(version string) {
	if s.notifier == nil || s.hidden == nil || !s.hidden() {
		return
	}
	if err := s.notifier.SendNotification(notifications.NotificationOptions{
		ID:    "strizer-update-" + version,
		Title: fmt.Sprintf("Strizer %s is ready", version),
		Body:  "Installed when you quit",
	}); err != nil {
		log.Println("could not show update notification:", err)
	}
}

// UpdateStatus returns the latest cached update status.
func (s *Service) UpdateStatus() model.UpdateStatus {
	return s.updater.Status()
}

// CheckForUpdate checks the signed feed and downloads any newer verified release.
func (s *Service) CheckForUpdate() model.UpdateStatus {
	return s.updater.Check(s.life)
}

// ApplyUpdate re-verifies SHA-256, launches the silent installer (/S /OPEN), and quits Strizer.
func (s *Service) ApplyUpdate() error {
	if err := s.updater.Apply(true); err != nil {
		return err
	}
	if a := application.Get(); a != nil {
		go a.Quit()
	}
	return nil
}
