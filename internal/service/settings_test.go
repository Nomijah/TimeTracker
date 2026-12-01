package service

import (
	"path/filepath"
	"testing"

	"github.com/Nomijah/TimeTracker/internal/db"
)

func TestColorSchemeDefaultsAndPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.db")
	conn, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ss := NewSettingsService(conn)

	if id, err := ss.GetColorScheme(); err != nil || id != "plum-coral" {
		t.Errorf("default = %q, %v; want plum-coral", id, err)
	}
	if err := ss.SetColorScheme("ocean"); err != nil {
		t.Fatal(err)
	}
	if err := ss.SetColorScheme("forest"); err != nil { // overwrite, not duplicate
		t.Fatal(err)
	}
	_ = conn.Close()

	conn, err = db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if id, err := NewSettingsService(conn).GetColorScheme(); err != nil || id != "forest" {
		t.Errorf("after reopen = %q, %v; want forest", id, err)
	}
}

func TestUnknownColorSchemeIsRejected(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	ss := NewSettingsService(conn)
	wantErr(t, ss.SetColorScheme("neon"), "unknown color scheme")
	if id, _ := ss.GetColorScheme(); id != "plum-coral" {
		t.Errorf("rejected scheme changed the setting to %q", id)
	}
}

func TestStoredButRetiredSchemeFallsBackToDefault(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	ss := NewSettingsService(conn)
	if err := ss.set(keyColorScheme, "removed-in-a-later-version"); err != nil {
		t.Fatal(err)
	}
	if id, err := ss.GetColorScheme(); err != nil || id != "plum-coral" {
		t.Errorf("got %q, %v; want fallback plum-coral", id, err)
	}
}

func TestListColorSchemes(t *testing.T) {
	ss := NewSettingsService(nil)
	if n := len(ss.ListColorSchemes()); n != 6 {
		t.Errorf("got %d schemes; want 6", n)
	}
}
