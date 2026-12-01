// Package theme holds the app's color schemes. The data lives in schemes.json
// (from the icon kit) and is the single source of truth: Go serves it to the
// frontend, which turns it into CSS variables.
package theme

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
)

//go:embed schemes.json
var raw []byte

// Colors are the seven colors of a scheme, as "#rrggbb".
type Colors struct {
	Background   string `json:"background"`
	TopBar       string `json:"topBar"`
	MiddleBar    string `json:"middleBar"`
	BottomBar    string `json:"bottomBar"`
	RingTrack    string `json:"ringTrack"`
	RingProgress string `json:"ringProgress"`
	Hand         string `json:"hand"`
}

// Scheme is one selectable color scheme.
type Scheme struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Colors      Colors  `json:"colors"`
	BarOpacity  float64 `json:"barOpacity"`
}

type file struct {
	DefaultScheme string   `json:"defaultScheme"`
	Schemes       []Scheme `json:"schemes"`
}

var loaded = mustLoad()

func mustLoad() file {
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		panic(fmt.Sprintf("theme: bad embedded schemes.json: %v", err))
	}
	return f
}

// All returns every scheme, default first as listed in schemes.json.
func All() []Scheme {
	return append([]Scheme(nil), loaded.Schemes...)
}

// ByID looks a scheme up by its id.
func ByID(id string) (Scheme, bool) {
	for _, s := range loaded.Schemes {
		if s.ID == id {
			return s, true
		}
	}
	return Scheme{}, false
}

// Default returns the default scheme (plum & coral).
func Default() Scheme {
	s, ok := ByID(loaded.DefaultScheme)
	if !ok {
		panic("theme: defaultScheme is not in schemes")
	}
	return s
}

// BackgroundRGB returns the scheme's background as 8-bit components, e.g. for
// the native window color shown before the page has loaded.
func (s Scheme) BackgroundRGB() (r, g, b uint8, err error) {
	hex := s.Colors.Background
	if len(hex) != 7 || hex[0] != '#' {
		return 0, 0, 0, fmt.Errorf("bad color %q", hex)
	}
	v, err := strconv.ParseUint(hex[1:], 16, 24)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("bad color %q: %w", hex, err)
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v), nil
}
