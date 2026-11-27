package main

import (
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// Snapshot is what the window renders (grows with the core).
type Snapshot struct {
	Version string `json:"version"`
}

// Shell is the only place where the core, the clock, storage and Wails meet.
// Rule: never call a Wails API while holding mu.
type Shell struct {
	mu  sync.Mutex
	env env

	app   *application.App
	tray  *application.SystemTray
	menu  *trayMenu
	main  *application.WebviewWindow
	notes *notifications.NotificationService

	started atomic.Bool
	kick    chan struct{}
}

func newShell(notes *notifications.NotificationService, e env) (*Shell, error) {
	return &Shell{env: e, notes: notes, kick: make(chan struct{}, 1)}, nil
}

func (s *Shell) Snapshot() Snapshot { return Snapshot{Version: version} }

func (s *Shell) start() {
	log.Printf("start version=%s installed=%v dry=%v background=%v", version, s.env.installed, s.env.dry, s.env.background)
	s.started.Store(true)
	s.updateTray("empty", "")
	if !s.env.background {
		s.openMain()
	}
}

func (s *Shell) refresh()  {}
func (s *Shell) kickTick() {}

func (s *Shell) openMain() {
	if s.main == nil {
		return
	}
	s.main.Show().Focus()
	activateApp()
}

func (s *Shell) toggleMain() {
	if s.main != nil && s.main.IsVisible() && s.main.IsFocused() {
		s.main.Hide()
		return
	}
	s.openMain()
}

func (s *Shell) shutdown() { log.Printf("shutdown") }

func (s *Shell) onNotificationResponse(r notifications.NotificationResult) {}

var _ = time.Second
