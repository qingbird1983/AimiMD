package ui

import (
	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/document"
	"aimimd/internal/session"
	"aimimd/locales"
)

// StatusBar renders the subtle editing status strip shown only in Split and
// Edit modes (hidden in Read mode to preserve Quiet.md calm, plan §4.1).
func StatusBar(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	mutedText := func(id string, content func() string, tabular bool) core.Node {
		return core.Text{
			TestID:      id,
			ContentFunc: content,
			StyleFunc: func() core.Style {
				s := core.Style{
					FontSize: 12,
					Color:    colors.Muted(),
				}
				if tabular {
					s.FontVariant = core.FontTabularNums
				}
				return s
			},
		}
	}

	divider := func() core.Node {
		return core.View{
			StyleFunc: func() core.Style {
				return core.Style{
					Width:      core.Pt(1),
					Height:     core.Pt(12),
					Background: colors.Line(),
					FlexShrink: core.Shrink(0),
				}
			},
		}
	}

	return core.Show{
		When: func() bool {
			return st.Page.Get() == PageDocument &&
				st.Doc.Get() != nil &&
				!st.TranslateMode.Get() &&
				st.Settings.Get().ViewMode != session.ViewRead
		},
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "status-bar",
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Height:     core.Pt(28),
					FlexShrink: core.Shrink(0),
					Padding:    core.Symmetric(0, 16),
					Gap:        12,
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background:  colors.Inset(),
						Borders:     core.Edges{Top: 1},
						BorderColor: colors.Border(),
					}
				},
				Children: []core.Node{
					// Save / dirty / read-only indicator with shared unsaved dot.
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        6,
							FlexShrink: core.Shrink(0),
						},
						Children: []core.Node{
							core.Show{
								When: func() bool {
									return !st.DocReadOnly.Get() && !st.DocSaving.Get() && st.DocDirty.Get()
								},
								Then: func(cx *core.Scope) core.Node { return unsavedDot(cx) },
							},
							core.Text{
								TestID: "status-save",
								ContentFunc: func() string {
									tr := locales.For(cx)
									if st.DocReadOnly.Get() {
										return tr.ReadOnlyBadge()
									}
									if st.DocSaving.Get() {
										return tr.Saving()
									}
									if st.DocDirty.Get() {
										return tr.Unsaved()
									}
									return tr.Saved()
								},
								StyleFunc: func() core.Style {
									col := colors.Muted()
									if st.DocReadOnly.Get() {
										col = colors.Warn()
									} else if st.DocDirty.Get() {
										col = colors.Text()
									}
									return core.Style{FontSize: 12, Color: col}
								},
							},
						},
					},
					divider(),
					mutedText("status-pos", func() string {
						return locales.For(cx).StatusLineCol(st.CursorLine.Get()+1, st.CursorCol.Get()+1)
					}, true),
					mutedText("status-words", func() string {
						return locales.For(cx).StatusWords(st.DocIndex.Get().WordCount)
					}, true),
					nsui.Spacer{},
					mutedText("status-encoding", func() string {
						doc := st.Doc.Get()
						if doc == nil {
							return ""
						}
						if doc.Encoding == document.EncodingUnsupported {
							return locales.EncodingUnsupported(cx)
						}
						return string(doc.Encoding)
					}, false),
					divider(),
					mutedText("status-eol", func() string {
						doc := st.Doc.Get()
						if doc == nil {
							return ""
						}
						return string(doc.LineEnding)
					}, false),
				},
			}
		},
	}
}
