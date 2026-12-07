// Package reminder decides when to remind the user to log their time. The
// decision logic (Engine) depends only on small interfaces and an injectable
// clock, so it is unit tested without waiting for real minutes to pass.
package reminder

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Nomijah/TimeTracker/internal/timeparse"
)

// Kind is the type of a reminder.
type Kind string

const (
	// KindScheduled fires at a set time on chosen weekdays, e.g. 11:45 Mon–Fri.
	KindScheduled Kind = "scheduled"
	// KindIdle fires when nothing has been logged for a while.
	KindIdle Kind = "idle"
)

// Reminder is one reminder. Time and Weekdays are used by scheduled
// reminders, IdleMinutes by idle ones.
type Reminder struct {
	ID          int64  `json:"id"`
	Kind        Kind   `json:"kind"`
	Time        string `json:"time"`        // "HH:MM"
	Weekdays    []int  `json:"weekdays"`    // ISO: Monday=1 … Sunday=7
	IdleMinutes int    `json:"idleMinutes"` // minutes without logging
	Enabled     bool   `json:"enabled"`
}

// Schedule is the user's working hours and days. Reminders only fire inside it.
type Schedule struct {
	Start string `json:"start"` // "HH:MM", inclusive
	End   string `json:"end"`   // "HH:MM", exclusive
	Days  []int  `json:"days"`  // ISO weekdays
}

// DefaultSchedule is 09:00–17:00, Monday to Friday.
func DefaultSchedule() Schedule {
	return Schedule{Start: "09:00", End: "17:00", Days: []int{1, 2, 3, 4, 5}}
}

// Normalize returns the schedule with canonical "HH:MM" times and sorted,
// de-duplicated days, or an error if it is not valid.
func (s Schedule) Normalize() (Schedule, error) {
	start, err := timeparse.ParseClock(s.Start)
	if err != nil {
		return Schedule{}, fmt.Errorf("work start: %w", err)
	}
	end, err := timeparse.ParseClock(s.End)
	if err != nil {
		return Schedule{}, fmt.Errorf("work end: %w", err)
	}
	if end <= start {
		return Schedule{}, fmt.Errorf("work hours must end after they start")
	}
	days, err := NormalizeWeekdays(s.Days)
	if err != nil {
		return Schedule{}, err
	}
	return Schedule{Start: timeparse.FormatClock(start), End: timeparse.FormatClock(end), Days: days}, nil
}

// Contains reports whether t falls inside working hours on a working day.
func (s Schedule) Contains(t time.Time) bool {
	start, err1 := timeparse.ParseClock(s.Start)
	end, err2 := timeparse.ParseClock(s.End)
	if err1 != nil || err2 != nil {
		return false
	}
	if !slices.Contains(s.Days, isoWeekday(t)) {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	return m >= start && m < end
}

// NormalizeWeekdays sorts and de-duplicates ISO weekdays and rejects an empty
// list or values outside 1–7.
func NormalizeWeekdays(days []int) ([]int, error) {
	if len(days) == 0 {
		return nil, fmt.Errorf("choose at least one weekday")
	}
	out := slices.Clone(days)
	slices.Sort(out)
	out = slices.Compact(out)
	for _, d := range out {
		if d < 1 || d > 7 {
			return nil, fmt.Errorf("%d is not a weekday (use 1 for Monday to 7 for Sunday)", d)
		}
	}
	return out, nil
}

// ParseWeekdays reads the stored form "1,2,3,4,5".
func ParseWeekdays(s string) ([]int, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	var out []int
	for _, part := range strings.Split(s, ",") {
		d, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("bad weekday list %q", s)
		}
		out = append(out, d)
	}
	return out, nil
}

// FormatWeekdays writes the stored form "1,2,3,4,5".
func FormatWeekdays(days []int) string {
	parts := make([]string, len(days))
	for i, d := range days {
		parts[i] = strconv.Itoa(d)
	}
	return strings.Join(parts, ",")
}

// isoWeekday maps Go's Sunday=0 to ISO Sunday=7.
func isoWeekday(t time.Time) int {
	if wd := int(t.Weekday()); wd != 0 {
		return wd
	}
	return 7
}

// dayAt is the given minutes-since-midnight on the same day as t, in t's zone.
func dayAt(t time.Time, minutes int) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), minutes/60, minutes%60, 0, 0, t.Location())
}
