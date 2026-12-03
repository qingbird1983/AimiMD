package ui

import (
	"path/filepath"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/locales"
)

var appIconPNG []byte

// SetAppIconPNG registers the embedded application icon bytes so WelcomeView
// renders the real brand mark instead of a synthetic fallback box.
func SetAppIconPNG(data []byte) {
	appIconPNG = data
}

// WelcomeView is shown when no library or document is open (plan §4.5).
func WelcomeView(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	var brandMark core.Node
	if len(appIconPNG) > 0 {
		brandMark = core.Image{
			Source:     core.ImageSource{Data: appIconPNG},
			ResizeMode: core.Cover,
			Label:      "AimiMD",
			Style: core.Style{
				Width:        core.Pt(48),
				Height:       core.Pt(48),
				CornerRadius: 12,
				BorderCurve:  core.BorderCurveContinuous,
				Overflow:     core.Hidden,
			},
		}
	} else {
		brandMark = core.View{
			StyleFunc: func() core.Style {
				return core.Style{
					Width:          core.Pt(48),
					Height:         core.Pt(48),
					CornerRadius:   12,
					BorderCurve:    core.BorderCurveContinuous,
					Background:     colors.Accent(),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            2,
				}
			},
			Children: []core.Node{
				core.Text{
					Content: "M",
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:   20,
							FontWeight: core.FontWeightSemibold,
							Color:      colors.OnAccent(),
						}
					},
				},
				core.View{
					StyleFunc: func() core.Style {
						return core.Style{
							Width:        core.Pt(18),
							Height:       core.Pt(2),
							CornerRadius: 1,
							Background:   nsui.Alpha(colors.OnAccent(), 0.45),
						}
					},
				},
			},
		}
	}

	return core.Scroll{
		TestID: "welcome-view",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background()}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:          core.Pct(100),
					MinHeight:      core.Pct(100),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Padding:        core.Edges{Top: 32, Bottom: 64, Left: 32, Right: 32},
					Gap:            24,
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							AlignItems: core.AlignCenter,
							Gap:        8,
							MaxWidth:   core.Pt(440),
						},
						Children: []core.Node{
							core.View{
								Style:    core.Style{Margin: core.Edges{Bottom: 4}},
								Children: []core.Node{brandMark},
							},
							core.Text{
								ContentFunc: func() string { return locales.AppName(cx) },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   24,
										FontWeight: core.FontWeightMedium,
										Color:      colors.Text(),
									}
								},
							},
							core.Text{
								ContentFunc: func() string { return locales.AppSubtitle(cx) },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize: 14,
										Color:    colors.Muted(),
									}
								},
							},
						},
					},

					// Primary actions: Open Folder / Open File.
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        12,
						},
						Children: []core.Node{
							nsui.Button{
								TestID:   "welcome-open-folder",
								TextFunc: func() string { return locales.OpenFolder(cx) },
								Icon:     lucide.FolderOpen,
								Variant:  nsui.ButtonPrimary,
								Size:     nsui.SizeLarge,
								OnPress:  st.PickWorkspaceDialog,
							},
							nsui.Button{
								TestID:   "welcome-open-file",
								TextFunc: func() string { return locales.OpenFile(cx) },
								Icon:     lucide.FileText,
								Variant:  nsui.ButtonOutline,
								Size:     nsui.SizeLarge,
								OnPress:  st.PickFileDialog,
							},
						},
					},

					// Recent workspaces grouped inside one hairline surface card.
					core.Dynamic(func(cx *core.Scope) core.Node {
						recents := st.Session.Get().RecentWorkspaces
						if len(recents) == 0 {
							return nil
						}
						var rows []core.Node
						for i, p := range recents {
							idx := i
							pathCopy := p
							rows = append(rows, base.Button{
								OnPress: func(core.PressEvent) { st.OpenWorkspace(pathCopy) },
								StyleFunc: func() core.Style {
									s := core.Style{
										Group:        "recent-ws-row",
										Direction:    core.Row,
										AlignItems:   core.AlignCenter,
										Width:        core.Pct(100),
										Padding:      core.Symmetric(12, 16),
										Gap:          12,
										Hover:        &core.Style{Background: colors.Hover()},
										Active:       &core.Style{Background: colors.Pressed()},
										FocusVisible: focusRing(cx),
										Transition:   hoverTransition,
									}
									if idx > 0 {
										s.Borders = core.Edges{Top: 1}
										s.BorderColor = colors.Line()
									}
									return s
								},
								Children: []core.Node{
									core.Icon{
										SVG: lucide.Folder(),
										StyleFunc: func() core.Style {
											return core.Style{
												Width:      core.Pt(iconStandard),
												Height:     core.Pt(iconStandard),
												Color:      colors.Muted(),
												FlexShrink: core.Shrink(0),
												GroupStyle: &core.GroupStyle{
													Hover: &core.Style{Color: colors.Text()},
												},
											}
										},
									},
									core.View{
										Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 2},
										Children: []core.Node{
											core.Text{
												Content:  filepath.Base(pathCopy),
												MaxLines: 1,
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 13, FontWeight: core.FontWeightMedium, Color: colors.Text()}
												},
											},
											core.Text{
												Content:  pathCopy,
												MaxLines: 1,
												StyleFunc: func() core.Style {
													return core.Style{FontSize: 12, Color: colors.Faint()}
												},
											},
										},
									},
									core.Icon{
										SVG: lucide.ChevronRight(),
										StyleFunc: func() core.Style {
											return core.Style{
												Width:      core.Pt(iconInline),
												Height:     core.Pt(iconInline),
												Color:      colors.Faint(),
												FlexShrink: core.Shrink(0),
												GroupStyle: &core.GroupStyle{
													Hover: &core.Style{Color: colors.Muted()},
												},
											}
										},
									},
								},
							})
						}
						return core.View{
							TestID: "recent-workspaces",
							Style: core.Style{
								Width:    core.Pct(100),
								MaxWidth: core.Pt(440),
								Gap:      8,
								Margin:   core.Edges{Top: 8},
							},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string { return locales.RecentWorkspaces(cx) },
									StyleFunc: func() core.Style {
										return core.Style{
											FontSize:   12,
											FontWeight: core.FontWeightMedium,
											Color:      colors.Muted(),
											Padding:    core.Symmetric(0, 4),
										}
									},
								},
								core.View{
									StyleFunc: func() core.Style {
										return core.Style{
											Width:        core.Pct(100),
											Background:   colors.Surface(),
											BorderWidth:  1,
											BorderColor:  colors.Border(),
											CornerRadius: 12,
											BorderCurve:  core.BorderCurveContinuous,
											Overflow:     core.Hidden,
										}
									},
									Children: rows,
								},
							},
						}
					}),
				},
			},
		},
	}
}
