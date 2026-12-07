package reminder

import (
	"database/sql"
	"errors"
	"fmt"
)

// Settings keys for the working schedule.
const (
	keyWorkStart = "work_start"
	keyWorkEnd   = "work_end"
	keyWorkDays  = "work_days"
)

// SQLStore reads reminders, the working schedule and entries from the database.
type SQLStore struct {
	DB *sql.DB
}

// Reminders returns all reminders in creation order.
func (s SQLStore) Reminders() ([]Reminder, error) {
	rows, err := s.DB.Query("SELECT id, kind, time, weekdays, idle_minutes, enabled FROM reminders ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Reminder{}
	for rows.Next() {
		r, err := scanReminder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Reminder returns one reminder, or sql.ErrNoRows.
func (s SQLStore) Reminder(id int64) (Reminder, error) {
	return scanReminder(s.DB.QueryRow(
		"SELECT id, kind, time, weekdays, idle_minutes, enabled FROM reminders WHERE id = ?", id))
}

type scanner interface{ Scan(dest ...any) error }

func scanReminder(r scanner) (Reminder, error) {
	var (
		rem      Reminder
		kind     string
		at, days sql.NullString
		idle     sql.NullInt64
	)
	if err := r.Scan(&rem.ID, &kind, &at, &days, &idle, &rem.Enabled); err != nil {
		return Reminder{}, err
	}
	rem.Kind = Kind(kind)
	rem.Time = at.String
	rem.IdleMinutes = int(idle.Int64)
	wd, err := ParseWeekdays(days.String)
	if err != nil {
		return Reminder{}, fmt.Errorf("reminder %d: %w", rem.ID, err)
	}
	rem.Weekdays = wd
	if rem.Weekdays == nil {
		rem.Weekdays = []int{}
	}
	return rem, nil
}

// Schedule returns the saved working schedule, or the default.
func (s SQLStore) Schedule() (Schedule, error) { return LoadSchedule(s.DB) }

// LastEntryEnd returns the latest end time of any entry on date.
func (s SQLStore) LastEntryEnd(date string) (int, bool, error) {
	var latest sql.NullString
	err := s.DB.QueryRow("SELECT MAX(end_at) FROM entries WHERE substr(start_at, 1, 10) = ?", date).Scan(&latest)
	if err != nil || !latest.Valid {
		return 0, false, err
	}
	var h, m int
	if _, err := fmt.Sscanf(latest.String[11:], "%d:%d", &h, &m); err != nil {
		return 0, false, fmt.Errorf("corrupt stored time %q: %w", latest.String, err)
	}
	return h*60 + m, true, nil
}

// TimerRunning reports whether a timer is running.
func (s SQLStore) TimerRunning() (bool, error) {
	var n int
	if err := s.DB.QueryRow("SELECT COUNT(*) FROM timer").Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// LoadSchedule reads the working schedule from the settings table. Missing
// values fall back to the defaults, so a fresh database works.
func LoadSchedule(db *sql.DB) (Schedule, error) {
	s := DefaultSchedule()
	if v, ok, err := getSetting(db, keyWorkStart); err != nil {
		return Schedule{}, err
	} else if ok {
		s.Start = v
	}
	if v, ok, err := getSetting(db, keyWorkEnd); err != nil {
		return Schedule{}, err
	} else if ok {
		s.End = v
	}
	if v, ok, err := getSetting(db, keyWorkDays); err != nil {
		return Schedule{}, err
	} else if ok {
		days, err := ParseWeekdays(v)
		if err != nil {
			return Schedule{}, err
		}
		s.Days = days
	}
	return s, nil
}

// SaveSchedule validates and saves the working schedule, returning it in
// canonical form.
func SaveSchedule(db *sql.DB, s Schedule) (Schedule, error) {
	s, err := s.Normalize()
	if err != nil {
		return Schedule{}, err
	}
	tx, err := db.Begin()
	if err != nil {
		return Schedule{}, err
	}
	defer func() { _ = tx.Rollback() }()
	for k, v := range map[string]string{
		keyWorkStart: s.Start,
		keyWorkEnd:   s.End,
		keyWorkDays:  FormatWeekdays(s.Days),
	} {
		if _, err := tx.Exec(
			"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value", k, v); err != nil {
			return Schedule{}, err
		}
	}
	return s, tx.Commit()
}

func getSetting(db *sql.DB, key string) (string, bool, error) {
	var v string
	err := db.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return v, err == nil, err
}
