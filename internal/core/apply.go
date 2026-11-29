package core

import (
	"errors"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/Publicthrone547/SAT_Formulix/internal/deck"
)

var (
	ErrNoSession   = errors.New("no session is open")
	ErrNotAnswered = errors.New("choose an answer first")
	ErrAnswered    = errors.New("this question is already answered")
	ErrBadOption   = errors.New("there is no such answer")
	ErrNoUndo      = errors.New("there is nothing to undo")
	ErrNothing     = errors.New("nothing to study right now")
	ErrUnknown     = errors.New("no such formula")
	ErrNoMove      = errors.New("there is no question that way")
)

// StartSession opens a session over a topic ("" for all) in a mode: due,
// ahead or more. A due session with nothing in it falls back to ahead.
func StartSession(st *State, d *deck.Deck, now time.Time, scope, mode, kind string, rng *rand.Rand) ([]Action, error) {
	if mode != "ahead" && mode != "more" && mode != "all" {
		mode = "due"
	}
	if kind != "write" {
		kind = "choose"
	}
	if scope != "" && d.TopicName(scope) == "" {
		scope = ""
	}
	q := BuildQueue(st, d, now, scope, mode, kind, rng)
	if len(q) == 0 && mode == "due" {
		mode = "ahead"
		q = BuildQueue(st, d, now, scope, mode, kind, rng)
	}
	if len(q) == 0 {
		return nil, ErrNothing
	}
	name := "All topics"
	if mode == "all" {
		name = "Every formula"
	}
	if scope != "" {
		name = d.TopicName(scope)
	}
	// A session never opens with the card the previous one opened with.
	if st.Settings.Order != "topic" && rng != nil && len(q) > 1 && q[0].Kind == "card" && q[0].ID == st.lastFirst {
		j := 1 + rng.IntN(len(q)-1)
		q[0], q[j] = q[j], q[0]
	}
	st.Session = &Session{Scope: scope, Mode: mode, Kind: kind, TopicName: name, Slots: newSlots(q)}
	show(st, d, 0, rng)
	if cur := st.Session.Cur(); cur != nil && cur.Kind == "card" {
		st.lastFirst = cur.ID
	}
	return []Action{{Kind: "clear"}}, nil
}

// Move steps back or forward through the session without answering.
// Nothing is graded or scheduled by it.
func Move(st *State, d *deck.Deck, delta int, rng *rand.Rand) error {
	s := st.Session
	if s == nil {
		return ErrNoSession
	}
	if delta < 0 {
		if s.At == 0 {
			return ErrNoMove
		}
		show(st, d, s.At-1, rng)
		return nil
	}
	i, ok := s.ahead()
	if !ok {
		return ErrNoMove
	}
	show(st, d, i, rng)
	return nil
}

// current is the slot on screen, when there is one to answer.
func current(st *State) (*Session, *Slot, error) {
	if st.Session == nil || st.Session.Cur() == nil {
		return nil, nil, ErrNoSession
	}
	return st.Session, st.Session.Cur(), nil
}

// Answer records which option was chosen. Nothing is scheduled until Confirm.
func Answer(st *State, option int) error {
	_, x, err := current(st)
	if err != nil {
		return err
	}
	if x.Kind != "card" || x.Q == nil {
		return ErrBadOption
	}
	if x.HasAnswer {
		return ErrAnswered
	}
	if option < 0 || option >= len(x.Q.Options) {
		return ErrBadOption
	}
	x.Chosen = option
	x.HasAnswer, x.Correct = true, option == x.Q.Right
	return nil
}

// AnswerWritten records a typed formula and whether the window found it
// equal to the card's (the checker lives with the formula parser in the
// window). An empty text with correct false means "I don't know".
func AnswerWritten(st *State, text string, correct bool) error {
	s, x, err := current(st)
	if err != nil {
		return err
	}
	if s.Kind != "write" || x.Kind != "card" {
		return ErrBadOption
	}
	if x.HasAnswer {
		return ErrAnswered
	}
	x.Written = text
	x.HasAnswer, x.Correct = true, correct
	return nil
}

