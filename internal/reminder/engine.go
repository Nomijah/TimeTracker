package reminder

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/Nomijah/TimeTracker/internal/timeparse"
)

// maxLate is how long after its time a scheduled reminder may still fire. It
// covers a laptop waking from sleep a little after the reminder was due,
// without announcing something hours stale.
const maxLate = 15 * time.Minute

// Clock is the engine's source of the current time (injectable for tests).
type Clock interface{ Now() time.Time }

// SystemClock is the real clock.
type SystemClock struct{}

// Now returns the current local time.
func (SystemClock) Now() time.Time { return time.Now() }

// Store is what the engine reads. All of it is read fresh on every tick, so
// edits to reminders or working hours take effect within a minute.
type Store interface {
	Reminders() ([]Reminder, error)
	Schedule() (Schedule, error)
	// LastEntryEnd returns the latest end time (minutes since midnight) of
	// any entry on date ("YYYY-MM-DD"), and false if there are none.
	LastEntryEnd(date string) (minutes int, ok bool, err error)
	// TimerRunning reports whether a timer is running, which means the user is
	// logging time right now.
	TimerRunning() (bool, error)
}

// Notification is what to show the user.
type Notification struct {
	ID    string
	Title string
	Body  string
}

// Notifier shows a notification.
type Notifier interface {
	Notify(Notification) error
}

// Engine decides, once per Tick, which reminders are due.
//
// Rules:
//   - Nothing fires outside working hours or on non-working days.
//   - A scheduled reminder fires once, when the clock passes its time on one
//     of its weekdays. The first tick after the app starts never fires
//     reminders from the past.
//   - An idle reminder fires when nothing has been logged for its idle time,
//     counted from the end of today's latest entry, or from the start of work
//     if nothing has been logged today. It then waits the same time again
//     before repeating. While a timer is running it doesn't fire: the user is
//     obviously working.
//
// An Engine is not safe for concurrent use; call Tick from one goroutine.
type Engine struct {
	store    Store
	notifier Notifier
	clock    Clock

	lastTick time.Time
	lastIdle map[int64]time.Time // when each idle reminder last fired
}

// NewEngine returns an Engine.
func NewEngine(store Store, notifier Notifier, clock Clock) *Engine {
	return &Engine{store: store, notifier: notifier, clock: clock, lastIdle: map[int64]time.Time{}}
}

// Run ticks immediately and then every interval until ctx is cancelled.
func (e *Engine) Run(ctx context.Context, interval time.Duration) {
	e.tickAndLog()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.tickAndLog()
		}
	}
}

func (e *Engine) tickAndLog() {
	if err := e.Tick(); err != nil {
		log.Printf("reminders: %v", err)
	}
}

// Tick evaluates every reminder once and sends the notifications that are due.
// A failing notification doesn't stop the others; all errors are returned.
func (e *Engine) Tick() error {
	now := e.clock.Now()
	prev := e.lastTick
	e.lastTick = now
	if prev.IsZero() {
		prev = now // first tick: nothing in the past is "due"
	}

	sched, err := e.store.Schedule()
	if err != nil {
		return fmt.Errorf("read working hours: %w", err)
	}
	if !sched.Contains(now) {
		return nil
	}
	reminders, err := e.store.Reminders()
	if err != nil {
		return fmt.Errorf("read reminders: %w", err)
	}

	timerRunning, err := e.store.TimerRunning()
	if err != nil {
		return fmt.Errorf("read timer: %w", err)
	}

	var errs []error
	for _, r := range reminders {
		if !r.Enabled {
			continue
		}
		var n Notification
		var due bool
		switch r.Kind {
		case KindScheduled:
			n, due = e.scheduled(r, prev, now)
		case KindIdle:
			if timerRunning {
				continue
			}
			n, due, err = e.idle(r, sched, now)
			if err != nil {
				errs = append(errs, err)
				continue
			}
		}
		if due {
			if err := e.notifier.Notify(n); err != nil {
				errs = append(errs, fmt.Errorf("notify (reminder %d): %w", r.ID, err))
			}
		}
	}
	return errors.Join(errs...)
}

func (e *Engine) scheduled(r Reminder, prev, now time.Time) (Notification, bool) {
	if !slices.Contains(r.Weekdays, isoWeekday(now)) {
		return Notification{}, false
	}
	m, err := timeparse.ParseClock(r.Time)
	if err != nil {
		return Notification{}, false
	}
	due := dayAt(now, m)
	// It must have passed since the last tick, and not be stale.
	if !due.After(prev) || due.After(now) || now.Sub(due) > maxLate {
		return Notification{}, false
	}
	return Notification{
		ID:    fmt.Sprintf("reminder-%d-%d", r.ID, now.Unix()),
		Title: "Time to log your hours",
		Body:  "Add what you've been working on.",
	}, true
}

func (e *Engine) idle(r Reminder, sched Schedule, now time.Time) (Notification, bool, error) {
	if r.IdleMinutes <= 0 {
		return Notification{}, false, nil
	}
	wait := time.Duration(r.IdleMinutes) * time.Minute

	startMin, err := timeparse.ParseClock(sched.Start)
	if err != nil {
		return Notification{}, false, err
	}
	since := dayAt(now, startMin)
	logged := false
	endMin, ok, err := e.store.LastEntryEnd(now.Format("2006-01-02"))
	if err != nil {
		return Notification{}, false, fmt.Errorf("read entries: %w", err)
	}
	if ok {
		if t := dayAt(now, endMin); t.After(since) {
			since, logged = t, true
		}
	}

	// Wait a full idle period after the last entry or the last reminder,
	// whichever is later.
	base := since
	if last, fired := e.lastIdle[r.ID]; fired && last.After(base) {
		base = last
	}
	if now.Sub(base) < wait {
		return Notification{}, false, nil
	}
	e.lastIdle[r.ID] = now

	body := "Nothing logged yet today."
	if logged {
		body = fmt.Sprintf("Your last entry ended at %s.", timeparse.FormatClock(since.Hour()*60+since.Minute()))
	}
	return Notification{
		ID:    fmt.Sprintf("reminder-%d-%d", r.ID, now.Unix()),
		Title: fmt.Sprintf("Nothing logged for %s", timeparse.FormatDuration(r.IdleMinutes)),
		Body:  body,
	}, true, nil
}
