package core

import (
	"html"
	"math/rand/v2"
	"strconv"

	"github.com/Publicthrone547/SAT_Formulix/internal/deck"
)

// ReverseStem is the prompt of a reverse question.
const ReverseStem = "What does this formula give?"

// reverseFamily returns up to all other eligible cards of the card's family,
// or nil when a reverse question is not allowed.
func reverseFamily(c *deck.Card, cs *CardState, st *State, d *deck.Deck) []*deck.Card {
	if !st.Settings.Reverse || c.Fam == "" || cs == nil || cs.Step < 2 {
		return nil
	}
	var others []*deck.Card
	for i := range d.Cards {
		o := &d.Cards[i]
		if o.ID == c.ID || o.Fam != c.Fam || !eligible(o, st.Cards[o.ID], st.Settings) {
			continue
		}
		others = append(others, o)
	}
	if len(others) < 3 {
		return nil
	}
	return others
}

// MakeQuestion builds the four options for a card. With probability 0.3 a
// card that allows it is asked in reverse: the formula is shown and the
// options are titles from its family.
func MakeQuestion(c *deck.Card, cs *CardState, st *State, d *deck.Deck, rng *rand.Rand) *Question {
	if others := reverseFamily(c, cs, st, d); others != nil && rng.Float64() < 0.3 {
		rng.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
		opts := []string{html.EscapeString(c.Title)}
		keys := []string{c.ID}
		for _, o := range others[:3] {
			opts = append(opts, html.EscapeString(o.Title))
			keys = append(keys, o.ID)
		}
		return shuffleQuestion(&Question{Reverse: true, Options: opts, Keys: keys, Right: 0}, rng)
	}
	idx := rng.Perm(len(c.X))[:3]
	opts := []string{c.A}
	keys := []string{"a"}
	for _, i := range idx {
		opts = append(opts, c.X[i])
		keys = append(keys, "x"+strconv.Itoa(i))
	}
	return shuffleQuestion(&Question{Options: opts, Keys: keys, Right: 0}, rng)
}

// shuffleQuestion puts the options in a random order and tracks the right one.
func shuffleQuestion(q *Question, rng *rand.Rand) *Question {
	right := q.Keys[q.Right]
	rng.Shuffle(len(q.Options), func(i, j int) {
		q.Options[i], q.Options[j] = q.Options[j], q.Options[i]
		q.Keys[i], q.Keys[j] = q.Keys[j], q.Keys[i]
	})
	for i, k := range q.Keys {
		if k == right {
			q.Right = i
		}
	}
	return q
}
