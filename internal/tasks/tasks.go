// Package tasks reads the practice tasks that go with the formulas. They are
// the owner's own question bank, rendered by `make tasks` into tasks.json in
// the data folder. They are never part of the app: without the file the app
// simply has no tasks.
package tasks

import (
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"
)

// Choice is one answer of a multiple-choice task.
type Choice struct {
	ID   string `json:"id"`
	HTML string `json:"html"`
}

// Task is one task. HTML is the text with its figure inline.
type Task struct {
	ID      string   `json:"id"`
	Source  string   `json:"source"`
	HTML    string   `json:"html"`
	Choices []Choice `json:"choices"` // empty when the answer is typed
	Right   string   `json:"right"`   // the id of the right choice
	Answers []string `json:"answers"` // the accepted typed answers
}

type file struct {
	Tasks map[string]Task     `json:"tasks"`
	Cards map[string][]string `json:"cards"`
}

// Book is the file, read again whenever it changes on disk.
type Book struct {
	path string

	mu   sync.Mutex
	mod  time.Time
	size int64
	data file
}

// NewBook opens the book at path. The file need not exist.
func NewBook(path string) *Book { return &Book{path: path} }

func (b *Book) refresh() {
	info, err := os.Stat(b.path)
	if err != nil {
		b.data, b.mod, b.size = file{}, time.Time{}, 0
		return
	}
	if info.ModTime().Equal(b.mod) && info.Size() == b.size {
		return
	}
	b.data, b.mod, b.size = file{}, info.ModTime(), info.Size()
	raw, err := os.ReadFile(b.path)
	if err == nil {
		err = json.Unmarshal(raw, &b.data)
	}
	if err != nil {
		b.data = file{}
		log.Printf("tasks unreadable file=%s err=%q", b.path, err)
		return
	}
	log.Printf("tasks read=%d cards=%d", len(b.data.Tasks), len(b.data.Cards))
}

// Count is how many tasks a card has.
func (b *Book) Count(card string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refresh()
	return len(b.data.Cards[card])
}

// For is the tasks of a card, in order.
func (b *Book) For(card string) []Task {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refresh()
	out := []Task{}
	for _, id := range b.data.Cards[card] {
		if t, ok := b.data.Tasks[id]; ok {
			out = append(out, t)
		}
	}
	return out
}
