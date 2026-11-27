package core

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/Publicthrone547/SAT_Formulix/internal/deck"
)

// Item is one entry of a session queue: a card or a note.
type Item struct {
	Kind string // card | note
	ID   string
}

// Question is a card as it is asked: four options, one of them right.
// Keys identify the options ("a", "x0".. for a forward question, card ids
// for a reverse one), so grading never compares rendered text.
type Question struct {
	Reverse bool
	Options []string // HTML
	Keys    []string
	Right   int
}

// Session is a running study session. It lives in memory only.
type Session struct {
	Scope     string // topic id, or "" for all topics
	Mode      string // due | ahead | more | all
	TopicName string
	Queue     []Item
	Current   *Item
	Q         *Question
	Chosen    int // -1 until the current card is answered
	Results   []string
	Answered  int
	Right     int
	Missed    []string // card ids, first miss first
	LastShown string
	Ended     bool
	Shown     int // counts the items shown, for ItemView.Key

	undo *undoRec
}

// undoRec is everything one Confirm changed.
type undoRec struct {
	sess         Session
	item         Item
	card         *CardState
	note         *NoteState
	dayKey       string
	day          *DayStat
	lastAnswerAt int64
}

func (s *Session) clone() Session {
	c := *s
	c.Queue = slices.Clone(s.Queue)
	c.Results = slices.Clone(s.Results)
	c.Missed = slices.Clone(s.Missed)
	if s.Current != nil {
		it := *s.Current
		c.Current = &it
	}
	c.undo = nil
	return c
}

// eligible reports whether a card may appear in a session under the
// settings (not set aside, tier and reference-sheet filters).
func eligible(c *deck.Card, cs *CardState, s Settings) bool {
	if cs != nil && cs.Aside {
		return false
	}
	if c.Tier == "B" && !s.IncludeLessCommon {
		return false
	}
	if c.Sheet && s.SkipSheet {
		return false
	}
	return true
}

// remainingNew is how many new cards today's allowance still admits.
func remainingNew(st *State, now time.Time) int {
	used := 0
	if d := st.Days[dateKey(now)]; d != nil {
		used = d.NewIntroduced
	}
	return max(0, st.Settings.NewPerDay-used)
}

type dueEntry struct {
	item  Item
	dueAt int64
	order int
}

// dueList is every due card and note in scope, most overdue first.
func dueList(st *State, d *deck.Deck, now time.Time, scope string) []dueEntry {
	var out []dueEntry
	for i := range d.Cards {
		c := &d.Cards[i]
		if scope != "" && c.Topic != scope {
			continue
		}
		cs := st.Cards[c.ID]
		if !eligible(c, cs, st.Settings) || !IsDue(cs, now) {
			continue
		}
		out = append(out, dueEntry{Item{"card", c.ID}, cs.DueAt, i})
	}
	for i := range d.Notes {
		n := &d.Notes[i]
		if scope != "" && n.Topic != scope {
			continue
		}
		if ns := st.Notes[n.ID]; noteDue(ns, now) {
			out = append(out, dueEntry{Item{"note", n.ID}, ns.DueAt, len(d.Cards) + i})
		}
	}
	slices.SortStableFunc(out, func(a, b dueEntry) int {
		if a.dueAt != b.dueAt {
			if a.dueAt < b.dueAt {
				return -1
			}
			return 1
		}
		return a.order - b.order
	})
	return out
}

// newCards is every eligible card in scope that was never answered, tier A
// first, in deck order or shuffled inside each tier.
func newCards(st *State, d *deck.Deck, scope string, rng *rand.Rand) []string {
	var a, b []string
	for i := range d.Cards {
		c := &d.Cards[i]
		if scope != "" && c.Topic != scope {
			continue
		}
		cs := st.Cards[c.ID]
		if !eligible(c, cs, st.Settings) || !isNew(cs) {
			continue
		}
		if c.Tier == "A" {
			a = append(a, c.ID)
		} else {
			b = append(b, c.ID)
		}
	}
	if st.Settings.Order != "topic" && rng != nil {
		rng.Shuffle(len(a), func(i, j int) { a[i], a[j] = a[j], a[i] })
		rng.Shuffle(len(b), func(i, j int) { b[i], b[j] = b[j], b[i] })
	}
	return append(a, b...)
}

