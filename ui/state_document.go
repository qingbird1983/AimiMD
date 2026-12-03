package ui

import (
	"errors"
	"path/filepath"
	"strings"
	"time"

	beditor "github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/document"
	"aimimd/internal/markdown"
	"aimimd/internal/session"
	"aimimd/locales"
)

// OpenDocument saves any pending edits in the current document, then loads path.
func (st *AppState) OpenDocument(path string) {
	if path == "" {
		return
	}
	st.cancelWorkspaceOpen()
	clean := filepath.Clean(path)
	if cur := st.Doc.GetUntracked(); cur != nil && strings.EqualFold(filepath.Clean(cur.Path), clean) && st.Page.GetUntracked() == PageDocument {
		if st.pendingJump != "" && strings.EqualFold(filepath.Clean(st.pendingJump), clean) {
			line := st.pendingLine
			st.pendingJump = ""
			st.jumpToBlock(st.DocIndex.GetUntracked().BlockForLine(line), line)
		}
		return
	}
	st.BeforeLeaveDoc(func() {
		st.openDocumentImmediate(clean)
	})
}

func (st *AppState) openDocumentImmediate(path string) {
	st.discardTranslation()
	st.CloseImage()
	doc, err := document.Open(path)
	if err != nil {
		st.navRestore = nil
		st.pendingJump = ""
		st.ShowError(locales.For(st.CX).ErrOpenFile(err.Error()))
		return
	}
	if ws := st.workspaceFor(path); ws != nil && ws != st.Workspace.GetUntracked() {
		st.Workspace.Set(ws)
	}
	idx := markdown.Parse(doc.Text)
	st.cancelTimers()

	sess := st.Session.GetUntracked()
	pos, hasPos := sess.GetDocPosition(path)
	if !hasPos {
		pos = session.DocPosition{}
	}
	if r := st.navRestore; r != nil && strings.EqualFold(filepath.Clean(r.Path), filepath.Clean(path)) {
		pos = session.DocPosition{TopBlock: r.TopBlock, CursorLine: r.CursorLine}
		st.navRestore = nil
	}
	if st.pendingJump != "" && strings.EqualFold(filepath.Clean(st.pendingJump), filepath.Clean(path)) {
		line := max(0, st.pendingLine)
		st.pendingJump = ""
		pos = session.DocPosition{TopBlock: max(0, idx.BlockForLine(line)), CursorLine: line}
	}
	// The notes row is one past the last block, so it is a valid reading
	// position when the document has footnotes.
	if pos.TopBlock < 0 || pos.TopBlock > len(idx.Blocks) ||
		(pos.TopBlock == len(idx.Blocks) && len(idx.Footnotes) == 0) {
		pos.TopBlock = 0
	}

	st.loadingDoc = true
	st.CX.Batch(func() {
		st.Doc.Set(doc)
		st.DocText.Set(doc.Text)
		st.DocDirty.Set(false)
		st.DocSaving.Set(false)
		st.DocReadOnly.Set(doc.ReadOnly)
		st.DocExternalChanged.Set(false)
		st.DocIndex.Set(idx)
		st.CursorLine.Set(pos.CursorLine)
		st.CursorCol.Set(pos.CursorCol)
		st.TopBlock.Set(pos.TopBlock)
		st.DocLoadSeq.Update(func(n int) int { return n + 1 })
		st.Page.Set(PageDocument)
		if ws := st.Workspace.GetUntracked(); ws != nil {
			parent := filepath.Dir(path)
			if underPath(parent, ws.Root) {
				st.CurrentFolder.Set(parent)
				st.expandAncestors(ws.Root, parent)
			}
		}
	})

	// Load into mounted editor without polluting undo history (NSGo v0.4.0).
	st.EditorRef.SetValueOutsideHistory(doc.Text)
	st.EditorRef.ClearHistory()
	st.loadingDoc = false

	// Restore scroll & caret positions on the next tick once the view lays out.
	if pos.TopBlock > 0 || pos.CursorLine > 0 {
		st.CX.AfterFunc(20*time.Millisecond, func() {
			if pos.TopBlock > 0 {
				st.PreviewListRef.ScrollToIndexAt(pos.TopBlock, 0, 0, false)
			}
			if pos.CursorLine > 0 {
				st.EditorRef.RevealPosition(beditor.Position{Line: pos.CursorLine, Column: pos.CursorCol}, false)
			}
		})
	}

	if desktop.IsAvailable(st.CX) {
		desktop.AddRecentFile(st.CX, path)
	}
	st.PersistSession()
	st.bumpMenu()
}

