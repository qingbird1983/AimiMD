package ui

import (
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/workspace"
	"aimimd/locales"
)

// SidebarWorkspaceHeader builds the top workspace switcher placed inside the
// sidebar (AimiMD › current library name, Quiet.md style).
func SidebarWorkspaceHeader(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	return core.View{
		Style: core.Style{
			Padding:    core.Edges{Left: chromeInset, Right: chromeInset, Top: 4, Bottom: 8},
			FlexShrink: 0,
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				sess := st.Session.Get()
				ws := st.Workspace.Get()
				tr := locales.For(cx)

				var items []core.Node
				items = append(items,
					nsui.MenuItem{
						TestID:   "ws-menu-open-folder",
						Text:     tr.OpenFolder(),
						Icon:     lucide.FolderOpen,
						OnSelect: st.PickWorkspaceDialog,
					},
					nsui.MenuItem{
						TestID:   "ws-menu-open-file",
						Text:     tr.OpenFile(),
						Icon:     lucide.FileText,
						OnSelect: st.PickFileDialog,
					},
				)

				if len(sess.RecentWorkspaces) > 0 {
					items = append(items,
						nsui.MenuSeparator{},
						nsui.MenuLabel{Text: tr.RecentWorkspaces()},
					)
					for _, p := range sess.RecentWorkspaces {
						pathCopy := p
						isCurrent := ws != nil && strings.EqualFold(filepath.Clean(ws.Root), filepath.Clean(pathCopy))
						items = append(items, nsui.MenuItem{
							Text:     filepath.Base(pathCopy),
							Icon:     lucide.Folder,
							Checked:  func() bool { return isCurrent },
							OnSelect: func() { st.OpenWorkspace(pathCopy) },
						})
					}
				}

				return nsui.Menu{
					TestID: "workspace-switcher",
					Label:  tr.SwitchWorkspace(),
					Trigger: nsui.Button{
						Variant: nsui.ButtonGhost,
						Style:   core.Style{Width: core.Pct(100)},
					},
						Face: core.View{
							Style: core.Style{
								Direction:      core.Row,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifySpaceBetween,
								Width:          core.Pct(100),
								Height:         core.Pt(treeRowHeight),
								Padding:        core.Symmetric(0, 8),
								CornerRadius:   8,
								Gap:            8,
							},
							StyleFunc: func() core.Style {
								return core.Style{
									Hover:      &core.Style{Background: colors.Hover()},
									Active:     &core.Style{Background: colors.Pressed()},
									Transition: hoverTransition,
								}
							},
							Children: []core.Node{
								core.View{
									Style: core.Style{
										Direction:  core.Row,
										AlignItems: core.AlignCenter,
										Gap:        4,
										FlexGrow:   1,
										FlexShrink: 1,
										MinWidth:   core.Pt(0),
									},
									Children: []core.Node{
										core.Text{
											Content: tr.AppName(),
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:   13,
													FontWeight: core.FontWeightSemibold,
													Color:      colors.Text(),
												}
											},
										},
										core.Icon{
											SVG: lucide.ChevronRight(),
											StyleFunc: func() core.Style {
												return core.Style{Width: core.Pt(iconInline), Height: core.Pt(iconInline), Color: colors.Faint(), FlexShrink: 0}
											},
										},
										core.Text{
											MaxLines: 1,
											ContentFunc: func() string {
												if cur := st.Workspace.Get(); cur != nil {
													return cur.Name
												}
												return locales.NoWorkspaceOpened(cx)
											},
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:   13,
													Color:      colors.Muted(),
													FlexShrink: 1,
												}
											},
										},
									},
								},
								core.Icon{
									SVG: lucide.ChevronsUpDown(),
									StyleFunc: func() core.Style {
										return core.Style{Width: core.Pt(iconInline), Height: core.Pt(iconInline), Color: colors.Faint(), FlexShrink: 0}
									},
								},
							},
						},
					Children: items,
				}
			}),
		},
	}
}

