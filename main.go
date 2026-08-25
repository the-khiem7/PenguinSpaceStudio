package main

import (
	"embed"
	"log"
	"os"
	"slices"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if handled, err := runElevatedHelper(os.Args[1:]); handled {
		if err != nil {
			log.Print(err)
		}
		return
	}

	service, err := NewAppService()
	if err != nil {
		log.Fatal(err)
	}
	defer service.Close()

	app := application.New(application.Options{
		Name:        "PenguinSpace",
		Description: "Windows-first developer storage manager",
		Services: []application.Service{
			application.NewService(service),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	preferences := service.Settings()
	backgroundLaunch := slices.Contains(os.Args[1:], "--background") && preferences.KeepRunningInBackground
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "PenguinSpace",
		Width:            1440,
		Height:           900,
		MinWidth:         720,
		MinHeight:        600,
		Hidden:           backgroundLaunch,
		BackgroundColour: application.NewRGB(18, 24, 36),
		URL:              "/",
	})

	var quitting atomic.Bool
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !quitting.Load() && service.backgroundModeEnabled() {
			window.Hide()
			event.Cancel()
		}
	})

	trayMenu := app.Menu.New()
	trayMenu.Add("Show PenguinSpace").OnClick(func(_ *application.Context) { window.Show().Focus() })
	trayMenu.Add("Hide window").OnClick(func(_ *application.Context) { window.Hide() })
	trayMenu.AddSeparator()
	trayMenu.Add("Quit PenguinSpace").OnClick(func(_ *application.Context) {
		quitting.Store(true)
		app.Quit()
	})
	tray := app.SystemTray.New().AttachWindow(window).SetMenu(trayMenu)
	tray.SetTooltip("PenguinSpace · developer storage manager")
	app.OnShutdown(tray.Destroy)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
