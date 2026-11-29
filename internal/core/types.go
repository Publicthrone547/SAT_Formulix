// Package core is Formulix's domain logic: scheduling, sessions, questions,
// reminders and the view. It has no clock, no I/O and no Wails: every
// function takes the time and, where needed, the random source.
package core

// StateVersion is the version of the stored state format. Version 2 made
// "all new formulas" the default, version 3 opening at login; older files
// are moved to both on load.
const StateVersion = 3

// AllNew is the "new formulas per day" value that means no daily limit.
const AllNew = 999

// State is everything that is saved, plus the running session.
type State struct {
	Version      int                   `json:"version"`
	Settings     Settings              `json:"settings"`
	Cards        map[string]*CardState `json:"cards"`
	Notes        map[string]*NoteState `json:"notes"`
	Days         map[string]*DayStat   `json:"days"` // key: local YYYY-MM-DD
	LastRemindAt int64                 `json:"lastRemindAt"`
	SnoozedUntil int64                 `json:"snoozedUntil"`

	Session      *Session `json:"-"` // never saved
	LastAnswerAt int64    `json:"-"` // epoch ms of the last confirmed answer
	lastFirst    string   // the card the previous session opened with
	memo         tickMemo
}

// CardState is the progress on one card. A card with no state is new.
type CardState struct {
	Step        int   `json:"step"`        // index into Steps of the last interval used; -1 before the first answer
	DueAt       int64 `json:"dueAt"`       // epoch ms; 0 means not scheduled
	IntervalMin int   `json:"intervalMin"` // last chosen interval in minutes
	Seen        int   `json:"seen"`        // times answered
	Right       int   `json:"right"`
	Wrong       int   `json:"wrong"`
	LastAt      int64 `json:"lastAt"`
	Aside       bool  `json:"aside"` // set aside by the owner; never shown in sessions
}

// NoteState is whether a note was read and when it comes back.
type NoteState struct {
	Read  bool  `json:"read"`
	DueAt int64 `json:"dueAt"`
}

// DayStat counts one local calendar day.
type DayStat struct {
	NewIntroduced int `json:"newIntroduced"`
	Answered      int `json:"answered"`
	Right         int `json:"right"`
}

// Settings are the owner's choices. A field missing from an older state
// file keeps the default, because the file is read over NewState().
type Settings struct {
	NewPerDay         int    `json:"newPerDay"`
	Order             string `json:"order"`   // "shuffled" | "topic"
	Suggest           string `json:"suggest"` // "steps" | "fixed"
	FixedMinutes      int    `json:"fixedMinutes"`
	ShowNotes         bool   `json:"showNotes"`
	Reverse           bool   `json:"reverse"`
	IncludeLessCommon bool   `json:"includeLessCommon"`
	SkipSheet         bool   `json:"skipSheet"`
	Remind            bool   `json:"remind"`
	RemindFrom        int    `json:"remindFrom"`  // minutes of day
	RemindUntil       int    `json:"remindUntil"` // minutes of day
	RemindEveryMin    int    `json:"remindEveryMin"`
	LaunchAtLogin     bool   `json:"launchAtLogin"`
	Lang              string `json:"lang"` // "en" | "ru": the interface; formulas and topics stay in English
}

// DefaultSettings are the values a new state starts with.
func DefaultSettings() Settings {
	return Settings{
		NewPerDay:         AllNew,
		Order:             "shuffled",
		Suggest:           "steps",
		FixedMinutes:      1440,
		ShowNotes:         true,
		Reverse:           true,
		IncludeLessCommon: true,
		SkipSheet:         false,
		Remind:            true,
		RemindFrom:        9 * 60,
		RemindUntil:       22 * 60,
		RemindEveryMin:    60,
		LaunchAtLogin:     true,
		Lang:              "en",
	}
}