// OnEditorChange handles user text edits from the Markdown code editor.
func (st *AppState) OnEditorChange(next string) {
	if st.loadingDoc {
		return
	}
	doc := st.Doc.GetUntracked()
	if doc == nil {
		return
	}
	if doc.Text == next {
		return
	}
	doc.Text = next
	doc.Dirty = true
	st.CX.Batch(func() {
		st.DocText.Set(next)
		st.DocDirty.Set(true)
	})
	st.bumpMenuSoon()
	st.scheduleParse(next)
	st.scheduleAutoSave()
}

func (st *AppState) scheduleParse(src string) {
	if st.stopParseTimer != nil {
		st.stopParseTimer()
	}
	st.parseSeq++
	seq := st.parseSeq
	st.stopParseTimer = st.CX.AfterFunc(120*time.Millisecond, func() {
		go func() {
			idx := markdown.Parse(src)
			st.CX.Post(func() {
				if st.parseSeq != seq {
					return
				}
				st.DocIndex.Set(idx)
			})
		}()
	})
}

func (st *AppState) scheduleAutoSave() {
	if st.stopAutoSave != nil {
		st.stopAutoSave()
		st.stopAutoSave = nil
	}
	s := st.Settings.GetUntracked()
	if !s.AutoSave {
		return
	}
	doc := st.Doc.GetUntracked()
	if doc == nil || doc.ReadOnly || doc.Path == "" {
		return
	}
	delay := time.Duration(s.AutoSaveDelayMs) * time.Millisecond
	st.stopAutoSave = st.CX.AfterFunc(delay, func() {
		st.SaveCurrent(false)
	})
}

// SaveCurrent writes the active document to disk. Returns true if saved or clean,
// false if blocked by a conflict, read-only encoding, or write error.
func (st *AppState) SaveCurrent(force bool) bool {
	if st.stopAutoSave != nil {
		st.stopAutoSave()
		st.stopAutoSave = nil
	}
	doc := st.Doc.GetUntracked()
	if doc == nil {
		return true
	}
	if !doc.Dirty && !force {
		return true
	}
	if doc.ReadOnly && doc.Encoding == document.EncodingUnsupported {
		st.SaveAsDialog()
		return false
	}
	if doc.Path == "" {
		st.SaveAsDialog()
		return false
	}
	st.DocSaving.Set(true)
	err := document.Save(doc, force)
	st.DocSaving.Set(false)
	if err != nil {
		if errors.Is(err, document.ErrExternalConflict) {
			st.DocExternalChanged.Set(true)
			st.ConflictOpen.Set(true)
			return false
		}
		st.ShowError(locales.For(st.CX).ErrSaveFile(err.Error()))
		return false
	}
	st.CX.Batch(func() {
		st.DocDirty.Set(false)
		st.DocExternalChanged.Set(false)
		st.ConflictOpen.Set(false)
	})
	st.invalidateThumb(doc.Path)
	st.PersistSession()
	st.bumpMenu()
	if fn := st.pendingAfterSave; fn != nil {
		st.pendingAfterSave = nil
		fn()
	}
	return true
}

// SaveAsDialog opens the native save dialog and writes the active document as UTF-8.
func (st *AppState) SaveAsDialog() {
	doc := st.Doc.GetUntracked()
	if doc == nil {
		return
	}
	enc := doc.Encoding
	if enc == document.EncodingUnsupported || enc == "" {
		enc = document.EncodingUTF8
	}
	data, err := document.Encode(doc.Text, enc, doc.LineEnding)
	if err != nil {
		st.ShowError(locales.For(st.CX).ErrSaveFile(err.Error()))
		return
	}
	startDir := ""
	suggested := "untitled.md"
	if doc.Path != "" {
		startDir = filepath.Dir(doc.Path)
		suggested = filepath.Base(doc.Path)
	} else if ws := st.Workspace.GetUntracked(); ws != nil {
		startDir = ws.Root
	}
	st.CX.SaveFile(core.SaveOptions{
		Name:  suggested,
		MIME:  "text/markdown",
		Start: startDir,
		Data:  data,
	}, func(saved bool, chosenPath string, err error) {
		if err != nil {
			st.ShowError(locales.For(st.CX).ErrSaveFile(err.Error()))
			return
		}
		if !saved || chosenPath == "" {
			return
		}
		if err := document.Adopt(doc, chosenPath, data, enc, doc.LineEnding); err != nil {
			st.ShowError(locales.For(st.CX).ErrSaveFile(err.Error()))
			return
		}
		st.CX.Batch(func() {
			st.Doc.Set(doc)
			st.DocDirty.Set(false)
			st.DocReadOnly.Set(false)
			st.DocExternalChanged.Set(false)
			st.ConflictOpen.Set(false)
		})
		st.RefreshWorkspaceAsync()
		st.PersistSession()
		st.bumpMenu()
	})
}

