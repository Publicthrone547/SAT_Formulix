package core

import (
	"time"

	"github.com/Publicthrone547/SAT_Formulix/internal/deck"
)

// tickMemo remembers what the previous tick saw, so the shell knows when
// to push a snapshot.
type tickMemo struct {
	seen bool
	due  int
	next int64
	day  string
}

// Tick runs the reminder rule. It returns the actions to perform and
// whether the due count, the next due time or the date changed since the
// previous tick.
func Tick(st *State, d *deck.Deck, now time.Time) ([]Action, bool) {
	due := dueList(st, d, now, "", "")
	next := nextDue(st, d, now, true)
	day := dateKey(now)
	changed := !st.memo.seen || len(due) != st.memo.due || next != st.memo.next || day != st.memo.day
	var acts []Action
	if st.memo.seen && st.memo.due > 0 && len(due) == 0 {
		acts = append(acts, Action{Kind: "clear"})
	}
	st.memo = tickMemo{seen: true, due: len(due), next: next, day: day}

	if shouldRemind(st, now, len(due)) {
		st.LastRemindAt = now.UnixMilli()
		acts = append(acts, Action{Kind: "remind", Title: DueTitleIn(len(due), st.Settings.Lang), Body: dueBody(st, d, due)})
	}
	return acts, changed
}

func shouldRemind(st *State, now time.Time, due int) bool {
	s := st.Settings
	ms := now.UnixMilli()
	mod := now.Hour()*60 + now.Minute()
	switch {
	case !s.Remind, due == 0:
		return false
	case mod < s.RemindFrom || mod >= s.RemindUntil:
		return false
	case st.LastAnswerAt != 0 && ms-st.LastAnswerAt < 10*60_000:
		return false
	case ms < st.SnoozedUntil:
		return false
	case st.LastRemindAt != 0 && ms-st.LastRemindAt < int64(s.RemindEveryMin)*60_000:
		return false
	}
	return true
}

// dueBody names the two most overdue items and counts the rest.
func dueBody(st *State, d *deck.Deck, due []dueEntry) string {
	title := func(it Item) string {
		if it.Kind == "note" {
			if n := d.Note(it.ID); n != nil {
				return n.Title
			}
		}
		if c := d.Card(it.ID); c != nil {
			return c.Title
		}
		return it.ID
	}
	switch len(due) {
	case 0:
		return ""
	case 1:
		return title(due[0].item) + "."
	case 2:
		if st.Settings.Lang == "ru" {
			return title(due[0].item) + " и " + title(due[1].item) + "."
		}
		return title(due[0].item) + " and " + title(due[1].item) + "."
	}
	if st.Settings.Lang == "ru" {
		return title(due[0].item) + ", " + title(due[1].item) + " и ещё " + itoa(len(due)-2) + "."
	}
	return title(due[0].item) + ", " + title(due[1].item) + " and " + itoa(len(due)-2) + " more."
}

// NextRemindAt is the earliest time the reminder rule can fire: when
// something is due, the interval since the last reminder has passed, ten
// minutes have passed since the last answer, the snooze is over, and the
// time is inside the window. 0 when reminders are off or nothing is
// scheduled.
func NextRemindAt(st *State, d *deck.Deck, now time.Time) int64 {
	s := st.Settings
	if !s.Remind {
		return 0
	}
	at := now.UnixMilli()
	if len(dueList(st, d, now, "", "")) == 0 {
		next := nextDue(st, d, now, true)
		if next == 0 {
			return 0
		}
		at = next
	}
	if st.LastRemindAt != 0 {
		at = max(at, st.LastRemindAt+int64(s.RemindEveryMin)*60_000)
	}
	if st.LastAnswerAt != 0 {
		at = max(at, st.LastAnswerAt+10*60_000)
	}
	at = max(at, st.SnoozedUntil)
	t := time.UnixMilli(at).In(now.Location())
	mod := t.Hour()*60 + t.Minute()
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	switch {
	case mod < s.RemindFrom:
		t = day.Add(time.Duration(s.RemindFrom) * time.Minute)
	case mod >= s.RemindUntil:
		t = day.AddDate(0, 0, 1).Add(time.Duration(s.RemindFrom) * time.Minute)
	}
	return t.UnixMilli()
}
