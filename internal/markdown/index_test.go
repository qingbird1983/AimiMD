package markdown

import (
	"fmt"
	"strings"
	"testing"
)

func TestParseBlocksAndOutline(t *testing.T) {
	src := strings.Join([]string{
		"# 第一章 **总览**",          // 0
		"",                         // 1
		"一段正文，包含 `代码` 和中文。",        // 2
		"",                         // 3
		"## 第二节",                   // 4
		"- 项目一",                    // 5
		"- [x] 已完成",                // 6
		"",                         // 7
		"```go",                    // 8
		"fmt.Println(\"hello\")",   // 9
		"```",                      // 10
		"",                         // 11
		"| 列A | 列B |",             // 12
		"| --- | --- |",            // 13
		"| 1 | 2 |",                // 14
		"",                         // 15
		"> 引用文本",                   // 16
		"",                         // 17
		"---",                      // 18
		"",                         // 19
		"~~~",                      // 20
		"~~~",                      // 21
		"",                         // 22
		"末尾段落。",                    // 23
	}, "\n") + "\n"

	idx := Parse(src)

	want := []struct {
		start int
		end   int
		kind  BlockKind
	}{
		{0, 1, KindHeading},
		{2, 3, KindParagraph},
		{4, 4, KindHeading},
		{5, 7, KindList},
		{8, 11, KindCode},
		{12, 15, KindTable},
		{16, 17, KindQuote},
		{18, 19, KindRule},
		{20, 22, KindCode},
		{23, 23, KindParagraph},
	}

	if len(idx.Blocks) != len(want) {
		t.Fatalf("got %d blocks, want %d: %+v", len(idx.Blocks), len(want), idx.Blocks)
	}
	for i, w := range want {
		b := idx.Blocks[i]
		if b.StartLine != w.start || b.EndLine != w.end || b.Kind != w.kind {
			t.Errorf("block %d = {%d..%d %s}, want {%d..%d %s}",
				i, b.StartLine, b.EndLine, b.Kind, w.start, w.end, w.kind)
		}
		if b.Source == "" {
			t.Errorf("block %d has empty source", i)
		}
	}

	if len(idx.Headings) != 2 {
		t.Fatalf("got %d headings, want 2: %+v", len(idx.Headings), idx.Headings)
	}
	if idx.Headings[0].Title != "第一章 总览" || idx.Headings[0].Level != 1 || idx.Headings[0].BlockIndex != 0 {
		t.Errorf("heading[0] = %+v", idx.Headings[0])
	}
	if idx.Headings[1].Title != "第二节" || idx.Headings[1].Level != 2 || idx.Headings[1].BlockIndex != 2 {
		t.Errorf("heading[1] = %+v", idx.Headings[1])
	}

	// Verify line <-> block lookup.
	if got := idx.BlockForLine(9); got != 4 {
		t.Errorf("BlockForLine(9) = %d, want 4", got)
	}
	if got := idx.LineForBlock(4); got != 8 {
		t.Errorf("LineForBlock(4) = %d, want 8", got)
	}
	if got := idx.ActiveHeadingForLine(3); got != 0 {
		t.Errorf("ActiveHeadingForLine(3) = %d, want 0", got)
	}
	if got := idx.ActiveHeadingForLine(12); got != 1 {
		t.Errorf("ActiveHeadingForLine(12) = %d, want 1", got)
	}
	if got := idx.ActiveHeadingForBlock(5); got != 1 {
		t.Errorf("ActiveHeadingForBlock(5) = %d, want 1", got)
	}
}

func TestParseEmptyAndCRLF(t *testing.T) {
	if idx := Parse(""); len(idx.Blocks) != 0 || idx.BlockForLine(0) != -1 || idx.ActiveHeadingForLine(0) != -1 {
		t.Fatalf("unexpected empty index: %+v", idx)
	}
	if idx := Parse("   \n\n  "); len(idx.Blocks) != 0 || idx.LineCount != 3 {
		t.Fatalf("unexpected blank index: %+v", idx)
	}

	crlf := "# Title\r\n\r\nBody line.\r\n"
	idx := Parse(crlf)
	if len(idx.Blocks) != 2 {
		t.Fatalf("CRLF blocks = %d, want 2", len(idx.Blocks))
	}
	if idx.Blocks[1].StartLine != 2 || idx.Blocks[1].Source != "Body line." {
		t.Errorf("CRLF block[1] = %+v", idx.Blocks[1])
	}
}

func TestCountWordsCJKAndEnglish(t *testing.T) {
	idx := Parse("你好世界 hello world 2026")
	// 4 CJK chars + 3 Latin/digit tokens = 7 words
	if idx.WordCount != 7 {
		t.Errorf("WordCount = %d, want 7", idx.WordCount)
	}
}

func TestCardSnippetSkipsFrontmatter(t *testing.T) {
	src := "---\ntitle: Demo\ntags: [a, b]\n---\n\n# 标题\n\n第一段 **粗体** 内容。\n第二行。\n"
	got := CardSnippet(src, 3, 100)
	want := "标题\n第一段 粗体 内容。\n第二行。"
	if got != want {
		t.Errorf("CardSnippet = %q, want %q", got, want)
	}
}

func TestParseLargeDocumentSpeed(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 1000; i++ {
		fmt.Fprintf(&b, "## Section %d\n\nParagraph %d with **bold** text.\n\n", i, i)
	}
	idx := Parse(b.String())
	if len(idx.Blocks) != 2000 {
		t.Fatalf("got %d blocks, want 2000", len(idx.Blocks))
	}
	if len(idx.Headings) != 1000 {
		t.Fatalf("got %d headings, want 1000", len(idx.Headings))
	}
}
