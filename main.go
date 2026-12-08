package main

import (
	"embed"
	"flag"
	"log"
	"sync/atomic"

	inzoneapp "github.com/Arkanista/OpenINZONE/internal/app"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed frontend/public/inzone-assets/resources/app_notify_icon.png
var appIcon []byte

func main() {
	startInTray := flag.Bool("tray", false, "Start minimized in the system tray")
	flag.Parse()

	service := inzoneapp.NewService()
	var quitting atomic.Bool

	app := application.New(application.Options{
		Name:        "OpenINZONE",
		Description: "Linux GUI controller for Sony INZONE headsets",
		Icon:        appIcon,
		Services: []application.Service{
			application.NewService(service),
			application.NewService(notifications.New()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "OpenINZONE",
		Width:            780,
		Height:           860,
		MinWidth:         660,
		MinHeight:        620,
		Hidden:           *startInTray,
		BackgroundColour: application.NewRGB(13, 13, 16),
		URL:              "/",
		Linux: application.LinuxWindow{
			Icon: appIcon,
		},
	})

	var tray interface{ Stop() }
	quitApp := func() {
		if quitting.Swap(true) {
			return
		}
		if tray != nil {
			tray.Stop()
		}
		app.Quit()
	}

	hideToTray := func(event *application.WindowEvent) {
		if quitting.Load() {
			return
		}
		if !service.ShouldCloseToTray() {
			quitApp()
			return
		}
		mainWindow.Hide()
		event.Cancel()
	}
	mainWindow.RegisterHook(events.Linux.WindowDeleteEvent, hideToTray)
	mainWindow.RegisterHook(events.Common.WindowClosing, hideToTray)

	tray = startTray(app, mainWindow, service, appIcon, quitApp)
	defer func() {
		if tray != nil {
			tray.Stop()
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
