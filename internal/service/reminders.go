package service

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Nomijah/TimeTracker/internal/reminder"
	"github.com/Nomijah/TimeTracker/internal/timeparse"
)

// Idle reminders can't be shorter than this: anything less is just nagging.
const minIdleMinutes = 15

// ReminderInput is what the reminder form sends. For a scheduled reminder
// Time and Weekdays are used; for an idle one, IdleMinutes.
type ReminderInput struct {
	Kind        reminder.Kind `json:"kind"`
	Time        string        `json:"time"`
	Weekdays    []int         `json:"weekdays"`
	IdleMinutes int           `json:"idleMinutes"`
}

// ReminderService manages reminders. The reminder engine reads them fresh on
// every tick, so changes apply within a minute.
type ReminderService struct {
	db    *sql.DB
	store reminder.SQLStore
}

// NewReminderService returns a ReminderService backed by db.
func NewReminderService(db *sql.DB) *ReminderService {
	return &ReminderService{db: db, store: reminder.SQLStore{DB: db}}
}

// List returns all reminders in creation order.
func (s *ReminderService) List() ([]reminder.Reminder, error) {
	return s.store.Reminders()
}

// Add creates an enabled reminder.
func (s *ReminderService) Add(in ReminderInput) (reminder.Reminder, error) {
	c, err := cleanReminder(in)
	if err != nil {
		return reminder.Reminder{}, err
	}
	res, err := s.db.Exec(
		"INSERT INTO reminders (kind, time, weekdays, idle_minutes, enabled) VALUES (?, ?, ?, ?, 1)",
		string(c.Kind), c.time, c.weekdays, c.idle)
	if err != nil {
		return reminder.Reminder{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return reminder.Reminder{}, err
	}
	return s.get(id)
}

// Update replaces a reminder's settings. Whether it is enabled is unchanged.
func (s *ReminderService) Update(id int64, in ReminderInput) (reminder.Reminder, error) {
	c, err := cleanReminder(in)
	if err != nil {
		return reminder.Reminder{}, err
	}
	res, err := s.db.Exec(
		"UPDATE reminders SET kind = ?, time = ?, weekdays = ?, idle_minutes = ? WHERE id = ?",
		string(c.Kind), c.time, c.weekdays, c.idle, id)
	if err != nil {
		return reminder.Reminder{}, err
	}
	return s.afterWrite(res, id)
}

// SetEnabled turns a reminder on or off.
func (s *ReminderService) SetEnabled(id int64, enabled bool) (reminder.Reminder, error) {
	res, err := s.db.Exec("UPDATE reminders SET enabled = ? WHERE id = ?", enabled, id)
	if err != nil {
		return reminder.Reminder{}, err
	}
	return s.afterWrite(res, id)
}

// Delete removes a reminder.
func (s *ReminderService) Delete(id int64) error {
	res, err := s.db.Exec("DELETE FROM reminders WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return errNotFound("reminder")
	}
	return nil
}

func (s *ReminderService) afterWrite(res sql.Result, id int64) (reminder.Reminder, error) {
	if n, err := res.RowsAffected(); err != nil {
		return reminder.Reminder{}, err
	} else if n == 0 {
		return reminder.Reminder{}, errNotFound("reminder")
	}
	return s.get(id)
}

func (s *ReminderService) get(id int64) (reminder.Reminder, error) {
	r, err := s.store.Reminder(id)
	if errors.Is(err, sql.ErrNoRows) {
		return reminder.Reminder{}, errNotFound("reminder")
	}
	return r, err
}

// cleaned is a validated input in the form stored in the database. Fields
// that don't apply to the kind are NULL.
type cleaned struct {
	Kind     reminder.Kind
	time     sql.NullString
	weekdays sql.NullString
	idle     sql.NullInt64
}

func cleanReminder(in ReminderInput) (cleaned, error) {
	switch in.Kind {
	case reminder.KindScheduled:
		m, err := timeparse.ParseClock(in.Time)
		if err != nil {
			return cleaned{}, err
		}
		days, err := reminder.NormalizeWeekdays(in.Weekdays)
		if err != nil {
			return cleaned{}, err
		}
		return cleaned{
			Kind:     in.Kind,
			time:     sql.NullString{String: timeparse.FormatClock(m), Valid: true},
			weekdays: sql.NullString{String: reminder.FormatWeekdays(days), Valid: true},
		}, nil
	case reminder.KindIdle:
		if in.IdleMinutes < minIdleMinutes || in.IdleMinutes >= timeparse.MinutesPerDay {
			return cleaned{}, fmt.Errorf("the idle time must be between %s and 23h 59m",
				timeparse.FormatDuration(minIdleMinutes))
		}
		return cleaned{Kind: in.Kind, idle: sql.NullInt64{Int64: int64(in.IdleMinutes), Valid: true}}, nil
	default:
		return cleaned{}, fmt.Errorf("unknown reminder type %q", in.Kind)
	}
}
