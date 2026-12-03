package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/search"
	"aimimd/internal/session"
	"aimimd/internal/workspace"
	"aimimd/locales"
)

// quickMode is what the quick panel lists by default.
type quickMode int

const (
	quickFiles quickMode = iota
	quickCommands
	quickSearch
)

// quickPanelData is the file and command list built for one opening of the
// panel. It is rebuilt when QuickVersion changes, not on every keystroke.
type quickPanelData struct {
	files    []base.CommandItem
	commands []base.CommandItem
}

type quickFile struct {
	path    string
	name    string
	rel     string
	project string
	opened  int64
	mod     time.Time
}

// QuickDialog is the Ctrl+P / Ctrl+K / Ctrl+Shift+F palette. All three modes
// share one dialog; only their items, placeholder, and filtering differ.
// Shell mounts it only while QuickOpen is true, so every opening starts with
// a fresh query and a fresh focus.
func QuickDialog(cx *core.Scope, st *AppState) core.Node {
	tr := locales.For(cx)
	mode := st.QuickMode.Get()
	placeholder := tr.QuickPlaceholderFiles()
	switch mode {
	case quickCommands:
		placeholder = tr.QuickPlaceholderCommands()
	case quickSearch:
		placeholder = tr.QuickPlaceholderSearch()
	}

	return nsui.CommandDialog{
		TestID: "quick-panel",
		Open:   func() bool { return true },
		OnOpenChange: func(open bool, _ base.Reason) {
			if !open {
				st.CloseQuick()
			}
		},
		Command: nsui.Command{
			TestID: "quick-command",
			Items: func() []base.CommandItem {
				// Rebuild the lists only when the panel opens, and the search
				// rows only when a result arrives.
				st.QuickVersion.Get()
				data := st.quickDataFor()
				switch st.QuickMode.Get() {
				case quickCommands:
					return data.commands
				case quickSearch:
					return st.quickSearchItems()
				default:
					return data.files
				}
			},
			Query: func() *string {
				q := st.QuickQuery.Get()
				return &q
			},
			OnQueryChange: st.OnQuickQuery,
			NoFilter:      mode == quickSearch,
			Placeholder:   placeholder,
			SearchLabel:   placeholder,
			Label:         placeholder,
			Empty:         tr.QuickEmpty(),
			Ref:           &st.QuickRef,
			OnSelect:      st.selectQuickItem,
			OnCancel:      st.CloseQuick,
		},
	}
}

// OpenQuickFiles opens the palette on files (Ctrl+P).
func (st *AppState) OpenQuickFiles() { st.OpenQuick(quickFiles) }

// OpenQuickCommands opens the palette on commands (Ctrl+K).
func (st *AppState) OpenQuickCommands() { st.OpenQuick(quickCommands) }

// OpenQuickSearch opens the palette on content search (Ctrl+Shift+F).
func (st *AppState) OpenQuickSearch() { st.OpenQuick(quickSearch) }

// OpenQuick opens the palette in mode, resetting the query and rebuilding the
// file and command lists.
func (st *AppState) OpenQuick(mode quickMode) {
	st.cancelQuickSearch()
	st.QuickMode.Set(mode)
	st.QuickQuery.Set("")
	st.QuickHits.Set(nil)
	st.QuickSearching.Set(false)
	st.QuickNote.Set("")
	st.QuickVersion.Update(func(n int) int { return n + 1 })
	st.QuickOpen.Set(true)
	st.CX.AfterFunc(30*time.Millisecond, st.QuickRef.Focus)
}

// CloseQuick hides the palette and stops a search in flight.
func (st *AppState) CloseQuick() {
	if !st.QuickOpen.GetUntracked() {
		return
	}
	st.cancelQuickSearch()
	st.QuickOpen.Set(false)
	st.QuickQuery.Set("")
}

// OnQuickQuery receives the palette's query. Only content search acts on it.
func (st *AppState) OnQuickQuery(query string) {
	st.QuickQuery.Set(query)
	if st.QuickMode.GetUntracked() != quickSearch {
		return
	}
	st.scheduleQuickSearch(query)
}

// scheduleQuickSearch debounces a search and cancels any previous one.
func (st *AppState) scheduleQuickSearch(query string) {
	st.cancelQuickSearch()
	if strings.TrimSpace(query) == "" {
		st.QuickHits.Set(nil)
		st.QuickSearching.Set(false)
		st.QuickNote.Set("")
		return
	}
	st.QuickHits.Set(nil)
	st.QuickSearching.Set(true)
	st.QuickNote.Set("")
	st.quickStopTimer = st.CX.AfterFunc(220*time.Millisecond, func() {
		st.runQuickSearch(query)
	})
}

