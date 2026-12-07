package service

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Nomijah/TimeTracker/internal/db"
	"github.com/Nomijah/TimeTracker/internal/timer"
)

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time { return c.now }

func TestTimerServiceStartsAndStopsATimer(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	projects := NewProjectService(conn)
	p, err := projects.Create("Work", "")
	if err != nil {
		t.Fatal(err)
	}

	clock := &fixedClock{now: time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)}
	ts := NewTimerService(timer.NewManager(conn, clock, nil))

	if cur, err := ts.Current(); err != nil || cur != nil {
		t.Fatalf("Current = %+v, %v; want nothing", cur, err)
	}
	if _, err := ts.Start(p.ID, "plan", ""); err != nil {
		t.Fatal(err)
	}
	if cur, _ := ts.Current(); cur == nil || cur.ProjectName != "Work" {
		t.Fatalf("Current = %+v", cur)
	}

	clock.now = clock.now.Add(60 * time.Minute) // 10:00: pause for a break
	if r, err := ts.Pause(); err != nil || !r.Paused {
		t.Fatalf("Pause = %+v, %v", r, err)
	}
	clock.now = clock.now.Add(30 * time.Minute) // 10:30: back to work
	if r, err := ts.Resume(); err != nil || r.Paused {
		t.Fatalf("Resume = %+v, %v", r, err)
	}
	clock.now = clock.now.Add(90 * time.Minute) // 12:00
	res, err := ts.Stop()
	if err != nil || len(res.Saved) != 2 || res.Saved[0].Minutes != 60 || res.Saved[1].Minutes != 90 {
		t.Fatalf("Stop = %+v, %v", res, err)
	}
	// The saved entries show up in the normal day view: 2h 30m of work, not 3h.
	day, err := NewEntryService(conn).ListDay("2026-12-01")
	if err != nil || len(day.Entries) != 2 || day.Entries[0].Note != "plan" || day.TotalMinutes != 150 {
		t.Errorf("day = %+v, %v", day, err)
	}
}

func TestTimerServiceStartsFromAnEarlierTime(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	p, err := NewProjectService(conn).Create("Work", "")
	if err != nil {
		t.Fatal(err)
	}
	clock := &fixedClock{now: time.Date(2026, 12, 1, 10, 30, 0, 0, time.Local)}
	ts := NewTimerService(timer.NewManager(conn, clock, nil))

	r, err := ts.Start(p.ID, "", "9")
	if err != nil || r.StartedAt != "2026-12-01T09:00:00" {
		t.Fatalf("Start = %+v, %v; want a timer started at 09:00", r, err)
	}
	if err := ts.Discard(); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.Start(p.ID, "", "11"); err == nil {
		t.Error("a start time in the future was accepted")
	}
}
