package timer

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Nomijah/TimeTracker/internal/reminder"
)

type fakeNotifier struct {
	sent []Notice
	err  error
}

func (n *fakeNotifier) NotifyTimer(x Notice) error {
	n.sent = append(n.sent, x)
	return n.err
}

type wenv struct {
	*env
	sched    reminder.Schedule
	notifier *fakeNotifier
	w        *Watcher
}

func newWatcherEnv(t *testing.T) *wenv {
	t.Helper()
	e := newEnv(t)
	we := &wenv{env: e, sched: reminder.DefaultSchedule(), notifier: &fakeNotifier{}} // 09:00–17:00
	we.w = NewWatcher(e.m, func() (reminder.Schedule, error) { return we.sched, nil }, we.notifier, e.clock)
	return we
}

func (we *wenv) tickAt(t *testing.T, when time.Time) {
	t.Helper()
	we.clock.now = when
	if err := we.w.Tick(); err != nil {
		t.Fatalf("Tick at %s: %v", when.Format("Mon 15:04"), err)
	}
}

func (we *wenv) start(t *testing.T, when time.Time) {
	t.Helper()
	we.clock.now = when
	if _, err := we.m.Start(1, ""); err != nil {
		t.Fatal(err)
	}
}

func TestNothingHappensWithoutATimer(t *testing.T) {
	we := newWatcherEnv(t)
	we.tickAt(t, at(1, 23, 0, 0))
	we.tickAt(t, at(2, 3, 0, 0))
	if len(we.notifier.sent) != 0 {
		t.Errorf("notified with no timer running: %+v", we.notifier.sent)
	}
}

func TestATimerRunsUntilTwoHoursAfterTheEndOfWork(t *testing.T) {
	we := newWatcherEnv(t)
	we.start(t, at(1, 9, 0, 0))
	we.tickAt(t, at(1, 17, 0, 0))
	we.tickAt(t, at(1, 18, 59, 0))
	if cur, _ := we.m.Current(); cur == nil || len(we.notifier.sent) != 0 {
		t.Fatal("stopped before two hours after the end of work")
	}
	we.tickAt(t, at(1, 19, 0, 0))
	if cur, _ := we.m.Current(); cur != nil {
		t.Fatal("still running at 19:00")
	}
	if got := we.entries(t); len(got) != 1 || got[0] != "2026-12-01T09:00|2026-12-01T19:00|" {
		t.Errorf("entries = %v; want 09:00–19:00", got)
	}
	if len(we.notifier.sent) != 1 || !strings.Contains(we.notifier.sent[0].Title, "stopped automatically") ||
		!strings.Contains(we.notifier.sent[0].Body, "Work, 09:00–19:00 (10h)") || we.notifier.sent[0].Prompt {
		t.Errorf("notification = %+v", we.notifier.sent)
	}
}

func TestTheEntryEndsAtTheCutoffEvenIfTheAppWasNotRunningThen(t *testing.T) {
	we := newWatcherEnv(t)
	we.start(t, at(1, 14, 0, 0))
	we.tickAt(t, at(2, 8, 30, 0)) // the computer was off overnight; first tick next morning
	if got := we.entries(t); len(got) != 1 || got[0] != "2026-12-01T14:00|2026-12-01T19:00|" {
		t.Errorf("entries = %v; want 14:00–19:00, not the whole night", got)
	}
	if cur, _ := we.m.Current(); cur != nil {
		t.Error("still running")
	}
}

func TestChangedWorkHoursMoveTheCutoff(t *testing.T) {
	we := newWatcherEnv(t)
	we.sched.End = "18:00" // so the cutoff is 20:00
	we.start(t, at(1, 9, 0, 0))
	we.tickAt(t, at(1, 19, 30, 0))
	if cur, _ := we.m.Current(); cur == nil {
		t.Fatal("stopped before 20:00")
	}
	we.tickAt(t, at(1, 20, 0, 0))
	if cur, _ := we.m.Current(); cur != nil {
		t.Error("still running at 20:00")
	}
}

func TestATimerStartedAfterTheCutoffRunsUntilMidnight(t *testing.T) {
	we := newWatcherEnv(t)
	we.start(t, at(1, 20, 30, 0)) // after 19:00
	we.tickAt(t, at(1, 21, 0, 0))
	we.tickAt(t, at(1, 23, 59, 0))
	if cur, _ := we.m.Current(); cur == nil || len(we.notifier.sent) != 0 {
		t.Fatalf("a late timer must not be stopped or questioned before midnight (notices: %+v)", we.notifier.sent)
	}
}

