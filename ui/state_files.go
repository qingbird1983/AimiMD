package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/markdown"
	"aimimd/internal/session"
	"aimimd/internal/workspace"
	"aimimd/locales"
)

// PickWorkspaceDialog opens the OS folder chooser.
func (st *AppState) PickWorkspaceDialog() {
	st.CX.PickDirectories(core.PickDirectoriesOptions{
		Title: locales.For(st.CX).OpenFolder(),
	}, func(dirs []core.Directory, err error) {
		if err != nil {
			st.ShowError(locales.For(st.CX).ErrOpenWorkspace(err.Error()))
			return
		}
		if len(dirs) > 0 && dirs[0].Path != "" {
			st.OpenWorkspace(dirs[0].Path)
		}
	})
}

// PickFileDialog opens the OS file chooser for Markdown files.
func (st *AppState) PickFileDialog() {
	st.CX.PickFiles(core.PickFilesOptions{
		Title:     locales.For(st.CX).OpenFile(),
		Types:     []string{".md", ".markdown", ".mdown", ".mkd"},
		TypesName: "Markdown",
	}, func(files []core.File, err error) {
		if err != nil {
			st.ShowError(locales.For(st.CX).ErrOpenFile(err.Error()))
			return
		}
		if len(files) > 0 && files[0].Path != "" {
			st.OpenDocumentFromUser(files[0].Path)
		}
	})
}

// OpenPromptNewFile opens the dialog to create a Markdown file in dir.
func (st *AppState) OpenPromptNewFile(dir string) {
	if dir == "" {
		dir = st.activeDir()
	}
	if dir == "" {
		st.PickWorkspaceDialog()
		return
	}
	suggested := workspace.NextAvailableFileName(dir, locales.For(st.CX).UntitledBase())
	st.PromptTarget = dir
	st.CX.Batch(func() {
		st.PromptValue.Set(workspace.TrimMarkdownExt(suggested))
		st.PromptError.Set("")
		st.PromptKind.Set(PromptNewFile)
	})
}

// OpenPromptNewFolder opens the dialog to create a subfolder in dir.
func (st *AppState) OpenPromptNewFolder(dir string) {
	if dir == "" {
		dir = st.activeDir()
	}
	if dir == "" {
		return
	}
	st.PromptTarget = dir
	st.CX.Batch(func() {
		st.PromptValue.Set("")
		st.PromptError.Set("")
		st.PromptKind.Set(PromptNewFolder)
	})
}

// OpenPromptRename opens the dialog to rename path.
func (st *AppState) OpenPromptRename(path string) {
	if path == "" {
		return
	}
	st.PromptTarget = path
	st.CX.Batch(func() {
		st.PromptValue.Set(filepath.Base(path))
		st.PromptError.Set("")
		st.PromptKind.Set(PromptRename)
	})
}

// SubmitPrompt executes the currently open create/rename prompt.
func (st *AppState) SubmitPrompt() {
	kind := st.PromptKind.GetUntracked()
	name := strings.TrimSpace(st.PromptValue.GetUntracked())
	tr := locales.For(st.CX)

	formatErr := func(err error) string {
		switch {
		case errors.Is(err, workspace.ErrInvalidName):
			return tr.ErrInvalidName()
		case errors.Is(err, workspace.ErrAlreadyExists):
			return tr.ErrAlreadyExists()
		default:
			return err.Error()
		}
	}

	switch kind {
	case PromptNewFile:
		title := workspace.TrimMarkdownExt(name)
		initial := ""
		if title != "" {
			initial = "# " + title + "\n\n"
		}
		created, err := workspace.CreateFile(st.PromptTarget, name, initial)
		if err != nil {
			st.PromptError.Set(formatErr(err))
			return
		}
		st.PromptKind.Set(PromptNone)
		st.RefreshWorkspaceSync()
		st.OpenDocumentFromUser(created)

	case PromptNewFolder:
		created, err := workspace.CreateFolder(st.PromptTarget, name)
		if err != nil {
			st.PromptError.Set(formatErr(err))
			return
		}
		st.PromptKind.Set(PromptNone)
		st.RefreshWorkspaceSync()
		st.OpenFolderInWorkspace(created)

	case PromptRename:
		oldPath := st.PromptTarget
		newPath, err := workspace.Rename(oldPath, name)
		if err != nil {
			st.PromptError.Set(formatErr(err))
			return
		}
		st.PromptKind.Set(PromptNone)
		if cur := st.Doc.GetUntracked(); cur != nil {
			if rebased, ok := rebasePath(cur.Path, oldPath, newPath); ok {
				cur.Path = rebased
				st.Doc.Set(cur)
			}
		}
		if curDir := st.CurrentFolder.GetUntracked(); curDir != "" {
			if rebased, ok := rebasePath(curDir, oldPath, newPath); ok {
				st.CurrentFolder.Set(rebased)
			}
		}
		st.RefreshWorkspaceSync()
		st.PersistSession()
	}
}

