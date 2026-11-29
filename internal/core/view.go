package core

import (
	"html"
	"time"

	"github.com/Publicthrone547/SAT_Formulix/internal/deck"
)

// nextDue is the earliest scheduled time among eligible cards and read
// notes. With future set, only times after now count; 0 when there is none.
func nextDue(st *State, d *deck.Deck, now time.Time, future bool) int64 {
	ms := now.UnixMilli()
	var best int64
	consider := func(t int64) {
		if t == 0 || (future && t <= ms) {
			return
		}
		if best == 0 || t < best {
			best = t
		}
	}
	for i := range d.Cards {
		c := &d.Cards[i]
		if cs := st.Cards[c.ID]; cs != nil && eligible(c, cs, st.Settings) {
			consider(cs.DueAt)
		}
	}
	for i := range d.Notes {
		if ns := st.Notes[d.Notes[i].ID]; ns != nil && ns.Read {
			consider(ns.DueAt)
		}
	}
	return best
}

// countNew is how many eligible cards in scope were never answered.
func countNew(st *State, d *deck.Deck, scope, kind string) int {
	n := 0
	for i := range d.Cards {
		c := &d.Cards[i]
		if (scope == "" || c.Topic == scope) && eligible(c, st.Cards[c.ID], st.Settings) && fits(c, kind) && isNew(st.Cards[c.ID]) {
			n++
		}
	}
	return n
}

// anyScheduled reports whether "Study ahead" has something to show in scope.
func anyScheduled(st *State, d *deck.Deck, scope, kind string) bool {
	return len(aheadCards(st, d, scope, kind, nil)) > 0
}

// View builds the snapshot. The shell adds System and Notice.
func View(st *State, d *deck.Deck, now time.Time) Snapshot {
	due := dueList(st, d, now, "", "")
	snap := Snapshot{
		Now:      now.UnixMilli(),
		Settings: st.Settings,
		Today:    todayView(st, d, now, len(due)),
	}
	snap.Tray = trayView(snap.Today, now, st.Settings.Lang)
	snap.Reminder = reminderView(st, d, now)
	if st.Session != nil {
		snap.Session = sessionView(st, d, now)
	}
	return snap
}

func todayView(st *State, d *deck.Deck, now time.Time, due int) TodayView {
	tv := TodayView{
		Due:        due,
		NewReady:   min(remainingNew(st, now), countNew(st, d, "", "")),
		TotalCards: len(d.Cards),
		FirstRun:   true,
		CanAhead:   anyScheduled(st, d, "", ""),
		WriteDue:   len(dueList(st, d, now, "", "write")),
		WriteNew:   min(remainingNew(st, now), countNew(st, d, "", "write")),
	}
	for i := range d.Cards {
		if c := &d.Cards[i]; c.Write != "" && eligible(c, st.Cards[c.ID], st.Settings) {
			tv.WriteTotal++
		}
	}
	for _, cs := range st.Cards {
		if cs.Seen > 0 {
			tv.FirstRun = false
			break
		}
	}
	for i := range d.Cards {
		switch Status(st.Cards[d.Cards[i].ID]) {
		case "known":
			tv.Known++
		case "learning":
			tv.Learning++
		case "trouble":
			tv.Trouble++
		case "new":
			tv.New++
		}
	}
	if due == 0 {
		tv.NextDueAt = nextDue(st, d, now, true)
	}
	tv.Streak = Streak(st, now)
	if day := st.Days[dateKey(now)]; day != nil {
		tv.AnsweredToday, tv.RightToday = day.Answered, day.Right
	}
	for _, t := range d.Topics {
		v := TopicView{
			ID: t.ID, Name: t.Name, Bubbles: []Bubble{},
			Due: len(dueList(st, d, now, t.ID, "")), New: countNew(st, d, t.ID, ""),
			WriteDue: len(dueList(st, d, now, t.ID, "write")), WriteNew: countNew(st, d, t.ID, "write"),
		}
		for i := range d.Cards {
			c := &d.Cards[i]
			if c.Topic != t.ID {
				continue
			}
			cs := st.Cards[c.ID]
			b := Bubble{ID: c.ID, Title: c.Title, Status: Status(cs), Level: Level(cs)}
			v.Bubbles = append(v.Bubbles, b)
			if b.Level > 0 {
				v.Lit++
				tv.Lit++
			}
			if c.Write != "" && eligible(c, cs, st.Settings) {
				v.Writable++
			}
		}
		tv.Topics = append(tv.Topics, v)
	}
	return tv
}

