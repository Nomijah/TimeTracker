package timer

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Nomijah/TimeTracker/internal/db"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

type env struct {
	db      *sql.DB
	clock   *fakeClock
	m       *Manager
	changes int
}

func newEnv(t *testing.T) *env {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := conn.Exec("INSERT INTO projects (id, name, color) VALUES (1, 'Work', '#112233'), (2, 'Old', '#445566')"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec("UPDATE projects SET archived = 1 WHERE id = 2"); err != nil {
		t.Fatal(err)
	}
	e := &env{db: conn, clock: &fakeClock{now: at(1, 9, 0, 12)}}
	e.m = NewManager(conn, e.clock, func() { e.changes++ })
	return e
}

func (e *env) entries(t *testing.T) []string {
	t.Helper()
	rows, err := e.db.Query("SELECT project_id, start_at, end_at, COALESCE(note, '') FROM entries ORDER BY start_at")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var p int64
		var s, en, n string
		if err := rows.Scan(&p, &s, &en, &n); err != nil {
			t.Fatal(err)
		}
		out = append(out, strings.Join([]string{s, en, n}, "|"))
	}
	return out
}

func wantErr(t *testing.T, err error, substr string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), substr) {
		t.Errorf("err = %v; want it to contain %q", err, substr)
	}
}

func TestNothingRunningAtFirst(t *testing.T) {
	e := newEnv(t)
	if cur, err := e.m.Current(); err != nil || cur != nil {
		t.Errorf("Current = %+v, %v; want nil", cur, err)
	}
}

func TestStartThenStopSavesAnEntry(t *testing.T) {
	e := newEnv(t)
	r, err := e.m.Start(1, "  planning  ")
	if err != nil {
		t.Fatal(err)
	}
	if r.ProjectName != "Work" || r.ProjectColor != "#112233" || r.StartedAt != "2026-12-01T09:00:12" || r.Note != "planning" || r.NeedsAnswer {
		t.Errorf("started %+v", r)
	}
	if cur, _ := e.m.Current(); cur == nil || cur.StartedAt != r.StartedAt {
		t.Errorf("Current = %+v", cur)
	}

	e.clock.now = at(1, 11, 30, 50)
	res, err := e.m.Stop()
	if err != nil {
		t.Fatal(err)
	}
	if res.Discarded || len(res.Saved) != 1 || res.Saved[0].Start != "09:00" || res.Saved[0].End != "11:30" || res.Saved[0].Minutes != 150 {
		t.Errorf("result %+v", res)
	}
	if got := e.entries(t); len(got) != 1 || got[0] != "2026-12-01T09:00|2026-12-01T11:30|planning" {
		t.Errorf("entries = %v", got)
	}
	if cur, _ := e.m.Current(); cur != nil {
		t.Errorf("the timer is still running after Stop: %+v", cur)
	}
	if e.changes != 2 {
		t.Errorf("change notifications = %d; want 2 (start and stop)", e.changes)
	}
}

func TestStoppingWithinAMinuteSavesNothing(t *testing.T) {
	e := newEnv(t)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 9, 0, 50)
	res, err := e.m.Stop()
	if err != nil || !res.Discarded || len(res.Saved) != 0 {
		t.Errorf("result %+v, %v; want discarded", res, err)
	}
	if got := e.entries(t); len(got) != 0 {
		t.Errorf("entries = %v; want none", got)
	}
	if cur, _ := e.m.Current(); cur != nil {
		t.Error("the timer is still running after a discarded stop")
	}
}

func TestStopAfterMidnightSplitsIntoOneEntryPerDay(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 22, 10, 0)
	if _, err := e.m.Start(1, "late"); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(2, 1, 20, 0)
	res, err := e.m.Stop()
	if err != nil || len(res.Saved) != 2 {
		t.Fatalf("result %+v, %v", res, err)
	}
	want := []string{"2026-12-01T22:10|2026-12-01T23:59|late", "2026-12-02T00:00|2026-12-02T01:20|late"}
	if got := e.entries(t); strings.Join(got, ";") != strings.Join(want, ";") {
		t.Errorf("entries = %v; want %v", got, want)
	}
}

