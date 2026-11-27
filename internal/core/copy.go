package core

import (
	"strconv"
	"time"
)

func itoa(n int) string { return strconv.Itoa(n) }

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return itoa(n) + " " + many
}

// DueTitle is the reminder title and the menu status line.
func DueTitle(n int) string {
	if n == 1 {
		return "1 formula is due"
	}
	return itoa(n) + " formulas are due"
}

// FormatDuration is the one way durations are written: "48 s", "12 min",
// "3 h", "2 days", "1 week", "3 weeks", "1 month".
func FormatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return itoa(int(d/time.Second)) + " s"
	case d < time.Hour:
		return itoa(int(d/time.Minute)) + " min"
	case d < 24*time.Hour:
		return itoa(int(d/time.Hour)) + " h"
	}
	days := int(d / (24 * time.Hour))
	switch {
	case days < 7:
		return plural(days, "day", "days")
	case days < 30:
		return plural(days/7, "week", "weeks")
	}
	return plural(days/30, "month", "months")
}

// FormatMinutes writes an interval given in minutes.
func FormatMinutes(m int) string { return FormatDuration(time.Duration(m) * time.Minute) }

// cardChips are the repeat choices after a card: the six steps and Other.
func cardChips() []Chip {
	out := make([]Chip, 0, len(Steps)+1)
	for _, m := range Steps {
		out = append(out, Chip{Label: FormatMinutes(m), Minutes: m})
	}
	return append(out, Chip{Label: "Other", Minutes: -1})
}

// noteChips are the repeat choices for a note.
func noteChips() []Chip {
	return []Chip{
		{Label: "Don't repeat", Minutes: 0},
		{Label: "1 day", Minutes: 1440},
		{Label: "1 week", Minutes: 10080},
		{Label: "1 month", Minutes: 43200},
		{Label: "Other", Minutes: -1},
	}
}
