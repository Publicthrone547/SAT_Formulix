package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Publicthrone547/SAT_Formulix/internal/core"
)

func TestRoundTrip(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st, notice, err := s.Load()
	if err != nil || notice != "" || st.Settings.NewPerDay != core.AllNew {
		t.Fatalf("new state: %v %q %+v", err, notice, st.Settings)
	}
	st.Cards["vol-cone"] = &core.CardState{Step: 1, DueAt: 123, IntervalMin: 10, Seen: 1, Right: 1}
	st.Notes["n-diameter"] = &core.NoteState{Read: true}
	st.Settings.Reverse = false
	if err := s.Save(st); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(s.Path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("file mode %v %v", info.Mode(), err)
	}
	s2, _ := Open(s.Dir)
	got, _, err := s2.Load()
	if err != nil || got.Cards["vol-cone"].DueAt != 123 || !got.Notes["n-diameter"].Read || got.Settings.Reverse {
		t.Fatalf("loaded %+v %v", got, err)
	}
}

func TestMissingSettingsGetDefaults(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	_ = os.WriteFile(s.Path, []byte(`{"version":2,"settings":{"newPerDay":7}}`), 0o600)
	st, _, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	want := core.DefaultSettings()
	want.NewPerDay = 7
	if st.Settings != want || st.Cards == nil || st.Days == nil {
		t.Fatalf("settings %+v", st.Settings)
	}
}

func TestUnreadableFileIsSetAside(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	_ = os.WriteFile(s.Path, []byte(`{not json`), 0o600)
	st, notice, err := s.Load()
	if err != nil || notice != BrokenNotice || len(st.Cards) != 0 {
		t.Fatalf("%v %q", err, notice)
	}
	entries, _ := filepath.Glob(filepath.Join(dir, "state.broken-*.json"))
	if len(entries) != 1 {
		t.Fatalf("broken copies %v", entries)
	}
	b, _ := os.ReadFile(entries[0])
	if !strings.Contains(string(b), "{not json") {
		t.Fatal("copy content")
	}
}

func TestVersionOneLiftsTheDailyLimit(t *testing.T) {
	s, _ := Open(t.TempDir())
	_ = os.WriteFile(s.Path, []byte(`{"version":1,"settings":{"newPerDay":15,"reverse":false}}`), 0o600)
	st, _, err := s.Load()
	if err != nil || st.Settings.NewPerDay != core.AllNew || st.Settings.Reverse || st.Version != core.StateVersion {
		t.Fatalf("%v %+v", err, st.Settings)
	}
}
