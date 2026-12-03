package export

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHTMLIsSingleFileWithStylesAndImages(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "shot.png"), []byte("png-data"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := "---\ntitle: Hidden\n---\n\n" +
		"# Heading\n\n" +
		"- [x] done\n\n" +
		"| a | b |\n|---|---|\n| 1 | 2 |\n\n" +
		"```go\nfmt.Println()\n```\n\n" +
		"![shot](shot.png)\n\n" +
		"A note[^1].\n\n[^1]: the footnote\n"

	out, err := HTML(source, filepath.Join(dir, "doc.md"), "Doc")
	if err != nil {
		t.Fatal(err)
	}
	page := string(out)
	for _, want := range []string{
		"<!doctype html>", "<title>Doc</title>", "<style>", "<h1", "<table>",
		`<table class="frontmatter">`, "Hidden",
		`class="language-go"`, "data:image/png;base64,", "cG5nLWRhdGE=", "footnote",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(page, "title: Hidden") {
		t.Error("front matter leaked as raw text")
	}
	if strings.Contains(page, `src="shot.png"`) {
		t.Error("local image was not embedded")
	}
}

func TestHTMLLeavesRemoteAndOversizedImages(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "big.png"), []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := "![web](https://example.com/x.png)\n\n![big](big.png)\n"
	out, err := Render(source, filepath.Join(dir, "doc.md"), "Doc", Options{MaxEmbedBytes: 4})
	if err != nil {
		t.Fatal(err)
	}
	page := string(out)
	if !strings.Contains(page, `src="https://example.com/x.png"`) {
		t.Error("remote image was rewritten")
	}
	if !strings.Contains(page, `src="big.png"`) {
		t.Error("oversized local image was embedded")
	}
}
