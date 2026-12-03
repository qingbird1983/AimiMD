package ui

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

// ShowError displays a non-blocking error toast.
func (st *AppState) ShowError(msg string) {
	st.Toaster.Show(nsui.ToastContent{
		Type:     nsui.ToastError,
		Title:    msg,
		Duration: 4 * time.Second,
	})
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