// Confirm schedules the current item with the chosen interval and moves on.
// For a card the interval is at least one minute; for a note 0 means it
// does not come back.
func Confirm(st *State, d *deck.Deck, now time.Time, minutes int, rng *rand.Rand) error {
	s, x, err := current(st)
	if err != nil {
		return err
	}
	it := x.Item
	if x.Done {
		return ErrAnswered
	}
	if it.Kind == "card" && !x.HasAnswer {
		return ErrNotAnswered
	}
	minutes = max(0, minutes)
	if it.Kind == "card" {
		minutes = max(1, minutes)
	}

	key := dateKey(now)
	rec := &undoRec{sess: s.clone(), item: it, dayKey: key, lastAnswerAt: st.LastAnswerAt}
	blank := rec.sess.Cur()
	blank.Chosen, blank.Written, blank.HasAnswer, blank.Correct = -1, "", false, false
	if v := st.Cards[it.ID]; v != nil && it.Kind == "card" {
		c := *v
		rec.card = &c
	}
	if v := st.Notes[it.ID]; v != nil && it.Kind == "note" {
		n := *v
		rec.note = &n
	}
	if v := st.Days[key]; v != nil {
		c := *v
		rec.day = &c
	}

	day := st.Days[key]
	if day == nil {
		day = &DayStat{}
		st.Days[key] = day
	}
	x.Done, x.Minutes = true, minutes
	switch it.Kind {
	case "card":
		correct := x.Correct
		cs := st.Cards[it.ID]
		if cs == nil {
			cs = &CardState{Step: -1}
			st.Cards[it.ID] = cs
		}
		if cs.Seen == 0 {
			day.NewIntroduced++
		}
		Schedule(cs, now, minutes, correct)
		day.Answered++
		s.Answered++
		if correct {
			day.Right++
			s.Right++
		} else if !slices.Contains(s.Missed, it.ID) {
			s.Missed = append(s.Missed, it.ID)
		}
		requeue(s, it, minutes)
	case "note":
		ns := st.Notes[it.ID]
		if ns == nil {
			ns = &NoteState{}
			st.Notes[it.ID] = ns
		}
		ns.Read = true
		ns.DueAt = 0
		if minutes > 0 {
			ns.DueAt = now.Add(time.Duration(minutes) * time.Minute).UnixMilli()
		}
	}
	s.LastShown = it.ID
	st.LastAnswerAt = now.UnixMilli()
	s.undo = rec
	advance(st, d, rng)
	return nil
}

// Undo restores the item confirmed last, exactly as it was, and shows it
// again unanswered. One level only.
func Undo(st *State) error {
	s := st.Session
	if s == nil || s.undo == nil {
		return ErrNoUndo
	}
	rec := s.undo
	restored := rec.sess
	st.Session = &restored
	switch rec.item.Kind {
	case "card":
		if rec.card == nil {
			delete(st.Cards, rec.item.ID)
		} else {
			c := *rec.card
			st.Cards[rec.item.ID] = &c
		}
	case "note":
		if rec.note == nil {
			delete(st.Notes, rec.item.ID)
		} else {
			n := *rec.note
			st.Notes[rec.item.ID] = &n
		}
	}
	if rec.day == nil {
		delete(st.Days, rec.dayKey)
	} else {
		c := *rec.day
		st.Days[rec.dayKey] = &c
	}
	st.LastAnswerAt = rec.lastAnswerAt
	return nil
}

// Leave closes the session. Confirmed answers stay saved.
func Leave(st *State) { st.Session = nil }

// Reschedule sets when a card (or a note) comes back, from the library.
func Reschedule(st *State, d *deck.Deck, now time.Time, id string, minutes int) error {
	minutes = max(1, minutes)
	due := now.Add(time.Duration(minutes) * time.Minute).UnixMilli()
	switch {
	case d.Card(id) != nil:
		cs := st.Cards[id]
		if cs == nil {
			cs = &CardState{Step: -1}
			st.Cards[id] = cs
		}
		cs.DueAt, cs.IntervalMin, cs.Step = due, minutes, StepFor(minutes)
	case d.Note(id) != nil:
		ns := st.Notes[id]
		if ns == nil {
			ns = &NoteState{}
			st.Notes[id] = ns
		}
		ns.Read, ns.DueAt = true, due
	default:
		return ErrUnknown
	}
	return nil
}

// SetAside keeps a card out of every session, or brings it back.
func SetAside(st *State, d *deck.Deck, id string, aside bool) error {
	if d.Card(id) == nil {
		return ErrUnknown
	}
	cs := st.Cards[id]
	if cs == nil {
		cs = &CardState{Step: -1}
		st.Cards[id] = cs
	}
	cs.Aside = aside
	return nil
}

// ResetCard forgets everything about a card or a note.
func ResetCard(st *State, d *deck.Deck, id string) error {
	switch {
	case d.Card(id) != nil:
		delete(st.Cards, id)
	case d.Note(id) != nil:
		delete(st.Notes, id)
	default:
		return ErrUnknown
	}
	return nil
}

// UpdateSettings replaces the settings; a change to launch at login is an
// action for the shell.
func UpdateSettings(st *State, s Settings) []Action {
	s = Sanitize(s)
	var acts []Action
	if s.LaunchAtLogin != st.Settings.LaunchAtLogin {
		acts = append(acts, Action{Kind: "autostart", On: s.LaunchAtLogin})
	}
	if s.Remind != st.Settings.Remind || s.RemindEveryMin != st.Settings.RemindEveryMin {
		st.memo = tickMemo{}
	}
	st.Settings = s
	return acts
}

// EraseAll forgets all progress. Settings stay.
func EraseAll(st *State) {
	st.Cards = map[string]*CardState{}
	st.Notes = map[string]*NoteState{}
	st.Days = map[string]*DayStat{}
	st.Session = nil
	st.LastRemindAt, st.SnoozedUntil, st.LastAnswerAt = 0, 0, 0
}

// Snooze silences reminders for a number of minutes.
func Snooze(st *State, now time.Time, minutes int) {
	st.SnoozedUntil = now.Add(time.Duration(max(1, minutes)) * time.Minute).UnixMilli()
}
