package timer

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Nomijah/TimeTracker/internal/reminder"
	"github.com/Nomijah/TimeTracker/internal/timeparse"
)

const (
	startedLayout = "2006-01-02T15:04:05"
	maxNoteLen    = 500
)

// Running is the timer that exists: running, or paused.
//
// A timer is a series of stretches of work. Pausing ends the current stretch
// and resuming begins a new one. The finished stretches are held until the
// timer stops, and then each becomes its own entry.
type Running struct {
	ProjectID    int64  `json:"projectId"`
	ProjectName  string `json:"projectName"`
	ProjectColor string `json:"projectColor"`
	Note         string `json:"note"`
	// StartedAt is when the timer was first started: local time with seconds,
	// "2026-12-01T09:00:12".
	StartedAt string `json:"startedAt"`
	// Paused is true while the timer is paused; then RunStartedAt is empty.
	Paused bool `json:"paused"`
	// RunStartedAt is when the stretch being timed now began.
	RunStartedAt string `json:"runStartedAt"`
	// WorkedSeconds is the time in the stretches that are already finished.
	// The time worked is this, plus the running stretch if there is one.
	WorkedSeconds int `json:"workedSeconds"`
	// NeedsAnswer is true when the running stretch has gone past midnight and
	// the user hasn't yet said to keep it running through that midnight. A
	// paused timer is not counting time, so it never needs an answer.
	NeedsAnswer bool `json:"needsAnswer"`
}

// Saved is an entry made from a stopped timer.
type Saved struct {
	ID      int64  `json:"id"`
	Date    string `json:"date"`
	Start   string `json:"start"` // "HH:MM"
	End     string `json:"end"`
	Minutes int    `json:"minutes"`
}

// StopResult says what stopping a timer made. A timer with under a minute of
// work in each stretch is Discarded: it saves nothing.
type StopResult struct {
	Saved     []Saved `json:"saved"`
	Discarded bool    `json:"discarded"`
}

// stretch is a finished or running period of work.
type stretch struct{ start, end time.Time }

// Manager keeps the timer in the database and turns it into entries.
type Manager struct {
	db      *sql.DB
	clock   reminder.Clock
	changed func()
}

// NewManager returns a Manager. changed (may be nil) is called after every
// change, so the window can follow what the timer does by itself.
func NewManager(db *sql.DB, clock reminder.Clock, changed func()) *Manager {
	return &Manager{db: db, clock: clock, changed: changed}
}

func (m *Manager) notify() {
	if m.changed != nil {
		m.changed()
	}
}

// queryer is what a *sql.DB and a *sql.Tx have in common.
type queryer interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// Current returns the timer, or nil if there isn't one.
func (m *Manager) Current() (*Running, error) {
	var (
		r       Running
		kept    string
		runFrom sql.NullString
	)
	err := m.db.QueryRow(`
		SELECT t.project_id, p.name, p.color, t.started_at, t.run_started_at, COALESCE(t.note, ''), COALESCE(t.kept_through, '')
		FROM timer t JOIN projects p ON p.id = t.project_id`).
		Scan(&r.ProjectID, &r.ProjectName, &r.ProjectColor, &r.StartedAt, &runFrom, &r.Note, &kept)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.Paused = !runFrom.Valid
	r.RunStartedAt = runFrom.String

	now := m.clock.Now()
	segs, err := loadSegments(m.db, now.Location())
	if err != nil {
		return nil, err
	}
	for _, s := range segs {
		r.WorkedSeconds += int(s.end.Sub(s.start) / time.Second)
	}
	// Dates are "YYYY-MM-DD", so comparing them as text compares them as dates.
	today := now.Format(dateLayout)
	r.NeedsAnswer = !r.Paused && len(r.RunStartedAt) >= 10 && r.RunStartedAt[:10] < today && kept < today
	return &r, nil
}

// Start starts a timer on a project, now.
func (m *Manager) Start(projectID int64, note string) (Running, error) {
	return m.StartFrom(projectID, note, "")
}