// NewState is an empty state with default settings.
func NewState() *State {
	return &State{
		Version:  StateVersion,
		Settings: DefaultSettings(),
		Cards:    map[string]*CardState{},
		Notes:    map[string]*NoteState{},
		Days:     map[string]*DayStat{},
	}
}

// Fix fills what an older or hand-written state file may lack.
func (st *State) Fix() {
	if st.Cards == nil {
		st.Cards = map[string]*CardState{}
	}
	if st.Notes == nil {
		st.Notes = map[string]*NoteState{}
	}
	if st.Days == nil {
		st.Days = map[string]*DayStat{}
	}
	for k, v := range st.Cards {
		if v == nil {
			delete(st.Cards, k)
		}
	}
	for k, v := range st.Notes {
		if v == nil {
			delete(st.Notes, k)
		}
	}
	if st.Version < 2 {
		// The owner studies every formula: lift the old limit of 15 a day.
		st.Settings.NewPerDay = AllNew
	}
	if st.Version < 3 {
		// The owner wants the app running from login on.
		st.Settings.LaunchAtLogin = true
	}
	st.Version = StateVersion
	st.Settings = Sanitize(st.Settings)
}

// Action is something the shell must do after a command or a tick.
type Action struct {
	Kind  string `json:"kind"` // "remind" | "clear" | "autostart"
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
	On    bool   `json:"on,omitempty"`
}

// Snapshot is everything the window and the menu bar need.
type Snapshot struct {
	Now      int64        `json:"now"`
	Today    TodayView    `json:"today"`
	Session  *SessionView `json:"session"` // nil when no session is open
	Settings Settings     `json:"settings"`
	System   SystemView   `json:"system"`
	Tray     TrayView     `json:"tray"`
	Reminder ReminderView `json:"reminder"`
	Notice   string       `json:"notice"` // one line for Today
}

type TodayView struct {
	Due           int         `json:"due"`
	NewReady      int         `json:"newReady"`
	TotalCards    int         `json:"totalCards"`
	NextDueAt     int64       `json:"nextDueAt"` // 0 when nothing is scheduled or something is already due
	FirstRun      bool        `json:"firstRun"`
	CanAhead      bool        `json:"canAhead"` // some card is scheduled, so "Study ahead" has something to show
	Known         int         `json:"known"`    // cards at an interval of a week or more
	Learning      int         `json:"learning"`
	Trouble       int         `json:"trouble"`
	New           int         `json:"new"`        // cards never answered, set-aside ones excluded
	WriteTotal    int         `json:"writeTotal"` // cards that can be asked as "write the formula"
	WriteDue      int         `json:"writeDue"`
	WriteNew      int         `json:"writeNew"`
	Lit           int         `json:"lit"`    // cards answered at least once: the lit cells of the board
	Streak        int         `json:"streak"` // days in a row with at least one answer
	AnsweredToday int         `json:"answeredToday"`
	RightToday    int         `json:"rightToday"`
	Topics        []TopicView `json:"topics"`
}

type TopicView struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Due      int      `json:"due"`
	New      int      `json:"new"`
	Lit      int      `json:"lit"`      // cards answered at least once
	Writable int      `json:"writable"` // cards that can be asked as "write the formula"
	WriteDue int      `json:"writeDue"`
	WriteNew int      `json:"writeNew"`
	Bubbles  []Bubble `json:"bubbles"` // one per card, in deck order
}

type Bubble struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Level  int    `json:"level"` // 0 new, 1 minutes, 2 a day, 3 three days, 4 a week or more
}

