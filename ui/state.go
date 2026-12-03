package ui

import (
	"context"
	"errors"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	beditor "github.com/nsgo-dev/nsgo/base/editor"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/document"
	"aimimd/internal/markdown"
	"aimimd/internal/search"
	"aimimd/internal/session"
	"aimimd/internal/translate"
	"aimimd/internal/workspace"
	"aimimd/locales"
)

// PageKind identifies the active top-level screen inside the main window.
type PageKind uint8

const (
	PageWelcome PageKind = iota
	PageLibrary
	PageDocument
	PageSettings
	// PageLoading covers the window while a picked folder is scanned.
	PageLoading
)

// PromptKind identifies which modal text-input dialog is currently shown.
type PromptKind uint8

const (
	PromptNone PromptKind = iota
	PromptNewFile
	PromptNewFolder
	PromptRename
)

// AppState owns all reactive signals, refs, timers, and file operations for
// AimiMD's single-window desktop UI.
type AppState struct {
	CX *core.Scope

	// Persisted settings & session.
	Settings *core.Signal[session.Settings]
	Session  *core.Signal[session.Session]

	// Navigation & workspace.
	Page          *core.Signal[PageKind]
	PrevPage      PageKind
	Workspace     *core.Signal[*workspace.Workspace]
	ProjectTrees  *core.Signal[[]*workspace.Workspace]
	CurrentFolder *core.Signal[string]
	LoadingPath   *core.Signal[string]
	ExpandedDirs  *core.Signal[map[string]bool]
	TreeVersion   *core.Signal[int]

	// Active document & parsing state.
	Doc                *core.Signal[*document.Document]
	DocText            *core.Signal[string]
	DocDirty           *core.Signal[bool]
	DocSaving          *core.Signal[bool]
	DocReadOnly        *core.Signal[bool]
	DocExternalChanged *core.Signal[bool]
	DocIndex           *core.Signal[markdown.Index]
	DocLoadSeq         *core.Signal[int]

	// Cursor & scroll synchronization state.
	CursorLine *core.Signal[int]
	CursorCol  *core.Signal[int]
	TopBlock   *core.Signal[int]

	// Find & replace bar state.
	FindOpen         *core.Signal[bool]
	ReplaceOpen      *core.Signal[bool]
	FindQuery        *core.Signal[string]
	ReplaceText      *core.Signal[string]
	FindCase         *core.Signal[bool]
	FindWholeWord    *core.Signal[bool]
	FindRegex        *core.Signal[bool]
	FindInSelection  *core.Signal[bool]
	EditorSearchHits *core.Signal[beditor.SearchResult]
	PreviewSearch    *textview.Search

	// Translation reading layer.
	TranslateMode      *core.Signal[bool]
	TranslateSegments  *core.Signal[[]translate.Segment]
	TranslatedHeadings *core.Signal[[]markdown.Heading]
	TranslatedNotes    *core.Signal[[]markdown.Footnote]
	TranslateDone      *core.Signal[int]
	TranslateTotal     *core.Signal[int]
	TranslateBusy      *core.Signal[bool]
	TranslateFailures  *core.Signal[map[int]string]
	translateCancel    context.CancelFunc
	translateSeq       int64
	translatePrevTop   int

	// Reading extras: the image lightbox and the page's link history.
	ImageViewer *core.Signal[imageViewer]
	imageSizes  sync.Map // resolved absolute image source -> natural size
	svgMu       sync.Mutex
	svgEntries  map[string]*svgEntry // resolved SVG source -> load state
	viewerDrag  bool
	viewerLast  core.Point
	navHistory  []navPoint
	navRestore  *navPoint

	// Modal dialogs & notifications.
	PromptKind    *core.Signal[PromptKind]
	PromptTarget  string // parent dir (create) or existing path (rename)
	PromptValue   *core.Signal[string]
	PromptError   *core.Signal[string]
	DeleteTarget  *core.Signal[string]
	ConflictOpen  *core.Signal[bool]
	DocInfoOpen   *core.Signal[bool]
	ShortcutsOpen *core.Signal[bool]
	SettingsTab   *core.Signal[string]
	SettingsQuery *core.Signal[string]
	MenuRevision  *core.Signal[int]
	Toaster       *nsui.Toaster

	// Quick open: files, commands, and full-text search in one dialog.
	QuickOpen      *core.Signal[bool]
	QuickMode      *core.Signal[quickMode]
	QuickQuery     *core.Signal[string]
	QuickVersion   *core.Signal[int]
	QuickHits      *core.Signal[[]search.Match]
	QuickSearching *core.Signal[bool]
	QuickNote      *core.Signal[string]
	QuickRef       base.CommandRef
	quickSeq       int64
	quickCancel    context.CancelFunc
	quickStopTimer func() bool
	quickData      *quickPanelData
	quickDataVer   int
	pendingJump    string
	pendingLine    int

	// Sidebar resize handle: pointer state for the 2×20 grip.
	ResizeHot      *core.Signal[bool]
	ResizeDragging *core.Signal[bool]
	ResizeY        *core.Signal[float64]
	ResizeHeight   *core.Signal[float64]
	// SidebarWidthLive holds the sidebar width while its handle is dragged,
	// so a drag repaints only the sidebar instead of every Settings reader.
	SidebarWidthLive *core.Signal[float64]

	// Imperative UI references.
	EditorRef      beditor.Ref
	PreviewListRef core.Ref
	FindInputRef   core.Ref

	// Internal timers, sync guards, and preview snippet cache.
	stopAutoSave        func() bool
	stopParseTimer      func() bool
	stopSettingsPersist func() bool
	stopWindowPersist   func() bool
	stopMenuBump        func() bool
	windowState         session.WindowState
	openSeq             int64
	loadingPrevPage     PageKind
	parseSeq            int64
	loadingDoc          bool
	editorFocused       bool
	lastPolledLine      int
	scrollLeader        string
	scrollLockUntil     time.Time
	pendingAfterSave    func()
	snippetCache        sync.Map
	SnippetVersion      *core.Signal[int]
	snippetInFlight     sync.Map
	thumbCache          sync.Map
	thumbInFlight       sync.Map
	thumbCount          int64
	ThumbVersion        *core.Signal[int]
}