// StartFrom starts a timer as if it had been started at an earlier time today.
// clock is the time the user typed: "9", "9:30" or "09:30". Empty means now.
//
// The time can't be in the future, and it can't be so early that the timer
// would already be past the moment it stops by itself (two hours after the
// end of the work day): it would be stopped a minute later, and the user
// most likely wants an entry for that time instead.
func (m *Manager) StartFrom(projectID int64, note, clock string) (Running, error) {
	now := m.clock.Now()
	start := now
	if strings.TrimSpace(clock) != "" {
		var err error
		if start, err = m.startTime(now, clock); err != nil {
			return Running{}, err
		}
	}
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > maxNoteLen {
		return Running{}, fmt.Errorf("note can be at most %d characters", maxNoteLen)
	}
	if cur, err := m.Current(); err != nil {
		return Running{}, err
	} else if cur != nil {
		return Running{}, fmt.Errorf("a timer is already running on %s; stop it first", cur.ProjectName)
	}
	var archived bool
	err := m.db.QueryRow("SELECT archived FROM projects WHERE id = ?", projectID).Scan(&archived)
	if errors.Is(err, sql.ErrNoRows) {
		return Running{}, errors.New("choose a project")
	}
	if err != nil {
		return Running{}, err
	}
	if archived {
		return Running{}, errors.New("that project is archived; restore it to log time on it")
	}
	began := start.Format(startedLayout)
	_, err = m.db.Exec("INSERT INTO timer (id, project_id, started_at, run_started_at, note) VALUES (1, ?, ?, ?, ?)",
		projectID, began, began, nullIfEmpty(note))
	if err != nil {
		return Running{}, err
	}
	cur, err := m.Current()
	if err != nil || cur == nil {
		return Running{}, fmt.Errorf("start timer: %w", err)
	}
	m.notify()
	return *cur, nil
}

// startTime turns what the user typed into a start time today, or says why it can't be one.
func (m *Manager) startTime(now time.Time, clock string) (time.Time, error) {
	mins, err := timeparse.ParseClock(clock)
	if err != nil {
		return time.Time{}, fmt.Errorf("to start from an earlier time, enter the time you started, like 9 or 09:30 (not %q)", strings.TrimSpace(clock))
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), mins/60, mins%60, 0, 0, now.Location())
	if start.After(now) {
		return time.Time{}, fmt.Errorf("%s hasn't happened yet (it is %s); a timer can only start from a time that has passed",
			timeparse.FormatClock(mins), now.Format("15:04"))
	}
	sched, err := reminder.LoadSchedule(m.db)
	if err != nil {
		return time.Time{}, fmt.Errorf("read working hours: %w", err)
	}
	cutoff, has, err := Cutoff(start, sched.End)
	if err != nil {
		return time.Time{}, err
	}
	if has && !now.Before(cutoff) {
		return time.Time{}, fmt.Errorf("a timer started at %s would already have stopped at %s (two hours after your work day ends); add an entry instead",
			timeparse.FormatClock(mins), cutoff.Format("15:04"))
	}
	return start, nil
}

