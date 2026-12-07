// Command AimiMD is a local-first Markdown reader and editor built with NSGo v0.5.0.
package main

import (
	_ "embed"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/i18n"

	"aimimd/internal/session"
	"aimimd/locales"
	appui "aimimd/ui"
)

//go:embed theme.json
var themeJSON []byte

//go:embed assets/Icon.png
var appIconPNG []byte

func init() {
	appui.SetAppIconPNG(appIconPNG)
}

var parsedTheme = func() *core.Theme {
	t, err := core.ParseTheme(themeJSON)
	if err != nil {
		return core.DefaultTheme()
	}
	return t
}()

// Root mounts AimiMD's main window tree.
func Root(cx *core.Scope) core.Node {
	_, node := buildApp(cx)
	return node
}

func buildApp(cx *core.Scope) (*appui.AppState, core.Node) {
	cx.SetTheme(parsedTheme.Clone())
	st := appui.NewAppState(cx)

	bindShortcuts(cx, st)
	bindApplicationMenu(cx, st)
	bindDesktopLifecycle(cx, st)
	installNativeWindowChrome(cx)

	return st, appui.Shell(cx, st)
}

func bindShortcuts(cx *core.Scope, st *appui.AppState) {
	always := core.KeyOptions{When: core.KeyAlways}

	cx.OnKeyWith("mod+o", always, st.PickFileDialog)
	cx.OnKeyWith("mod+shift+o", always, st.PickWorkspaceDialog)
	cx.OnKeyWith("mod+s", always, func() { st.SaveCurrent(false) })
	cx.OnKeyWith("mod+shift+s", always, st.SaveAsDialog)
	cx.OnKeyWith("mod+n", always, func() { st.OpenPromptNewFile("") })
	cx.OnKeyWith("alt+left", always, st.NavigateUp)
	cx.OnKeyWith("mod+f", always, func() { st.OpenFind(false) })
	cx.OnKeyWith("mod+h", always, func() { st.OpenFind(true) })
	cx.OnKeyWith("f3", always, st.FindNext)
	cx.OnKeyWith("shift+f3", always, st.FindPrev)
	cx.OnKeyWith(`mod+\`, always, st.CycleViewMode)
	cx.OnKeyWith("mod+t", always, st.RequestTranslate)
	cx.OnKeyWith("mod+p", always, st.OpenQuickFiles)
	cx.OnKeyWith("mod+k", always, st.OpenQuickCommands)
	cx.OnKeyWith("mod+shift+f", always, st.OpenQuickSearch)
	cx.OnKeyWith("mod+,", always, func() {
		if st.Page.GetUntracked() == appui.PageSettings {
			st.CloseSettings()
		} else {
			st.OpenSettings()
		}
	})
	cx.OnKey("escape", func() {
		if st.FindOpen.GetUntracked() {
			st.CloseFind()
		} else if st.Page.GetUntracked() == appui.PageSettings {
			st.CloseSettings()
		}
	})
}

func bindApplicationMenu(cx *core.Scope, st *appui.AppState) {
	if !desktop.IsAvailable(cx) {
		return
	}
	cx.Effect(func() {
		_ = st.MenuRevision.Get()
		_ = i18n.Language(cx)
		tr := locales.For(cx)
		doc := st.Doc.Get()
		hasDoc := doc != nil && st.Page.Get() == appui.PageDocument
		dirty := st.DocDirty.Get()
		readOnly := st.DocReadOnly.Get()
		s := st.Settings.Get()
		_ = st.Session.Get()
		canUndo := hasDoc && st.EditorRef.CanUndo()
		canRedo := hasDoc && st.EditorRef.CanRedo()

		recentMenu := desktop.MenuItem{Label: tr.MenuRecentDocs()}
		if recent := st.RecentDocuments(10); len(recent) > 0 {
			recentMenu.Items = make([]desktop.MenuItem, 0, len(recent))
			for _, p := range recent {
				path := p
				recentMenu.Items = append(recentMenu.Items, desktop.MenuItem{
					Label:    filepath.Base(filepath.Dir(path)) + "/" + filepath.Base(path),
					OnSelect: func() { st.OpenDocumentFromUser(path) },
				})
			}
		}

		fileItems := []desktop.MenuItem{
			{
				Label:    tr.NewFile(),
				Shortcut: "mod+n",
				Disabled: st.Workspace.Get() == nil,
				OnSelect: func() { st.OpenPromptNewFile("") },
			},
			{
				Label:    tr.OpenFile(),
				Shortcut: "mod+o",
				OnSelect: st.PickFileDialog,
			},
			{
				Label:    tr.OpenFolder(),
				Shortcut: "mod+shift+o",
				OnSelect: st.PickWorkspaceDialog,
			},
			{Separator: true},
			{
				Label:    tr.QuickOpen(),
				Shortcut: "mod+p",
				OnSelect: st.OpenQuickFiles,
			},
			{
				Label:    tr.SearchInLibrary(),
				Shortcut: "mod+shift+f",
				Disabled: st.Workspace.Get() == nil,
				OnSelect: st.OpenQuickSearch,
			},
		}
		if len(recentMenu.Items) > 0 {
			fileItems = append(fileItems, recentMenu)
		}
		fileItems = append(fileItems,
			desktop.MenuItem{Separator: true},
			desktop.MenuItem{
				Label:    tr.MenuSave(),
				Shortcut: "mod+s",
				Disabled: !hasDoc || !dirty || readOnly,
				OnSelect: func() { st.SaveCurrent(false) },
			},
			desktop.MenuItem{
				Label:    tr.MenuSaveAs(),
				Shortcut: "mod+shift+s",
				Disabled: !hasDoc,
				OnSelect: st.SaveAsDialog,
			},
			desktop.MenuItem{Separator: true},
			desktop.MenuItem{
				Label:    tr.MenuSettings(),
				Shortcut: "mod+,",
				OnSelect: st.OpenSettings,
			},
			desktop.MenuItem{Separator: true},
			desktop.MenuItem{
				Label: tr.MenuQuit(),
				Role:  desktop.MenuQuit,
			},
		)

		desktop.SetApplicationMenu(cx, []desktop.MenuItem{
			{
				Label: tr.MenuFile(),
				Items: fileItems,
			},
			{
				Label: tr.MenuEdit(),
				Items: []desktop.MenuItem{
					{Label: tr.MenuUndo(), Role: desktop.MenuUndo, Disabled: !canUndo},
					{Label: tr.MenuRedo(), Role: desktop.MenuRedo, Disabled: !canRedo},
					{Separator: true},
					{Label: tr.MenuCut(), Role: desktop.MenuCut},
					{Label: tr.MenuCopy(), Role: desktop.MenuCopy},
					{Label: tr.MenuPaste(), Role: desktop.MenuPaste},
					{Label: tr.MenuSelectAll(), Role: desktop.MenuSelectAll},
					{Separator: true},
					{
						Label:    tr.MenuFind(),
						Shortcut: "mod+f",
						Disabled: !hasDoc,
						OnSelect: func() { st.OpenFind(false) },
					},
					{
						Label:    tr.MenuReplace(),
						Shortcut: "mod+h",
						Disabled: !hasDoc,
						OnSelect: func() { st.OpenFind(true) },
					},
				},
			},
			{
				Label: tr.MenuView(),
				Items: []desktop.MenuItem{
					{
						Label:     tr.ViewRead(),
						Checkable: true,
						Checked:   s.ViewMode == session.ViewRead,
						OnSelect:  func() { st.SetViewMode(session.ViewRead) },
					},
					{
						Label:     tr.ViewSplit(),
						Checkable: true,
						Checked:   s.ViewMode == session.ViewSplit,
						OnSelect:  func() { st.SetViewMode(session.ViewSplit) },
					},
					{
						Label:     tr.ViewEdit(),
						Checkable: true,
						Checked:   s.ViewMode == session.ViewEdit,
						OnSelect:  func() { st.SetViewMode(session.ViewEdit) },
					},
					{Separator: true},
					{
						Label:    tr.MenuCycleView(),
						Shortcut: `mod+\`,
						OnSelect: st.CycleViewMode,
					},
					{
						Label:    tr.Translate(),
						Shortcut: "mod+t",
						Disabled: !hasDoc,
						OnSelect: st.RequestTranslate,
					},
					{
						Label:     tr.ToggleSidebar(),
						Checkable: true,
						Checked:   s.ShowSidebar,
						OnSelect: func() {
							st.UpdateSettings(func(cfg *session.Settings) { cfg.ShowSidebar = !cfg.ShowSidebar })
						},
					},
					{
						Label:     tr.ToggleOutline(),
						Checkable: true,
						Checked:   s.ShowOutline,
						OnSelect: func() {
							st.UpdateSettings(func(cfg *session.Settings) { cfg.ShowOutline = !cfg.ShowOutline })
						},
					},
					{
						Label:    tr.BackToParent(),
						Shortcut: "alt+left",
						OnSelect: st.NavigateUp,
					},
				},
			},
			{
				Label: tr.MenuHelp(),
				Items: []desktop.MenuItem{
					{
						Label:    tr.Shortcuts(),
						OnSelect: func() { st.ShortcutsOpen.Set(true) },
					},
					{
						Label: tr.MenuAbout(),
						OnSelect: func() {
							st.SettingsTab.Set("about")
							st.OpenSettings()
						},
					},
				},
			},
		})
	})
}

// closeBlocked reports whether the window must stay open because the dirty
// document could not be written. A conflict or any write error keeps it open.
func closeBlocked(st *appui.AppState) bool {
	if !st.DocDirty.GetUntracked() || st.DocReadOnly.GetUntracked() {
		return false
	}
	return !st.SaveCurrent(false)
}

func bindDesktopLifecycle(cx *core.Scope, st *appui.AppState) {
	if !desktop.IsAvailable(cx) {
		return
	}

	desktop.OnOpenFiles(cx, func(paths []string) {
		for _, p := range paths {
			info, err := os.Stat(p)
			if err != nil {
				continue
			}
			if info.IsDir() {
				st.OpenWorkspace(p)
				return
			}
			st.OpenDocumentFromUser(p)
			return
		}
	})

	if win := desktop.CurrentWindow(cx); win != nil {
		win.OnClosing(cx, func(c *desktop.WindowClosing) {
			st.PersistSession()
			if closeBlocked(st) {
				c.Cancel()
			}
		})
	}

	desktop.OnQuitRequest(cx, func(q *desktop.QuitRequest) {
		st.PersistSession()
		if q.Forced() {
			return
		}
		if closeBlocked(st) {
			done := q.Defer()
			done(false)
		}
	})
}

func main() {
	nsgo.Run(
		Root,
		nsgo.WindowSize(1240, 820),
		nsgo.WindowConstraints(core.WindowConstraints{
			MinWidth:  760,
			MinHeight: 520,
		}),
		nsgo.WindowMaterial(core.WindowMaterialAcrylic),
		nsgo.InstanceKey("dev.nsgo.aimimd"),
	)
	// 0.5.0's nsgo.WindowTitleBar launch option does not reach the Windows
	// main window (surface config keeps TitleBarDefault, verified by probe),
	// so the hidden title bar is still applied at runtime in ui.Shell.
}
