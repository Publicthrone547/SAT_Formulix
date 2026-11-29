package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/Publicthrone547/SAT_Formulix/internal/core"
	"github.com/Publicthrone547/SAT_Formulix/internal/deck"
	"github.com/Publicthrone547/SAT_Formulix/internal/store"
	"github.com/Publicthrone547/SAT_Formulix/internal/tasks"
)

// ErasePhrase is what Settings asks the owner to type before erasing.
const ErasePhrase = "ERASE"

// Shell is the only place where the core, the clock, storage and Wails meet.
// Rule: never call a Wails API while holding mu.
type Shell struct {
	mu     sync.Mutex
	st     *core.State
	deck   *deck.Deck
	tasks  *tasks.Book
	store  *store.Store
	env    env
	sys    core.SystemView // guarded by mu
	notice string          // guarded by mu
	rng    *rand.Rand      // guarded by mu

	app     *application.App
	tray    *application.SystemTray
	menu    *trayMenu
	main    *application.WebviewWindow
	popover *application.WebviewWindow
	notes   *notifications.NotificationService

	viewMu   sync.Mutex
	lastSnap core.Snapshot

	notifMu   sync.Mutex
	delivered []string

	started atomic.Bool
	kick    chan struct{}
}

type cmdFn func(st *core.State, now time.Time) ([]core.Action, error)

func newShell(notes *notifications.NotificationService, e env) (*Shell, error) {
	d, err := deck.Load()
	if err != nil {
		return nil, err
	}
	dir, err := store.DefaultDir()
	if err != nil {
		return nil, err
	}
	stor, err := store.Open(dir)
	if err != nil {
		return nil, err
	}
	st, notice, err := stor.Load()
	if err != nil {
		return nil, err
	}
	s := &Shell{
		st: st, deck: d, tasks: tasks.NewBook(filepath.Join(dir, "tasks.json")), store: stor, env: e, notes: notes, notice: notice,
		rng:  rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), uint64(time.Now().Unix()))),
		kick: make(chan struct{}, 1),
	}
	s.sys = core.SystemView{Version: version, Installed: e.installed, Dry: e.dry, DataDir: homeRel(dir)}
	if err := s.store.Save(s.st); err != nil {
		log.Printf("store save err=%q", err)
	}
	return s, nil
}

// do runs a command under the lock, saves, then performs its actions and
// pushes a snapshot.
func (s *Shell) do(name string, fn cmdFn) (core.Snapshot, error) {
	s.mu.Lock()
	now := s.env.now()
	acts, err := fn(s.st, now)
	snap := s.snapshotLocked(now)
	saveErr := s.store.Save(s.st)
	s.mu.Unlock()
	if saveErr != nil {
		log.Printf("store save err=%q", saveErr)
	}
	if err != nil {
		log.Printf("%s err=%q", name, err)
	} else if name != "" {
		log.Printf("%s", name)
	}
	s.perform(acts)
	s.push(snap)
	return snap, err
}

func (s *Shell) snapshotLocked(now time.Time) core.Snapshot {
	snap := core.View(s.st, s.deck, now)
	snap.System = s.sys
	snap.Notice = s.notice
	if snap.Session != nil && snap.Session.Item != nil {
		snap.Session.Item.Tasks = s.tasks.Count(snap.Session.Item.ID)
	}
	return snap
}

// Snapshot returns the current snapshot without changing anything.
func (s *Shell) Snapshot() core.Snapshot {
	s.mu.Lock()
	snap := s.snapshotLocked(s.env.now())
	s.mu.Unlock()
	return snap
}

func (s *Shell) setSys(fn func(*core.SystemView)) {
	s.mu.Lock()
	fn(&s.sys)
	s.mu.Unlock()
}

// push sends the snapshot to the window and updates the menu bar.
func (s *Shell) push(snap core.Snapshot) {
	s.viewMu.Lock()
	s.lastSnap = snap
	s.viewMu.Unlock()
	if s.app == nil || !s.started.Load() {
		return
	}
	s.app.Event.Emit("state", snap)
	s.updateTray(snap)
}

func (s *Shell) current() core.Snapshot {
	s.viewMu.Lock()
	defer s.viewMu.Unlock()
	return s.lastSnap
}

// start runs once the application is up.
func (s *Shell) start() {
	log.Printf("start version=%s installed=%v dry=%v background=%v data=%s", version, s.env.installed, s.env.dry, s.env.background, s.store.Dir)
	s.started.Store(true)
	s.setupNotifications()
	s.syncAutostart()
	s.push(s.Snapshot())
	if !s.env.background {
		s.openMain()
	}
	go s.loop()
	if s.env.open != "" {
		time.AfterFunc(2*time.Second, func() {
			log.Printf("open %s", s.env.open)
			s.openMain()
		})
	}
	if s.env.script != "" {
		go s.runScript(s.env.script)
	}
}

