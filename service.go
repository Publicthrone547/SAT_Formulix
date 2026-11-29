package main

import (
	"errors"
	"log"
	"os/exec"
	"strings"
	"time"

	"github.com/Publicthrone547/SAT_Formulix/internal/core"
	"github.com/Publicthrone547/SAT_Formulix/internal/tasks"
)

// AppService is bound to the frontend. Every method that changes state
// returns the new snapshot.
type AppService struct{ sh *Shell }

func (a *AppService) Snapshot() core.Snapshot { return a.sh.Snapshot() }

// StartSession opens a session. scope "" means all topics; mode is due,
// ahead, more or all; kind is choose (four options) or write (type it).
func (a *AppService) StartSession(scope string, mode string, kind string) core.Snapshot {
	snap, _ := a.sh.startSession(scope, mode, kind, "window")
	return snap
}

// AnswerWritten records a typed formula and whether it was right.
func (a *AppService) AnswerWritten(text string, correct bool) core.Snapshot {
	snap, _ := a.sh.answerWritten(text, correct)
	return snap
}

// Answer chooses option 0–3 of the current card.
func (a *AppService) Answer(option int) core.Snapshot {
	snap, _ := a.sh.answer(option)
	return snap
}

// Confirm schedules the current item; 0 = do not repeat (notes only).
func (a *AppService) Confirm(minutes int) core.Snapshot {
	snap, _ := a.sh.confirm(minutes)
	return snap
}

func (a *AppService) Undo() core.Snapshot {
	snap, _ := a.sh.undo()
	return snap
}

// Move steps back (-1) or forward (1) through the session.
func (a *AppService) Move(delta int) core.Snapshot {
	snap, _ := a.sh.move(delta)
	return snap
}

// Tasks returns the practice tasks that use a formula.
func (a *AppService) Tasks(cardID string) []tasks.Task {
	out := a.sh.tasks.For(cardID)
	log.Printf("tasks card=%s count=%d", cardID, len(out))
	return out
}

func (a *AppService) LeaveSession() core.Snapshot { return a.sh.leave() }

func (a *AppService) Library() []core.LibraryItem { return a.sh.library() }

func (a *AppService) Reschedule(id string, minutes int) core.Snapshot {
	snap, _ := a.sh.do("reschedule id="+id, func(st *core.State, now time.Time) ([]core.Action, error) {
		return nil, core.Reschedule(st, a.sh.deck, now, id, minutes)
	})
	return snap
}

func (a *AppService) SetAside(id string, aside bool) core.Snapshot {
	snap, _ := a.sh.do("aside id="+id, func(st *core.State, now time.Time) ([]core.Action, error) {
		return nil, core.SetAside(st, a.sh.deck, id, aside)
	})
	return snap
}

func (a *AppService) ResetCard(id string) core.Snapshot {
	snap, _ := a.sh.do("reset id="+id, func(st *core.State, now time.Time) ([]core.Action, error) {
		return nil, core.ResetCard(st, a.sh.deck, id)
	})
	return snap
}

func (a *AppService) UpdateSettings(s core.Settings) core.Snapshot {
	snap, _ := a.sh.do("settings", func(st *core.State, now time.Time) ([]core.Action, error) {
		return core.UpdateSettings(st, s), nil
	})
	return snap
}

// EraseAll forgets all progress once the phrase is typed exactly.
func (a *AppService) EraseAll(phrase string) (core.Snapshot, error) {
	if strings.TrimSpace(phrase) != ErasePhrase {
		return a.sh.Snapshot(), errors.New(`type ERASE to erase all progress`)
	}
	return a.sh.do("erase", func(st *core.State, now time.Time) ([]core.Action, error) {
		core.EraseAll(st)
		return []core.Action{{Kind: "clear"}}, nil
	})
}

// RequestNotifications asks macOS for permission. It blocks until the owner
// answers, so the frontend calls it without waiting on the window.
func (a *AppService) RequestNotifications() bool { return a.sh.requestNotifications() }

// OpenDataFolder shows the data folder in Finder.
func (a *AppService) OpenDataFolder() {
	_ = exec.Command("open", a.sh.store.Dir).Start()
}

// Snooze silences reminders for a number of minutes.
func (a *AppService) Snooze(minutes int) core.Snapshot { return a.sh.snooze(minutes) }

// Resume ends a snooze.
func (a *AppService) Resume() core.Snapshot { return a.sh.resume() }

// TestReminder sends a sample reminder now.
func (a *AppService) TestReminder() { a.sh.testReminder() }

// OpenMain shows the main window, optionally starting a session over all
// topics (from the menu bar panel).
func (a *AppService) OpenMain(study bool) {
	if study {
		a.sh.studyNow("panel")
		return
	}
	a.sh.hidePopover()
	a.sh.openMain()
}

// HidePopover closes the menu bar panel.
func (a *AppService) HidePopover() { a.sh.hidePopover() }

// Quit ends the app.
func (a *AppService) Quit() { a.sh.app.Quit() }

// ClientLog writes a line from the window into the log: that it rendered,
// what it measured, or an error it caught. The log is how the interface is
// checked without watching the screen.
func (a *AppService) ClientLog(msg string) {
	if len(msg) > 600 {
		msg = msg[:600]
	}
	log.Printf("client %s", msg)
}
