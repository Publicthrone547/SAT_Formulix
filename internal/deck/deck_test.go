package deck

import (
	"strings"
	"testing"
)

func TestEmbeddedDeck(t *testing.T) {
	d, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Cards) != 169 || len(d.Notes) != 30 || len(d.Topics) != 9 {
		t.Fatalf("got %d cards, %d notes, %d topics", len(d.Cards), len(d.Notes), len(d.Topics))
	}
	fams := map[string]int{}
	for _, c := range d.Cards {
		if d.TopicName(c.Topic) == "" {
			t.Errorf("%s: topic %q", c.ID, c.Topic)
		}
		if c.Title == "" || strings.Contains(c.Title, "$") {
			t.Errorf("%s: title %q", c.ID, c.Title)
		}
		if c.Q == "" || c.A == "" || len(c.X) < 3 {
			t.Errorf("%s: incomplete", c.ID)
		}
		if c.Fam != "" {
			fams[c.Fam]++
		}
	}
	for f, n := range fams {
		if n < 4 {
			t.Errorf("family %s has %d cards", f, n)
		}
	}
	for _, n := range d.Notes {
		for _, id := range n.For {
			if d.Card(id) == nil {
				t.Errorf("%s: for %s", n.ID, id)
			}
		}
		if d.TopicName(n.Topic) == "" {
			t.Errorf("%s: topic", n.ID)
		}
	}
	if d.Card("vol-cone") == nil || d.Note("n-diameter") == nil || d.Order("area-rect") != 0 {
		t.Fatal("index")
	}
	if !strings.Contains(d.Card("vol-cone").A, "katex") {
		t.Fatal("math is not rendered")
	}
}
