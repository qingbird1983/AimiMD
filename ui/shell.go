package ui

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/document"
	"aimimd/internal/session"
	"aimimd/locales"
)

const (
	// sidebarMinWidth / sidebarMaxWidth / sidebarDefaultWidth constrain the resizable sidebar.
	sidebarMinWidth     core.Points = 220
	sidebarMaxWidth     core.Points = 420
	sidebarDefaultWidth core.Points = 260
	// maxExpandedDirs bounds the session's expanded-folder map.
	maxExpandedDirs = 4096
)

// Shell renders AimiMD's frameless two-pane desktop window with:
//   - a shared Chrome/Acrylic backdrop and hidden system title bar (48pt caption area)
//   - a full-height left sidebar (file tree in main view, category nav in Settings)
//   - a clean edge-to-edge right content pane separated by a 1px hairline divider
//   - full-width 48pt draggable top areas supporting left-drag window move and double-click maximize
func Shell(cx *core.Scope, st *AppState) core.Node {
	if desktop.IsAvailable(cx) {
		desktop.SetTitleBar(cx, desktop.TitleBarHidden, nsui.HeaderHeight)
		if cx.Env().OS() != core.OSMacOS {
			desktop.SetWindowControls(cx, desktop.WindowControls{Hidden: true})
		}
	}
	colors := nsui.ColorsOf(cx)

	return core.View{
		TestID: "app-root",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background: nsui.Chrome(cx),
				Color:      colors.Text(),
			}
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				switch st.Page.Get() {
				case PageLoading:
					return LoadingPage(cx, st)
				case PageSettings:
					return SettingsPage(cx, st)
				default:
					return mainShell(cx, st)
				}
			}),
			promptDialog(cx, st),
			deleteDialog(cx, st),
			conflictDialog(cx, st),
			docInfoDialog(cx, st),
			shortcutsDialog(cx, st),
			core.Show{
				When: st.QuickOpen.Get,
				Then: func(cx *core.Scope) core.Node { return QuickDialog(cx, st) },
			},
			// The toast overlay spans the window even while empty. Keeping it
			// off the title bar leaves the native drag hit test to the shell.
			nsui.Toasts{Toaster: st.Toaster, Placement: nsui.ToastBottom, TestID: "app-toasts"},
		},
	}
}

// LoadingPage covers the window while a picked folder is scanned.
func LoadingPage(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.View{
		TestID: "workspace-loading",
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
			core.View{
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
			},
			core.View{
				Style: core.Style{
					FlexGrow:       1,
					FlexShrink:     core.Shrink(1),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            10,
					Padding:        core.All(32),
				},
				Children: []core.Node{
					core.Text{
						TestID: "workspace-loading-title",
						ContentFunc: func() string {
							return locales.OpenFolder(cx) + "…"
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:   15,
								FontWeight: core.FontWeightMedium,
								Color:      colors.Text(),
							}
						},
					},
					core.Text{
						TestID:      "workspace-loading-path",
						MaxLines:    2,
						ContentFunc: func() string { return st.LoadingPath.Get() },
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:  12,
								Color:     colors.Muted(),
								TextAlign: core.TextAlignCenter,
							}
						},
					},
				},
			},
		},
	}
}

// titleBarRightReserve returns the right padding needed in a top 48pt bar so
// controls stay clear of system caption buttons (or sit 8pt from the right edge
// when AimiMD draws its own window controls).
func titleBarRightReserve(cx *core.Scope) core.Points {
	if usesCustomWindowControls(cx) {
		return 8
	}
	return desktop.TitleBar(cx).Right + 8
}

// unsavedDot renders the shared 6pt unsaved-file marker used across the
// breadcrumb trail, sidebar tree and status bar.
func unsavedDot(cx *core.Scope) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Width:        core.Pt(6),
				Height:       core.Pt(6),
				CornerRadius: 3,
				Background:   colors.Info(),
				FlexShrink:   core.Shrink(0),
			}
		},
	}
}

