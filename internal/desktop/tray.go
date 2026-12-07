package desktop

import (
	"embed"
	"fmt"
	"log"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Monochrome tray icons, derived from the icon kit's menu-bar glyph:
//   - mac-template.png: black on transparent. macOS tints template images
//     for light and dark menu bars.
//   - win-light.png / win-dark.png: black and white, for a light or dark taskbar.
//   - linux.png: neutral grey. Wails reuses one icon for light and dark panels
//     on Linux, so it has to read on both.
//
//go:embed icons/*.png
var iconFS embed.FS

func iconBytes(name string) []byte {
	b, err := iconFS.ReadFile("icons/" + name)
	if err != nil {
		panic(fmt.Sprintf("desktop: missing embedded icon %s: %v", name, err))
	}
	return b
}

// TrayOptions are what the tray needs from the rest of the app.
type TrayOptions struct {
	App    *application.App
	Window *application.WebviewWindow
	// LaunchAtLogin reports whether the app starts at login (for the menu's checkbox).
	LaunchAtLogin func() (bool, error)
	// SetLaunchAtLogin changes it.
	SetLaunchAtLogin func(enabled bool) error
}

// Tray is the tray icon with its menu.
type Tray struct {
	icon       *application.SystemTray
	menu       *application.Menu
	launchItem *application.MenuItem
}

// SetupTray creates the tray icon, attaches the window to it (clicking the
// icon shows or hides the window) and adds a right-click menu with Open,
// Launch at login and Quit.
func SetupTray(o TrayOptions) *Tray {
	icon := o.App.SystemTray.New()
	switch runtime.GOOS {
	case "darwin":
		icon.SetTemplateIcon(iconBytes("mac-template.png"))
	case "windows":
		icon.SetIcon(iconBytes("win-light.png"))
		icon.SetDarkModeIcon(iconBytes("win-dark.png"))
	default:
		icon.SetIcon(iconBytes("linux.png"))
	}
	icon.SetTooltip("TimeTracker")
	icon.AttachWindow(o.Window).WindowOffset(6)

	enabled, err := o.LaunchAtLogin()
	if err != nil {
		log.Printf("tray: could not read launch-at-login state: %v", err)
	}

	t := &Tray{icon: icon, menu: o.App.NewMenu()}
	t.menu.Add("Open TimeTracker").OnClick(func(*application.Context) { icon.ShowWindow() })
	t.launchItem = t.menu.AddCheckbox("Launch at login", enabled)
	t.launchItem.OnClick(func(ctx *application.Context) {
		on := ctx.IsChecked()
		if err := o.SetLaunchAtLogin(on); err != nil {
			log.Printf("tray: %v", err)
			t.SetLaunchChecked(!on) // put the checkbox back
		}
	})
	t.menu.AddSeparator()
	t.menu.Add("Quit").OnClick(func(*application.Context) { o.App.Quit() })
	icon.SetMenu(t.menu)

	return t
}

// SetLaunchChecked updates the menu's Launch at login checkbox, so it follows
// changes made elsewhere (the Settings tab).
func (t *Tray) SetLaunchChecked(enabled bool) {
	t.launchItem.SetChecked(enabled)
	t.menu.Update()
}

// ShowWindow shows the popover under the tray icon and focuses it.
func (t *Tray) ShowWindow() { t.icon.ShowWindow() }

// Available reports whether this desktop can show a tray icon.
func Available() bool { return trayAvailable() }
