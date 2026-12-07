// Package desktop holds the native shell around the app: the window and the
// tray icon.
package desktop

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Mode is how the app's window behaves.
type Mode int

const (
	// ModePopover is a small frameless window that hangs off the tray icon,
	// starts hidden and hides itself when it loses focus.
	ModePopover Mode = iota
	// ModeWindow is an ordinary window. Used when there's no tray to attach
	// to (some Linux desktops), so the app is never unreachable.
	ModeWindow
)

// Sizes in points. The popover is tall and narrow like a menu bar panel.
const (
	PopoverWidth  = 420
	PopoverHeight = 640
	WindowWidth   = 520
	WindowHeight  = 720
	windowMinW    = 400
	windowMinH    = 480
)

// WindowOptions returns the options for the app window in the given mode.
// background is the native color shown until the page has loaded.
func WindowOptions(mode Mode, background application.RGBA) application.WebviewWindowOptions {
	if mode == ModeWindow {
		return application.WebviewWindowOptions{
			Title:            "TimeTracker",
			Width:            WindowWidth,
			Height:           WindowHeight,
			MinWidth:         windowMinW,
			MinHeight:        windowMinH,
			BackgroundColour: background,
			URL:              "/",
		}
	}
	return application.WebviewWindowOptions{
		Title:            "TimeTracker",
		Width:            PopoverWidth,
		Height:           PopoverHeight,
		Frameless:        true,
		Hidden:           true,
		DisableResize:    true,
		AlwaysOnTop:      true,
		HideOnFocusLost:  true,
		HideOnEscape:     true,
		BackgroundColour: background,
		URL:              "/",
		Mac: application.MacWindow{
			// Open on whichever Space is active, not the one it was last on.
			CollectionBehavior: application.MacWindowCollectionBehaviorMoveToActiveSpace,
		},
		Windows: application.WindowsWindow{
			HiddenOnTaskbar: true,
		},
	}
}
