package sni

import (
	"runtime"
	"testing"
	"time"
)

func TestWatcherAvailable(t *testing.T) {
	start := time.Now()
	got := WatcherAvailable()
	if time.Since(start) > 5*time.Second {
		t.Errorf("took %v; the check must not hang", time.Since(start))
	}
	if runtime.GOOS != "linux" && !got {
		t.Error("want true off Linux")
	}
	// On Linux the answer depends on the desktop (CI has no session bus), so
	// all we can assert is that it returns promptly without panicking.
}