func TestStartRules(t *testing.T) {
	e := newEnv(t)
	_, err := e.m.Start(99, "")
	wantErr(t, err, "choose a project")
	_, err = e.m.Start(2, "")
	wantErr(t, err, "archived")
	_, err = e.m.Start(1, strings.Repeat("n", 501))
	wantErr(t, err, "at most")

	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	_, err = e.m.Start(1, "")
	wantErr(t, err, "already running on Work")
	if cur, _ := e.m.Current(); cur == nil {
		t.Error("the running timer was lost")
	}
}

func TestStopAndDiscardWithNoTimer(t *testing.T) {
	e := newEnv(t)
	_, err := e.m.Stop()
	wantErr(t, err, "no timer is running")
	wantErr(t, e.m.Discard(), "no timer is running")
	wantErr(t, e.m.KeepRunning(), "no timer is running")
	_, err = e.m.StopAtMidnight()
	wantErr(t, err, "no timer is running")
}

func TestDiscardSavesNothing(t *testing.T) {
	e := newEnv(t)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 12, 0, 0)
	if err := e.m.Discard(); err != nil {
		t.Fatal(err)
	}
	if got := e.entries(t); len(got) != 0 {
		t.Errorf("entries = %v; want none", got)
	}
	if cur, _ := e.m.Current(); cur != nil {
		t.Error("still running")
	}
}

func TestTheTimerSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	open := func() *sql.DB {
		conn, err := db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		return conn
	}
	clock := &fakeClock{now: at(1, 9, 0, 0)}
	conn := open()
	if _, err := conn.Exec("INSERT INTO projects (id, name) VALUES (1, 'Work')"); err != nil {
		t.Fatal(err)
	}
	if _, err := NewManager(conn, clock, nil).Start(1, "n"); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close() // the app quits or crashes

	conn = open()
	defer func() { _ = conn.Close() }()
	clock.now = at(1, 10, 15, 0)
	m := NewManager(conn, clock, nil)
	if cur, err := m.Current(); err != nil || cur == nil || cur.StartedAt != "2026-12-01T09:00:00" {
		t.Fatalf("after restart: %+v, %v", cur, err)
	}
	res, err := m.Stop()
	if err != nil || len(res.Saved) != 1 || res.Saved[0].Minutes != 75 {
		t.Errorf("result %+v, %v; want 75 minutes", res, err)
	}
}

func TestNeedsAnswerAfterMidnightUntilKept(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 22, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	if cur, _ := e.m.Current(); cur.NeedsAnswer {
		t.Error("needs an answer on the day it was started")
	}

	e.clock.now = at(2, 0, 5, 0)
	if cur, _ := e.m.Current(); !cur.NeedsAnswer {
		t.Error("should need an answer after midnight")
	}
	if err := e.m.KeepRunning(); err != nil {
		t.Fatal(err)
	}
	if cur, _ := e.m.Current(); cur.NeedsAnswer {
		t.Error("still needs an answer after choosing to keep running")
	}

	e.clock.now = at(2, 23, 0, 0) // later the same day: still answered
	if cur, _ := e.m.Current(); cur.NeedsAnswer {
		t.Error("asked again on the same day")
	}
	e.clock.now = at(3, 0, 1, 0) // the next midnight: ask again
	if cur, _ := e.m.Current(); !cur.NeedsAnswer {
		t.Error("should ask again after the next midnight")
	}
}

func TestStopAtMidnightCountsOnlyTimeBeforeIt(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 22, 10, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(2, 8, 0, 0) // answers "stop" the next morning
	res, err := e.m.StopAtMidnight()
	if err != nil || len(res.Saved) != 1 {
		t.Fatalf("result %+v, %v", res, err)
	}
	if res.Saved[0].Date != "2026-12-01" || res.Saved[0].Start != "22:10" || res.Saved[0].End != "23:59" {
		t.Errorf("saved %+v; want 22:10–23:59 on the 1st, not the night after", res.Saved[0])
	}
	if cur, _ := e.m.Current(); cur != nil {
		t.Error("still running")
	}
}

