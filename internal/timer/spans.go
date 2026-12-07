// Package timer is the start/stop timer: it records when work started, and
// turns the elapsed time into entries when stopped. The rules (when a timer
// stops by itself, how a timer that ran past midnight is split) are pure
// functions here; Manager keeps the running timer in the database and Watcher
// applies the rules while the app runs.
package timer

import (
	"fmt"
	"time"

	"github.com/Nomijah/TimeTracker/internal/timeparse"
)

const (
	dateLayout = "2006-01-02"
	// A timer ends by itself this long after the end of the work day.
	cutoffGrace = 2 * time.Hour
	// The last minute of a day: an entry never reaches or crosses midnight.
	lastMinute = 24*60 - 1
)

// Span is one entry's worth of a timer's time: minutes since midnight on one date.
type Span struct {
	Date     string // "YYYY-MM-DD"
	StartMin int
	EndMin   int
}

// Spans splits the time from start to end into spans that each stay within
// one date, because an entry can't cross midnight. Times are used to the
// minute (seconds are dropped), and a span has to be at least a minute long,
// so a timer that ran for under a minute gives no spans at all.
//
// A day that is continued on the next one ends at 23:59, and the next span
// starts at 00:00, so the one minute between them isn't counted.
func Spans(start, end time.Time) []Span {
	s, e := floorMinute(start), floorMinute(end.In(start.Location()))
	if !e.After(s) {
		return nil
	}
	var out []Span
	for day := midnight(s); !day.After(midnight(e)); day = day.AddDate(0, 0, 1) {
		from, to := 0, lastMinute
		if day.Equal(midnight(s)) {
			from = minutesOf(s)
		}
		if day.Equal(midnight(e)) {
			to = minutesOf(e)
		}
		if to > from {
			out = append(out, Span{Date: day.Format(dateLayout), StartMin: from, EndMin: to})
		}
	}
	return out
}

// Cutoff is when a timer started at start must stop by itself: two hours after
// the end of the work day (workEnd, "HH:MM") on the day it was started. ok is
// false if the timer was started after that time already; such a timer has no
// cutoff, and the midnight check is all that watches over it.
func Cutoff(start time.Time, workEnd string) (cutoff time.Time, ok bool, err error) {
	m, err := timeparse.ParseClock(workEnd)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("work end: %w", err)
	}
	cutoff = time.Date(start.Year(), start.Month(), start.Day(), m/60, m%60, 0, 0, start.Location()).Add(cutoffGrace)
	return cutoff, start.Before(cutoff), nil
}

func floorMinute(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, t.Location())
}

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func minutesOf(t time.Time) int { return t.Hour()*60 + t.Minute() }
