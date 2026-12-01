package main

import (
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Nomijah/TimeTracker/internal/db"
	"github.com/Nomijah/TimeTracker/internal/service"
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

	app := application.New(application.Options{
		Name:        "TimeTracker",
		Description: "Menu bar time tracker",
		Services: []application.Service{
			application.NewService(service.NewProjectService(conn)),
			application.NewService(service.NewEntryService(conn)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "TimeTracker",
		// Window sized to the golden ratio (1000 / 618 ≈ 1.618).
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
