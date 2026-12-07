// Package sni reports whether the desktop can show a tray icon.
package sni

import (
	"context"
	"time"

	"github.com/godbus/dbus/v5"
)

// WatcherAvailable reports whether a StatusNotifier watcher is running on the
// session bus. Wails shows its Linux tray icon through that service. KDE has
// it built in; GNOME has it only with the AppIndicator extension. Without it
// the icon silently never appears.
func WatcherAvailable() bool {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	defer func() { _ = conn.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var has bool
	err = conn.BusObject().
		CallWithContext(ctx, "org.freedesktop.DBus.NameHasOwner", 0, "org.kde.StatusNotifierWatcher").
		Store(&has)
	return err == nil && has
}
