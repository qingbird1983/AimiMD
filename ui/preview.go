package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	diagram "github.com/nsgo-dev/nsgo-diagram"
	formula "github.com/nsgo-dev/nsgo-formula"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/base/textview/highlight"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/markdown"
	"aimimd/locales"
)

// PreviewPane renders the active Markdown document as a virtualized list of
// top-level blocks (one row per block, plan §5.2) centered at the configured
// reading column width, with Chroma syntax highlighting and Quiet.md typography.
func PreviewPane(cx *core.Scope, st *AppState) core.Node {
	return previewPane(cx, st,
		func() []markdown.Block { return st.DocIndex.Get().Blocks },
		func() []markdown.Footnote { return st.DocIndex.Get().Footnotes },
		true)
}

// TranslatePreviewPane shows the translated layer with the same row rendering,
// while scroll tracking stays off so the source position is not overwritten.
func TranslatePreviewPane(cx *core.Scope, st *AppState) core.Node {
	return previewPane(cx, st,
		func() []markdown.Block { return translatedBlocks(st.TranslateSegments.Get()) },
		func() []markdown.Footnote { return st.TranslatedNotes.Get() },
		false)
}

func previewPane(cx *core.Scope, st *AppState,
	blocksOf func() []markdown.Block, notesOf func() []markdown.Footnote, syncScroll bool) core.Node {
	colors := nsui.ColorsOf(cx)
	hl := highlight.New(cx)

	blocks := core.NewMemoFunc(cx, blocksOf, func(a, b []markdown.Block) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i].Source != b[i].Source || a[i].StartLine != b[i].StartLine || a[i].Kind != b[i].Kind {
				return false
			}
		}
		return true
	})

	tvOptions := textview.Options{
		NoMath:      false,
		NoAlerts:    false,
		Frontmatter: true,
	}

	var onViewable func(core.ViewableItems)
	var onScroll func(core.ScrollEvent)
	if syncScroll {
		onViewable = st.OnPreviewVisible
		onScroll = func(core.ScrollEvent) { st.OnPreviewScroll() }
	}

	styleOf := func(part textview.Part) core.Style {
		s := st.Settings.Get()
		fs := core.Points(s.FontSize)
		lh := core.Points(float64(s.FontSize) * s.LineHeight)
		codeFS := fs * 0.88
		linkCol := LinkColor(cx)

		switch part {
		case textview.PartRoot:
			return core.Style{
				FontSize:   fs,
				LineHeight: lh,
				Color:      colors.Text(),
				Gap:        12,
			}
		case textview.PartParagraph:
			return core.Style{
				FontSize:   fs,
				LineHeight: lh,
			}
		case textview.PartHeading1:
			return core.Style{
				FontSize:   fs * 1.8,
				LineHeight: fs * 2.3,
				FontWeight: core.FontWeightSemibold,
				Color:      colors.Text(),
				Margin:     core.Edges{Top: 16, Bottom: 8},
			}
		case textview.PartHeading2:
			return core.Style{
				FontSize:   fs * 1.45,
				LineHeight: fs * 1.9,
				FontWeight: core.FontWeightSemibold,
				Color:      colors.Text(),
				Margin:     core.Edges{Top: 16, Bottom: 4},
			}
		case textview.PartHeading3:
			return core.Style{
				FontSize:   fs * 1.2,
				LineHeight: fs * 1.6,
				FontWeight: core.FontWeightSemibold,
				Color:      colors.Text(),
				Margin:     core.Edges{Top: 12, Bottom: 4},
			}
		case textview.PartHeading4, textview.PartHeading5, textview.PartHeading6:
			return core.Style{
				FontSize:   fs * 1.05,
				LineHeight: lh,
				FontWeight: core.FontWeightMedium,
				Color:      colors.Text(),
				Margin:     core.Edges{Top: 8, Bottom: 4},
			}
		case textview.PartLink:
			return core.Style{
				Color:               linkCol,
				TextDecoration:      core.TextDecorationUnderline,
				TextDecorationColor: linkCol.Faded(0.35),
			}
		case textview.PartBlockquote:
			return core.Style{
				Borders:      core.Edges{Left: 2},
				BorderColors: core.EdgeColors{Left: colors.FieldBorder()},
				Color:        colors.Muted(),
				Padding:      core.Edges{Left: 16, Top: 4, Bottom: 4},
			}
		case textview.PartCodeBlock:
			return core.Style{
				Background:   colors.Inset(),
				BorderColor:  colors.Border(),
				BorderWidth:  1,
				CornerRadius: 8,
			}
		case textview.PartCodeBlockCode:
			return core.Style{
				FontSize:   codeFS,
				LineHeight: fs * 1.45,
				Color:      colors.Code(),
			}
		case textview.PartCode:
			return core.Style{
				FontSize:     codeFS,
				Background:   colors.Inset(),
				BorderWidth:  1,
				BorderColor:  colors.Line(),
				Color:        colors.Code(),
				CornerRadius: 4,
				Padding:      core.Symmetric(2, 6),
			}
		case textview.PartTaskMarker:
			return core.Style{
				Width:        core.Pt(fs),
				Height:       core.Pt(fs),
				Margin:       core.Edges{Top: (lh - fs) / 2},
				CornerRadius: 4,
				BorderWidth:  1,
				BorderColor:  colors.FieldBorder(),
				Background:   colors.Field(),
			}
		case textview.PartTaskMarkerChecked:
			return core.Style{
				Background:  colors.Accent(),
				BorderColor: colors.Accent(),
				Color:       colors.OnAccent(),
			}
		case textview.PartTaskDone:
			return core.Style{
				Color:          colors.Faint(),
				TextDecoration: core.TextDecorationNone,
			}
		case textview.PartMark:
			return core.Style{
				Background:   nsui.Alpha(LinkColor(cx), 0.16),
				CornerRadius: 3,
				Padding:      core.Symmetric(0, 2),
			}
		case textview.PartRule:
			return core.Style{
				Height:     core.Pt(1),
				Background: colors.Line(),
				Margin:     core.Symmetric(16, 0),
			}
		case textview.PartTable:
			return core.Style{
				Width:        core.Pct(100),
				Margin:       core.Edges{Top: 10, Bottom: 10},
				BorderWidth:  1,
				BorderColor:  colors.Line(),
				CornerRadius: 8,
				Overflow:     core.Hidden,
			}
		case textview.PartTableRow:
			return core.Style{
				Borders:      core.Edges{Bottom: 1},
				BorderColors: core.EdgeColors{Bottom: colors.Line()},
			}
		case textview.PartTableHead:
			return core.Style{Background: colors.Inset()}
		case textview.PartTableCell:
			return core.Style{
				Padding: core.Symmetric(7, 12),
				Color:   colors.Text(),
			}
		case textview.PartTableHeaderCell:
			return core.Style{
				FontWeight: core.FontWeightMedium,
				Color:      colors.Muted(),
			}
		default:
			return core.Style{}
		}
	}

	emptyView := core.View{
		TestID: "preview-empty",
		Style: core.Style{
			FlexGrow:       1,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(48),
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return locales.EmptyDocHint(cx) },
				StyleFunc: func() core.Style {
					return core.Style{FontSize: 14, Color: colors.Muted()}
				},
			},
		},
	}

	return core.View{
		TestID: "preview-pane",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background()}
		},
		Children: []core.Node{
			core.List{
				TestID: "doc-preview",
				Ref:    &st.PreviewListRef,
				Key:    func(i int) any { return [2]int{st.DocLoadSeq.Get(), i} },
				Count: func() int {
					n := len(blocks.Get())
					if len(notesOf()) > 0 {
						n++
					}
					return n
				},
				EstimatedSize: 56,
				Empty:         emptyView,
				Header: core.Dynamic(func(cx *core.Scope) core.Node {
					list := blocks.Get()
					if len(list) > 0 && list[0].Kind == markdown.KindFrontmatter {
						return st.frontmatterBlock(cx, list[0])
					}
					return core.View{Style: core.Style{Height: core.Pt(20), FlexShrink: core.Shrink(0)}}
				}),
				Footer: core.View{
					Style: core.Style{Height: core.Pt(32), FlexShrink: core.Shrink(0)},
				},
				OnViewableItemsChange: onViewable,
				OnScroll:              onScroll,
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					MinHeight:  core.Pt(0),
				},
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					blockAt := func() (markdown.Block, bool) {
						list := blocks.Get()
						i := row.Index()
						if i < 0 || i >= len(list) {
							return markdown.Block{}, false
						}
						return list[i], true
					}
					isDiagram := func() bool {
						b, ok := blockAt()
						return ok && b.Kind == markdown.KindCode && blockLanguage(b) == "mermaid"
					}
					isMath := func() bool {
						b, ok := blockAt()
						if !ok {
							return false
						}
						_, ok = mathBody(b)
						return ok
					}
					empty := func(*core.Scope) core.Node { return core.View{} }
					textNode := func(cx *core.Scope) core.Node {
						return nsui.TextView{
							TestID: "preview-block",
							MarkdownFunc: func() string {
								list := blocks.Get()
								notes := notesOf()
								j := row.Index()
								if j == len(list) && len(notes) > 0 {
									return footnoteSource(locales.For(cx).FootnotesTitle(), notes)
								}
								if j < 0 || j >= len(list) {
									return ""
								}
								b := list[j]
								if b.Kind == markdown.KindFootnote || b.Kind == markdown.KindFrontmatter {
									return ""
								}
								src := markdown.HighlightMarks(b.Source)
								if b.Kind == markdown.KindTable {
									src = fitTableImages(src, st.Settings.Get().PageWidth)
								}
								return markdown.FootnoteRefs(src, notes)
							},
							Options:     tvOptions,
							StyleOf:     styleOf,
							Highlighter: hl,
							Selectable:  true,
							OpenLinks:   false,
							OnLinkPress: func(e textview.LinkPressEvent) { st.HandleLink(e.URL) },
							// formula.Plugin renders inline math; diagram.Plugin catches
							// mermaid blocks whose info string carries parameters, which
							// the row-level isDiagram check does not match.
							Plugins: []textview.Plugin{formula.Plugin(), diagram.Plugin()},
							RenderImage: func(cx *core.Scope, im textview.Image) core.Node {
								return st.renderImage(cx, im)
							},
							CodeBlockActions:      []textview.CodeAction{{ID: textview.CopyAction, Label: locales.CopyCode(cx)}},
							RenderCodeBlockAction: codeBlockAction,
							Search:                st.PreviewSearch,
						}
					}
					diagramNode := func(cx *core.Scope) core.Node {
						return diagram.View{
							SourceFunc: func() string {
								b, ok := blockAt()
								if !ok {
									return ""
								}
								return codeBody(b)
							},
							FontSize:   core.Points(st.Settings.Get().FontSize),
							Style:      core.Style{AlignSelf: core.AlignCenter},
							TestID:     "preview-diagram",
							ErrorStyle: core.Style{FontFamily: core.FontMonospace, FontSize: core.Points(12)},
						}
					}
					mathNode := func(cx *core.Scope) core.Node {
						return formula.View{
							SourceFunc: func() string {
								b, ok := blockAt()
								if !ok {
									return ""
								}
								tex, _ := mathBody(b)
								return tex
							},
							Display: true,
							TestID:  "preview-math",
							Style: core.Style{
								FontSize:  core.Points(st.Settings.Get().FontSize),
								AlignSelf: core.AlignCenter,
							},
						}
					}
					return core.View{
						Style: core.Style{
							Width:      core.Pct(100),
							AlignItems: core.AlignCenter,
						},
						Children: []core.Node{
							core.View{
								StyleFunc: func() core.Style { return readerColumn(st) },
								Children: []core.Node{
									core.Show{When: isDiagram, Then: diagramNode, Else: empty},
									core.Show{When: isMath, Then: mathNode, Else: empty},
									core.Show{
										When: func() bool { return !isDiagram() && !isMath() },
										Then: textNode,
										Else: empty,
									},
								},
							},
						},
					}
				},
			},
		},
	}
}

