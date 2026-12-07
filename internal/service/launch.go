package service

import "fmt"

// Autostarter registers the app to start at login. Wails' application.App
// provides one (app.Autostart); tests use a fake.
type Autostarter interface {
	Enable() error
	Disable() error
	IsEnabled() (bool, error)
}

// LaunchService turns launch-at-login on and off. The operating system's own
// registration (login item, registry Run key, autostart .desktop file) is the
// source of truth, so there is nothing to keep in sync in the database.
type LaunchService struct {
	autostart func() Autostarter
	changed   func(enabled bool)
}

// NewLaunchService returns a LaunchService. autostart is a function because
// the Wails app, which owns the manager, doesn't exist yet when services are
// created. changed (may be nil) is called after every successful change, so
// other places that show the state (the tray menu, an open settings page) can
// follow.
func NewLaunchService(autostart func() Autostarter, changed func(enabled bool)) *LaunchService {
	return &LaunchService{autostart: autostart, changed: changed}
}

// LaunchAtLogin reports whether the app is registered to start at login.
func (s *LaunchService) LaunchAtLogin() (bool, error) {
	return s.autostart().IsEnabled()
}

// SetLaunchAtLogin registers or unregisters the app. It takes effect at the
// next login.
func (s *LaunchService) SetLaunchAtLogin(enabled bool) error {
	a := s.autostart()
	var err error
	if enabled {
		err = a.Enable()
	} else {
		err = a.Disable()
	}
	if err != nil {
		return fmt.Errorf("could not turn launch at login %s: %w", map[bool]string{true: "on", false: "off"}[enabled], err)
	}
	if s.changed != nil {
		s.changed(enabled)
	}
	return nil
}