// mainShell renders the main workspace/document window as a clean left-right
// split: resizable Chrome/Mica sidebar on the left, full-height content pane on
// the right.
func mainShell(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	env := cx.Env()

	isSidebarOpen := func() bool { return st.Settings.Get().ShowSidebar }
	clampSidebarWidth := func(w core.Points) core.Points {
		w = core.Points(math.Round(float64(w)))
		if w < sidebarMinWidth {
			w = sidebarMinWidth
		}
		if w > sidebarMaxWidth {
			w = sidebarMaxWidth
		}
		maxAvail := env.Window().Width - 120
		if maxAvail > sidebarMinWidth && w > maxAvail {
			w = maxAvail
		}
		return w
	}
	sidebarWidth := func() core.Points {
		w := core.Points(st.Settings.Get().SidebarWidth)
		if st.ResizeDragging.Get() {
			w = core.Points(st.SidebarWidthLive.Get())
		}
		if w <= 0 {
			w = sidebarDefaultWidth
		}
		return clampSidebarWidth(w)
	}
	setSidebarWidth := func(w core.Points) {
		st.UpdateSettings(func(s *session.Settings) { s.SidebarWidth = float64(clampSidebarWidth(w)) })
	}
	setSidebarWidthLive := func(w core.Points) {
		st.SidebarWidthLive.Set(float64(clampSidebarWidth(w)))
	}

	sidebarToggleBtn := func(testID string) core.Node {
		return toolbarIcon{
			TestID: testID,
			Icon:   lucide.PanelLeft,
			Label:  func() string { return locales.ToggleSidebar(cx) },
			OnPress: func() {
				st.UpdateSettings(func(s *session.Settings) { s.ShowSidebar = !s.ShowSidebar })
			},
		}.render(cx)
	}

	// Left sidebar column (transparent over Chrome/Mica) + 1px divider with resize handle.
	leftSidebar := core.Show{
		When: isSidebarOpen,
		Then: func(cx *core.Scope) core.Node {
			var dragStart core.Points
			return core.View{
				Style: core.Style{
					Direction:  core.Row,
					FlexShrink: core.Shrink(0),
					Height:     core.Pct(100),
					ZIndex:     1,
				},
				Children: []core.Node{
					core.View{
						TestID: "sidebar-panel",
						OnFileDrop: func(uris []string) {
							for _, uri := range uris {
								f, err := core.FileFromURL(uri)
								if err != nil {
									continue
								}
								if info, err := os.Stat(f.Path); err == nil && info.IsDir() {
									st.AddWorkspaceRoot(f.Path)
									continue
								}
								st.OpenDocumentFromUser(f.Path)
							}
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Width:      core.Pt(sidebarWidth()),
								Height:     core.Pct(100),
								MinHeight:  core.Pt(0),
								FlexShrink: core.Shrink(0),
								Overflow:   core.Hidden,
							}
						},
						Children: []core.Node{
							sidebarGlassBackdrop(cx, st),
							// Sidebar top header (48pt tall, draggable across its empty space).
							core.View{
								TestID:  "sidebar-header",
								Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
								StyleFunc: func() core.Style {
									safe := core.Insets(cx)
									lead := desktop.TitleBar(cx).Left + safe.Left
									return core.Style{
										Direction:      core.Row,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifySpaceBetween,
										Height:         core.Pt(nsui.ShellHeaderHeight(cx) + safe.Top),
										Padding: core.Edges{
											Top:   safe.Top,
											Left:  chromeInset + lead,
											Right: chromeInset,
										},
										FlexShrink: core.Shrink(0),
									}
								},
								Children: []core.Node{
									sidebarToggleBtn("sidebar-toggle-btn"),
									core.View{
										Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2},
										Children: []core.Node{
											toolbarIcon{TestID: "sidebar-open-folder", Icon: lucide.FolderOpen, Label: func() string { return locales.OpenFolder(cx) }, Size: 26, OnPress: st.PickWorkspaceDialog}.render(cx),
											toolbarIcon{TestID: "sidebar-open-file", Icon: lucide.FileText, Label: func() string { return locales.OpenFile(cx) }, Size: 26, OnPress: st.PickFileDialog}.render(cx),
											toolbarIcon{TestID: "sidebar-refresh", Icon: lucide.RefreshCw, Label: func() string { return locales.Refresh(cx) }, Size: 26, OnPress: st.RefreshAllProjects}.render(cx),
										},
									},
								},
							},
							core.View{
								Style: core.Style{
									FlexGrow:   1,
									FlexShrink: core.Shrink(1),
									MinHeight:  core.Pt(0),
								},
								Children: []core.Node{
									SidebarTree(cx, st),
								},
							},
							core.View{
								TestID: "sidebar-footer",
								Style: core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									FlexShrink: core.Shrink(0),
								},
								Children: []core.Node{
									SidebarFooter(cx, st),
								},
							},
						},
					},
					// 1px vertical divider between sidebar and content pane with a resize handle.
					// Resize band straddling the sidebar edge: a 9pt hit area with a
					// 2x20 grip that follows the pointer.
					core.View{
						TestID: "sidebar-resize",
						Style: core.Style{
							Position:   core.Relative,
							Width:      core.Pt(9),
							Height:     core.Pct(100),
							Margin:     core.Edges{Left: core.Points(-4), Right: core.Points(-4)},
							FlexShrink: core.Shrink(0),
							ZIndex:     2,
						},
						OnLayout: func(b core.Bounds) {
							st.ResizeHeight.Set(float64(b.Size.Height))
						},
						OnMouseEnter: func(e core.MouseEvent) {
							st.ResizeHot.Set(true)
							st.ResizeY.Set(float64(e.Position.Y))
						},
						OnMouseMove: func(e core.MouseEvent) {
							st.ResizeHot.Set(true)
							st.ResizeY.Set(float64(e.Position.Y))
						},
						OnMouseLeave: func(core.MouseEvent) {
							st.ResizeHot.Set(false)
						},
						Children: []core.Node{
							base.ResizeHandle{
								Label:     locales.For(cx).ToggleSidebar(),
								Thickness: 9,
								Edge:      base.HandleLeading,
								OnDragStart: func() {
									dragStart = sidebarWidth()
									st.SidebarWidthLive.Set(float64(dragStart))
									st.ResizeDragging.Set(true)
								},
								OnDragMove: func(d core.Points) {
									setSidebarWidthLive(dragStart + d)
								},
								OnDragEnd: func(d core.Points) {
									setSidebarWidthLive(dragStart + d)
									setSidebarWidth(dragStart + d)
									st.ResizeDragging.Set(false)
								},
								OnDoublePress: func() {
									setSidebarWidth(sidebarDefaultWidth)
								},
								// The grip is the app's; the handle keeps its cursor and hit area.
								StyleFunc: func() core.Style {
									return core.Style{Background: core.Color(0)}
								},
							},
							core.Show{
								When: func() bool {
									return st.ResizeHot.Get() || st.ResizeDragging.Get()
								},
								Then: func(cx *core.Scope) core.Node {
									return core.View{
										TestID: "sidebar-resize-grip",
										StyleFunc: func() core.Style {
											top := st.ResizeY.Get() - 10
											if h := st.ResizeHeight.Get(); h > 20 && top > h-20 {
												top = h - 20
											}
											if top < 0 {
												top = 0
											}
											return core.Style{
												Position:     core.Absolute,
												Top:          core.Pt(core.Points(top)),
												Left:         core.Pt(3.5),
												Width:        core.Pt(2),
												Height:       core.Pt(20),
												CornerRadius: 1,
												Background:   nsui.Alpha(colors.Text(), 0.45),
											}
										},
									}
								},
							},
						},
					},
				},
			}
		},
	}

	// Header breadcrumb trail with WindowDragOn so all non-button header space
	// responds cleanly to window drag and double-click maximize.
	headerCrumbs := core.View{
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        8,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			Height:     core.Pct(100),
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				crumbs := st.CurrentCrumbs()
				if len(crumbs) == 0 {
					return nil
				}
				labels := make([]string, len(crumbs))
				for i, c := range crumbs {
					labels[i] = c.Name
				}
				return core.View{
					Style: core.Style{
						Direction:  core.Row,
						AlignItems: core.AlignCenter,
						Gap:        6,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
					},
					Children: []core.Node{
						nsui.Breadcrumbs{
							TestID: "breadcrumbs",
							Items:  labels,
							OnSelect: func(idx int) {
								if idx < 0 || idx >= len(crumbs) {
									return
								}
								target := crumbs[idx]
								if target.IsDir {
									st.OpenFolderInWorkspace(target.Path)
								}
							},
						},
						core.Show{
							When: func() bool { return st.Page.Get() == PageDocument && st.DocDirty.Get() },
							Then: func(cx *core.Scope) core.Node { return unsavedDot(cx) },
						},
					},
				}
			}),
		},
	}

	// Header right-side actions: New (+), Outline toggle, Find, More (⋯).
	headerActions := core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        4,
			FlexShrink: core.Shrink(0),
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return st.Page.Get() == PageDocument && st.Doc.Get() != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
						Children: []core.Node{
							translateProgress(cx, st),
							toolbarIcon{
								TestID:   "translate-btn",
								Icon:     lucide.Languages,
								Label:    func() string { return locales.Translate(cx) },
								Selected: st.TranslateMode.Get,
								OnPress:  st.RequestTranslate,
							}.render(cx),
						},
					}
				},
			},
			core.Show{
				When: func() bool { return st.Workspace.Get() != nil },
				Then: func(cx *core.Scope) core.Node {
					return toolbarIcon{
						TestID:  "new-file-btn",
						Icon:    lucide.Plus,
						Label:   func() string { return locales.NewFile(cx) },
						OnPress: func() { st.OpenPromptNewFile("") },
					}.render(cx)
				},
			},
			core.Show{
				When: func() bool { return st.Page.Get() == PageLibrary },
				Then: func(cx *core.Scope) core.Node { return libraryLayoutMenu(cx, st) },
			},
			core.Show{
				When: func() bool { return st.Page.Get() == PageDocument && st.Doc.Get() != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
						Children: []core.Node{
							toolbarIcon{
								TestID:   "outline-toggle-btn",
								Icon:     lucide.ListTree,
								Label:    func() string { return locales.ToggleOutline(cx) },
								Selected: func() bool { return st.Settings.Get().ShowOutline },
								OnPress: func() {
									st.UpdateSettings(func(s *session.Settings) { s.ShowOutline = !s.ShowOutline })
								},
							}.render(cx),
							toolbarIcon{
								TestID:   "find-btn",
								Icon:     lucide.Search,
								Label:    func() string { return locales.Search(cx) },
								Selected: st.FindOpen.Get,
								OnPress: func() {
									if st.FindOpen.GetUntracked() {
										st.CloseFind()
									} else {
										st.OpenFind(false)
									}
								},
							}.render(cx),
							moreDocumentMenu(cx, st),
						},
					}
				},
			},
		},
	}

	// Right content header: full 48pt tall matching sidebar-header and Windows caption buttons.
	contentHeader := core.View{
		TestID:  "content-header",
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		StyleFunc: func() core.Style {
			safe := core.Insets(cx)
			leftPad := core.Points(16)
			if !isSidebarOpen() {
				leftPad = chromeInset + desktop.TitleBar(cx).Left + safe.Left
			}
			return core.Style{
				Direction:  core.Row,
				AlignItems: core.AlignCenter,
				Gap:        8,
				Height:     core.Pt(nsui.ShellHeaderHeight(cx) + safe.Top),
				FlexShrink: core.Shrink(0),
				Padding: core.Edges{
					Top:   safe.Top,
					Left:  leftPad,
					Right: titleBarRightReserve(cx) + safe.Right,
				},
			}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool { return !isSidebarOpen() },
				Then: func(cx *core.Scope) core.Node {
					return sidebarToggleBtn("sidebar-toggle-collapsed-btn")
				},
			},
			headerCrumbs,
			headerActions,
			core.Show{
				When: func() bool {
					return usesCustomWindowControls(cx) &&
						(st.Workspace.Get() != nil || (st.Page.Get() == PageDocument && st.Doc.Get() != nil))
				},
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						StyleFunc: func() core.Style {
							return core.Style{
								Width:      core.Pt(1),
								Height:     core.Pt(14),
								Background: colors.Line(),
								Margin:     core.Symmetric(0, 4),
								FlexShrink: core.Shrink(0),
							}
						},
					}
				},
			},
			windowControls(cx),
		},
	}

	mainStage := core.View{
		TestID: "main-stage",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				switch st.Page.Get() {
				case PageLibrary:
					return LibraryView(cx, st)
				case PageDocument:
					return DocumentView(cx, st)
				default:
					return WelcomeView(cx, st)
				}
			}),
		},
	}

	rightPane := core.View{
		TestID: "content",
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
			contentHeader,
			mainStage,
		},
	}

	return core.View{
		TestID: "app-shell",
		Style: core.Style{
			Direction:  core.Row,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			leftSidebar,
			rightPane,
		},
	}
}

