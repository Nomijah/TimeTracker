package service

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Nomijah/TimeTracker/internal/theme"
)

const keyColorScheme = "color_scheme"

// SettingsService stores app settings in the settings table (key/value).
type SettingsService struct {
	db *sql.DB
}

// NewSettingsService returns a SettingsService backed by db.
func NewSettingsService(db *sql.DB) *SettingsService {
	return &SettingsService{db: db}
}

// ListColorSchemes returns every selectable color scheme.
func (s *SettingsService) ListColorSchemes() []theme.Scheme {
	return theme.All()
}

// GetColorScheme returns the id of the chosen scheme. It falls back to the
// default when nothing is stored or the stored id is no longer known.
func (s *SettingsService) GetColorScheme() (string, error) {
	id, ok, err := s.get(keyColorScheme)
	if err != nil {
		return "", err
	}
	if _, known := theme.ByID(id); !ok || !known {
		return theme.Default().ID, nil
	}
	return id, nil
}

// SetColorScheme saves the chosen scheme.
func (s *SettingsService) SetColorScheme(id string) error {
	if _, ok := theme.ByID(id); !ok {
		return fmt.Errorf("unknown color scheme %q", id)
	}
	return s.set(keyColorScheme, id)
}

func (s *SettingsService) get(key string) (value string, found bool, err error) {
	err = s.db.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return value, err == nil, err
}

func (s *SettingsService) set(key, value string) error {
	_, err := s.db.Exec(
		"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value",
		key, value)
	return err
}
