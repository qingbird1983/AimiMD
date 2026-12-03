package ui

import (
	"os"
	"path/filepath"
	"strings"

	"aimimd/internal/markdown"
	"aimimd/internal/session"
	"aimimd/internal/workspace"
	"aimimd/locales"
)

// loadCachedTree restores a root's last scan, or nil when there is none.
func (st *AppState) loadCachedTree(root string) *workspace.Workspace {
	raw, ok := st.CX.Storage().GetItem(workspace.CacheKey(root))
	if !ok || raw == "" {
		return nil
	}
	ws, err := workspace.DecodeCache(raw)
	if err != nil {
		return nil
	}
	return ws
}

// saveCachedTree keeps a scan for the next launch.
func (st *AppState) saveCachedTree(ws *workspace.Workspace) {
	if ws == nil {
		return
	}
	raw, err := workspace.EncodeCache(ws)
	if err != nil {
		return
	}
	_ = st.CX.Storage().SetItem(workspace.CacheKey(ws.Root), raw)
}

// OpenWorkspace scans root in the background and shows a loading page while it
// runs, so opening a large folder does not freeze the window.
func (st *AppState) OpenWorkspace(root string) {
	st.BeforeLeaveDoc(func() {
		st.openSeq++
		seq := st.openSeq
		if st.Page.GetUntracked() != PageLoading {
			st.loadingPrevPage = st.Page.GetUntracked()
		}
		st.LoadingPath.Set(root)
		st.Page.Set(PageLoading)
		go func() {
			ws, err := workspace.Scan(root)
			st.CX.Post(func() {
				if st.openSeq != seq {
					return
				}
				if err != nil {
					st.Page.Set(st.loadingPrevPage)
					st.ShowError(locales.For(st.CX).ErrOpenWorkspace(err.Error()))
					return
				}
				st.applyOpenWorkspace(ws)
			})
		}()
	})
}

// cancelWorkspaceOpen drops a scan that is still running, restoring the page
// that was visible before the folder picker.
func (st *AppState) cancelWorkspaceOpen() {
	st.openSeq++
	if st.Page.GetUntracked() == PageLoading {
		st.Page.Set(st.loadingPrevPage)
	}
}

// applyOpenWorkspace publishes a finished scan as the active library.
func (st *AppState) applyOpenWorkspace(ws *workspace.Workspace) {
	st.saveCachedTree(ws)
	st.clearPreviewCaches()
	st.CX.Batch(func() {
		st.Workspace.Set(ws)
		st.CurrentFolder.Set(ws.Root)
		st.Doc.Set(nil)
		st.DocText.Set("")
		st.DocDirty.Set(false)
		st.DocReadOnly.Set(false)
		st.DocExternalChanged.Set(false)
		st.DocIndex.Set(markdown.Index{})
		st.FindOpen.Set(false)
		st.Page.Set(PageLibrary)
		st.TreeVersion.Update(func(n int) int { return n + 1 })
	})
	sess := st.Session.GetUntracked()
	sess.PushRecentWorkspace(ws.Root)
	sess.LastFolder = ws.Root
	sess.LastDocument = ""
	sess.InDocument = false
	st.Session.Set(sess)
	st.addRoot(ws.Root)
	st.refreshProjectTrees(false)
	st.PersistSession()
	st.bumpMenu()
}

// addRoot keeps root in the persisted list of top-level project trees.
func (st *AppState) addRoot(root string) {
	root = filepath.Clean(root)
	roots := append([]string(nil), st.Settings.GetUntracked().WorkspaceRoots...)
	for _, r := range roots {
		if strings.EqualFold(filepath.Clean(r), root) {
			return
		}
	}
	roots = append(roots, root)
	st.UpdateSettings(func(s *session.Settings) { s.WorkspaceRoots = roots })
}

// refreshProjectTrees publishes the sidebar's trees. With force false it reuses
// the active tree and the trees already published, so opening or adding one
// project does not rescan every other project.
func (st *AppState) refreshProjectTrees(force bool) {
	roots := st.Settings.GetUntracked().WorkspaceRoots
	existing := st.ProjectTrees.GetUntracked()
	trees := make([]*workspace.Workspace, 0, len(roots))
	for _, root := range roots {
		if cur := st.Workspace.GetUntracked(); cur != nil && strings.EqualFold(filepath.Clean(cur.Root), filepath.Clean(root)) {
			trees = append(trees, cur)
			continue
		}
		if !force {
			reused := false
			for _, tree := range existing {
				if tree != nil && strings.EqualFold(filepath.Clean(tree.Root), filepath.Clean(root)) {
					trees = append(trees, tree)
					reused = true
					break
				}
			}
			if reused {
				continue
			}
		}
		if ws, err := workspace.Scan(root); err == nil {
			trees = append(trees, ws)
			st.saveCachedTree(ws)
		}
	}
	st.ProjectTrees.Set(trees)
}

