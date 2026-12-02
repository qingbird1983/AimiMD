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

// LibraryView displays the current folder's contents as a Quiet.md-style
// virtualized card grid: document cards show mini content previews (loaded
// lazily on viewport entry) and folder cards show stacked page hints + count.
func LibraryView(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	cols := core.NewSignal(cx, 3)

	entries := core.NewMemoFunc(cx, func() []*workspace.Entry {
		_ = st.TreeVersion.Get()
		ws := st.Workspace.Get()
		if ws == nil {
			return nil
		}
		return ws.EntriesIn(st.CurrentFolder.Get())
	}, func(a, b []*workspace.Entry) bool { return false })

	emptyFolder := core.View{
		TestID: "library-empty",
		Style: core.Style{
			FlexGrow:       1,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(48),
			Gap:            12,
		},
		Children: []core.Node{
			core.Icon{
				SVG: lucide.FileText(),
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(24), Height: core.Pt(24), Color: colors.Faint()}
				},
			},
			core.Text{
				ContentFunc: func() string { return locales.EmptyFolderTitle(cx) },
				StyleFunc: func() core.Style {
					return core.Style{FontSize: 14, FontWeight: core.FontWeightMedium, Color: colors.Text()}
				},
			},
			core.Text{
				ContentFunc: func() string { return locales.EmptyFolderDesc(cx) },
				StyleFunc: func() core.Style {
					return core.Style{FontSize: 13, Color: colors.Muted()}
				},
			},
			core.View{
				Style: core.Style{Margin: core.Edges{Top: 4}},
				Children: []core.Node{
					nsui.Button{
						TestID:   "empty-new-file",
						TextFunc: func() string { return locales.CreateFirstDoc(cx) },
						Icon:     lucide.Plus,
						Variant:  nsui.ButtonPrimary,
						OnPress:  func() { st.OpenPromptNewFile(st.CurrentFolder.GetUntracked()) },
					},
				},
			},
		},
	}

	return core.View{
		TestID: "library-view",
		OnLayout: func(b core.Bounds) {
			avail := b.Size.Width - 64
			n := int(avail / 212)
			if n < 1 {
				n = 1
			}
			if n > 5 {
				n = 5
			}
			if n != cols.GetUntracked() {
				cols.Set(n)
			}
		},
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
			core.Dynamic(func(cx *core.Scope) core.Node {
				numCols := cols.Get()
				return core.List{
					TestID:        "library-grid",
					NumColumns:    numCols,
					Gap:           20,
					ColumnGap:     20,
					EstimatedSize: 224,
					Count:         func() int { return len(entries.Get()) },
					Key:           func(i int) any { return i },
					Empty:         emptyFolder,
					Header:        core.View{Style: core.Style{Height: core.Pt(16), FlexShrink: core.Shrink(0)}},
					Footer:        core.View{Style: core.Style{Height: core.Pt(32), FlexShrink: core.Shrink(0)}},
					Style: core.Style{
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinHeight:  core.Pt(0),
						Padding:    core.Symmetric(0, 32),
					},
					Row: func(cx *core.Scope, row core.ListRow) core.Node {
						entryAt := func() *workspace.Entry {
							list := entries.Get()
							idx := row.Index()
							if idx < 0 || idx >= len(list) {
								return nil
							}
							return list[idx]
						}

						cardButton := base.Button{
							TestID: "library-card",
							OnPress: func(core.PressEvent) {
								e := entryAt()
								if e == nil {
									return
								}
								if e.IsDir {
									st.OpenFolderInWorkspace(e.Path)
								} else {
									st.OpenDocumentFromUser(e.Path)
								}
							},
							StyleFunc: func() core.Style {
								return core.Style{
									Group:        "lib-card",
									Width:        core.Pct(100),
									Gap:          8,
									CornerRadius: 12,
									FocusVisible: focusRing(cx),
								}
							},
							Children: []core.Node{
								// Card thumbnail surface (folder pocket vs miniature manuscript sheet).
								core.View{
									StyleFunc: func() core.Style {
										e := entryAt()
										bg := colors.Surface()
										pad := core.All(16)
										if e != nil && e.IsDir {
											bg = colors.Inset()
											pad = core.Edges{Top: 12, Left: 12, Right: 12, Bottom: 0}
										}
										return core.Style{
											Width:        core.Pct(100),
											Height:       core.Pt(176),
											CornerRadius: 12,
											BorderCurve:  core.BorderCurveContinuous,
											BorderWidth:  1,
											BorderColor:  colors.Border(),
											Background:   bg,
											Overflow:     core.Hidden,
											Padding:      pad,
											Transition:   hoverTransition,
											GroupStyle: &core.GroupStyle{
												Hover:  &core.Style{BorderColor: nsui.Alpha(colors.Text(), 0.24)},
												Active: &core.Style{BorderColor: nsui.Alpha(colors.Text(), 0.34)},
											},
										}
									},
									Children: []core.Node{
										core.Show{
											When: func() bool {
												e := entryAt()
												return e != nil && e.IsDir
											},
											Then: func(cx *core.Scope) core.Node {
												return folderCardBody(cx, entryAt)
											},
											Else: func(cx *core.Scope) core.Node {
												return docCardBody(cx, st, entryAt)
											},
										},
									},
								},
								// Card title + single non-duplicated metadata line.
								core.View{
									Style: core.Style{Gap: 2, Padding: core.Symmetric(0, 4)},
									Children: []core.Node{
										core.Text{
											MaxLines: 1,
											ContentFunc: func() string {
												if e := entryAt(); e != nil {
													return e.DisplayName
												}
												return ""
											},
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:   14,
													FontWeight: core.FontWeightMedium,
													Color:      colors.Text(),
												}
											},
										},
										core.Text{
											MaxLines: 1,
											ContentFunc: func() string {
												e := entryAt()
												if e == nil {
													return ""
												}
												if e.IsDir {
													return locales.For(cx).FolderDocCount(e.MarkdownCount)
												}
												if !e.ModTime.IsZero() {
													return e.ModTime.Local().Format("2006-01-02")
												}
												return ""
											},
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:    12,
													FontVariant: core.FontTabularNums,
													Color:       colors.Faint(),
												}
											},
										},
									},
								},
							},
						}

						return nsui.ContextMenu{
							Trigger: cardButton,
							Children: []core.Node{
								nsui.MenuItem{
									TextFunc: func() string { return locales.RenameFile(cx) },
									Icon:     lucide.Pencil,
									OnSelect: func() {
										if e := entryAt(); e != nil {
											st.OpenPromptRename(e.Path)
										}
									},
								},
								nsui.MenuItem{
									TextFunc: func() string { return locales.RevealInExplorer(cx) },
									Icon:     lucide.FolderOpen,
									OnSelect: func() {
										if e := entryAt(); e != nil && desktop.IsAvailable(cx) {
											desktop.RevealFile(cx, e.Path, nil)
										}
									},
								},
								nsui.MenuSeparator{},
								nsui.MenuItem{
									TextFunc: func() string { return locales.DeleteFile(cx) },
									Icon:     lucide.Trash,
									Variant:  nsui.MenuItemDanger,
									OnSelect: func() {
										if e := entryAt(); e != nil {
											st.DeleteTarget.Set(e.Path)
										}
									},
								},
							},
						}
					},
				}
			}),
		},
	}
}

