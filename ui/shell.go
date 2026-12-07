package ui

import (
	"math"
	"os"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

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
//   - a shared Chrome/Acrylic backdrop and hidden system title bar (48pt caption area;
//     the 0.5.0 launch option doesn't reach the Windows main window, so this stays runtime-set)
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
							// Reading progress as a small ring with a percentage,
							// replacing the bar that used to sit under the header.
							readingRing(cx, st),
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
