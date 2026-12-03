package ui

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/session"
	"aimimd/internal/workspace"
	"aimimd/locales"
)

// libraryEntries applies the persisted library order to a folder's entries.
func (st *AppState) libraryEntries(list []*workspace.Entry) []*workspace.Entry {
	sess := st.Session.Get()
	return sortLibraryEntries(list, st.Settings.Get(), sess.Opened)
}

// sortLibraryEntries orders entries by pinned state, folder grouping and the
// chosen key; manual keeps the scan order.
func sortLibraryEntries(list []*workspace.Entry, settings session.Settings, opened map[string]int64) []*workspace.Entry {
	out := append([]*workspace.Entry(nil), list...)
	pinned := make(map[string]bool, len(settings.Pinned))
	for _, p := range settings.Pinned {
		pinned[strings.ToLower(filepath.Clean(p))] = true
	}
	visited := func(e *workspace.Entry) int64 {
		return opened[filepath.Clean(e.Path)]
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		pa := pinned[strings.ToLower(filepath.Clean(a.Path))]
		pb := pinned[strings.ToLower(filepath.Clean(b.Path))]
		if pa != pb {
			return pa
		}
		if settings.LibraryFoldersFirst && a.IsDir != b.IsDir {
			return a.IsDir
		}
		switch settings.LibrarySort {
		case "visited":
			va, vb := visited(a), visited(b)
			if va != vb {
				return va > vb
			}
		case "modified":
			if !a.ModTime.Equal(b.ModTime) {
				return a.ModTime.After(b.ModTime)
			}
		case "created":
			if !a.CreatedAt.Equal(b.CreatedAt) {
				return a.CreatedAt.After(b.CreatedAt)
			}
		case "title":
			an, bn := strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName)
			if an != bn {
				return an < bn
			}
		default: // manual: keep the scan order
			return false
		}
		an, bn := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if an != bn {
			return an < bn
		}
		return a.Name < b.Name
	})
	return out
}

func libraryEmpty(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.View{
		TestID: "library-empty",
		Style: core.Style{
			FlexGrow:       1,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(48),
			Gap:            12,
		},
		Children: []core.Node{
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
						Variant:  nsui.ButtonPrimary,
						OnPress:  func() { st.OpenPromptNewFile(st.CurrentFolder.GetUntracked()) },
					},
				},
			},
		},
	}
}

func formatLibraryDate(cx *core.Scope, t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	now := time.Now()
	y, m, d := t.Date()
	ny, nm, nd := now.Date()
	if y == ny && m == nm && d == nd {
		return t.Format("15:04")
	}
	if i18n.Language(cx) == "en" {
		if y == ny {
			return t.Format("Jan 2 15:04")
		}
		return t.Format("Jan 2, 2006")
	}
	if y == ny {
		return fmt.Sprintf("%d月%d日 %s", int(m), d, t.Format("15:04"))
	}
	return t.Format("2006年1月2日")
}