// codeBlockAction draws the copy button over a code block: one quiet glyph
// that turns into a check while the copied code is on the clipboard.
func codeBlockAction(cx *core.Scope, a textview.CodeBlockAction) core.Node {
	colors := nsui.ColorsOf(cx)
	tint := func() core.Color { return colors.Muted() }
	return core.Show{
		When: a.Done,
		Then: func(cx *core.Scope) core.Node { return nsui.Icon(lucide.Check, 14, tint) },
		Else: func(cx *core.Scope) core.Node { return nsui.Icon(lucide.Copy, 14, tint) },
	}
}

// blockLanguage is a fenced code block's info string, lowercased.
func blockLanguage(b markdown.Block) string {
	if b.Kind != markdown.KindCode {
		return ""
	}
	first := strings.TrimSpace(strings.SplitN(b.Source, "\n", 2)[0])
	first = strings.TrimLeft(first, "`~")
	return strings.ToLower(strings.TrimSpace(first))
}

// codeBody is a fenced block's source without its fence lines.
func codeBody(b markdown.Block) string {
	lines := strings.Split(b.Source, "\n")
	if len(lines) < 2 {
		return ""
	}
	end := len(lines) - 1
	if t := strings.TrimSpace(lines[end]); strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
		end--
	}
	if end < 1 {
		return ""
	}
	return strings.Join(lines[1:end+1], "\n")
}

