package markdown

import (
	"bytes"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// BlockKind classifies a top-level Markdown block.
type BlockKind string

const (
	KindHeading   BlockKind = "heading"
	KindParagraph BlockKind = "paragraph"
	KindCode      BlockKind = "code"
	KindIndent    BlockKind = "indent"
	KindList      BlockKind = "list"
	KindQuote     BlockKind = "quote"
	KindTable     BlockKind = "table"
	KindRule      BlockKind = "rule"
	KindHTML      BlockKind = "html"
	KindFootnote  BlockKind = "footnote"
	KindOther     BlockKind = "other"
)

// Block represents one top-level Markdown block and its 0-based source line span.
type Block struct {
	Index     int
	StartLine int // 0-based, inclusive
	EndLine   int // 0-based, inclusive
	Kind      BlockKind
	Level     int    // 1..6 for headings, 0 otherwise
	Title     string // plain text title for headings
	Source    string // raw markdown slice for per-block preview rendering
}

// Heading is an entry in the document outline linked to its block and source line.
type Heading struct {
	BlockIndex int
	Line       int
	Level      int
	Title      string
}

// Index holds the parsed block index, outline, and text statistics of a document.
type Index struct {
	Blocks    []Block
	Headings  []Heading
	LineCount int
	WordCount int
	CharCount int
}

var parser = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Footnote),
)

// Parse splits a Markdown source string into indexed top-level blocks, headings,
// and basic writing statistics. Line endings are normalized internally without
// altering 0-based line numbers.
func Parse(src string) Index {
	if src == "" {
		return Index{}
	}
	norm := normalizeNewlines(src)
	words, chars := countWordsAndChars(norm)
	rawLines := strings.Split(norm, "\n")
	lineCount := len(rawLines)

	if strings.TrimSpace(norm) == "" {
		return Index{
			LineCount: lineCount,
			WordCount: words,
			CharCount: chars,
		}
	}

	starts := lineStarts(norm)
	lines := strings.Split(strings.TrimSuffix(norm, "\n"), "\n")
	srcBytes := []byte(norm)
	root := parser.Parser().Parse(text.NewReader(srcBytes))

	var seq, extra []parsedItem
	for n := root.FirstChild(); n != nil; n = n.NextSibling() {
		if list, ok := n.(*east.FootnoteList); ok {
			for c := list.FirstChild(); c != nil; c = c.NextSibling() {
				it := itemOf(srcBytes, c)
				extra = append(extra, it)
			}
			continue
		}
		seq = append(seq, itemOf(srcBytes, n))
	}

	// Nodes without recorded lines (thematic breaks, empty fenced code blocks)
	// are located by scanning source lines between their positioned neighbours.
	for i := range seq {
		if seq[i].first >= 0 {
			continue
		}
		lo, hi := 0, len(norm)
		for j := i - 1; j >= 0; j-- {
			if seq[j].first >= 0 {
				lo = seq[j].first + 1
				break
			}
		}
		for j := i + 1; j < len(seq); j++ {
			if seq[j].first >= 0 {
				hi = seq[j].first
				break
			}
		}
		startLine := max(0, lineOf(starts, lo))
		for line := startLine; line < len(lines) && starts[line] < hi; line++ {
			at := starts[line]
			if at < lo {
				continue
			}
			if seq[i].kind == KindRule && isRule(lines[line]) {
				seq[i].first = at
				break
			}
			if seq[i].kind == KindCode && isFenceStart(lines[line]) {
				seq[i].first = at
				break
			}
		}
	}

	items := append(seq, extra...)
	for i := range items {
		if items[i].first < 0 {
			continue
		}
		line := lineOf(starts, items[i].first)
		// For non-empty fenced code blocks, goldmark's lines start after the opening fence.
		if items[i].kind == KindCode && line > 0 && !isFenceStart(lines[line]) && isFenceStart(lines[line-1]) {
			items[i].first = starts[line-1]
		}
	}

	sort.SliceStable(items, func(i, j int) bool { return items[i].first < items[j].first })

	blocks := make([]Block, 0, len(items))
	prev := -1
	for _, it := range items {
		if it.first < 0 {
			continue
		}
		start := lineOf(starts, it.first)
		for start <= prev || (start < len(lines) && strings.TrimSpace(lines[start]) == "") {
			start++
		}
		if start >= len(lines) {
			break
		}
		blocks = append(blocks, Block{
			Index:     len(blocks),
			StartLine: start,
			Kind:      it.kind,
			Level:     it.level,
			Title:     it.title,
		})
		prev = start
	}

	headings := make([]Heading, 0)
	for i := range blocks {
		if i+1 < len(blocks) {
			blocks[i].EndLine = blocks[i+1].StartLine - 1
		} else {
			blocks[i].EndLine = len(lines) - 1
		}
		end := min(blocks[i].EndLine+1, len(lines))
		blocks[i].Source = strings.TrimRight(strings.Join(lines[blocks[i].StartLine:end], "\n"), "\n")
		if blocks[i].Kind == KindHeading {
			headings = append(headings, Heading{
				BlockIndex: blocks[i].Index,
				Line:       blocks[i].StartLine,
				Level:      blocks[i].Level,
				Title:      blocks[i].Title,
			})
		}
	}

	return Index{
		Blocks:    blocks,
		Headings:  headings,
		LineCount: lineCount,
		WordCount: words,
		CharCount: chars,
	}
}

