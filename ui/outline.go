package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/markdown"
	"aimimd/internal/session"
	"aimimd/locales"
)

// OutlinePane renders the document heading outline on the left side of the
// document column, marking the active heading with AimiMD's 2pt ink tick so it
// reads distinctly from the sidebar file tree's pill selection.
func OutlinePane(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	headings := core.NewMemoFunc(cx, func() []markdown.Heading {
		return st.outlineHeadings()
	}, func(a, b []markdown.Heading) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})

	activeIdx := core.NewMemo(cx, func() int {
		if st.TranslateMode.Get() {
			return markdown.Index{Headings: st.outlineHeadings()}.ActiveHeadingForBlock(st.TopBlock.Get())
		}
		idx := st.DocIndex.Get()
		if st.Settings.Get().ViewMode == session.ViewEdit {
			return idx.ActiveHeadingForLine(st.CursorLine.Get())
		}
		return idx.ActiveHeadingForBlock(st.TopBlock.Get())
	})

	return core.View{
		TestID: "doc-outline",
		Style: core.Style{
			Direction:  core.Row,
			Width:      core.Pt(216),
			FlexShrink: core.Shrink(0),
			MinHeight:  core.Pt(0),
			Padding:    core.Edges{Top: 16, Bottom: 16, Left: 16, Right: 0},
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background: colors.Background(),
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					MinHeight:  core.Pt(0),
					Padding:    core.Edges{Right: 12},
					Gap:        8,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return locales.Outline(cx) },
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:   12,
								FontWeight: core.FontWeightMedium,
								Color:      colors.Faint(),
								Padding:    core.Edges{Left: 12, Right: 8},
							}
						},
					},
					core.List{
						TestID:        "outline-list",
						Count:         func() int { return len(headings.Get()) },
						Key:           func(i int) any { return i },
						Gap:           2,
						EstimatedSize: 28,
						Empty: core.View{
							Style: core.Style{Padding: core.Symmetric(8, 12)},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string { return locales.OutlineEmpty(cx) },
									StyleFunc: func() core.Style {
										return core.Style{FontSize: 12, Color: colors.Faint()}
									},
								},
							},
						},
						Style: core.Style{
							FlexGrow:   1,
							FlexShrink: core.Shrink(1),
							MinHeight:  core.Pt(0),
						},
						Row: func(cx *core.Scope, row core.ListRow) core.Node {
							headingAt := func() (markdown.Heading, bool) {
								list := headings.Get()
								i := row.Index()
								if i < 0 || i >= len(list) {
									return markdown.Heading{}, false
								}
								return list[i], true
							}
							return base.Button{
								TestID: "outline-item",
								OnPress: func(core.PressEvent) {
									if h, ok := headingAt(); ok {
										st.JumpToHeading(h)
									}
								},
								StyleFunc: func() core.Style {
									h, ok := headingAt()
									indent := core.Points(12)
									if ok && h.Level > 1 {
										indent += core.Points((h.Level - 1) * 12)
									}
									return core.Style{
										Group:        "outline-row",
										Direction:    core.Row,
										AlignItems:   core.AlignCenter,
										Width:        core.Pct(100),
										MinHeight:    core.Pt(28),
										Padding:      core.Edges{Top: 4, Bottom: 4, Left: indent, Right: 8},
										CornerRadius: 6,
										Background:   core.Color(0),
										Hover:        &core.Style{Background: nsui.Alpha(colors.Text(), 0.04)},
										Active:       &core.Style{Background: nsui.Alpha(colors.Text(), 0.08)},
										FocusVisible: focusRing(cx),
										Transition:   hoverTransition,
									}
								},
								Children: []core.Node{
									// Signature 2pt ink tick anchored on the left margin of the outline column.
									core.View{
										StyleFunc: func() core.Style {
											bg := core.Color(0)
											if row.Index() == activeIdx.Get() {
												bg = colors.Info()
											}
											return core.Style{
												Position:     core.Absolute,
												Left:         core.Pt(0),
												Top:          core.Pt(6),
												Bottom:       core.Pt(6),
												Width:        core.Pt(2),
												CornerRadius: 1,
												Background:   bg,
												Transition:   hoverTransition,
											}
										},
									},
									core.Text{
										MaxLines: 1,
										ContentFunc: func() string {
											if h, ok := headingAt(); ok {
												return h.Title
											}
											return ""
										},
										StyleFunc: func() core.Style {
											isActive := row.Index() == activeIdx.Get()
											col := colors.Muted()
											weight := core.FontWeightNormal
											if isActive {
												col = colors.Text()
												weight = core.FontWeightMedium
											}
											return core.Style{
												FontSize:   13,
												Color:      col,
												FontWeight: weight,
												FlexGrow:   1,
												FlexShrink: core.Shrink(1),
												GroupStyle: &core.GroupStyle{
													Hover: &core.Style{Color: colors.Text()},
												},
											}
										},
									},
								},
							}
						},
					},
				},
			},
			// Quiet inset vertical hairline (stops 16pt clear of the header and footer).
			core.View{
				StyleFunc: func() core.Style {
					return core.Style{
						Width:      core.Pt(1),
						Height:     core.Pct(100),
						FlexShrink: core.Shrink(0),
						Background: colors.Line(),
					}
				},
			},
		},
	}
}