// DocumentView composes banners (read-only encoding / external change), the
// inline FindBar, Quiet.md's left OutlinePane, Read/Split/Edit panes, and
// the edit-only StatusBar.
func DocumentView(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	// Read-only encoding notice banner.
	readOnlyBanner := core.Show{
		When: st.DocReadOnly.Get,
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "readonly-banner",
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Padding:    core.Symmetric(8, 16),
					Gap:        12,
					FlexShrink: core.Shrink(0),
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background:  colors.Inset(),
						Borders:     core.Edges{Bottom: 1},
						BorderColor: colors.Border(),
					}
				},
				Children: []core.Node{
					core.Icon{
						SVG: lucide.TriangleAlert(),
						StyleFunc: func() core.Style {
							return core.Style{Width: core.Pt(iconStandard), Height: core.Pt(iconStandard), Color: colors.Warn(), FlexShrink: core.Shrink(0)}
						},
					},
					core.Text{
						ContentFunc: func() string { return locales.ReadOnlyEncodingNotice(cx) },
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 13, Color: colors.Text(), FlexGrow: 1, FlexShrink: core.Shrink(1)}
						},
					},
					nsui.Button{
						TestID:   "readonly-save-as",
						TextFunc: func() string { return locales.SaveAs(cx) },
						Variant:  nsui.ButtonSecondary,
						Size:     nsui.SizeSmall,
						OnPress:  st.SaveAsDialog,
					},
				},
			}
		},
	}

	// External disk change banner.
	externalBanner := core.Show{
		When: st.DocExternalChanged.Get,
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "external-change-banner",
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Padding:    core.Symmetric(8, 16),
					Gap:        12,
					FlexShrink: core.Shrink(0),
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background:  colors.Inset(),
						Borders:     core.Edges{Bottom: 1},
						BorderColor: colors.Border(),
					}
				},
				Children: []core.Node{
					core.Icon{
						SVG: lucide.RefreshCw(),
						StyleFunc: func() core.Style {
							return core.Style{Width: core.Pt(iconStandard), Height: core.Pt(iconStandard), Color: colors.Text(), FlexShrink: core.Shrink(0)}
						},
					},
					core.Text{
						ContentFunc: func() string { return locales.ExternalChangedBanner(cx) },
						StyleFunc: func() core.Style {
							return core.Style{FontSize: 13, Color: colors.Text(), FlexGrow: 1, FlexShrink: core.Shrink(1)}
						},
					},
					nsui.Button{
						TestID:   "banner-reload-btn",
						TextFunc: func() string { return locales.ReloadFromDisk(cx) },
						Variant:  nsui.ButtonPrimary,
						Size:     nsui.SizeSmall,
						OnPress:  st.ReloadCurrent,
					},
					toolbarIcon{
						Icon:    lucide.X,
						Label:   func() string { return locales.Close(cx) },
						Size:    28,
						OnPress: func() { st.DocExternalChanged.Set(false) },
					}.render(cx),
				},
			}
		},
	}

	readingProgress := core.Show{
		When: func() bool { return st.Settings.Get().ViewMode != session.ViewEdit },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "reading-progress",
				Style: core.Style{
					Height:     core.Pt(2),
					FlexShrink: core.Shrink(0),
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Height:     core.Pt(2),
						FlexShrink: core.Shrink(0),
						Background: nsui.Alpha(colors.Text(), 0.06),
					}
				},
				Children: []core.Node{
					core.View{
						StyleFunc: func() core.Style {
							blocks := len(st.DocIndex.Get().Blocks)
							top := st.TopBlock.Get()
							p := 0.0
							if blocks > 1 {
								p = float64(top) / float64(blocks-1)
							}
							p = math.Min(1, math.Max(0, p))
							return core.Style{
								Height:     core.Pct(100),
								Width:      core.Pct(float32(p * 100)),
								Background: nsui.Alpha(colors.Text(), 0.18),
							}
						},
					},
				},
			}
		},
	}

	bodyArea := core.View{
		TestID: "doc-body",
		Style: core.Style{
			Direction:  core.Row,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			// Left outline panel (Quiet.md placement, plan §4.3).
			core.Show{
				When: func() bool { return st.Settings.Get().ShowOutline },
				Then: func(cx *core.Scope) core.Node {
					return OutlinePane(cx, st)
				},
			},
			// Active document mode: Read, Split, or Edit.
			core.View{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					MinHeight:  core.Pt(0),
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						if st.TranslateMode.Get() {
							return TranslatePane(cx, st)
						}
						switch st.Settings.Get().ViewMode {
						case session.ViewEdit:
							return EditorPane(cx, st)
						case session.ViewSplit:
							return nsui.ResizablePanelGroup{
								TestID: "split-panes",
								Axis:   base.Horizontal,
								Style: core.Style{
									FlexGrow:   1,
									FlexShrink: core.Shrink(1),
									MinWidth:   core.Pt(0),
									MinHeight:  core.Pt(0),
								},
								Panels: []base.ResizablePanel{
									{
										MinSize: 220,
										Style: core.Style{
											FlexGrow:   1,
											FlexShrink: core.Shrink(1),
											MinWidth:   core.Pt(0),
											MinHeight:  core.Pt(0),
										},
										Children: []core.Node{EditorPane(cx, st)},
									},
									{
										MinSize: 220,
										Style: core.Style{
											FlexGrow:   1,
											FlexShrink: core.Shrink(1),
											MinWidth:   core.Pt(0),
											MinHeight:  core.Pt(0),
										},
										Children: []core.Node{PreviewPane(cx, st)},
									},
								},
							}
						default:
							return PreviewPane(cx, st)
						}
					}),
				},
			},
		},
	}

	return core.View{
		TestID: "document-view",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			readOnlyBanner,
			externalBanner,
			FindBar(cx, st),
			readingProgress,
			bodyArea,
			StatusBar(cx, st),
			core.Show{
				When: func() bool { return st.ImageViewer.Get().Open },
				Then: func(cx *core.Scope) core.Node { return ImageViewerOverlay(cx, st) },
			},
		},
	}
}

