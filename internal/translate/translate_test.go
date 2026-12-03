package translate

import (
	"strings"
	"testing"

	"aimimd/internal/markdown"
)

func TestTranslatable(t *testing.T) {
	want := map[markdown.BlockKind]bool{
		markdown.KindHeading:     true,
		markdown.KindParagraph:   true,
		markdown.KindList:        true,
		markdown.KindQuote:       true,
		markdown.KindTable:       true,
		markdown.KindFootnote:    true,
		markdown.KindOther:       true,
		markdown.KindCode:        false,
		markdown.KindIndent:      false,
		markdown.KindRule:        false,
		markdown.KindHTML:        false,
		markdown.KindFrontmatter: false,
	}
	for kind, ok := range want {
		if got := Translatable(kind); got != ok {
			t.Errorf("Translatable(%q) = %v, want %v", kind, got, ok)
		}
	}
}

func TestNewSegmentsKeepsIndexAndSource(t *testing.T) {
	blocks := []markdown.Block{
		{Index: 0, Kind: markdown.KindHeading, Level: 1, Source: "# Title"},
		{Index: 1, Kind: markdown.KindCode, Source: "```go\nfmt.Println()\n```"},
		{Index: 2, Kind: markdown.KindParagraph, Source: "Hello."},
	}
	segs := NewSegments(blocks)
	if len(segs) != len(blocks) {
		t.Fatalf("got %d segments, want %d", len(segs), len(blocks))
	}
	if segs[1].Translated != blocks[1].Source {
		t.Errorf("code block should start with its source, got %q", segs[1].Translated)
	}
	if segs[2].Translated != "" {
		t.Errorf("paragraph should wait for translation, got %q", segs[2].Translated)
	}
	for i := range segs {
		if segs[i].Block.Index != i || segs[i].Source != blocks[i].Source {
			t.Errorf("segment %d lost its block or source: %+v", i, segs[i])
		}
	}
}

func TestApplyClearsFailure(t *testing.T) {
	seg := Segment{Failed: true}
	seg.Apply("译文")
	if seg.Translated != "译文" || seg.Failed {
		t.Fatalf("Apply did not record the translation: %+v", seg)
	}
}

func TestPromptCarriesContextAndRules(t *testing.T) {
	msgs := Prompt("Async Rust", "Runtime", "Use `tokio::spawn`.")
	if len(msgs) != 2 || msgs[0].Role != "system" || msgs[1].Role != "user" {
		t.Fatalf("unexpected messages: %+v", msgs)
	}
	for _, want := range []string{"[^1]", "> [!NOTE]", "code fence", "Simplified Chinese"} {
		if !strings.Contains(msgs[0].Content, want) {
			t.Errorf("system prompt misses %q", want)
		}
	}
	for _, want := range []string{"Async Rust", "Runtime", "Use `tokio::spawn`."} {
		if !strings.Contains(msgs[1].Content, want) {
			t.Errorf("user prompt misses %q", want)
		}
	}
}

func TestPromptOmitsEmptyContext(t *testing.T) {
	msgs := Prompt("", "  ", "hello")
	if strings.Contains(msgs[1].Content, "Document title") || strings.Contains(msgs[1].Content, "Current section") {
		t.Fatalf("empty context should be omitted: %q", msgs[1].Content)
	}
}

func TestMaxTokens(t *testing.T) {
	cases := []struct {
		source string
		want   int
	}{
		{"hi", 512},
		{strings.Repeat("字", 100), 512},
		{strings.Repeat("字", 1000), 2256},
		{strings.Repeat("字", 5000), 8192},
	}
	for _, c := range cases {
		if got := MaxTokens(c.source); got != c.want {
			t.Errorf("MaxTokens(len %d) = %d, want %d", len(c.source), got, c.want)
		}
	}
}

func TestCleanContent(t *testing.T) {
	cases := map[string]string{
		"  译文  ":                 "译文",
		"```markdown\n# 标题\n```": "# 标题",
		"```\n段落\n```":           "段落",
		"```":                    "",
		"# 标题\n\n```go\nx\n```":  "# 标题\n\n```go\nx\n```",
	}
	for in, want := range cases {
		if got := cleanContent(in); got != want {
			t.Errorf("cleanContent(%q) = %q, want %q", in, got, want)
		}
	}
}