// aheadCards are the ten eligible cards in scope scheduled soonest.
func aheadCards(st *State, d *deck.Deck, scope string) []Item {
	type e struct {
		id    string
		dueAt int64
		order int
	}
	var all []e
	for i := range d.Cards {
		c := &d.Cards[i]
		if scope != "" && c.Topic != scope {
			continue
		}
		cs := st.Cards[c.ID]
		if !eligible(c, cs, st.Settings) || cs == nil || cs.DueAt == 0 {
			continue
		}
		all = append(all, e{c.ID, cs.DueAt, i})
	}
	slices.SortStableFunc(all, func(a, b e) int {
		if a.dueAt != b.dueAt {
			if a.dueAt < b.dueAt {
				return -1
			}
			return 1
		}
		return a.order - b.order
	})
	var out []Item
	for _, x := range all[:min(10, len(all))] {
		out = append(out, Item{"card", x.id})
	}
	return out
}

// allCards is every eligible card in scope, whatever its schedule: the run
// through the whole deck. Shuffled, or in deck order with Order "topic".
func allCards(st *State, d *deck.Deck, scope string, rng *rand.Rand) []Item {
	var out []Item
	for i := range d.Cards {
		c := &d.Cards[i]
		if (scope == "" || c.Topic == scope) && eligible(c, st.Cards[c.ID], st.Settings) {
			out = append(out, Item{"card", c.ID})
		}
	}
	if st.Settings.Order != "topic" && rng != nil {
		rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	}
	return out
}

// BuildQueue lays out a session: due items, new cards mixed in one after
// every three due items, and notes where they help.
func BuildQueue(st *State, d *deck.Deck, now time.Time, scope, mode string, rng *rand.Rand) []Item {
	if mode == "ahead" {
		return aheadCards(st, d, scope)
	}
	if mode == "all" {
		return allCards(st, d, scope, rng)
	}
	due := dueList(st, d, now, scope)
	allow := remainingNew(st, now)
	if mode == "more" {
		allow = st.Settings.NewPerDay
	}
	fresh := newCards(st, d, scope, rng)
	fresh = fresh[:min(allow, len(fresh))]
	isFresh := map[string]bool{}
	for _, id := range fresh {
		isFresh[id] = true
	}

	var q []Item
	di, ni := 0, 0
	for di < len(due) || ni < len(fresh) {
		for k := 0; k < 3 && di < len(due); k++ {
			q = append(q, due[di].item)
			di++
		}
		if ni < len(fresh) {
			q = append(q, Item{"card", fresh[ni]})
			ni++
		}
	}
	if !st.Settings.ShowNotes {
		return q
	}

	placed := map[string]bool{}
	for _, it := range q {
		if it.Kind == "note" {
			placed[it.ID] = true
		}
	}
	unread := func(n *deck.Note) bool {
		ns := st.Notes[n.ID]
		return (ns == nil || !ns.Read) && !placed[n.ID] && (scope == "" || n.Topic == scope)
	}
	var out []Item
	for _, it := range q {
		if it.Kind == "card" && isFresh[it.ID] {
			for i := range d.Notes {
				n := &d.Notes[i]
				if unread(n) && slices.Contains(n.For, it.ID) {
					out = append(out, Item{"note", n.ID})
					placed[n.ID] = true
					break
				}
			}
		}
		out = append(out, it)
	}
	var loose []string
	for i := range d.Notes {
		n := &d.Notes[i]
		if len(n.For) == 0 && unread(n) {
			loose = append(loose, n.ID)
		}
	}
	if len(loose) == 0 {
		return out
	}
	var final []Item
	added := 0
	for i, it := range out {
		final = append(final, it)
		if (i+1)%8 == 0 && added < 3 && added < len(loose) {
			final = append(final, Item{"note", loose[added]})
			added++
		}
	}
	return final
}

// advance shows the next item of the queue, or ends the session. A card is
// never shown twice in a row.
func advance(st *State, d *deck.Deck, rng *rand.Rand) {
	s := st.Session
	s.Current, s.Q, s.Chosen = nil, nil, -1
	if len(s.Queue) > 0 && s.Queue[0].ID == s.LastShown {
		if len(s.Queue) > 1 {
			s.Queue[0], s.Queue[1] = s.Queue[1], s.Queue[0]
		} else {
			s.Queue = nil
		}
	}
	if len(s.Queue) == 0 {
		s.Ended = true
		return
	}
	it := s.Queue[0]
	s.Queue = s.Queue[1:]
	s.Current = &it
	s.Shown++
	if it.Kind == "card" {
		if c := d.Card(it.ID); c != nil {
			s.Q = MakeQuestion(c, st.Cards[it.ID], st, d, rng)
		}
	}
}

// requeue puts a card answered with a short interval back into the session:
// after three other items for one minute, at the end for up to ten.
func requeue(s *Session, it Item, minutes int) {
	switch {
	case minutes <= 1:
		pos := min(3, len(s.Queue))
		s.Queue = slices.Insert(s.Queue, pos, it)
	case minutes <= 10:
		s.Queue = append(s.Queue, it)
	}
}
