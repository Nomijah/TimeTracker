package timeparse

import "testing"

func TestParseDuration(t *testing.T) {
	ok := map[string]int{
		"2h 30m":     150,
		"2h30m":      150,
		"2H 30M":     150,
		"2h":         120,
		"45m":        45,
		"90m":        90,
		"1.5h":       90,
		"1,5h":       90,
		"1h 5min":    65,
		"2 hours":    120,
		"1hr 15mins": 75,
		" 3h ":       180,
		// Unit-less: a bare number is hours; ,15 ,30 ,45 after it are minutes.
		"2":     120,
		"10":    600,
		"1,45":  105,
		"1.45":  105,
		"2,15":  135,
		"2,30":  150,
		"0,15":  15,
		"0,45":  45,
		"23,45": 1425,
		" 1,30": 90,
	}
	for in, want := range ok {
		got, err := ParseDuration(in)
		if err != nil || got != want {
			t.Errorf("ParseDuration(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	bad := []string{"", "h", "m", "abc", "0m", "0h 0m", "2x", "30m 2h", "24h", "25h", "-5m", "1h 2"}
	// Unit-less: only quarters are allowed after the separator, and the total
	// must be between zero and 24 hours.
	bad = append(bad, "0", "0,00", "24", "25", "1,", "1,5", "1,50", "1,10", "1,00", "1,4", "1,455", ",45", "1,45,30")
	for _, in := range bad {
		if got, err := ParseDuration(in); err == nil {
			t.Errorf("ParseDuration(%q) = %d; want error", in, got)
		}
	}
}

func TestParseClock(t *testing.T) {
	ok := map[string]int{"9": 540, "09": 540, "9:30": 570, "09:30": 570, "0:00": 0, "23:59": 1439}
	for in, want := range ok {
		got, err := ParseClock(in)
		if err != nil || got != want {
			t.Errorf("ParseClock(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "24:00", "9:60", "9:5", "930", "ab", "9:30:00"} {
		if got, err := ParseClock(in); err == nil {
			t.Errorf("ParseClock(%q) = %d; want error", in, got)
		}
	}
}

func TestParseRange(t *testing.T) {
	ok := map[string][2]int{
		"09:00–11:30":   {540, 690},
		"09:00-11:30":   {540, 690},
		"09:00 — 11:30": {540, 690},
		"9-17":          {540, 1020},
		"9:15 – 9:45":   {555, 585},
		"00:00-23:59":   {0, 1439},
	}
	for in, want := range ok {
		s, e, err := ParseRange(in)
		if err != nil || s != want[0] || e != want[1] {
			t.Errorf("ParseRange(%q) = %d, %d, %v; want %v", in, s, e, err, want)
		}
	}
	for _, in := range []string{"", "9", "11:30-09:00", "9-9", "9-24:00", "9-10-11", "a-b", "9–"} {
		if s, e, err := ParseRange(in); err == nil {
			t.Errorf("ParseRange(%q) = %d, %d; want error", in, s, e)
		}
	}
}

func TestParse(t *testing.T) {
	r, err := Parse("09:00–11:30")
	if err != nil || r.Kind != KindRange || r.Start != 540 || r.End != 690 || r.Minutes != 150 {
		t.Errorf("range: %+v, %v", r, err)
	}
	r, err = Parse("2h 30m")
	if err != nil || r.Kind != KindDuration || r.Minutes != 150 {
		t.Errorf("duration: %+v, %v", r, err)
	}
	for in, want := range map[string]int{"2": 120, "1,45": 105} {
		r, err = Parse(in)
		if err != nil || r.Kind != KindDuration || r.Minutes != want {
			t.Errorf("Parse(%q) = %+v, %v; want %d minutes", in, r, err, want)
		}
	}
	for _, in := range []string{"", "   ", "nonsense", "11-9"} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q): want error", in)
		}
	}
}

func TestFormat(t *testing.T) {
	if got := FormatClock(570); got != "09:30" {
		t.Errorf("FormatClock = %q", got)
	}
	cases := map[int]string{150: "2h 30m", 120: "2h", 45: "45m", 0: "0m", 61: "1h 1m"}
	for in, want := range cases {
		if got := FormatDuration(in); got != want {
			t.Errorf("FormatDuration(%d) = %q; want %q", in, got, want)
		}
	}
}