// SaveConflictCopy saves the user's in-memory text to a timestamped sibling
// file. The open document then points at that copy; the original stays on disk
// with the external version, and the title bar shows the copy path.
func (st *AppState) SaveConflictCopy() {
	doc := st.Doc.GetUntracked()
	if doc == nil || doc.Path == "" {
		return
	}
	copyPath := document.ConflictCopyPath(doc.Path, st.CX.Now())
	if err := document.SaveAs(doc, copyPath); err != nil {
		st.ShowError(locales.For(st.CX).ErrSaveFile(err.Error()))
		return
	}
	st.CX.Batch(func() {
		st.Doc.Set(doc)
		st.DocDirty.Set(false)
		st.DocReadOnly.Set(false)
		st.DocExternalChanged.Set(false)
		st.ConflictOpen.Set(false)
	})
	st.RefreshWorkspaceAsync()
	st.PersistSession()
	st.bumpMenu()
	if fn := st.pendingAfterSave; fn != nil {
		st.pendingAfterSave = nil
		fn()
	}
}

// ReloadCurrent discards local unsaved edits and reloads the active document from disk.
func (st *AppState) ReloadCurrent() {
	doc := st.Doc.GetUntracked()
	if doc == nil || doc.Path == "" {
		return
	}
	if err := document.Reload(doc); err != nil {
		st.ShowError(locales.For(st.CX).ErrOpenFile(err.Error()))
		return
	}
	idx := markdown.Parse(doc.Text)
	st.loadingDoc = true
	st.CX.Batch(func() {
		st.Doc.Set(doc)
		st.DocText.Set(doc.Text)
		st.DocDirty.Set(false)
		st.DocReadOnly.Set(doc.ReadOnly)
		st.DocExternalChanged.Set(false)
		st.DocIndex.Set(idx)
		st.ConflictOpen.Set(false)
	})
	st.EditorRef.SetValueOutsideHistory(doc.Text)
	st.EditorRef.ClearHistory()
	st.loadingDoc = false
	st.bumpMenu()
	if fn := st.pendingAfterSave; fn != nil {
		st.pendingAfterSave = nil
		fn()
	}
}

// BeforeLeaveDoc persists any unsaved edits before switching documents or pages.
// If a save conflict occurs, next is deferred until the user resolves the conflict dialog.
func (st *AppState) BeforeLeaveDoc(next func()) {
	doc := st.Doc.GetUntracked()
	if doc == nil || !doc.Dirty || doc.ReadOnly || doc.Path == "" {
		st.PersistSession()
		if next != nil {
			next()
		}
		return
	}
	st.pendingAfterSave = next
	if st.SaveCurrent(false) {
		// SaveCurrent already invoked pendingAfterSave if set.
		return
	}
	// If save failed due to a non-conflict error, drop the pending callback.
	if !st.ConflictOpen.GetUntracked() {
		st.pendingAfterSave = nil
	}
}

func (st *AppState) scheduleExternalPoll() {
	var tick func()
	tick = func() {
		st.CX.AfterFunc(2*time.Second, func() {
			st.CheckExternalChangeNow()
			tick()
		})
	}
	tick()
}

// CheckExternalChangeNow runs one non-blocking disk snapshot check for the active doc.
func (st *AppState) CheckExternalChangeNow() {
	doc := st.Doc.GetUntracked()
	if doc == nil || doc.Path == "" || !doc.Snapshot.Exists || st.DocSaving.GetUntracked() {
		return
	}
	path := doc.Path
	snap := doc.Snapshot
	go func() {
		changed, _, err := document.CheckExternalChange(path, snap)
		if err != nil || !changed {
			return
		}
		st.CX.Post(func() {
			cur := st.Doc.GetUntracked()
			// A save between the snapshot and this check would otherwise look
			// like an external edit.
			if cur == nil || cur.Path != path || cur.Snapshot != snap {
				return
			}
			st.DocExternalChanged.Set(true)
		})
	}()
}

// CopyMarkdown copies the active document's Markdown text to the system clipboard.
func (st *AppState) CopyMarkdown() {
	text := st.DocText.GetUntracked()
	st.CX.SetClipboard(text)
	st.Toaster.Show(nsui.ToastContent{
		Type:     nsui.ToastSuccess,
		Title:    locales.For(st.CX).CopiedMarkdown(),
		Duration: 2 * time.Second,
	})
}

// RevealCurrent opens the OS file manager highlighting the active document or folder.
func (st *AppState) RevealCurrent() {
	target := ""
	if doc := st.Doc.GetUntracked(); doc != nil && doc.Path != "" && st.Page.GetUntracked() == PageDocument {
		target = doc.Path
	} else if dir := st.CurrentFolder.GetUntracked(); dir != "" {
		target = dir
	} else if ws := st.Workspace.GetUntracked(); ws != nil {
		target = ws.Root
	}
	if target != "" && desktop.IsAvailable(st.CX) {
		desktop.RevealFile(st.CX, target, nil)
	}
}
