package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"aimimd/internal/session"
	"aimimd/internal/workspace"
)

func TestOpeningWorkspaceWritesCache(t *testing.T) {
	root := t.TempDir()
	note := filepath.Join(root, "cached.md")
	if err := os.WriteFile(note, []byte("# cached\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st, app := startDesktopApp(t, nil)
	settled(app, func() { st.OpenWorkspace(root) })

	raw, ok := app.Storage().GetItem(workspace.CacheKey(root))
	if !ok || raw == "" {
		t.Fatal("opening a workspace did not write its scan cache")
	}
	cached, err := workspace.DecodeCache(raw)
	if err != nil {
		t.Fatalf("DecodeCache: %v", err)
	}
	if cached.Find(note) == nil {
		t.Errorf("cache lost %s", note)
	}
}

func TestCachedWorkspaceRestoresTree(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "cached-note.md"), []byte("# cached\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ws, err := workspace.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	treeRaw, err := workspace.EncodeCache(ws)
	if err != nil {
		t.Fatal(err)
	}
	settings := session.DefaultSettings()
	settings.WorkspaceRoots = []string{root}
	settingsRaw, err := session.EncodeSettings(settings)
	if err != nil {
		t.Fatal(err)
	}
	sess := session.DefaultSession()
	sess.LastWorkspace = root
	sess.LastFolder = root
	sessionRaw, err := session.EncodeSession(sess)
	if err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, map[string]string{
		session.SettingsKey:      settingsRaw,
		session.SessionKey:       sessionRaw,
		workspace.CacheKey(root): treeRaw,
	})
	settled(app, func() { st.ToggleDir(root) })
	app.Find("id:sidebar-tree-wrap >> text:cached-note")
}

func TestSidebarMultiRootFoldKeepsDepth(t *testing.T) {
	base := t.TempDir()
	rootA := filepath.Join(base, "alpha")
	rootB := filepath.Join(base, "beta")
	level1 := filepath.Join(rootA, "level1")
	level2 := filepath.Join(level1, "level2")
	if err := os.MkdirAll(level2, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(rootB, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{
		filepath.Join(level2, "deep.md"):     "# deep\n",
		filepath.Join(level1, "sibling.md"):  "# sibling\n",
		filepath.Join(rootA, "keep.md"):      "# keep\n",
		filepath.Join(rootB, "beta-note.md"): "# beta\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	st, app := startDesktopApp(t, nil)
	settled(app, func() { st.OpenWorkspace(rootA) })
	settled(app, func() { st.ToggleDir(rootA) })
	settled(app, func() { st.ToggleDir(level1) })
	settled(app, func() { st.ToggleDir(level2) })
	// Opening a second folder keeps the first project's open levels.
	settled(app, func() { st.OpenWorkspace(rootB) })
	settled(app, func() { st.ToggleDir(rootB) })
	app.Find("id:sidebar-tree-wrap >> text:deep")

	// Collapsing the middle level removes only its subtree; the other root stays.
	settled(app, func() { st.ToggleDir(level1) })
	if app.Exists("id:sidebar-tree-wrap >> text:level2") {
		t.Errorf("level2 row survived folding level1")
	}
	if app.Exists("id:sidebar-tree-wrap >> text:deep") {
		t.Errorf("deep row survived folding level1")
	}
	if app.Exists("id:sidebar-tree-wrap >> text:sibling") {
		t.Errorf("sibling row survived folding level1")
	}
	app.Find("id:sidebar-tree-wrap >> text:keep")
	app.Find("id:sidebar-tree-wrap >> text:beta-note")

	// Collapsing a project root leaves the other project untouched.
	settled(app, func() { st.ToggleDir(rootA) })
	if app.Exists("id:sidebar-tree-wrap >> text:level1") {
		t.Errorf("level1 row survived folding its project root")
	}
	if app.Exists("id:sidebar-tree-wrap >> text:keep") {
		t.Errorf("keep row survived folding its project root")
	}
	app.Find("id:sidebar-tree-wrap >> text:beta-note")

	// Reopening the root keeps the nested level folded.
	settled(app, func() { st.ToggleDir(rootA) })
	app.Find("id:sidebar-tree-wrap >> text:level1")
	if app.Exists("id:sidebar-tree-wrap >> text:level2") {
		t.Errorf("folding state of a nested folder was lost")
	}
}

func TestSidebarResizeGrip(t *testing.T) {
	st, app := startDesktopApp(t, nil)
	settled(app, func() { st.OpenWorkspace(t.TempDir()) })
	app.Hover("id:sidebar-resize")
	app.Advance(120 * time.Millisecond)
	app.Settle()
	if !st.ResizeHot.Get() {
		t.Fatal("resize band did not become hot")
	}
	app.Find("id:sidebar-resize-grip")
}

func TestSidebarRowHoverActions(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "guides"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "guides", "a.md"), []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# R\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	settled(app, func() { st.OpenWorkspace(root) })
	settled(app, func() { st.ToggleDir(root) })
	app.Advance(150 * time.Millisecond)
	app.Settle()

	app.Hover("id:sidebar-tree-wrap >> id:tree-row >> nth=1")
	app.Advance(200 * time.Millisecond)
	app.Settle()

	// The row's "..." opens its menu without opening the row itself.
	app.Hover("id:sidebar-tree-wrap >> id:tree-row >> nth=1")
	app.Press("id:tree-more >> nth=1")
	app.Settle()
	if !app.Exists("text:创建副本") {
		t.Fatalf("row menu did not open")
	}
	if got := st.CurrentFolder.Get(); got != root {
		t.Fatalf("menu click opened the row: folder = %q", got)
	}
	app.Key("escape")
	app.Settle()

	// The folder "+" opens the new-document prompt, not the folder.
	app.Hover("id:sidebar-tree-wrap >> id:tree-row >> nth=1")
	app.Press("id:tree-add >> nth=0")
	app.Settle()
	app.Find("id:prompt-dialog")
	if got := st.CurrentFolder.Get(); got != root {
		t.Fatalf("plus click opened the row: folder = %q", got)
	}
}