func TestPastMidnightItAsksOncePerMidnightAndKeepsRunningMeanwhile(t *testing.T) {
	we := newWatcherEnv(t)
	we.start(t, at(1, 20, 30, 0))
	we.tickAt(t, at(2, 0, 1, 0))
	if len(we.notifier.sent) != 1 {
		t.Fatalf("sent %d notices at midnight; want the one question", len(we.notifier.sent))
	}
	q := we.notifier.sent[0]
	if !q.Prompt || !strings.Contains(q.Body, "Work has been running since yesterday 20:30") || !strings.Contains(q.Body, "Keep it running?") {
		t.Errorf("question = %+v", q)
	}

	// Nobody answers: it keeps running, and doesn't ask again the same day.
	we.tickAt(t, at(2, 3, 0, 0))
	we.tickAt(t, at(2, 12, 0, 0))
	if len(we.notifier.sent) != 1 {
		t.Errorf("asked again on the same day: %d notices", len(we.notifier.sent))
	}
	if cur, _ := we.m.Current(); cur == nil {
		t.Fatal("stopped without an answer")
	}

	// After the next midnight it asks again.
	we.tickAt(t, at(3, 0, 1, 0))
	if len(we.notifier.sent) != 2 {
		t.Errorf("sent %d notices; want a second question after the next midnight", len(we.notifier.sent))
	}
}

func TestAnsweringKeepRunningSilencesTheQuestion(t *testing.T) {
	we := newWatcherEnv(t)
	we.start(t, at(1, 20, 30, 0))
	we.clock.now = at(2, 0, 2, 0)
	if err := we.m.KeepRunning(); err != nil {
		t.Fatal(err)
	}
	we.tickAt(t, at(2, 0, 3, 0))
	if len(we.notifier.sent) != 0 {
		t.Errorf("asked although the user said to keep running: %+v", we.notifier.sent)
	}
}

func TestACutoffAfterMidnightStillGetsTheQuestionFirst(t *testing.T) {
	we := newWatcherEnv(t)
	we.sched.End = "23:00" // cutoff 01:00 the next morning
	we.start(t, at(1, 20, 0, 0))
	we.tickAt(t, at(2, 0, 1, 0))
	if len(we.notifier.sent) != 1 || !we.notifier.sent[0].Prompt {
		t.Fatalf("notices = %+v; want the midnight question", we.notifier.sent)
	}
	we.tickAt(t, at(2, 1, 0, 0))
	if cur, _ := we.m.Current(); cur != nil {
		t.Error("still running after the cutoff")
	}
	got := we.entries(t)
	if len(got) != 2 || got[0] != "2026-12-01T20:00|2026-12-01T23:59|" || got[1] != "2026-12-02T00:00|2026-12-02T01:00|" {
		t.Errorf("entries = %v; want one per day up to 01:00", got)
	}
}

func TestATimerStartedJustBeforeTheCutoffSavesTheMinute(t *testing.T) {
	// The cutoff is always on a whole minute, so a timer that started before it
	// has run for at least the minute it started in.
	we := newWatcherEnv(t)
	we.start(t, at(1, 18, 59, 10)) // 50 seconds before the 19:00 cutoff
	we.tickAt(t, at(1, 19, 5, 0))
	if got := we.entries(t); len(got) != 1 || got[0] != "2026-12-01T18:59|2026-12-01T19:00|" {
		t.Errorf("entries = %v", got)
	}
	if len(we.notifier.sent) != 1 || !strings.Contains(we.notifier.sent[0].Body, "(1m)") {
		t.Errorf("notices = %+v", we.notifier.sent)
	}
}

func TestANotificationFailureDoesNotUndoTheStop(t *testing.T) {
	we := newWatcherEnv(t)
	we.notifier.err = errors.New("notifications are off")
	we.start(t, at(1, 9, 0, 0))
	we.clock.now = at(1, 19, 0, 0)
	if err := we.w.Tick(); err == nil {
		t.Error("expected the notification error to be reported")
	}
	if got := we.entries(t); len(got) != 1 {
		t.Errorf("entries = %v; the time must be saved even if the notification can't be shown", got)
	}
	if cur, _ := we.m.Current(); cur != nil {
		t.Error("still running")
	}
}

func TestHumanStart(t *testing.T) {
	now := at(3, 8, 0, 0) // Thursday 3 December 2026
	cases := []struct {
		started time.Time
		want    string
	}{
		{at(3, 6, 10, 0), "06:10"},
		{at(2, 22, 10, 0), "yesterday 22:10"},
		{time.Date(2026, 11, 29, 22, 10, 0, 0, time.Local), "Sun 29 Nov 22:10"},
	}
	for _, c := range cases {
		if got := humanStart(c.started, now); got != c.want {
			t.Errorf("humanStart(%s) = %q; want %q", c.started.Format("2 Jan 15:04"), got, c.want)
		}
	}
}

func (we *wenv) pauseAt(t *testing.T, when time.Time) {
	t.Helper()
	we.clock.now = when
	if _, err := we.m.Pause(); err != nil {
		t.Fatal(err)
	}
}

