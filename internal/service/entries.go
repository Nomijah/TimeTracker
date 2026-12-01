package service

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Nomijah/TimeTracker/internal/timeparse"
)

const (
	dateLayout   = "2006-01-02"
	isoLayout    = "2006-01-02T15:04"
	maxNoteLen   = 500
	defaultStart = 9 * 60 // first slot of an empty day, when only a duration is given
)

// Entry is one logged time slot. Start and End are "HH:MM" on Date; Minutes
// is computed from them and never stored.
type Entry struct {
	ID           int64  `json:"id"`
	ProjectID    int64  `json:"projectId"`
	ProjectName  string `json:"projectName"`
	ProjectColor string `json:"projectColor"`
	Date         string `json:"date"`
	Start        string `json:"start"`
	End          string `json:"end"`
	Minutes      int    `json:"minutes"`
	Note         string `json:"note"`
}

// Day is one day's entries in start order, with the day's total.
type Day struct {
	Date         string  `json:"date"`
	Entries      []Entry `json:"entries"`
	TotalMinutes int     `json:"totalMinutes"`
}

// EntryInput is what the entry form sends. When is either a clock range
// ("09:00–11:30") or a duration ("2h 30m"). A duration starts where the
// day's latest entry ends, or at 09:00 on an empty day.
type EntryInput struct {
	ProjectID int64  `json:"projectId"`
	Date      string `json:"date"`
	When      string `json:"when"`
	Note      string `json:"note"`
}

// EntryService manages time entries.
type EntryService struct {
	db *sql.DB
}

// NewEntryService returns an EntryService backed by db.
func NewEntryService(db *sql.DB) *EntryService {
	return &EntryService{db: db}
}

const entrySelect = `
SELECT e.id, e.project_id, p.name, p.color, e.start_at, e.end_at, COALESCE(e.note, '')
FROM entries e JOIN projects p ON p.id = e.project_id`

// ListDay returns the entries on date ("YYYY-MM-DD") ordered by start time.
func (s *EntryService) ListDay(date string) (Day, error) {
	if err := checkDate(date); err != nil {
		return Day{}, err
	}
	rows, err := s.db.Query(entrySelect+" WHERE substr(e.start_at, 1, 10) = ? ORDER BY e.start_at, e.id", date)
	if err != nil {
		return Day{}, err
	}
	defer func() { _ = rows.Close() }()
	day := Day{Date: date, Entries: []Entry{}}
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return Day{}, err
		}
		day.Entries = append(day.Entries, e)
		day.TotalMinutes += e.Minutes
	}
	return day, rows.Err()
}