// moreDocumentMenu renders the Quiet.md top-right "⋯" menu tailored to phase-1 scope (plan §4.3).
func moreDocumentMenu(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	return nsui.Menu{
		TestID: "more-menu",
		LabelFunc: func() string {
			return locales.MoreActions(cx)
		},
		Trigger: nsui.Button{
			Variant:  nsui.ButtonGhost,
			Icon:     lucide.Ellipsis,
			IconSize: iconStandard,
			Side:     32,
			Tint:     colors.Muted,
		},
		Children: []core.Node{
			nsui.MenuLabel{Text: locales.For(cx).ViewMode()},
			nsui.MenuItem{
				TestID:   "menu-view-read",
				TextFunc: func() string { return locales.ViewRead(cx) },
				Icon:     lucide.BookOpen,
				Checked:  func() bool { return st.Settings.Get().ViewMode == session.ViewRead },
				OnSelect: func() { st.SetViewMode(session.ViewRead) },
			},
			nsui.MenuItem{
				TestID:   "menu-view-split",
				TextFunc: func() string { return locales.ViewSplit(cx) },
				Icon:     lucide.Columns2,
				Checked:  func() bool { return st.Settings.Get().ViewMode == session.ViewSplit },
				OnSelect: func() { st.SetViewMode(session.ViewSplit) },
			},
			nsui.MenuItem{
				TestID:   "menu-view-edit",
				TextFunc: func() string { return locales.ViewEdit(cx) },
				Icon:     lucide.Pencil,
				Checked:  func() bool { return st.Settings.Get().ViewMode == session.ViewEdit },
				OnSelect: func() { st.SetViewMode(session.ViewEdit) },
			},
			nsui.MenuSeparator{},
			nsui.Submenu{
				Text: locales.For(cx).PageWidth(),
				Icon: lucide.MoveHorizontal,
				Children: []core.Node{
					nsui.MenuItem{
						TextFunc: func() string { return locales.PageWidthCompact(cx) },
						Checked:  func() bool { return st.Settings.Get().PageWidth == 640 },
						OnSelect: func() { st.UpdateSettings(func(s *session.Settings) { s.PageWidth = 640 }) },
					},
					nsui.MenuItem{
						TextFunc: func() string { return locales.PageWidthStandard(cx) },
						Checked:  func() bool { return st.Settings.Get().PageWidth == 720 },
						OnSelect: func() { st.UpdateSettings(func(s *session.Settings) { s.PageWidth = 720 }) },
					},
					nsui.MenuItem{
						TextFunc: func() string { return locales.PageWidthWide(cx) },
						Checked:  func() bool { return st.Settings.Get().PageWidth == 880 },
						OnSelect: func() { st.UpdateSettings(func(s *session.Settings) { s.PageWidth = 880 }) },
					},
					nsui.MenuItem{
						TextFunc: func() string { return locales.PageWidthFull(cx) },
						Checked:  func() bool { return st.Settings.Get().PageWidth == 0 },
						OnSelect: func() { st.UpdateSettings(func(s *session.Settings) { s.PageWidth = 0 }) },
					},
				},
			},
			nsui.MenuItem{
				TestID:   "menu-find-replace",
				TextFunc: func() string { return locales.FindAndReplace(cx) },
				Icon:     lucide.Search,
				Shortcut: "Ctrl+H",
				OnSelect: func() { st.OpenFind(true) },
			},
			nsui.MenuSeparator{},
			nsui.MenuItem{
				TextFunc: func() string { return locales.RevealInExplorer(cx) },
				Icon:     lucide.FolderOpen,
				OnSelect: st.RevealCurrent,
			},
			nsui.MenuItem{
				TestID:   "menu-copy-md",
				TextFunc: func() string { return locales.CopyAsMarkdown(cx) },
				Icon:     lucide.Copy,
				OnSelect: st.CopyMarkdown,
			},
			nsui.MenuItem{
				TestID:   "menu-insert-images",
				TextFunc: func() string { return locales.InsertImages(cx) },
				Icon:     lucide.ImagePlus,
				OnSelect: st.InsertImages,
			},
			nsui.MenuItem{
				TestID:   "menu-export-html",
				TextFunc: func() string { return locales.ExportHTML(cx) },
				Icon:     lucide.FileDown,
				OnSelect: st.ExportHTML,
			},
			nsui.MenuItem{
				TestID:   "menu-doc-info",
				TextFunc: func() string { return locales.DocInfo(cx) },
				Icon:     lucide.Info,
				OnSelect: func() { st.DocInfoOpen.Set(true) },
			},
			nsui.MenuItem{
				TestID:   "menu-shortcuts",
				TextFunc: func() string { return locales.Shortcuts(cx) },
				Icon:     lucide.Keyboard,
				OnSelect: func() { st.ShortcutsOpen.Set(true) },
			},
			nsui.MenuSeparator{},
			nsui.MenuItem{
				TestID:   "menu-delete-doc",
				TextFunc: func() string { return locales.DeleteFile(cx) },
				Icon:     lucide.Trash,
				Variant:  nsui.MenuItemDanger,
				OnSelect: func() {
					if doc := st.Doc.GetUntracked(); doc != nil && doc.Path != "" {
						st.DeleteTarget.Set(doc.Path)
					}
				},
			},
		},
	}
}

