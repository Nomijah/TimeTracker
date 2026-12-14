package service

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Nomijah/TimeTracker/internal/db"
)

func setup(t *testing.T) (*ProjectService, *EntryService) {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return NewProjectService(conn), NewEntryService(conn)
}

func mustProject(t *testing.T, ps *ProjectService, name string) Project {
	t.Helper()
	p, err := ps.Create(name, "")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func wantErr(t *testing.T, err error, substr string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), substr) {
		t.Errorf("err = %v; want it to contain %q", err, substr)
	}
}

func TestProjectLifecycle(t *testing.T) {
	ps, _ := setup(t)
	p, err := ps.Create("  Website  ", "")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Website" || p.Color != DefaultColor || p.Archived {
		t.Errorf("created %+v", p)
	}
	_, err = ps.Create("website", "")
	wantErr(t, err, "already exists") // names are unique ignoring case

	if p, err = ps.Rename(p.ID, "Site"); err != nil || p.Name != "Site" {
		t.Errorf("rename: %+v, %v", p, err)
	}
	if p, err = ps.Rename(p.ID, "SITE"); err != nil || p.Name != "SITE" {
		t.Errorf("changing only the case of own name: %+v, %v", p, err)
	}
	if p, err = ps.SetColor(p.ID, "#112233"); err != nil || p.Color != "#112233" {
		t.Errorf("color: %+v, %v", p, err)
	}
	if p, err = ps.SetArchived(p.ID, true); err != nil || !p.Archived {
		t.Errorf("archive: %+v, %v", p, err)
	}

	active, _ := ps.List(false)
	all, _ := ps.List(true)
	if len(active) != 0 || len(all) != 1 {
		t.Errorf("active=%d all=%d; want 0 and 1", len(active), len(all))
	}
}

func TestProjectValidation(t *testing.T) {
	ps, _ := setup(t)
	_, err := ps.Create("   ", "")
	wantErr(t, err, "empty")
	_, err = ps.Create(strings.Repeat("x", 81), "")
	wantErr(t, err, "at most")
	_, err = ps.Create("A", "red")
	wantErr(t, err, "not a color")
	_, err = ps.Rename(999, "Nope")
	wantErr(t, err, "not found")
	_, err = ps.SetArchived(999, true)
	wantErr(t, err, "not found")
}

func TestProjectListIsSortedIgnoringCase(t *testing.T) {
	ps, _ := setup(t)
	for _, n := range []string{"banana", "Apple", "cherry"} {
		mustProject(t, ps, n)
	}
	got, _ := ps.List(false)
	if got[0].Name != "Apple" || got[1].Name != "banana" || got[2].Name != "cherry" {
		t.Errorf("order = %v", got)
	}
}

func TestAddRangeEntryAndListDay(t *testing.T) {
	ps, es := setup(t)
	p := mustProject(t, ps, "Work")
	e, err := es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "09:00–11:30", Note: " standup "})
	if err != nil {
		t.Fatal(err)
	}
	if e.Start != "09:00" || e.End != "11:30" || e.Minutes != 150 || e.Note != "standup" || e.ProjectName != "Work" {
		t.Errorf("entry %+v", e)
	}
	// Added out of order; ListDay must sort by start.
	if _, err := es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "08:00-08:30"}); err != nil {
		t.Fatal(err)
	}
	// A different day must not show up.
	if _, err := es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-02", When: "09-10"}); err != nil {
		t.Fatal(err)
	}
	day, err := es.ListDay("2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Entries) != 2 || day.Entries[0].Start != "08:00" || day.TotalMinutes != 180 {
		t.Errorf("day %+v", day)
	}
	empty, err := es.ListDay("2026-12-31")
	if err != nil || empty.Entries == nil || len(empty.Entries) != 0 || empty.TotalMinutes != 0 {
		t.Errorf("empty day %+v, %v", empty, err)
	}
}

