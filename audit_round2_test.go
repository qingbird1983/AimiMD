package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aimimd/internal/session"
	appui "aimimd/ui"
)

func TestRemoveLastWorkspaceSavesDirtyDocument(t *testing.T) {
	wsDir := t.TempDir()
	docPath := filepath.Join(wsDir, "draft.md")
	if err := os.WriteFile(docPath, []byte("# Old\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, wsDir)
	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) { s.AutoSave = false })
		st.OpenDocumentFromUser(docPath)
	})
	settled(app, func() { st.OnEditorChange("# Unsaved text\n") })
	if !st.DocDirty.GetUntracked() {
		t.Fatal("document should be dirty before removing workspace")
	}

	settled(app, func() { st.RemoveWorkspaceRoot(wsDir) })
	if st.Page.GetUntracked() != appui.PageWelcome {
		t.Fatalf("page = %v, want PageWelcome", st.Page.GetUntracked())
	}
	raw, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "# Unsaved text\n" {
		t.Fatalf("disk content = %q, want saved text", string(raw))
	}
}

func TestRenameAndDeleteParentFolderFollowsOpenDoc(t *testing.T) {
	wsDir := t.TempDir()
	subDir := filepath.Join(wsDir, "chapter1")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	docPath := filepath.Join(subDir, "note.md")
	if err := os.WriteFile(docPath, []byte("# Note\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, wsDir)
	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) { s.AutoSave = false })
		st.OpenDocumentFromUser(docPath)
	})

	// Rename the parent folder and confirm the open document's path follows it.
	settled(app, func() {
		st.OpenPromptRename(subDir)
		st.PromptValue.Set("chapter2")
		st.SubmitPrompt()
	})
	renamedDir := filepath.Join(wsDir, "chapter2")
	wantDocPath := filepath.Join(renamedDir, "note.md")
	if got := st.Doc.GetUntracked().Path; !strings.EqualFold(filepath.Clean(got), filepath.Clean(wantDocPath)) {
		t.Fatalf("open doc path after folder rename = %q, want %q", got, wantDocPath)
	}

	// Edit the document, then delete its parent folder: the doc closes cleanly and moves back to library.
	settled(app, func() { st.OnEditorChange("# Updated\n") })
	settled(app, func() {
		st.DeleteTarget.Set(renamedDir)
		st.ConfirmDeleteTarget()
	})
	if st.Doc.GetUntracked() != nil {
		t.Fatalf("doc remained open after deleting parent folder: %+v", st.Doc.GetUntracked())
	}
	if st.Page.GetUntracked() != appui.PageLibrary {
		t.Fatalf("page = %v, want PageLibrary", st.Page.GetUntracked())
	}
}

func TestPreviewHeaderUpdatesAcrossDocuments(t *testing.T) {
	wsDir := t.TempDir()
	plainPath := filepath.Join(wsDir, "plain.md")
	metaPath := filepath.Join(wsDir, "meta.md")
	if err := os.WriteFile(plainPath, []byte("# Plain\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(metaPath, []byte("---\nauthor: AliceMeta\n---\n\n# WithMeta\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	settled(app, func() { st.OpenDocumentFromUser(plainPath) })
	app.Find("id:preview-pane")
	if app.Exists("id:preview-pane >> text:AliceMeta") {
		t.Fatal("plain document unexpectedly showed frontmatter")
	}

	// Switching to a document with frontmatter must update the header dynamically.
	settled(app, func() { st.OpenDocumentFromUser(metaPath) })
	app.Find("id:preview-pane >> text:AliceMeta")

	// Switching back must remove the previous document's frontmatter header.
	settled(app, func() { st.OpenDocumentFromUser(plainPath) })
	if app.Exists("id:preview-pane >> text:AliceMeta") {
		t.Fatal("previous document frontmatter lingered after switching documents")
	}
}

func TestLibraryNavigationUpdatesCardsAndRowsWithoutStaleReuse(t *testing.T) {
	wsDir := t.TempDir()
	subDir := filepath.Join(wsDir, "sub")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "inside.md"), []byte("# Inside\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, wsDir)
	// Grid: index 0 is folder "sub", then navigating into sub puts file "inside" at index 0.
	app.Find("id:library-grid >> text:sub")
	settled(app, func() { st.OpenFolderInWorkspace(subDir) })
	app.Find("id:library-grid >> text:inside")
	if app.Exists("id:library-grid >> text:sub") {
		t.Fatal("stale folder card remained in grid after navigating into subfolder")
	}

	// List: go back to root (index 0 = sub), switch to list, then enter sub (index 0 = inside).
	settled(app, func() {
		st.OpenFolderInWorkspace(wsDir)
		st.UpdateSettings(func(s *session.Settings) { s.LibraryView = "list" })
	})
	app.Find("id:library-list-rows >> text:sub")
	settled(app, func() { st.OpenFolderInWorkspace(subDir) })
	app.Find("id:library-list-rows >> text:inside")
	if app.Exists("id:library-list-rows >> text:sub") {
		t.Fatal("stale list row remained after navigating into subfolder")
	}
}

func TestTranslateFailureShowsRetryButton(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream failure", http.StatusBadRequest)
	}))
	defer srv.Close()

	dir := t.TempDir()
	docPath := filepath.Join(dir, "fail.md")
	if err := os.WriteFile(docPath, []byte("# Title\n\nParagraph to translate.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	settled(app, func() { st.OpenDocumentFromUser(docPath) })
	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) {
			s.TranslateEngine = "llm"
			s.TranslateBaseURL = srv.URL
			s.TranslateModel = "test-model"
			s.TranslateAPIKey = "test-key"
		})
	})

	settled(app, st.RequestTranslate)
	waitTranslation(t, app, st)
	app.WaitFor("id:translate-progress-retry", time.Second)
}

func TestImageViewerMountsWithoutInitialNaturalSize(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "pic.md")
	if err := os.WriteFile(docPath, []byte("# Pic\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	settled(app, func() { st.OpenDocumentFromUser(docPath) })
	settled(app, func() { st.OpenImage("https://example.com/uncached.webp", "Remote") })
	app.Find("id:image-viewer-image")
}
