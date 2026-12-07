package timer

import (
	"reflect"
	"testing"
	"time"
)

func at(day, hh, mm, ss int) time.Time {
	// Day 1 = Tue 1 Dec 2026.
	return time.Date(2026, 12, day, hh, mm, ss, 0, time.Local)
}

func TestSpansWithinOneDay(t *testing.T) {
	got := Spans(at(1, 9, 0, 12), at(1, 11, 30, 50))
	want := []Span{{Date: "2026-12-01", StartMin: 9 * 60, EndMin: 11*60 + 30}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v; want %+v", got, want)
	}
}

func TestSpansDropSecondsAndNeedAWholeMinute(t *testing.T) {
	// 09:00:40 to 09:01:10: both floor to a minute that is one apart.
	if got := Spans(at(1, 9, 0, 40), at(1, 9, 1, 10)); len(got) != 1 || got[0].EndMin-got[0].StartMin != 1 {
		t.Errorf("got %+v; want one 1-minute span", got)
	}
	// 09:00:10 to 09:00:50: the same minute, so nothing worth saving.
	if got := Spans(at(1, 9, 0, 10), at(1, 9, 0, 50)); got != nil {
		t.Errorf("got %+v; want none for under a minute", got)
	}
	// End before start (the clock went backwards): nothing, rather than a negative entry.
	if got := Spans(at(1, 9, 30, 0), at(1, 9, 0, 0)); got != nil {
		t.Errorf("got %+v; want none", got)
	}
}

func TestSpansSplitAtMidnight(t *testing.T) {
	got := Spans(at(1, 22, 10, 0), at(2, 1, 20, 0))
	want := []Span{
		{Date: "2026-12-01", StartMin: 22*60 + 10, EndMin: 23*60 + 59},
		{Date: "2026-12-02", StartMin: 0, EndMin: 1*60 + 20},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v; want %+v", got, want)
	}
}

func TestSpansEndingExactlyAtMidnightHaveNoEmptySecondDay(t *testing.T) {
	got := Spans(at(1, 22, 0, 0), at(2, 0, 0, 0))
	want := []Span{{Date: "2026-12-01", StartMin: 22 * 60, EndMin: 23*60 + 59}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v; want %+v", got, want)
	}
}

func TestSpansOverSeveralDays(t *testing.T) {
	got := Spans(at(1, 20, 0, 0), at(4, 8, 30, 0))
	if len(got) != 4 {
		t.Fatalf("got %d spans; want 4: %+v", len(got), got)
	}
	// The days in between are whole days, 00:00 to 23:59.
	for _, i := range []int{1, 2} {
		if got[i].StartMin != 0 || got[i].EndMin != 23*60+59 {
			t.Errorf("middle day %d = %+v", i, got[i])
		}
	}
	if got[0].Date != "2026-12-01" || got[3].Date != "2026-12-04" || got[3].EndMin != 8*60+30 {
		t.Errorf("first/last = %+v / %+v", got[0], got[3])
	}
}

func TestSpansAcrossAMonthAndYearBoundary(t *testing.T) {
	start := time.Date(2026, 12, 31, 23, 0, 0, 0, time.Local)
	end := time.Date(2027, 1, 1, 0, 30, 0, 0, time.Local)
	got := Spans(start, end)
	if len(got) != 2 || got[0].Date != "2026-12-31" || got[1].Date != "2027-01-01" || got[1].EndMin != 30 {
		t.Errorf("got %+v", got)
	}
}

func TestSpansAcrossADaylightSavingChange(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Stockholm")
	if err != nil {
		t.Skip("no tzdata:", err)
	}
	// The clocks went forward on Sun 29 March 2026, so that day has 23 hours.
	start := time.Date(2026, 3, 28, 22, 0, 0, 0, loc)
	end := time.Date(2026, 3, 30, 1, 0, 0, 0, loc)
	got := Spans(start, end)
	if len(got) != 3 {
		t.Fatalf("got %d spans: %+v", len(got), got)
	}
	if got[1].Date != "2026-03-29" || got[1].StartMin != 0 || got[1].EndMin != 23*60+59 {
		t.Errorf("the short day = %+v; every day must appear exactly once", got[1])
	}
}

func TestCutoffIsTwoHoursAfterTheEndOfWork(t *testing.T) {
	c, ok, err := Cutoff(at(1, 8, 0, 0), "17:00")
	if err != nil || !ok || !c.Equal(at(1, 19, 0, 0)) {
		t.Errorf("Cutoff = %v, %v, %v; want 19:00", c, ok, err)
	}
	// Started just before the cutoff still has one.
	if c, ok, _ := Cutoff(at(1, 18, 59, 0), "17:00"); !ok || !c.Equal(at(1, 19, 0, 0)) {
		t.Errorf("Cutoff = %v, %v", c, ok)
	}
}

func TestNoCutoffForATimerStartedAfterIt(t *testing.T) {
	for _, start := range []time.Time{at(1, 19, 0, 0), at(1, 20, 30, 0), at(1, 23, 59, 0)} {
		if _, ok, err := Cutoff(start, "17:00"); err != nil || ok {
			t.Errorf("started %s: ok=%v err=%v; want no cutoff", start.Format("15:04"), ok, err)
		}
	}
}

func TestCutoffCanFallAfterMidnight(t *testing.T) {
	// Work ends at 23:00, so the cutoff is 01:00 the next morning.
	c, ok, err := Cutoff(at(1, 20, 0, 0), "23:00")
	if err != nil || !ok || !c.Equal(at(2, 1, 0, 0)) {
		t.Errorf("Cutoff = %v, %v, %v; want 01:00 on the 2nd", c, ok, err)
	}
}

func TestCutoffRejectsABadWorkEnd(t *testing.T) {
	if _, _, err := Cutoff(at(1, 8, 0, 0), "late"); err == nil {
		t.Error("accepted a bad work end")
	}
}