func promptDialog(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	return nsui.Dialog{
		TestID: "prompt-dialog",
		Open:   func() bool { return st.PromptKind.Get() != PromptNone },
		OnClose: func() {
			st.PromptKind.Set(PromptNone)
		},
		OnConfirm: st.SubmitPrompt,
		TitleFunc: func() string {
			tr := locales.For(cx)
			switch st.PromptKind.Get() {
			case PromptNewFile:
				return tr.NewFileTitle()
			case PromptNewFolder:
				return tr.NewFolderTitle()
			case PromptRename:
				return tr.RenameTitle()
			default:
				return ""
			}
		},
		DescriptionFunc: func() string {
			tr := locales.For(cx)
			switch st.PromptKind.Get() {
			case PromptNewFile:
				return tr.NewFilePrompt()
			case PromptNewFolder:
				return tr.NewFolderPrompt()
			case PromptRename:
				return tr.RenamePrompt()
			default:
				return ""
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 8},
				Children: []core.Node{
					nsui.Input{
						TestID:    "prompt-input",
						Value:     st.PromptValue.Get,
						OnChange:  st.PromptValue.Set,
						AutoFocus: true,
						OnSubmit:  func(string) { st.SubmitPrompt() },
					},
					core.Show{
						When: func() bool { return st.PromptError.Get() != "" },
						Then: func(cx *core.Scope) core.Node {
							return core.Text{
								TestID:      "prompt-error",
								ContentFunc: st.PromptError.Get,
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 12, Color: colors.Danger()}
								},
							}
						},
					},
				},
			},
		},
		Footer: []core.Node{
			nsui.Button{
				TestID:   "prompt-cancel",
				TextFunc: func() string { return locales.Cancel(cx) },
				Variant:  nsui.ButtonOutline,
				OnPress:  func() { st.PromptKind.Set(PromptNone) },
			},
			nsui.Button{
				TestID:   "prompt-confirm",
				TextFunc: func() string { return locales.Confirm(cx) },
				Variant:  nsui.ButtonPrimary,
				OnPress:  st.SubmitPrompt,
			},
		},
	}
}

