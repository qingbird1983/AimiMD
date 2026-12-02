package ui

import "testing"

func TestSidebarGlassTintMonotonicAndBounds(t *testing.T) {
	for _, dark := range []bool{false, true} {
		// 0% transparency -> fully opaque sidebar.
		if tint0 := sidebarGlassTint(dark, 0); tint0&0xff != 0xff {
			t.Errorf("dark=%v transparency=0: tint alpha = %#x, want 0xff", dark, tint0&0xff)
		}

		// 100% transparency -> raw system Acrylic with no overlay.
		if tintFull := sidebarGlassTint(dark, 100); tintFull != 0 {
			t.Errorf("dark=%v transparency=100: tint = %#x, want 0", dark, tintFull)
		}

		// Higher transparency strictly lowers tint alpha.
		tintLow := sidebarGlassTint(dark, 20)
		tintHigh := sidebarGlassTint(dark, 80)
		if (tintLow & 0xff) <= (tintHigh & 0xff) {
			t.Errorf("dark=%v: expected lower transparency to have higher tint alpha: 20%%=%#x vs 80%%=%#x",
				dark, tintLow&0xff, tintHigh&0xff)
		}
	}
}