// NewAppState restores persisted preferences and session from cx.Storage(),
// wires reactive side effects (theme, locale, window material, timers), and
// returns the shared state controller.
func NewAppState(cx *core.Scope) *AppState {
	rawSettings, _ := cx.Storage().GetItem(session.SettingsKey)
	settings := session.DecodeSettings(rawSettings)

	rawSession, _ := cx.Storage().GetItem(session.SessionKey)
	sess := session.DecodeSession(rawSession)

	rawWindow, _ := cx.Storage().GetItem(session.WindowKey)
	windowState := session.DecodeWindow(rawWindow)

	st := &AppState{
		CX:                 cx,
		Settings:           core.NewSignalFunc(cx, settings, func(a, b session.Settings) bool { return false }),
		Session:            core.NewSignalFunc(cx, sess, func(a, b session.Session) bool { return false }),
		Page:               core.NewSignal(cx, PageWelcome),
		PrevPage:           PageWelcome,
		Workspace:          core.NewSignalFunc(cx, (*workspace.Workspace)(nil), func(a, b *workspace.Workspace) bool { return false }),
		ProjectTrees:       core.NewSignalFunc(cx, []*workspace.Workspace(nil), func(a, b []*workspace.Workspace) bool { return false }),
		CurrentFolder:      core.NewSignal(cx, ""),
		LoadingPath:        core.NewSignal(cx, ""),
		ExpandedDirs:       core.NewSignalFunc(cx, map[string]bool{}, func(a, b map[string]bool) bool { return false }),
		TreeVersion:        core.NewSignal(cx, 0),
		Doc:                core.NewSignalFunc(cx, (*document.Document)(nil), func(a, b *document.Document) bool { return false }),
		DocText:            core.NewSignal(cx, ""),
		DocDirty:           core.NewSignal(cx, false),
		DocSaving:          core.NewSignal(cx, false),
		DocReadOnly:        core.NewSignal(cx, false),
		DocExternalChanged: core.NewSignal(cx, false),
		DocIndex:           core.NewSignalFunc(cx, markdown.Index{}, func(a, b markdown.Index) bool { return false }),
		DocLoadSeq:         core.NewSignal(cx, 0),
		CursorLine:         core.NewSignal(cx, 0),
		CursorCol:          core.NewSignal(cx, 0),
		TopBlock:           core.NewSignal(cx, 0),
		FindOpen:           core.NewSignal(cx, false),
		ReplaceOpen:        core.NewSignal(cx, false),
		FindQuery:          core.NewSignal(cx, ""),
		ReplaceText:        core.NewSignal(cx, ""),
		FindCase:           core.NewSignal(cx, false),
		FindWholeWord:      core.NewSignal(cx, false),
		FindRegex:          core.NewSignal(cx, false),
		FindInSelection:    core.NewSignal(cx, false),
		EditorSearchHits:   core.NewSignal(cx, beditor.SearchResult{}),
		PreviewSearch:      textview.NewSearch(cx),
		TranslateMode:      core.NewSignal(cx, false),
		TranslateSegments:  core.NewSignalFunc(cx, []translate.Segment(nil), func(a, b []translate.Segment) bool { return false }),
		TranslatedHeadings: core.NewSignalFunc(cx, []markdown.Heading(nil), func(a, b []markdown.Heading) bool { return false }),
		TranslatedNotes:    core.NewSignalFunc(cx, []markdown.Footnote(nil), func(a, b []markdown.Footnote) bool { return false }),
		TranslateDone:      core.NewSignal(cx, 0),
		TranslateTotal:     core.NewSignal(cx, 0),
		TranslateBusy:      core.NewSignal(cx, false),
		TranslateFailures:  core.NewSignalFunc(cx, map[int]string{}, func(a, b map[int]string) bool { return false }),
		ImageViewer:        core.NewSignalFunc(cx, imageViewer{}, func(a, b imageViewer) bool { return a == b }),
		PromptKind:         core.NewSignal(cx, PromptNone),
		PromptValue:        core.NewSignal(cx, ""),
		PromptError:        core.NewSignal(cx, ""),
		DeleteTarget:       core.NewSignal(cx, ""),
		ConflictOpen:       core.NewSignal(cx, false),
		DocInfoOpen:        core.NewSignal(cx, false),
		ShortcutsOpen:      core.NewSignal(cx, false),
		SettingsTab:        core.NewSignal(cx, "general"),
		SettingsQuery:      core.NewSignal(cx, ""),
		MenuRevision:       core.NewSignal(cx, 0),
		Toaster:            nsui.NewToaster(cx),
		QuickOpen:          core.NewSignal(cx, false),
		QuickMode:          core.NewSignal(cx, quickFiles),
		QuickQuery:         core.NewSignal(cx, ""),
		QuickVersion:       core.NewSignal(cx, 0),
		QuickHits:          core.NewSignalFunc(cx, []search.Match(nil), func(a, b []search.Match) bool { return false }),
		QuickSearching:     core.NewSignal(cx, false),
		QuickNote:          core.NewSignal(cx, ""),
		ResizeHot:          core.NewSignal(cx, false),
		ResizeDragging:     core.NewSignal(cx, false),
		ResizeY:            core.NewSignal(cx, float64(0)),
		ResizeHeight:       core.NewSignal(cx, float64(0)),
		SidebarWidthLive:   core.NewSignal(cx, float64(0)),
		SnippetVersion:     core.NewSignal(cx, 0),
		ThumbVersion:       core.NewSignal(cx, 0),
		lastPolledLine:     -1,
		windowState:        windowState,
	}

	textview.ProvideSearch(cx, st.PreviewSearch)
	installScrollbars(cx)

	st.restoreWindow()
	if desktop.IsAvailable(cx) {
		firstFrame := true
		cx.Effect(func() {
			_ = cx.Env().WindowFrame()
			_ = cx.Env().Maximized()
			if firstFrame {
				firstFrame = false
				return
			}
			st.scheduleWindowPersist()
		})
	}

	// Apply appearance, language, and Windows material reactively. The
	// Settings signal treats every Set as a change, so compare the three
	// values here and skip the native work when only another field moved.
	firstAppearance := true
	var appliedTheme session.ThemeMode
	var appliedLanguage string
	var appliedMaterial bool
	cx.Effect(func() {
		s := st.Settings.Get()
		if firstAppearance || s.Theme != appliedTheme {
			switch s.Theme {
			case session.ThemeLight:
				cx.SetAppearance(core.AppearanceLight)
			case session.ThemeDark:
				cx.SetAppearance(core.AppearanceDark)
			default:
				cx.SetAppearance(core.AppearanceSystem)
			}
			appliedTheme = s.Theme
		}
		if firstAppearance || s.Language != appliedLanguage {
			if s.Language != "" {
				cx.SetLocale(s.Language)
			}
			appliedLanguage = s.Language
		}
		if firstAppearance || s.SidebarMaterial != appliedMaterial {
			if desktop.IsAvailable(cx) {
				if s.SidebarMaterial {
					desktop.SetWindowMaterial(cx, desktop.WindowMaterialAcrylic)
				} else {
					desktop.SetWindowMaterial(cx, desktop.WindowMaterialNone)
				}
			}
			appliedMaterial = s.SidebarMaterial
		}
		firstAppearance = false
	})

	// Keep PreviewSearch synced with the find bar when preview is visible.
	cx.Effect(func() {
		open := st.FindOpen.Get()
		q := st.FindQuery.Get()
		caseSens := st.FindCase.Get()
		wholeWord := st.FindWholeWord.Get()
		mode := st.effectiveViewMode()
		inDoc := st.Page.Get() == PageDocument
		if open && inDoc && (mode == session.ViewRead || mode == session.ViewSplit) {
			st.PreviewSearch.Open()
			st.PreviewSearch.SetOptions(textview.FindOptions{
				CaseSensitive: caseSens,
				WholeWord:     wholeWord,
			})
			st.PreviewSearch.SetQuery(q)
		} else {
			st.PreviewSearch.SetQuery("")
			st.PreviewSearch.Close()
		}
	})

	// Update native window title when document / dirty state / workspace changes.
	cx.Effect(func() {
		if !desktop.IsAvailable(cx) {
			return
		}
		doc := st.Doc.Get()
		dirty := st.DocDirty.Get()
		ws := st.Workspace.Get()
		page := st.Page.Get()
		switch {
		case page == PageLoading:
			desktop.SetTitle(cx, "AimiMD")
		case page == PageDocument && doc != nil:
			name := workspace.TrimMarkdownExt(filepath.Base(doc.Path))
			if dirty {
				desktop.SetTitle(cx, "● "+name+" — AimiMD")
			} else {
				desktop.SetTitle(cx, name+" — AimiMD")
			}
		case ws != nil:
			desktop.SetTitle(cx, ws.Name+" — AimiMD")
		default:
			desktop.SetTitle(cx, "AimiMD")
		}
	})

	// Refresh workspace tree when the window regains focus (plan §5.5).
	lastLifecycle := core.LifecycleActive
	cx.Effect(func() {
		lc := cx.Env().Lifecycle()
		if lc == core.LifecycleActive && lastLifecycle != core.LifecycleActive {
			st.RefreshWorkspaceAsync()
			st.CheckExternalChangeNow()
		}
		if lc != core.LifecycleActive && lastLifecycle == core.LifecycleActive {
			st.saveWindow()
		}
		lastLifecycle = lc
	})

	// Poll open document every 2 seconds for external modifications (plan §5.5).
	st.scheduleExternalPoll()

	// Lightweight 60ms scroll poll only when the source editor is focused in split view (plan §5.2).
	st.scheduleEditorScrollPoll()

	// Restore last workspace & document if still present on disk.
	st.restoreSession(sess)

	return st
}

