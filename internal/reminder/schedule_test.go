package reminder

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nomijah/TimeTracker/internal/db"
)

func TestScheduleContains(t *testing.T) {
	s := DefaultSchedule() // 09:00–17:00, Mon–Fri
	cases := []struct {
		when time.Time
		want bool
	}{
		{at(tue, 8, 59), false},
		{at(tue, 9, 0), true}, // start is inclusive
		{at(tue, 12, 0), true},
		{at(tue, 16, 59), true},
		{at(tue, 17, 0), false}, // end is exclusive
		{at(sat, 12, 0), false},
		{at(sat.AddDate(0, 0, 1), 12, 0), false}, // Sunday
	}
	for _, c := range cases {
		if got := s.Contains(c.when); got != c.want {
			t.Errorf("Contains(%s) = %v; want %v", c.when.Format("Mon 15:04"), got, c.want)
		}
	}
	if (Schedule{Start: "x", End: "17:00", Days: weekdays}).Contains(at(tue, 12, 0)) {
		t.Error("an invalid schedule must contain nothing")
	}
}

func TestScheduleNormalize(t *testing.T) {
	got, err := Schedule{Start: "9:00", End: "17:30", Days: []int{5, 1, 3, 3}}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	want := Schedule{Start: "09:00", End: "17:30", Days: []int{1, 3, 5}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v; want %+v", got, want)
	}
	bad := map[string]Schedule{
		"end before start": {Start: "17:00", End: "09:00", Days: weekdays},
		"empty range":      {Start: "09:00", End: "09:00", Days: weekdays},
		"bad start":        {Start: "25:00", End: "17:00", Days: weekdays},
		"bad end":          {Start: "09:00", End: "nope", Days: weekdays},
		"no days":          {Start: "09:00", End: "17:00"},
		"day out of range": {Start: "09:00", End: "17:00", Days: []int{0, 1}},
		"day 8":            {Start: "09:00", End: "17:00", Days: []int{8}},
	}
	for name, s := range bad {
		if _, err := s.Normalize(); err == nil {
			t.Errorf("%s: accepted %+v", name, s)
		}
	}
}

func TestWeekdayEncoding(t *testing.T) {
	got, err := ParseWeekdays("1, 2,3")
	if err != nil || !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Errorf("ParseWeekdays = %v, %v", got, err)
	}
	if got, err := ParseWeekdays(""); err != nil || len(got) != 0 {
		t.Errorf("empty = %v, %v", got, err)
	}
	if _, err := ParseWeekdays("1,x"); err == nil {
		t.Error("accepted a bad list")
	}
	if s := FormatWeekdays([]int{1, 3, 5}); s != "1,3,5" {
		t.Errorf("FormatWeekdays = %q", s)
	}
	if isoWeekday(sat.AddDate(0, 0, 1)) != 7 || isoWeekday(mon) != 1 {
		t.Error("ISO weekday mapping wrong (Sunday must be 7)")
	}
}

func openDB(t *testing.T) SQLStore {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return SQLStore{DB: conn}
}

func TestSQLStoreScheduleDefaultsAndRoundTrip(t *testing.T) {
	s := openDB(t)
	got, err := s.Schedule()
	if err != nil || !reflect.DeepEqual(got, DefaultSchedule()) {
		t.Fatalf("default = %+v, %v", got, err)
	}
	saved, err := SaveSchedule(s.DB, Schedule{Start: "8:30", End: "16:00", Days: []int{4, 2, 2}})
	if err != nil {
		t.Fatal(err)
	}
	want := Schedule{Start: "08:30", End: "16:00", Days: []int{2, 4}}
	if !reflect.DeepEqual(saved, want) {
		t.Errorf("saved = %+v; want %+v", saved, want)
	}
	if got, _ := s.Schedule(); !reflect.DeepEqual(got, want) {
		t.Errorf("reloaded = %+v; want %+v", got, want)
	}
	if _, err := SaveSchedule(s.DB, Schedule{Start: "18:00", End: "09:00", Days: weekdays}); err == nil {
		t.Error("saved an invalid schedule")
	}
	if got, _ := s.Schedule(); !reflect.DeepEqual(got, want) {
		t.Errorf("an invalid save changed the stored schedule: %+v", got)
	}
}

func TestSQLStoreRemindersAndLastEntryEnd(t *testing.T) {
	s := openDB(t)
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.DB.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec("INSERT INTO reminders (kind, time, weekdays, enabled) VALUES ('scheduled', '11:45', '1,2,3,4,5', 1)")
	mustExec("INSERT INTO reminders (kind, idle_minutes, enabled) VALUES ('idle', 120, 0)")

	got, err := s.Reminders()
	if err != nil || len(got) != 2 {
		t.Fatalf("Reminders = %+v, %v", got, err)
	}
	if r := got[0]; r.Kind != KindScheduled || r.Time != "11:45" || !reflect.DeepEqual(r.Weekdays, weekdays) || !r.Enabled {
		t.Errorf("scheduled = %+v", r)
	}
	if r := got[1]; r.Kind != KindIdle || r.IdleMinutes != 120 || r.Enabled || r.Weekdays == nil {
		t.Errorf("idle = %+v (weekdays must be [] not nil, for the frontend)", r)
	}

	mustExec("INSERT INTO projects (id, name) VALUES (1, 'p')")
	mustExec("INSERT INTO entries (project_id, start_at, end_at) VALUES (1, '2026-12-01T09:00', '2026-12-01T10:15')")
	mustExec("INSERT INTO entries (project_id, start_at, end_at) VALUES (1, '2026-12-01T13:00', '2026-12-01T14:45')")
	mustExec("INSERT INTO entries (project_id, start_at, end_at) VALUES (1, '2026-12-02T08:00', '2026-12-02T23:30')")

	if m, ok, err := s.LastEntryEnd("2026-12-01"); err != nil || !ok || m != 14*60+45 {
		t.Errorf("LastEntryEnd(1 Dec) = %d, %v, %v; want 14:45", m, ok, err)
	}
	if _, ok, err := s.LastEntryEnd("2026-12-03"); err != nil || ok {
		t.Errorf("LastEntryEnd on an empty day = ok:%v err:%v", ok, err)
	}
}

func TestSQLStoreTimerRunning(t *testing.T) {
	s := openDB(t)
	if running, err := s.TimerRunning(); err != nil || running {
		t.Fatalf("TimerRunning = %v, %v; want false", running, err)
	}
	if _, err := s.DB.Exec("INSERT INTO projects (id, name) VALUES (1, 'p')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec("INSERT INTO timer (id, project_id, started_at) VALUES (1, 1, '2026-12-01T09:00:00')"); err != nil {
		t.Fatal(err)
	}
	if running, err := s.TimerRunning(); err != nil || !running {
		t.Errorf("TimerRunning = %v, %v; want true", running, err)
	}
}

func TestSQLStoreRejectsCorruptWeekdays(t *testing.T) {
	s := openDB(t)
	if _, err := s.DB.Exec("INSERT INTO reminders (kind, time, weekdays) VALUES ('scheduled', '11:45', 'mon')"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Reminders(); err == nil || !strings.Contains(err.Error(), "weekday") {
		t.Errorf("err = %v", err)
	}
}