func deleteDialog(cx *core.Scope, st *AppState) core.Node {
	return nsui.AlertDialog{
		TestID: "delete-dialog",
		Open:   func() bool { return st.DeleteTarget.Get() != "" },
		OnClose: func() {
			st.DeleteTarget.Set("")
		},
		Title: locales.For(cx).DeleteTitle(),
		DescriptionFunc: func() string {
			target := st.DeleteTarget.Get()
			if target == "" {
				return ""
			}
			return locales.For(cx).DeleteMessage(filepath.Base(target))
		},
		Actions: []nsui.AlertAction{
			{
				TestID:   "delete-cancel",
				TextFunc: func() string { return locales.Cancel(cx) },
				Variant:  nsui.ButtonOutline,
				OnPress:  func() { st.DeleteTarget.Set("") },
			},
			{
				TestID:   "delete-confirm",
				TextFunc: func() string { return locales.DeleteFile(cx) },
				Variant:  nsui.ButtonDanger,
				OnPress:  st.ConfirmDeleteTarget,
			},
		},
	}
}

func conflictDialog(cx *core.Scope, st *AppState) core.Node {
	return nsui.AlertDialog{
		TestID: "conflict-dialog",
		Open:   st.ConflictOpen.Get,
		OnClose: func() {
			st.pendingAfterSave = nil
			st.ConflictOpen.Set(false)
		},
		Title: locales.For(cx).SaveConflictTitle(),
		DescriptionFunc: func() string {
			doc := st.Doc.Get()
			name := ""
			if doc != nil {
				name = filepath.Base(doc.Path)
			}
			return locales.For(cx).SaveConflictMessage(name)
		},
		Actions: []nsui.AlertAction{
			{
				TestID:   "conflict-cancel",
				TextFunc: func() string { return locales.Cancel(cx) },
				Variant:  nsui.ButtonOutline,
				OnPress: func() {
					st.pendingAfterSave = nil
					st.ConflictOpen.Set(false)
				},
			},
			{
				TestID:   "conflict-save-copy",
				TextFunc: func() string { return locales.ConflictSaveCopy(cx) },
				Variant:  nsui.ButtonSecondary,
				OnPress:  st.SaveConflictCopy,
			},
			{
				TestID:   "conflict-reload",
				TextFunc: func() string { return locales.ConflictReload(cx) },
				Variant:  nsui.ButtonSecondary,
				OnPress:  st.ReloadCurrent,
			},
			{
				TestID:   "conflict-overwrite",
				TextFunc: func() string { return locales.ConflictOverwrite(cx) },
				Variant:  nsui.ButtonDanger,
				OnPress:  func() { st.SaveCurrent(true) },
			},
		},
	}
}