// ConfirmDeleteTarget moves DeleteTarget into the system Recycle Bin.
func (st *AppState) ConfirmDeleteTarget() {
	target := st.DeleteTarget.GetUntracked()
	if target == "" {
		return
	}
	// Deleting the document being edited (or a folder holding it) must not drop
	// text typed since the last save. A conflict or write error leaves it open.
	if doc := st.Doc.GetUntracked(); doc != nil && doc.Path != "" &&
		doc.Dirty && !doc.ReadOnly &&
		underPath(doc.Path, target) {
		if !st.SaveCurrent(false) {
			st.DeleteTarget.Set("")
			return
		}
	}
	st.cancelTimers()
	st.DeleteTarget.Set("")
	onDeleted := func() {
		if cur := st.Doc.GetUntracked(); cur != nil && underPath(cur.Path, target) {
			st.CX.Batch(func() {
				st.Doc.Set(nil)
				st.DocText.Set("")
				st.DocDirty.Set(false)
				st.DocReadOnly.Set(false)
				st.DocExternalChanged.Set(false)
				st.DocIndex.Set(markdown.Index{})
				if st.Workspace.GetUntracked() != nil {
					st.Page.Set(PageLibrary)
				} else {
					st.Page.Set(PageWelcome)
				}
			})
		}
		if curDir := st.CurrentFolder.GetUntracked(); curDir != "" && underPath(curDir, target) {
			fallback := filepath.Dir(filepath.Clean(target))
			if ws := st.Workspace.GetUntracked(); ws != nil && !underPath(fallback, ws.Root) {
				fallback = ws.Root
			}
			st.CurrentFolder.Set(fallback)
		}
		st.RefreshWorkspaceSync()
		st.PersistSession()
	}

	if desktop.IsAvailable(st.CX) {
		desktop.TrashFile(st.CX, target, func(_ string, err error) {
			if err != nil {
				st.ShowError(locales.For(st.CX).ErrDeleteFile(err.Error()))
				return
			}
			onDeleted()
		})
		return
	}
	// Headless test fallback when native desktop trash isn't attached.
	if err := os.RemoveAll(target); err != nil {
		st.ShowError(locales.For(st.CX).ErrDeleteFile(err.Error()))
		return
	}
	onDeleted()
}

// DuplicateEntry creates a sibling copy of path and refreshes the tree.
func (st *AppState) DuplicateEntry(path string) {
	if path == "" {
		return
	}
	if _, err := workspace.Duplicate(path); err != nil {
		st.ShowError(locales.For(st.CX).ErrCreateFile(err.Error()))
		return
	}
	st.RefreshWorkspaceSync()
}