// BlockForLine returns the block index containing the 0-based source line,
// or -1 if the index has no blocks.
func (idx Index) BlockForLine(line int) int {
	n := len(idx.Blocks)
	if n == 0 {
		return -1
	}
	if line <= idx.Blocks[0].StartLine {
		return 0
	}
	pos := sort.Search(n, func(i int) bool {
		return idx.Blocks[i].StartLine > line
	}) - 1
	if pos < 0 {
		return 0
	}
	if pos >= n {
		return n - 1
	}
	return pos
}

// LineForBlock returns the 0-based starting source line of blockIdx,
// clamping out-of-range indices safely.
func (idx Index) LineForBlock(blockIdx int) int {
	n := len(idx.Blocks)
	if n == 0 {
		return 0
	}
	if blockIdx < 0 {
		return idx.Blocks[0].StartLine
	}
	if blockIdx >= n {
		return idx.Blocks[n-1].StartLine
	}
	return idx.Blocks[blockIdx].StartLine
}

// ActiveHeadingForLine returns the index into idx.Headings for the heading
// active at the given 0-based source line, or -1 if before the first heading.
func (idx Index) ActiveHeadingForLine(line int) int {
	n := len(idx.Headings)
	if n == 0 {
		return -1
	}
	pos := sort.Search(n, func(i int) bool {
		return idx.Headings[i].Line > line
	}) - 1
	return pos
}

// ActiveHeadingForBlock returns the index into idx.Headings for the heading
// active at the given block index, or -1 if before the first heading.
func (idx Index) ActiveHeadingForBlock(blockIdx int) int {
	n := len(idx.Headings)
	if n == 0 {
		return -1
	}
	pos := sort.Search(n, func(i int) bool {
		return idx.Headings[i].BlockIndex > blockIdx
	}) - 1
	return pos
}

// CardSnippet extracts a clean short preview for library document cards.
func CardSnippet(src string, maxLines int, maxChars int) string {
	if maxLines <= 0 {
		maxLines = 4
	}
	if maxChars <= 0 {
		maxChars = 180
	}
	norm := normalizeNewlines(src)
	lines := strings.Split(norm, "\n")

	// Skip YAML frontmatter when present at the very top of the file.
	start := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			t := strings.TrimSpace(lines[i])
			if t == "---" || t == "..." {
				start = i + 1
				break
			}
		}
	}

	var out []string
	totalChars := 0
	inFence := false
	for i := start; i < len(lines) && len(out) < maxLines; i++ {
		trimmed := strings.TrimSpace(lines[i])
		if isFenceStart(trimmed) {
			inFence = !inFence
			continue
		}
		if trimmed == "" || isRule(trimmed) {
			continue
		}
		clean := trimmed
		if !inFence {
			clean = stripMarkdownPrefix(clean)
		}
		clean = strings.TrimSpace(clean)
		if clean == "" {
			continue
		}
		runes := []rune(clean)
		rem := maxChars - totalChars
		if rem <= 0 {
			break
		}
		if len(runes) > rem {
			if rem > 1 {
				clean = string(runes[:rem-1]) + "…"
			} else {
				clean = "…"
			}
			out = append(out, clean)
			break
		}
		out = append(out, clean)
		totalChars += len(runes)
	}
	return strings.Join(out, "\n")
}

