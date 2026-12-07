package reminder

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Calendar used by the tests: Mon 30 Nov 2026 … Sun 6 Dec 2026.
var (
	mon = time.Date(2026, 11, 30, 0, 0, 0, 0, time.Local)
	tue = mon.AddDate(0, 0, 1)
	sat = mon.AddDate(0, 0, 5)
)

func at(day time.Time, hh, mm int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hh, mm, 0, 0, time.Local)
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

type fakeStore struct {
	reminders   []Reminder
	schedule    Schedule
	lastEntry   map[string]int // date -> minutes since midnight
	scheduleErr error
	remindErr   error
	entryErr    error
	timer       bool
	timerErr    error
}

func (s *fakeStore) Reminders() ([]Reminder, error) { return s.reminders, s.remindErr }
func (s *fakeStore) Schedule() (Schedule, error)    { return s.schedule, s.scheduleErr }
func (s *fakeStore) TimerRunning() (bool, error)    { return s.timer, s.timerErr }
func (s *fakeStore) LastEntryEnd(date string) (int, bool, error) {
	m, ok := s.lastEntry[date]
	return m, ok, s.entryErr
}

type fakeNotifier struct {
	sent []Notification
	err  error
}

func (n *fakeNotifier) Notify(x Notification) error {
	n.sent = append(n.sent, x)
	return n.err
}

type env struct {
	clock    *fakeClock
	store    *fakeStore
	notifier *fakeNotifier
	engine   *Engine
}

func newEnv(reminders ...Reminder) *env {
	e := &env{
		clock:    &fakeClock{now: at(tue, 8, 0)},
		store:    &fakeStore{reminders: reminders, schedule: DefaultSchedule(), lastEntry: map[string]int{}},
		notifier: &fakeNotifier{},
	}
	e.engine = NewEngine(e.store, e.notifier, e.clock)
	return e
}

// tickAt moves the clock and ticks, failing the test on error.
func (e *env) tickAt(t *testing.T, when time.Time) {
	t.Helper()
	e.clock.now = when
	if err := e.engine.Tick(); err != nil {
		t.Fatalf("Tick at %v: %v", when.Format("Mon 15:04"), err)
	}
}

func (e *env) count() int { return len(e.notifier.sent) }

var weekdays = []int{1, 2, 3, 4, 5}

func scheduled(id int64, hhmm string, days ...int) Reminder {
	if len(days) == 0 {
		days = weekdays
	}
	return Reminder{ID: id, Kind: KindScheduled, Time: hhmm, Weekdays: days, Enabled: true}
}

func idle(id int64, minutes int) Reminder {
	return Reminder{ID: id, Kind: KindIdle, IdleMinutes: minutes, Enabled: true}
}

func TestScheduledFiresOnceWhenTheTimePasses(t *testing.T) {
	e := newEnv(scheduled(1, "11:45"))
	e.tickAt(t, at(tue, 11, 44)) // first tick
	if e.count() != 0 {
		t.Fatal("fired before its time")
	}
	e.tickAt(t, at(tue, 11, 45))
	if e.count() != 1 {
		t.Fatalf("sent %d at 11:45; want 1", e.count())
	}
	for _, m := range []int{46, 47, 50, 59} {
		e.tickAt(t, at(tue, 11, m))
	}
	if e.count() != 1 {
		t.Errorf("sent %d in total; a scheduled reminder must fire once", e.count())
	}
	if got := e.notifier.sent[0]; got.Title == "" || got.ID == "" {
		t.Errorf("notification incomplete: %+v", got)
	}
}

func TestScheduledRespectsWeekdayAndEnabled(t *testing.T) {
	// Only Mondays, but it's Tuesday.
	e := newEnv(scheduled(1, "11:45", 1))
	e.tickAt(t, at(tue, 11, 44))
	e.tickAt(t, at(tue, 11, 46))
	if e.count() != 0 {
		t.Error("fired on the wrong weekday")
	}

	off := scheduled(2, "11:45")
	off.Enabled = false
	e = newEnv(off)
	e.tickAt(t, at(tue, 11, 44))
	e.tickAt(t, at(tue, 11, 46))
	if e.count() != 0 {
		t.Error("a disabled reminder fired")
	}
}