func TestStopAtMidnightRefusesATimerStartedToday(t *testing.T) {
	e := newEnv(t)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 12, 0, 0)
	_, err := e.m.StopAtMidnight()
	wantErr(t, err, "hasn't run past midnight")
	if cur, _ := e.m.Current(); cur == nil {
		t.Error("the timer was stopped (and its time thrown away) although it hadn't passed midnight")
	}
	if got := e.entries(t); len(got) != 0 {
		t.Errorf("entries = %v", got)
	}
}

func TestStopAtAnEarlierTimeSavesUpToThatTime(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 8, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 21, 0, 0) // the computer was asleep until now
	if _, err := e.m.StopAt(at(1, 19, 0, 0)); err != nil {
		t.Fatal(err)
	}
	if got := e.entries(t); len(got) != 1 || got[0] != "2026-12-01T08:00|2026-12-01T19:00|" {
		t.Errorf("entries = %v", got)
	}
}

func TestAFailedStopKeepsTheTimer(t *testing.T) {
	e := newEnv(t)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	// Make saving fail: the entries table is gone.
	if _, err := e.db.Exec("DROP TABLE entries"); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 11, 0, 0)
	if _, err := e.m.Stop(); err == nil {
		t.Fatal("expected an error")
	}
	if cur, _ := e.m.Current(); cur == nil {
		t.Error("the timer was deleted although its entry could not be saved: the time is lost")
	}
}

func (e *env) segments(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow("SELECT COUNT(*) FROM timer_segment").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPauseAndResumeMakeOneEntryPerStretch(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 9, 0, 12)
	if _, err := e.m.Start(1, "plan"); err != nil {
		t.Fatal(err)
	}

	e.clock.now = at(1, 10, 0, 30)
	paused, err := e.m.Pause()
	if err != nil {
		t.Fatal(err)
	}
	if !paused.Paused || paused.RunStartedAt != "" || paused.WorkedSeconds != 3618 || paused.NeedsAnswer {
		t.Errorf("paused %+v; want paused, no running stretch, 3618 s worked (1h 0m 18s)", paused)
	}
	if paused.StartedAt != "2026-12-01T09:00:12" {
		t.Errorf("StartedAt = %q; it is when the timer was first started", paused.StartedAt)
	}
	if got := e.entries(t); len(got) != 0 {
		t.Errorf("entries = %v; nothing is saved until the timer stops", got)
	}

	e.clock.now = at(1, 10, 30, 0) // a half hour break
	resumed, err := e.m.Resume()
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Paused || resumed.RunStartedAt != "2026-12-01T10:30:00" || resumed.WorkedSeconds != 3618 {
		t.Errorf("resumed %+v", resumed)
	}

	e.clock.now = at(1, 12, 0, 10)
	res, err := e.m.Stop()
	if err != nil || len(res.Saved) != 2 {
		t.Fatalf("result %+v, %v", res, err)
	}
	want := []string{"2026-12-01T09:00|2026-12-01T10:00|plan", "2026-12-01T10:30|2026-12-01T12:00|plan"}
	if got := e.entries(t); strings.Join(got, ";") != strings.Join(want, ";") {
		t.Errorf("entries = %v; want one per stretch %v", got, want)
	}
	if e.segments(t) != 0 {
		t.Error("finished stretches were left behind after the timer stopped")
	}
	if cur, _ := e.m.Current(); cur != nil {
		t.Error("still there after Stop")
	}
	if e.changes != 4 {
		t.Errorf("change notifications = %d; want 4 (start, pause, resume, stop)", e.changes)
	}
}

func TestWorkedSecondsAddUpAcrossSeveralPauses(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 9, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		pauseAt, resumeAt time.Time
	}{
		{at(1, 9, 10, 0), at(1, 9, 20, 0)},  // 10 min
		{at(1, 9, 50, 0), at(1, 10, 0, 0)},  // 30 min
		{at(1, 10, 5, 0), at(1, 10, 30, 0)}, // 5 min
	} {
		e.clock.now = step.pauseAt
		if _, err := e.m.Pause(); err != nil {
			t.Fatal(err)
		}
		e.clock.now = step.resumeAt
		if _, err := e.m.Resume(); err != nil {
			t.Fatal(err)
		}
	}
	e.clock.now = at(1, 10, 30, 0)
	cur, _ := e.m.Current()
	if cur.WorkedSeconds != (10+30+5)*60 {
		t.Errorf("WorkedSeconds = %d; want %d", cur.WorkedSeconds, (10+30+5)*60)
	}
}