func (we *wenv) resumeAt(t *testing.T, when time.Time) {
	t.Helper()
	we.clock.now = when
	if _, err := we.m.Resume(); err != nil {
		t.Fatal(err)
	}
}

func TestAPausedTimerEndsWhenARunningOneWouldAndSavesItsStretches(t *testing.T) {
	we := newWatcherEnv(t)
	we.start(t, at(1, 9, 0, 0))
	we.pauseAt(t, at(1, 10, 0, 0))
	we.tickAt(t, at(1, 12, 0, 0))
	we.tickAt(t, at(1, 18, 59, 0))
	if cur, _ := we.m.Current(); cur == nil || len(we.notifier.sent) != 0 {
		t.Fatal("ended before the cutoff")
	}
	we.tickAt(t, at(1, 19, 0, 0))
	if cur, _ := we.m.Current(); cur != nil {
		t.Fatal("still there at 19:00")
	}
	if got := we.entries(t); len(got) != 1 || got[0] != "2026-12-01T09:00|2026-12-01T10:00|" {
		t.Errorf("entries = %v; want just the stretch before the pause", got)
	}
	if len(we.notifier.sent) != 1 {
		t.Fatalf("notices = %+v", we.notifier.sent)
	}
	n := we.notifier.sent[0]
	if n.Title != "Your paused timer ended" || !strings.Contains(n.Body, "Work, 09:00–10:00 (1h) was saved.") || n.Prompt {
		t.Errorf("notice = %+v", n)
	}
}

func TestAPausedTimerWithNoCutoffEndsAtMidnightInsteadOfAsking(t *testing.T) {
	we := newWatcherEnv(t)
	we.start(t, at(1, 20, 30, 0)) // after the 19:00 cutoff, so it has none
	we.pauseAt(t, at(1, 21, 0, 0))
	we.tickAt(t, at(1, 23, 59, 0))
	if cur, _ := we.m.Current(); cur == nil {
		t.Fatal("ended before midnight")
	}
	we.tickAt(t, at(2, 0, 1, 0))
	if cur, _ := we.m.Current(); cur != nil {
		t.Fatal("a paused timer should end by itself after midnight")
	}
	if got := we.entries(t); len(got) != 1 || got[0] != "2026-12-01T20:30|2026-12-01T21:00|" {
		t.Errorf("entries = %v", got)
	}
	for _, n := range we.notifier.sent {
		if n.Prompt {
			t.Errorf("a paused timer must never be asked whether to keep running: %+v", n)
		}
	}
}

func TestResumingBeforeTheCutoffGivesAllStretchesAndTheirSummary(t *testing.T) {
	we := newWatcherEnv(t)
	we.start(t, at(1, 9, 0, 0))
	we.pauseAt(t, at(1, 10, 0, 0))
	we.resumeAt(t, at(1, 11, 0, 0))
	we.tickAt(t, at(1, 19, 0, 0))
	got := we.entries(t)
	if len(got) != 2 || got[0] != "2026-12-01T09:00|2026-12-01T10:00|" || got[1] != "2026-12-01T11:00|2026-12-01T19:00|" {
		t.Errorf("entries = %v", got)
	}
	if len(we.notifier.sent) != 1 || !strings.Contains(we.notifier.sent[0].Body, "Work, 09:00–10:00, 11:00–19:00 (9h) was saved.") ||
		we.notifier.sent[0].Title != "Your timer stopped automatically" {
		t.Errorf("notices = %+v", we.notifier.sent)
	}
}

func TestTheSummaryCountsEntriesWhenThereAreMany(t *testing.T) {
	res := StopResult{Saved: []Saved{
		{Start: "09:00", End: "09:30", Minutes: 30}, {Start: "10:00", End: "10:30", Minutes: 30},
		{Start: "11:00", End: "11:30", Minutes: 30}, {Start: "12:00", End: "12:30", Minutes: 30},
	}}
	if got := savedSummary("Work", res); got != "Work, 4 entries (2h) was saved." {
		t.Errorf("summary = %q", got)
	}
	if got := savedSummary("Work", StopResult{Discarded: true}); !strings.Contains(got, "nothing was saved") {
		t.Errorf("summary = %q", got)
	}
}

func TestAPausedTimerWithNothingRecordedEndsAndSaysSo(t *testing.T) {
	we := newWatcherEnv(t)
	we.start(t, at(1, 9, 0, 10))
	we.pauseAt(t, at(1, 9, 0, 40)) // 30 seconds: under a minute
	we.tickAt(t, at(1, 19, 0, 0))
	if got := we.entries(t); len(got) != 0 {
		t.Errorf("entries = %v", got)
	}
	if len(we.notifier.sent) != 1 || !strings.Contains(we.notifier.sent[0].Body, "nothing was saved") {
		t.Errorf("notices = %+v", we.notifier.sent)
	}
}