// UpdateSettings applies fn to settings and persists them to cx.Storage().
func (st *AppState) UpdateSettings(fn func(*session.Settings)) {
	s := st.Settings.GetUntracked()
	fn(&s)
	s.Normalize()
	st.Settings.Set(s)
	if st.stopSettingsPersist != nil {
		st.stopSettingsPersist()
		st.stopSettingsPersist = nil
	}
	if raw, err := session.EncodeSettings(s); err == nil {
		_ = st.CX.Storage().SetItem(session.SettingsKey, raw)
	}
	st.bumpMenu()
}

// UpdateSettingsLive applies fn immediately to the reactive Settings signal
// for high-frequency controls (such as frosted-glass sliders) without rebuilding
// the native menu bar, and debounces writing to cx.Storage().
func (st *AppState) UpdateSettingsLive(fn func(*session.Settings)) {
	prev := st.Settings.GetUntracked()
	next := prev
	fn(&next)
	next.Normalize()
	st.Settings.Set(next)
	if st.stopSettingsPersist != nil {
		st.stopSettingsPersist()
	}
	st.stopSettingsPersist = st.CX.AfterFunc(150*time.Millisecond, func() {
		st.stopSettingsPersist = nil
		cur := st.Settings.GetUntracked()
		if raw, err := session.EncodeSettings(cur); err == nil {
			_ = st.CX.Storage().SetItem(session.SettingsKey, raw)
		}
	})
}