func docInfoDialog(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	infoRow := func(label func() string, value func() string, numeric bool) core.Node {
		return core.View{
			Style: core.Style{
				Direction:      core.Row,
				JustifyContent: core.JustifySpaceBetween,
				Gap:            16,
				Padding:        core.Symmetric(4, 0),
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: label,
					StyleFunc:   func() core.Style { return core.Style{FontSize: 13, Color: colors.Muted(), FlexShrink: core.Shrink(0)} },
				},
				core.Text{
					ContentFunc: value,
					MaxLines:    2,
					StyleFunc: func() core.Style {
						s := core.Style{
							FontSize:   13,
							Color:      colors.Text(),
							FlexShrink: core.Shrink(1),
							TextAlign:  core.TextAlignEnd,
						}
						if numeric {
							s.FontVariant = core.FontTabularNums
						}
						return s
					},
				},
			},
		}
	}

	return nsui.Dialog{
		TestID:    "doc-info-dialog",
		Open:      st.DocInfoOpen.Get,
		OnClose:   func() { st.DocInfoOpen.Set(false) },
		TitleFunc: func() string { return locales.DocInfoTitle(cx) },
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 4},
				Children: []core.Node{
					infoRow(func() string { return locales.DocInfoPath(cx) }, func() string {
						if d := st.Doc.Get(); d != nil {
							return d.Path
						}
						return ""
					}, false),
					infoRow(func() string { return locales.DocInfoWords(cx) }, func() string {
						return fmt.Sprintf("%d", st.DocIndex.Get().WordCount)
					}, true),
					infoRow(func() string { return locales.DocInfoChars(cx) }, func() string {
						return fmt.Sprintf("%d", st.DocIndex.Get().CharCount)
					}, true),
					infoRow(func() string { return locales.DocInfoLines(cx) }, func() string {
						return fmt.Sprintf("%d", st.DocIndex.Get().LineCount)
					}, true),
					infoRow(func() string { return locales.DocInfoEncoding(cx) }, func() string {
						d := st.Doc.Get()
						if d == nil {
							return ""
						}
						if d.Encoding == document.EncodingUnsupported {
							return locales.EncodingUnsupported(cx)
						}
						return string(d.Encoding)
					}, false),
					infoRow(func() string { return locales.DocInfoLineEnding(cx) }, func() string {
						if d := st.Doc.Get(); d != nil {
							return string(d.LineEnding)
						}
						return ""
					}, false),
				},
			},
		},
		Footer: []core.Node{
			nsui.Button{
				TextFunc: func() string { return locales.Close(cx) },
				Variant:  nsui.ButtonPrimary,
				OnPress:  func() { st.DocInfoOpen.Set(false) },
			},
		},
	}
}

