package core

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Publicthrone547/SAT_Formulix/internal/deck"
)

var t0 = time.Date(2026, 11, 28, 10, 0, 0, 0, time.Local)

func rng() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }

func card(id, topic, tier string, opts ...func(*deck.Card)) deck.Card {
	c := deck.Card{ID: id, Topic: topic, Tier: tier, Title: "Title " + id, Q: "Q " + id, A: "A " + id,
		X: []string{"X1 " + id, "X2 " + id, "X3 " + id, "X4 " + id}, QText: "Q " + id}
	for _, o := range opts {
		o(&c)
	}
	return c
}

func fam(f string) func(*deck.Card) { return func(c *deck.Card) { c.Fam = f } }
func sheet(c *deck.Card)            { c.Sheet = true }

// testDeck: topic t1 has a1..a6 (A, a1 on the reference sheet) and b1, b2
// (B); topic t2 has the volume family v1..v5.
func testDeck() *deck.Deck {
	var cards []deck.Card
	cards = append(cards, card("a1", "t1", "A", sheet))
	for _, id := range []string{"a2", "a3", "a4", "a5", "a6"} {
		cards = append(cards, card(id, "t1", "A"))
	}
	cards = append(cards, card("b1", "t1", "B"), card("b2", "t1", "B"))
	for _, id := range []string{"v1", "v2", "v3", "v4", "v5"} {
		cards = append(cards, card(id, "t2", "A", fam("volume"), func(c *deck.Card) { c.Write, c.Vars = "pi r^(2)h", []string{"h", "r"} }))
	}
	notes := []deck.Note{
		{ID: "n1", Topic: "t1", Title: "N1", TitleHTML: "N1", Body: "B1", For: []string{"a2"}},
		{ID: "n2", Topic: "t1", Title: "N2", TitleHTML: "N2", Body: "B2"},
	}
	return deck.New([]deck.Topic{{ID: "t1", Name: "One"}, {ID: "t2", Name: "Two"}}, cards, notes)
}

func quiet(st *State) *State {
	st.Settings.Order = "topic"
	st.Settings.ShowNotes = false
	st.Settings.Reverse = false
	return st
}

// seen marks a card answered once and due at the given time.
func seen(st *State, id string, due time.Time) *CardState {
	cs := &CardState{Step: 1, DueAt: due.UnixMilli(), IntervalMin: 10, Seen: 1, Right: 1}
	st.Cards[id] = cs
	return cs
}

func ids(q []Item) string {
	var out []string
	for _, it := range q {
		out = append(out, it.ID)
	}
	return strings.Join(out, " ")
}

