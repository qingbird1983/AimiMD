package ui

import (
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/locales"
)

// SettingsPage renders AimiMD's settings screen using the exact same two-pane
// layout language as the main window: a full-height Chrome/Acrylic left category
// sidebar separated by a 1px divider from an edge-to-edge detail pane on the
// right whose title and grouped cards stay horizontally centered at any width.
func SettingsPage(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	// Track only the selected translation engine so typing into URL/model/key
	// inputs or dragging the glass slider never rebuilds SettingsPage.
	translateEngineMemo := core.NewMemo(cx, func() string {
		return st.translateEngine()
	})

	return core.View{
		TestID: "settings-view",
		Style: core.Style{
			Direction:  core.Row,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				// Re-evaluate category labels whenever active language changes.
				_ = i18n.Language(cx)
				navCats := settingsNavItems(cx)
				selectedIndex := func() int {
					id := st.SettingsTab.Get()
					for i, c := range navCats {
						if c.ID == id {
							return i
						}
					}
					if len(navCats) == 0 {
						return -1
					}
					return 0
				}

				divider := core.View{
					Style: core.Style{
						Width:      core.Pt(1),
						Height:     core.Pct(100),
						FlexShrink: core.Shrink(0),
					},
					StyleFunc: func() core.Style {
						return core.Style{Background: colors.Border()}
					},
				}

				detailHeader := core.View{
					TestID:  "settings-drag-header",
					Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
					StyleFunc: func() core.Style {
						safe := core.Insets(cx)
						return core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyEnd,
							Height:         core.Pt(nsui.ShellHeaderHeight(cx) + safe.Top),
							Padding: core.Edges{
								Top:   safe.Top,
								Right: titleBarRightReserve(cx) + safe.Right,
							},
							FlexShrink: core.Shrink(0),
						}
					},
					Children: []core.Node{windowControls(cx)},
				}

				rightPane := core.View{
					TestID: "settings-surface",
					Style: core.Style{
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
						MinHeight:  core.Pt(0),
						Overflow:   core.Hidden,
					},
					StyleFunc: func() core.Style {
						return core.Style{Background: colors.Background()}
					},
					Children: []core.Node{
						detailHeader,
						settingsDetailBody(cx, st, translateEngineMemo, selectedIndex),
					},
				}

				return core.View{
					Style: core.Style{
						Direction:  core.Row,
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
						MinHeight:  core.Pt(0),
					},
					Children: []core.Node{
						settingsNavSidebar(cx, st, navCats, selectedIndex),
						divider,
						rightPane,
					},
				}
			}),
		},
	}
}

