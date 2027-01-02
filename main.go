package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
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

//go:embed packaging/linux/99-openinzone.rules
var embeddedUdevRules string

func main() {
	startInTray := flag.Bool("tray", false, "Start minimized in the system tray")
	windowOnly := flag.Bool("window-only", false, "Run only the GUI window (spawned on demand by the tray host)")
	showVersion := flag.Bool("version", false, "Print version and exit")
	statusJSON := flag.Bool("status-json", false, "Print live device status JSON snapshot and exit")
	setAncMode := flag.String("set-anc", "", "Set ANC/Ambient mode (anc, ambient, custom, off) and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("OpenINZONE %s\n", inzoneapp.AppVersion)
		return
	}

	var wailsApp *application.App
	service := inzoneapp.NewServiceWithEmitter(func(name string, payload any) {
		if wailsApp != nil {
			wailsApp.Event.Emit(name, payload)
		}
	})
	service.SetUdevRules(embeddedUdevRules)

	if *statusJSON {
		st := service.RefreshPlasmoidStatus(false)
		raw, err := json.Marshal(st)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(string(raw))
		return
	}

	if *setAncMode != "" {
		canonical, err := service.SetAmbientByName(*setAncMode)
		resp := map[string]any{"ok": err == nil, "via": "probe", "mode": canonical}
		if err != nil {
			resp["error"] = err.Error()
		}
		raw, _ := json.Marshal(resp)
		fmt.Println(string(raw))
		if err != nil {
			os.Exit(1)
		}
		return
	}

	if !*windowOnly {
		guard, primary, err := acquireSingleInstance(!*startInTray)
		if err != nil {
			log.Printf("single-instance lock warning: %v", err)
		} else if !primary {
			log.Println("OpenINZONE is already running")
			return
		}
		defer guard.Release()

		if runTrayHost(*startInTray, service, appIcon) {
			return
		}
	}

	var quitting atomic.Bool

	wailsApp = application.New(application.Options{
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
			DisableQuitOnLastWindowClosed: !*windowOnly,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	mainWindow := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "OpenINZONE",
		Width:            800,
		Height:           940,
		MinWidth:         660,
		MinHeight:        620,
		Hidden:           *startInTray && !*windowOnly,
		BackgroundColour: application.NewRGB(13, 13, 16),
		URL:              "/",
		Linux: application.LinuxWindow{
			Icon: appIcon,
		},
	})

	if *windowOnly {
		stopWindowIPC := startWindowControlServer(func() {
			application.InvokeAsync(func() {
				mainWindow.Show().Focus()
			})
		})
		defer stopWindowIPC()

		onWindowClose := func(_ *application.WindowEvent) {
			if quitting.Swap(true) {
				return
			}
			if !service.ShouldCloseToTray() {
				notifyRunningInstance(inzoneapp.SocketPath(), "QUIT\n")
			}
		}
		mainWindow.RegisterHook(events.Linux.WindowDeleteEvent, onWindowClose)
		mainWindow.RegisterHook(events.Common.WindowClosing, onWindowClose)
	} else {
		var tray interface{ Stop() }
		quitApp := func() {
			if quitting.Swap(true) {
				return
			}
			if tray != nil {
				tray.Stop()
			}
			service.ClearStatusSnapshot()
			wailsApp.Quit()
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

		showWin := func() {
			application.InvokeAsync(func() {
				mainWindow.Show().Focus()
			})
		}
		toggleWin := func() {
			application.InvokeAsync(func() {
				if mainWindow.IsVisible() {
					mainWindow.Hide()
					return
				}
				mainWindow.Show().Focus()
			})
		}
		tray = startTray(service, appIcon, showWin, toggleWin, quitApp)
		defer func() {
			if tray != nil {
				tray.Stop()
			}
			service.ClearStatusSnapshot()
		}()
	}

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
