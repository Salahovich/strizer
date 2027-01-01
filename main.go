// Strizer finds what fills a drive and helps to delete the right things. This
// file opens the window; the interface lives in frontend, and the engine in internal.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"

	"github.com/Salahovich/strizer/internal/agent"
	"github.com/Salahovich/strizer/internal/app"
	"github.com/Salahovich/strizer/internal/clean"
	"github.com/Salahovich/strizer/internal/disk"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// id is the name of Strizer for other programs.
const id = "com.salahovich.strizer"

//go:embed all:frontend/dist
var assets embed.FS

// The version is only written there.
//
//go:embed frontend/package.json
var details []byte

func main() {
	cache, err := os.UserCacheDir()
	check(err)
	settings, err := os.UserConfigDir()
	check(err)
	program, err := os.Executable()
	check(err)
	var project struct{ Version string }
	check(json.Unmarshal(details, &project))
	cache = filepath.Join(cache, "Strizer")
	if name, yes := agent.Started(os.Args[1:]); yes {
		check(agent.New(cache, name).Run(context.Background(), project.Version))
		return
	}
	if len(os.Args) == 3 && os.Args[1] == clean.AdminFlag {
		check(clean.AsAdministrator(disk.Here(), os.Args[2]))
		return
	}
	notifier := notifications.New()
	service, err := app.New(filepath.Join(settings, "Strizer"), cache, program, project.Version, notifier)
	check(err)

	var window *application.WebviewWindow
	var shown atomic.Bool
	hidden := slices.Contains(os.Args[1:], "--hidden")
	quitting := slices.Contains(os.Args[1:], "--quit")
	show := func() {
		if window != nil {
			shown.Store(true)
			window.Show()
			window.UnMinimise()
			window.Focus()
		}
	}
	var strizer *application.App
	strizer = application.New(application.Options{
		Name:        "Strizer",
		Description: "Storage optimizer",
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Services:    []application.Service{application.NewService(notifier), application.NewService(service)},
		Windows:     application.WindowsOptions{AdditionalBrowserArgs: browserArguments()},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: id,
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if slices.Contains(data.Args, "--quit") {
					strizer.Quit()
					return
				}
				show()
			},
		},
	})
	if quitting {
		return
	}
	notifier.OnNotificationResponse(func(notifications.NotificationResult) { show() })
	window = strizer.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Strizer",
		Width:            1180,
		Height:           780,
		MinWidth:         820,
		MinHeight:        520,
		Frameless:        true,
		BackgroundColour: application.NewRGB(10, 10, 10),
		URL:              "/",
		Hidden:           hidden,
	})
	if hidden {
		go service.QuitWhenForgotten(shown.Load)
	}
	service.SetHidden(func() bool { return window != nil && !window.IsVisible() })
	check(strizer.Run())
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