// restoreWindow applies the frame saved at the last quit.
func (st *AppState) restoreWindow() {
	if !desktop.IsAvailable(st.CX) {
		return
	}
	w := st.windowState
	if w.Width < 320 || w.Height < 240 {
		return
	}
	desktop.SetWindowFrame(st.CX, desktop.WindowFrame{
		X:      core.Points(w.X),
		Y:      core.Points(w.Y),
		Width:  core.Points(w.Width),
		Height: core.Points(w.Height),
		Move:   true,
	})
	if w.Maximized {
		desktop.SetMaximized(st.CX, true)
	}
}

// scheduleWindowPersist debounces frame writes while the window is dragged.
func (st *AppState) scheduleWindowPersist() {
	if st.stopWindowPersist != nil {
		st.stopWindowPersist()
	}
	st.stopWindowPersist = st.CX.AfterFunc(300*time.Millisecond, func() {
		st.stopWindowPersist = nil
		st.saveWindow()
	})
}

// saveWindow stores the last normal frame and the maximized state.
func (st *AppState) saveWindow() {
	if !desktop.IsAvailable(st.CX) {
		return
	}
	f := desktop.Frame(st.CX)
	if f.Width <= 0 || f.Height <= 0 {
		return
	}
	w := st.windowState
	w.Maximized = desktop.Maximized(st.CX)
	if !w.Maximized {
		w.X = int(math.Round(float64(f.X)))
		w.Y = int(math.Round(float64(f.Y)))
		w.Width = int(math.Round(float64(f.Width)))
		w.Height = int(math.Round(float64(f.Height)))
	}
	if w == st.windowState {
		return
	}
	st.windowState = w
	if raw, err := session.EncodeWindow(w); err == nil {
		_ = st.CX.Storage().SetItem(session.WindowKey, raw)
	}
}