func TestDurationEntriesChainFromLatestEnd(t *testing.T) {
	ps, es := setup(t)
	p := mustProject(t, ps, "Work")
	in := EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "2h 30m"}
	first, err := es.Add(in)
	if err != nil {
		t.Fatal(err)
	}
	if first.Start != "09:00" || first.End != "11:30" {
		t.Errorf("first on empty day = %s–%s; want 09:00–11:30", first.Start, first.End)
	}
	in.When = "45m"
	second, err := es.Add(in)
	if err != nil {
		t.Fatal(err)
	}
	if second.Start != "11:30" || second.End != "12:15" {
		t.Errorf("second = %s–%s; want 11:30–12:15", second.Start, second.End)
	}
	// Re-saving the latest entry as a duration must not chain onto itself.
	in.When = "1h"
	upd, err := es.Update(second.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	if upd.Start != "11:30" || upd.End != "12:30" {
		t.Errorf("updated = %s–%s; want 11:30–12:30", upd.Start, upd.End)
	}
}

func TestUnitlessHoursAreDurations(t *testing.T) {
	ps, es := setup(t)
	p := mustProject(t, ps, "Work")
	add := func(when string) Entry {
		t.Helper()
		e, err := es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: when})
		if err != nil {
			t.Fatalf("Add(%q): %v", when, err)
		}
		return e
	}
	if e := add("2"); e.Start != "09:00" || e.End != "11:00" {
		t.Errorf(`"2" = %s–%s; want 09:00–11:00`, e.Start, e.End)
	}
	if e := add("1,45"); e.Start != "11:00" || e.End != "12:45" || e.Minutes != 105 {
		t.Errorf(`"1,45" = %s–%s (%d min); want 11:00–12:45 (105 min)`, e.Start, e.End, e.Minutes)
	}
	_, err := es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "1,5"})
	wantErr(t, err, "15, 30 or 45")
}

func TestDurationThatCrossesMidnightIsRejected(t *testing.T) {
	ps, es := setup(t)
	p := mustProject(t, ps, "Work")
	if _, err := es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "20:00-23:00"}); err != nil {
		t.Fatal(err)
	}
	_, err := es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "2h"})
	wantErr(t, err, "midnight")
	// Ending exactly at 24:00 is not representable either.
	_, err = es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "1h"})
	wantErr(t, err, "midnight")
}

func TestEntryValidation(t *testing.T) {
	ps, es := setup(t)
	p := mustProject(t, ps, "Work")
	good := EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "9-10"}

	bad := good
	bad.Date = "12/01/2026"
	_, err := es.Add(bad)
	wantErr(t, err, "not a date")

	bad = good
	bad.ProjectID = 999
	_, err = es.Add(bad)
	wantErr(t, err, "choose a project")

	bad = good
	bad.When = "10-9"
	_, err = es.Add(bad)
	wantErr(t, err, "after the start")

	bad = good
	bad.When = ""
	_, err = es.Add(bad)
	wantErr(t, err, "enter a time range")

	bad = good
	bad.Note = strings.Repeat("n", 501)
	_, err = es.Add(bad)
	wantErr(t, err, "at most")

	_, err = es.ListDay("nope")
	wantErr(t, err, "not a date")
}

func TestArchivedProjectRules(t *testing.T) {
	ps, es := setup(t)
	p := mustProject(t, ps, "Old")
	other := mustProject(t, ps, "Other")
	e, err := es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "9-10"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ps.SetArchived(p.ID, true); err != nil {
		t.Fatal(err)
	}
	// Old entries keep showing their (archived) project.
	day, _ := es.ListDay("2026-12-01")
	if len(day.Entries) != 1 || day.Entries[0].ProjectName != "Old" {
		t.Errorf("day %+v", day)
	}
	// New entries on it are refused...
	_, err = es.Add(EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "10-11"})
	wantErr(t, err, "archived")
	// ...but editing an existing one keeps working.
	if _, err := es.Update(e.ID, EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "9-10", Note: "x"}); err != nil {
		t.Errorf("edit on archived project: %v", err)
	}
	// Moving an entry onto an archived project is refused.
	moved, _ := es.Add(EntryInput{ProjectID: other.ID, Date: "2026-12-01", When: "11-12"})
	_, err = es.Update(moved.ID, EntryInput{ProjectID: p.ID, Date: "2026-12-01", When: "11-12"})
	wantErr(t, err, "archived")
}

