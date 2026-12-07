package desktop

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var bg = application.NewRGB(1, 2, 3)

func TestPopoverOptions(t *testing.T) {
	o := WindowOptions(ModePopover, bg)
	if !o.Frameless || !o.Hidden {
		t.Errorf("popover must be frameless and start hidden: frameless=%v hidden=%v", o.Frameless, o.Hidden)
	}
	if !o.HideOnFocusLost || !o.HideOnEscape {
		t.Error("popover must hide on blur and on Escape")
	}
	if !o.AlwaysOnTop || !o.DisableResize {
		t.Error("popover should float above other windows and be a fixed size")
	}
	if o.Width != PopoverWidth || o.Height != PopoverHeight {
		t.Errorf("size = %dx%d", o.Width, o.Height)
	}
	if !o.Windows.HiddenOnTaskbar {
		t.Error("popover must not show in the Windows taskbar")
	}
	if o.BackgroundColour != bg {
		t.Errorf("background = %v", o.BackgroundColour)
	}
}

func TestFallbackWindowIsOrdinaryAndVisible(t *testing.T) {
	o := WindowOptions(ModeWindow, bg)
	if o.Frameless || o.Hidden || o.HideOnFocusLost || o.HideOnEscape || o.AlwaysOnTop || o.DisableResize {
		t.Errorf("fallback window must be an ordinary, visible, resizable window: %+v", o)
	}
	if o.Width != WindowWidth || o.Height != WindowHeight || o.MinWidth == 0 || o.MinHeight == 0 {
		t.Errorf("size = %dx%d min %dx%d", o.Width, o.Height, o.MinWidth, o.MinHeight)
	}
	if o.BackgroundColour != bg {
		t.Errorf("background = %v", o.BackgroundColour)
	}
}

func TestBothModesServeTheApp(t *testing.T) {
	for _, m := range []Mode{ModePopover, ModeWindow} {
		if o := WindowOptions(m, bg); o.URL != "/" || o.Title != "TimeTracker" {
			t.Errorf("mode %d: url=%q title=%q", m, o.URL, o.Title)
		}
	}
}
