package markdown

import (
	"bytes"
	"regexp"
	"sort"
	"strconv"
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
	KindHeading     BlockKind = "heading"
	KindParagraph   BlockKind = "paragraph"
	KindCode        BlockKind = "code"
	KindIndent      BlockKind = "indent"
	KindList        BlockKind = "list"
	KindQuote       BlockKind = "quote"
	KindTable       BlockKind = "table"
	KindRule        BlockKind = "rule"
	KindHTML        BlockKind = "html"
	KindFootnote    BlockKind = "footnote"
	KindFrontmatter BlockKind = "frontmatter"
	KindOther       BlockKind = "other"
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

// Footnote is one referenced footnote definition, in first-reference order.
type Footnote struct {
	Label    string
	Number   int    // 1-based reference order
	Source   string // definition body without the "[^label]:" prefix
	Line     int    // 0-based definition line
	RefBlock int    // block index of the first reference, -1 if none
}

// Index holds the parsed block index, outline, and text statistics of a document.
type Index struct {
	Blocks    []Block
	Headings  []Heading
	Footnotes []Footnote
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

	// Front matter is masked before parsing so its "---" lines are not read as
	// a rule and setext heading; the mask keeps every line index in place.
	parsed := norm
	fmEnd, hasFM := frontmatterEnd(strings.Split(norm, "\n"))
	if hasFM {
		masked := strings.Split(norm, "\n")
		for i := 0; i <= fmEnd && i < len(masked); i++ {
			masked[i] = ""
		}
		parsed = strings.Join(masked, "\n")
	}
	starts = lineStarts(parsed)
	srcBytes := []byte(parsed)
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

	if hasFM {
		blocks = append([]Block{{
			Kind:      KindFrontmatter,
			StartLine: 0,
			EndLine:   fmEnd,
		}}, blocks...)
	}

	headings := make([]Heading, 0)
	for i := range blocks {
		blocks[i].Index = i
		if i+1 < len(blocks) {
			blocks[i].EndLine = blocks[i+1].StartLine - 1
		} else {
			blocks[i].EndLine = len(lines) - 1
		}
		if blocks[i].Kind == KindFrontmatter {
			blocks[i].Source = strings.Join(lines[:min(fmEnd+1, len(lines))], "\n")
		} else {
			end := min(blocks[i].EndLine+1, len(lines))
			blocks[i].Source = strings.TrimRight(strings.Join(lines[blocks[i].StartLine:end], "\n"), "\n")
		}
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
		Footnotes: ExtractFootnotes(blocks),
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

// frontmatterEnd returns the 0-based index of the closing "---" or "..."
// line when the document opens with YAML front matter.
func frontmatterEnd(lines []string) (int, bool) {
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return 0, false
	}
	for i := 1; i < len(lines); i++ {
		if t := strings.TrimSpace(lines[i]); t == "---" || t == "..." {
			return i, true
		}
	}
	return 0, false
}

var footnoteRefPattern = regexp.MustCompile(`\[\^([^\]\s]+)\]`)

type footnoteDef struct {
	label string
	body  string
	line  int
}

// ExtractFootnotes numbers the definitions that are actually referenced, in
// the order their first reference appears, and drops unreferenced ones.
func ExtractFootnotes(blocks []Block) []Footnote {
	defs := make(map[string]footnoteDef)
	for _, b := range blocks {
		if b.Kind != KindFootnote {
			continue
		}
		for _, d := range parseFootnoteDefs(b) {
			if _, dup := defs[d.label]; !dup {
				defs[d.label] = d
			}
		}
	}
	if len(defs) == 0 {
		return nil
	}

	numbers := make(map[string]int)
	refBlocks := make(map[string]int)
	var order []string
	for _, b := range blocks {
		if b.Kind == KindFootnote || b.Kind == KindCode || b.Kind == KindIndent {
			continue
		}
		for _, m := range footnoteRefPattern.FindAllStringSubmatch(b.Source, -1) {
			label := m[1]
			if _, defined := defs[label]; !defined {
				continue
			}
			if _, seen := numbers[label]; seen {
				continue
			}
			numbers[label] = len(order) + 1
			refBlocks[label] = b.Index
			order = append(order, label)
		}
	}

	out := make([]Footnote, 0, len(order))
	for _, label := range order {
		def := defs[label]
		out = append(out, Footnote{
			Label:    label,
			Number:   numbers[label],
			Source:   def.body,
			Line:     def.line,
			RefBlock: refBlocks[label],
		})
	}
	return out
}

// parseFootnoteDefs reads the "[^label]: body" definitions inside one block.
// Consecutive definitions without blank lines share a single block.
func parseFootnoteDefs(b Block) []footnoteDef {
	lines := strings.Split(b.Source, "\n")
	out := make([]footnoteDef, 0, 1)
	cur := -1
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[^") {
			if end := strings.Index(t, "]"); end > 2 && strings.HasPrefix(t[end:], "]:") {
				label := t[2:end]
				out = append(out, footnoteDef{
					label: label,
					body:  strings.TrimSpace(strings.TrimPrefix(t, "[^"+label+"]:")),
					line:  b.StartLine + i,
				})
				cur = len(out) - 1
				continue
			}
		}
		if cur >= 0 && (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")) {
			next := strings.TrimSpace(line)
			if out[cur].body == "" {
				out[cur].body = next
			} else {
				out[cur].body += "\n" + next
			}
		}
	}
	return out
}

// HighlightMarks turns "==text==" into "<mark>text</mark>" outside inline
// code. The markers must hug non-space text so "a == b" stays literal.
func HighlightMarks(src string) string {
	if !strings.Contains(src, "==") {
		return src
	}
	var b strings.Builder
	for i := 0; i < len(src); {
		if src[i] == '`' {
			j := i + 1
			for j < len(src) && src[j] != '`' {
				j++
			}
			if j < len(src) {
				j++
			}
			b.WriteString(src[i:j])
			i = j
			continue
		}
		if i+1 < len(src) && src[i] == '=' && src[i+1] == '=' {
			end := -1
			for j := i + 2; j+1 < len(src); j++ {
				if src[j] == '=' && src[j+1] == '=' {
					end = j
					break
				}
			}
			if end > i+2 && !isSpaceByte(src[i+2]) && !isSpaceByte(src[end-1]) {
				b.WriteString("<mark>")
				b.WriteString(src[i+2 : end])
				b.WriteString("</mark>")
				i = end + 2
				continue
			}
		}
		b.WriteByte(src[i])
		i++
	}
	return b.String()
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// superscript writes n in Unicode superscript digits so a footnote marker
// reads as one without a font's sup baseline support.
func superscript(n int) string {
	digits := []rune("⁰¹²³⁴⁵⁶⁷⁸⁹")
	if n <= 0 {
		return string(digits[0])
	}
	var out []rune
	for n > 0 {
		out = append([]rune{digits[n%10]}, out...)
		n /= 10
	}
	return string(out)
}

// FootnoteRefs replaces "[^label]" with a superscript link to the footnote,
// leaving inline code untouched. Unknown labels stay as written.
func FootnoteRefs(src string, notes []Footnote) string {
	if !strings.Contains(src, "[^") {
		return src
	}
	numbers := make(map[string]int, len(notes))
	for _, n := range notes {
		numbers[n.Label] = n.Number
	}
	var b strings.Builder
	for i := 0; i < len(src); {
		if src[i] == '`' {
			j := i + 1
			for j < len(src) && src[j] != '`' {
				j++
			}
			if j < len(src) {
				j++
			}
			b.WriteString(src[i:j])
			i = j
			continue
		}
		if strings.HasPrefix(src[i:], "[^") {
			if end := strings.IndexByte(src[i+2:], ']'); end >= 0 {
				label := src[i+2 : i+2+end]
				if n, ok := numbers[label]; ok {
					b.WriteString(`<a href="#fn-`)
					b.WriteString(strconv.Itoa(n))
					b.WriteString(`">`)
					b.WriteString(superscript(n))
					b.WriteString(`</a>`)
					i += 2 + end + 1
					continue
				}
			}
		}
		b.WriteByte(src[i])
		i++
	}
	return b.String()
}

// KeyValue is one extra key of the YAML front matter.
type KeyValue struct {
	Key   string
	Value string
}

// FrontmatterField is one top-level front matter entry in source order. A
// section such as "metadata:" has an empty Value and its nested keys in
// Children.
type FrontmatterField struct {
	Key      string
	Value    string
	Children []KeyValue
}

// FrontmatterMeta is the part of YAML front matter the reading card shows.
type FrontmatterMeta struct {
	Title  string
	Author string
	Date   string
	Tags   string
	Extra  []KeyValue
	// Fields keeps every top-level entry in the order the document wrote
	// them, which the reading card shows as a table.
	Fields []FrontmatterField
}

// ParseFrontmatter reads the simple "key: value" lines of a front matter
// block, keeping the document's order and one level of nested keys such as
// "metadata:" -> "author: ...". Deeper nesting and flow mappings are left
// out rather than guessed at.
func ParseFrontmatter(src string) FrontmatterMeta {
	var m FrontmatterMeta
	last := -1
	block := false
	for _, line := range strings.Split(src, "\n") {
		raw := strings.TrimRight(line, " \t\r")
		t := strings.TrimSpace(raw)
		if t == "" || strings.HasPrefix(t, "#") || t == "---" || t == "..." {
			continue
		}
		nested := strings.HasPrefix(raw, " ") || strings.HasPrefix(raw, "\t")
		if nested && last >= 0 && block {
			// YAML's block scalar: every indented line belongs to the value.
			m.Fields[last].Value = joinFrontmatterValue(m.Fields[last].Value, t)
			continue
		}
		key, val, ok := strings.Cut(t, ":")
		if !ok {
			// A long value's continuation line.
			if nested && last >= 0 {
				m.Fields[last].Value = joinFrontmatterValue(m.Fields[last].Value, t)
			}
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if nested && last >= 0 {
			m.Fields[last].Children = append(m.Fields[last].Children, KeyValue{Key: key, Value: val})
			continue
		}
		// YAML's block scalar indicator says the value follows on indented lines.
		block = val == ">" || val == "|" || val == ">-" || val == "|-" || val == ">+" || val == "|+"
		if block {
			val = ""
		}
		last = len(m.Fields)
		m.Fields = append(m.Fields, FrontmatterField{Key: key, Value: val})
		if block {
			continue
		}
		lower := strings.ToLower(key)
		switch lower {
		case "title":
			m.Title = val
		case "author":
			m.Author = val
		case "date":
			m.Date = val
		case "tags":
			m.Tags = strings.TrimSpace(strings.Trim(strings.TrimSuffix(strings.TrimPrefix(val, "["), "]"), `"'`))
		default:
			if key != "" && val != "" {
				m.Extra = append(m.Extra, KeyValue{Key: key, Value: val})
			}
		}
	}
	return m
}

// joinFrontmatterValue adds one continuation line to a folded value.
func joinFrontmatterValue(value, line string) string {
	if value == "" {
		return line
	}
	return value + " " + line
}

// Slug is the heading anchor form used by Markdown renderers: lowercase,
// spaces and punctuation collapsed to single hyphens.
func Slug(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			dash = false
		case r == ' ' || r == '-' || r == '_':
			if b.Len() > 0 && !dash {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.TrimRight(b.String(), "-")
}
