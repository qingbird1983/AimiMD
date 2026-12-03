package ui

import (
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	beditor "github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"

	"aimimd/internal/markdown"
	"aimimd/internal/session"
	"aimimd/internal/workspace"
	"aimimd/locales"
)

// CycleViewMode cycles Read -> Split -> Edit -> Read.
func (st *AppState) CycleViewMode() {
	st.ExitTranslate()
	st.UpdateSettings(func(s *session.Settings) {
		switch s.ViewMode {
		case session.ViewRead:
			s.ViewMode = session.ViewSplit
		case session.ViewSplit:
			s.ViewMode = session.ViewEdit
		default:
			s.ViewMode = session.ViewRead
		}
	})
}

// SetViewMode switches the active document view mode.
func (st *AppState) SetViewMode(mode session.ViewMode) {
	st.ExitTranslate()
	st.UpdateSettings(func(s *session.Settings) {
		s.ViewMode = mode
	})
}

// navPoint is a place a link left behind, so Alt+Left can return to it.
type navPoint struct {
	Path       string
	TopBlock   int
	CursorLine int
}

const navHistoryLimit = 50

// pushNavPoint records where the reading was before a link is followed.
func (st *AppState) pushNavPoint() {
	if st.Page.GetUntracked() != PageDocument {
		return
	}
	doc := st.Doc.GetUntracked()
	if doc == nil {
		return
	}
	st.navHistory = append(st.navHistory, navPoint{
		Path:       doc.Path,
		TopBlock:   st.TopBlock.GetUntracked(),
		CursorLine: st.CursorLine.GetUntracked(),
	})
	if n := len(st.navHistory); n > navHistoryLimit {
		st.navHistory = st.navHistory[n-navHistoryLimit:]
	}
}

// popNavPoint restores the last place a link left, reporting whether it did.
func (st *AppState) popNavPoint() bool {
	n := len(st.navHistory)
	if n == 0 {
		return false
	}
	p := st.navHistory[n-1]
	st.navHistory = st.navHistory[:n-1]
	st.restoreNavPoint(p)
	return true
}

// ClearNavHistory forgets link history for a document the user opened on
// purpose, so Alt+Left goes up a folder instead of to an old page.
func (st *AppState) ClearNavHistory() {
	st.navHistory = nil
	st.navRestore = nil
}

// OpenDocumentFromUser opens a document picked in the sidebar, library or
// dialog, which starts a fresh reading trail.
func (st *AppState) OpenDocumentFromUser(path string) {
	st.ClearNavHistory()
	st.Session.Update(func(s session.Session) session.Session {
		s.RecordDocumentOpened(path, st.CX.Now().Unix())
		return s
	})
	st.PersistSession()
	st.OpenDocument(path)
}

func (st *AppState) restoreNavPoint(p navPoint) {
	doc := st.Doc.GetUntracked()
	if st.Page.GetUntracked() == PageDocument && doc != nil &&
		strings.EqualFold(filepath.Clean(doc.Path), filepath.Clean(p.Path)) {
		st.jumpToBlock(p.TopBlock, p.CursorLine)
		return
	}
	st.navRestore = &p
	st.OpenDocument(p.Path)
}

// jumpToBlock scrolls the preview and the editor to a remembered block.
func (st *AppState) jumpToBlock(block, line int) {
	if n := len(st.DocIndex.GetUntracked().Blocks); block >= n {
		block = n - 1
	}
	if block < 0 {
		block = 0
	}
	if line < 0 {
		line = 0
	}
	st.scrollLeader = "outline"
	st.scrollLockUntil = st.CX.Now().Add(260 * time.Millisecond)
	st.CX.Batch(func() {
		st.TopBlock.Set(block)
		st.CursorLine.Set(line)
		st.CursorCol.Set(0)
	})
	mode := st.effectiveViewMode()
	if mode == session.ViewRead || mode == session.ViewSplit {
		st.PreviewListRef.ScrollToIndexAt(block, 0, 0, true)
	}
	if mode == session.ViewEdit || mode == session.ViewSplit {
		st.EditorRef.GoToLine(line)
		st.EditorRef.RevealPosition(beditor.Position{Line: line}, false)
	}
}

