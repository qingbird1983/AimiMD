package ui

import (
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/locales"
)

// SidebarTree builds the virtualized project trees. Project roots are
// headings; a folder's glyph becomes its disclosure chevron on hover, and the
// row actions (+ for folders, ... for every row) appear only while hovered.
func SidebarTree(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	rows := core.NewMemoFunc(cx, func() []FlattenedTreeRow {
		return st.VisibleTreeRows()
	}, func(a, b []FlattenedTreeRow) bool { return false })

	// Build the folder list once per render instead of walking the whole tree
	// for every visible row.
	allFolders := st.FolderChoices("")

	buildRow := func(cx *core.Scope, index func() int) core.Node {
		itemAt := func() (FlattenedTreeRow, bool) {
			list := rows.Get()
			idx := index()
			if idx < 0 || idx >= len(list) {
				return FlattenedTreeRow{}, false
			}
			return list[idx], true
		}

		it, hasItem := itemAt()
		isRoot := hasItem && it.IsRoot
		isDir := hasItem && it.Entry.IsDir

		isSelected := func() bool {
			cur, ok := itemAt()
			if !ok {
				return false
			}
			switch st.Page.Get() {
			case PageDocument:
				if doc := st.Doc.Get(); doc != nil {
					return strings.EqualFold(filepath.Clean(doc.Path), filepath.Clean(cur.Entry.Path))
				}
			case PageLibrary:
				if cur.Entry.IsDir {
					return strings.EqualFold(filepath.Clean(st.CurrentFolder.Get()), filepath.Clean(cur.Entry.Path))
				}
			}
			return false
		}

		isDirtyRow := func() bool {
			cur, ok := itemAt()
			if !ok || cur.Entry.IsDir || !st.DocDirty.Get() {
				return false
			}
			doc := st.Doc.Get()
			return doc != nil && strings.EqualFold(filepath.Clean(doc.Path), filepath.Clean(cur.Entry.Path))
		}

		var moveChildren []core.Node
		if hasItem {
			src := it.Entry.Path
			// shortcut: Submenu has static Children, so each row still builds
			// one item per folder; use a lazy submenu when NSGo offers one.
			for _, dir := range allFolders {
				if underPath(dir.Path, src) {
					continue
				}
				target := dir
				moveChildren = append(moveChildren, nsui.MenuItem{
					Text:     target.DisplayName,
					Icon:     lucide.Folder,
					OnSelect: func() { st.MoveEntryTo(src, target.Path) },
				})
			}
		}

		// One menu for the right click and the row's hover "..." button.
		var menuChildren []core.Node
		if isRoot {
			menuChildren = []core.Node{
				nsui.MenuItem{
					TextFunc: func() string { return locales.OpenProject(cx) },
					Icon:     lucide.FolderOpen,
					OnSelect: func() { st.OpenFolderInWorkspace(it.Entry.Path) },
				},
				nsui.MenuItem{
					TextFunc: func() string { return locales.RevealInExplorer(cx) },
					Icon:     lucide.FolderSearch,
					OnSelect: func() {
						if desktop.IsAvailable(cx) {
							desktop.RevealFile(cx, it.Entry.Path, nil)
						}
					},
				},
				nsui.MenuSeparator{},
				nsui.MenuItem{
					TextFunc: func() string { return locales.NewFile(cx) },
					Icon:     lucide.FilePlus,
					OnSelect: func() { st.OpenPromptNewFile(it.Entry.Path) },
				},
				nsui.MenuItem{
					TextFunc: func() string { return locales.NewFolder(cx) },
					Icon:     lucide.FolderPlus,
					OnSelect: func() { st.OpenPromptNewFolder(it.Entry.Path) },
				},
				nsui.MenuSeparator{},
				nsui.MenuItem{
					TextFunc: func() string { return locales.Refresh(cx) },
					Icon:     lucide.RefreshCw,
					OnSelect: func() { st.RefreshProjectRoot(it.Entry.Path) },
				},
				nsui.MenuItem{
					TextFunc: func() string { return locales.CopyPath(cx) },
					Icon:     lucide.Copy,
					OnSelect: func() { st.CopyPath(it.Entry.Path) },
				},
				nsui.MenuSeparator{},
				nsui.MenuItem{
					TextFunc: func() string { return locales.RemoveProject(cx) },
					Icon:     lucide.X,
					Variant:  nsui.MenuItemDanger,
					OnSelect: func() { st.RemoveWorkspaceRoot(it.Entry.Path) },
				},
			}
		} else {
			menuChildren = []core.Node{
				nsui.MenuItem{
					TextFunc: func() string { return locales.NewFile(cx) },
					Icon:     lucide.FilePlus,
					OnSelect: func() {
						dir := it.Entry.Path
						if !it.Entry.IsDir {
							dir = filepath.Dir(dir)
						}
						st.OpenPromptNewFile(dir)
					},
				},
				nsui.MenuItem{
					TextFunc: func() string { return locales.NewFolder(cx) },
					Icon:     lucide.FolderPlus,
					OnSelect: func() {
						dir := it.Entry.Path
						if !it.Entry.IsDir {
							dir = filepath.Dir(dir)
						}
						st.OpenPromptNewFolder(dir)
					},
				},
				nsui.MenuSeparator{},
				nsui.MenuItem{
					TextFunc: func() string { return locales.DuplicateEntry(cx) },
					Icon:     lucide.Copy,
					OnSelect: func() { st.DuplicateEntry(it.Entry.Path) },
				},
				nsui.Submenu{
					Text:     locales.MoveTo(cx),
					Back:     locales.BackToParent(cx),
					Children: moveChildren,
				},
				nsui.MenuSeparator{},
				nsui.MenuItem{
					TextFunc: func() string { return locales.CopyPath(cx) },
					Icon:     lucide.Copy,
					OnSelect: func() { st.CopyPath(it.Entry.Path) },
				},
				nsui.MenuItem{
					TextFunc: func() string { return locales.RevealInExplorer(cx) },
					Icon:     lucide.FolderOpen,
					OnSelect: func() {
						if desktop.IsAvailable(cx) {
							desktop.RevealFile(cx, it.Entry.Path, nil)
						}
					},
				},
				nsui.MenuSeparator{},
				nsui.MenuItem{
					TextFunc: func() string { return locales.RenameFile(cx) },
					Icon:     lucide.Pencil,
					OnSelect: func() { st.OpenPromptRename(it.Entry.Path) },
				},
				nsui.MenuSeparator{},
				nsui.MenuItem{
					TextFunc: func() string { return locales.DeleteFile(cx) },
					Icon:     lucide.Trash,
					Variant:  nsui.MenuItemDanger,
					OnSelect: func() { st.DeleteTarget.Set(it.Entry.Path) },
				},
			}
		}

		nameText := func() core.Node {
			return core.Text{
				MaxLines: 1,
				ContentFunc: func() string {
					if cur, ok := itemAt(); ok {
						return cur.Entry.DisplayName
					}
					return ""
				},
				StyleFunc: func() core.Style {
					col := colors.Muted()
					weight := core.FontWeightNormal
					grow := float32(1)
					if isRoot {
						col = colors.Text()
						weight = core.FontWeightSemibold
						grow = 0
					} else if isSelected() {
						col = colors.Text()
						weight = core.FontWeightMedium
					}
					// Root names let the chevron sit right after the text;
					// other rows reserve room for the hover actions.
					right := core.Points(0)
					if !isRoot {
						right = 28
						if isDir {
							right = 52
						}
					}
					return core.Style{
						FontSize:   13,
						Color:      col,
						FontWeight: weight,
						FlexGrow:   grow,
						FlexShrink: core.Shrink(1),
						Padding:    core.Edges{Right: right},
						GroupStyle: &core.GroupStyle{
							Hover: &core.Style{Color: colors.Text()},
						},
					}
				},
			}
		}

		iconSlot := func() core.Node {
			return base.Button{
				Label: "Toggle folder",
				OnPress: func(core.PressEvent) {
					cur, ok := itemAt()
					if !ok {
						return
					}
					if cur.Entry.IsDir {
						st.ToggleDir(cur.Entry.Path)
					} else {
						st.OpenDocumentFromUser(cur.Entry.Path)
					}
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Position:       core.Relative,
						Width:          core.Pt(iconStandard),
						Height:         core.Pt(iconStandard),
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						FlexShrink:     core.Shrink(0),
					}
				},
				Children: []core.Node{
					core.Icon{
						SVGFunc: func() *core.SVG {
							cur, ok := itemAt()
							if !ok {
								return nil
							}
							if cur.Entry.IsDir {
								if cur.Expanded {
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
							s := core.Style{
								Position: core.Absolute,
								Top:      core.Pt(0),
								Left:     core.Pt(0),
								Width:    core.Pt(iconStandard),
								Height:   core.Pt(iconStandard),
								Color:    col,
							}
							cur, ok := itemAt()
							if ok && cur.Entry.IsDir && len(cur.Entry.Children) > 0 {
								s.GroupStyle = &core.GroupStyle{
									Hover: &core.Style{Opacity: core.Alpha(0)},
								}
							}
							return s
						},
					},
					core.Icon{
						SVGFunc: func() *core.SVG {
							cur, ok := itemAt()
							if !ok || !cur.Entry.IsDir || len(cur.Entry.Children) == 0 {
								return nil
							}
							if cur.Expanded {
								return lucide.ChevronDown()
							}
							return lucide.ChevronRight()
						},
						StyleFunc: func() core.Style {
							s := core.Style{
								Position: core.Absolute,
								Top:      core.Pt((iconStandard - iconInline) / 2),
								Left:     core.Pt((iconStandard - iconInline) / 2),
								Width:    core.Pt(iconInline),
								Height:   core.Pt(iconInline),
								Color:    colors.Muted(),
								Opacity:  core.Alpha(0),
							}
							cur, ok := itemAt()
							if ok && cur.Entry.IsDir && len(cur.Entry.Children) > 0 {
								s.GroupStyle = &core.GroupStyle{
									Hover: &core.Style{Opacity: core.Alpha(1), Color: colors.Text()},
								}
							}
							return s
						},
					},
				},
			}
		}

		rootChevron := func() core.Node {
			return base.Button{
				Label: "Toggle project",
				OnPress: func(core.PressEvent) {
					if cur, ok := itemAt(); ok {
						st.ToggleDir(cur.Entry.Path)
					}
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Width:          core.Pt(iconStandard),
						Height:         core.Pt(iconStandard),
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						CornerRadius:   5,
						FlexShrink:     core.Shrink(0),
						Hover:          &core.Style{Background: colors.Hover()},
					}
				},
				Children: []core.Node{
					core.Icon{
						SVGFunc: func() *core.SVG {
							if cur, ok := itemAt(); ok && cur.Expanded {
								return lucide.ChevronDown()
							}
							return lucide.ChevronRight()
						},
						Style: core.Style{
							Width:  core.Pt(iconInline),
							Height: core.Pt(iconInline),
							Color:  colors.Faint(),
						},
					},
				},
			}
		}

		// Row actions float at the row's end and fade in with the row's hover.
		rowActions := core.View{
			Style: core.Style{
				Position:   core.Absolute,
				Top:        core.Pt(0),
				Bottom:     core.Pt(0),
				Right:      core.Pt(4),
				Direction:  core.Row,
				AlignItems: core.AlignCenter,
				Gap:        2,
				Opacity:    core.Alpha(0),
				GroupStyle: &core.GroupStyle{Hover: &core.Style{Opacity: core.Alpha(1)}},
			},
			Children: []core.Node{
				core.Show{
					When: func() bool { return isDir && !isRoot },
					Then: func(cx *core.Scope) core.Node {
						return toolbarIcon{
							TestID:  "tree-add",
							Icon:    lucide.Plus,
							Label:   func() string { return locales.NewFile(cx) },
							Size:    22,
							OnPress: func() { st.OpenPromptNewFile(it.Entry.Path) },
						}.render(cx)
					},
				},
				nsui.Menu{
					TestID:    "tree-more",
					LabelFunc: func() string { return locales.More(cx) },
					Trigger: nsui.Button{
						Variant: nsui.ButtonGhost,
						Style:   core.Style{Width: core.Pt(22), Height: core.Pt(22), CornerRadius: 5},
					},
					Face: core.View{
						Style: core.Style{
							Width:          core.Pt(22),
							Height:         core.Pt(22),
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
						},
						Children: []core.Node{
							core.Icon{
								SVG:   lucide.Ellipsis(),
								Style: core.Style{Width: core.Pt(iconInline), Height: core.Pt(iconInline), Color: colors.Muted()},
							},
						},
					},
					Children: menuChildren,
				},
			},
		}

		rowButton := base.Button{
			TestID: "tree-row",
			OnPress: func(core.PressEvent) {
				cur, ok := itemAt()
				if !ok {
					return
				}
				if cur.Entry.IsDir {
					st.OpenFolderInWorkspace(cur.Entry.Path)
				} else {
					st.OpenDocumentFromUser(cur.Entry.Path)
				}
			},
			StyleFunc: func() core.Style {
				indent := core.Points(8)
				if hasItem && !isRoot && it.Depth > 1 {
					// The first level under a project lines up with the
					// project name; deeper levels keep the usual 14 step.
					indent += core.Points(it.Depth-1) * treeIndentStep
				}
				bg := core.Color(0)
				if isSelected() {
					bg = colors.Hover()
				}
				margin := core.Edges{}
				if isRoot && index() > 0 {
					// Two highlighted project rows stay 2pt apart (1 gap + 1 margin).
					margin.Top = 1
				}
				return core.Style{
					Group:        "tree-row",
					Margin:       margin,
					Direction:    core.Row,
					AlignItems:   core.AlignCenter,
					Width:        core.Pct(100),
					Height:       core.Pt(treeRowHeight),
					Padding:      core.Edges{Left: indent, Right: 8},
					Gap:          6,
					CornerRadius: 9,
					Background:   bg,
					Hover:        &core.Style{Background: colors.Hover()},
					Active:       &core.Style{Background: colors.Pressed()},
					FocusVisible: focusRing(cx),
					Transition:   hoverTransition,
				}
			},
			Children: []core.Node{
				core.Show{
					When: func() bool { return !isRoot },
					Then: func(cx *core.Scope) core.Node { return iconSlot() },
				},
				core.Show{
					When: func() bool { return isRoot },
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{
								Direction:  core.Row,
								AlignItems: core.AlignCenter,
								Gap:        2,
								FlexGrow:   1,
								FlexShrink: core.Shrink(1),
								MinWidth:   core.Pt(0),
							},
							Children: []core.Node{nameText(), rootChevron()},
						}
					},
				},
				core.Show{
					When: func() bool { return !isRoot },
					Then: func(cx *core.Scope) core.Node { return nameText() },
				},
				core.Show{
					When: isDirtyRow,
					Then: func(cx *core.Scope) core.Node { return unsavedDot(cx) },
				},
				rowActions,
			},
		}

		return nsui.ContextMenu{
			Trigger:  rowButton,
			Children: menuChildren,
		}
	}

	return core.View{
		TestID: "sidebar-tree-wrap",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
			Padding:    core.Symmetric(0, chromeInset),
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				list := rows.Get()
				if len(list) == 0 {
					return emptySidebar(cx)
				}
				var groups []core.Node
				for start := 0; start < len(list); {
					end := start + 1
					for end < len(list) && !list[end].IsRoot {
						end++
					}
					rootIndex := start
					childStart := start + 1
					count := end - childStart
					group := core.View{
						Style: core.Style{
							Direction:  core.Column,
							FlexShrink: core.Shrink(1),
							MinHeight:  core.Pt(0),
						},
						Children: []core.Node{
							buildRow(cx, func() int { return rootIndex }),
						},
					}
					if count > 0 {
						group.Children = append(group.Children, core.View{
							Style: core.Style{FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
							Children: []core.Node{
								core.List{
									TestID: "sidebar-tree",
									Count:  func() int { return count },
									Key: func(i int) any {
										l := rows.Get()
										gi := childStart + i
										if gi >= 0 && gi < len(l) {
											return l[gi].Entry.Path
										}
										return i
									},
									Gap:           1,
									EstimatedSize: treeRowHeight,
									Style:         core.Style{FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
									Row: func(cx *core.Scope, row core.ListRow) core.Node {
										return buildRow(cx, func() int { return childStart + row.Index() })
									},
								},
							},
						})
					}
					groups = append(groups, group)
					start = end
				}
				return core.View{
					Style: core.Style{
						Direction:  core.Column,
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinHeight:  core.Pt(0),
					},
					Children: groups,
				}
			}),
		},
	}
}

// emptySidebar guides the first launch: open a folder or drop one on the tree.
func emptySidebar(cx *core.Scope) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.View{
		Style: core.Style{
			Direction:  core.Column,
			AlignItems: core.AlignStart,
			Gap:        6,
			Padding:    core.Edges{Left: 8, Right: 8, Top: 16, Bottom: 8},
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return locales.EmptySidebarTitle(cx) },
				StyleFunc: func() core.Style {
					return core.Style{FontSize: 13, FontWeight: core.FontWeightMedium, Color: colors.Text()}
				},
			},
			core.Text{
				ContentFunc: func() string { return locales.EmptySidebarHint(cx) },
				StyleFunc: func() core.Style {
					return core.Style{FontSize: 12, Color: colors.Faint()}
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
			Padding: core.Edges{Left: chromeInset, Right: chromeInset, Top: 6, Bottom: 10},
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
						CornerRadius: 9,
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
								FlexShrink: core.Shrink(0),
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
