package main

import (
	"os"
	"path/filepath"
	"testing"

	"aimimd/internal/session"
)

func TestLibraryViewSwitchesBetweenGridAndList(t *testing.T) {
	wsDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(wsDir, "note.md"), []byte("# Note\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, wsDir)
	app.Find("id:library-grid")
	app.Find("id:library-grid >> text:note")

	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) { s.LibraryView = "list" })
	})
	app.Settle()
	app.Find("id:library-list-rows >> text:note")

	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) { s.LibraryView = "grid" })
	})
	app.Settle()
	app.Find("id:library-grid >> text:note")
}

func TestLibraryLayoutMenuSwitchesToList(t *testing.T) {
	wsDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(wsDir, "note.md"), []byte("# Note\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, wsDir)
	app.Press("id:library-layout-menu")
	app.Settle()
	app.Find("id:library-view-list")
	app.Press("id:library-view-list")
	app.Settle()
	app.Find("id:library-list-rows")
}
