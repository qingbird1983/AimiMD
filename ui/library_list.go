package ui

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/workspace"
	"aimimd/locales"
)

// libraryList shows the same entries as a table with four columns.
func libraryList(cx *core.Scope, st *AppState, entries *core.Memo[[]*workspace.Entry], folders []*workspace.Entry, entryKey func(int) any) core.Node {
	colors := nsui.ColorsOf(cx)
	headerStyle := core.Style{
		FontSize:   12,
		Color:      colors.Muted(),
		FontWeight: core.FontWeightMedium,
	}
	column := func(label string) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(140), FlexShrink: core.Shrink(0)},
			Children: []core.Node{
				core.Text{Content: label, MaxLines: 1, Style: headerStyle},
			},
		}
	}
	return core.View{
		TestID: "library-list",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
			Padding:    core.Symmetric(0, 32),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:   core.Row,
					AlignItems:  core.AlignCenter,
					Height:      core.Pt(36),
					Padding:     core.Symmetric(0, 10),
					Gap:         12,
					Borders:     core.Edges{Bottom: 1},
					BorderColor: colors.Line(),
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)},
						Children: []core.Node{
							core.Text{Content: locales.ColumnTitle(cx), MaxLines: 1, Style: headerStyle},
						},
					},
					column(locales.ColumnModified(cx)),
					column(locales.ColumnCreated(cx)),
					column(locales.ColumnVisited(cx)),
				},
			},
			core.List{
				TestID:        "library-list-rows",
				EstimatedSize: 48,
				Count:         func() int { return len(entries.Get()) },
				Key:           entryKey,
				Empty:         libraryEmpty(cx, st),
				Footer:        core.View{Style: core.Style{Height: core.Pt(32), FlexShrink: core.Shrink(0)}},
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
				},
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					return libraryListRow(cx, st, entries, folders, row.Index)
				},
			},
		},
	}
}

func libraryListRow(cx *core.Scope, st *AppState, entries *core.Memo[[]*workspace.Entry], folders []*workspace.Entry, index func() int) core.Node {
	colors := nsui.ColorsOf(cx)
	entryAt := func() *workspace.Entry {
		list := entries.Get()
		i := index()
		if i < 0 || i >= len(list) {
			return nil
		}
		return list[i]
	}
	e := entryAt()
	if e == nil {
		return core.View{}
	}
	selected := func() bool {
		cur := entryAt()
		if cur == nil {
			return false
		}
		if cur.IsDir {
			return strings.EqualFold(filepath.Clean(st.CurrentFolder.Get()), filepath.Clean(cur.Path))
		}
		doc := st.Doc.Get()
		return doc != nil && strings.EqualFold(filepath.Clean(doc.Path), filepath.Clean(cur.Path))
	}
	timeCell := func(value func() string) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(140), FlexShrink: core.Shrink(0)},
			Children: []core.Node{
				core.Text{
					ContentFunc: value,
					MaxLines:    1,
					Style:       core.Style{FontSize: 12, Color: colors.Faint(), FontVariant: core.FontTabularNums},
				},
			},
		}
	}
	rowButton := base.Button{
		TestID: "library-row",
		OnPress: func(core.PressEvent) {
			cur := entryAt()
			if cur == nil {
				return
			}
			if cur.IsDir {
				st.OpenFolderInWorkspace(cur.Path)
			} else {
				st.OpenDocumentFromUser(cur.Path)
			}
		},
		StyleFunc: func() core.Style {
			s := core.Style{
				Group:        "library-row",
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Width:        core.Pct(100),
				Height:       core.Pt(48),
				Padding:      core.Symmetric(0, 10),
				Gap:          12,
				CornerRadius: 8,
				Hover:        &core.Style{Background: colors.Hover()},
				Active:       &core.Style{Background: colors.Pressed()},
				FocusVisible: focusRing(cx),
				Transition:   hoverTransition,
				Borders:      core.Edges{Bottom: 1},
				BorderColor:  colors.Line(),
			}
			if selected() {
				s.Background = nsui.Alpha(colors.Text(), 0.05)
			}
			return s
		},
		Children: []core.Node{
			core.Icon{
				SVGFunc: func() *core.SVG {
					if cur := entryAt(); cur != nil && cur.IsDir {
						return lucide.Folder()
					}
					return lucide.FileText()
				},
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: colors.Muted(), FlexShrink: core.Shrink(0)}
				},
			},
			core.View{
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string {
							if cur := entryAt(); cur != nil {
								return cur.DisplayName
							}
							return ""
						},
						MaxLines: 1,
						Style:    core.Style{FontSize: 13, Color: colors.Text()},
					},
				},
			},
			timeCell(func() string {
				if cur := entryAt(); cur != nil {
					return formatLibraryDate(cx, cur.ModTime)
				}
				return "—"
			}),
			timeCell(func() string {
				if cur := entryAt(); cur != nil {
					return formatLibraryDate(cx, cur.CreatedAt)
				}
				return "—"
			}),
			timeCell(func() string {
				cur := entryAt()
				if cur == nil {
					return "—"
				}
				sess := st.Session.Get()
				if at, ok := sess.DocumentOpened(cur.Path); ok && at > 0 {
					return formatLibraryDate(cx, time.Unix(at, 0))
				}
				return "—"
			}),
		},
	}
	return nsui.ContextMenu{
		Trigger:  rowButton,
		Children: libraryMenuChildren(cx, st, entryAt, folders),
	}
}