// AddWorkspaceRoot adds a dropped folder as another top-level project tree.
func (st *AppState) AddWorkspaceRoot(root string) {
	root = filepath.Clean(root)
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return
	}
	if st.Workspace.GetUntracked() == nil {
		st.OpenWorkspace(root)
		return
	}
	st.addRoot(root)
	st.refreshProjectTrees(false)
	st.TreeVersion.Update(func(n int) int { return n + 1 })
	st.PersistSession()
}

// RefreshProjectRoot rescans one project tree and republishes all of them.
func (st *AppState) RefreshProjectRoot(root string) {
	root = filepath.Clean(root)
	if ws := st.Workspace.GetUntracked(); ws != nil && strings.EqualFold(filepath.Clean(ws.Root), root) {
		st.RefreshWorkspaceSync()
	}
	st.refreshProjectTrees(true)
	st.TreeVersion.Update(func(n int) int { return n + 1 })
}

// RefreshAllProjects rescans every top-level project tree.
func (st *AppState) RefreshAllProjects() {
	st.RefreshWorkspaceSync()
	st.refreshProjectTrees(true)
	st.TreeVersion.Update(func(n int) int { return n + 1 })
}

// RemoveWorkspaceRoot removes root from the sidebar, moving to another tree
// or the welcome page when it was the active one.
func (st *AppState) RemoveWorkspaceRoot(root string) {
	root = filepath.Clean(root)
	cur := st.Workspace.GetUntracked()
	removingActive := cur != nil && strings.EqualFold(filepath.Clean(cur.Root), root)

	apply := func() {
		roots := make([]string, 0, len(st.Settings.GetUntracked().WorkspaceRoots))
		for _, r := range st.Settings.GetUntracked().WorkspaceRoots {
			if !strings.EqualFold(filepath.Clean(r), root) {
				roots = append(roots, r)
			}
		}
		st.UpdateSettings(func(s *session.Settings) { s.WorkspaceRoots = roots })
		st.CX.Storage().RemoveItem(workspace.CacheKey(root))
		if !removingActive {
			st.refreshProjectTrees(false)
			return
		}
		if len(roots) > 0 {
			st.OpenWorkspace(roots[0])
			return
		}
		st.clearPreviewCaches()
		st.CX.Batch(func() {
			st.Workspace.Set(nil)
			st.CurrentFolder.Set("")
			st.Doc.Set(nil)
			st.DocText.Set("")
			st.DocDirty.Set(false)
			st.DocReadOnly.Set(false)
			st.DocExternalChanged.Set(false)
			st.DocIndex.Set(markdown.Index{})
			st.ProjectTrees.Set(nil)
			st.FindOpen.Set(false)
			st.Page.Set(PageWelcome)
		})
		st.PersistSession()
		st.bumpMenu()
	}

	if removingActive {
		// Save or confirm any dirty document before closing the active project.
		st.BeforeLeaveDoc(apply)
		return
	}
	apply()
}

// workspaceFor returns the project tree that holds path.
func (st *AppState) workspaceFor(path string) *workspace.Workspace {
	for _, ws := range st.ProjectTrees.GetUntracked() {
		if underPath(path, ws.Root) {
			return ws
		}
	}
	return st.Workspace.GetUntracked()
}

// OpenFolderInWorkspace switches the library grid to dir inside the current workspace.
func (st *AppState) OpenFolderInWorkspace(dir string) {
	st.cancelWorkspaceOpen()
	st.BeforeLeaveDoc(func() {
		ws := st.workspaceFor(dir)
		if ws == nil {
			return
		}
		switched := ws != st.Workspace.GetUntracked()
		if switched {
			st.Workspace.Set(ws)
		}
		st.expandAncestors(ws.Root, dir)
		st.CX.Batch(func() {
			st.CurrentFolder.Set(filepath.Clean(dir))
			st.FindOpen.Set(false)
			st.Page.Set(PageLibrary)
		})
		st.PersistSession()
		st.bumpMenu()
		if switched {
			// A project opened from the sidebar may show the scan from the last
			// launch; refresh it now like OpenWorkspace does.
			st.RefreshWorkspaceAsync()
		}
	})
}

// RefreshWorkspaceSync rescans the current workspace immediately.
func (st *AppState) RefreshWorkspaceSync() {
	ws := st.Workspace.GetUntracked()
	if ws == nil {
		return
	}
	fresh, err := workspace.Scan(ws.Root)
	if err != nil {
		return
	}
	st.publishWorkspace(fresh)
}

