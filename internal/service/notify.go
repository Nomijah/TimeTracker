package service

import (
	"errors"
	"fmt"
)

// NotificationSender shows a desktop notification. The desktop package
// provides the real one; tests use a fake.
type NotificationSender interface {
	// Authorize reports whether notifications are allowed, asking the user
	// if the system hasn't asked yet.
	Authorize() (bool, error)
	Send(id, title, body string) error
}

// NotifyService lets the user check that notifications work.
type NotifyService struct {
	sender NotificationSender
}

// NewNotifyService returns a NotifyService.
func NewNotifyService(sender NotificationSender) *NotifyService {
	return &NotifyService{sender: sender}
}

// SendTestNotification shows a test notification. It returns an explanation
// if notifications are turned off for the app.
func (s *NotifyService) SendTestNotification() error {
	ok, err := s.sender.Authorize()
	if err != nil {
		return fmt.Errorf("could not get permission to show notifications (%w); check TimeTracker's notification settings in your system settings", err)
	}
	if !ok {
		return errors.New("notifications are turned off for TimeTracker; turn them on in your system's notification settings")
	}
	return s.sender.Send("test-notification", "TimeTracker", "Reminders will look like this.")
}