// loop is the ticker.
func (s *Shell) loop() {
	t := time.NewTicker(s.env.tick)
	defer t.Stop()
	s.tick()
	for {
		select {
		case <-t.C:
		case <-s.kick:
		}
		s.tick()
	}
}

func (s *Shell) tick() {
	s.mu.Lock()
	now := s.env.now()
	acts, changed := core.Tick(s.st, s.deck, now)
	snap := s.snapshotLocked(now)
	var err error
	if changed || len(acts) > 0 {
		err = s.store.Save(s.st)
	}
	s.mu.Unlock()
	if err != nil {
		log.Printf("store save err=%q", err)
	}
	s.perform(acts)
	if changed || len(acts) > 0 {
		s.push(snap)
	}
}

func (s *Shell) kickTick() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

// perform carries out the actions a command or a tick returned.
func (s *Shell) perform(acts []core.Action) {
	for _, a := range acts {
		switch a.Kind {
		case "remind":
			log.Printf("remind title=%q body=%q", a.Title, a.Body)
			s.sendReminder(a)
		case "clear":
			s.clearReminders()
		case "autostart":
			go s.setLaunchAtLogin(a.On)
		}
	}
}

// refresh pushes a fresh snapshot, for example when the window gets focus.
func (s *Shell) refresh() { s.push(s.Snapshot()) }

// openMain shows the window and brings the app forward.
func (s *Shell) openMain() {
	if s.main == nil {
		return
	}
	s.main.Show().Focus()
	activateApp()
}

// hidePopover closes the menu bar panel.
func (s *Shell) hidePopover() {
	if s.popover != nil && s.popover.IsVisible() {
		s.popover.Hide()
	}
}

// resume ends a snooze.
func (s *Shell) resume() core.Snapshot {
	snap, _ := s.do("resume reminders", func(st *core.State, now time.Time) ([]core.Action, error) {
		st.SnoozedUntil = 0
		return nil, nil
	})
	s.kickTick()
	return snap
}

// testReminder sends a reminder now, so the owner can see one arrive. It
// does not count as a reminder.
func (s *Shell) testReminder() {
	snap := s.Snapshot()
	ru := snap.Settings.Lang == "ru"
	title, body := core.DueTitleIn(snap.Today.Due, snap.Settings.Lang), "This is how a reminder looks."
	if ru {
		body = "Так выглядит напоминание."
	}
	if snap.Today.Due == 0 {
		title, body = "Formulix reminders work", "You will get one like this when formulas are due."
		if ru {
			title, body = "Напоминания Formulix работают", "Такое придёт, когда пора повторять формулы."
		}
	}
	log.Printf("test reminder")
	s.sendReminder(core.Action{Kind: "remind", Title: title, Body: body})
}

// studyNow opens the window on a session over all topics (menu bar and
// notification).
func (s *Shell) studyNow(source string) {
	s.hidePopover()
	if snap := s.current(); snap.Session == nil || snap.Session.Finished {
		_, _ = s.startSession("", "due", "choose", source)
	}
	s.openMain()
}

func (s *Shell) shutdown() {
	s.mu.Lock()
	if err := s.store.Save(s.st); err != nil {
		log.Printf("store save err=%q", err)
	}
	s.mu.Unlock()
	log.Printf("shutdown")
}

// --- commands -------------------------------------------------------------

func (s *Shell) startSession(scope, mode, kind, source string) (core.Snapshot, error) {
	return s.do("", func(st *core.State, now time.Time) ([]core.Action, error) {
		acts, err := core.StartSession(st, s.deck, now, scope, mode, kind, s.rng)
		if err == nil {
			log.Print(fmt.Sprintf("study scope=%q mode=%s kind=%s items=%d first=%s source=%s", scope, st.Session.Mode, st.Session.Kind, len(st.Session.Slots), currentID(st), source))
		} else {
			log.Printf("study scope=%q mode=%s err=%q", scope, mode, err)
		}
		return acts, err
	})
}

func currentID(st *core.State) string {
	if st.Session == nil || st.Session.Cur() == nil {
		return "-"
	}
	return st.Session.Cur().ID
}

func (s *Shell) answer(option int) (core.Snapshot, error) {
	return s.do("", func(st *core.State, now time.Time) ([]core.Action, error) {
		if err := core.Answer(st, option); err != nil {
			log.Printf("answer option=%d err=%q", option+1, err)
			return nil, err
		}
		q := st.Session.Cur().Q
		log.Printf("answer card=%s option=%d correct=%v reverse=%v", currentID(st), option+1, option == q.Right, q.Reverse)
		return nil, nil
	})
}