// PersistSession writes current session state (workspace, document, cursor, scroll) to storage.
func (st *AppState) PersistSession() {
	if st.stopSettingsPersist != nil {
		st.stopSettingsPersist()
		st.stopSettingsPersist = nil
		cur := st.Settings.GetUntracked()
		if raw, err := session.EncodeSettings(cur); err == nil {
			_ = st.CX.Storage().SetItem(session.SettingsKey, raw)
		}
	}
	sess := st.Session.GetUntracked()
	if ws := st.Workspace.GetUntracked(); ws != nil {
		sess.LastWorkspace = ws.Root
	}
	sess.LastFolder = st.CurrentFolder.GetUntracked()
	if doc := st.Doc.GetUntracked(); doc != nil && doc.Path != "" {
		sess.LastDocument = doc.Path
		sess.SetDocPosition(doc.Path, session.DocPosition{
			CursorLine:  st.CursorLine.GetUntracked(),
			CursorCol:   st.CursorCol.GetUntracked(),
			TopBlock:    st.TopBlock.GetUntracked(),
			UpdatedUnix: st.CX.Now().Unix(),
		})
	}
	sess.InDocument = st.Page.GetUntracked() == PageDocument && st.Doc.GetUntracked() != nil
	st.Session.Set(sess)
	if raw, err := session.EncodeSession(sess); err == nil {
		_ = st.CX.Storage().SetItem(session.SessionKey, raw)
	}
}