// Pause ends the stretch being timed. The time so far is kept, and counts
// when the timer stops.
func (m *Manager) Pause() (Running, error) {
	tx, err := m.db.Begin()
	if err != nil {
		return Running{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var runFrom sql.NullString
	err = tx.QueryRow("SELECT run_started_at FROM timer").Scan(&runFrom)
	if errors.Is(err, sql.ErrNoRows) {
		return Running{}, errors.New("no timer is running")
	}
	if err != nil {
		return Running{}, err
	}
	if !runFrom.Valid {
		return Running{}, errors.New("the timer is already paused")
	}
	now := m.clock.Now()
	from, err := parseStarted(runFrom.String, now.Location())
	if err != nil {
		return Running{}, err
	}
	if now.After(from) { // a stretch of no time at all isn't worth keeping
		if _, err := tx.Exec("INSERT INTO timer_segment (start_at, end_at) VALUES (?, ?)",
			runFrom.String, now.Format(startedLayout)); err != nil {
			return Running{}, err
		}
	}
	if _, err := tx.Exec("UPDATE timer SET run_started_at = NULL"); err != nil {
		return Running{}, err
	}
	if err := tx.Commit(); err != nil {
		return Running{}, err
	}
	return m.currentAfterChange()
}

// Resume starts a new stretch on a paused timer.
func (m *Manager) Resume() (Running, error) {
	res, err := m.db.Exec("UPDATE timer SET run_started_at = ? WHERE run_started_at IS NULL",
		m.clock.Now().Format(startedLayout))
	if err != nil {
		return Running{}, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return Running{}, err
	} else if n == 0 {
		if cur, err := m.Current(); err != nil {
			return Running{}, err
		} else if cur == nil {
			return Running{}, errors.New("no timer is running")
		}
		return Running{}, errors.New("the timer is already running")
	}
	return m.currentAfterChange()
}

func (m *Manager) currentAfterChange() (Running, error) {
	cur, err := m.Current()
	if err != nil || cur == nil {
		return Running{}, fmt.Errorf("read timer: %w", err)
	}
	m.notify()
	return *cur, nil
}

// Stop stops the timer now and saves what it measured as entries.
func (m *Manager) Stop() (StopResult, error) {
	return m.StopAt(m.clock.Now())
}

// StopAtMidnight stops a timer that ran past midnight as of the most recent
// midnight: the time since then is not counted. It is what "don't keep
// running" means, however late the user answers.
func (m *Manager) StopAtMidnight() (StopResult, error) {
	now := m.clock.Now()
	cur, err := m.Current()
	if err != nil {
		return StopResult{}, err
	}
	if cur == nil {
		return StopResult{}, errors.New("no timer is running")
	}
	if cur.Paused {
		return StopResult{}, errors.New("the timer is paused, so it isn't running past midnight")
	}
	runFrom, err := parseStarted(cur.RunStartedAt, now.Location())
	if err != nil {
		return StopResult{}, err
	}
	mid := midnight(now)
	if !mid.After(runFrom) {
		return StopResult{}, errors.New("the timer hasn't run past midnight")
	}
	return m.StopAt(mid)
}

// StopAt stops the timer as if it had stopped at end (used when it stops by
// itself, at a time that has already passed) and saves one entry per day each
// of its stretches covers. A paused timer has no stretch running, so end
// doesn't matter to it.
func (m *Manager) StopAt(end time.Time) (StopResult, error) {
	tx, err := m.db.Begin()
	if err != nil {
		return StopResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		projectID int64
		runFrom   sql.NullString
		note      sql.NullString
	)
	err = tx.QueryRow("SELECT project_id, run_started_at, note FROM timer").Scan(&projectID, &runFrom, &note)
	if errors.Is(err, sql.ErrNoRows) {
		return StopResult{}, errors.New("no timer is running")
	}
	if err != nil {
		return StopResult{}, err
	}
	stretches, err := loadSegments(tx, end.Location())
	if err != nil {
		return StopResult{}, err
	}
	if runFrom.Valid { // the stretch still running ends now
		from, err := parseStarted(runFrom.String, end.Location())
		if err != nil {
			return StopResult{}, err
		}
		stretches = append(stretches, stretch{start: from, end: end})
	}

	result := StopResult{Saved: []Saved{}}
	for _, st := range stretches {
		for _, sp := range Spans(st.start, st.end) {
			start, stop := timeparse.FormatClock(sp.StartMin), timeparse.FormatClock(sp.EndMin)
			res, err := tx.Exec("INSERT INTO entries (project_id, start_at, end_at, note) VALUES (?, ?, ?, ?)",
				projectID, sp.Date+"T"+start, sp.Date+"T"+stop, note)
			if err != nil {
				return StopResult{}, err
			}
			id, err := res.LastInsertId()
			if err != nil {
				return StopResult{}, err
			}
			result.Saved = append(result.Saved, Saved{ID: id, Date: sp.Date, Start: start, End: stop, Minutes: sp.EndMin - sp.StartMin})
		}
	}
	result.Discarded = len(result.Saved) == 0

	if err := clearTimer(tx); err != nil {
		return StopResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return StopResult{}, err
	}
	m.notify()
	return result, nil
}

// KeepRunning answers "keep running?" with yes for the midnight that has just
// passed. It asks again at the next one.
func (m *Manager) KeepRunning() error {
	res, err := m.db.Exec("UPDATE timer SET kept_through = ? WHERE run_started_at IS NOT NULL",
		m.clock.Now().Format(dateLayout))
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		if cur, err := m.Current(); err != nil {
			return err
		} else if cur != nil {
			return errors.New("the timer is paused, so there is nothing to keep running")
		}
		return errors.New("no timer is running")
	}
	m.notify()
	return nil
}

// Discard throws the timer away without saving anything, including the
// stretches it has already finished.
func (m *Manager) Discard() error {
	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.Exec("DELETE FROM timer")
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return errors.New("no timer is running")
	}
	if _, err := tx.Exec("DELETE FROM timer_segment"); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	m.notify()
	return nil
}

func clearTimer(tx *sql.Tx) error {
	if _, err := tx.Exec("DELETE FROM timer"); err != nil {
		return err
	}
	_, err := tx.Exec("DELETE FROM timer_segment")
	return err
}

// loadSegments returns the finished stretches in the order they happened.
func loadSegments(q queryer, loc *time.Location) ([]stretch, error) {
	rows, err := q.Query("SELECT start_at, end_at FROM timer_segment ORDER BY start_at, id")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []stretch
	for rows.Next() {
		var s, e string
		if err := rows.Scan(&s, &e); err != nil {
			return nil, err
		}
		start, err := parseStarted(s, loc)
		if err != nil {
			return nil, err
		}
		end, err := parseStarted(e, loc)
		if err != nil {
			return nil, err
		}
		out = append(out, stretch{start: start, end: end})
	}
	return out, rows.Err()
}

func parseStarted(s string, loc *time.Location) (time.Time, error) {
	t, err := time.ParseInLocation(startedLayout, s, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("corrupt stored timer time %q: %w", s, err)
	}
	return t, nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
