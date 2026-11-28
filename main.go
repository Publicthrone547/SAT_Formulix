// Command Formulix is a menu bar app that drills SAT geometry formulas: a
// question with four numbered answers, then a choice of when it comes back.
package main

import (
	"embed"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

//go:embed all:frontend/dist
var assets embed.FS

// version is set at build time (-ldflags "-X main.version=...").
var version = "0.0.0-dev"

const bundleID = "io.github.publicthrone547.formulix"

func main() {
	setupLog()
	e := readEnv()
	notes := notifications.New()
	sh, err := newShell(notes, e)
	if err != nil {
		log.Fatalf("state: %v", err)
	}
	svc := &AppService{sh: sh}

	app := application.New(application.Options{
		Name:        "Formulix",
		Description: "SAT geometry formula trainer",
		Services: []application.Service{
			application.NewService(svc),
			application.NewService(notes),
		},
		Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac: application.MacOptions{
			// A regular app: a Dock icon and Cmd-Tab. Its window opens only
			// when asked (Dock, menu bar, a notification, Cmd-Tab).
			ActivationPolicy: application.ActivationPolicyRegular,
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               bundleID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { go sh.openMain() },
		},
		OnShutdown: sh.shutdown,
	})
	sh.app = app

	sh.main = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "main", Title: "Formulix", URL: "/",
		Width: 1180, Height: 800, MinWidth: 760, MinHeight: 600, Hidden: true,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 38,
			TitleBar:                application.MacTitleBarHiddenInset,
			WindowLevel:             application.MacWindowLevelNormal,
			// When it is opened, the window comes to the Space you are on and
			// stands over the app in front, full-screen apps included, instead
			// of switching to another desktop. It never comes up on its own.
			CollectionBehavior: application.MacWindowCollectionBehaviorMoveToActiveSpace |
				application.MacWindowCollectionBehaviorFullScreenAuxiliary |
				application.MacWindowCollectionBehaviorParticipatesInCycle,
		},
		BackgroundColour: application.NewRGB(14, 16, 20),
	})
	// Closing the window hides it; the app lives in the menu bar.
	sh.main.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		sh.main.Hide()
		e.Cancel()
	})
	sh.main.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) { go sh.refresh() })

	// The panel under the menu bar item: the count, Study now and the
	// reminder controls.
	sh.popover = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "popover", URL: "/#/popover", Width: 340, Height: 500,
		Frameless: true, AlwaysOnTop: true, Hidden: true, DisableResize: true,
		HideOnEscape: true, HideOnFocusLost: true,
		BackgroundColour: application.NewRGB(14, 16, 20),
	})
	sh.popover.OnWindowEvent(events.Common.WindowFocus, func(*application.WindowEvent) { go sh.refresh() })

	sh.tray = app.SystemTray.New()
	sh.buildTray()

	notes.OnNotificationResponse(sh.onNotificationResponse)
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) { go sh.start() })
	app.Event.OnApplicationEvent(events.Common.SystemDidWake, func(*application.ApplicationEvent) { go sh.kickTick() })
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) { go sh.openMain() })

	// A signal from outside (kill, pkill, launchd) ends the app; the state is
	// saved after every change anyway.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	go func() {
		s := <-sig
		log.Printf("signal %v", s)
		sh.shutdown()
		go func() {
			time.Sleep(3 * time.Second)
			os.Exit(0)
		}()
		app.Quit()
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