// MoveEntryTo moves path into destDir and follows the active document.
func (st *AppState) MoveEntryTo(path, destDir string) {
	newPath, err := workspace.Move(path, destDir)
	if err != nil {
		st.ShowError(locales.For(st.CX).ErrMoveFile(err.Error()))
		return
	}
	if strings.EqualFold(filepath.Clean(newPath), filepath.Clean(path)) {
		return
	}
	if doc := st.Doc.GetUntracked(); doc != nil {
		if rebased, ok := rebasePath(doc.Path, path, newPath); ok {
			doc.Path = rebased
			st.Doc.Set(doc)
		}
	}
	if cur := st.CurrentFolder.GetUntracked(); cur != "" {
		if rebased, ok := rebasePath(cur, path, newPath); ok {
			st.CurrentFolder.Set(rebased)
		}
	}
	st.RefreshWorkspaceSync()
	st.PersistSession()
}

// TogglePin adds path to the library's pinned set, or takes it out.
func (st *AppState) TogglePin(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	clean := filepath.Clean(path)
	st.UpdateSettings(func(s *session.Settings) {
		out := make([]string, 0, len(s.Pinned)+1)
		found := false
		for _, p := range s.Pinned {
			if strings.EqualFold(filepath.Clean(p), clean) {
				found = true
				continue
			}
			out = append(out, p)
		}
		if !found {
			out = append(out, clean)
		}
		s.Pinned = out
	})
}

// IsPinned reports whether path is in the library's pinned set.
func (st *AppState) IsPinned(path string) bool {
	clean := strings.ToLower(filepath.Clean(path))
	for _, p := range st.Settings.Get().Pinned {
		if strings.ToLower(filepath.Clean(p)) == clean {
			return true
		}
	}
	return false
}

// CopyPath puts a file or folder's absolute path on the clipboard.
func (st *AppState) CopyPath(path string) {
	if path == "" {
		return
	}
	st.CX.SetClipboard(path)
	st.Toaster.Show(nsui.ToastContent{
		Type:     nsui.ToastSuccess,
		Title:    locales.For(st.CX).CopiedPath(),
		Duration: 2 * time.Second,
	})
}

// FolderChoices lists the workspace folders a row can move into, leaving out
// the row itself and anything below it.
func (st *AppState) FolderChoices(exclude string) []*workspace.Entry {
	return st.FolderChoicesIn(st.Workspace.GetUntracked(), exclude)
}

// FolderChoicesIn lists all folders inside ws excluding exclude and its descendants.
func (st *AppState) FolderChoicesIn(ws *workspace.Workspace, exclude string) []*workspace.Entry {
	if ws == nil {
		return nil
	}
	var out []*workspace.Entry
	var walk func([]*workspace.Entry)
	walk = func(entries []*workspace.Entry) {
		for _, e := range entries {
			if !e.IsDir || underPath(e.Path, exclude) {
				continue
			}
			out = append(out, e)
			walk(e.Children)
		}
	}
	walk(ws.Children)
	return out
}

func underPath(path, root string) bool {
	if root == "" {
		return false
	}
	cleanPath := strings.ToLower(filepath.Clean(path))
	cleanRoot := strings.ToLower(filepath.Clean(root))
	return cleanPath == cleanRoot || strings.HasPrefix(cleanPath, cleanRoot+string(filepath.Separator))
}

// rebasePath rewrites path from oldRoot to newRoot case-insensitively while
// preserving the original casing of any trailing sub-path.
func rebasePath(path, oldRoot, newRoot string) (string, bool) {
	if path == "" || oldRoot == "" {
		return "", false
	}
	cleanPath := filepath.Clean(path)
	cleanOld := filepath.Clean(oldRoot)
	if strings.EqualFold(cleanPath, cleanOld) {
		return filepath.Clean(newRoot), true
	}
	prefixLen := len(cleanOld)
	if len(cleanPath) > prefixLen &&
		cleanPath[prefixLen] == filepath.Separator &&
		strings.EqualFold(cleanPath[:prefixLen], cleanOld) {
		return filepath.Join(filepath.Clean(newRoot), cleanPath[prefixLen+1:]), true
	}
	return "", false
}
