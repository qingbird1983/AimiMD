package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportImagesCopiesIntoAssets(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "note.md")
	src := filepath.Join(t.TempDir(), "shot.png")
	if err := os.WriteFile(src, []byte("png-data"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := ImportImages(doc, []string{src})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "assets/shot.png" {
		t.Fatalf("imported = %v", got)
	}
	data, err := os.ReadFile(filepath.Join(dir, "assets", "shot.png"))
	if err != nil || string(data) != "png-data" {
		t.Fatalf("assets file = %q, %v", data, err)
	}

	// A second import from outside assets keeps both pictures.
	again, err := ImportImages(doc, []string{src})
	if err != nil {
		t.Fatal(err)
	}
	if again[0] != "assets/shot 2.png" {
		t.Fatalf("second import = %v", again[0])
	}

	// Re-importing a file that already lives in assets reuses it without duplicating.
	existing := filepath.Join(dir, "assets", "shot.png")
	reused, err := ImportImages(doc, []string{existing})
	if err != nil {
		t.Fatal(err)
	}
	if len(reused) != 1 || reused[0] != "assets/shot.png" {
		t.Fatalf("reused = %v", reused)
	}
}

func TestImportImagesRejectsUnsupportedAndLarge(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "note.md")

	txt := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(txt, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportImages(doc, []string{txt}); err == nil {
		t.Fatal("a text file was accepted as an image")
	}

	big := filepath.Join(t.TempDir(), "big.png")
	if err := os.WriteFile(big, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(big, maxImageBytes+1); err != nil {
		t.Fatal(err)
	}
	_, err := ImportImages(doc, []string{big})
	if err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Fatalf("oversized image error = %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "assets")); len(entries) != 0 {
		t.Fatalf("a failed import left %d files", len(entries))
	}
}
