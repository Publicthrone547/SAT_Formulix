package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Publicthrone547/SAT_Formulix/internal/core"
	"github.com/Publicthrone547/SAT_Formulix/internal/trayicon"
)

type trayMenu struct {
	menu   *application.Menu
	status *application.MenuItem
	study  *application.MenuItem
	open   *application.MenuItem
	snooze *application.MenuItem
	quit   *application.MenuItem
	glyph  string
	text   string
	key    string
}

// buildTray creates the menu bar item and its menu once.
func (s *Shell) buildTray() {
	s.tray.SetTemplateIcon(trayicon.Render("empty"))
	s.tray.SetTooltip("Formulix")
	m := &trayMenu{menu: application.NewMenu(), glyph: "empty"}
	m.status = m.menu.Add("Formulix").SetEnabled(false)
	m.study = m.menu.Add("Study now").OnClick(func(*application.Context) { go s.studyNow("menu") })
	m.open = m.menu.Add("Open Formulix").OnClick(func(*application.Context) { go s.openMain() })
	m.menu.AddSeparator()
	m.snooze = m.menu.Add("Snooze reminders for 1 hour").OnClick(func(*application.Context) { go s.snooze(60) })
	m.menu.AddSeparator()
	m.quit = m.menu.Add("Quit Formulix").OnClick(func(*application.Context) { s.app.Quit() })
	s.menu = m
	s.tray.SetMenu(m.menu)
	s.tray.AttachWindow(s.popover).WindowOffset(6)
	s.tray.OnRightClick(func() { s.tray.OpenMenu() })
	log.Printf("tray created")
}

// updateTray changes the icon, the text and the menu only when they changed.
func (s *Shell) updateTray(snap core.Snapshot) {
	m := s.menu
	if s.tray == nil || m == nil {
		return
	}
	tv := snap.Tray
	iconChanged, textChanged := tv.Glyph != m.glyph, tv.Text != m.text
	if iconChanged {
		s.tray.SetTemplateIcon(trayicon.Render(tv.Glyph))
	}
	if textChanged {
		s.tray.SetLabel(tv.Text)
	}
	if iconChanged || textChanged || m.key == "" {
		log.Printf("tray text=%q glyph=%s", tv.Text, tv.Glyph)
	}
	m.glyph, m.text = tv.Glyph, tv.Text
	key := tv.Status
	if key != m.key {
		m.key = key
		m.status.SetLabel(tv.Status)
		m.menu.Update()
	}
}
