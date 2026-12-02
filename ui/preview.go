package ui

import (
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/base/textview/highlight"
	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/markdown"
	"aimimd/locales"
)

// PreviewPane renders the active Markdown document as a virtualized list of
// top-level blocks (one row per block, plan §5.2) centered at the configured
// reading column width, with Chroma syntax highlighting and Quiet.md typography.
func PreviewPane(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	hl := highlight.New(cx)

	blocks := core.NewMemoFunc(cx, func() []markdown.Block {
		return st.DocIndex.Get().Blocks
	}, func(a, b []markdown.Block) bool {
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
		NoMath:   true,
		NoAlerts: true,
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
			case textview.PartRule:
				return core.Style{
					Background: colors.Line(),
					Margin:     core.Symmetric(16, 0),
				}
			default:
				return core.Style{}
			}
		}

		columnStyle := func() core.Style {
			pw := st.Settings.Get().PageWidth
			st := core.Style{
				Width:   core.Pct(100),
				Padding: core.Edges{Left: 32, Right: 32, Top: 4, Bottom: 8},
			}
			if pw > 0 {
				st.MaxWidth = core.Pt(core.Points(pw + 64))
			}
			return st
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
			FlexShrink: 1,
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background()}
		},
		Children: []core.Node{
			core.List{
				TestID:        "doc-preview",
				Ref:           &st.PreviewListRef,
				Count:         func() int { return len(blocks.Get()) },
				Key:           func(i int) any { return i },
				EstimatedSize: 56,
				Empty:         emptyView,
				Header: core.View{
					Style: core.Style{Height: core.Pt(20), FlexShrink: 0},
				},
				Footer: core.View{
					Style: core.Style{Height: core.Pt(64), FlexShrink: 0},
				},
				OnViewableItemsChange: st.OnPreviewVisible,
				OnScroll: func(core.ScrollEvent) {
					st.OnPreviewScroll()
				},
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: 1,
					MinWidth:   core.Pt(0),
					MinHeight:  core.Pt(0),
				},
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					return core.View{
						Style: core.Style{
							Width:      core.Pct(100),
							AlignItems: core.AlignCenter,
						},
						Children: []core.Node{
							core.View{
								StyleFunc: columnStyle,
								Children: []core.Node{
									nsui.TextView{
										TestID: "preview-block",
										MarkdownFunc: func() string {
											list := blocks.Get()
											idx := row.Index()
											if idx < 0 || idx >= len(list) {
												return ""
											}
											return list[idx].Source
										},
										Options:     tvOptions,
										StyleOf:     styleOf,
										Highlighter: hl,
										Selectable:  true,
										OpenLinks:   true,
										Search:      st.PreviewSearch,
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