func settingsNavSidebar(cx *core.Scope, st *AppState, navCats []settingsNavItem, selectedIndex func() int) core.Node {
	colors := nsui.ColorsOf(cx)
	tr := locales.For(cx)

	navButtons := make([]core.Node, 0, len(navCats))
	for _, cat := range navCats {
		c := cat
		isActive := func() bool {
			if strings.TrimSpace(st.SettingsQuery.Get()) != "" {
				return false
			}
			idx := selectedIndex()
			return idx >= 0 && navCats[idx].ID == c.ID
		}
		navButtons = append(navButtons, base.Button{
			TestID: "settings-nav-" + c.ID,
			Label:  c.Title,
			OnPress: func(core.PressEvent) {
				st.SettingsTab.Set(c.ID)
				st.SettingsQuery.Set("")
			},
			StyleFunc: func() core.Style {
				bg := core.Color(0)
				if isActive() {
					bg = colors.Hover()
				}
				return core.Style{
					Group:        "settings-nav-row",
					Direction:    core.Row,
					AlignItems:   core.AlignCenter,
					Width:        core.Pct(100),
					Height:       core.Pt(treeRowHeight),
					Padding:      core.Symmetric(0, 8),
					Gap:          8,
					CornerRadius: 8,
					Background:   bg,
					Hover:        &core.Style{Background: colors.Hover()},
					Active:       &core.Style{Background: colors.Pressed()},
					FocusVisible: focusRing(cx),
					Transition:   hoverTransition,
				}
			},
			Children: []core.Node{
				core.Icon{
					SVG: c.Icon(),
					StyleFunc: func() core.Style {
						col := colors.Faint()
						if isActive() {
							col = colors.Text()
						}
						return core.Style{
							Width:      core.Pt(iconStandard),
							Height:     core.Pt(iconStandard),
							Color:      col,
							FlexShrink: core.Shrink(0),
							GroupStyle: &core.GroupStyle{
								Hover: &core.Style{Color: colors.Text()},
							},
						}
					},
				},
				core.Text{
					Content:  c.Title,
					MaxLines: 1,
					StyleFunc: func() core.Style {
						col := colors.Muted()
						weight := core.FontWeightNormal
						if isActive() {
							col = colors.Text()
							weight = core.FontWeightMedium
						}
						return core.Style{
							FontSize:   13,
							FontWeight: weight,
							Color:      col,
							FlexGrow:   1,
							FlexShrink: core.Shrink(1),
							GroupStyle: &core.GroupStyle{
								Hover: &core.Style{Color: colors.Text()},
							},
						}
					},
				},
			},
		})
	}

	return core.View{
		TestID: "settings-sidebar",
		Style: core.Style{
			Width:      core.Pt(sidebarDefaultWidth),
			Height:     core.Pct(100),
			MinHeight:  core.Pt(0),
			FlexShrink: core.Shrink(0),
			Overflow:   core.Hidden,
		},
		Children: []core.Node{
			sidebarGlassBackdrop(cx, st),
			core.View{
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
				StyleFunc: func() core.Style {
					safe := core.Insets(cx)
					lead := desktop.TitleBar(cx).Left + safe.Left
					return core.Style{
						Direction:  core.Row,
						AlignItems: core.AlignCenter,
						Height:     core.Pt(nsui.ShellHeaderHeight(cx) + safe.Top),
						Padding: core.Edges{
							Top:   safe.Top,
							Left:  chromeInset + lead,
							Right: chromeInset,
						},
						FlexShrink: core.Shrink(0),
					}
				},
				Children: []core.Node{
					base.Button{
						TestID:    "settings-back-btn",
						LabelFunc: func() string { return locales.BackToLibrary(cx) },
						Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
						OnPress:   func(core.PressEvent) { st.CloseSettings() },
						StyleFunc: func() core.Style {
							return core.Style{
								Group:        "settings-back",
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Height:       core.Pt(treeRowHeight),
								Padding:      core.Symmetric(0, 8),
								Gap:          8,
								CornerRadius: 8,
								Hover:        &core.Style{Background: colors.Hover()},
								Active:       &core.Style{Background: colors.Pressed()},
								FocusVisible: focusRing(cx),
								Transition:   hoverTransition,
							}
						},
						Children: []core.Node{
							core.Icon{
								SVG: lucide.ArrowLeft(),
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
							core.Text{
								ContentFunc: func() string { return locales.BackToLibrary(cx) },
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   13,
										FontWeight: core.FontWeightMedium,
										Color:      colors.Text(),
									}
								},
							},
						},
					},
				},
			},
			core.View{
				Style: core.Style{
					Padding:    core.Edges{Left: chromeInset, Right: chromeInset, Top: 4, Bottom: 12},
					FlexShrink: core.Shrink(0),
				},
				Children: []core.Node{
					core.View{
						StyleFunc: func() core.Style {
							return core.Style{
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Gap:          8,
								Height:       core.Pt(treeRowHeight),
								Padding:      core.Symmetric(0, 8),
								CornerRadius: 8,
								BorderCurve:  core.BorderCurveContinuous,
								BorderWidth:  1,
								BorderColor:  colors.FieldBorder(),
								Background:   colors.Field(),
							}
						},
						Children: []core.Node{
							core.Icon{
								SVG: lucide.Search(),
								StyleFunc: func() core.Style {
									return core.Style{Width: core.Pt(iconStandard), Height: core.Pt(iconStandard), Color: colors.Faint(), FlexShrink: core.Shrink(0)}
								},
							},
							base.Input{
								TestID:      "settings-search",
								Value:       st.SettingsQuery.Get,
								OnChange:    st.SettingsQuery.Set,
								Placeholder: tr.SearchSettings(),
								Label:       tr.SearchSettings(),
								Style: core.Style{
									FlexGrow:   1,
									FlexShrink: core.Shrink(1),
									MinWidth:   core.Pt(0),
									FontSize:   13,
								},
								StyleFunc: func() core.Style {
									return core.Style{
										Color:            colors.Text(),
										PlaceholderColor: colors.Faint(),
										SelectionColor:   colors.Info(),
									}
								},
							},
						},
					},
				},
			},
			core.Scroll{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Padding: core.Edges{Left: chromeInset, Right: chromeInset, Bottom: 12},
							Gap:     2,
						},
						Children: navButtons,
					},
				},
			},
		},
	}
}

