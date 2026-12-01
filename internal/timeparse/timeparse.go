// Package timeparse parses the "when" input of a time entry: either a clock
// range such as "09:00–11:30" or a duration such as "2h 30m", "2" (hours) or
// "1,45" (1 hour 45 minutes).
package timeparse

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// MinutesPerDay bounds clock values; a slot never crosses midnight.
const MinutesPerDay = 24 * 60

// Kind says which form the input took.
type Kind int

const (
	// KindRange is a start–end clock range.
	KindRange Kind = iota
	// KindDuration is a length of time with no start.
	KindDuration
)

// Result is a parsed "when" input. For KindRange, Start and End are minutes
// since midnight. For KindDuration, only Minutes is set.
type Result struct {
	Kind    Kind
	Start   int
	End     int
	Minutes int
}

// Parse parses either form. Input containing a dash is read as a range.
func Parse(s string) (Result, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Result{}, errors.New("enter a time range like 09:00–11:30 or a duration like 2h 30m, 2 or 1,45")
	}
	if strings.ContainsAny(s, "–—-") {
		start, end, err := ParseRange(s)
		if err != nil {
			return Result{}, err
		}
		return Result{Kind: KindRange, Start: start, End: end, Minutes: end - start}, nil
	}
	m, err := ParseDuration(s)
	if err != nil {
		return Result{}, err
	}
	return Result{Kind: KindDuration, Minutes: m}, nil
}

var rangeSep = regexp.MustCompile(`\s*[–—-]\s*`)

// ParseRange parses "09:00–11:30" (en dash, em dash or hyphen). The end must
// be after the start, and both must be on the same day.
func ParseRange(s string) (start, end int, err error) {
	parts := rangeSep.Split(strings.TrimSpace(s), -1)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("%q is not a time range like 09:00–11:30", s)
	}
	if start, err = ParseClock(parts[0]); err != nil {
		return 0, 0, err
	}
	if end, err = ParseClock(parts[1]); err != nil {
		return 0, 0, err
	}
	if end <= start {
		return 0, 0, errors.New("the end time must be after the start time (a slot can't cross midnight)")
	}
	return start, end, nil
}

var clockRe = regexp.MustCompile(`^(\d{1,2})(?::(\d{2}))?$`)

// ParseClock parses "9", "09", "9:30" or "09:30" into minutes since midnight.
func ParseClock(s string) (int, error) {
	m := clockRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, fmt.Errorf("%q is not a time like 09:30", s)
	}
	h, _ := strconv.Atoi(m[1])
	min := 0
	if m[2] != "" {
		min, _ = strconv.Atoi(m[2])
	}
	if h > 23 || min > 59 {
		return 0, fmt.Errorf("%q is not a valid time of day", s)
	}
	return h*60 + min, nil
}

var durationRe = regexp.MustCompile(
	`^(?:(\d+(?:[.,]\d+)?)\s*h(?:ours?|rs?)?)?\s*(?:(\d+)\s*m(?:in(?:ute)?s?)?)?$`)

// bareRe matches a number with no unit: "2", "1,45" or "1.45".
var bareRe = regexp.MustCompile(`^(\d+)(?:[.,](\d*))?$`)

// ParseDuration parses a length of time into minutes. Accepted forms:
//
//   - with units: "2h 30m", "2h30m", "2h", "45m", "1.5h" (decimal hours)
//   - without units: "2" is 2 hours, and "1,45" (or "1.45") is 1 hour and
//     45 minutes. The part after the separator is minutes, and only the
//     quarters ,15 ,30 and ,45 are accepted.
func ParseDuration(s string) (int, error) {
	in := strings.ToLower(strings.TrimSpace(s))
	if m := bareRe.FindStringSubmatch(in); m != nil {
		return parseBare(s, m[1], m[2], strings.ContainsAny(in, ".,"))
	}
	m := durationRe.FindStringSubmatch(in)
	if in == "" || m == nil || (m[1] == "" && m[2] == "") {
		return 0, fmt.Errorf("%q is not a duration like 2h 30m, 2 or 1,45", s)
	}
	total := 0.0
	if m[1] != "" {
		h, err := strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
		if err != nil {
			return 0, fmt.Errorf("%q is not a duration like 2h 30m, 2 or 1,45", s)
		}
		total += h * 60
	}
	if m[2] != "" {
		mins, _ := strconv.Atoi(m[2])
		total += float64(mins)
	}
	return checkMinutes(int(math.Round(total)))
}

// parseBare handles a unit-less number: whole hours, optionally followed by a
// separator and a quarter-hour in minutes.
func parseBare(orig, hours, frac string, hasSep bool) (int, error) {
	h, err := strconv.Atoi(hours)
	if err != nil {
		return 0, fmt.Errorf("%q is not a duration like 2h 30m, 2 or 1,45", orig)
	}
	minutes := h * 60
	if hasSep {
		switch frac {
		case "15", "30", "45":
			q, _ := strconv.Atoi(frac)
			minutes += q
		default:
			return 0, fmt.Errorf("%q: after the comma use 15, 30 or 45 (minutes), like 1,45 for 1h 45m", orig)
		}
	}
	return checkMinutes(minutes)
}

func checkMinutes(minutes int) (int, error) {
	if minutes <= 0 {
		return 0, errors.New("the duration must be longer than zero")
	}
	if minutes >= MinutesPerDay {
		return 0, errors.New("a slot must be shorter than 24 hours")
	}
	return minutes, nil
}

// FormatClock renders minutes since midnight as "HH:MM".
func FormatClock(minutes int) string {
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// FormatDuration renders minutes as "2h 30m", "2h" or "45m".
func FormatDuration(minutes int) string {
	h, m := minutes/60, minutes%60
	switch {
	case h > 0 && m > 0:
		return fmt.Sprintf("%dh %dm", h, m)
	case h > 0:
		return fmt.Sprintf("%dh", h)
	default:
		return fmt.Sprintf("%dm", m)
	}
}
