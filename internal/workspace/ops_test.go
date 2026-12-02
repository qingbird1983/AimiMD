package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDuplicateAndMove(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.md"), []byte("# hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "a.md"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}

	copyPath, err := Duplicate(filepath.Join(root, "note.md"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(copyPath) != "note 副本.md" {
		t.Errorf("duplicate name = %q", filepath.Base(copyPath))
	}
	if data, _ := os.ReadFile(copyPath); string(data) != "# hi\n" {
		t.Errorf("duplicate content = %q", data)
	}

	again, err := Duplicate(filepath.Join(root, "note.md"))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(again) != "note 副本 2.md" {
		t.Errorf("second duplicate = %q", filepath.Base(again))
	}

	dirCopy, err := Duplicate(filepath.Join(root, "docs"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dirCopy, "sub")); err != nil {
		t.Errorf("dir copy missing sub: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dirCopy, "a.md")); err != nil {
		t.Errorf("dir copy missing file: %v", err)
	}

	if _, err := Move(filepath.Join(root, "note.md"), filepath.Join(root, "docs")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "note.md")); err != nil {
		t.Errorf("move target: %v", err)
	}

	if err := os.WriteFile(filepath.Join(root, "docs", "sub", "b.md"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "b.md"), []byte("b2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Move(filepath.Join(root, "docs", "b.md"), filepath.Join(root, "docs", "sub")); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("move collision err = %v, want ErrAlreadyExists", err)
	}
}
