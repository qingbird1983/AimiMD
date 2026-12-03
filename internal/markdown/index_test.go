package markdown

import (
	"fmt"
	"strings"
	"testing"
)

func TestParseBlocksAndOutline(t *testing.T) {
	src := strings.Join([]string{
		"# 第一章 **总览**", // 0
		"",             // 1
		"一段正文，包含 `代码` 和中文。", // 2
		"",                       // 3
		"## 第二节",                 // 4
		"- 项目一",                  // 5
		"- [x] 已完成",              // 6
		"",                       // 7
		"```go",                  // 8
		"fmt.Println(\"hello\")", // 9
		"```",                    // 10
		"",                       // 11
		"| 列A | 列B |",            // 12
		"| --- | --- |",          // 13
		"| 1 | 2 |",              // 14
		"",                       // 15
		"> 引用文本",                 // 16
		"",                       // 17
		"---",                    // 18
		"",                       // 19
		"~~~",                    // 20
		"~~~",                    // 21
		"",                       // 22
		"末尾段落。",                  // 23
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

func TestSplitFrontmatterWithoutTrailingNewline(t *testing.T) {
	src := "---\ntitle: OnlyHeader\n---"
	fm, body, ok := SplitFrontmatter(src)
	if !ok {
		t.Fatal("expected frontmatter to be detected without trailing newline")
	}
	if !strings.Contains(fm, "title: OnlyHeader") || body != "" {
		t.Fatalf("SplitFrontmatter = (%q, %q)", fm, body)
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

func TestParseFrontmatter(t *testing.T) {
	src := "---\ntitle: Demo\ntags: [a, b]\n---\n\n# 标题\n\n正文。\n"
	idx := Parse(src)

	if len(idx.Blocks) != 3 {
		t.Fatalf("got %d blocks, want 3: %+v", len(idx.Blocks), idx.Blocks)
	}
	fm := idx.Blocks[0]
	if fm.Kind != KindFrontmatter || fm.StartLine != 0 || fm.EndLine != 4 {
		t.Errorf("frontmatter block = %+v", fm)
	}
	if !strings.Contains(fm.Source, "title: Demo") || !strings.HasPrefix(fm.Source, "---") {
		t.Errorf("frontmatter source = %q", fm.Source)
	}
	if h := idx.Blocks[1]; h.Kind != KindHeading || h.StartLine != 5 || h.Title != "标题" {
		t.Errorf("heading after frontmatter = %+v", h)
	}
	if p := idx.Blocks[2]; p.Kind != KindParagraph || p.StartLine != 7 {
		t.Errorf("paragraph after frontmatter = %+v", p)
	}
	if got := idx.BlockForLine(7); got != 2 {
		t.Errorf("BlockForLine(7) = %d, want 2", got)
	}
}

func TestParseFootnotes(t *testing.T) {
	src := strings.Join([]string{
		"# 文档",            // 0
		"",                // 1
		"```md",           // 2
		"代码里的 [^c] 不算引用。", // 3
		"```",             // 4
		"",                // 5
		"正文引用 B[^b] 和 A[^a]，再引 B[^b]。", // 6
		"",                 // 7
		"[^a]: 定义 A",       // 8
		"[^b]: 定义 B",       // 9
		"[^unused]: 未引用定义", // 10
	}, "\n")

	idx := Parse(src)
	if len(idx.Footnotes) != 2 {
		t.Fatalf("got %d footnotes, want 2: %+v", len(idx.Footnotes), idx.Footnotes)
	}
	if f := idx.Footnotes[0]; f.Label != "b" || f.Number != 1 || f.Source != "定义 B" || f.Line != 9 {
		t.Errorf("footnote[0] = %+v", f)
	}
	if f := idx.Footnotes[1]; f.Label != "a" || f.Number != 2 || f.Source != "定义 A" || f.Line != 8 {
		t.Errorf("footnote[1] = %+v", f)
	}
	if got := idx.Footnotes[0].RefBlock; got != 2 {
		t.Errorf("footnote B RefBlock = %d, want 2", got)
	}
}

func TestHighlightMarks(t *testing.T) {
	cases := []struct{ in, want string }{
		{"这是 ==高亮== 文字", "这是 <mark>高亮</mark> 文字"},
		{"a == b 保持原样", "a == b 保持原样"},
		{"行内 `==代码==` 不变", "行内 `==代码==` 不变"},
		{"==**粗体**== 允许", "<mark>**粗体**</mark> 允许"},
		{"==== 不算", "==== 不算"},
	}
	for _, c := range cases {
		if got := HighlightMarks(c.in); got != c.want {
			t.Errorf("HighlightMarks(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSlug(t *testing.T) {
	cases := []struct{ in, want string }{
		{"锚点 A：短章节", "锚点-a短章节"},
		{"Hello World", "hello-world"},
		{"A/B 测试", "ab-测试"},
	}
	for _, c := range cases {
		if got := Slug(c.in); got != c.want {
			t.Errorf("Slug(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFootnoteRefs(t *testing.T) {
	notes := []Footnote{{Label: "a", Number: 1}, {Label: "b", Number: 2}}
	in := "引用[^a] 与 [^b]，未知[^x]，代码 `[^a]`。"
	want := `引用<a href="#fn-1">¹</a> 与 <a href="#fn-2">²</a>，未知[^x]，代码 ` + "`[^a]`" + `。`
	if got := FootnoteRefs(in, notes); got != want {
		t.Errorf("FootnoteRefs = %q, want %q", got, want)
	}
}

func TestParseFrontmatterFields(t *testing.T) {
	src := "---\ntitle: \"演示\"\nauthor: 测试作者\ndate: 2026-08-18\ntags: [markdown, test]\ndescription: 说明文字\n---"
	m := ParseFrontmatter(src)
	if len(m.Fields) != 5 {
		t.Fatalf("fields = %+v", m.Fields)
	}
	if m.Fields[0].Key != "title" || m.Fields[0].Value != "演示" {
		t.Errorf("fields[0] = %+v", m.Fields[0])
	}
	if m.Fields[4].Key != "description" || m.Fields[4].Value != "说明文字" {
		t.Errorf("fields[4] = %+v", m.Fields[4])
	}
}

func TestParseFrontmatterFieldsKeepOrderAndNesting(t *testing.T) {
	src := "---\nname: unslop\ndescription: Turns UI into a designed interface.\nlicense: CC-BY-4.0\nmetadata:\n  author: Damir Sokolovsky\n  x: https://x.com/heydamir\n  site: https://heydamir.design/unslop\n---"
	m := ParseFrontmatter(src)
	if len(m.Fields) != 4 {
		t.Fatalf("fields = %+v", m.Fields)
	}
	wantKeys := []string{"name", "description", "license", "metadata"}
	for i, key := range wantKeys {
		if m.Fields[i].Key != key {
			t.Errorf("field %d key = %q, want %q", i, m.Fields[i].Key, key)
		}
	}
	if m.Fields[3].Value != "" || len(m.Fields[3].Children) != 3 {
		t.Errorf("metadata = %+v", m.Fields[3])
	}
	if got := m.Fields[3].Children[0]; got.Key != "author" || got.Value != "Damir Sokolovsky" {
		t.Errorf("metadata.author = %+v", got)
	}
}

func TestParseFrontmatterBlockScalar(t *testing.T) {
	src := "---\ndescription: >\n  first line\n  second: line\nname: x\n---"
	m := ParseFrontmatter(src)
	if len(m.Fields) != 2 || m.Fields[0].Key != "description" {
		t.Fatalf("fields = %+v", m.Fields)
	}
	if m.Fields[0].Value != "first line second: line" {
		t.Errorf("description = %q", m.Fields[0].Value)
	}
	if m.Fields[1].Key != "name" || m.Fields[1].Value != "x" {
		t.Errorf("name = %+v", m.Fields[1])
	}
}