// publishWorkspace replaces the active root and its entry in the project list.
func (st *AppState) publishWorkspace(fresh *workspace.Workspace) {
	if fresh == nil {
		return
	}
	st.saveCachedTree(fresh)
	st.CX.Batch(func() {
		st.Workspace.Set(fresh)
		trees := st.ProjectTrees.GetUntracked()
		next := make([]*workspace.Workspace, len(trees))
		found := false
		for i, ws := range trees {
			if ws != nil && strings.EqualFold(filepath.Clean(ws.Root), fresh.Root) {
				next[i] = fresh
				found = true
			} else {
				next[i] = ws
			}
		}
		if !found {
			next = append(next, fresh)
		}
		st.ProjectTrees.Set(next)
		st.TreeVersion.Update(func(n int) int { return n + 1 })
	})
}

// RefreshWorkspaceAsync rescans the workspace off the UI goroutine.
func (st *AppState) RefreshWorkspaceAsync() {
	ws := st.Workspace.GetUntracked()
	if ws == nil {
		return
	}
	root := ws.Root
	go func() {
		fresh, err := workspace.Scan(root)
		if err != nil {
			return
		}
		st.CX.Post(func() {
			cur := st.Workspace.GetUntracked()
			if cur == nil || cur.Root != root {
				return
			}
			st.publishWorkspace(fresh)
		})
	}()
}

// ToggleDir expands or collapses a directory node in the sidebar tree.
func (st *AppState) ToggleDir(path string) {
	key := strings.ToLower(filepath.Clean(path))
	cur := st.ExpandedDirs.GetUntracked()
	next := make(map[string]bool, len(cur)+1)
	for k, v := range cur {
		next[k] = v
	}
	next[key] = !cur[key]
	// Only paths ever expanded stay here; drop the collapsed ones once the
	// session has seen a very large tree.
	if len(next) > maxExpandedDirs {
		for k, v := range next {
			if !v {
				delete(next, k)
			}
		}
	}
	st.ExpandedDirs.Set(next)
}

func (st *AppState) expandAncestors(root, dir string) {
	if root == "" || dir == "" {
		return
	}
	cleanRoot := filepath.Clean(root)
	cur := filepath.Clean(dir)
	next := make(map[string]bool)
	for k, v := range st.ExpandedDirs.GetUntracked() {
		next[k] = v
	}
	for !strings.EqualFold(cur, cleanRoot) {
		next[strings.ToLower(cur)] = true
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	// A project opens when navigation lands below it; landing on the root
	// itself leaves its fold state alone.
	if !strings.EqualFold(filepath.Clean(dir), cleanRoot) {
		next[strings.ToLower(cleanRoot)] = true
	}
	st.ExpandedDirs.Set(next)
}

// CurrentCrumbs computes the Quiet.md header breadcrumbs for the current view.
func (st *AppState) CurrentCrumbs() []workspace.Crumb {
	ws := st.Workspace.Get()
	root := ""
	if ws != nil {
		root = ws.Root
	}
	page := st.Page.Get()
	if page == PageDocument {
		if doc := st.Doc.Get(); doc != nil {
			return workspace.Breadcrumbs(root, doc.Path, false)
		}
	}
	if page == PageLibrary && ws != nil {
		folder := st.CurrentFolder.Get()
		if folder == "" {
			folder = ws.Root
		}
		return workspace.Breadcrumbs(root, folder, true)
	}
	return nil
}

// FlattenedTreeRow represents one visible row of the sidebar file tree.
type FlattenedTreeRow struct {
	Entry    *workspace.Entry
	Depth    int
	Expanded bool
	IsRoot   bool
}

// VisibleTreeRows builds the flattened list of every project tree's expanded entries.
func (st *AppState) VisibleTreeRows() []FlattenedTreeRow {
	_ = st.TreeVersion.Get()
	trees := st.ProjectTrees.Get()
	if len(trees) == 0 {
		if ws := st.Workspace.Get(); ws != nil {
			trees = []*workspace.Workspace{ws}
		}
	}
	expanded := st.ExpandedDirs.Get()
	var rows []FlattenedTreeRow
	var walk func(entries []*workspace.Entry, depth int)
	walk = func(entries []*workspace.Entry, depth int) {
		for _, e := range entries {
			exp := e.IsDir && expanded[strings.ToLower(filepath.Clean(e.Path))]
			rows = append(rows, FlattenedTreeRow{
				Entry:    e,
				Depth:    depth,
				Expanded: exp,
			})
			if exp && len(e.Children) > 0 {
				walk(e.Children, depth+1)
			}
		}
	}
	for _, ws := range trees {
		if ws == nil {
			continue
		}
		root := &workspace.Entry{
			Name:          ws.Name,
			DisplayName:   ws.Name,
			Path:          ws.Root,
			IsDir:         true,
			Children:      ws.Children,
			MarkdownCount: ws.MarkdownCount,
		}
		key := strings.ToLower(filepath.Clean(ws.Root))
		exp := expanded[key]
		rows = append(rows, FlattenedTreeRow{Entry: root, Depth: 0, Expanded: exp, IsRoot: true})
		if exp {
			walk(ws.Children, 1)
		}
	}
	return rows
}