func trayView(tv TodayView, now time.Time, lang string) TrayView {
	v := TrayView{Glyph: "empty"}
	switch {
	case tv.Due > 99:
		v.Text, v.Glyph = "99+", "filled"
	case tv.Due > 0:
		v.Text, v.Glyph = itoa(tv.Due), "filled"
	}
	switch {
	case tv.Due > 0:
		v.Status = DueTitleIn(tv.Due, lang)
	case tv.NextDueAt > 0 && lang == "ru":
		v.Status = "Следующая через " + FormatDurationIn(time.Duration(tv.NextDueAt-now.UnixMilli())*time.Millisecond, lang)
	case tv.NextDueAt > 0:
		v.Status = "Next one in " + FormatDuration(time.Duration(tv.NextDueAt-now.UnixMilli())*time.Millisecond)
	case lang == "ru":
		v.Status = "Ничего не запланировано"
	default:
		v.Status = "Nothing is scheduled"
	}
	return v
}

// mark is how a slot looks in the rail when it is not the current one.
func (x *Slot) mark() string {
	switch {
	case !x.Done:
		return "ahead"
	case x.Kind == "note":
		return "read"
	case x.Correct:
		return "right"
	}
	return "wrong"
}

func sessionView(st *State, d *deck.Deck, now time.Time) *SessionView {
	s := st.Session
	v := &SessionView{TopicName: s.TopicName, Kind: s.Kind, CanUndo: s.undo != nil, Suggested: -1, Chips: []Chip{}, Rail: []string{}}
	for i := range s.Slots {
		m := s.Slots[i].mark()
		if i == s.At {
			m = "current"
		}
		v.Rail = append(v.Rail, m)
	}
	v.Index, v.Total = s.At+1, len(s.Slots)
	v.CanBack = s.At > 0
	_, v.CanForward = s.ahead()
	v.Finished = s.Finished()

	x := s.Cur()
	if x == nil {
		v.Index = len(s.Slots)
		v.Ended = endView(st, d, now)
		return v
	}
	iv := &ItemView{Kind: x.Kind, ID: x.ID, Key: x.ID + "#" + itoa(x.Shown), Options: []string{}}
	if c := d.Card(x.ID); c != nil {
		iv.Topic = c.Topic
	} else if n := d.Note(x.ID); n != nil {
		iv.Topic = n.Topic
	}
	iv.TopicName = d.TopicName(iv.Topic)
	switch x.Kind {
	case "note":
		if n := d.Note(x.ID); n != nil {
			iv.Stem, iv.Body = n.TitleHTML, n.Body
		}
		v.Chips = noteChips()
		v.Suggested = 1 // "1 day": a note comes back once unless "Don't repeat" is chosen
	case "card":
		c := d.Card(x.ID)
		if c == nil {
			break
		}
		iv.Sheet = c.Sheet
		v.Chips = cardChips()
		if s.Kind == "write" {
			iv.Write, iv.Vars, iv.Expect = true, c.Vars, c.Write
			iv.Stem, iv.Fig = c.Q, c.Fig
			if x.HasAnswer {
				v.Feedback = &Feedback{Chosen: -1, Right: -1, Correct: x.Correct, Why: c.Why, Written: x.Written, Answer: c.A}
			}
		} else if x.Q != nil {
			iv.Options = x.Q.Options
			if x.Q.Reverse {
				iv.Reverse = true
				iv.Stem = html.EscapeString(ReverseStem)
				iv.Formula = c.A
			} else {
				iv.Stem = c.Q
				iv.Fig = c.Fig
			}
			if x.HasAnswer {
				v.Feedback = &Feedback{Chosen: x.Chosen, Right: x.Q.Right, Correct: x.Correct, Why: c.Why, Answer: c.A}
			}
		}
		if x.HasAnswer && !x.Done {
			v.Chips, v.Suggested = suggestChip(v.Chips, Suggest(st.Cards[x.ID], x.Correct, st.Settings))
		}
	}
	if x.Done {
		v.Review, v.Minutes, v.Chips, v.Suggested = true, x.Minutes, []Chip{}, -1
	}
	v.Item = iv
	return v
}

