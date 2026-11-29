package tasks

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBook(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	b := NewBook(path)
	if b.Count("circ") != 0 || len(b.For("circ")) != 0 || b.For("circ") == nil {
		t.Fatal("a missing file is an empty book")
	}
	write := func(s string, at time.Time) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	write(`{"tasks":{"k1":{"id":"k1","html":"<p>One</p>","choices":[{"id":"A","html":"1"}],"right":"A"},"k2":{"id":"k2","answers":["7"]}},"cards":{"circ":["k2","k1"]}}`, now)
	if b.Count("circ") != 2 || b.Count("area") != 0 {
		t.Fatalf("count %d", b.Count("circ"))
	}
	if got := b.For("circ"); len(got) != 2 || got[0].ID != "k2" || got[1].Choices[0].ID != "A" {
		t.Fatalf("tasks %+v", got)
	}
	write(`{"tasks":{},"cards":{}}`, now.Add(time.Second))
	if b.Count("circ") != 0 {
		t.Fatal("a changed file is read again")
	}
	write(`not json`, now.Add(2*time.Second))
	if b.Count("circ") != 0 {
		t.Fatal("a broken file is an empty book")
	}
}
