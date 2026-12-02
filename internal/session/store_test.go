package session

import (
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSettingsRoundTripAndNormalize(t *testing.T) {
	s := DefaultSettings()
	s.Theme = ThemeDark
	s.ViewMode = ViewSplit
	s.FontSize = 17
	s.PageWidth = 880

	raw, err := EncodeSettings(s)
	if err != nil {
		t.Fatalf("EncodeSettings: %v", err)
	}
	got := DecodeSettings(raw)
	if !reflect.DeepEqual(got, s) {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", got, s)
	}

	// Corrupted or out-of-range JSON falls back safely.
	bad := DecodeSettings("{not json")
	if !reflect.DeepEqual(bad, DefaultSettings()) {
		t.Errorf("corrupt JSON did not fall back to defaults: %+v", bad)
	}
	clamped := DecodeSettings(`{"theme":"neon","fontSize":999,"pageWidth":10,"sidebarGlassTransparency":-15}`)
	def := DefaultSettings()
	if clamped.Theme != def.Theme || clamped.FontSize != def.FontSize || clamped.PageWidth != def.PageWidth {
		t.Errorf("out-of-range values were not normalized: %+v", clamped)
	}
	if clamped.SidebarGlassTransparency != 0 {
		t.Errorf("glass transparency not clamped to 0: got %d", clamped.SidebarGlassTransparency)
	}
	if over := DecodeSettings(`{"sidebarGlassTransparency":150}`); over.SidebarGlassTransparency != 100 {
		t.Errorf("glass transparency not clamped to 100: got %d", over.SidebarGlassTransparency)
	}

	// Legacy JSON without glass transparency keeps default, while explicit 0 is preserved.
	legacy := DecodeSettings(`{"theme":"light","sidebarMaterial":true}`)
	if legacy.SidebarGlassTransparency != def.SidebarGlassTransparency {
		t.Errorf("legacy JSON lost glass transparency default: got %d, want %d",
			legacy.SidebarGlassTransparency, def.SidebarGlassTransparency)
	}
	zeroed := DecodeSettings(`{"sidebarGlassTransparency":0}`)
	if zeroed.SidebarGlassTransparency != 0 {
		t.Errorf("explicit 0 glass transparency was overwritten: got %d", zeroed.SidebarGlassTransparency)
	}
}

func TestSessionRecentWorkspacesAndDocLimit(t *testing.T) {
	sess := DefaultSession()
	for i := 0; i < 15; i++ {
		sess.PushRecentWorkspace(filepath.Join("C:\\notes", fmt.Sprintf("ws-%02d", i)))
	}
	if len(sess.RecentWorkspaces) != maxRecentWorkspaces {
		t.Fatalf("RecentWorkspaces len = %d, want %d", len(sess.RecentWorkspaces), maxRecentWorkspaces)
	}
	// Re-pushing an existing workspace moves it to the front without duplicating.
	target := sess.RecentWorkspaces[3]
	sess.PushRecentWorkspace(target)
	if sess.RecentWorkspaces[0] != target || len(sess.RecentWorkspaces) != maxRecentWorkspaces {
		t.Fatalf("re-push did not move to front cleanly: %+v", sess.RecentWorkspaces)
	}

	for i := 0; i < maxDocStates+10; i++ {
		sess.SetDocPosition(fmt.Sprintf("C:\\notes\\doc-%03d.md", i), DocPosition{
			CursorLine:  i,
			TopBlock:    i / 2,
			UpdatedUnix: int64(1000 + i),
		})
	}
	if len(sess.DocStates) != maxDocStates {
		t.Fatalf("DocStates len = %d, want %d", len(sess.DocStates), maxDocStates)
	}
	if _, ok := sess.GetDocPosition("C:\\notes\\doc-000.md"); ok {
		t.Errorf("oldest doc state should have been evicted")
	}
	if pos, ok := sess.GetDocPosition(fmt.Sprintf("C:\\notes\\doc-%03d.md", maxDocStates+9)); !ok || pos.CursorLine != maxDocStates+9 {
		t.Errorf("newest doc state missing or wrong: %+v ok=%v", pos, ok)
	}
}

func TestWindowStateRoundTrip(t *testing.T) {
	w := WindowState{X: 120, Y: 80, Width: 1280, Height: 820, Maximized: true}
	raw, err := EncodeWindow(w)
	if err != nil {
		t.Fatalf("EncodeWindow: %v", err)
	}
	if got := DecodeWindow(raw); got != w {
		t.Errorf("DecodeWindow = %+v, want %+v", got, w)
	}
	if got := DecodeWindow("{bad"); got != (WindowState{}) {
		t.Errorf("bad JSON = %+v, want zero", got)
	}
}