// mathBody returns a display formula's TeX when the block is only a
// $$...$$ or \[...\] formula.
func mathBody(b markdown.Block) (string, bool) {
	s := strings.TrimSpace(b.Source)
	if len(s) > 4 && strings.HasPrefix(s, "$$") && strings.HasSuffix(s, "$$") {
		return strings.TrimSpace(s[2 : len(s)-2]), true
	}
	if len(s) > 4 && strings.HasPrefix(s, "\\[") && strings.HasSuffix(s, "\\]") {
		return strings.TrimSpace(s[2 : len(s)-2]), true
	}
	return "", false
}

// readerColumn is the centered reading column shared by preview rows, the
// front matter card and the end notes.
func readerColumn(st *AppState) core.Style {
	pw := st.Settings.Get().PageWidth
	style := core.Style{
		Width:   core.Pct(100),
		Padding: core.Edges{Left: 32, Right: 32, Top: 4, Bottom: 8},
	}
	if pw > 0 {
		style.MaxWidth = core.Pt(core.Points(pw + 64))
	}
	return style
}

// frontmatterBlock shows the YAML header as a two-column table instead of the
// rule-and-text the parser would otherwise produce: field names in a quiet
// left column, their values on the right, in the document's own order.
func (st *AppState) frontmatterBlock(cx *core.Scope, b markdown.Block) core.Node {
	colors := nsui.ColorsOf(cx)
	meta := markdown.ParseFrontmatter(b.Source)
	if len(meta.Fields) == 0 {
		return core.View{}
	}

	fieldValue := func(f markdown.FrontmatterField) core.Node {
		var parts []core.Node
		if f.Value != "" {
			parts = append(parts, core.Text{
				Content: f.Value,
				Style: core.Style{
					FontSize:   13,
					LineHeight: 20,
					Color:      colors.Text(),
				},
			})
		}
		for _, child := range f.Children {
			parts = append(parts, core.Text{
				Content: child.Key + ": " + child.Value,
				Style: core.Style{
					FontSize:   13,
					LineHeight: 20,
					Color:      colors.Text(),
				},
			})
		}
		if len(parts) == 0 {
			parts = append(parts, core.Text{
				Content: "—",
				Style:   core.Style{FontSize: 13, LineHeight: 20, Color: colors.Faint()},
			})
		}
		return core.View{
			Style: core.Style{
				Direction:  core.Column,
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
				Gap:        2,
				Padding:    core.Symmetric(9, 14),
			},
			Children: parts,
		}
	}

	rows := make([]core.Node, 0, len(meta.Fields))
	for i, f := range meta.Fields {
		rowStyle := core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignStretch,
			Width:      core.Pct(100),
		}
		if i > 0 {
			rowStyle.Borders = core.Edges{Top: 1}
			rowStyle.BorderColors = core.EdgeColors{Top: colors.Line()}
		}
		rows = append(rows, core.View{
			Style: rowStyle,
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Width:      core.Pt(128),
						FlexShrink: core.Shrink(0),
						Padding:    core.Symmetric(9, 14),
						Background: colors.Inset(),
					},
					Children: []core.Node{core.Text{
						Content: f.Key,
						Style:   core.Style{FontSize: 12, LineHeight: 20, Color: colors.Muted()},
					}},
				},
				fieldValue(f),
			},
		})
	}

	return core.View{
		Style: core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style { return readerColumn(st) },
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Width:        core.Pct(100),
							Margin:       core.Edges{Bottom: 12},
							CornerRadius: 8,
							Overflow:     core.Hidden,
							Background:   colors.Background(),
							BorderWidth:  1,
							BorderColor:  colors.Line(),
						},
						Children: rows,
					},
				},
			},
		},
	}
}