func TestSuggest(t *testing.T) {
	s := DefaultSettings()
	cases := []struct {
		name    string
		cs      *CardState
		correct bool
		want    int
	}{
		{"wrong", &CardState{Step: 3, Seen: 4}, false, 1},
		{"right on a new card", nil, true, 10},
		{"right on a card with no answers", &CardState{Step: -1}, true, 10},
		{"right after step 1", &CardState{Step: 1, Seen: 1}, true, 1440},
		{"right after step 2", &CardState{Step: 2, Seen: 2}, true, 4320},
		{"right at the last step", &CardState{Step: 5, Seen: 9}, true, 43200},
	}
	for _, c := range cases {
		if got := Suggest(c.cs, c.correct, s); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
	s.Suggest, s.FixedMinutes = "fixed", 600
	if got := Suggest(&CardState{Step: 1, Seen: 1}, true, s); got != 600 {
		t.Errorf("fixed right: %d", got)
	}
	if got := Suggest(&CardState{Step: 1, Seen: 1}, false, s); got != 1 {
		t.Errorf("fixed wrong: %d", got)
	}
}

func TestStepFor(t *testing.T) {
	for m, want := range map[int]int{0: 0, 1: 0, 9: 0, 10: 1, 1439: 1, 1440: 2, 20000: 4, 43200: 5} {
		if got := StepFor(m); got != want {
			t.Errorf("StepFor(%d) = %d, want %d", m, got, want)
		}
	}
	cs := &CardState{Step: -1}
	Schedule(cs, t0, 1440, false)
	if cs.Step != 2 || cs.IntervalMin != 1440 || cs.Seen != 1 || cs.Wrong != 1 || cs.DueAt != t0.Add(24*time.Hour).UnixMilli() {
		t.Fatalf("schedule: %+v", cs)
	}
}

func TestStatus(t *testing.T) {
	cases := []struct {
		cs   *CardState
		want string
	}{
		{&CardState{Aside: true, Seen: 3, IntervalMin: 20000}, "aside"},
		{nil, "new"},
		{&CardState{Seen: 0, DueAt: 5}, "new"},
		{&CardState{Seen: 2, IntervalMin: 10080}, "known"},
		{&CardState{Seen: 5, IntervalMin: 10080, Wrong: 3}, "known"},
		{&CardState{Seen: 3, IntervalMin: 10, Wrong: 2}, "trouble"},
		{&CardState{Seen: 1, IntervalMin: 1440, Wrong: 1}, "learning"},
	}
	for i, c := range cases {
		if got := Status(c.cs); got != c.want {
			t.Errorf("case %d: got %s, want %s", i, got, c.want)
		}
	}
	if IsDue(&CardState{DueAt: t0.UnixMilli(), Aside: true}, t0) || !IsDue(&CardState{DueAt: t0.UnixMilli()}, t0) || IsDue(&CardState{}, t0) {
		t.Fatal("IsDue")
	}
}

func TestDueOrderAndMix(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	seen(st, "a3", t0.Add(-time.Hour))
	seen(st, "a4", t0.Add(-3*time.Hour))
	seen(st, "a5", t0.Add(-2*time.Hour))
	seen(st, "v1", t0.Add(-5*time.Hour))
	seen(st, "v2", t0.Add(-4*time.Hour))
	seen(st, "v3", t0.Add(time.Hour)) // not due yet
	st.Settings.NewPerDay = 3
	q := BuildQueue(st, d, t0, "", "due", "choose", rng())
	// Due most overdue first, one new card after every three due ones;
	// new cards in deck order, tier A first.
	if got := ids(q); got != "v1 v2 a4 a1 a5 a3 a2 a6" {
		t.Fatalf("queue %q", got)
	}
}

func TestAllowanceTiersAndFilters(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	st.Settings.NewPerDay = 20
	if got := ids(BuildQueue(st, d, t0, "t1", "due", "choose", rng())); got != "a1 a2 a3 a4 a5 a6 b1 b2" {
		t.Fatalf("tier order %q", got)
	}
	st.Settings.NewPerDay = 3
	st.Days[dateKey(t0)] = &DayStat{NewIntroduced: 2}
	if got := ids(BuildQueue(st, d, t0, "t1", "due", "choose", rng())); got != "a1" {
		t.Fatalf("allowance %q", got)
	}
	if got := ids(BuildQueue(st, d, t0, "t1", "more", "choose", rng())); got != "a1 a2 a3" {
		t.Fatalf("more %q", got)
	}
	st.Days = map[string]*DayStat{}
	st.Settings.NewPerDay = 20
	st.Settings.IncludeLessCommon = false
	st.Settings.SkipSheet = true
	if got := ids(BuildQueue(st, d, t0, "t1", "due", "choose", rng())); got != "a2 a3 a4 a5 a6" {
		t.Fatalf("filters %q", got)
	}
	st.Cards["a3"] = &CardState{Aside: true}
	if got := ids(BuildQueue(st, d, t0, "t1", "due", "choose", rng())); got != "a2 a4 a5 a6" {
		t.Fatalf("aside %q", got)
	}
}

func sorted(q []Item) string {
	var out []string
	for _, it := range q {
		out = append(out, it.ID)
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

func TestShuffledOrderIsRandom(t *testing.T) {
	d := testDeck()
	st := NewState()
	st.Settings.ShowNotes = false
	for i, id := range []string{"a1", "a2", "a3", "a4", "a5", "a6", "b1", "b2"} {
		seen(st, id, t0.Add(-time.Duration(20-i)*time.Minute))
	}
	// Due items: the same set every time, in an order that depends on the
	// random source, not on how overdue they are.
	orders := map[string]bool{}
	for seed := uint64(1); seed <= 20; seed++ {
		q := BuildQueue(st, d, t0, "t1", "due", "choose", rand.New(rand.NewPCG(seed, 9)))
		if sorted(q) != "a1 a2 a3 a4 a5 a6 b1 b2" {
			t.Fatalf("due set %q", ids(q))
		}
		orders[ids(q)] = true
	}
	if len(orders) < 15 {
		t.Fatalf("only %d different orders in 20 sessions", len(orders))
	}

	// New cards with no daily limit: fully shuffled, the less common ones
	// are not kept for the end.
	fresh := NewState()
	fresh.Settings.ShowNotes = false
	bEarly := 0
	for seed := uint64(1); seed <= 40; seed++ {
		q := BuildQueue(fresh, d, t0, "t1", "due", "choose", rand.New(rand.NewPCG(seed, 9)))
		if len(q) != 8 {
			t.Fatalf("new set %q", ids(q))
		}
		if strings.HasPrefix(q[0].ID, "b") || strings.HasPrefix(q[1].ID, "b") {
			bEarly++
		}
	}
	if bEarly == 0 {
		t.Fatal("less common cards never come early")
	}

	// With a daily limit the very common ones still come first.
	fresh.Settings.NewPerDay = 3
	for seed := uint64(1); seed <= 10; seed++ {
		q := BuildQueue(fresh, d, t0, "t1", "due", "choose", rand.New(rand.NewPCG(seed, 9)))
		if len(q) != 3 || !strings.HasPrefix(q[0].ID, "a") || !strings.HasPrefix(q[1].ID, "a") || !strings.HasPrefix(q[2].ID, "a") {
			t.Fatalf("limited %q", ids(q))
		}
	}
}

func TestSessionsDoNotOpenWithTheSameCard(t *testing.T) {
	d := testDeck()
	st := NewState()
	st.Settings.ShowNotes = false
	st.Settings.Reverse = false
	seen(st, "a1", t0.Add(-time.Hour))
	seen(st, "a2", t0.Add(-time.Hour))
	st.Settings.NewPerDay = 0
	r := rng()
	prev := ""
	for i := 0; i < 30; i++ {
		if _, err := StartSession(st, d, t0, "t1", "due", "choose", r); err != nil {
			t.Fatal(err)
		}
		first := st.Session.Cur().ID
		if first == prev {
			t.Fatalf("session %d opened with %s again", i, first)
		}
		prev = first
		Leave(st)
	}
}

func TestAheadIsRandomWhenShuffled(t *testing.T) {
	d := testDeck()
	st := NewState()
	for i, id := range []string{"a1", "a2", "a3", "a4", "a5", "a6", "b1", "b2", "v1", "v2", "v3", "v4", "v5"} {
		seen(st, id, t0.Add(time.Duration(i+1)*time.Hour))
	}
	orders := map[string]bool{}
	for seed := uint64(1); seed <= 12; seed++ {
		q := BuildQueue(st, d, t0, "", "ahead", "choose", rand.New(rand.NewPCG(seed, 3)))
		if len(q) != 10 {
			t.Fatalf("ahead %q", ids(q))
		}
		orders[ids(q)] = true
	}
	if len(orders) < 10 {
		t.Fatalf("only %d different picks in 12 sessions", len(orders))
	}
}

func TestAhead(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	for i, id := range []string{"a1", "a2", "a3", "a4", "a5", "a6", "b1", "b2", "v1", "v2", "v3"} {
		seen(st, id, t0.Add(time.Duration(11-i)*time.Hour))
	}
	q := BuildQueue(st, d, t0, "", "ahead", "choose", rng())
	if len(q) != 10 || q[0].ID != "v3" || q[9].ID != "a2" {
		t.Fatalf("ahead %q", ids(q))
	}
}

func TestNotesPlacement(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	st.Settings.ShowNotes = true
	st.Settings.NewPerDay = 20
	q := BuildQueue(st, d, t0, "t1", "due", "choose", rng())
	// n1 comes right before a2; n2 (no cards) after the eighth item.
	if got := ids(q); got != "a1 n1 a2 a3 a4 a5 a6 b1 n2 b2" {
		t.Fatalf("notes %q", got)
	}
	st.Notes["n1"] = &NoteState{Read: true}
	st.Notes["n2"] = &NoteState{Read: true, DueAt: t0.Add(-time.Minute).UnixMilli()}
	q = BuildQueue(st, d, t0, "t1", "due", "choose", rng())
	if got := ids(q); got != "n2 a1 a2 a3 a4 a5 a6 b1 b2" {
		t.Fatalf("read notes %q", got)
	}
}

// start opens a session on a deck where every listed card is due.
func start(t *testing.T, d *deck.Deck, st *State, scope string) {
	t.Helper()
	if _, err := StartSession(st, d, t0, scope, "due", "choose", rng()); err != nil {
		t.Fatal(err)
	}
}

func answerRight(t *testing.T, st *State) {
	t.Helper()
	if err := Answer(st, st.Session.Cur().Q.Right); err != nil {
		t.Fatal(err)
	}
}

// aheadOf is what is still to come after the current item.
func aheadOf(s *Session) []Item {
	var out []Item
	for _, i := range s.open() {
		out = append(out, s.Slots[i].Item)
	}
	return out
}

func TestMove(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	st.Settings.NewPerDay = 0
	for i, id := range []string{"a1", "a2", "a3"} {
		seen(st, id, t0.Add(-time.Duration(10-i)*time.Minute))
	}
	start(t, d, st, "t1")
	at := func() string { return st.Session.Cur().ID }
	move := func(delta int) {
		t.Helper()
		if err := Move(st, d, delta, rng()); err != nil {
			t.Fatal(err)
		}
	}
	if err := Move(st, d, -1, rng()); err != ErrNoMove {
		t.Fatalf("back from the first: %v", err)
	}
	if v := View(st, d, t0).Session; v.CanBack || !v.CanForward || v.Index != 1 || v.Total != 3 {
		t.Fatalf("first %+v", v)
	}
	// Pass over a1, answer a2, and look back at it.
	opts := append([]string{}, st.Session.Cur().Q.Options...)
	move(1)
	answerRight(t, st)
	_ = Confirm(st, d, t0, 1440, rng())
	if at() != "a3" {
		t.Fatalf("after a2 %s", at())
	}
	move(-1)
	v := View(st, d, t0).Session
	if at() != "a2" || !v.Review || v.Minutes != 1440 || len(v.Chips) != 0 || v.Feedback == nil || !v.Feedback.Correct {
		t.Fatalf("review %+v", v)
	}
	if err := Confirm(st, d, t0, 1, rng()); err != ErrAnswered {
		t.Fatalf("confirming twice: %v", err)
	}
	if err := Answer(st, 0); err != ErrAnswered {
		t.Fatalf("answering twice: %v", err)
	}
	if n := st.Days[dateKey(t0)].Answered; n != 1 {
		t.Fatalf("answered %d", n)
	}
	// a1 is as it was: open, with the same options.
	move(-1)
	if at() != "a1" || !slices.Equal(st.Session.Cur().Q.Options, opts) || View(st, d, t0).Session.Review {
		t.Fatalf("a1 %+v", st.Session.Cur())
	}
	move(1)
	move(1)
	// The last one leads back to the one passed over, not to the end.
	answerRight(t, st)
	_ = Confirm(st, d, t0, 1440, rng())
	if at() != "a1" || st.Session.Ended() {
		t.Fatalf("after a3 %s", at())
	}
	if v := View(st, d, t0).Session; v.Finished || strings.Join(v.Rail, " ") != "current right right" {
		t.Fatalf("rail %v", v.Rail)
	}
	answerRight(t, st)
	_ = Confirm(st, d, t0, 1440, rng())
	if v := View(st, d, t0).Session; v.Ended == nil || v.Ended.Answered != 3 || v.CanForward || !v.CanBack || !v.Finished {
		t.Fatalf("end %+v", v)
	}
	// Back from the end screen and forward to it again.
	move(-1)
	if v := View(st, d, t0).Session; at() != "a3" || !v.Review || v.Ended != nil {
		t.Fatalf("back from the end %+v", v)
	}
	move(1)
	if !st.Session.Ended() {
		t.Fatal("forward to the end")
	}
}

func TestMoveFromTheOnlyOneLeft(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	st.Settings.NewPerDay = 0
	seen(st, "a1", t0.Add(-time.Minute))
	start(t, d, st, "t1")
	if err := Move(st, d, 1, rng()); err != ErrNoMove || View(st, d, t0).Session.CanForward {
		t.Fatalf("the only question cannot be passed over: %v", err)
	}
}

func TestRequeue(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	st.Settings.NewPerDay = 0
	for i, id := range []string{"a1", "a2", "a3", "a4", "a5", "a6"} {
		seen(st, id, t0.Add(-time.Duration(10-i)*time.Minute))
	}
	start(t, d, st, "t1")
	if st.Session.Cur().ID != "a1" {
		t.Fatalf("first %s", st.Session.Cur().ID)
	}
	answerRight(t, st)
	if err := Confirm(st, d, t0, 1, rng()); err != nil {
		t.Fatal(err)
	}
	// Shown: a2; ahead: a3 a4 a1 a5 a6.
	if got := st.Session.Cur().ID + " " + ids(aheadOf(st.Session)); got != "a2 a3 a4 a1 a5 a6" {
		t.Fatalf("1 min %q", got)
	}
	answerRight(t, st)
	_ = Confirm(st, d, t0, 10, rng())
	if got := st.Session.Cur().ID + " " + ids(aheadOf(st.Session)); got != "a3 a4 a1 a5 a6 a2" {
		t.Fatalf("10 min %q", got)
	}
	answerRight(t, st)
	_ = Confirm(st, d, t0, 1440, rng())
	if got := st.Session.Cur().ID + " " + ids(aheadOf(st.Session)); got != "a4 a1 a5 a6 a2" {
		t.Fatalf("1 day %q", got)
	}
}

func TestNeverTwiceInARowAndEnd(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	st.Settings.NewPerDay = 0
	seen(st, "a1", t0.Add(-2*time.Minute))
	seen(st, "a2", t0.Add(-time.Minute))
	start(t, d, st, "t1")
	answerRight(t, st) // a1
	_ = Confirm(st, d, t0, 1, rng())
	// a1 went back in after the only other item: a2, then a1.
	if st.Session.Cur().ID != "a2" {
		t.Fatalf("current %s", st.Session.Cur().ID)
	}
	answerRight(t, st) // a2, back in at position 1 behind a1
	_ = Confirm(st, d, t0, 1, rng())
	if st.Session.Cur().ID != "a1" || ids(aheadOf(st.Session)) != "a2" {
		t.Fatalf("got %s %q", st.Session.Cur().ID, ids(aheadOf(st.Session)))
	}
	answerRight(t, st) // a1 again; queue a2 a1 → a2 shown
	_ = Confirm(st, d, t0, 10, rng())
	if st.Session.Cur().ID != "a2" {
		t.Fatalf("current %s", st.Session.Cur().ID)
	}
	answerRight(t, st) // a2; the queue holds only a1... then a2 is put back
	_ = Confirm(st, d, t0, 1440, rng())
	if st.Session.Cur().ID != "a1" {
		t.Fatalf("current %s", st.Session.Cur().ID)
	}
	answerRight(t, st) // a1 with 1 min: the only item left is itself
	_ = Confirm(st, d, t0, 1, rng())
	if !st.Session.Ended() || st.Session.Cur() != nil {
		t.Fatal("the session should end instead of repeating a1")
	}
	v := View(st, d, t0).Session
	if v.Ended == nil || v.Ended.Answered != 5 || v.Ended.Right != 5 {
		t.Fatalf("end %+v", v.Ended)
	}
}

func TestUndo(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	st.Settings.NewPerDay = 5
	start(t, d, st, "t1")
	first := st.Session.Cur().ID
	if err := Undo(st); err != ErrNoUndo {
		t.Fatalf("undo before any answer: %v", err)
	}
	if err := Confirm(st, d, t0, 10, rng()); err != ErrNotAnswered {
		t.Fatalf("confirm unanswered: %v", err)
	}
	_ = Answer(st, (st.Session.Cur().Q.Right+1)%4)
	if err := Answer(st, 0); err != ErrAnswered {
		t.Fatalf("second answer: %v", err)
	}
	_ = Confirm(st, d, t0, 1, rng())
	if st.Cards[first] == nil || st.Days[dateKey(t0)].NewIntroduced != 1 || st.Cards[first].Wrong != 1 {
		t.Fatalf("after confirm %+v %+v", st.Cards[first], st.Days[dateKey(t0)])
	}
	second := st.Session.Cur().ID
	_ = Answer(st, 0)
	if err := Undo(st); err != nil {
		t.Fatal(err)
	}
	if st.Session.Cur().ID != first || st.Session.Cur().Chosen != -1 {
		t.Fatalf("undo shows %s chosen %d", st.Session.Cur().ID, st.Session.Cur().Chosen)
	}
	if st.Cards[first] != nil || st.Days[dateKey(t0)] != nil || st.LastAnswerAt != 0 {
		t.Fatal("undo did not restore the state")
	}
	if aheadOf(st.Session)[0].ID != second || st.Session.Slots[0].Done {
		t.Fatalf("queue %q", ids(aheadOf(st.Session)))
	}
	if err := Undo(st); err != ErrNoUndo {
		t.Fatalf("second undo: %v", err)
	}
}

func TestNoteConfirm(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	st.Settings.ShowNotes = true
	st.Settings.NewPerDay = 2
	start(t, d, st, "t1") // a1, n1, a2
	answerRight(t, st)
	_ = Confirm(st, d, t0, 1440, rng())
	if st.Session.Cur().Kind != "note" {
		t.Fatalf("current %+v", st.Session.Cur())
	}
	v := View(st, d, t0).Session
	if v.Chips[v.Suggested].Minutes != 1440 || v.Item.Body != "B1" {
		t.Fatalf("note view %+v", v)
	}
	_ = Confirm(st, d, t0, 0, rng())
	if ns := st.Notes["n1"]; ns == nil || !ns.Read || ns.DueAt != 0 {
		t.Fatalf("note %+v", ns)
	}
	if st.Session.Slots[1].mark() != "read" {
		t.Fatal("rail")
	}
}

func TestQuestion(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	r := rng()
	c := d.Card("a2")
	pos := make([]int, 4)
	const n = 4000
	for i := 0; i < n; i++ {
		q := MakeQuestion(c, nil, st, d, r)
		if len(q.Options) != 4 || q.Options[q.Right] != c.A {
			t.Fatalf("question %+v", q)
		}
		seen := map[string]bool{}
		rights := 0
		for _, o := range q.Options {
			if seen[o] {
				t.Fatalf("repeated option %q", o)
			}
			seen[o] = true
			if o == c.A {
				rights++
			}
		}
		if rights != 1 {
			t.Fatal("not exactly one right option")
		}
		pos[q.Right]++
	}
	for i, p := range pos {
		if f := float64(p) / n; f < 0.22 || f > 0.28 {
			t.Errorf("position %d holds the right answer %.3f of the time", i, f)
		}
	}
}

func TestReverse(t *testing.T) {
	d := testDeck()
	st := NewState()
	r := rng()
	v1 := d.Card("v1")
	known := &CardState{Step: 2, Seen: 3}
	count := func(cs *CardState) int {
		n := 0
		for i := 0; i < 1000; i++ {
			if MakeQuestion(v1, cs, st, d, r).Reverse {
				n++
			}
		}
		return n
	}
	if n := count(known); n < 240 || n > 360 {
		t.Fatalf("reverse %d of 1000", n)
	}
	q := func() *Question {
		for {
			if q := MakeQuestion(v1, known, st, d, r); q.Reverse {
				return q
			}
		}
	}()
	if q.Options[q.Right] != "Title v1" || q.Keys[q.Right] != "v1" {
		t.Fatalf("reverse %+v", q)
	}
	if count(&CardState{Step: 1, Seen: 1}) != 0 {
		t.Error("reverse before step 2")
	}
	if count(nil) != 0 {
		t.Error("reverse on a new card")
	}
	if MakeQuestion(d.Card("a2"), known, st, d, r).Reverse {
		t.Error("reverse without a family")
	}
	st.Settings.Reverse = false
	if count(known) != 0 {
		t.Error("reverse while the setting is off")
	}
	st.Settings.Reverse = true
	st.Cards["v2"] = &CardState{Aside: true}
	st.Cards["v3"] = &CardState{Aside: true}
	if count(known) != 0 {
		t.Error("reverse with fewer than three eligible others")
	}
}

func TestTick(t *testing.T) {
	d := testDeck()
	st := NewState()
	at := t0 // 10:00
	if acts, changed := Tick(st, d, at); len(acts) != 0 || !changed {
		t.Fatalf("nothing due: %v %v", acts, changed)
	}
	if _, changed := Tick(st, d, at.Add(time.Second)); changed {
		t.Fatal("changed without a change")
	}
	seen(st, "a1", at.Add(5*time.Minute))
	acts, _ := Tick(st, d, at.Add(5*time.Minute))
	if len(acts) != 1 || acts[0].Kind != "remind" || acts[0].Title != "1 formula is due" || acts[0].Body != "Title a1." {
		t.Fatalf("remind %+v", acts)
	}
	seen(st, "a2", at.Add(6*time.Minute))
	if acts, _ := Tick(st, d, at.Add(30*time.Minute)); len(acts) != 0 {
		t.Fatalf("again within the hour: %+v", acts)
	}
	seen(st, "a3", at)
	acts, _ = Tick(st, d, at.Add(65*time.Minute))
	if len(acts) != 1 || acts[0].Title != "3 formulas are due" || acts[0].Body != "Title a3, Title a1 and 1 more." {
		t.Fatalf("plural %+v", acts)
	}

	st.LastRemindAt = 0
	Snooze(st, at.Add(70*time.Minute), 60)
	if acts, _ := Tick(st, d, at.Add(100*time.Minute)); len(acts) != 0 {
		t.Fatal("reminded while snoozed")
	}
	if acts, _ := Tick(st, d, at.Add(131*time.Minute)); len(acts) != 1 {
		t.Fatal("no reminder after the snooze")
	}

	st.LastRemindAt = 0
	st.LastAnswerAt = at.Add(200 * time.Minute).UnixMilli()
	if acts, _ := Tick(st, d, at.Add(205*time.Minute)); len(acts) != 0 {
		t.Fatal("reminded right after an answer")
	}
	night := time.Date(2026, 11, 28, 22, 30, 0, 0, time.Local)
	if acts, _ := Tick(st, d, night); len(acts) != 0 {
		t.Fatal("reminded outside the window")
	}
	morning := time.Date(2026, 11, 29, 8, 59, 0, 0, time.Local)
	if acts, _ := Tick(st, d, morning); len(acts) != 0 {
		t.Fatal("reminded before the window")
	}
	st.Settings.Remind = false
	if acts, _ := Tick(st, d, morning.Add(2*time.Hour)); len(acts) != 0 {
		t.Fatal("reminded while off")
	}
	st.Settings.Remind = true

	// The due count reaching zero clears the delivered reminder.
	st.Cards = map[string]*CardState{}
	acts, changed := Tick(st, d, morning.Add(3*time.Hour))
	if !changed || len(acts) != 1 || acts[0].Kind != "clear" {
		t.Fatalf("clear %+v %v", acts, changed)
	}
}

func TestDueTitle(t *testing.T) {
	if DueTitle(1) != "1 formula is due" || DueTitle(12) != "12 formulas are due" {
		t.Fatal(DueTitle(1), DueTitle(12))
	}
	for d, want := range map[time.Duration]string{
		48 * time.Second: "48 s", 12 * time.Minute: "12 min", 3 * time.Hour: "3 h", 48 * time.Hour: "2 days",
		24 * time.Hour: "1 day", 7 * 24 * time.Hour: "1 week", 21 * 24 * time.Hour: "3 weeks", 30 * 24 * time.Hour: "1 month",
	} {
		if got := FormatDuration(d); got != want {
			t.Errorf("%v: %q, want %q", d, got, want)
		}
	}
}

func TestView(t *testing.T) {
	d := testDeck()
	st := NewState()
	snap := View(st, d, t0)
	if !snap.Today.FirstRun || snap.Today.Due != 0 || snap.Today.NewReady != 13 || snap.Today.TotalCards != 13 || snap.Tray.Text != "" || snap.Tray.Status != "Nothing is scheduled" {
		t.Fatalf("first run %+v %+v", snap.Today, snap.Tray)
	}
	seen(st, "a1", t0.Add(-time.Minute))
	st.Cards["a2"] = &CardState{Seen: 3, Wrong: 2, IntervalMin: 10, DueAt: t0.Add(time.Hour).UnixMilli()}
	st.Cards["a3"] = &CardState{Seen: 3, IntervalMin: 10080, DueAt: t0.Add(7 * 24 * time.Hour).UnixMilli()}
	st.Cards["b1"] = &CardState{Aside: true}
	st.Settings.NewPerDay = 15
	st.Days[dateKey(t0)] = &DayStat{NewIntroduced: 10}
	snap = View(st, d, t0)
	tv := snap.Today
	if tv.FirstRun || tv.Due != 1 || tv.NewReady != 5 || tv.NextDueAt != 0 || tv.Known != 1 || tv.Learning != 1 || tv.Trouble != 1 || tv.New != 9 {
		t.Fatalf("today %+v", tv)
	}
	got := []string{}
	for _, b := range tv.Topics[0].Bubbles {
		got = append(got, b.Status)
	}
	if strings.Join(got, " ") != "learning trouble known new new new aside new" {
		t.Fatalf("bubbles %v", got)
	}
	if tv.Topics[0].Due != 1 || tv.Topics[0].New != 4 || tv.Topics[1].New != 5 {
		t.Fatalf("topics %+v", tv.Topics)
	}
	if snap.Tray.Text != "1" || snap.Tray.Glyph != "filled" || snap.Tray.Status != "1 formula is due" {
		t.Fatalf("tray %+v", snap.Tray)
	}
	st.Cards["a1"].DueAt = t0.Add(30 * time.Minute).UnixMilli()
	snap = View(st, d, t0)
	if snap.Today.NextDueAt != t0.Add(30*time.Minute).UnixMilli() || snap.Tray.Status != "Next one in 30 min" {
		t.Fatalf("next %+v %+v", snap.Today, snap.Tray)
	}
}

func TestFeedbackChips(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	st.Settings.NewPerDay = 3
	start(t, d, st, "t1")
	answerRight(t, st)
	v := View(st, d, t0).Session
	if !v.Feedback.Correct || v.Chips[v.Suggested].Minutes != 10 || len(v.Chips) != 7 || v.Index != 1 || v.Total != 3 {
		t.Fatalf("feedback %+v", v)
	}
	st.Settings.Suggest, st.Settings.FixedMinutes = "fixed", 120
	v = View(st, d, t0).Session
	if v.Chips[v.Suggested].Minutes != 120 || v.Chips[v.Suggested].Label != "2 h" || v.Chips[len(v.Chips)-1].Minutes != -1 {
		t.Fatalf("fixed chips %+v", v.Chips)
	}
}

func TestSettingsAndErase(t *testing.T) {
	st := NewState()
	s := st.Settings
	s.NewPerDay, s.RemindEveryMin, s.LaunchAtLogin = 5000, 45, false
	acts := UpdateSettings(st, s)
	if st.Settings.NewPerDay != AllNew || st.Settings.RemindEveryMin != 60 || len(acts) != 1 || acts[0].Kind != "autostart" || acts[0].On {
		t.Fatalf("settings %+v %+v", st.Settings, acts)
	}
	st.Cards["a1"] = &CardState{Seen: 1}
	EraseAll(st)
	if len(st.Cards) != 0 || st.Settings.NewPerDay != AllNew {
		t.Fatal("erase")
	}
}

func TestAllFormulas(t *testing.T) {
	d := testDeck()
	st := NewState()
	if st.Settings.NewPerDay != AllNew {
		t.Fatal("the default is every new formula")
	}
	st.Settings.ShowNotes = false
	if q := BuildQueue(st, d, t0, "", "due", "choose", rng()); len(q) != 13 {
		t.Fatalf("all new cards in one day: %d", len(q))
	}
	seen(st, "a1", t0.Add(time.Hour))
	st.Cards["a2"] = &CardState{Aside: true}
	q := BuildQueue(st, d, t0, "", "all", "choose", rng())
	if len(q) != 12 {
		t.Fatalf("the run through every formula: %d", len(q))
	}
	if _, err := StartSession(st, d, t0, "", "all", "choose", rng()); err != nil || st.Session.TopicName != "Every formula" {
		t.Fatalf("start all: %v %+v", err, st.Session)
	}
	old := &State{Version: 1, Settings: DefaultSettings()}
	old.Settings.NewPerDay = 15
	old.Fix()
	if old.Settings.NewPerDay != AllNew || !old.Settings.LaunchAtLogin || old.Version != StateVersion {
		t.Fatalf("migration %+v", old.Settings)
	}
}

func TestNextRemindAt(t *testing.T) {
	d := testDeck()
	st := NewState()
	if NextRemindAt(st, d, t0) != 0 || View(st, d, t0).Reminder.Status != "idle" {
		t.Fatal("nothing scheduled")
	}
	seen(st, "a1", t0.Add(30*time.Minute))
	if got := NextRemindAt(st, d, t0); got != t0.Add(30*time.Minute).UnixMilli() {
		t.Fatalf("when a card comes due: %v", time.UnixMilli(got))
	}
	st.LastAnswerAt = t0.Add(25 * time.Minute).UnixMilli()
	if got := NextRemindAt(st, d, t0); got != t0.Add(35*time.Minute).UnixMilli() {
		t.Fatalf("ten minutes after an answer: %v", time.UnixMilli(got))
	}
	late := time.Date(2026, 11, 28, 21, 55, 0, 0, time.Local)
	st.LastAnswerAt = 0
	st.LastRemindAt = late.Add(-50 * time.Minute).UnixMilli()
	seen(st, "a1", late.Add(-time.Hour))
	want := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local).UnixMilli()
	if got := NextRemindAt(st, d, late); got != want {
		t.Fatalf("after the window: %v", time.UnixMilli(got))
	}
	Snooze(st, late, 60)
	if v := View(st, d, late).Reminder; v.Status != "snoozed" || v.SnoozedUntil == 0 {
		t.Fatalf("snoozed %+v", v)
	}
	st.Settings.Remind = false
	if View(st, d, late).Reminder.Status != "off" {
		t.Fatal("off")
	}
}

func TestWrite(t *testing.T) {
	d := testDeck()
	st := quiet(NewState())
	// Only cards with a plain formula are asked in a write session, and no notes.
	st.Settings.ShowNotes = true
	if q := BuildQueue(st, d, t0, "", "due", "write", rng()); ids(q) != "v1 v2 v3 v4 v5" {
		t.Fatalf("write queue %q", ids(q))
	}
	if q := BuildQueue(st, d, t0, "", "all", "write", rng()); len(q) != 5 {
		t.Fatalf("write all %d", len(q))
	}
	if _, err := StartSession(st, d, t0, "", "due", "write", rng()); err != nil {
		t.Fatal(err)
	}
	if st.Session.Cur().Q != nil || st.Session.Kind != "write" {
		t.Fatal("a written card has no options")
	}
	v := View(st, d, t0).Session
	if !v.Item.Write || v.Item.Expect != "pi r^(2)h" || len(v.Item.Options) != 0 || v.Feedback != nil {
		t.Fatalf("write item %+v", v.Item)
	}
	if err := Answer(st, 0); err != ErrBadOption {
		t.Fatalf("choosing in a write session: %v", err)
	}
	if err := AnswerWritten(st, "pir^2h", true); err != nil {
		t.Fatal(err)
	}
	if err := AnswerWritten(st, "x", false); err != ErrAnswered {
		t.Fatalf("second answer %v", err)
	}
	v = View(st, d, t0).Session
	if !v.Feedback.Correct || v.Feedback.Written != "pir^2h" || v.Feedback.Answer != "A v1" || v.Chips[v.Suggested].Minutes != 10 {
		t.Fatalf("feedback %+v", v.Feedback)
	}
	_ = Confirm(st, d, t0, 10, rng())
	if cs := st.Cards["v1"]; cs == nil || cs.Right != 1 {
		t.Fatalf("v1 %+v", cs)
	}
	_ = AnswerWritten(st, "", false) // "I don't know"
	_ = Confirm(st, d, t0, 1, rng())
	if cs := st.Cards["v2"]; cs == nil || cs.Wrong != 1 {
		t.Fatalf("v2 %+v", cs)
	}
	_ = Undo(st)
	if st.Cards["v2"] != nil || st.Session.Cur().HasAnswer || st.Session.Cur().ID != "v2" {
		t.Fatal("undo in a write session")
	}
	tv := View(st, d, t0).Today
	if tv.WriteTotal != 5 || tv.WriteNew != 4 {
		t.Fatalf("today write %+v", tv)
	}
}

func TestLevelAndStreak(t *testing.T) {
	for want, cs := range map[int]*CardState{
		0: nil, 1: {Seen: 1, IntervalMin: 10}, 2: {Seen: 2, IntervalMin: 1440},
		3: {Seen: 3, IntervalMin: 4320}, 4: {Seen: 4, IntervalMin: 43200},
	} {
		if got := Level(cs); got != want {
			t.Errorf("level %d, want %d", got, want)
		}
	}
	st := NewState()
	if Streak(st, t0) != 0 {
		t.Fatal("no streak yet")
	}
	st.Days[dateKey(t0.AddDate(0, 0, -1))] = &DayStat{Answered: 3}
	st.Days[dateKey(t0.AddDate(0, 0, -2))] = &DayStat{Answered: 1}
	st.Days[dateKey(t0.AddDate(0, 0, -4))] = &DayStat{Answered: 9}
	if got := Streak(st, t0); got != 2 {
		t.Fatalf("streak alive from yesterday: %d", got)
	}
	st.Days[dateKey(t0)] = &DayStat{Answered: 5, Right: 4}
	if got := Streak(st, t0); got != 3 {
		t.Fatalf("streak with today: %d", got)
	}
	d := testDeck()
	seen(st, "a1", t0.Add(time.Hour))
	seen(st, "v1", t0.Add(time.Hour))
	tv := View(st, d, t0).Today
	if tv.Lit != 2 || tv.Streak != 3 || tv.AnsweredToday != 5 || tv.RightToday != 4 {
		t.Fatalf("today %+v", tv)
	}
	if tv.Topics[0].Lit != 1 || tv.Topics[0].Bubbles[0].Level != 1 || tv.Topics[1].Writable != 5 || tv.Topics[1].WriteNew != 4 || tv.Topics[0].Writable != 0 {
		t.Fatalf("topics %+v", tv.Topics)
	}
}

func TestRussian(t *testing.T) {
	for n, want := range map[int]string{
		1: "Пора повторить 1 формулу", 2: "Пора повторить 2 формулы", 5: "Пора повторить 5 формул",
		11: "Пора повторить 11 формул", 21: "Пора повторить 21 формулу", 23: "Пора повторить 23 формулы", 112: "Пора повторить 112 формул",
	} {
		if got := DueTitleIn(n, "ru"); got != want {
			t.Errorf("%d: %q", n, got)
		}
	}
	for d, want := range map[time.Duration]string{
		48 * time.Second: "48 с", 12 * time.Minute: "12 мин", 3 * time.Hour: "3 ч", 24 * time.Hour: "1 день",
		48 * time.Hour: "2 дня", 5 * 24 * time.Hour: "5 дней", 7 * 24 * time.Hour: "1 неделя", 21 * 24 * time.Hour: "3 недели", 30 * 24 * time.Hour: "1 месяц",
	} {
		if got := FormatDurationIn(d, "ru"); got != want {
			t.Errorf("%v: %q", d, got)
		}
	}
	d := testDeck()
	st := NewState()
	st.Settings.Lang = "ru"
	seen(st, "a1", t0)
	seen(st, "a2", t0)
	seen(st, "a3", t0)
	acts, _ := Tick(st, d, t0)
	if len(acts) != 1 || acts[0].Title != "Пора повторить 3 формулы" || !strings.HasSuffix(acts[0].Body, " и ещё 1.") {
		t.Fatalf("russian reminder %+v", acts)
	}
	if s := Sanitize(Settings{Lang: "de"}); s.Lang != "en" {
		t.Fatal("unknown language")
	}
}