func stripMarkdownPrefix(s string) string {
	// Leading heading markers.
	if strings.HasPrefix(s, "#") {
		s = strings.TrimLeft(s, "#")
		s = strings.TrimSpace(s)
	}
	// Leading blockquote markers.
	for strings.HasPrefix(s, ">") {
		s = strings.TrimSpace(strings.TrimPrefix(s, ">"))
	}
	// Checkbox task list prefix.
	for _, prefix := range []string{"- [ ] ", "- [x] ", "- [X] ", "* [ ] ", "* [x] ", "* [X] "} {
		if strings.HasPrefix(s, prefix) {
			s = strings.TrimPrefix(s, prefix)
			break
		}
	}
	// Simple emphasis markers.
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "~~", "")
	s = strings.ReplaceAll(s, "`", "")
	return s
}

type parsedItem struct {
	first int
	kind  BlockKind
	level int
	title string
}

func normalizeNewlines(s string) string {
	if !strings.ContainsRune(s, '\r') {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func lineStarts(src string) []int {
	out := []int{0}
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			out = append(out, i+1)
		}
	}
	if len(out) > 1 && out[len(out)-1] == len(src) {
		out = out[:len(out)-1]
	}
	return out
}

func lineOf(starts []int, offset int) int {
	return sort.Search(len(starts), func(i int) bool { return starts[i] > offset }) - 1
}

func isRule(line string) bool {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return false
	}
	trimmed = strings.TrimRight(trimmed, " \t\r")
	if len(trimmed) < 3 {
		return false
	}
	mark := trimmed[0]
	if mark != '-' && mark != '*' && mark != '_' {
		return false
	}
	n := 0
	for i := 0; i < len(trimmed); i++ {
		switch trimmed[i] {
		case mark:
			n++
		case ' ', '\t':
		default:
			return false
		}
	}
	return n >= 3
}

func isFenceStart(line string) bool {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return false
	}
	return strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
}

func locate(n ast.Node) int {
	first := -1
	var visit func(ast.Node)
	visit = func(node ast.Node) {
		if node.Type() == ast.TypeInline {
			return
		}
		if l := node.Lines(); l != nil && l.Len() > 0 {
			f := l.At(0).Start - l.At(0).Padding
			if f < 0 {
				f = 0
			}
			if first < 0 || f < first {
				first = f
			}
		}
		for c := node.FirstChild(); c != nil; c = c.NextSibling() {
			visit(c)
		}
	}
	visit(n)
	return first
}

func itemOf(src []byte, n ast.Node) parsedItem {
	it := parsedItem{
		first: locate(n),
		kind:  kindOf(n),
	}
	if h, ok := n.(*ast.Heading); ok {
		it.level = h.Level
		it.title = headingTitle(src, h)
	}
	return it
}

func kindOf(n ast.Node) BlockKind {
	switch n.Kind() {
	case ast.KindHeading:
		return KindHeading
	case ast.KindParagraph:
		return KindParagraph
	case ast.KindFencedCodeBlock:
		return KindCode
	case ast.KindCodeBlock:
		return KindIndent
	case ast.KindList:
		return KindList
	case ast.KindBlockquote:
		return KindQuote
	case east.KindTable:
		return KindTable
	case ast.KindThematicBreak:
		return KindRule
	case ast.KindHTMLBlock:
		return KindHTML
	case east.KindFootnote:
		return KindFootnote
	default:
		return KindOther
	}
}

// headingTitle extracts plain text from a heading's inline children so outline
// labels show readable text without Markdown syntax noise.
func headingTitle(src []byte, h *ast.Heading) string {
	var b bytes.Buffer
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		switch node := n.(type) {
		case *ast.Text:
			b.Write(node.Segment.Value(src))
			if node.SoftLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(node.Value)
		case *ast.CodeSpan:
			for c := node.FirstChild(); c != nil; c = c.NextSibling() {
				walk(c)
			}
			return
		}
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			walk(c)
		}
	}
	walk(h)
	title := strings.TrimSpace(b.String())
	if title != "" {
		return title
	}
	// Fallback to raw heading lines if inline AST was empty.
	for i := 0; i < h.Lines().Len(); i++ {
		seg := h.Lines().At(i)
		b.Write(seg.Value(src))
	}
	return strings.TrimSpace(b.String())
}

// countWordsAndChars counts words (each CJK ideograph counts as 1 word, each
// contiguous Latin/digit token counts as 1 word) and non-newline runes.
func countWordsAndChars(s string) (words int, chars int) {
	inWord := false
	for _, r := range s {
		if r != '\n' && r != '\r' {
			chars++
		}
		if isCJK(r) {
			words++
			inWord = false
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				words++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	if chars == 0 && len(s) > 0 {
		chars = utf8.RuneCountInString(s)
	}
	return words, chars
}

func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Hangul, r)
}
