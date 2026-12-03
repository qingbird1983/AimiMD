package ui

import (
	"path/filepath"
	"testing"
)

func TestAllowedExternalURL(t *testing.T) {
	allow := []string{
		"https://example.com/docs",
		"http://localhost:8080/page",
		"mailto:user@example.com",
	}
	for _, u := range allow {
		if !isAllowedExternalURL(u) {
			t.Errorf("isAllowedExternalURL(%q) = false, want true", u)
		}
	}

	block := []string{
		"",
		"file:///C:/Windows/System32/cmd.exe",
		"javascript:alert(1)",
		"ms-msdt:/id/PCWDiagnostic",
		"../../evil.bat",
		"http://",
	}
	for _, u := range block {
		if isAllowedExternalURL(u) {
			t.Errorf("isAllowedExternalURL(%q) = true, want false", u)
		}
	}
}

func TestRebasePathCaseInsensitive(t *testing.T) {
	oldDir := filepath.Join("C:", "Notes", "Drafts")
	newDir := filepath.Join("C:", "Notes", "Archive")
	doc := filepath.Join("c:", "notes", "drafts", "Sub", "Post.md")

	got, ok := rebasePath(doc, oldDir, newDir)
	if !ok {
		t.Fatal("rebasePath did not match case-insensitive parent")
	}
	want := filepath.Join(newDir, "Sub", "Post.md")
	if got != want {
		t.Fatalf("rebasePath = %q, want %q", got, want)
	}

	if _, ok := rebasePath(filepath.Join("C:", "Notes", "Drafts2", "a.md"), oldDir, newDir); ok {
		t.Fatal("rebasePath matched sibling prefix")
	}
}

func TestResolveAssetFromDecodesPercentEncoding(t *testing.T) {
	docPath := filepath.Join(t.TempDir(), "doc.md")
	got := resolveAssetFrom(docPath, "assets/shot%202.png")
	want := filepath.Join(filepath.Dir(docPath), "assets", "shot 2.png")
	if got != want {
		t.Fatalf("resolveAssetFrom = %q, want %q", got, want)
	}
}
