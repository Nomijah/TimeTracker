package service

import (
	"errors"
	"testing"
)

type fakeAutostart struct {
	enabled bool
	err     error
}

func (f *fakeAutostart) Enable() error {
	if f.err != nil {
		return f.err
	}
	f.enabled = true
	return nil
}

func (f *fakeAutostart) Disable() error {
	if f.err != nil {
		return f.err
	}
	f.enabled = false
	return nil
}

func (f *fakeAutostart) IsEnabled() (bool, error) { return f.enabled, f.err }

func TestLaunchAtLoginToggles(t *testing.T) {
	fake := &fakeAutostart{}
	var seen []bool
	s := NewLaunchService(func() Autostarter { return fake }, func(on bool) { seen = append(seen, on) })

	if on, err := s.LaunchAtLogin(); err != nil || on {
		t.Fatalf("initial = %v, %v; want false", on, err)
	}
	if err := s.SetLaunchAtLogin(true); err != nil {
		t.Fatal(err)
	}
	if on, _ := s.LaunchAtLogin(); !on {
		t.Error("not enabled after SetLaunchAtLogin(true)")
	}
	if err := s.SetLaunchAtLogin(false); err != nil {
		t.Fatal(err)
	}
	if on, _ := s.LaunchAtLogin(); on {
		t.Error("still enabled after SetLaunchAtLogin(false)")
	}
	if len(seen) != 2 || !seen[0] || seen[1] {
		t.Errorf("change notifications = %v; want [true false]", seen)
	}
}

func TestLaunchAtLoginFailureIsReportedAndNotAnnounced(t *testing.T) {
	fake := &fakeAutostart{err: errors.New("permission denied")}
	called := false
	s := NewLaunchService(func() Autostarter { return fake }, func(bool) { called = true })

	wantErr(t, s.SetLaunchAtLogin(true), "launch at login on")
	wantErr(t, s.SetLaunchAtLogin(true), "permission denied")
	if called {
		t.Error("change callback ran although enabling failed")
	}
	if _, err := s.LaunchAtLogin(); err == nil {
		t.Error("status error was swallowed")
	}
}

func TestLaunchServiceWorksWithoutCallback(t *testing.T) {
	fake := &fakeAutostart{}
	s := NewLaunchService(func() Autostarter { return fake }, nil)
	if err := s.SetLaunchAtLogin(true); err != nil || !fake.enabled {
		t.Errorf("err = %v, enabled = %v", err, fake.enabled)
	}
}
