package core

import "time"

// Steps are the suggested intervals in minutes: 1 min, 10 min, 1 day,
// 3 days, 1 week, 30 days.
var Steps = []int{1, 10, 1440, 4320, 10080, 43200}

// StepFor maps an interval in minutes to the largest step it reaches, or 0
// below one minute.
func StepFor(minutes int) int {
	step := 0
	for i, s := range Steps {
		if minutes >= s {
			step = i
		}
	}
	return step
}

// Suggest returns the interval, in minutes, the app pre-selects after an
// answer. cs may be nil for a new card.
func Suggest(cs *CardState, correct bool, s Settings) int {
	if !correct {
		return Steps[0]
	}
	if s.Suggest == "fixed" && s.FixedMinutes > 0 {
		return s.FixedMinutes
	}
	if cs == nil || cs.Seen == 0 {
		return Steps[1]
	}
	return Steps[min(cs.Step+1, len(Steps)-1)]
}

// Schedule records an answer and the chosen interval on a card.
func Schedule(cs *CardState, now time.Time, minutes int, correct bool) {
	cs.DueAt = now.Add(time.Duration(minutes) * time.Minute).UnixMilli()
	cs.IntervalMin = minutes
	cs.Step = StepFor(minutes)
	cs.Seen++
	if correct {
		cs.Right++
	} else {
		cs.Wrong++
	}
	cs.LastAt = now.UnixMilli()
}

// Status is new, learning, known, trouble or aside.
func Status(cs *CardState) string {
	switch {
	case cs != nil && cs.Aside:
		return "aside"
	case cs == nil || cs.Seen == 0:
		return "new"
	case cs.IntervalMin >= 10080:
		return "known"
	case cs.Wrong >= 2:
		return "trouble"
	}
	return "learning"
}

// IsDue reports whether a card should be studied now.
func IsDue(cs *CardState, now time.Time) bool {
	return cs != nil && !cs.Aside && cs.DueAt != 0 && cs.DueAt <= now.UnixMilli()
}

// noteDue reports whether a read note has come back.
func noteDue(ns *NoteState, now time.Time) bool {
	return ns != nil && ns.Read && ns.DueAt != 0 && ns.DueAt <= now.UnixMilli()
}

// isNew reports whether a card has never been answered nor scheduled.
func isNew(cs *CardState) bool {
	return cs == nil || (cs.Seen == 0 && cs.DueAt == 0)
}

// dateKey is the local calendar date of now.
func dateKey(now time.Time) string { return now.Format("2006-01-02") }

// Sanitize keeps settings inside the ranges the interface offers.
func Sanitize(s Settings) Settings {
	d := DefaultSettings()
	s.NewPerDay = max(0, min(AllNew, s.NewPerDay))
	if s.Order != "topic" {
		s.Order = "shuffled"
	}
	if s.Suggest != "fixed" {
		s.Suggest = "steps"
	}
	if s.FixedMinutes < 1 {
		s.FixedMinutes = d.FixedMinutes
	}
	s.FixedMinutes = min(s.FixedMinutes, 365*1440)
	if s.RemindFrom < 0 || s.RemindFrom >= 1440 {
		s.RemindFrom = d.RemindFrom
	}
	if s.RemindUntil <= 0 || s.RemindUntil > 1440 {
		s.RemindUntil = d.RemindUntil
	}
	if s.RemindUntil <= s.RemindFrom {
		s.RemindFrom, s.RemindUntil = d.RemindFrom, d.RemindUntil
	}
	switch s.RemindEveryMin {
	case 30, 60, 120, 240:
	default:
		s.RemindEveryMin = d.RemindEveryMin
	}
	return s
}
