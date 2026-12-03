package search

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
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
	runeAt := utf8.RuneCountInString(line[:strings.Index(line, "needle")])
	display, col := clipLine(line, runeAt)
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

func TestSearchHandlesCaseExpansionRunes(t *testing.T) {
	dir := t.TempDir()
	// U+0130 'İ' is 2 bytes in UTF-8 and expands to 3 bytes ("i\u0307") under strings.ToLower.
	path := writeFile(t, dir, "tr.md", "  "+strings.Repeat("İ", 150)+"Needle"+strings.Repeat("x", 150))
	got := Search(context.Background(), []string{path}, "needle", Options{})
	if len(got.Matches) != 1 {
		t.Fatalf("matches = %+v", got.Matches)
	}
	m := got.Matches[0]
	runes := []rune(m.Text)
	if m.Column < 0 || m.Column+len("Needle") > len(runes) || string(runes[m.Column:m.Column+len("Needle")]) != "Needle" {
		t.Fatalf("column %d misaligned in %q", m.Column, m.Text)
	}
}

func TestSearchConcurrentPreservesLeadingFiles(t *testing.T) {
	dir := t.TempDir()
	var paths []string
	for i := 0; i < 20; i++ {
		name := string(rune('a'+i)) + ".md"
		paths = append(paths, writeFile(t, dir, name, "hit\nhit\n"))
	}
	got := Search(context.Background(), paths, "hit", Options{MaxPerFile: 1, MaxMatches: 5, Workers: 4})
	if len(got.Matches) != 5 || !got.Truncated {
		t.Fatalf("got %d matches, truncated=%v", len(got.Matches), got.Truncated)
	}
	for i := 0; i < 5; i++ {
		if got.Matches[i].Path != paths[i] {
			t.Fatalf("match[%d] = %s, want %s", i, got.Matches[i].Path, paths[i])
		}
	}
}