// suggestChip finds the chip for an interval, adding one before "Other"
// when no step matches (a fixed interval from the settings).
func suggestChip(chips []Chip, minutes int) ([]Chip, int) {
	for i, c := range chips {
		if c.Minutes == minutes {
			return chips, i
		}
	}
	at := len(chips) - 1
	out := append([]Chip{}, chips[:at]...)
	out = append(out, Chip{Label: FormatMinutes(minutes), Minutes: minutes}, chips[at])
	return out, at
}

func endView(st *State, d *deck.Deck, now time.Time) *EndView {
	s := st.Session
	e := &EndView{Answered: s.Answered, Right: s.Right, Missed: []Missed{}}
	for _, id := range s.Missed {
		if c := d.Card(id); c != nil {
			e.Missed = append(e.Missed, Missed{Title: c.Title, Answer: c.A})
		}
	}
	e.NextDueAt = nextDue(st, d, now, false)
	e.MoreNew = min(st.Settings.NewPerDay, countNew(st, d, s.Scope, s.Kind))
	e.CanAhead = anyScheduled(st, d, s.Scope, s.Kind)
	return e
}

// Library lists every card and note with its state, in deck order.
func Library(st *State, d *deck.Deck) []LibraryItem {
	out := make([]LibraryItem, 0, len(d.Cards)+len(d.Notes))
	for _, t := range d.Topics {
		for i := range d.Cards {
			c := &d.Cards[i]
			if c.Topic != t.ID {
				continue
			}
			it := LibraryItem{Kind: "card", ID: c.ID, Topic: c.Topic, Title: c.Title, Tier: c.Tier,
				Status: Status(st.Cards[c.ID]), Q: c.Q, A: c.A, Why: c.Why, QText: c.QText, Sheet: c.Sheet}
			if cs := st.Cards[c.ID]; cs != nil {
				it.DueAt = cs.DueAt
			}
			out = append(out, it)
		}
		for i := range d.Notes {
			n := &d.Notes[i]
			if n.Topic != t.ID {
				continue
			}
			it := LibraryItem{Kind: "note", ID: n.ID, Topic: n.Topic, Title: n.Title, A: n.Body, QText: n.Title, Status: "note"}
			if ns := st.Notes[n.ID]; ns != nil {
				it.Read, it.DueAt = ns.Read, ns.DueAt
			}
			out = append(out, it)
		}
	}
	return out
}

// reminderView says when the next reminder can come.
func reminderView(st *State, d *deck.Deck, now time.Time) ReminderView {
	v := ReminderView{Status: "off"}
	if !st.Settings.Remind {
		return v
	}
	if st.SnoozedUntil > now.UnixMilli() {
		v.SnoozedUntil = st.SnoozedUntil
	}
	v.NextAt = NextRemindAt(st, d, now)
	switch {
	case v.SnoozedUntil > 0:
		v.Status = "snoozed"
	case v.NextAt > 0:
		v.Status = "scheduled"
	default:
		v.Status = "idle"
	}
	return v
}
