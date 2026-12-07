package service

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Nomijah/TimeTracker/internal/db"
	"github.com/Nomijah/TimeTracker/internal/reminder"
)

func newReminders(t *testing.T) (*ReminderService, *SettingsService) {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return NewReminderService(conn), NewSettingsService(conn)
}

func TestReminderLifecycle(t *testing.T) {
	rs, _ := newReminders(t)
	a, err := rs.Add(ReminderInput{Kind: reminder.KindScheduled, Time: "9:05", Weekdays: []int{5, 1, 1}})
	if err != nil {
		t.Fatal(err)
	}
	if a.Time != "09:05" || !reflect.DeepEqual(a.Weekdays, []int{1, 5}) || !a.Enabled || a.Kind != reminder.KindScheduled {
		t.Errorf("added %+v", a)
	}
	b, err := rs.Add(ReminderInput{Kind: reminder.KindIdle, IdleMinutes: 120})
	if err != nil {
		t.Fatal(err)
	}
	if b.IdleMinutes != 120 || b.Time != "" || len(b.Weekdays) != 0 || !b.Enabled {
		t.Errorf("added %+v", b)
	}

	off, err := rs.SetEnabled(a.ID, false)
	if err != nil || off.Enabled {
		t.Errorf("disable: %+v, %v", off, err)
	}

	// Editing keeps the on/off state, and switching kind clears the old fields.
	upd, err := rs.Update(a.ID, ReminderInput{Kind: reminder.KindIdle, IdleMinutes: 45})
	if err != nil {
		t.Fatal(err)
	}
	if upd.Kind != reminder.KindIdle || upd.IdleMinutes != 45 || upd.Time != "" || len(upd.Weekdays) != 0 || upd.Enabled {
		t.Errorf("updated %+v", upd)
	}

	list, err := rs.List()
	if err != nil || len(list) != 2 || list[0].ID != a.ID || list[1].ID != b.ID {
		t.Errorf("list = %+v, %v", list, err)
	}

	if err := rs.Delete(a.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := rs.List(); len(list) != 1 || list[0].ID != b.ID {
		t.Errorf("after delete: %+v", list)
	}
}

func TestReminderValidation(t *testing.T) {
	rs, _ := newReminders(t)
	bad := map[string]struct {
		in   ReminderInput
		want string
	}{
		"unknown kind":       {ReminderInput{Kind: "weekly"}, "unknown reminder type"},
		"empty kind":         {ReminderInput{}, "unknown reminder type"},
		"bad time":           {ReminderInput{Kind: reminder.KindScheduled, Time: "25:00", Weekdays: []int{1}}, "valid time"},
		"missing time":       {ReminderInput{Kind: reminder.KindScheduled, Weekdays: []int{1}}, "not a time"},
		"no weekdays":        {ReminderInput{Kind: reminder.KindScheduled, Time: "09:00"}, "at least one weekday"},
		"weekday out of 1-7": {ReminderInput{Kind: reminder.KindScheduled, Time: "09:00", Weekdays: []int{0}}, "not a weekday"},
		"idle too short":     {ReminderInput{Kind: reminder.KindIdle, IdleMinutes: 5}, "between 15m"},
		"idle zero":          {ReminderInput{Kind: reminder.KindIdle}, "between 15m"},
		"idle a full day":    {ReminderInput{Kind: reminder.KindIdle, IdleMinutes: 1440}, "between 15m"},
	}
	for name, c := range bad {
		_, err := rs.Add(c.in)
		wantErr(t, err, c.want)
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if list, _ := rs.List(); len(list) != 0 {
		t.Errorf("invalid reminders were saved: %+v", list)
	}

	_, err := rs.Update(999, ReminderInput{Kind: reminder.KindIdle, IdleMinutes: 60})
	wantErr(t, err, "not found")
	_, err = rs.SetEnabled(999, true)
	wantErr(t, err, "not found")
	wantErr(t, rs.Delete(999), "not found")
}

func TestWorkScheduleDefaultsAndSaves(t *testing.T) {
	_, ss := newReminders(t)
	got, err := ss.GetWorkSchedule()
	if err != nil || !reflect.DeepEqual(got, reminder.DefaultSchedule()) {
		t.Fatalf("default = %+v, %v", got, err)
	}
	saved, err := ss.SetWorkSchedule(reminder.Schedule{Start: "8:00", End: "16:30", Days: []int{3, 1}})
	if err != nil {
		t.Fatal(err)
	}
	want := reminder.Schedule{Start: "08:00", End: "16:30", Days: []int{1, 3}}
	if !reflect.DeepEqual(saved, want) {
		t.Errorf("saved %+v; want %+v", saved, want)
	}
	if got, _ := ss.GetWorkSchedule(); !reflect.DeepEqual(got, want) {
		t.Errorf("reloaded %+v", got)
	}
	_, err = ss.SetWorkSchedule(reminder.Schedule{Start: "17:00", End: "09:00", Days: []int{1}})
	wantErr(t, err, "end after they start")
}

type fakeSender struct {
	authorized bool
	authErr    error
	sent       []string
}

func (f *fakeSender) Authorize() (bool, error) { return f.authorized, f.authErr }
func (f *fakeSender) Send(id, title, body string) error {
	f.sent = append(f.sent, id+"|"+title+"|"+body)
	return nil
}

func TestSendTestNotification(t *testing.T) {
	ok := &fakeSender{authorized: true}
	if err := NewNotifyService(ok).SendTestNotification(); err != nil || len(ok.sent) != 1 {
		t.Errorf("err = %v, sent = %v", err, ok.sent)
	}

	denied := &fakeSender{authorized: false}
	wantErr(t, NewNotifyService(denied).SendTestNotification(), "turned off")
	if len(denied.sent) != 0 {
		t.Error("sent a notification although they are turned off")
	}

	broken := &fakeSender{authErr: errors.New("no bundle")}
	err := NewNotifyService(broken).SendTestNotification()
	wantErr(t, err, "no bundle")
	wantErr(t, err, "notification settings") // tells the user what to do, not just what failed
}