func TestNothingFiresOutsideWorkingHoursOrOnNonWorkDays(t *testing.T) {
	// Before the start of work (09:00) and after the end (17:00).
	for _, hhmm := range []string{"08:00", "17:30"} {
		e := newEnv(scheduled(1, hhmm))
		for _, mins := range [][2]int{{7, 59}, {8, 1}, {17, 29}, {17, 31}} {
			e.tickAt(t, at(tue, mins[0], mins[1]))
		}
		if e.count() != 0 {
			t.Errorf("reminder at %s fired outside working hours", hhmm)
		}
	}
	// A reminder at exactly the end of the day never fires (end is exclusive).
	e := newEnv(scheduled(1, "17:00"))
	e.tickAt(t, at(tue, 16, 59))
	e.tickAt(t, at(tue, 17, 0))
	if e.count() != 0 {
		t.Error("reminder at the end of work hours fired")
	}
	// Saturday isn't a work day, even though the reminder lists it.
	e = newEnv(scheduled(1, "11:45", 1, 2, 3, 4, 5, 6, 7))
	e.tickAt(t, at(sat, 11, 44))
	e.tickAt(t, at(sat, 11, 46))
	if e.count() != 0 {
		t.Error("fired on a non-working day")
	}
}

func TestWorkingHoursAreReadFreshEveryTick(t *testing.T) {
	e := newEnv(scheduled(1, "08:00"))
	e.store.schedule.Start = "07:00" // user moved the start earlier
	e.tickAt(t, at(tue, 7, 59))
	e.tickAt(t, at(tue, 8, 0))
	if e.count() != 1 {
		t.Errorf("sent %d; the changed working hours should apply", e.count())
	}
}

func TestFirstTickNeverFiresRemindersFromThePast(t *testing.T) {
	e := newEnv(scheduled(1, "11:45"))
	e.tickAt(t, at(tue, 12, 0)) // app launched after the reminder's time
	e.tickAt(t, at(tue, 12, 1))
	if e.count() != 0 {
		t.Error("fired a reminder that was due before the app started")
	}
}

func TestScheduledAfterSleep(t *testing.T) {
	e := newEnv(scheduled(1, "11:45"))
	e.tickAt(t, at(tue, 11, 0))
	e.tickAt(t, at(tue, 11, 50)) // woke 5 minutes late: still worth showing
	if e.count() != 1 {
		t.Errorf("sent %d after a short sleep; want 1", e.count())
	}

	e = newEnv(scheduled(1, "11:45"))
	e.tickAt(t, at(tue, 11, 0))
	e.tickAt(t, at(tue, 12, 30)) // 45 minutes late: stale
	if e.count() != 0 {
		t.Error("fired a stale reminder after a long sleep")
	}
}

func TestIdleFiresAfterTheIdleTimeAndRepeats(t *testing.T) {
	e := newEnv(idle(1, 120))
	e.tickAt(t, at(tue, 9, 0)) // work starts; nothing logged
	e.tickAt(t, at(tue, 10, 59))
	if e.count() != 0 {
		t.Fatal("fired before the idle time had passed")
	}
	e.tickAt(t, at(tue, 11, 0))
	if e.count() != 1 {
		t.Fatalf("sent %d at 11:00; want 1", e.count())
	}
	if got := e.notifier.sent[0]; !strings.Contains(got.Title, "2h") || !strings.Contains(got.Body, "Nothing logged yet today") {
		t.Errorf("notification = %+v", got)
	}
	e.tickAt(t, at(tue, 12, 59))
	if e.count() != 1 {
		t.Error("repeated before waiting the idle time again")
	}
	e.tickAt(t, at(tue, 13, 0))
	if e.count() != 2 {
		t.Errorf("sent %d at 13:00; want 2", e.count())
	}
}

