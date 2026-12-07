package desktop

import "github.com/Nomijah/TimeTracker/internal/desktop/sni"

func trayAvailable() bool { return sni.WatcherAvailable() }