func TestPauseAndResumeRules(t *testing.T) {
	e := newEnv(t)
	_, err := e.m.Pause()
	wantErr(t, err, "no timer is running")
	_, err = e.m.Resume()
	wantErr(t, err, "no timer is running")

	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	_, err = e.m.Resume()
	wantErr(t, err, "already running")

	e.clock.now = at(1, 10, 0, 0)
	if _, err := e.m.Pause(); err != nil {
		t.Fatal(err)
	}
	_, err = e.m.Pause()
	wantErr(t, err, "already paused")
	if e.segments(t) != 1 {
		t.Errorf("segments = %d; pausing twice must not record a second stretch", e.segments(t))
	}
}

func TestPausingAtOnceKeepsNoStretch(t *testing.T) {
	e := newEnv(t) // the clock hasn't moved since Start
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.Pause(); err != nil {
		t.Fatal(err)
	}
	if e.segments(t) != 0 {
		t.Errorf("segments = %d; a stretch of no time isn't worth keeping", e.segments(t))
	}
}

func TestStopWhilePausedSavesTheStretchesNotTheTimeSinceThePause(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 9, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 10, 0, 0)
	if _, err := e.m.Pause(); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 15, 0, 0) // five hours of break before stopping
	res, err := e.m.Stop()
	if err != nil || len(res.Saved) != 1 {
		t.Fatalf("result %+v, %v", res, err)
	}
	if got := e.entries(t); len(got) != 1 || got[0] != "2026-12-01T09:00|2026-12-01T10:00|" {
		t.Errorf("entries = %v; the break must not be counted as work", got)
	}
}

func TestDiscardWhilePausedDropsTheFinishedStretchesToo(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 9, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 10, 0, 0)
	if _, err := e.m.Pause(); err != nil {
		t.Fatal(err)
	}
	if err := e.m.Discard(); err != nil {
		t.Fatal(err)
	}
	if e.segments(t) != 0 || len(e.entries(t)) != 0 {
		t.Errorf("segments = %d, entries = %v; discarding throws everything away", e.segments(t), e.entries(t))
	}
	// And the next timer starts clean, without the old stretches.
	e.clock.now = at(1, 11, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	if cur, _ := e.m.Current(); cur.WorkedSeconds != 0 {
		t.Errorf("WorkedSeconds = %d for a brand new timer", cur.WorkedSeconds)
	}
}

func TestStretchesThatCrossMidnightAreSplit(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 22, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(2, 1, 0, 0)
	if _, err := e.m.Pause(); err != nil { // the first stretch runs from 22:00 to 01:00
		t.Fatal(err)
	}
	e.clock.now = at(2, 2, 0, 0)
	if _, err := e.m.Resume(); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(2, 3, 0, 0)
	if _, err := e.m.Stop(); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"2026-12-01T22:00|2026-12-01T23:59|",
		"2026-12-02T00:00|2026-12-02T01:00|",
		"2026-12-02T02:00|2026-12-02T03:00|",
	}
	if got := e.entries(t); strings.Join(got, ";") != strings.Join(want, ";") {
		t.Errorf("entries = %v; want %v", got, want)
	}
}

func TestAPausedTimerSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	open := func() *sql.DB {
		conn, err := db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		return conn
	}
	clock := &fakeClock{now: at(1, 9, 0, 0)}
	conn := open()
	if _, err := conn.Exec("INSERT INTO projects (id, name) VALUES (1, 'Work')"); err != nil {
		t.Fatal(err)
	}
	m := NewManager(conn, clock, nil)
	if _, err := m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	clock.now = at(1, 10, 0, 0)
	if _, err := m.Pause(); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close() // quit while paused

	conn = open()
	defer func() { _ = conn.Close() }()
	clock.now = at(1, 13, 0, 0)
	m = NewManager(conn, clock, nil)
	cur, err := m.Current()
	if err != nil || cur == nil || !cur.Paused || cur.WorkedSeconds != 3600 {
		t.Fatalf("after restart: %+v, %v; want paused with an hour worked", cur, err)
	}
	if _, err := m.Resume(); err != nil {
		t.Fatal(err)
	}
	clock.now = at(1, 14, 0, 0)
	res, err := m.Stop()
	if err != nil || len(res.Saved) != 2 || res.Saved[0].Minutes != 60 || res.Saved[1].Minutes != 60 {
		t.Errorf("result %+v, %v; want two one-hour entries", res, err)
	}
}

func TestOnlyARunningStretchNeedsAnAnswerAtMidnight(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 22, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(2, 0, 30, 0)
	if cur, _ := e.m.Current(); !cur.NeedsAnswer {
		t.Fatal("a running timer past midnight should need an answer")
	}
	if _, err := e.m.Pause(); err != nil {
		t.Fatal(err)
	}
	if cur, _ := e.m.Current(); cur.NeedsAnswer {
		t.Error("a paused timer isn't counting time, so it has nothing to ask")
	}
	e.clock.now = at(2, 8, 0, 0)
	if _, err := e.m.Resume(); err != nil {
		t.Fatal(err)
	}
	if cur, _ := e.m.Current(); cur.NeedsAnswer {
		t.Error("the new stretch started today, so there is nothing to ask yet")
	}
}

func TestMidnightAnswersRefuseAPausedTimer(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 22, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 23, 0, 0)
	if _, err := e.m.Pause(); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(2, 8, 0, 0)
	wantErr(t, e.m.KeepRunning(), "paused")
	_, err := e.m.StopAtMidnight()
	wantErr(t, err, "paused")
	if cur, _ := e.m.Current(); cur == nil || e.segments(t) != 1 {
		t.Error("the paused timer or its recorded stretch was lost")
	}
}

func TestAFailedStopKeepsTheFinishedStretchesToo(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 9, 0, 0)
	if _, err := e.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 10, 0, 0)
	if _, err := e.m.Pause(); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 10, 30, 0)
	if _, err := e.m.Resume(); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec("DROP TABLE entries"); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 11, 0, 0)
	if _, err := e.m.Stop(); err == nil {
		t.Fatal("expected an error")
	}
	if cur, _ := e.m.Current(); cur == nil || cur.WorkedSeconds != 3600 || e.segments(t) != 1 {
		t.Errorf("the timer or its first stretch was lost: %+v, segments %d", cur, e.segments(t))
	}
}

func TestStartFromAnEarlierTimeToday(t *testing.T) {
	cases := map[string]string{
		"9":     "2026-12-01T09:00:00",
		"09":    "2026-12-01T09:00:00",
		"9:30":  "2026-12-01T09:30:00",
		"09:30": "2026-12-01T09:30:00",
		" 8 ":   "2026-12-01T08:00:00",
		"10:30": "2026-12-01T10:30:00", // exactly now: allowed
		"0":     "2026-12-01T00:00:00",
	}
	for typed, want := range cases {
		e := newEnv(t)
		e.clock.now = at(1, 10, 30, 15)
		r, err := e.m.StartFrom(1, "", typed)
		if err != nil {
			t.Errorf("StartFrom(%q): %v", typed, err)
			continue
		}
		if r.StartedAt != want || r.RunStartedAt != want || r.Paused {
			t.Errorf("StartFrom(%q) = started %s, running since %s; want %s for both", typed, r.StartedAt, r.RunStartedAt, want)
		}
	}
}

func TestAnEmptyStartTimeMeansNow(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 10, 30, 15)
	r, err := e.m.StartFrom(1, "", "   ")
	if err != nil || r.StartedAt != "2026-12-01T10:30:15" {
		t.Errorf("= %+v, %v; want a timer started now", r, err)
	}
}

