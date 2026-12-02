package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestScanEntriesBreadcrumbsAndCRUD(t *testing.T) {
	root := t.TempDir()
	// Create nested structure + ignored files/dirs.
	mustMkdir := func(rel string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(root, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite := func(rel, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustMkdir(".git")
	mustWrite(".git/HEAD", "ref: refs/heads/main\n")
	mustMkdir("node_modules/pkg")
	mustWrite("node_modules/pkg/README.md", "# ignored\n")
	mustMkdir("docs/guides")
	mustWrite("README.md", "# Home\n\nWelcome.\n")
	mustWrite("notes.txt", "not markdown")
	mustWrite("docs/intro.md", "# Intro\n")
	mustWrite("docs/guides/start.markdown", "# Start\n")

	ws, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if ws.MarkdownCount != 3 {
		t.Fatalf("MarkdownCount = %d, want 3", ws.MarkdownCount)
	}
	if len(ws.Children) != 2 {
		t.Fatalf("root children = %d, want 2 (docs dir + README.md)", len(ws.Children))
	}
	if !ws.Children[0].IsDir || ws.Children[0].Name != "docs" || ws.Children[0].MarkdownCount != 2 {
		t.Errorf("first child = %+v, want docs dir with 2 md files", ws.Children[0])
	}
	if ws.Children[1].IsDir || ws.Children[1].Name != "README.md" || ws.Children[1].DisplayName != "README" {
		t.Errorf("second child = %+v, want README.md", ws.Children[1])
	}

	docsPath := filepath.Join(root, "docs")
	docsEntries := ws.EntriesIn(docsPath)
	if len(docsEntries) != 2 || !docsEntries[0].IsDir || docsEntries[0].Name != "guides" {
		t.Fatalf("EntriesIn(docs) = %+v", docsEntries)
	}

	// Breadcrumbs for nested doc.
	startPath := filepath.Join(root, "docs", "guides", "start.markdown")
	crumbs := Breadcrumbs(root, startPath, false)
	if len(crumbs) != 4 {
		t.Fatalf("crumbs len = %d, want 4: %+v", len(crumbs), crumbs)
	}
	if crumbs[1].Name != "docs" || !crumbs[1].IsDir || crumbs[3].Name != "start" || crumbs[3].IsDir {
		t.Errorf("unexpected crumbs: %+v", crumbs)
	}

	// CreateFile appends .md and rejects duplicates and invalid names.
	created, err := CreateFile(docsPath, "新笔记", "# 新笔记\n")
	if err != nil {
		t.Fatalf("CreateFile: %v", err)
	}
	if filepath.Base(created) != "新笔记.md" {
		t.Errorf("created = %q", created)
	}
	if _, err := CreateFile(docsPath, "新笔记", ""); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("duplicate CreateFile err = %v, want ErrAlreadyExists", err)
	}
	if _, err := CreateFile(docsPath, "../bad", ""); !errors.Is(err, ErrInvalidName) {
		t.Errorf("invalid CreateFile err = %v, want ErrInvalidName", err)
	}

	// Rename works and ReadHead reads partial content.
	renamed, err := Rename(created, "重命名笔记.md")
	if err != nil {
		t.Fatalf("Rename: %v", err)
	}
	head, err := ReadHead(renamed, 64)
	if err != nil || head != "# 新笔记\n" {
		t.Errorf("ReadHead = (%q, %v)", head, err)
	}

	// NextAvailableFileName increments suffix when colliding.
	if got := NextAvailableFileName(docsPath, "未命名"); got != "未命名.md" {
		t.Errorf("first NextAvailableFileName = %q", got)
	}
	_, _ = CreateFile(docsPath, "未命名", "")
	if got := NextAvailableFileName(docsPath, "未命名"); got != "未命名 2.md" {
		t.Errorf("second NextAvailableFileName = %q", got)
	}
}

func TestScanPrunesFoldersWithoutMarkdown(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{
		filepath.Join(root, "keep", "nested"),
		filepath.Join(root, "empty"),
		filepath.Join(root, "assets"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "keep", "nested", "note.md"), []byte("# note\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "assets", "image.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}

	ws, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(ws.Children) != 1 || ws.Children[0].Name != "keep" {
		t.Fatalf("children = %+v, want only keep", ws.Children)
	}
	if ws.Find(filepath.Join(root, "empty")) != nil {
		t.Errorf("empty folder was kept")
	}
	if ws.Find(filepath.Join(root, "assets")) != nil {
		t.Errorf("folder without Markdown was kept")
	}
	if ws.Find(filepath.Join(root, "keep", "nested", "note.md")) == nil {
		t.Errorf("nested Markdown file missing")
	}
	if ws.MarkdownCount != 1 {
		t.Errorf("MarkdownCount = %d, want 1", ws.MarkdownCount)
	}
}

func TestWorkspaceCacheRoundTrip(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(docs, "note.md")
	if err := os.WriteFile(note, []byte("# note\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ws, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}

	raw, err := EncodeCache(ws)
	if err != nil {
		t.Fatalf("EncodeCache: %v", err)
	}
	got, err := DecodeCache(raw)
	if err != nil {
		t.Fatalf("DecodeCache: %v", err)
	}
	if got.Root != ws.Root || got.Name != ws.Name || got.MarkdownCount != ws.MarkdownCount {
		t.Fatalf("cached workspace differs: %+v vs %+v", got, ws)
	}
	if got.Find(note) == nil {
		t.Errorf("cached index lost %s", note)
	}
	if children := got.EntriesIn(docs); len(children) != 1 || children[0].Path != note {
		t.Errorf("cached entries = %+v", children)
	}
}