// libraryMenuChildren is the card and row menu shared by both layouts.
func libraryMenuChildren(cx *core.Scope, st *AppState, entryAt func() *workspace.Entry, folders []*workspace.Entry) []core.Node {
	e := entryAt()
	if e == nil {
		return nil
	}
	src := e.Path
	isDir := e.IsDir
	openNew := func() {
		fileURL := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(src)}).String()
		st.CX.OpenURL(fileURL, func(ok bool) {
			if ok {
				return
			}
			if isDir {
				st.OpenFolderInWorkspace(src)
			} else {
				st.OpenDocumentFromUser(src)
			}
		})
	}
	var moveChildren []core.Node
	for _, dir := range folders {
		if len(moveChildren) >= 24 {
			// shortcut: the submenu holds a page of folders; a full tree
			// picker can replace it when the library grows huge.
			break
		}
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
	pinText := func() string {
		if st.IsPinned(src) {
			return locales.UnpinEntry(cx)
		}
		return locales.PinToTop(cx)
	}

	var out []core.Node
	if isDir {
		out = append(out, nsui.MenuItem{
			TextFunc: func() string { return locales.NewChildDoc(cx) },
			Icon:     lucide.FilePlus,
			OnSelect: func() { st.OpenPromptNewFile(src) },
		})
	}
	out = append(out,
		nsui.MenuItem{
			TextFunc: func() string { return locales.OpenInNewWindow(cx) },
			Icon:     lucide.SquareArrowOutUpRight,
			OnSelect: openNew,
		},
		nsui.MenuSeparator{},
		nsui.MenuItem{
			TextFunc: func() string { return locales.DuplicateEntry(cx) },
			Icon:     lucide.Copy,
			OnSelect: func() { st.DuplicateEntry(src) },
		},
		nsui.Submenu{
			Text:     locales.MoveTo(cx),
			Back:     locales.BackToParent(cx),
			Children: moveChildren,
		},
		nsui.MenuItem{
			TextFunc: func() string { return locales.RevealInExplorer(cx) },
			Icon:     lucide.FolderOpen,
			OnSelect: func() {
				if desktop.IsAvailable(cx) {
					desktop.RevealFile(cx, src, nil)
				}
			},
		},
		nsui.MenuSeparator{},
		nsui.MenuItem{
			TextFunc: pinText,
			Icon:     lucide.Pin,
			OnSelect: func() { st.TogglePin(src) },
		},
		nsui.MenuItem{
			TextFunc: func() string { return locales.RenameFile(cx) },
			Icon:     lucide.Pencil,
			OnSelect: func() { st.OpenPromptRename(src) },
		},
		nsui.MenuSeparator{},
		nsui.MenuItem{
			TextFunc: func() string { return locales.DeleteFile(cx) },
			Icon:     lucide.Trash,
			Variant:  nsui.MenuItemDanger,
			OnSelect: func() { st.DeleteTarget.Set(src) },
		},
	)
	return out
}

// libraryLayoutMenu switches grid/list and the persisted order.
func libraryLayoutMenu(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	setView := func(v string) {
		st.UpdateSettings(func(s *session.Settings) { s.LibraryView = v })
	}
	setSort := func(v string) {
		st.UpdateSettings(func(s *session.Settings) { s.LibrarySort = v })
	}
	sortItem := func(testID string, label func() string, key string) core.Node {
		return nsui.MenuItem{
			TestID:   testID,
			TextFunc: label,
			Icon:     lucide.ArrowDownUp,
			Checked:  func() bool { return st.Settings.Get().LibrarySort == key },
			OnSelect: func() { setSort(key) },
		}
	}
	return nsui.Menu{
		TestID:    "library-layout-menu",
		LabelFunc: func() string { return locales.LibraryLayout(cx) },
		Trigger: nsui.Button{
			Variant:  nsui.ButtonGhost,
			Icon:     lucide.LayoutGrid,
			IconSize: iconStandard,
			Side:     32,
			Tint:     colors.Muted,
		},
		Children: []core.Node{
			nsui.MenuLabel{Text: locales.LibraryLayout(cx)},
			nsui.MenuItem{
				TestID:   "library-view-grid",
				TextFunc: func() string { return locales.LibraryGrid(cx) },
				Icon:     lucide.LayoutGrid,
				Checked:  func() bool { return st.Settings.Get().LibraryView != "list" },
				OnSelect: func() { setView("grid") },
			},
			nsui.MenuItem{
				TestID:   "library-view-list",
				TextFunc: func() string { return locales.LibraryList(cx) },
				Icon:     lucide.List,
				Checked:  func() bool { return st.Settings.Get().LibraryView == "list" },
				OnSelect: func() { setView("list") },
			},
			nsui.MenuSeparator{},
			nsui.MenuLabel{Text: locales.LibrarySort(cx)},
			sortItem("library-sort-manual", func() string { return locales.SortManual(cx) }, "manual"),
			sortItem("library-sort-visited", func() string { return locales.SortVisited(cx) }, "visited"),
			sortItem("library-sort-modified", func() string { return locales.SortModified(cx) }, "modified"),
			sortItem("library-sort-created", func() string { return locales.SortCreated(cx) }, "created"),
			sortItem("library-sort-title", func() string { return locales.SortTitle(cx) }, "title"),
			nsui.MenuSeparator{},
			nsui.MenuItem{
				TestID:   "library-folders-first",
				TextFunc: func() string { return locales.FoldersFirst(cx) },
				Icon:     lucide.Folder,
				Checked:  func() bool { return st.Settings.Get().LibraryFoldersFirst },
				OnSelect: func() {
					st.UpdateSettings(func(s *session.Settings) { s.LibraryFoldersFirst = !s.LibraryFoldersFirst })
				},
			},
		},
	}
}