// SidebarTree builds the virtualized workspace file tree with Quiet.md-style
// light-gray pill selection and per-row context menus.
func SidebarTree(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	rows := core.NewMemoFunc(cx, func() []FlattenedTreeRow {
		return st.VisibleTreeRows()
	}, func(a, b []FlattenedTreeRow) bool { return false })

	return core.View{
		TestID: "sidebar-tree-wrap",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: 1,
			MinHeight:  core.Pt(0),
			Padding:    core.Symmetric(0, chromeInset),
		},
		Children: []core.Node{
			core.List{
				TestID:        "sidebar-tree",
				Count:         func() int { return len(rows.Get()) },
				Key:           func(i int) any { return i },
				Gap:           2,
				EstimatedSize: treeRowHeight,
				Empty: core.Show{
					When: func() bool { return st.Workspace.Get() != nil },
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{Padding: core.Symmetric(12, 8)},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string { return locales.EmptyFolderTitle(cx) },
									StyleFunc: func() core.Style {
										return core.Style{FontSize: 12, Color: colors.Faint()}
									},
								},
							},
						}
					},
				},
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: 1,
					MinHeight:  core.Pt(0),
				},
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					itemAt := func() (FlattenedTreeRow, bool) {
						list := rows.Get()
						idx := row.Index()
						if idx < 0 || idx >= len(list) {
							return FlattenedTreeRow{}, false
						}
						return list[idx], true
					}

					isSelected := func() bool {
						it, ok := itemAt()
						if !ok {
							return false
						}
						page := st.Page.Get()
						if page == PageDocument {
							if doc := st.Doc.Get(); doc != nil {
								return strings.EqualFold(filepath.Clean(doc.Path), filepath.Clean(it.Entry.Path))
							}
						}
						if page == PageLibrary && it.Entry.IsDir {
							return strings.EqualFold(filepath.Clean(st.CurrentFolder.Get()), filepath.Clean(it.Entry.Path))
						}
						return false
					}

					isDirtyRow := func() bool {
						it, ok := itemAt()
						if !ok || it.Entry.IsDir || !st.DocDirty.Get() {
							return false
						}
						doc := st.Doc.Get()
						return doc != nil && strings.EqualFold(filepath.Clean(doc.Path), filepath.Clean(it.Entry.Path))
					}

					rowButton := base.Button{
						TestID: "tree-row",
						OnPress: func(core.PressEvent) {
							it, ok := itemAt()
							if !ok {
								return
							}
							if it.Entry.IsDir {
								if !it.Expanded {
									st.ToggleDir(it.Entry.Path)
								}
								st.OpenFolderInWorkspace(it.Entry.Path)
							} else {
								st.OpenDocument(it.Entry.Path)
							}
						},
						StyleFunc: func() core.Style {
							it, ok := itemAt()
							indent := core.Points(8)
							if ok {
								indent += core.Points(it.Depth) * treeIndentStep
							}
							bg := core.Color(0)
							if isSelected() {
								bg = colors.Hover()
							}
							return core.Style{
								Group:        "tree-row",
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Width:        core.Pct(100),
								Height:       core.Pt(treeRowHeight),
								Padding:      core.Edges{Left: indent, Right: 8},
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
							// Folder disclosure chevron + file/folder glyph grouped tightly
							// so top-level files stay visually aligned with top-level folders.
							core.View{
								Style: core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									Gap:        4,
									FlexShrink: 0,
								},
								Children: []core.Node{
									base.Button{
										Label: "Toggle folder",
										OnPress: func(core.PressEvent) {
											if it, ok := itemAt(); ok && it.Entry.IsDir {
												st.ToggleDir(it.Entry.Path)
											}
										},
										Style: core.Style{
											Width:          core.Pt(iconInline),
											Height:         core.Pt(iconStandard),
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifyCenter,
											FlexShrink:     0,
										},
										Children: []core.Node{
											core.Icon{
												SVGFunc: func() *core.SVG {
													it, ok := itemAt()
													if !ok || !it.Entry.IsDir {
														return nil
													}
													if it.Expanded {
														return lucide.ChevronDown()
													}
													return lucide.ChevronRight()
												},
												StyleFunc: func() core.Style {
													return core.Style{Width: core.Pt(iconInline), Height: core.Pt(iconInline), Color: colors.Faint()}
												},
											},
										},
									},
									core.Icon{
										SVGFunc: func() *core.SVG {
											it, ok := itemAt()
											if !ok {
												return nil
											}
											if it.Entry.IsDir {
												if it.Expanded {
													return lucide.FolderOpen()
												}
												return lucide.Folder()
											}
											return lucide.FileText()
										},
										StyleFunc: func() core.Style {
											col := colors.Faint()
											if isSelected() {
												col = colors.Text()
											}
											return core.Style{
												Width:      core.Pt(iconStandard),
												Height:     core.Pt(iconStandard),
												Color:      col,
												FlexShrink: 0,
												GroupStyle: &core.GroupStyle{
													Hover: &core.Style{Color: colors.Text()},
												},
											}
										},
									},
								},
							},
							// Display name.
							core.Text{
								MaxLines: 1,
								ContentFunc: func() string {
									it, ok := itemAt()
									if !ok {
										return ""
									}
									return it.Entry.DisplayName
								},
								StyleFunc: func() core.Style {
									col := colors.Muted()
									weight := core.FontWeightNormal
									if isSelected() {
										col = colors.Text()
										weight = core.FontWeightMedium
									}
									return core.Style{
										FontSize:   13,
										Color:      col,
										FontWeight: weight,
										FlexGrow:   1,
										FlexShrink: 1,
										GroupStyle: &core.GroupStyle{
											Hover: &core.Style{Color: colors.Text()},
										},
									}
								},
							},
							// Unsaved dot indicator.
							core.Show{
								When: isDirtyRow,
								Then: func(cx *core.Scope) core.Node {
									return unsavedDot(cx)
								},
							},
						},
					}

					// Right-click context menu on each tree item.
					return nsui.ContextMenu{
						Trigger: rowButton,
						Children: []core.Node{
							nsui.MenuItem{
								TextFunc: func() string { return locales.NewFile(cx) },
								Icon:     lucide.FilePlus,
								OnSelect: func() {
									if it, ok := itemAt(); ok {
										dir := it.Entry.Path
										if !it.Entry.IsDir {
											dir = filepath.Dir(dir)
										}
										st.OpenPromptNewFile(dir)
									}
								},
							},
							nsui.MenuItem{
								TextFunc: func() string { return locales.NewFolder(cx) },
								Icon:     lucide.FolderPlus,
								OnSelect: func() {
									if it, ok := itemAt(); ok {
										dir := it.Entry.Path
										if !it.Entry.IsDir {
											dir = filepath.Dir(dir)
										}
										st.OpenPromptNewFolder(dir)
									}
								},
							},
							nsui.MenuSeparator{},
							nsui.MenuItem{
								TextFunc: func() string { return locales.RenameFile(cx) },
								Icon:     lucide.Pencil,
								OnSelect: func() {
									if it, ok := itemAt(); ok {
										st.OpenPromptRename(it.Entry.Path)
									}
								},
							},
							nsui.MenuItem{
								TextFunc: func() string { return locales.RevealInExplorer(cx) },
								Icon:     lucide.FolderOpen,
								OnSelect: func() {
									if it, ok := itemAt(); ok && desktop.IsAvailable(cx) {
										desktop.RevealFile(cx, it.Entry.Path, nil)
									}
								},
							},
							nsui.MenuSeparator{},
							nsui.MenuItem{
								TextFunc: func() string { return locales.DeleteFile(cx) },
								Icon:     lucide.Trash,
								Variant:  nsui.MenuItemDanger,
								OnSelect: func() {
									if it, ok := itemAt(); ok {
										st.DeleteTarget.Set(it.Entry.Path)
									}
								},
							},
						},
					}
				},
			},
		},
	}
}