// NavigateUp moves one level up in the breadcrumb trail (Alt+Left), or back
// to the place the last followed link left when there is one.
func (st *AppState) NavigateUp() {
	if st.Page.GetUntracked() == PageSettings {
		st.CloseSettings()
		return
	}
	if st.Page.GetUntracked() == PageDocument && st.popNavPoint() {
		return
	}
	ws := st.Workspace.GetUntracked()
	if ws == nil {
		return
	}
	if st.Page.GetUntracked() == PageDocument {
		dir := st.CurrentFolder.GetUntracked()
		if dir == "" {
			dir = ws.Root
		}
		st.OpenFolderInWorkspace(dir)
		return
	}
	if st.Page.GetUntracked() == PageLibrary {
		cur := filepath.Clean(st.CurrentFolder.GetUntracked())
		if cur != "" && !strings.EqualFold(cur, filepath.Clean(ws.Root)) {
			parent := filepath.Dir(cur)
			if underPath(parent, ws.Root) {
				st.OpenFolderInWorkspace(parent)
			}
		}
	}
}

// OpenSettings opens the full-screen Quiet.md settings page.
func (st *AppState) OpenSettings() {
	st.cancelWorkspaceOpen()
	if cur := st.Page.GetUntracked(); cur != PageSettings {
		st.PrevPage = cur
	}
	st.Page.Set(PageSettings)
}

// CloseSettings returns to the previous page before opening settings.
func (st *AppState) CloseSettings() {
	if st.Page.GetUntracked() != PageSettings {
		return
	}
	target := st.PrevPage
	if target == PageDocument && st.Doc.GetUntracked() == nil {
		if st.Workspace.GetUntracked() != nil {
			target = PageLibrary
		} else {
			target = PageWelcome
		}
	}
	if target == PageLibrary && st.Workspace.GetUntracked() == nil {
		target = PageWelcome
	}
	st.Page.Set(target)
}

// OpenFind opens the document find bar (optionally with replace row).
func (st *AppState) OpenFind(withReplace bool) {
	if st.Page.GetUntracked() != PageDocument {
		return
	}
	mode := st.Settings.GetUntracked().ViewMode
	if withReplace && mode == session.ViewRead {
		st.SetViewMode(session.ViewSplit)
	}
	st.CX.Batch(func() {
		st.FindOpen.Set(true)
		st.ReplaceOpen.Set(withReplace && st.Settings.GetUntracked().ViewMode != session.ViewRead)
	})
	st.FindInputRef.Focus()
}

// CloseFind closes the find/replace bar and returns focus to the editor when editing.
func (st *AppState) CloseFind() {
	st.CX.Batch(func() {
		st.FindOpen.Set(false)
		st.ReplaceOpen.Set(false)
	})
	if st.Settings.GetUntracked().ViewMode != session.ViewRead {
		st.EditorRef.Focus()
	}
}

// FindNext jumps to the next match in the active editor or preview.
func (st *AppState) FindNext() {
	if !st.FindOpen.GetUntracked() {
		return
	}
	mode := st.effectiveViewMode()
	if mode == session.ViewRead {
		st.PreviewSearch.Next()
	} else {
		st.EditorRef.Run(beditor.FindNext)
		if mode == session.ViewSplit {
			st.PreviewSearch.Next()
		}
	}
}

// FindPrev jumps to the previous match in the active editor or preview.
func (st *AppState) FindPrev() {
	if !st.FindOpen.GetUntracked() {
		return
	}
	mode := st.effectiveViewMode()
	if mode == session.ViewRead {
		st.PreviewSearch.Previous()
	} else {
		st.EditorRef.Run(beditor.FindPrevious)
		if mode == session.ViewSplit {
			st.PreviewSearch.Previous()
		}
	}
}

// JumpToHeading scrolls both preview and editor to heading h.
func (st *AppState) JumpToHeading(h markdown.Heading) {
	st.scrollLeader = "outline"
	st.scrollLockUntil = st.CX.Now().Add(260 * time.Millisecond)
	st.CX.Batch(func() {
		st.TopBlock.Set(h.BlockIndex)
		st.CursorLine.Set(h.Line)
		st.CursorCol.Set(0)
	})
	mode := st.effectiveViewMode()
	if mode == session.ViewRead || mode == session.ViewSplit {
		st.PreviewListRef.ScrollToIndexAt(h.BlockIndex, 0, 0, true)
	}
	if mode == session.ViewEdit || mode == session.ViewSplit {
		st.EditorRef.GoToLine(h.Line)
		st.EditorRef.RevealPosition(beditor.Position{Line: h.Line}, false)
	}
}

