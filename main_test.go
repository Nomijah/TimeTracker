package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDBPathEnvOverride(t *testing.T) {
	want := filepath.Join(t.TempDir(), "x.db")
	t.Setenv("TIMETRACKER_DB", want)
	got, err := dbPath()
	if err != nil || got != want {
		t.Errorf("dbPath() = %q, %v; want %q", got, err, want)
	}
}

func TestDBPathDefaultIsInUserConfigDir(t *testing.T) {
	t.Setenv("TIMETRACKER_DB", "")
	got, err := dbPath()
	if err != nil {
		t.Skip("no user config dir in this environment:", err)
	}
	if !strings.HasSuffix(got, filepath.Join("TimeTracker", "timetracker.db")) {
		t.Errorf("dbPath() = %q", got)
	}
}
