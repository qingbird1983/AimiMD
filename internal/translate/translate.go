// Package translate turns one Markdown block into another language through an
// OpenAI-compatible chat completion endpoint. Each block is cached by its
// source, so a second read of the same document sends nothing.
package translate

import (
	"context"
	"strings"
	"unicode/utf8"

	"aimimd/internal/markdown"
)

// Translator is one translation engine: the free endpoint or an LLM.
type Translator interface {
	Translate(ctx context.Context, title, section, source string) (string, error)
}

// LanguageChinese is the target language of this release.
const LanguageChinese = "zh-Hans"

// Engines a translation run can use: the key-free Google endpoint, or an
// OpenAI-compatible LLM.
const (
	EngineFree = "free"
	EngineLLM  = "llm"
)

// PromptVersion is part of every cache key. Bump it whenever systemPrompt
// changes so translations made by an older prompt are not reused.
const PromptVersion = 1

// Defaults prefill the DeepSeek endpoint; both stay editable in Settings.
// DeepSeek's OpenAI-format base URL has no /v1 suffix, and deepseek-flash is
// the current model name (served by DeepSeek-V4.1-Flash-1017).
const (
	DefaultBaseURL = "https://api.deepseek.com"
	DefaultModel   = "deepseek-flash"
)

// Config is one endpoint configuration.
type Config struct {
	BaseURL string
	Model   string
	APIKey  string
}

// Configured reports whether the endpoint has everything it needs.
func (c Config) Configured() bool {
	return strings.TrimSpace(c.BaseURL) != "" &&
		strings.TrimSpace(c.Model) != "" &&
		strings.TrimSpace(c.APIKey) != ""
}

// Translatable reports whether a top-level block carries prose worth sending.
// Code, diagrams, math, rules, raw HTML and front matter are copied through
// untouched; footnote definitions are translated with their labels preserved.
func Translatable(kind markdown.BlockKind) bool {
	switch kind {
	case markdown.KindHeading, markdown.KindParagraph, markdown.KindList,
		markdown.KindQuote, markdown.KindTable, markdown.KindFootnote, markdown.KindOther:
		return true
	}
	return false
}

// Message is one chat message in the OpenAI wire format.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

const systemPrompt = `You translate Markdown into Simplified Chinese for a reading app.
Output only the translation. No explanation, no preamble, no code fence around the answer.
Preserve the Markdown structure exactly: heading levels, list markers and numbering, table rows and pipes, blockquote markers, alert markers such as > [!NOTE], emphasis, and blank lines inside the block.
Keep inline code, fenced code blocks, math ($...$ and $$...$$), image syntax and paths, link destinations, footnote labels such as [^1], and raw HTML unchanged.
Translate only visible prose. Never translate code, URLs, file paths, identifiers, or front matter keys.
Use one consistent Chinese term for the same source term. Keep proper nouns in their original form when no standard Chinese name is common.`

// Prompt builds the system and user messages for one block. title and section
// are context only; empty values are omitted.
func Prompt(title, section, source string) []Message {
	var b strings.Builder
	if title = strings.TrimSpace(title); title != "" {
		b.WriteString("Document title: " + title + "\n")
	}
	if section = strings.TrimSpace(section); section != "" {
		b.WriteString("Current section: " + section + "\n")
	}
	b.WriteString("Translate this Markdown block:\n\n")
	b.WriteString(source)
	return []Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: b.String()},
	}
}

// MaxTokens estimates a response budget for source: Chinese runs roughly two
// tokens per source rune, with headroom for Markdown syntax. A top-level list
// or table can be long, so the ceiling follows the current models' 8k output.
func MaxTokens(source string) int {
	n := utf8.RuneCountInString(source)*2 + 256
	return min(max(n, 512), 8192)
}

// Segment is one block's translation state for the reading view.
type Segment struct {
	Block      markdown.Block
	Source     string
	Translated string
	Failed     bool
}

// NewSegments builds one segment per top-level block. Non-translatable blocks
// start with their original source, so the translated view keeps every block's
// index, kind and level.
func NewSegments(blocks []markdown.Block) []Segment {
	out := make([]Segment, len(blocks))
	for i, b := range blocks {
		seg := Segment{Block: b, Source: b.Source}
		if !Translatable(b.Kind) {
			seg.Translated = b.Source
		}
		out[i] = seg
	}
	return out
}

// Apply records a translated block. Once translated, the view renders it.
func (s *Segment) Apply(text string) {
	if s == nil {
		return
	}
	s.Translated = text
	s.Failed = false
}
