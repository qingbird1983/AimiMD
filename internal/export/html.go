// Package export turns a Markdown document into one shareable HTML file:
// styles are inline and pictures from the document folder are embedded.
package export

import (
	"bytes"
	"encoding/base64"
	stdhtml "html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"aimimd/internal/markdown"
)

// Options bound what one export embeds.
type Options struct {
	// MaxEmbedBytes is the total picture bytes put into the file; default 10 MiB.
	MaxEmbedBytes int64
	// Lang sets <html lang="...">; default "zh-CN".
	Lang string
}

const defaultMaxEmbedBytes = 10 << 20

var goldmarkMarkdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Footnote, extension.Typographer),
)

// HTML renders source to a single HTML document. docPath is the Markdown
// file's path, used to resolve relative pictures.
func HTML(source, docPath, title string) ([]byte, error) {
	return Render(source, docPath, title, Options{})
}

// Render is HTML with options.
func Render(source, docPath, title string, opts Options) ([]byte, error) {
	if opts.MaxEmbedBytes <= 0 {
		opts.MaxEmbedBytes = defaultMaxEmbedBytes
	}
	lang := strings.TrimSpace(opts.Lang)
	if lang == "" {
		lang = "zh-CN"
	}
	fmBlock, body, _ := markdown.SplitFrontmatter(source)
	var rendered bytes.Buffer
	if err := goldmarkMarkdown.Convert([]byte(body), &rendered); err != nil {
		return nil, err
	}
	images := embedImages(rendered.String(), docPath, opts.MaxEmbedBytes)
	if strings.TrimSpace(title) == "" {
		title = strings.TrimSuffix(filepath.Base(docPath), filepath.Ext(docPath))
	}

	var out bytes.Buffer
	out.WriteString("<!doctype html>\n<html lang=\"")
	out.WriteString(stdhtml.EscapeString(lang))
	out.WriteString("\">\n<head>\n<meta charset=\"utf-8\">\n")
	out.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	out.WriteString("<title>")
	out.WriteString(stdhtml.EscapeString(title))
	out.WriteString("</title>\n<style>\n")
	out.WriteString(pageCSS)
	out.WriteString("</style>\n</head>\n<body>\n<main class=\"markdown\">\n")
	out.WriteString(frontmatterHTML(fmBlock))
	out.WriteString(images)
	out.WriteString("\n</main>\n</body>\n</html>\n")
	return out.Bytes(), nil
}

// frontmatterHTML draws the YAML header as the reading page's two-column table.
func frontmatterHTML(block string) string {
	if block == "" {
		return ""
	}
	meta := markdown.ParseFrontmatter(block)
	if len(meta.Fields) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("<table class=\"frontmatter\"><tbody>\n")
	for _, field := range meta.Fields {
		b.WriteString("<tr><th>")
		b.WriteString(stdhtml.EscapeString(field.Key))
		b.WriteString("</th><td>")
		if len(field.Children) > 0 {
			for i, child := range field.Children {
				if i > 0 {
					b.WriteString("<br>")
				}
				b.WriteString("<span class=\"fm-key\">")
				b.WriteString(stdhtml.EscapeString(child.Key))
				b.WriteString("</span> ")
				b.WriteString(stdhtml.EscapeString(child.Value))
			}
		} else {
			b.WriteString(stdhtml.EscapeString(field.Value))
		}
		b.WriteString("</td></tr>\n")
	}
	b.WriteString("</tbody></table>\n")
	return b.String()
}

var imageSrc = regexp.MustCompile(`(<img\b[^>]*?\bsrc=")([^"]+)(")`)

// embedImages replaces local <img> sources with data URIs while the budget lasts.
func embedImages(rendered, docPath string, budget int64) string {
	remaining := budget
	return imageSrc.ReplaceAllStringFunc(rendered, func(tag string) string {
		m := imageSrc.FindStringSubmatch(tag)
		if len(m) != 4 {
			return tag
		}
		uri, size, ok := dataURI(docPath, m[2], remaining)
		if !ok {
			return tag
		}
		remaining -= size
		return m[1] + uri + m[3]
	})
}