func TestIdleIsCountedFromTheLatestEntry(t *testing.T) {
	e := newEnv(idle(1, 120))
	e.store.lastEntry[tue.Format("2006-01-02")] = 11*60 + 30 // ended 11:30
	e.tickAt(t, at(tue, 12, 0))
	e.tickAt(t, at(tue, 13, 29))
	if e.count() != 0 {
		t.Fatal("fired although the last entry ended less than 2h ago")
	}
	e.tickAt(t, at(tue, 13, 30))
	if e.count() != 1 {
		t.Fatalf("sent %d at 13:30; want 1", e.count())
	}
	if body := e.notifier.sent[0].Body; !strings.Contains(body, "11:30") {
		t.Errorf("body %q should say when the last entry ended", body)
	}
}

func TestIdleIgnoresEntriesBeforeWorkStartAndOtherDays(t *testing.T) {
	e := newEnv(idle(1, 120))
	// Ended 08:15, before work starts at 09:00, so it doesn't count.
	e.store.lastEntry[tue.Format("2006-01-02")] = 8*60 + 15
	// Yesterday's entry must not matter either.
	e.store.lastEntry[mon.Format("2006-01-02")] = 16 * 60
	e.tickAt(t, at(tue, 10, 0))
	e.tickAt(t, at(tue, 11, 0))
	if e.count() != 1 || !strings.Contains(e.notifier.sent[0].Body, "yet today") {
		t.Errorf("sent %d: %+v", e.count(), e.notifier.sent)
	}
}

func TestIdleStartsFreshEachDay(t *testing.T) {
	e := newEnv(idle(1, 120))
	e.tickAt(t, at(mon, 15, 0))
	e.tickAt(t, at(mon, 16, 0)) // fires on Monday
	before := e.count()
	e.tickAt(t, at(tue, 9, 30))
	e.tickAt(t, at(tue, 10, 59))
	if e.count() != before {
		t.Error("yesterday's reminder suppressed or triggered today's early")
	}
	e.tickAt(t, at(tue, 11, 0))
	if e.count() != before+1 {
		t.Errorf("sent %d; want %d (2h after the start of Tuesday's work)", e.count(), before+1)
	}
}

func TestIdleOutsideWorkingHoursAndWithZeroMinutes(t *testing.T) {
	e := newEnv(idle(1, 60))
	e.tickAt(t, at(tue, 17, 30))
	e.tickAt(t, at(tue, 20, 0))
	e.tickAt(t, at(sat, 12, 0))
	if e.count() != 0 {
		t.Error("idle reminder fired outside working hours")
	}
	e = newEnv(idle(2, 0))
	e.tickAt(t, at(tue, 12, 0))
	e.tickAt(t, at(tue, 12, 1))
	if e.count() != 0 {
		t.Error("an idle reminder with no idle time fired")
	}
}

func TestIdleRemindersPauseWhileATimerRuns(t *testing.T) {
	e := newEnv(idle(1, 120))
	e.tickAt(t, at(tue, 9, 0))
	e.store.timer = true
	e.tickAt(t, at(tue, 11, 0)) // would fire (nothing logged since 09:00) if no timer ran
	e.tickAt(t, at(tue, 14, 0))
	if e.count() != 0 {
		t.Fatalf("sent %d while a timer was running", e.count())
	}

	// The timer stops and its entry ends now: a fresh idle period starts then.
	e.store.timer = false
	e.store.lastEntry[tue.Format("2006-01-02")] = 14*60 + 5
	e.tickAt(t, at(tue, 15, 0))
	if e.count() != 0 {
		t.Errorf("fired %d minutes after the timer's entry ended, before the idle time", 55)
	}
	e.tickAt(t, at(tue, 16, 5))
	if e.count() != 1 {
		t.Errorf("sent %d; want the reminder 2h after the timer's entry", e.count())
	}
}