// HandleLink routes a pressed Markdown link: footnote anchors, heading
// anchors, sibling Markdown documents, then the system for safe web/mail URLs.
func (st *AppState) HandleLink(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	notes := st.activeFootnotes()
	if strings.HasPrefix(raw, "#fn-") {
		if n, err := strconv.Atoi(raw[len("#fn-"):]); err == nil && n > 0 && n <= len(notes) {
			st.pushNavPoint()
			st.JumpToFootnote(n)
			return
		}
	}
	if strings.HasPrefix(raw, "#fnref-") {
		if n, err := strconv.Atoi(raw[len("#fnref-"):]); err == nil && n > 0 && n <= len(notes) {
			st.pushNavPoint()
			st.JumpToFootnoteRef(n)
			return
		}
	}
	if strings.HasPrefix(raw, "#") {
		st.pushNavPoint()
		st.JumpToAnchor(raw[1:])
		return
	}
	if isMarkdownPath(raw) && !isExternalLink(raw) {
		path := st.resolveDocLink(raw)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			st.pushNavPoint()
			st.OpenDocument(path)
			return
		}
		st.ShowError(locales.For(st.CX).ErrOpenFile(path))
		return
	}
	if !isAllowedExternalURL(raw) {
		st.ShowError(locales.For(st.CX).ErrOpenLink(raw))
		return
	}
	st.CX.OpenURL(raw, func(ok bool) {
		if !ok {
			st.ShowError(locales.For(st.CX).ErrOpenLink(raw))
		}
	})
}

func (st *AppState) activeFootnotes() []markdown.Footnote {
	if st.TranslateMode.GetUntracked() {
		return st.TranslatedNotes.GetUntracked()
	}
	return st.DocIndex.GetUntracked().Footnotes
}

func (st *AppState) activeBlockCount() int {
	if st.TranslateMode.GetUntracked() {
		return len(st.TranslateSegments.GetUntracked())
	}
	return len(st.DocIndex.GetUntracked().Blocks)
}

// JumpToAnchor scrolls to the heading whose text or slug matches anchor.
func (st *AppState) JumpToAnchor(anchor string) {
	anchor = strings.TrimSpace(anchor)
	if anchor == "" {
		return
	}
	want := strings.ToLower(anchor)
	for _, h := range st.outlineHeadings() {
		if strings.EqualFold(h.Title, anchor) || markdown.Slug(h.Title) == want {
			st.JumpToHeading(h)
			return
		}
	}
}

// JumpToFootnote moves to the definition of footnote number.
func (st *AppState) JumpToFootnote(number int) {
	notes := st.activeFootnotes()
	if number <= 0 || number > len(notes) {
		return
	}
	note := notes[number-1]
	mode := st.effectiveViewMode()
	if mode == session.ViewEdit || mode == session.ViewSplit {
		st.EditorRef.GoToLine(note.Line)
		st.EditorRef.RevealPosition(beditor.Position{Line: note.Line}, false)
	}
	if mode == session.ViewRead || mode == session.ViewSplit {
		st.PreviewListRef.ScrollToIndexAt(st.activeBlockCount(), 0, 0, true)
	}
}

// JumpToFootnoteRef returns from the end notes to the first reference.
func (st *AppState) JumpToFootnoteRef(number int) {
	notes := st.activeFootnotes()
	if number <= 0 || number > len(notes) {
		return
	}
	note := notes[number-1]
	if note.RefBlock < 0 {
		return
	}
	idx := st.DocIndex.GetUntracked()
	mode := st.effectiveViewMode()
	if mode == session.ViewEdit || mode == session.ViewSplit {
		line := idx.LineForBlock(note.RefBlock)
		st.EditorRef.GoToLine(line)
		st.EditorRef.RevealPosition(beditor.Position{Line: line}, false)
	}
	if mode == session.ViewRead || mode == session.ViewSplit {
		st.PreviewListRef.ScrollToIndexAt(note.RefBlock, 0, 0, true)
	}
}

// resolveDocLink resolves a link against the active document's folder.
func (st *AppState) resolveDocLink(link string) string {
	docPath := ""
	if doc := st.Doc.GetUntracked(); doc != nil {
		docPath = doc.Path
	}
	return resolveRelativeToDoc(docPath, link)
}

func resolveRelativeToDoc(docPath, link string) string {
	path := link
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	if unescaped, err := url.PathUnescape(path); err == nil {
		path = unescaped
	}
	path = filepath.FromSlash(path)
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	if docPath == "" {
		return path
	}
	return filepath.Clean(filepath.Join(filepath.Dir(docPath), path))
}

