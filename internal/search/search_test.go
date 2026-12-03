package search

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func writeFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSearchFindsLiteralLines(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.md", "# Note\nHello World\nno hit\nhello again")
	b := writeFile(t, dir, "b.md", "nothing\nHELLO")

	got := Search(context.Background(), []string{a, b}, "hello", Options{})
	if got.Canceled || got.Truncated {
		t.Fatalf("unexpected flags: %+v", got)
	}
	if len(got.Matches) != 3 {
		t.Fatalf("matches = %d, want 3: %+v", len(got.Matches), got.Matches)
	}
	if got.Matches[0].Path != a || got.Matches[0].Line != 2 || got.Matches[0].Text != "Hello World" {
		t.Fatalf("first match = %+v", got.Matches[0])
	}
	if got.Matches[1].Line != 4 {
		t.Fatalf("second match in a = %+v", got.Matches[1])
	}
	if got.Matches[1].Column != 0 {
		t.Fatalf("column = %d, want 0", got.Matches[1].Column)
	}
}

func TestSearchCapsPerFileAndTotal(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	for _, name := range []string{"a.md", "b.md", "c.md"} {
		paths = append(paths, writeFile(t, dir, name, "hit\nhit\nhit\nhit"))
	}
	got := Search(context.Background(), paths, "hit", Options{MaxPerFile: 2, MaxMatches: 3, Workers: 1})
	if len(got.Matches) != 3 {
		t.Fatalf("matches = %d, want 3", len(got.Matches))
	}
	if !got.Truncated {
		t.Fatal("Truncated = false, want true")
	}
	if got.Matches[0].Path != paths[0] || got.Matches[1].Path != paths[0] {
		t.Fatalf("matches not grouped by file order: %+v", got.Matches)
	}
	for i := 1; i < len(got.Matches); i++ {
		if got.Matches[i].Path < got.Matches[i-1].Path {
			t.Fatalf("matches out of file order: %+v", got.Matches)
		}
	}
}

func TestSearchSkipsLargeFiles(t *testing.T) {
	dir := t.TempDir()
	small := writeFile(t, dir, "small.md", "needle")
	large := writeFile(t, dir, "large.md", strings.Repeat("x", 600))

	got := Search(context.Background(), []string{small, large}, "needle", Options{MaxFileBytes: 512})
	if len(got.Matches) != 1 || got.Skipped != 1 {
		t.Fatalf("result = %+v", got)
	}
}

func TestSearchDecodesUTF16(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "utf16.md")
	var raw []byte
	raw = append(raw, 0xFF, 0xFE)
	for _, u := range utf16.Encode([]rune("中文 Hello 世界")) {
		raw = binary.LittleEndian.AppendUint16(raw, u)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	got := Search(context.Background(), []string{path}, "hello", Options{})
	if len(got.Matches) != 1 || got.Matches[0].Text != "中文 Hello 世界" {
		t.Fatalf("result = %+v", got)
	}
}

func TestSearchCanceled(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "a.md", "hello")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got := Search(ctx, []string{path}, "hello", Options{})
	if !got.Canceled {
		t.Fatalf("Canceled = false, want true: %+v", got)
	}
}

func TestClipLineKeepsHitInView(t *testing.T) {
	line := "  " + strings.Repeat("画", 200) + "needle" + strings.Repeat("画", 200)
	display, col := clipLine(line, strings.Index(line, "needle"))
	if !strings.HasPrefix(display, "…") || !strings.HasSuffix(display, "…") {
		t.Fatalf("display not clipped: %q", display)
	}
	runes := []rune(display)
	if string(runes[col:col+len("needle")]) != "needle" {
		t.Fatalf("column %d does not point at the hit: %q", col, display)
	}
	if n := len([]rune(display)); n > displayRunes+2 {
		t.Fatalf("display has %d runes", n)
	}
}
