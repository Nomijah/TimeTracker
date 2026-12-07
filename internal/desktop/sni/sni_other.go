//go:build !linux

// Package sni reports whether the desktop can show a tray icon.
package sni

// WatcherAvailable is always true off Linux: macOS and Windows always have a
// menu bar or notification area.
func WatcherAvailable() bool { return true }
