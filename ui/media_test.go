package ui

import (
	"strings"
	"testing"
)

func TestImageMarkdownQuotesPathsAndEscapesAlt(t *testing.T) {
	got := imageMarkdown([]string{"assets/a.png", "assets/my pic (1).png"})
	for _, want := range []string{
		"![a](assets/a.png)",
		"![my pic (1)](<assets/my pic (1).png>)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("markdown lacks %q: %q", want, got)
		}
	}
	if !strings.HasPrefix(got, "\n\n") || !strings.HasSuffix(got, "\n\n") {
		t.Errorf("markdown is not surrounded by blank lines: %q", got)
	}
}