// cancelQuickSearch stops the debounce and cancels a running scan.
func (st *AppState) cancelQuickSearch() {
	if st.quickStopTimer != nil {
		st.quickStopTimer()
		st.quickStopTimer = nil
	}
	if st.quickCancel != nil {
		st.quickCancel()
		st.quickCancel = nil
	}
	st.quickSeq++
}

// runQuickSearch scans the current workspace off the UI goroutine and posts
// the result back for the current query only.
func (st *AppState) runQuickSearch(query string) {
	st.quickStopTimer = nil
	ws := st.Workspace.GetUntracked()
	if ws == nil {
		st.QuickSearching.Set(false)
		st.QuickNote.Set(locales.For(st.CX).QuickNoWorkspace())
		return
	}
	files := quickWorkspaceFiles(ws)
	if len(files) == 0 {
		st.QuickSearching.Set(false)
		st.QuickHits.Set(nil)
		return
	}
	if st.quickCancel != nil {
		st.quickCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	st.quickCancel = cancel
	seq := st.quickSeq

	go func() {
		res := search.Search(ctx, files, query, search.Options{})
		st.CX.Post(func() {
			if seq != st.quickSeq {
				return
			}
			st.quickCancel = nil
			st.QuickSearching.Set(false)
			st.QuickHits.Set(res.Matches)
			note := ""
			switch {
			case res.Truncated:
				note = locales.For(st.CX).QuickTruncated()
			case res.Canceled:
				note = locales.For(st.CX).QuickPartial()
			case res.Skipped > 0:
				note = locales.For(st.CX).QuickSkipped()
			}
			st.QuickNote.Set(note)
		})
	}()
}

// quickDataFor returns the lists for this opening, building them once.
func (st *AppState) quickDataFor() *quickPanelData {
	ver := st.QuickVersion.GetUntracked()
	if st.quickData != nil && st.quickDataVer == ver {
		return st.quickData
	}
	data := st.buildQuickData()
	st.quickData = data
	st.quickDataVer = ver
	return data
}

// buildQuickData collects every Markdown file under the opened project trees
// and the commands that can run right now.
func (st *AppState) buildQuickData() *quickPanelData {
	data := &quickPanelData{commands: st.quickCommandItems()}
	current := st.Workspace.GetUntracked()
	if current == nil {
		if trees := st.ProjectTrees.GetUntracked(); len(trees) > 0 {
			current = trees[0]
		}
	}
	opened := st.Session.GetUntracked().Opened

	var all []quickFile
	seen := make(map[string]struct{})
	for _, ws := range st.ProjectTrees.GetUntracked() {
		quickWalk(ws.Children, ws.Name, opened, seen, &all)
	}
	if len(all) == 0 {
		data.files = data.commands
		return data
	}
	sortQuickFiles(all)

	// The ten most recently opened files lead the list; the commands follow
	// them, then the rest of the files under their project.
	var recent []quickFile
	recentSet := make(map[string]struct{})
	for _, f := range all {
		if f.opened <= 0 || len(recent) >= 10 {
			continue
		}
		recent = append(recent, f)
		recentSet[strings.ToLower(f.path)] = struct{}{}
	}
	for _, f := range recent {
		data.files = append(data.files, quickFileItem(f, locales.For(st.CX).QuickRecentGroup()))
	}
	data.files = append(data.files, data.commands...)

	rest := make([]quickFile, 0, len(all)-len(recent))
	for _, f := range all {
		if _, ok := recentSet[strings.ToLower(f.path)]; ok {
			continue
		}
		rest = append(rest, f)
	}
	// Group by project, current one first, then by project name.
	grouped := make(map[string][]quickFile)
	for _, f := range rest {
		grouped[f.project] = append(grouped[f.project], f)
	}
	names := make([]string, 0, len(grouped))
	for name := range grouped {
		names = append(names, name)
	}
	currentName := ""
	if current != nil {
		currentName = current.Name
	}
	sort.SliceStable(names, func(i, j int) bool {
		ci := names[i] == currentName
		cj := names[j] == currentName
		if ci != cj {
			return ci
		}
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	for _, name := range names {
		for _, f := range grouped[name] {
			data.files = append(data.files, quickFileItem(f, name))
		}
	}
	return data
}

func quickWalk(entries []*workspace.Entry, project string, opened map[string]int64, seen map[string]struct{}, out *[]quickFile) {
	for _, e := range entries {
		if e.IsDir {
			quickWalk(e.Children, project, opened, seen, out)
			continue
		}
		key := strings.ToLower(e.Path)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		rel := e.RelPath
		if rel == "" {
			rel = e.Name
		}
		*out = append(*out, quickFile{
			path:    e.Path,
			name:    e.DisplayName,
			rel:     rel,
			project: project,
			opened:  opened[filepath.Clean(e.Path)],
			mod:     e.ModTime,
		})
	}
}

func sortQuickFiles(files []quickFile) {
	sort.SliceStable(files, func(i, j int) bool {
		a, b := files[i], files[j]
		if a.opened != b.opened {
			return a.opened > b.opened
		}
		if !a.mod.Equal(b.mod) {
			return a.mod.After(b.mod)
		}
		return strings.ToLower(a.name) < strings.ToLower(b.name)
	})
}

func quickFileItem(f quickFile, group string) base.CommandItem {
	return base.CommandItem{
		ID:          "file:" + f.path,
		Label:       f.name,
		Description: f.project + " / " + f.rel,
		Keywords:    []string{f.project, f.rel, f.name},
		Group:       group,
		Icon:        lucide.FileText(),
	}
}

// quickSearchItems renders the current result set, or a quiet status row.
func (st *AppState) quickSearchItems() []base.CommandItem {
	tr := locales.For(st.CX)
	query := strings.TrimSpace(st.QuickQuery.Get())
	if query == "" {
		return []base.CommandItem{quickStatusItem(tr.QuickSearchHint())}
	}
	if st.QuickSearching.Get() {
		return []base.CommandItem{quickStatusItem(tr.QuickSearchingText())}
	}
	hits := st.QuickHits.Get()
	if len(hits) == 0 {
		if note := st.QuickNote.Get(); note != "" {
			return []base.CommandItem{quickStatusItem(note)}
		}
		return []base.CommandItem{quickStatusItem(tr.QuickNoResults())}
	}
	items := make([]base.CommandItem, 0, len(hits)+1)
	root := ""
	if ws := st.Workspace.GetUntracked(); ws != nil {
		root = ws.Root
	}
	for _, m := range hits {
		rel := filepath.ToSlash(relTo(root, m.Path))
		id := fmt.Sprintf("hit:%s:%d", m.Path, m.Line)
		items = append(items, base.CommandItem{
			ID:          id,
			Label:       m.Text,
			Description: fmt.Sprintf("%s:%d", rel, m.Line),
			Group:       rel,
			Icon:        lucide.Search(),
		})
	}
	if note := st.QuickNote.Get(); note != "" {
		items = append(items, quickStatusItem(note))
	}
	return items
}

func quickStatusItem(text string) base.CommandItem {
	return base.CommandItem{ID: "quick:status", Label: text, Disabled: true}
}

func relTo(root, path string) string {
	if root == "" {
		return filepath.Base(path)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return filepath.Base(path)
	}
	return rel
}

// RecentDocuments returns up to limit document paths, newest first.
func (st *AppState) RecentDocuments(limit int) []string {
	if limit <= 0 {
		return nil
	}
	opened := st.Session.GetUntracked().Opened
	type entry struct {
		path string
		at   int64
	}
	all := make([]entry, 0, len(opened))
	for path, at := range opened {
		all = append(all, entry{path, at})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].at > all[j].at })
	out := make([]string, 0, limit)
	for _, e := range all {
		if len(out) >= limit {
			break
		}
		out = append(out, e.path)
	}
	return out
}

// quickWorkspaceFiles lists the Markdown files of one workspace.
func quickWorkspaceFiles(ws *workspace.Workspace) []string {
	var out []string
	var walk func(entries []*workspace.Entry)
	walk = func(entries []*workspace.Entry) {
		for _, e := range entries {
			if e.IsDir {
				walk(e.Children)
				continue
			}
			out = append(out, e.Path)
		}
	}
	walk(ws.Children)
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

// quickCommandItems is every command that can run in the current state.
func (st *AppState) quickCommandItems() []base.CommandItem {
	tr := locales.For(st.CX)
	doc := st.Doc.GetUntracked()
	ws := st.Workspace.GetUntracked()
	var out []base.CommandItem
	appendCmd := func(id, label, shortcut string, icon *core.SVG, group string) {
		out = append(out, base.CommandItem{ID: "cmd:" + id, Label: label, Shortcut: shortcut, Icon: icon, Group: group})
	}

	appendCmd("open-file", tr.OpenFile(), "mod+o", lucide.FileText(), tr.QuickGroupFile())
	appendCmd("open-folder", tr.OpenFolder(), "mod+shift+o", lucide.FolderOpen(), tr.QuickGroupFile())
	if ws != nil {
		appendCmd("new-doc", tr.NewFile(), "mod+n", lucide.Plus(), tr.QuickGroupFile())
		appendCmd("new-folder", tr.NewFolder(), "", lucide.FolderPlus(), tr.QuickGroupFile())
	}
	if doc != nil {
		appendCmd("save", tr.MenuSave(), "mod+s", lucide.Save(), tr.QuickGroupFile())
		appendCmd("save-as", tr.MenuSaveAs(), "mod+shift+s", lucide.Save(), tr.QuickGroupFile())
	}
	appendCmd("cycle-view", tr.MenuCycleView(), `mod+\`, lucide.Columns2(), tr.QuickGroupView())
	appendCmd("find", tr.MenuFind(), "mod+f", lucide.Search(), tr.QuickGroupView())
	appendCmd("replace", tr.MenuReplace(), "mod+h", lucide.Search(), tr.QuickGroupView())
	if doc != nil && !st.DocReadOnly.GetUntracked() {
		appendCmd("translate", tr.Translate(), "mod+t", lucide.Languages(), tr.QuickGroupTools())
	}
	if doc != nil && !st.DocReadOnly.GetUntracked() && st.Page.GetUntracked() == PageDocument {
		appendCmd("insert-image", tr.InsertImages(), "", lucide.ImagePlus(), tr.QuickGroupTools())
	}
	if doc != nil {
		appendCmd("export-html", tr.ExportHTML(), "", lucide.FileDown(), tr.QuickGroupTools())
	}
	appendCmd("toggle-outline", tr.ToggleOutline(), "", lucide.ListTree(), tr.QuickGroupView())
	appendCmd("toggle-sidebar", tr.ToggleSidebar(), "", lucide.PanelLeft(), tr.QuickGroupView())
	if ws != nil {
		appendCmd("search", tr.SearchInLibrary(), "mod+shift+f", lucide.Search(), tr.QuickGroupTools())
		appendCmd("refresh", tr.Refresh(), "", lucide.RefreshCw(), tr.QuickGroupTools())
	}
	if doc != nil {
		appendCmd("reveal", tr.RevealInExplorer(), "", lucide.FolderOpen(), tr.QuickGroupTools())
	}
	appendCmd("settings", tr.Settings(), "mod+,", lucide.Settings(), tr.QuickGroupApp())
	appendCmd("shortcuts", tr.Shortcuts(), "", lucide.Keyboard(), tr.QuickGroupApp())
	return out
}

// selectQuickItem dispatches a row: a file, a search hit, or a command.
func (st *AppState) selectQuickItem(id string) {
	switch {
	case strings.HasPrefix(id, "file:"):
		path := strings.TrimPrefix(id, "file:")
		st.CloseQuick()
		st.OpenDocumentFromUser(path)
		return
	case strings.HasPrefix(id, "hit:"):
		m, ok := st.quickHitByID(id)
		if !ok {
			return
		}
		st.pendingJump = m.Path
		st.pendingLine = m.Line - 1
		st.CloseQuick()
		st.OpenDocumentFromUser(m.Path)
		return
	case strings.HasPrefix(id, "cmd:"):
		st.CloseQuick()
		st.runQuickCommand(strings.TrimPrefix(id, "cmd:"))
	}
}

// quickHitByID finds a search hit by the row id built in quickSearchItems.
func (st *AppState) quickHitByID(id string) (search.Match, bool) {
	for _, m := range st.QuickHits.GetUntracked() {
		if fmt.Sprintf("hit:%s:%d", m.Path, m.Line) == id {
			return m, true
		}
	}
	return search.Match{}, false
}

func (st *AppState) runQuickCommand(id string) {
	switch id {
	case "open-file":
		st.PickFileDialog()
	case "open-folder":
		st.PickWorkspaceDialog()
	case "new-doc":
		st.OpenPromptNewFile("")
	case "new-folder":
		st.OpenPromptNewFolder("")
	case "save":
		st.SaveCurrent(false)
	case "save-as":
		st.SaveAsDialog()
	case "cycle-view":
		st.CycleViewMode()
	case "find":
		st.OpenFind(false)
	case "replace":
		st.OpenFind(true)
	case "translate":
		st.RequestTranslate()
	case "insert-image":
		st.InsertImages()
	case "export-html":
		st.ExportHTML()
	case "toggle-outline":
		st.UpdateSettings(func(s *session.Settings) { s.ShowOutline = !s.ShowOutline })
	case "toggle-sidebar":
		st.UpdateSettings(func(s *session.Settings) { s.ShowSidebar = !s.ShowSidebar })
	case "search":
		st.OpenQuick(quickSearch)
	case "refresh":
		st.RefreshAllProjects()
	case "reveal":
		st.RevealCurrent()
	case "settings":
		st.OpenSettings()
	case "shortcuts":
		st.ShortcutsOpen.Set(true)
	}
}