func TestScheduledRemindersStillFireWhileATimerRuns(t *testing.T) {
	e := newEnv(scheduled(1, "16:30"))
	e.store.timer = true
	e.tickAt(t, at(tue, 16, 29))
	e.tickAt(t, at(tue, 16, 30))
	if e.count() != 1 {
		t.Errorf("sent %d; a scheduled reminder (a good moment to stop) should still appear", e.count())
	}
}

func TestSeveralRemindersAreIndependent(t *testing.T) {
	e := newEnv(scheduled(1, "11:00"), idle(2, 120), scheduled(3, "11:00"))
	e.tickAt(t, at(tue, 10, 59))
	e.tickAt(t, at(tue, 11, 0))
	if e.count() != 3 { // both scheduled ones, plus idle (nothing since 09:00)
		t.Errorf("sent %d; want 3", e.count())
	}
	ids := map[string]bool{}
	for _, n := range e.notifier.sent {
		ids[n.ID] = true
	}
	if len(ids) != 3 {
		t.Errorf("notification IDs are not unique: %v", e.notifier.sent)
	}
}

func TestErrorsAreReportedWithoutStoppingOtherReminders(t *testing.T) {
	e := newEnv(scheduled(1, "11:00"))
	e.store.scheduleErr = errors.New("db gone")
	e.clock.now = at(tue, 11, 0)
	if err := e.engine.Tick(); err == nil || !strings.Contains(err.Error(), "working hours") {
		t.Errorf("schedule error: %v", err)
	}

	e = newEnv(scheduled(1, "11:00"))
	e.store.remindErr = errors.New("db gone")
	e.clock.now = at(tue, 11, 0)
	if err := e.engine.Tick(); err == nil || !strings.Contains(err.Error(), "reminders") {
		t.Errorf("reminders error: %v", err)
	}

	// A broken notifier doesn't stop the second reminder from being tried.
	e = newEnv(scheduled(1, "11:00"), scheduled(2, "11:00"))
	e.notifier.err = errors.New("notifications are off")
	e.tickAt2(t, at(tue, 10, 59), at(tue, 11, 0))
	if e.count() != 2 {
		t.Errorf("tried %d notifications; want both", e.count())
	}

	e = newEnv(scheduled(1, "11:00"))
	e.store.timerErr = errors.New("db gone")
	e.clock.now = at(tue, 11, 0)
	if err := e.engine.Tick(); err == nil || !strings.Contains(err.Error(), "timer") {
		t.Errorf("timer error: %v", err)
	}

	e = newEnv(idle(1, 60))
	e.store.entryErr = errors.New("db gone")
	e.clock.now = at(tue, 12, 0)
	if err := e.engine.Tick(); err == nil || !strings.Contains(err.Error(), "entries") {
		t.Errorf("entries error: %v", err)
	}
}

// tickAt2 ticks at first, then at second, ignoring errors (used when the
// notifier is expected to fail).
func (e *env) tickAt2(t *testing.T, first, second time.Time) {
	t.Helper()
	e.clock.now = first
	_ = e.engine.Tick()
	e.clock.now = second
	if err := e.engine.Tick(); err == nil {
		t.Error("expected the notifier's error to be returned")
	}
}

func TestRunTicksUntilCancelled(t *testing.T) {
	e := newEnv()
	var ticks atomic.Int32
	e.store.reminders = nil
	counting := &countingStore{fakeStore: e.store, ticks: &ticks}
	eng := NewEngine(counting, e.notifier, e.clock)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { eng.Run(ctx, time.Millisecond); close(done) }()

	deadline := time.After(2 * time.Second)
	for ticks.Load() < 3 {
		select {
		case <-deadline:
			t.Fatal("Run did not tick repeatedly")
		case <-time.After(time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}

type countingStore struct {
	*fakeStore
	ticks *atomic.Int32
}

func (c *countingStore) Schedule() (Schedule, error) {
	c.ticks.Add(1)
	return c.fakeStore.Schedule()
}
