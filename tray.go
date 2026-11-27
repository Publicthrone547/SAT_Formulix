package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Publicthrone547/SAT_Formulix/internal/trayicon"
)

type trayMenu struct {
	menu   *application.Menu
	status *application.MenuItem
	glyph  string
	text   string
}

// buildTray creates the menu bar item and its menu once.
func (s *Shell) buildTray() {
	s.tray.SetTemplateIcon(trayicon.Render("empty"))
	s.tray.SetTooltip("Formulix")
	m := &trayMenu{menu: application.NewMenu(), glyph: "empty"}
	m.status = m.menu.Add("Formulix").SetEnabled(false)
	m.menu.AddSeparator()
	m.menu.Add("Open Formulix").OnClick(func(*application.Context) { s.openMain() })
	m.menu.AddSeparator()
	m.menu.Add("Quit Formulix").OnClick(func(*application.Context) { s.app.Quit() })
	s.menu = m
	s.tray.SetMenu(m.menu)
	s.tray.OnClick(func() { s.toggleMain() })
	s.tray.OnRightClick(func() { s.tray.OpenMenu() })
	log.Printf("tray created")
}

// updateTray changes the icon and the text only when they changed.
func (s *Shell) updateTray(glyph, text string) {
	m := s.menu
	if s.tray == nil || m == nil {
		return
	}
	if glyph != m.glyph {
		s.tray.SetTemplateIcon(trayicon.Render(glyph))
	}
	if text != m.text {
		s.tray.SetLabel(text)
	}
	if glyph != m.glyph || text != m.text || !s.started.Load() {
		log.Printf("tray text=%q glyph=%s", text, glyph)
	}
	m.glyph, m.text = glyph, text
}