func shortcutsDialog(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	keycap := func(k string) core.Node {
		return core.View{
			StyleFunc: func() core.Style {
				return core.Style{
					Background:   colors.Inset(),
					BorderWidth:  1,
					BorderColor:  colors.Border(),
					CornerRadius: 6,
					Padding:      core.Symmetric(2, 6),
					MinWidth:     core.Pt(24),
					AlignItems:   core.AlignCenter,
				}
			},
			Children: []core.Node{
				core.Text{
					Content: k,
					StyleFunc: func() core.Style {
						return core.Style{
							FontFamily: core.FontMonospace,
							FontSize:   12,
							Color:      colors.Text(),
						}
					},
				},
			},
		}
	}
	shortcutRow := func(keys string, desc func() string) core.Node {
		var caps []core.Node
		for _, chord := range strings.Split(keys, " / ") {
			if len(caps) > 0 {
				caps = append(caps, core.Text{
					Content:   "/",
					StyleFunc: func() core.Style { return core.Style{FontSize: 12, Color: colors.Faint()} },
				})
			}
			for _, k := range strings.Split(chord, "+") {
				caps = append(caps, keycap(k))
			}
		}
		return core.View{
			Style: core.Style{
				Direction:      core.Row,
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Padding:        core.Symmetric(4, 0),
				Gap:            16,
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: desc,
					StyleFunc:   func() core.Style { return core.Style{FontSize: 13, Color: colors.Text()} },
				},
				core.View{
					Style: core.Style{
						Direction:  core.Row,
						AlignItems: core.AlignCenter,
						Gap:        4,
						FlexShrink: core.Shrink(0),
					},
					Children: caps,
				},
			},
		}
	}

	return nsui.Dialog{
		TestID:    "shortcuts-dialog",
		Open:      st.ShortcutsOpen.Get,
		OnClose:   func() { st.ShortcutsOpen.Set(false) },
		TitleFunc: func() string { return locales.ShortcutsTitle(cx) },
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 4},
				Children: []core.Node{
					shortcutRow("Ctrl+O", func() string { return locales.OpenFile(cx) }),
					shortcutRow("Ctrl+Shift+O", func() string { return locales.OpenFolder(cx) }),
					shortcutRow("Ctrl+N", func() string { return locales.NewFile(cx) }),
					shortcutRow("Ctrl+P", func() string { return locales.QuickOpen(cx) }),
					shortcutRow("Ctrl+K", func() string { return locales.QuickCommandPalette(cx) }),
					shortcutRow("Ctrl+Shift+F", func() string { return locales.SearchInLibrary(cx) }),
					shortcutRow("Ctrl+S", func() string { return locales.MenuSave(cx) }),
					shortcutRow("Ctrl+\\", func() string { return locales.MenuCycleView(cx) }),
					shortcutRow("Alt+←", func() string { return locales.BackToParent(cx) }),
					shortcutRow("Ctrl+F", func() string { return locales.MenuFind(cx) }),
					shortcutRow("Ctrl+H", func() string { return locales.MenuReplace(cx) }),
					shortcutRow("F3 / Shift+F3", func() string { return locales.FindNext(cx) }),
					shortcutRow("Ctrl+,", func() string { return locales.Settings(cx) }),
				},
			},
		},
		Footer: []core.Node{
			nsui.Button{
				TextFunc: func() string { return locales.Close(cx) },
				Variant:  nsui.ButtonPrimary,
				OnPress:  func() { st.ShortcutsOpen.Set(false) },
			},
		},
	}
}
