package theme

import (
	"regexp"
	"testing"
)

var hexRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func TestSchemesAreWellFormed(t *testing.T) {
	all := All()
	if len(all) != 6 {
		t.Errorf("got %d schemes; want 6", len(all))
	}
	seen := map[string]bool{}
	for _, s := range all {
		if s.ID == "" || s.Name == "" {
			t.Errorf("scheme %+v lacks id or name", s)
		}
		if seen[s.ID] {
			t.Errorf("duplicate id %q", s.ID)
		}
		seen[s.ID] = true
		for name, c := range map[string]string{
			"background": s.Colors.Background, "topBar": s.Colors.TopBar,
			"middleBar": s.Colors.MiddleBar, "bottomBar": s.Colors.BottomBar,
			"ringTrack": s.Colors.RingTrack, "ringProgress": s.Colors.RingProgress,
			"hand": s.Colors.Hand,
		} {
			if !hexRe.MatchString(c) {
				t.Errorf("%s.%s = %q; want #rrggbb", s.ID, name, c)
			}
		}
		if s.BarOpacity <= 0 || s.BarOpacity > 1 {
			t.Errorf("%s barOpacity = %v; want (0,1]", s.ID, s.BarOpacity)
		}
	}
}

func TestDefaultIsPlumCoral(t *testing.T) {
	if d := Default(); d.ID != "plum-coral" || d.Colors.Background != "#2D1B3D" {
		t.Errorf("default = %+v", d)
	}
}

func TestByID(t *testing.T) {
	if s, ok := ByID("ocean"); !ok || s.Name != "Ocean" {
		t.Errorf("ByID(ocean) = %+v, %v", s, ok)
	}
	if _, ok := ByID("nope"); ok {
		t.Error("ByID(nope) found a scheme")
	}
}

func TestAllReturnsACopy(t *testing.T) {
	a := All()
	a[0].Name = "changed"
	if All()[0].Name == "changed" {
		t.Error("All() exposes the internal slice")
	}
}

func TestBackgroundRGB(t *testing.T) {
	r, g, b, err := Default().BackgroundRGB()
	if err != nil || r != 0x2D || g != 0x1B || b != 0x3D {
		t.Errorf("BackgroundRGB = %d,%d,%d, %v", r, g, b, err)
	}
	if _, _, _, err := (Scheme{Colors: Colors{Background: "red"}}).BackgroundRGB(); err == nil {
		t.Error("bad color accepted")
	}
}