// folderCardBody renders a quiet folder sleeve with a crisp paper sheet
// peeking up from the bottom edge showing child document titles.
func folderCardBody(cx *core.Scope, entryAt func() *workspace.Entry) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.View{
		Style: core.Style{
			FlexGrow: 1,
			Gap:      12,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Padding: core.Symmetric(0, 4)},
				Children: []core.Node{
					core.Icon{
						SVG: lucide.Folder(),
						StyleFunc: func() core.Style {
							return core.Style{Width: core.Pt(iconStandard), Height: core.Pt(iconStandard), Color: colors.Muted()}
						},
					},
				},
			},
			// Peeking miniature sheet anchored flush to the bottom edge (nested radius 4pt).
			core.View{
				StyleFunc: func() core.Style {
					return core.Style{
						FlexGrow:    1,
						Background:  colors.Surface(),
						Borders:     core.Edges{Top: 1, Left: 1, Right: 1},
						BorderColor: colors.Line(),
						CornerRadii: core.Corners{TopLeft: 6, TopRight: 6},
						Padding:     core.All(12),
					}
				},
				Children: []core.Node{
					core.Text{
						MaxLines: 5,
						ContentFunc: func() string {
							e := entryAt()
							if e == nil || len(e.PreviewNames) == 0 {
								return locales.EmptyFolderTitle(cx)
							}
							return strings.Join(e.PreviewNames, "\n")
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:   12,
								LineHeight: 20,
								Color:      colors.Muted(),
							}
						},
					},
				},
			},
		},
	}
}

// docCardBody renders a legible miniature manuscript preview of the first few
// lines of a Markdown file without repeating its filename inside the sheet.
func docCardBody(cx *core.Scope, st *AppState, entryAt func() *workspace.Entry) core.Node {
	colors := nsui.ColorsOf(cx)
	splitSnippet := func() (lead, rest string) {
		e := entryAt()
		if e == nil {
			return "", ""
		}
		snippet := strings.TrimSpace(st.SnippetFor(e))
		if snippet == "" {
			return "", ""
		}
		if i := strings.IndexByte(snippet, '\n'); i >= 0 {
			return strings.TrimSpace(snippet[:i]), strings.TrimSpace(snippet[i+1:])
		}
		return snippet, ""
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, Gap: 8},
		Children: []core.Node{
			core.Text{
				MaxLines: 2,
				ContentFunc: func() string {
					lead, _ := splitSnippet()
					if lead == "" {
						return locales.EmptyDocPreview(cx)
					}
					return lead
				},
				StyleFunc: func() core.Style {
					lead, _ := splitSnippet()
					if lead == "" {
						return core.Style{
							FontSize:   12,
							LineHeight: 18,
							Color:      colors.Faint(),
						}
					}
					return core.Style{
						FontSize:   13,
						LineHeight: 18,
						FontWeight: core.FontWeightMedium,
						Color:      colors.Text(),
					}
				},
			},
			core.Show{
				When: func() bool {
					_, rest := splitSnippet()
					return rest != ""
				},
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						MaxLines: 5,
						ContentFunc: func() string {
							_, rest := splitSnippet()
							return rest
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:   12,
								LineHeight: 18,
								Color:      colors.Muted(),
							}
						},
					}
				},
			},
		},
	}
}