// footnoteSource is the Markdown for the end notes, rendered as the last
// list row so every row keeps one node shape.
func footnoteSource(title string, notes []markdown.Footnote) string {
	var b strings.Builder
	b.WriteString("---\n\n### ")
	b.WriteString(title)
	b.WriteString("\n\n")
	for _, n := range notes {
		fmt.Fprintf(&b, "%d. %s [↩](#fnref-%d)\n", n.Number, markdown.FootnoteRefs(n.Source, notes), n.Number)
	}
	return b.String()
}

// renderImage resolves document-relative image paths before handing the
// source to the platform image loader. SVG badges draw through SVGView so
// their labels stay, since the raster decoder drops SVG text.
func (st *AppState) renderImage(cx *core.Scope, im textview.Image) core.Node {
	src := st.resolveAsset(im.Src)
	if isSVGSource(src) {
		doc, signal, failed := st.svgFor(src)
		if doc != nil {
			return st.svgImage(doc, im, src)
		}
		if !failed {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				if doc := signal.Get(); doc != nil {
					return st.svgImage(doc, im, src)
				}
				return st.rasterImage(cx, src, im)
			})
		}
	}
	return st.rasterImage(cx, src, im)
}

func (st *AppState) rasterImage(cx *core.Scope, src string, im textview.Image) core.Node {
	natural := core.NewSignal(cx, core.Size{})
	failed := core.NewSignal(cx, false)
	missing := localAssetMissing(src)
	return core.Func(func(cx *core.Scope) core.Node {
		if failed.Get() || missing {
			rel := im.Src
			name := im.Alt
			if name == "" {
				name = filepath.Base(rel)
			}
			return core.View{
				TestID: "preview-image-failed",
				Style: core.Style{
					Width:          core.Pct(100),
					Height:         core.Pt(160),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					BorderColor:    nsui.ColorsOf(cx).Border(),
					BorderWidth:    1,
					BorderStyle:    core.BorderDashed,
					CornerRadius:   8,
				},
				Children: []core.Node{
					core.Text{
						Content: locales.For(cx).ImageUnavailable(name),
						StyleFunc: func() core.Style {
							return core.Style{Color: nsui.ColorsOf(cx).Muted(), FontSize: core.Points(13)}
						},
					},
					core.Text{
						Content:  rel,
						MaxLines: 1,
						StyleFunc: func() core.Style {
							return core.Style{Color: nsui.ColorsOf(cx).Faint(), FontSize: core.Points(11), Margin: core.Edges{Top: 6}}
						},
					},
				},
			}
		}
		return core.View{
			Style: core.Style{MaxWidth: core.Pct(100), AlignItems: core.AlignCenter},
			Children: []core.Node{
				core.Image{
					Source: core.Src(src),
					Label:  im.Alt,
					OnLoad: func(size core.Size) {
						st.imageSizes.Store(src, size)
						st.CX.Post(func() { natural.Set(size) })
					},
					OnError: func(error) {
						st.CX.Post(func() { failed.Set(true) })
					},
					OnPress: func(core.PressEvent) {
						st.OpenImage(src, im.Alt)
					},
					StyleFunc: func() core.Style {
						s := core.Style{MaxWidth: core.Pct(100), Width: im.Width, Height: im.Height}
						if n := natural.Get(); n.Width > 0 && n.Height > 0 {
							s.AspectRatio = float32(n.Width / n.Height)
							if im.Width.IsAuto() && im.Height.IsAuto() {
								s.Width = core.Pt(n.Width)
							}
						}
						s.CornerRadius = 6
						return s
					},
				},
			},
		}
	})
}