func TestABackdatedTimerCountsFromThatTimeAndSavesFromIt(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 10, 30, 0)
	if _, err := e.m.StartFrom(1, "standup", "9"); err != nil {
		t.Fatal(err)
	}
	cur, _ := e.m.Current()
	if cur.NeedsAnswer || cur.WorkedSeconds != 0 { // the running stretch is counted by the window from RunStartedAt
		t.Errorf("Current = %+v", cur)
	}
	e.clock.now = at(1, 11, 0, 0)
	res, err := e.m.Stop()
	if err != nil || len(res.Saved) != 1 || res.Saved[0].Start != "09:00" || res.Saved[0].End != "11:00" || res.Saved[0].Minutes != 120 {
		t.Errorf("result %+v, %v; want 09:00–11:00", res, err)
	}
}

func TestAStartTimeInTheFutureIsRefused(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 8, 12, 0)
	_, err := e.m.StartFrom(1, "", "9")
	wantErr(t, err, "09:00 hasn't happened yet (it is 08:12)")
	if cur, _ := e.m.Current(); cur != nil {
		t.Error("a timer was started although the time was refused")
	}
	// One minute ahead is still the future.
	e.clock.now = at(1, 8, 59, 0)
	_, err = e.m.StartFrom(1, "", "9")
	wantErr(t, err, "hasn't happened yet")
}

func TestOnlyAClockTimeIsAcceptedAsAStartTime(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 12, 0, 0)
	for _, typed := range []string{"x", "25", "9:60", "09:00–11:30", "9-11", "2h", "2h 30m", "1,45", "9:5"} {
		_, err := e.m.StartFrom(1, "", typed)
		wantErr(t, err, "enter the time you started, like 9 or 09:30")
		if err != nil && !strings.Contains(err.Error(), typed) {
			t.Errorf("the message for %q should show what was typed: %v", typed, err)
		}
	}
	if cur, _ := e.m.Current(); cur != nil {
		t.Error("a timer was started from invalid input")
	}
}

func TestATimerCannotStartFromBeforeItsOwnCutoff(t *testing.T) {
	e := newEnv(t) // work ends 17:00, so a timer stops by itself at 19:00
	e.clock.now = at(1, 19, 30, 0)
	_, err := e.m.StartFrom(1, "", "8")
	wantErr(t, err, "would already have stopped at 19:00")
	wantErr(t, err, "add an entry instead")
	if cur, _ := e.m.Current(); cur != nil {
		t.Error("a timer was started that would be stopped at once")
	}

	// A time after the cutoff has no cutoff, so it is fine (the midnight check watches it).
	if _, err := e.m.StartFrom(1, "", "19:10"); err != nil {
		t.Errorf("19:10 has no cutoff and should be allowed: %v", err)
	}
}

func TestTheCutoffFollowsTheWorkHoursWhenBackdating(t *testing.T) {
	e := newEnv(t)
	if _, err := e.db.Exec("INSERT INTO settings (key, value) VALUES ('work_end', '18:00') ON CONFLICT(key) DO UPDATE SET value = excluded.value"); err != nil {
		t.Fatal(err)
	}
	e.clock.now = at(1, 19, 30, 0) // the cutoff is now 20:00, still ahead
	if _, err := e.m.StartFrom(1, "", "8"); err != nil {
		t.Errorf("should be allowed with work ending at 18:00: %v", err)
	}
}

func TestOtherStartRulesStillApplyWhenBackdating(t *testing.T) {
	e := newEnv(t)
	e.clock.now = at(1, 12, 0, 0)
	_, err := e.m.StartFrom(2, "", "9")
	wantErr(t, err, "archived")
	_, err = e.m.StartFrom(99, "", "9")
	wantErr(t, err, "choose a project")
	if _, err := e.m.StartFrom(1, "", "9"); err != nil {
		t.Fatal(err)
	}
	_, err = e.m.StartFrom(1, "", "10")
	wantErr(t, err, "already running")
	if cur, _ := e.m.Current(); cur.StartedAt != "2026-12-01T09:00:00" {
		t.Errorf("the running timer was changed: %+v", cur)
	}
}
