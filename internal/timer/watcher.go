package timer

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Nomijah/TimeTracker/internal/reminder"
	"github.com/Nomijah/TimeTracker/internal/timeparse"
)

// Notice is a notification about the timer. Prompt means it asks the user
// whether to keep the timer running (with Keep / Stop buttons where the
// system supports them).
type Notice struct {
	ID     string
	Title  string
	Body   string
	Prompt bool
}

// Notifier shows a Notice.
type Notifier interface {
	NotifyTimer(Notice) error
}

// Watcher looks after the timer so a forgotten one doesn't linger:
//   - Two hours after the end of the work day it stops a running timer,
//     saving the time up to exactly then (even if the computer was asleep or
//     the app wasn't running at that moment), and says so. A timer started
//     after that moment has no such limit.
//   - When a running timer has gone past midnight it asks whether to keep it
//     running. Not answering means it keeps running, and it asks again after
//     the next midnight.
//   - A paused timer ends by itself at the same moment a running one would
//     (or at midnight, if it was started after that moment), saving the
//     stretches it had recorded. It isn't counting time, so it is never asked
//     whether to keep running.
type Watcher struct {
	manager  *Manager
	schedule func() (reminder.Schedule, error)
	notifier Notifier
	clock    reminder.Clock

	askedFor string // the date whose midnight we last asked about
}

// NewWatcher returns a Watcher. schedule gives the current work hours.
func NewWatcher(m *Manager, schedule func() (reminder.Schedule, error), n Notifier, clock reminder.Clock) *Watcher {
	return &Watcher{manager: m, schedule: schedule, notifier: n, clock: clock}
}

// Run ticks immediately and then every interval until ctx is cancelled.
func (w *Watcher) Run(ctx context.Context, interval time.Duration) {
	w.tickAndLog()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.tickAndLog()
		}
	}
}

func (w *Watcher) tickAndLog() {
	if err := w.Tick(); err != nil {
		log.Printf("timer: %v", err)
	}
}

// Tick checks the running timer once.
func (w *Watcher) Tick() error {
	cur, err := w.manager.Current()
	if err != nil || cur == nil {
		return err
	}
	now := w.clock.Now()
	started, err := parseStarted(cur.StartedAt, now.Location())
	if err != nil {
		return err
	}
	sched, err := w.schedule()
	if err != nil {
		return fmt.Errorf("read working hours: %w", err)
	}

	cutoff, hasCutoff, err := Cutoff(started, sched.End)
	if err != nil {
		return err
	}
	if cur.Paused {
		due := midnight(now).After(started) // no cutoff: it ends at midnight
		if hasCutoff {
			due = !now.Before(cutoff)
		}
		if due {
			return w.end(cur, now, "Your paused timer ended")
		}
		return nil
	}
	if hasCutoff && !now.Before(cutoff) {
		return w.end(cur, cutoff, "Your timer stopped automatically")
	}

	today := now.Format(dateLayout)
	if cur.NeedsAnswer && w.askedFor != today {
		w.askedFor = today
		return w.notifier.NotifyTimer(Notice{
			ID:     "timer-midnight-" + today,
			Title:  "Your timer is still running",
			Body:   fmt.Sprintf("%s has been running since %s. Keep it running?", cur.ProjectName, humanStart(started, now)),
			Prompt: true,
		})
	}
	return nil
}

// end stops the timer as of endAt and says what was saved.
func (w *Watcher) end(cur *Running, endAt time.Time, title string) error {
	res, err := w.manager.StopAt(endAt)
	if err != nil {
		return err
	}
	return w.notifier.NotifyTimer(Notice{
		ID:    fmt.Sprintf("timer-ended-%d", endAt.Unix()),
		Title: title,
		Body:  savedSummary(cur.ProjectName, res),
	})
}

// savedSummary says what stopping the timer saved: "Work, 09:00–10:00, 10:30–19:00 (9h 30m) was saved."
func savedSummary(project string, res StopResult) string {
	if res.Discarded {
		return "Less than a minute had been recorded, so nothing was saved."
	}
	total := 0
	spans := make([]string, 0, len(res.Saved))
	for _, s := range res.Saved {
		total += s.Minutes
		spans = append(spans, s.Start+"–"+s.End)
	}
	list := strings.Join(spans, ", ")
	if len(spans) > 3 {
		list = fmt.Sprintf("%d entries", len(spans))
	}
	return fmt.Sprintf("%s, %s (%s) was saved.", project, list, timeparse.FormatDuration(total))
}

// humanStart says when a timer started: "22:10", or "yesterday 22:10" and so on.
func humanStart(started, now time.Time) string {
	clock := started.Format("15:04")
	switch days := int(midnight(now).Sub(midnight(started)).Round(24*time.Hour) / (24 * time.Hour)); {
	case days <= 0:
		return clock
	case days == 1:
		return "yesterday " + clock
	default:
		return started.Format("Mon 2 Jan") + " " + clock
	}
}
