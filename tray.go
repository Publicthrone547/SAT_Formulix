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
	lang   string
}

// menuWords are the labels of the menu bar menu in each language.
var menuWords = map[string][4]string{
	"en": {"Study now", "Open Formulix", "Snooze reminders for 1 hour", "Quit Formulix"},
	"ru": {"Учить сейчас", "Открыть Formulix", "Отложить напоминания на час", "Выйти из Formulix"},
}

// buildTray creates the menu bar item and its menu once.
func (s *Shell) buildTray() {
	s.tray.SetTemplateIcon(trayicon.Render("empty"))
	s.tray.SetTooltip("Formulix")
	m := &trayMenu{menu: application.NewMenu(), glyph: "empty"}
	m.status = m.menu.Add("Formulix").SetEnabled(false)
	w := menuWords["en"]
	m.study = m.menu.Add(w[0]).OnClick(func(*application.Context) { go s.studyNow("menu") })
	m.open = m.menu.Add(w[1]).OnClick(func(*application.Context) { go s.openMain() })
	m.menu.AddSeparator()
	m.snooze = m.menu.Add(w[2]).OnClick(func(*application.Context) { go s.snooze(60) })
	m.menu.AddSeparator()
	m.quit = m.menu.Add(w[3]).OnClick(func(*application.Context) { s.app.Quit() })
	m.lang = "en"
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
	lang := snap.Settings.Lang
	if lang != m.lang {
		m.lang = lang
		w := menuWords[lang]
		m.study.SetLabel(w[0])
		m.open.SetLabel(w[1])
		m.snooze.SetLabel(w[2])
		m.quit.SetLabel(w[3])
		m.key = ""
		go s.registerCategory(lang)
	}
	key := tv.Status
	if key != m.key {
		m.key = key
		m.status.SetLabel(tv.Status)
		m.menu.Update()
	}
}
