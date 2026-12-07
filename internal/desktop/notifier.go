package desktop

import (
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/Nomijah/TimeTracker/internal/reminder"
)

// Notifier shows desktop notifications through Wails' notification service.
// It satisfies reminder.Notifier (for the reminder engine) and
// service.NotificationSender (for the "send test notification" button).
type Notifier struct {
	ns *notifications.NotificationService
}

// NewNotifier returns a Notifier. ns must also be registered as a Wails
// service, which is what sets it up at startup.
func NewNotifier(ns *notifications.NotificationService) *Notifier {
	return &Notifier{ns: ns}
}

// Notify shows a reminder.
func (n *Notifier) Notify(x reminder.Notification) error {
	return n.Send(x.ID, x.Title, x.Body)
}

// Send shows a notification.
func (n *Notifier) Send(id, title, body string) error {
	return n.ns.SendNotification(notifications.NotificationOptions{ID: id, Title: title, Body: body})
}

// Authorize reports whether notifications are allowed, and asks the user if
// the system hasn't asked yet (macOS shows its permission prompt once).
func (n *Notifier) Authorize() (bool, error) {
	ok, err := n.ns.CheckNotificationAuthorization()
	if err != nil {
		return false, err
	}
	if ok {
		return true, nil
	}
	return n.ns.RequestNotificationAuthorization()
}