func dataURI(docPath, src string, budget int64) (string, int64, bool) {
	src = stdhtml.UnescapeString(strings.TrimSpace(src))
	if src == "" || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "//") {
		return "", 0, false
	}
	u, err := url.Parse(src)
	if err != nil || u.Scheme != "" {
		return "", 0, false
	}
	rel, err := url.PathUnescape(u.Path)
	if err != nil {
		rel = u.Path
	}
	if strings.TrimSpace(docPath) == "" {
		return "", 0, false
	}
	baseDir, err := filepath.Abs(filepath.Dir(docPath))
	if err != nil {
		return "", 0, false
	}
	path := filepath.FromSlash(rel)
	if filepath.IsAbs(path) {
		return "", 0, false
	}
	target, err := filepath.Abs(filepath.Join(baseDir, path))
	if err != nil || !pathWithinDir(target, baseDir) {
		return "", 0, false
	}
	if realBase, err := filepath.EvalSymlinks(baseDir); err == nil {
		realTarget, err := filepath.EvalSymlinks(target)
		if err != nil || !pathWithinDir(realTarget, realBase) {
			return "", 0, false
		}
		target = realTarget
	}
	info, err := os.Stat(target)
	if err != nil || info.IsDir() || info.Size() > budget {
		return "", 0, false
	}
	mime := imageMIME(target)
	if mime == "" {
		return "", 0, false
	}
	data, err := os.ReadFile(target)
	if err != nil || int64(len(data)) > budget {
		return "", 0, false
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), int64(len(data)), true
}

func pathWithinDir(target, dir string) bool {
	rel, err := filepath.Rel(dir, target)
	if err != nil || rel == "." || rel == ".." {
		return false
	}
	if filepath.IsAbs(rel) || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

func imageMIME(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	}
	return ""
}

const pageCSS = `:root { color-scheme: light; }
* { box-sizing: border-box; }
body {
  margin: 0;
  background: #ffffff;
  color: #1d1d1f;
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "Microsoft YaHei", "PingFang SC", sans-serif;
  font-size: 15px;
  line-height: 1.75;
}
.markdown {
  max-width: 720px;
  margin: 0 auto;
  padding: 48px 24px 72px;
}
h1, h2, h3, h4, h5, h6 { line-height: 1.3; margin: 1.6em 0 0.6em; font-weight: 600; }
h1 { font-size: 2em; margin-top: 0; }
h2 { font-size: 1.5em; }
h3 { font-size: 1.25em; }
p, ul, ol, blockquote, table, pre { margin: 0 0 1.1em; }
a { color: #0b66c3; text-decoration: none; }
a:hover { text-decoration: underline; }
img { max-width: 100%; height: auto; }
hr { border: 0; border-top: 1px solid #e5e5e7; margin: 2em 0; }
blockquote { margin-left: 0; padding: 0 0 0 1em; border-left: 3px solid #d4d4d8; color: #52525b; }
code { font-family: "Cascadia Code", Consolas, "SFMono-Regular", monospace; font-size: 0.9em; background: #f4f4f5; padding: 0.15em 0.35em; border-radius: 4px; }
pre { background: #f6f6f7; border: 1px solid #e5e5e7; border-radius: 8px; padding: 14px 16px; overflow-x: auto; }
pre code { background: none; padding: 0; font-size: 0.88em; }
table { width: 100%; border-collapse: collapse; font-size: 0.95em; }
th, td { border: 1px solid #e5e5e7; padding: 8px 12px; text-align: left; }
th { background: #f6f6f7; font-weight: 600; }
.frontmatter { margin-bottom: 2.2em; font-size: 0.88em; }
.frontmatter th { width: 28%; color: #52525b; font-weight: 500; background: #fafafa; }
.fm-key { color: #52525b; }
ul.contains-task-list { list-style: none; padding-left: 0.2em; }
input[type="checkbox"] { margin-right: 0.5em; }
.footnotes { margin-top: 2.5em; font-size: 0.9em; color: #52525b; }
@media print {
  .markdown { max-width: none; padding: 0; }
  a { color: inherit; }
  pre, table, img { page-break-inside: avoid; }
}
`
