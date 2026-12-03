package document

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenAndSavePreservesEncodingAndEOL(t *testing.T) {
	dir := t.TempDir()

	cases := []struct {
		name string
		enc  Encoding
		eol  LineEnding
		text string
	}{
		{"utf8-lf", EncodingUTF8, LineEndingLF, "# 标题\n\n正文一\n正文二\n"},
		{"utf8-crlf", EncodingUTF8, LineEndingCRLF, "# 标题\n\nWindows 行尾\n"},
		{"utf8-bom-crlf", EncodingUTF8BOM, LineEndingCRLF, "# BOM 测试\n内容\n"},
		{"utf16le-crlf", EncodingUTF16LE, LineEndingCRLF, "# UTF-16 LE 中文 😀\n第二行\n"},
		{"utf16be-lf", EncodingUTF16BE, LineEndingLF, "# UTF-16 BE 中文\n第二行\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := Encode(tc.text, tc.enc, tc.eol)
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			p := filepath.Join(dir, tc.name+".md")
			if err := os.WriteFile(p, raw, 0o644); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}

			doc, err := Open(p)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			if doc.Encoding != tc.enc {
				t.Errorf("Encoding = %q, want %q", doc.Encoding, tc.enc)
			}
			if doc.LineEnding != tc.eol {
				t.Errorf("LineEnding = %q, want %q", doc.LineEnding, tc.eol)
			}
			if doc.ReadOnly {
				t.Errorf("ReadOnly = true, want false")
			}
			if doc.Text != tc.text {
				t.Errorf("Text = %q, want %q", doc.Text, tc.text)
			}

			doc.Text += "新增一行\n"
			doc.Dirty = true
			if err := Save(doc, false); err != nil {
				t.Fatalf("Save: %v", err)
			}
			if doc.Dirty {
				t.Errorf("Dirty still true after Save")
			}

			savedRaw, err := os.ReadFile(p)
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			wantRaw, _ := Encode(doc.Text, tc.enc, tc.eol)
			if !bytes.Equal(savedRaw, wantRaw) {
				t.Errorf("saved bytes mismatch for %s", tc.name)
			}
		})
	}
}

func TestUnsupportedEncodingIsReadOnlyUntilSaveAs(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "gbk.md")
	// Invalid UTF-8 bytes (e.g., GBK for "中文").
	if err := os.WriteFile(p, []byte{0xD6, 0xD0, 0xCE, 0xC4}, 0o644); err != nil {
		t.Fatal(err)
	}

	doc, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Encoding != EncodingUnsupported || !doc.ReadOnly {
		t.Fatalf("got Encoding=%q ReadOnly=%v, want unsupported/true", doc.Encoding, doc.ReadOnly)
	}
	if err := Save(doc, false); !errors.Is(err, ErrReadOnlyEncoding) {
		t.Fatalf("Save err = %v, want ErrReadOnlyEncoding", err)
	}

	copyPath := filepath.Join(dir, "utf8-copy.md")
	doc.Text = "# 转存 UTF-8\n"
	if err := SaveAs(doc, copyPath); err != nil {
		t.Fatalf("SaveAs: %v", err)
	}
	if doc.Encoding != EncodingUTF8 || doc.ReadOnly || doc.Path != copyPath {
		t.Fatalf("after SaveAs: %+v", doc)
	}
}

func TestExternalConflictDetectionAndForceSave(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "note.md")
	if err := os.WriteFile(p, []byte("v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	doc, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}

	// Simulate external modification with a clearly newer modtime.
	if err := os.WriteFile(p, []byte("v2 external edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(p, future, future)

	changed, deleted, err := CheckExternalChange(p, doc.Snapshot)
	if err != nil || !changed || deleted {
		t.Fatalf("CheckExternalChange = (%v, %v, %v), want (true, false, nil)", changed, deleted, err)
	}

	doc.Text = "local edit\n"
	doc.Dirty = true
	if err := Save(doc, false); !errors.Is(err, ErrExternalConflict) {
		t.Fatalf("Save err = %v, want ErrExternalConflict", err)
	}

	// Ensure disk still holds external edit (not silently overwritten).
	disk, _ := os.ReadFile(p)
	if string(disk) != "v2 external edit\n" {
		t.Fatalf("disk content was overwritten: %q", string(disk))
	}

	// Force save overwrites cleanly and refreshes snapshot.
	if err := Save(doc, true); err != nil {
		t.Fatalf("force Save: %v", err)
	}
	disk, _ = os.ReadFile(p)
	if string(disk) != "local edit\n" {
		t.Fatalf("disk after force Save = %q", string(disk))
	}
	changed, _, err = CheckExternalChange(p, doc.Snapshot)
	if err != nil || changed {
		t.Fatalf("expected no external change after force save, got changed=%v err=%v", changed, err)
	}
}

func TestSameContentTouchIsNotConflict(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "touch.md")
	if err := os.WriteFile(p, []byte("same\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(5 * time.Second)
	_ = os.Chtimes(p, future, future)

	changed, _, err := CheckExternalChange(p, doc.Snapshot)
	if err != nil || changed {
		t.Fatalf("mtime-only touch reported conflict: changed=%v err=%v", changed, err)
	}

	ts := time.Date(2026, 12, 1, 14, 5, 9, 0, time.UTC)
	gotCopy := ConflictCopyPath(p, ts)
	if filepath.Base(gotCopy) != "touch.conflict-20261201-140509.md" {
		t.Errorf("ConflictCopyPath = %q", gotCopy)
	}
}

func TestAdoptTakesWrittenFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "chosen.md")
	data, err := Encode("# 保存到新路径\n", EncodingUTF8, LineEndingLF)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, data, 0o644); err != nil {
		t.Fatal(err)
	}

	doc := &Document{Path: filepath.Join(dir, "old.md"), Text: "# 保存到新路径\n", Dirty: true}
	if err := Adopt(doc, target, data, EncodingUTF8, LineEndingLF); err != nil {
		t.Fatal(err)
	}
	if doc.Path != target || doc.Dirty || doc.ReadOnly {
		t.Fatalf("doc = %+v", doc)
	}
	if doc.Snapshot.Size != int64(len(data)) || !doc.Snapshot.Exists {
		t.Fatalf("snapshot = %+v", doc.Snapshot)
	}
	changed, _, err := CheckExternalChange(target, doc.Snapshot)
	if err != nil || changed {
		t.Fatalf("adopted snapshot does not match disk: changed=%v err=%v", changed, err)
	}
}