func (s *Shell) answerWritten(text string, correct bool) (core.Snapshot, error) {
	return s.do("", func(st *core.State, now time.Time) ([]core.Action, error) {
		if err := core.AnswerWritten(st, text, correct); err != nil {
			log.Printf("write err=%q", err)
			return nil, err
		}
		log.Printf("write card=%s text=%q correct=%v", currentID(st), text, correct)
		return nil, nil
	})
}

// answerRight answers the current card correctly (scripts only).
func (s *Shell) answerRight() (core.Snapshot, error) {
	s.mu.Lock()
	right := -1
	if ses := s.st.Session; ses != nil && ses.Cur() != nil && ses.Cur().Q != nil {
		right = ses.Cur().Q.Right
	}
	s.mu.Unlock()
	return s.answer(right)
}

func (s *Shell) confirm(minutes int) (core.Snapshot, error) {
	return s.do("", func(st *core.State, now time.Time) ([]core.Action, error) {
		id := currentID(st)
		kind := "card"
		if st.Session != nil && st.Session.Cur() != nil {
			kind = st.Session.Cur().Kind
		}
		if err := core.Confirm(st, s.deck, now, minutes, s.rng); err != nil {
			log.Printf("confirm %s=%s minutes=%d err=%q", kind, id, minutes, err)
			return nil, err
		}
		due := "never"
		if cs := st.Cards[id]; kind == "card" && cs != nil {
			due = time.UnixMilli(cs.DueAt).Format("2006-01-02T15:04")
		} else if ns := st.Notes[id]; kind == "note" && ns != nil && ns.DueAt > 0 {
			due = time.UnixMilli(ns.DueAt).Format("2006-01-02T15:04")
		}
		log.Printf("confirm %s=%s minutes=%d due=%s next=%s", kind, id, minutes, due, currentID(st))
		return nil, nil
	})
}

// move steps back (-1) or forward (1) through the session.
func (s *Shell) move(delta int) (core.Snapshot, error) {
	return s.do("", func(st *core.State, now time.Time) ([]core.Action, error) {
		err := core.Move(st, s.deck, delta, s.rng)
		log.Printf("move %+d to=%s err=%v", delta, currentID(st), err)
		return nil, err
	})
}

func (s *Shell) undo() (core.Snapshot, error) {
	return s.do("undo", func(st *core.State, now time.Time) ([]core.Action, error) { return nil, core.Undo(st) })
}

func (s *Shell) leave() core.Snapshot {
	snap, _ := s.do("leave", func(st *core.State, now time.Time) ([]core.Action, error) {
		core.Leave(st)
		return nil, nil
	})
	return snap
}

func (s *Shell) library() []core.LibraryItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	return core.Library(s.st, s.deck)
}

func (s *Shell) snooze(minutes int) core.Snapshot {
	snap, _ := s.do("snooze minutes="+strconv.Itoa(minutes), func(st *core.State, now time.Time) ([]core.Action, error) {
		core.Snooze(st, now, minutes)
		return []core.Action{{Kind: "clear"}}, nil
	})
	return snap
}

// runScript drives commands one per second (FORMULIX_SCRIPT), through the
// same path a click uses.
func (s *Shell) runScript(script string) {
	time.Sleep(2 * time.Second)
	for _, raw := range strings.Split(script, ";") {
		f := strings.Fields(raw)
		if len(f) == 0 {
			continue
		}
		arg := ""
		n := 0
		if len(f) > 1 {
			arg = f[1]
			n, _ = strconv.Atoi(arg)
		}
		log.Printf("script %s", strings.Join(f, " "))
		var err error
		switch f[0] {
		case "study":
			_, err = s.startSession(arg, "due", "choose", "script")
		case "ahead":
			_, err = s.startSession(arg, "ahead", "choose", "script")
		case "write":
			_, err = s.startSession(arg, "due", "write", "script")
		case "wrote":
			_, err = s.answerWritten("(scripted)", arg == "right")
		case "answer":
			_, err = s.answer(n - 1)
		case "right":
			_, err = s.answerRight()
		case "confirm":
			_, err = s.confirm(n)
		case "undo":
			_, err = s.undo()
		case "move":
			_, err = s.move(n)
		case "leave":
			s.leave()
		case "aside":
			_, err = s.do("aside id="+arg, func(st *core.State, now time.Time) ([]core.Action, error) {
				return nil, core.SetAside(st, s.deck, arg, true)
			})
		case "snooze":
			s.snooze(n)
		case "quit":
			s.app.Quit()
		default:
			err = errors.New("unknown verb")
		}
		if err != nil {
			log.Printf("script %s err=%q", f[0], err)
		}
		time.Sleep(time.Second)
	}
	log.Printf("script done")
}