// localAssetMissing reports a local picture file that is not there, so the
// placeholder shows at once instead of after a failed load.
func localAssetMissing(src string) bool {
	if src == "" || !filepath.IsAbs(src) {
		return false
	}
	if _, err := os.Stat(src); err != nil {
		return true
	}
	return false
}

var tableImagePattern = regexp.MustCompile(`!\[([^\]\n]*)\]\(([^)\s]+)(?:\s+"([^"]*)")?\)`)

// fitTableImages rewrites a table's Markdown images to HTML <img> with a
// per-column width: the textview sizes table images by their natural pixels,
// which pushes a screenshot table past the reading column. The rewrite reads
// ![alt](src "title") only: parentheses in a src, images inside inline code,
// and tiny icons (which it enlarges) are out of its reach.
func fitTableImages(src string, pageWidth int) string {
	cols := tableColumns(src)
	if cols < 1 {
		return src
	}
	column := 880
	if pageWidth > 0 {
		column = pageWidth
	}
	width := column/cols - 24
	if width < 120 {
		width = 120
	}
	return tableImagePattern.ReplaceAllStringFunc(src, func(m string) string {
		parts := tableImagePattern.FindStringSubmatch(m)
		out := `<img src="` + htmlAttr(parts[2]) + `" alt="` + htmlAttr(parts[1]) + `" width="` + strconv.Itoa(width) + `"`
		if parts[3] != "" {
			out += ` title="` + htmlAttr(parts[3]) + `"`
		}
		return out + `>`
	})
}

// htmlAttr keeps an attribute value inside its quotes.
func htmlAttr(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return strings.ReplaceAll(s, "<", "&lt;")
}

// tableColumns counts a table's columns from its header row, leading and
// trailing pipes aside.
func tableColumns(src string) int {
	line := strings.TrimSpace(strings.SplitN(src, "\n", 2)[0])
	if line == "" {
		return 0
	}
	n := strings.Count(line, "|") + 1
	if strings.HasPrefix(line, "|") {
		n--
	}
	if strings.HasSuffix(line, "|") {
		n--
	}
	return n
}