func TestUpdateAndDelete(t *testing.T) {
	ps, es := setup(t)
	a := mustProject(t, ps, "A")
	b := mustProject(t, ps, "B")
	e, _ := es.Add(EntryInput{ProjectID: a.ID, Date: "2026-12-01", When: "9-10"})

	upd, err := es.Update(e.ID, EntryInput{ProjectID: b.ID, Date: "2026-12-02", When: "13:00-14:15", Note: "moved"})
	if err != nil {
		t.Fatal(err)
	}
	if upd.ProjectName != "B" || upd.Date != "2026-12-02" || upd.Minutes != 75 || upd.Note != "moved" {
		t.Errorf("updated %+v", upd)
	}
	_, err = es.Update(999, EntryInput{ProjectID: a.ID, Date: "2026-12-01", When: "9-10"})
	wantErr(t, err, "not found")

	if err := es.Delete(e.ID); err != nil {
		t.Fatal(err)
	}
	wantErr(t, es.Delete(e.ID), "not found")
	day, _ := es.ListDay("2026-12-02")
	if len(day.Entries) != 0 {
		t.Errorf("entry still listed after delete: %+v", day)
	}
}

func TestListWeek(t *testing.T) {
	ps, es := setup(t)
	a := mustProject(t, ps, "Alpha")
	b := mustProject(t, ps, "beta")
	unused := mustProject(t, ps, "Unused")
	_ = unused
	add := func(p Project, date, when string) {
		t.Helper()
		if _, err := es.Add(EntryInput{ProjectID: p.ID, Date: date, When: when}); err != nil {
			t.Fatal(err)
		}
	}
	add(a, "2026-12-07", "09:00–10:30") // Monday
	add(a, "2026-12-07", "11:00–11:30")
	add(b, "2026-12-09", "09:00–11:00")
	add(a, "2026-12-13", "10:00–11:00") // Sunday
	add(a, "2026-12-06", "10:00–12:00") // previous Sunday: outside
	add(a, "2026-12-14", "10:00–12:00") // next Monday: outside

	for _, date := range []string{"2026-12-07", "2026-12-10", "2026-12-13"} {
		w, err := es.ListWeek(date)
		if err != nil {
			t.Fatal(err)
		}
		if w.Start != "2026-12-07" || w.End != "2026-12-13" || len(w.Days) != 7 {
			t.Fatalf("%s: week = %s..%s, %d days", date, w.Start, w.End, len(w.Days))
		}
		if len(w.Projects) != 2 || w.Projects[0].ProjectName != "Alpha" || w.Projects[1].ProjectName != "beta" {
			t.Fatalf("%s: projects = %+v", date, w.Projects)
		}
		if got := w.Projects[0].Minutes; got[0] != 120 || got[6] != 60 || w.Projects[0].TotalMinutes != 180 {
			t.Errorf("%s: alpha = %v (%d)", date, got, w.Projects[0].TotalMinutes)
		}
		if w.Projects[1].Minutes[2] != 120 || w.DayTotals[0] != 120 || w.DayTotals[2] != 120 || w.TotalMinutes != 300 {
			t.Errorf("%s: beta/totals = %v %v %d", date, w.Projects[1].Minutes, w.DayTotals, w.TotalMinutes)
		}
	}

	empty, err := es.ListWeek("2026-01-01")
	if err != nil || len(empty.Projects) != 0 || empty.TotalMinutes != 0 || empty.Start != "2025-12-29" {
		t.Errorf("empty week: %+v, %v", empty, err)
	}
	_, err = es.ListWeek("nope")
	wantErr(t, err, "not a date")
}