func (st *AppState) restoreSession(sess session.Session) {
	roots := append([]string(nil), st.Settings.GetUntracked().WorkspaceRoots...)
	if len(roots) == 0 && sess.LastWorkspace != "" {
		roots = []string{sess.LastWorkspace}
		st.UpdateSettings(func(s *session.Settings) { s.WorkspaceRoots = roots })
	}
	var trees []*workspace.Workspace
	for _, root := range roots {
		// Show the last scan immediately, then refresh it in the background.
		if ws := st.loadCachedTree(root); ws != nil {
			trees = append(trees, ws)
			continue
		}
		if ws, err := workspace.Scan(root); err == nil {
			trees = append(trees, ws)
			st.saveCachedTree(ws)
		}
	}
	st.ProjectTrees.Set(trees)

	active := sess.LastWorkspace
	if active == "" && len(trees) > 0 {
		active = trees[0].Root
	}
	for _, ws := range trees {
		if !strings.EqualFold(filepath.Clean(ws.Root), filepath.Clean(active)) {
			continue
		}
		st.Workspace.Set(ws)
		folder := sess.LastFolder
		if folder == "" || ws.Find(folder) == nil {
			folder = ws.Root
		}
		st.CurrentFolder.Set(folder)
		st.expandAncestors(ws.Root, folder)
		st.Page.Set(PageLibrary)
		break
	}
	if sess.InDocument && sess.LastDocument != "" {
		if _, err := os.Stat(sess.LastDocument); err == nil {
			st.openDocumentImmediate(sess.LastDocument)
		}
	}
	st.CX.AfterFunc(150*time.Millisecond, st.RefreshWorkspaceAsync)
}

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
	roots := make([]string, 0, len(st.Settings.GetUntracked().WorkspaceRoots))
	for _, r := range st.Settings.GetUntracked().WorkspaceRoots {
		if !strings.EqualFold(filepath.Clean(r), root) {
			roots = append(roots, r)
		}
	}
	st.UpdateSettings(func(s *session.Settings) { s.WorkspaceRoots = roots })
	st.CX.Storage().RemoveItem(workspace.CacheKey(root))
	if cur := st.Workspace.GetUntracked(); cur == nil || !strings.EqualFold(filepath.Clean(cur.Root), root) {
		st.refreshProjectTrees(false)
		return
	}
	if len(roots) > 0 {
		st.OpenWorkspace(roots[0])
		return
	}
	st.CX.Batch(func() {
		st.Workspace.Set(nil)
		st.Doc.Set(nil)
		st.DocText.Set("")
		st.DocDirty.Set(false)
		st.DocIndex.Set(markdown.Index{})
		st.ProjectTrees.Set(nil)
		st.Page.Set(PageWelcome)
	})
	st.PersistSession()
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
	st.invalidateSnippet(doc.Path)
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
		if cur := st.Doc.GetUntracked(); cur != nil && strings.EqualFold(filepath.Clean(cur.Path), filepath.Clean(oldPath)) {
			cur.Path = newPath
			st.Doc.Set(cur)
		}
		if strings.EqualFold(filepath.Clean(st.CurrentFolder.GetUntracked()), filepath.Clean(oldPath)) {
			st.CurrentFolder.Set(newPath)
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
	// Deleting the document being edited must not drop text typed since the
	// last save. A conflict or write error leaves it open for the user.
	if doc := st.Doc.GetUntracked(); doc != nil && doc.Path != "" &&
		doc.Dirty && !doc.ReadOnly &&
		strings.EqualFold(filepath.Clean(doc.Path), filepath.Clean(target)) {
		if !st.SaveCurrent(false) {
			st.DeleteTarget.Set("")
			return
		}
	}
	st.cancelTimers()
	st.DeleteTarget.Set("")
	onDeleted := func() {
		if cur := st.Doc.GetUntracked(); cur != nil && strings.EqualFold(filepath.Clean(cur.Path), filepath.Clean(target)) {
			st.CX.Batch(func() {
				st.Doc.Set(nil)
				st.DocText.Set("")
				st.DocDirty.Set(false)
				st.DocIndex.Set(markdown.Index{})
				if st.Workspace.GetUntracked() != nil {
					st.Page.Set(PageLibrary)
				} else {
					st.Page.Set(PageWelcome)
				}
			})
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
	if newPath == path {
		return
	}
	if doc := st.Doc.GetUntracked(); doc != nil && underPath(doc.Path, path) {
		doc.Path = newPath + strings.TrimPrefix(doc.Path, path)
		st.Doc.Set(doc)
	}
	if cur := st.CurrentFolder.GetUntracked(); underPath(cur, path) {
		st.CurrentFolder.Set(newPath + strings.TrimPrefix(cur, path))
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
	ws := st.Workspace.GetUntracked()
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

// IsDirExpanded reports whether path is expanded in the sidebar tree.
func (st *AppState) IsDirExpanded(path string) bool {
	return st.ExpandedDirs.Get()[strings.ToLower(filepath.Clean(path))]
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
// anchors, sibling Markdown documents, then the system for anything else.
func (st *AppState) HandleLink(raw string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	if strings.HasPrefix(raw, "#fn-") {
		if n, err := strconv.Atoi(raw[len("#fn-"):]); err == nil && n > 0 && n <= len(st.DocIndex.GetUntracked().Footnotes) {
			st.pushNavPoint()
			st.JumpToFootnote(n)
			return
		}
	}
	if strings.HasPrefix(raw, "#fnref-") {
		if n, err := strconv.Atoi(raw[len("#fnref-"):]); err == nil && n > 0 && n <= len(st.DocIndex.GetUntracked().Footnotes) {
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
	st.CX.OpenURL(raw, func(ok bool) {
		if !ok {
			st.ShowError(locales.For(st.CX).ErrOpenLink(raw))
		}
	})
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
	idx := st.DocIndex.GetUntracked()
	if number <= 0 || number > len(idx.Footnotes) {
		return
	}
	note := idx.Footnotes[number-1]
	mode := st.Settings.GetUntracked().ViewMode
	if mode == session.ViewEdit || mode == session.ViewSplit {
		st.EditorRef.GoToLine(note.Line)
		st.EditorRef.RevealPosition(beditor.Position{Line: note.Line}, false)
	}
	if mode == session.ViewRead || mode == session.ViewSplit {
		st.PreviewListRef.ScrollToIndexAt(len(idx.Blocks), 0, 0, true)
	}
}

// JumpToFootnoteRef returns from the end notes to the first reference.
func (st *AppState) JumpToFootnoteRef(number int) {
	idx := st.DocIndex.GetUntracked()
	if number <= 0 || number > len(idx.Footnotes) {
		return
	}
	note := idx.Footnotes[number-1]
	if note.RefBlock < 0 {
		return
	}
	mode := st.Settings.GetUntracked().ViewMode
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
	doc := st.Doc.GetUntracked()
	if doc == nil || doc.Path == "" {
		return path
	}
	return filepath.Clean(filepath.Join(filepath.Dir(doc.Path), path))
}

// resolveAsset turns a relative image source into an absolute local path.
func (st *AppState) resolveAsset(src string) string {
	src = strings.TrimSpace(src)
	if src == "" || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "asset:") {
		return src
	}
	lower := strings.ToLower(src)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "file:") {
		return src
	}
	return st.resolveDocLink(src)
}

func isExternalLink(link string) bool {
	lower := strings.ToLower(link)
	for _, prefix := range []string{"http://", "https://", "mailto:", "tel:", "ftp://"} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func isMarkdownPath(link string) bool {
	if i := strings.IndexAny(link, "?#"); i >= 0 {
		link = link[:i]
	}
	switch strings.ToLower(filepath.Ext(link)) {
	case ".md", ".markdown", ".mdown", ".mkd":
		return true
	}
	return false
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

// SnippetFor returns a cached card preview snippet for entry, triggering an
// asynchronous bounded head read (2 KiB max) if not yet cached.
func (st *AppState) SnippetFor(entry *workspace.Entry) string {
	_ = st.SnippetVersion.Get()
	if entry == nil || entry.IsDir {
		return ""
	}
	key := snippetKey(entry)
	if val, ok := st.snippetCache.Load(key); ok {
		return val.(string)
	}
	if _, loading := st.snippetInFlight.LoadOrStore(key, true); !loading {
		path := entry.Path
		go func() {
			defer st.snippetInFlight.Delete(key)
			head, err := workspace.ReadHead(path, 2048)
			if err != nil {
				// Do not cache a read failure: the next render tries again.
				return
			}
			st.snippetCache.Store(key, markdown.CardSnippet(head, 4, 160))
			st.CX.Post(func() {
				st.SnippetVersion.Update(func(n int) int { return n + 1 })
			})
		}()
	}
	return ""
}

// thumbBlocks caps how much of a document a library card preview renders.
const thumbBlocks = 24

// thumbDoc is a parsed document head a library card draws.
type thumbDoc struct {
	doc textview.Document
}

// ThumbFor returns the parsed card thumbnail for entry, scheduling an
// asynchronous bounded head read the first time it is asked for.
func (st *AppState) ThumbFor(entry *workspace.Entry) (textview.Document, bool) {
	_ = st.ThumbVersion.Get()
	if entry == nil || entry.IsDir {
		return textview.Document{}, false
	}
	key := snippetKey(entry)
	if val, ok := st.thumbCache.Load(key); ok {
		return val.(thumbDoc).doc, true
	}
	if _, loading := st.thumbInFlight.LoadOrStore(key, true); !loading {
		path := entry.Path
		go func() {
			defer st.thumbInFlight.Delete(key)
			head, err := workspace.ReadHead(path, 16*1024)
			if err != nil {
				return
			}
			doc := thumbnailDoc(head)
			if len(doc.Blocks) == 0 {
				return
			}
			// shortcut: a full cache is dropped whole rather than aged out,
			// which only costs a re-read of the visible cards.
			if atomic.AddInt64(&st.thumbCount, 1) > 400 {
				st.thumbCache.Clear()
				atomic.StoreInt64(&st.thumbCount, 1)
			}
			st.thumbCache.Store(key, thumbDoc{doc: doc})
			st.CX.Post(func() {
				st.ThumbVersion.Update(func(n int) int { return n + 1 })
			})
		}()
	}
	return textview.Document{}, false
}

// thumbnailDoc parses a document head into at most thumbBlocks blocks,
// dropping the frontmatter card the filename already covers.
func thumbnailDoc(head string) textview.Document {
	if i := strings.LastIndexByte(head, '\n'); i > 0 {
		head = head[:i+1]
	}
	doc := textview.ParseWith(head, textview.Options{
		NoMath:      true,
		NoAlerts:    false,
		Frontmatter: true,
	})
	out := make([]textview.Block, 0, thumbBlocks)
	for _, b := range doc.Blocks {
		if c, ok := b.(textview.Custom); ok && c.Name == "frontmatter" {
			continue
		}
		if len(out) >= thumbBlocks {
			break
		}
		out = append(out, b)
	}
	doc.Blocks = out
	doc.Footnotes = nil
	return doc
}

func (st *AppState) invalidateSnippet(path string) {
	clean := strings.ToLower(filepath.Clean(path))
	st.snippetCache.Range(func(k, _ any) bool {
		if ks, ok := k.(string); ok && strings.HasPrefix(ks, clean+"|") {
			st.snippetCache.Delete(k)
		}
		return true
	})
	st.thumbCache.Range(func(k, _ any) bool {
		if ks, ok := k.(string); ok && strings.HasPrefix(ks, clean+"|") {
			st.thumbCache.Delete(k)
		}
		return true
	})
	st.SnippetVersion.Update(func(n int) int { return n + 1 })
}

func snippetKey(e *workspace.Entry) string {
	return strings.ToLower(filepath.Clean(e.Path)) + "|" + e.ModTime.UTC().Format(time.RFC3339Nano) + "|" + strconv.FormatInt(e.Size, 10)
}

// clearPreviewCaches drops per-file previews and image sizes when the library
// root changes; they rebuild on demand and otherwise grow for the session.
func (st *AppState) clearPreviewCaches() {
	st.snippetCache.Clear()
	st.snippetInFlight.Clear()
	st.thumbCache.Clear()
	st.thumbInFlight.Clear()
	atomic.StoreInt64(&st.thumbCount, 0)
	st.imageSizes.Clear()
	st.svgMu.Lock()
	st.svgEntries = nil
	st.svgMu.Unlock()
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

// ShowError displays a non-blocking error toast.
func (st *AppState) ShowError(msg string) {
	st.Toaster.Show(nsui.ToastContent{
		Type:     nsui.ToastError,
		Title:    msg,
		Duration: 4 * time.Second,
	})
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

func (st *AppState) activeDir() string {
	if cur := st.CurrentFolder.GetUntracked(); cur != "" {
		return cur
	}
	if doc := st.Doc.GetUntracked(); doc != nil && doc.Path != "" {
		return filepath.Dir(doc.Path)
	}
	if ws := st.Workspace.GetUntracked(); ws != nil {
		return ws.Root
	}
	return ""
}

func (st *AppState) cancelTimers() {
	if st.stopAutoSave != nil {
		st.stopAutoSave()
		st.stopAutoSave = nil
	}
	if st.stopParseTimer != nil {
		st.stopParseTimer()
		st.stopParseTimer = nil
	}
}

func (st *AppState) bumpMenu() {
	st.MenuRevision.Update(func(n int) int { return n + 1 })
}

// bumpMenuSoon coalesces the menu rebuilds caused by fast typing.
func (st *AppState) bumpMenuSoon() {
	if st.stopMenuBump != nil {
		st.stopMenuBump()
	}
	st.stopMenuBump = st.CX.AfterFunc(120*time.Millisecond, func() {
		st.stopMenuBump = nil
		st.bumpMenu()
	})
}

// LinkColor returns the theme's ink-blue accent used for document links,
// outline ticks and focus indicators.
func LinkColor(cx *core.Scope) core.Color {
	return nsui.ColorsOf(cx).Info()
}
