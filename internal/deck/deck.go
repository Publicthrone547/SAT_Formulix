// Package deck holds the compiled deck: every card and note, with their math
// already rendered to HTML. deck.json is produced by `make deck` from the
// YAML files in content/ and committed.
package deck

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed deck.json
var raw []byte

type Topic struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Card is one question about one formula. Q, A, X and Why are HTML; Title
// and QText are plain text.
type Card struct {
	ID    string   `json:"id"`
	Topic string   `json:"topic"`
	Tier  string   `json:"tier"`
	Title string   `json:"title"`
	Sheet bool     `json:"sheet"`
	Fam   string   `json:"fam"`
	Fig   string   `json:"fig"`
	Q     string   `json:"q"`
	A     string   `json:"a"`
	X     []string `json:"x"`
	Why   string   `json:"why"`
	QText string   `json:"qText"`
	// Write is the answer as plain text ("((4)/(3)) pi r^(3)") when the card
	// can be asked as "write the formula"; empty otherwise. Vars are the
	// variables it uses.
	Write string   `json:"write"`
	Vars  []string `json:"vars"`
}

// Note is a tip that is only read. Body and TitleHTML are HTML; Title is
// plain text.
type Note struct {
	ID        string   `json:"id"`
	Topic     string   `json:"topic"`
	Title     string   `json:"title"`
	TitleHTML string   `json:"titleHtml"`
	Body      string   `json:"body"`
	For       []string `json:"for"`
}

type Deck struct {
	Topics []Topic `json:"topics"`
	Cards  []Card  `json:"cards"`
	Notes  []Note  `json:"notes"`

	cards  map[string]*Card
	notes  map[string]*Note
	topics map[string]string
	order  map[string]int
}

// Load parses the embedded deck.
func Load() (*Deck, error) { return Parse(raw) }

// Parse reads a compiled deck and indexes it.
func Parse(b []byte) (*Deck, error) {
	d := &Deck{}
	if err := json.Unmarshal(b, d); err != nil {
		return nil, fmt.Errorf("deck: %w", err)
	}
	d.index()
	return d, nil
}

func (d *Deck) index() {
	d.cards = make(map[string]*Card, len(d.Cards))
	d.notes = make(map[string]*Note, len(d.Notes))
	d.topics = make(map[string]string, len(d.Topics))
	d.order = make(map[string]int, len(d.Cards))
	for i := range d.Cards {
		d.cards[d.Cards[i].ID] = &d.Cards[i]
		d.order[d.Cards[i].ID] = i
	}
	for i := range d.Notes {
		d.notes[d.Notes[i].ID] = &d.Notes[i]
	}
	for _, t := range d.Topics {
		d.topics[t.ID] = t.Name
	}
}

// Card returns the card with this id, or nil.
func (d *Deck) Card(id string) *Card { return d.cards[id] }

// Note returns the note with this id, or nil.
func (d *Deck) Note(id string) *Note { return d.notes[id] }

// TopicName returns the display name of a topic.
func (d *Deck) TopicName(id string) string { return d.topics[id] }

// Order is the position of a card in the deck, for stable sorting.
func (d *Deck) Order(id string) int { return d.order[id] }

// New builds a deck from values, for tests.
func New(topics []Topic, cards []Card, notes []Note) *Deck {
	d := &Deck{Topics: topics, Cards: cards, Notes: notes}
	d.index()
	return d
}