// SidebarFooter builds the bottom Settings entry pinned at the bottom of the
// sidebar (Quiet.md style).
func SidebarFooter(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.View{
		Style: core.Style{
			Padding: core.Edges{Left: chromeInset, Right: chromeInset, Top: 8, Bottom: 12},
			Width:   core.Pct(100),
		},
		Children: []core.Node{
			base.Button{
				TestID: "settings-btn",
				OnPress: func(core.PressEvent) {
					if st.Page.GetUntracked() == PageSettings {
						st.CloseSettings()
					} else {
						st.OpenSettings()
					}
				},
				StyleFunc: func() core.Style {
					bg := core.Color(0)
					if st.Page.Get() == PageSettings {
						bg = colors.Hover()
					}
					return core.Style{
						Group:        "sidebar-footer-btn",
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
						SVG: lucide.Settings(),
						StyleFunc: func() core.Style {
							return core.Style{
								Width:      core.Pt(iconStandard),
								Height:     core.Pt(iconStandard),
								Color:      colors.Muted(),
								FlexShrink: 0,
								GroupStyle: &core.GroupStyle{
									Hover: &core.Style{Color: colors.Text()},
								},
							}
						},
					},
					core.Text{
						ContentFunc: func() string { return locales.Settings(cx) },
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize: 13,
								Color:    colors.Muted(),
								GroupStyle: &core.GroupStyle{
									Hover: &core.Style{Color: colors.Text()},
								},
							}
						},
					},
				},
			},
		},
	}
}

// ensure workspace import usage stays explicit.
var _ *workspace.Entry
