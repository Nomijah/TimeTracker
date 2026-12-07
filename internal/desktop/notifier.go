package desktop

import (
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/Nomijah/TimeTracker/internal/reminder"
	"github.com/Nomijah/TimeTracker/internal/timer"
)

// The buttons on the "your timer is still running" notification. The ids come
// back in the notification response.
const (
	ActionKeepTimer = "timer-keep"
	ActionStopTimer = "timer-stop"
	timerCategory   = "timer-question"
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

// RegisterCategories sets up the notification buttons. Call it once the app is running.
func (n *Notifier) RegisterCategories() error {
	return n.ns.RegisterNotificationCategory(notifications.NotificationCategory{
		ID: timerCategory,
		Actions: []notifications.NotificationAction{
			{ID: ActionKeepTimer, Title: "Keep running"},
			{ID: ActionStopTimer, Title: "Stop timer"},
		},
	})
}

// NotifyTimer shows a timer notification: with Keep running / Stop buttons if
// it asks a question, plain otherwise.
func (n *Notifier) NotifyTimer(x timer.Notice) error {
	options := notifications.NotificationOptions{ID: x.ID, Title: x.Title, Body: x.Body}
	if x.Prompt {
		options.CategoryID = timerCategory
		return n.ns.SendNotificationWithActions(options)
	}
	return n.ns.SendNotification(options)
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