// resolveAssetFrom turns a document-relative image source into an absolute local path.
func resolveAssetFrom(docPath, src string) string {
	src = strings.TrimSpace(src)
	if src == "" || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "asset:") {
		return src
	}
	lower := strings.ToLower(src)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "file:") {
		return src
	}
	return resolveRelativeToDoc(docPath, src)
}

// resolveAsset turns a relative image source into an absolute local path.
func (st *AppState) resolveAsset(src string) string {
	docPath := ""
	if doc := st.Doc.GetUntracked(); doc != nil {
		docPath = doc.Path
	}
	return resolveAssetFrom(docPath, src)
}

func isAllowedExternalURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return u.Host != ""
	case "mailto":
		return u.Opaque != "" || u.Host != ""
	default:
		return false
	}
}

func isExternalLink(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme == "" {
		return false
	}
	// On Windows a single-letter scheme like "C:\..." is a drive letter, not a URL scheme.
	if len(u.Scheme) == 1 {
		return false
	}
	return true
}

func isMarkdownPath(link string) bool {
	if i := strings.IndexAny(link, "?#"); i >= 0 {
		link = link[:i]
	}
	return workspace.IsMarkdownFile(link)
}

// OnEditorSelection tracks cursor line/column and drives preview sync in split view.
func (st *AppState) OnEditorSelection(sels []beditor.Selection) {
	if len(sels) == 0 {
		return
	}
	head := sels[0].Head
	st.CX.Batch(func() {
		st.CursorLine.Set(head.Line)
		st.CursorCol.Set(head.Column)
	})
	if st.Settings.GetUntracked().ViewMode == session.ViewSplit {
		st.syncPreviewToLine(head.Line)
	}
}

// OnPreviewVisible handles preview list scroll/viewability changes.
func (st *AppState) OnPreviewVisible(items core.ViewableItems) {
	if len(items.Viewable) == 0 {
		return
	}
	topIdx := items.Viewable[0].Index
	for _, v := range items.Viewable[1:] {
		if v.Index < topIdx {
			topIdx = v.Index
		}
	}
	st.onPreviewTopBlock(topIdx)
}

// OnPreviewScroll reads ListPosition when available during native scroll.
func (st *AppState) OnPreviewScroll() {
	if pos, ok := st.PreviewListRef.ListPosition(); ok {
		st.onPreviewTopBlock(pos.Index)
	}
}

func (st *AppState) onPreviewTopBlock(topIdx int) {
	if topIdx < 0 {
		return
	}
	if st.TopBlock.GetUntracked() != topIdx {
		st.TopBlock.Set(topIdx)
	}
	if st.Settings.GetUntracked().ViewMode != session.ViewSplit {
		return
	}
	if st.scrollLeader != "preview" && st.CX.Now().Before(st.scrollLockUntil) {
		return
	}
	idx := st.DocIndex.GetUntracked()
	line := idx.LineForBlock(topIdx)
	st.scrollLeader = "preview"
	st.scrollLockUntil = st.CX.Now().Add(220 * time.Millisecond)
	st.lastPolledLine = line
	st.EditorRef.ScrollToLine(line)
}

func (st *AppState) syncPreviewToLine(line int) {
	if st.scrollLeader != "editor" && st.CX.Now().Before(st.scrollLockUntil) {
		return
	}
	idx := st.DocIndex.GetUntracked()
	blockIdx := idx.BlockForLine(line)
	if blockIdx < 0 {
		return
	}
	st.scrollLeader = "editor"
	st.scrollLockUntil = st.CX.Now().Add(220 * time.Millisecond)
	if st.TopBlock.GetUntracked() != blockIdx {
		st.TopBlock.Set(blockIdx)
		st.PreviewListRef.ScrollToIndexAt(blockIdx, 0, 0, false)
	}
}

func (st *AppState) scheduleEditorScrollPoll() {
	var tick func()
	tick = func() {
		st.CX.AfterFunc(60*time.Millisecond, func() {
			if st.editorFocused &&
				st.Page.GetUntracked() == PageDocument &&
				st.Settings.GetUntracked().ViewMode == session.ViewSplit {
				vr := st.EditorRef.VisibleRange()
				if vr.Start.Line != st.lastPolledLine {
					st.lastPolledLine = vr.Start.Line
					st.syncPreviewToLine(vr.Start.Line)
				}
			}
			tick()
		})
	}
	tick()
}