// Add logs a new entry.
func (s *EntryService) Add(in EntryInput) (Entry, error) {
	start, end, note, err := s.resolve(in, 0)
	if err != nil {
		return Entry{}, err
	}
	res, err := s.db.Exec("INSERT INTO entries (project_id, start_at, end_at, note) VALUES (?, ?, ?, ?)",
		in.ProjectID, in.Date+"T"+timeparse.FormatClock(start), in.Date+"T"+timeparse.FormatClock(end), note)
	if err != nil {
		return Entry{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Entry{}, err
	}
	return s.get(id)
}

// Update replaces an existing entry's project, date, times and note.
func (s *EntryService) Update(id int64, in EntryInput) (Entry, error) {
	start, end, note, err := s.resolve(in, id)
	if err != nil {
		return Entry{}, err
	}
	res, err := s.db.Exec("UPDATE entries SET project_id = ?, start_at = ?, end_at = ?, note = ? WHERE id = ?",
		in.ProjectID, in.Date+"T"+timeparse.FormatClock(start), in.Date+"T"+timeparse.FormatClock(end), note, id)
	if err != nil {
		return Entry{}, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return Entry{}, err
	} else if n == 0 {
		return Entry{}, errNotFound("entry")
	}
	return s.get(id)
}

// Delete removes an entry.
func (s *EntryService) Delete(id int64) error {
	res, err := s.db.Exec("DELETE FROM entries WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return errNotFound("entry")
	}
	return nil
}

// resolve validates in and returns the slot as minutes since midnight.
// editing is the id of the entry being updated (0 when adding): it is
// ignored when finding where a duration-only entry should start, and it may
// keep its project even if that project has since been archived.
func (s *EntryService) resolve(in EntryInput, editing int64) (start, end int, note string, err error) {
	if err = checkDate(in.Date); err != nil {
		return
	}
	if err = s.checkProject(in.ProjectID, editing); err != nil {
		return
	}
	note = strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(note) > maxNoteLen {
		err = fmt.Errorf("note can be at most %d characters", maxNoteLen)
		return
	}
	w, err := timeparse.Parse(in.When)
	if err != nil {
		return
	}
	if w.Kind == timeparse.KindRange {
		return w.Start, w.End, note, nil
	}
	start, err = s.nextStart(in.Date, editing)
	if err != nil {
		return
	}
	end = start + w.Minutes
	if end >= timeparse.MinutesPerDay {
		err = fmt.Errorf("%s from %s doesn't fit before midnight; enter a time range instead",
			timeparse.FormatDuration(w.Minutes), timeparse.FormatClock(start))
		return
	}
	return start, end, note, nil
}

// nextStart is where the day's latest entry (other than skipID) ends, or
// 09:00 when the day has no other entries.
func (s *EntryService) nextStart(date string, skipID int64) (int, error) {
	var latest sql.NullString
	err := s.db.QueryRow(
		"SELECT MAX(end_at) FROM entries WHERE substr(start_at, 1, 10) = ? AND id <> ?", date, skipID).
		Scan(&latest)
	if err != nil {
		return 0, err
	}
	if !latest.Valid {
		return defaultStart, nil
	}
	return clockOf(latest.String)
}

func (s *EntryService) checkProject(id, editing int64) error {
	var archived bool
	err := s.db.QueryRow("SELECT archived FROM projects WHERE id = ?", id).Scan(&archived)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("choose a project")
	}
	if err != nil {
		return err
	}
	if !archived {
		return nil
	}
	if editing != 0 {
		var current int64
		if err := s.db.QueryRow("SELECT project_id FROM entries WHERE id = ?", editing).Scan(&current); err == nil && current == id {
			return nil
		}
	}
	return errors.New("that project is archived; restore it to log time on it")
}

func (s *EntryService) get(id int64) (Entry, error) {
	e, err := scanEntry(s.db.QueryRow(entrySelect+" WHERE e.id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Entry{}, errNotFound("entry")
	}
	return e, err
}

type scanner interface{ Scan(dest ...any) error }

func scanEntry(r scanner) (Entry, error) {
	var e Entry
	var startAt, endAt string
	if err := r.Scan(&e.ID, &e.ProjectID, &e.ProjectName, &e.ProjectColor, &startAt, &endAt, &e.Note); err != nil {
		return Entry{}, err
	}
	startMin, err := clockOf(startAt)
	if err != nil {
		return Entry{}, err
	}
	endMin, err := clockOf(endAt)
	if err != nil {
		return Entry{}, err
	}
	e.Date = startAt[:10]
	e.Start = timeparse.FormatClock(startMin)
	e.End = timeparse.FormatClock(endMin)
	e.Minutes = endMin - startMin
	return e, nil
}

// clockOf returns minutes since midnight of a stored "YYYY-MM-DDTHH:MM".
func clockOf(iso string) (int, error) {
	t, err := time.Parse(isoLayout, iso)
	if err != nil {
		return 0, fmt.Errorf("corrupt stored time %q: %w", iso, err)
	}
	return t.Hour()*60 + t.Minute(), nil
}

func checkDate(date string) error {
	if _, err := time.Parse(dateLayout, date); err != nil {
		return fmt.Errorf("%q is not a date like 2026-12-01", date)
	}
	return nil
}