type SessionView struct {
	TopicName string    `json:"topicName"`
	Kind      string    `json:"kind"`  // choose | write
	Index     int       `json:"index"` // the place of the current item, from 1
	Total     int       `json:"total"`
	Rail      []string  `json:"rail"` // per item: right | wrong | read | current | ahead
	Item      *ItemView `json:"item"` // nil when Ended is set
	Feedback  *Feedback `json:"feedback"`
	Chips     []Chip    `json:"chips"`
	Suggested int       `json:"suggested"` // index into Chips
	CanUndo   bool      `json:"canUndo"`
	Ended     *EndView  `json:"ended"`
	// Review is set when the item on screen is already confirmed and is only
	// looked at again; Minutes is the interval it was confirmed with.
	Review     bool `json:"review"`
	Minutes    int  `json:"minutes"`
	CanBack    bool `json:"canBack"`
	CanForward bool `json:"canForward"`
	Finished   bool `json:"finished"` // every item is confirmed
}

type ItemView struct {
	Kind      string   `json:"kind"` // card | note
	ID        string   `json:"id"`
	Topic     string   `json:"topic"`
	TopicName string   `json:"topicName"`
	Key       string   `json:"key"` // changes whenever a new question is shown
	Reverse   bool     `json:"reverse"`
	Stem      string   `json:"stem"`    // HTML: the prompt, or the note title
	Formula   string   `json:"formula"` // HTML: the formula in a reverse question
	Body      string   `json:"body"`    // HTML: the note body
	Fig       string   `json:"fig"`
	Options   []string `json:"options"` // HTML, four entries; empty for a note or a written card
	Sheet     bool     `json:"sheet"`
	Write     bool     `json:"write"`  // type the formula instead of choosing
	Vars      []string `json:"vars"`   // the variables the formula uses
	Expect    string   `json:"expect"` // the formula as plain text, for the checker
	Tasks     int      `json:"tasks"`  // how many practice tasks use it (set by the shell)
}

type Feedback struct {
	Chosen  int    `json:"chosen"`
	Right   int    `json:"right"`
	Correct bool   `json:"correct"`
	Why     string `json:"why"`     // HTML
	Written string `json:"written"` // what was typed (write)
	Answer  string `json:"answer"`  // HTML: the card's formula
}

type Chip struct {
	Label   string `json:"label"`
	Minutes int    `json:"minutes"` // 0 = "Don't repeat"; -1 = "Other"
}

type EndView struct {
	Answered  int      `json:"answered"`
	Right     int      `json:"right"`
	Missed    []Missed `json:"missed"`
	NextDueAt int64    `json:"nextDueAt"`
	MoreNew   int      `json:"moreNew"`  // how many "Learn N more new" would add; 0 hides the button
	CanAhead  bool     `json:"canAhead"` // "Study ahead" has something to show
}

type Missed struct {
	Title  string `json:"title"`
	Answer string `json:"answer"` // HTML
}

type SystemView struct {
	Version       string `json:"version"`
	Installed     bool   `json:"installed"`
	Dry           bool   `json:"dry"`
	Notifications bool   `json:"notifications"`
	LaunchAtLogin bool   `json:"launchAtLogin"`
	DataDir       string `json:"dataDir"`
}

// ReminderView says when the next reminder can come.
type ReminderView struct {
	Status       string `json:"status"` // off | snoozed | scheduled | idle (nothing is scheduled)
	NextAt       int64  `json:"nextAt"` // epoch ms, 0 when unknown
	SnoozedUntil int64  `json:"snoozedUntil"`
}

// TrayView is the menu bar item: its text, its glyph and the status line of
// its menu.
type TrayView struct {
	Text   string `json:"text"`
	Glyph  string `json:"glyph"` // empty | filled
	Status string `json:"status"`
}

type LibraryItem struct {
	Kind   string `json:"kind"` // card | note
	ID     string `json:"id"`
	Topic  string `json:"topic"`
	Title  string `json:"title"`
	Tier   string `json:"tier"`
	Status string `json:"status"`
	Q      string `json:"q"`   // HTML; empty for a note
	A      string `json:"a"`   // HTML; the body for a note
	Why    string `json:"why"` // HTML
	QText  string `json:"qText"`
	Sheet  bool   `json:"sheet"`
	Read   bool   `json:"read"`
	DueAt  int64  `json:"dueAt"`
}
