package ui

import (
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/session"
	"aimimd/locales"
)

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
