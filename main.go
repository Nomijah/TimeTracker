package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/Nomijah/TimeTracker/internal/db"
	"github.com/Nomijah/TimeTracker/internal/desktop"
	"github.com/Nomijah/TimeTracker/internal/reminder"
	"github.com/Nomijah/TimeTracker/internal/service"
	"github.com/Nomijah/TimeTracker/internal/theme"
)

// Wails embeds the built frontend into the binary.
//
//go:embed all:frontend/dist
var assets embed.FS

// dbPath returns where the SQLite file lives: $TIMETRACKER_DB if set (handy
// for development), otherwise the OS per-user config directory.
func dbPath() (string, error) {
	if p := os.Getenv("TIMETRACKER_DB"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config dir: %w", err)
	}
	return filepath.Join(dir, "TimeTracker", "timetracker.db"), nil
}

// Events sent to the frontend. The binding generator needs the names written
// out in RegisterEvent calls, so the constants below repeat them.
const (
	// launchAtLoginEvent: launch-at-login changed (e.g. from the tray menu),
	// so an open Settings page can follow.
	launchAtLoginEvent = "launchAtLogin"
	// showTodayEvent: a reminder was clicked; show today's entry form.
	showTodayEvent = "showToday"
	// windowShownEvent: the window was shown; focus the entry form.
	windowShownEvent = "windowShown"
)

// reminderInterval is how often the reminder engine checks what is due.
const reminderInterval = time.Minute

func init() {
	application.RegisterEvent[bool]("launchAtLogin")
	application.RegisterEvent[application.Void]("showToday")
	application.RegisterEvent[application.Void]("windowShown")
}

func main() {
	path, err := dbPath()
	if err != nil {
		log.Fatal(err)
	}
	conn, err := db.Open(path)
	if err != nil {
		log.Fatalf("open database %s: %v", path, err)
	}
	defer func() { _ = conn.Close() }()

	settings := service.NewSettingsService(conn)

	// The launch service and the tray refer to each other and to the app,
	// none of which exist yet, so they are wired up through these variables.
	var (
		app  *application.App
		tray *desktop.Tray
	)
	launch := service.NewLaunchService(
		func() service.Autostarter { return app.Autostart },
		func(enabled bool) {
			if tray != nil {
				tray.SetLaunchChecked(enabled)
			}
			app.Event.Emit(launchAtLoginEvent, enabled)
		},
	)

	// Notifications: the Wails service must be registered (it sets up the
	// platform side at startup); the Notifier wraps it for our own code.
	notificationService := notifications.New()
	notifier := desktop.NewNotifier(notificationService)

	ctx, cancelReminders := context.WithCancel(context.Background())
	defer cancelReminders()

	app = application.New(application.Options{
		Name:        "TimeTracker",
		Description: "Menu bar time tracker",
		Services: []application.Service{
			application.NewService(service.NewProjectService(conn)),
			application.NewService(service.NewEntryService(conn)),
			application.NewService(settings),
			application.NewService(launch),
			application.NewService(service.NewReminderService(conn)),
			application.NewService(service.NewNotifyService(notifier)),
			application.NewService(notificationService),
		},
		OnShutdown: cancelReminders,
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			// A menu bar app: no Dock icon, and hiding the window is not quitting.
			ActivationPolicy: application.ActivationPolicyAccessory,
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	// With a tray the window is a popover attached to its icon. Without one
	// (some Linux desktops) it's an ordinary window, so the app stays reachable.
	mode := desktop.ModeWindow
	if desktop.Available() {
		mode = desktop.ModePopover
	}
	window := app.Window.NewWithOptions(desktop.WindowOptions(mode, windowBackground(settings)))
	if mode == desktop.ModePopover {
		tray = desktop.SetupTray(desktop.TrayOptions{
			App:              app,
			Window:           window,
			LaunchAtLogin:    launch.LaunchAtLogin,
			SetLaunchAtLogin: launch.SetLaunchAtLogin,
		})
	} else {
		log.Print("no system tray available on this desktop; opening a normal window")
	}

	// Show the window (under the tray icon when there is one) and tell the
	// frontend to jump to today's entry form. Used when a reminder is clicked.
	showWindow := func() {
		if tray != nil {
			tray.ShowWindow()
		} else {
			window.Show()
			window.Focus()
		}
	}
	notificationService.OnNotificationResponse(func(r notifications.NotificationResult) {
		if r.Error != nil {
			log.Printf("notification response: %v", r.Error)
			return
		}
		if r.Response.ActionIdentifier == notifications.DefaultActionIdentifier {
			showWindow()
			app.Event.Emit(showTodayEvent)
		}
	})
	// Whenever the window is shown, the frontend focuses the entry form so
	// logging is open, type, enter.
	window.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) {
		app.Event.Emit(windowShownEvent)
	})

	// Start the reminder loop and ask for notification permission once the
	// app is running (notifications can't be sent before that).
	engine := reminder.NewEngine(reminder.SQLStore{DB: conn}, notifier, reminder.SystemClock{})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go engine.Run(ctx, reminderInterval)
		go func() {
			if ok, err := notifier.Authorize(); err != nil {
				log.Printf("notifications: %v", err)
			} else if !ok {
				log.Print("notifications are turned off for TimeTracker; reminders will not be shown")
			}
		}()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// windowBackground is the native window color shown before the page loads:
// the chosen scheme's background, so there's no flash of another color.
func windowBackground(settings *service.SettingsService) application.RGBA {
	scheme := theme.Default()
	if id, err := settings.GetColorScheme(); err == nil {
		if s, ok := theme.ByID(id); ok {
			scheme = s
		}
	}
	r, g, b, err := scheme.BackgroundRGB()
	if err != nil {
		r, g, b, _ = theme.Default().BackgroundRGB()
	}
	return application.NewRGB(r, g, b)
}