func settingsDetailBody(cx *core.Scope, st *AppState, translateEngineMemo *core.Memo[string], selectedIndex func() int) core.Node {
	colors := nsui.ColorsOf(cx)
	tr := locales.For(cx)

	wrapCard := func(rows []core.Node) core.Node {
		return core.View{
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
		}
	}

	return core.Scroll{
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				wsRoot := ""
				if ws := st.Workspace.Get(); ws != nil {
					wsRoot = ws.Root
				}
				categories := buildSettingsCategories(cx, st, translateEngineMemo.Get(), wsRoot)
				q := strings.TrimSpace(st.SettingsQuery.Get())
				searching := q != ""
				sel := selectedIndex()
				results := nsui.SearchSettings(categories, q)

				type catSection struct {
					title string
					rows  []core.Node
				}
				var sections []catSection
				for _, r := range results {
					if !searching && r.Category != sel {
						continue
					}
					cat := categories[r.Category]
					item := cat.Groups[r.Group].Items[r.Item]
					if len(sections) == 0 || sections[len(sections)-1].title != cat.Title {
						sections = append(sections, catSection{title: cat.Title})
					}
					cur := &sections[len(sections)-1]
					cur.rows = append(cur.rows, settingsItemRow(cx, cat, item, len(cur.rows) > 0))
				}

				var nodes []core.Node
				for i, sec := range sections {
					var sectionNodes []core.Node
					if searching {
						sectionNodes = append(sectionNodes, core.Text{
							Content: sec.title,
							StyleFunc: func() core.Style {
								return core.Style{
									FontSize:   12,
									FontWeight: core.FontWeightMedium,
									Color:      colors.Muted(),
									Padding:    core.Symmetric(0, 4),
								}
							},
						})
					}
					sectionNodes = append(sectionNodes, wrapCard(sec.rows))
					marginTop := core.Points(0)
					if i > 0 {
						marginTop = 20
					}
					nodes = append(nodes, core.View{
						Style: core.Style{
							Width:  core.Pct(100),
							Gap:    8,
							Margin: core.Edges{Top: marginTop},
						},
						Children: sectionNodes,
					})
				}

				if len(nodes) == 0 {
					nodes = append(nodes, core.Text{
						Content: tr.NoMatches(),
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize: 13,
								Color:    colors.Muted(),
								Padding:  core.Symmetric(12, 0),
							}
						},
					})
				}

				headingTitle := tr.SettingsTitle()
				if searching {
					headingTitle = tr.Search()
				} else if sel >= 0 {
					headingTitle = categories[sel].Title
				}

				columnChildren := make([]core.Node, 0, len(nodes)+1)
				columnChildren = append(columnChildren, core.Text{
					TestID:   "settings-detail-title",
					MaxLines: 1,
					Content:  headingTitle,
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize:   20,
							FontWeight: core.FontWeightSemibold,
							Color:      colors.Text(),
							Margin:     core.Edges{Bottom: 16},
						}
					},
				})
				columnChildren = append(columnChildren, nodes...)

				return core.View{
					Style: core.Style{
						Width:      core.Pct(100),
						AlignItems: core.AlignCenter,
					},
					Children: []core.Node{
						core.View{
							TestID: "settings-detail-column",
							Style: core.Style{
								Width:    core.Pct(100),
								MaxWidth: core.Pt(1080),
								Padding:  core.Edges{Left: 32, Right: 32, Top: 4, Bottom: 32},
							},
							Children: columnChildren,
						},
					},
				}
			}),
		},
	}
}

func settingsItemRow(cx *core.Scope, cat nsui.SettingsCategory, item nsui.SettingsItem, showTopBorder bool) core.Node {
	colors := nsui.ColorsOf(cx)
	var textCol []core.Node
	if item.Title != "" {
		textCol = append(textCol, core.Text{
			Content: item.Title,
			StyleFunc: func() core.Style {
				return core.Style{
					FontSize:   14,
					FontWeight: core.FontWeightMedium,
					Color:      colors.Text(),
				}
			},
		})
	}
	if item.Description != "" {
		textCol = append(textCol, core.Text{
			Content: item.Description,
			StyleFunc: func() core.Style {
				return core.Style{
					FontSize:   12,
					LineHeight: 18,
					Color:      colors.Muted(),
				}
			},
		})
	}

	rowChildren := []core.Node{
		core.View{
			Style: core.Style{
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
				Gap:        4,
			},
			Children: textCol,
		},
	}
	if item.Control != nil {
		rowChildren = append(rowChildren, core.View{
			Style:    core.Style{FlexShrink: core.Shrink(0)},
			Children: []core.Node{item.Control},
		})
	}

	return core.View{
		TestID: "settings-" + cat.ID + "-" + item.ID,
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        16,
			Padding:    core.Symmetric(16, 20),
		},
		StyleFunc: func() core.Style {
			if !showTopBorder {
				return core.Style{}
			}
			return core.Style{
				Borders:     core.Edges{Top: 1},
				BorderColor: colors.Line(),
			}
		},
		Children: rowChildren,
	}
}
