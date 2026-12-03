package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"aimimd/internal/document"
	"aimimd/internal/markdown"
	"aimimd/internal/session"
	appui "aimimd/ui"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

func startDesktopApp(t *testing.T, storage map[string]string) (*appui.AppState, *nsgotest.App) {
	t.Helper()
	var st *appui.AppState
	opts := []nsgotest.Option{
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Size(1280, 820),
	}
	if storage != nil {
		opts = append(opts, nsgotest.Storage(storage))
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		var node core.Node
		st, node = buildApp(cx)
		return node
	}, opts...)
	return st, app
}

func settled(app *nsgotest.App, fn func()) {
	app.Post(fn)
	app.Settle()
}

// waitPage settles the app until it reaches want, which covers the background
// folder scan added to OpenWorkspace.
func waitPage(t *testing.T, app *nsgotest.App, st *appui.AppState, want appui.PageKind) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		app.Settle()
		if st.Page.GetUntracked() == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("page = %v, want %v", st.Page.GetUntracked(), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func openWorkspace(t *testing.T, app *nsgotest.App, st *appui.AppState, root string) {
	t.Helper()
	settled(app, func() { st.OpenWorkspace(root) })
	waitPage(t, app, st, appui.PageLibrary)
}

func TestWelcomeAndSettingsNavigation(t *testing.T) {
	_, app := startDesktopApp(t, nil)

	// Starts on Welcome view when no previous workspace is saved.
	app.Find("id:welcome-view")
	app.Find("id:welcome-open-folder")
	app.Find("id:welcome-open-file")

	// Open Settings from sidebar footer and verify categories render.
	app.Press("id:settings-btn")
	app.Find("id:settings-view")
	app.Find("id:settings-nav-appearance")
	app.Find("id:settings-nav-reading")

	// Close Settings via the left-sidebar back button returns to Welcome view.
	app.Press("id:settings-back-btn")
	app.Find("id:welcome-view")
}

func TestTwoPaneShellSidebarToggleAndSettingsLayout(t *testing.T) {
	st, app := startDesktopApp(t, nil)

	// 1. Main content pane is flush edge-to-edge (no outer inset) beside the sidebar.
	root := app.Find("id:app-root").Bounds()
	pane := app.Find("id:content").Bounds()
	if pane.Origin.Y != 0 {
		t.Errorf("main content pane Origin.Y = %v, want 0", pane.Origin.Y)
	}
	if rightGap := root.Size.Width - (pane.Origin.X + pane.Size.Width); rightGap != 0 {
		t.Errorf("main content pane right gap = %v, want 0", rightGap)
	}
	if bottomGap := root.Size.Height - (pane.Origin.Y + pane.Size.Height); bottomGap != 0 {
		t.Errorf("main content pane bottom gap = %v, want 0", bottomGap)
	}

	// Custom window control buttons align on the exact same vertical center as toolbar icons.
	assertWindowControlsAligned := func(label string) {
		t.Helper()
		minB := app.Find("id:win-minimize-btn").Bounds()
		maxB := app.Find("id:win-maximize-btn").Bounds()
		clsB := app.Find("id:win-close-btn").Bounds()
		if minB.Size.Width != 32 || minB.Size.Height != 32 ||
			maxB.Size.Width != 32 || maxB.Size.Height != 32 ||
			clsB.Size.Width != 32 || clsB.Size.Height != 32 {
			t.Errorf("%s: window control sizes = min(%v) max(%v) close(%v), want 32x32", label, minB.Size, maxB.Size, clsB.Size)
		}
		minCY := minB.Origin.Y + minB.Size.Height/2
		maxCY := maxB.Origin.Y + maxB.Size.Height/2
		clsCY := clsB.Origin.Y + clsB.Size.Height/2
		if minCY != maxCY || maxCY != clsCY {
			t.Errorf("%s: window control center Y mismatch: min=%v max=%v close=%v", label, minCY, maxCY, clsCY)
		}
	}
	assertWindowControlsAligned("main")

	// 2. Collapsing sidebar expands content pane full-width and exposes re-open toggle.
	app.Press("id:sidebar-toggle-btn")
	app.WaitFor("id:sidebar-toggle-collapsed-btn", time.Second)
	collapsed := app.Find("id:content").Bounds()
	if collapsed.Origin.X != 0 || collapsed.Origin.Y != 0 {
		t.Errorf("collapsed content pane Origin = (%v, %v), want (0, 0)", collapsed.Origin.X, collapsed.Origin.Y)
	}
	app.Press("id:sidebar-toggle-collapsed-btn")
	app.WaitFor("id:sidebar-panel", time.Second)

	// 3. Settings page uses the same two-pane layout without a top shell header.
	app.Press("id:settings-btn")
	app.Find("id:settings-view")
	app.Find("id:settings-sidebar")
	if app.Exists("id:shell-header") || app.Exists("id:settings-shell") {
		t.Errorf("settings page should not render a top shell header bar")
	}
	settingsPane := app.Find("id:settings-surface").Bounds()
	if settingsPane.Origin.Y != 0 {
		t.Errorf("settings detail pane Origin.Y = %v, want 0", settingsPane.Origin.Y)
	}
	if rightGap := root.Size.Width - (settingsPane.Origin.X + settingsPane.Size.Width); rightGap != 0 {
		t.Errorf("settings detail pane right gap = %v, want 0", rightGap)
	}
	if bottomGap := root.Size.Height - (settingsPane.Origin.Y + settingsPane.Size.Height); bottomGap != 0 {
		t.Errorf("settings detail pane bottom gap = %v, want 0", bottomGap)
	}
	assertWindowControlsAligned("settings")

	// Switching category and filtering settings work inside the new layout.
	app.Press("id:settings-nav-reading")
	app.Find("id:set-reading-fontsize")
	settled(app, func() { st.SettingsQuery.Set("Acrylic") })
	app.Find("id:set-material")

	// Back button returns to Welcome view.
	app.Press("id:settings-back-btn")
	app.Find("id:welcome-view")
}

func TestSettingsCenteringAndDropdownPlacement(t *testing.T) {
	st, app := startDesktopApp(t, nil)

	app.Press("id:settings-btn")
	app.Find("id:settings-view")

	assertCentered := func(label string, expectOuterMargin bool) {
		t.Helper()
		surf := app.Find("id:settings-surface").Bounds()
		col := app.Find("id:settings-detail-column").Bounds()
		leftGap := col.Origin.X - surf.Origin.X
		rightGap := (surf.Origin.X + surf.Size.Width) - (col.Origin.X + col.Size.Width)
		if math.Abs(float64(leftGap-rightGap)) > 1.5 {
			t.Errorf("%s: settings detail column not horizontally centered: leftGap=%v rightGap=%v (surf=%+v col=%+v)",
				label, leftGap, rightGap, surf, col)
		}
		if expectOuterMargin && leftGap < 50 {
			t.Errorf("%s: expected outer centering margin > 50pt, got leftGap=%v", label, leftGap)
		}
	}

	// Centered at initial desktop width (1280), wider window (1600), and narrower window (820).
	// At 1280 the column fills its pane, so only the 1600 case keeps an outer margin.
	assertCentered("1280x820", false)
	app.Resize(1600, 820)
	app.Settle()
	assertCentered("1600x820", true)
	app.Resize(820, 620)
	app.Settle()
	assertCentered("820x620", false)
	app.Resize(1280, 820)
	app.Settle()
	assertCentered("restored 1280x820", false)

	// Appearance frosted-glass transparency slider exists and updates live (no frostiness slider).
	app.Press("id:settings-nav-appearance")
	app.Find("id:set-glass-transparency")
	if app.Exists("id:set-glass-frost") {
		t.Errorf("removed glass frostiness slider should not render")
	}
	app.Find("id:settings-appearance-glass-transparency >> text:35%")
	settled(app, func() {
		st.UpdateSettingsLive(func(s *session.Settings) {
			s.SidebarGlassTransparency = 20
		})
	})
	app.Find("id:settings-appearance-glass-transparency >> text:20%")
	app.Advance(200 * time.Millisecond)
	app.Settle()

	// Open reading width dropdown, verify it opens strictly below the trigger and has 2pt row gaps.
	app.Press("id:settings-nav-reading")
	app.Find("id:set-reading-width")
	app.Press("id:set-reading-width")
	app.Advance(200 * time.Millisecond)
	app.Settle()

	trigger := app.Find("id:set-reading-width").Bounds()
	popup := app.Find("id:set-reading-width-popup").Bounds()
	if popup.Origin.Y < trigger.Origin.Y+trigger.Size.Height {
		t.Errorf("dropdown popup overlaps trigger: trigger bottom=%v, popup top=%v",
			trigger.Origin.Y+trigger.Size.Height, popup.Origin.Y)
	}

	opt0 := app.Find("id:set-reading-width-0").Bounds()
	opt1 := app.Find("id:set-reading-width-1").Bounds()
	rowGap := opt1.Origin.Y - (opt0.Origin.Y + opt0.Size.Height)
	if rowGap < 1 || rowGap > 3 {
		t.Errorf("dropdown option row gap = %v, want 1..2pt", rowGap)
	}

	// Choose the 3rd option (Wide 880), then reopen to verify it still expands below the trigger.
	app.Press("id:set-reading-width-2")
	app.Settle()
	if got := st.Settings.GetUntracked().PageWidth; got != 880 {
		t.Fatalf("PageWidth after selecting option 2 = %d, want 880", got)
	}
	app.WaitForGone("id:set-reading-width-popup", time.Second)

	app.Press("id:set-reading-width")
	app.Advance(200 * time.Millisecond)
	app.Settle()
	trigger2 := app.Find("id:set-reading-width").Bounds()
	popup2 := app.Find("id:set-reading-width-popup").Bounds()
	if popup2.Origin.Y < trigger2.Origin.Y+trigger2.Size.Height {
		t.Errorf("reopened dropdown popup overlaps trigger: trigger bottom=%v, popup top=%v",
			trigger2.Origin.Y+trigger2.Size.Height, popup2.Origin.Y)
	}
}

func TestWorkspaceLibraryCardGridAndBreadcrumbs(t *testing.T) {
	// Build a realistic workspace with 20+ Markdown files and subfolders (A1).
	wsDir := t.TempDir()
	subDir := filepath.Join(wsDir, "guides")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 18; i++ {
		p := filepath.Join(wsDir, fmt.Sprintf("note-%02d.md", i))
		content := fmt.Sprintf("# Note %02d\n\nBody preview for note %02d.\n", i, i)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for i := 1; i <= 4; i++ {
		p := filepath.Join(subDir, fmt.Sprintf("guide-%02d.md", i))
		content := fmt.Sprintf("# Guide %02d\n\nGuide body %02d.\n", i, i)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	st, app := startDesktopApp(t, nil)

	// Open workspace -> lands on Quiet.md library card grid, matching sidebar tree.
	openWorkspace(t, app, st, wsDir)
	settled(app, func() { st.ToggleDir(wsDir) })
	app.Find("id:library-view")
	app.Find("id:library-grid")
	app.Find("id:sidebar-tree-wrap >> text:guides")
	app.Find("id:library-grid >> text:guides")

	// Enter subfolder -> breadcrumb updates, then open a document inside it.
	settled(app, func() { st.OpenFolderInWorkspace(subDir) })
	app.Find("id:library-grid >> text:guide-01 >> nth=0")
	settled(app, func() { st.OpenDocument(filepath.Join(subDir, "guide-01.md")) })
	app.Find("id:document-view")
	app.Find("id:breadcrumbs")
	app.Find("id:doc-preview >> text:Guide 01")

	// Default mode is Read -> no bottom status bar in Read mode.
	if app.Exists("id:status-bar") {
		t.Errorf("status-bar should be hidden in Read mode")
	}

	// Alt+Left navigates back up to parent folder library view.
	app.Key("alt+left")
	app.Find("id:library-view")

	// Create a new document via prompt dialog and verify it exists on disk.
	app.Press("id:new-file-btn")
	app.Find("id:prompt-dialog")
	settled(app, func() {
		st.PromptValue.Set("created-from-ui")
		st.SubmitPrompt()
	})
	createdPath := filepath.Join(subDir, "created-from-ui.md")
	if _, err := os.Stat(createdPath); err != nil {
		t.Fatalf("expected newly created file at %s: %v", createdPath, err)
	}
	app.Find("id:document-view")
}

func TestSplitEditPreviewOutlineAndFind(t *testing.T) {
	wsDir := t.TempDir()
	docPath := filepath.Join(wsDir, "sample.md")
	initial := strings.Join([]string{
		"# 概览",
		"",
		"这里有 **加粗文本** 和 `inlineCode`。",
		"",
		"## 列表与表格",
		"",
		"- [x] 任务完成",
		"- [ ] 待办事项",
		"",
		"| 项目 | 状态 |",
		"| --- | --- |",
		"| AimiMD | 进行中 |",
		"",
		"```go",
		"func hello() {}",
		"```",
	}, "\n") + "\n"
	if err := os.WriteFile(docPath, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, wsDir)
	settled(app, func() { st.OpenDocument(docPath) })

	// Left outline and preview both display document headings in Read mode.
	app.Find("id:doc-outline")
	app.Find("id:doc-outline >> text:概览")
	app.Find("id:doc-outline >> text:列表与表格")
	app.Find("id:doc-preview >> text:概览")

	// Switch to Split mode via Ctrl+\ -> shows editor, preview, and status bar.
	app.KeyDown("mod")
	app.KeyCode("Backslash")
	app.KeyUp("mod")
	app.Find("id:split-panes")
	app.Find("id:doc-editor")
	app.Find("id:doc-preview")
	app.Find("id:status-bar")

	// Feed Chinese Markdown through SetValue (headless Type drops non-ASCII).
	updated := initial + "\n## 第三节\n\n新增中文段落，包含关键检索词。\n"
	settled(app, func() {
		st.EditorRef.SetValue(updated)
		st.OnEditorChange(updated)
	})
	// Advance past 120ms parse debounce so block index and outline refresh.
	app.Advance(200 * time.Millisecond)
	app.WaitFor("id:doc-outline >> text:第三节", time.Second)

	// Open Find bar and search for Chinese keyword in both editor and preview.
	app.Key("mod+f")
	app.Find("id:find-bar")
	settled(app, func() { st.FindQuery.Set("关键检索词") })
	app.Settle()

	var edHits, pvHits int
	settled(app, func() {
		edHits = st.EditorSearchHits.GetUntracked().Count
		pvHits = st.PreviewSearch.Count()
	})
	if edHits != 1 {
		t.Errorf("editor search hits = %d, want 1", edHits)
	}
	if pvHits != 1 {
		t.Errorf("preview search hits = %d, want 1", pvHits)
	}

	// Jump via outline updates TopBlock and CursorLine.
	settled(app, func() {
		hs := st.DocIndex.GetUntracked().Headings
		if len(hs) < 3 {
			t.Errorf("expected >= 3 headings, got %d", len(hs))
			return
		}
		st.JumpToHeading(hs[2])
	})
	if got := st.CursorLine.GetUntracked(); got == 0 {
		t.Errorf("expected CursorLine > 0 after JumpToHeading")
	}
}

func TestAutoSaveAndExternalConflictProtection(t *testing.T) {
	wsDir := t.TempDir()
	docPath := filepath.Join(wsDir, "bom-crlf.md")
	origRaw, err := document.Encode("# 初始标题\n\n第一行\n", document.EncodingUTF8BOM, document.LineEndingCRLF)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(docPath, origRaw, 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, wsDir)
	settled(app, func() {
		st.OpenDocument(docPath)
		st.SetViewMode(session.ViewSplit)
	})

	// Edit text -> dirty -> advance 1.2s -> auto-saved preserving UTF-8 BOM + CRLF.
	edited := "# 初始标题\n\n第一行\n第二行自动保存\n"
	settled(app, func() { st.OnEditorChange(edited) })
	if !st.DocDirty.GetUntracked() {
		t.Fatalf("expected DocDirty=true right after edit")
	}
	app.Advance(1200 * time.Millisecond)
	app.Settle()

	if st.DocDirty.GetUntracked() {
		t.Fatalf("expected document to auto-save after 1.2s")
	}
	savedRaw, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(savedRaw) < 3 || savedRaw[0] != 0xEF || savedRaw[1] != 0xBB || savedRaw[2] != 0xBF {
		t.Errorf("UTF-8 BOM was not preserved on auto-save")
	}
	if !strings.Contains(string(savedRaw), "\r\n") {
		t.Errorf("CRLF line endings were not preserved on auto-save")
	}

	// Simulate an external write on disk with a newer mtime.
	extRaw, _ := document.Encode("# 外部修改内容\n", document.EncodingUTF8BOM, document.LineEndingCRLF)
	if err := os.WriteFile(docPath, extRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(5 * time.Second)
	_ = os.Chtimes(docPath, future, future)

	// Attempt manual save of local change -> conflict dialog opens without overwriting disk.
	settled(app, func() {
		st.OnEditorChange("# 本地未落盘修改\n")
		st.SaveCurrent(false)
	})
	app.Find("id:conflict-dialog")
	diskNow, _ := os.ReadFile(docPath)
	if !strings.Contains(string(diskNow), "外部修改内容") {
		t.Fatalf("disk file was overwritten despite external conflict")
	}

	// Choosing "Save Copy" creates a sibling conflict copy without losing external edits.
	app.Press("id:conflict-save-copy")
	app.WaitForGone("id:conflict-dialog", time.Second)
	matches, _ := filepath.Glob(filepath.Join(wsDir, "bom-crlf.conflict-*.md"))
	if len(matches) != 1 {
		t.Fatalf("expected 1 conflict copy file, got %v", matches)
	}
}

func TestSettingsAndSessionRestoreAcrossLaunches(t *testing.T) {
	wsDir := t.TempDir()
	docPath := filepath.Join(wsDir, "remember.md")
	if err := os.WriteFile(docPath, []byte("# 记忆测试\n\n段落一\n\n段落二\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Pre-populate storage as if written by a previous session.
	s := session.DefaultSettings()
	s.Theme = session.ThemeDark
	s.Language = "en"
	s.ViewMode = session.ViewSplit
	s.FontSize = 17
	s.PageWidth = 880
	rawSettings, _ := session.EncodeSettings(s)

	sess := session.DefaultSession()
	sess.PushRecentWorkspace(wsDir)
	sess.LastFolder = wsDir
	sess.LastDocument = docPath
	sess.InDocument = true
	rawSess, _ := session.EncodeSession(sess)

	st, app := startDesktopApp(t, map[string]string{
		session.SettingsKey: rawSettings,
		session.SessionKey:  rawSess,
	})

	// Restores directly into the previous document in Split mode, Dark theme, English UI.
	app.Find("id:document-view")
	app.Find("id:split-panes")
	if got := st.Settings.GetUntracked(); got.Theme != session.ThemeDark || got.FontSize != 17 || got.PageWidth != 880 || got.Language != "en" {
		t.Fatalf("restored settings mismatch: %+v", got)
	}
	if doc := st.Doc.GetUntracked(); doc == nil || filepath.Clean(doc.Path) != filepath.Clean(docPath) {
		t.Fatalf("expected previous document %s to be restored, got %+v", docPath, doc)
	}
	app.Find("text:Settings")
}

func TestReadingSyntaxFixture(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	fixtureDir := filepath.Join(filepath.Dir(thisFile), "docs", "fixtures")
	raw, err := os.ReadFile(filepath.Join(fixtureDir, "reading-syntax.md"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	icon, err := os.ReadFile(filepath.Join(fixtureDir, "Icon.png"))
	if err != nil {
		t.Fatalf("read icon: %v", err)
	}

	wsDir := t.TempDir()
	docPath := filepath.Join(wsDir, "reading-syntax.md")
	if err := os.WriteFile(docPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wsDir, "Icon.png"), icon, 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, wsDir)
	settled(app, func() { st.OpenDocument(docPath) })
	app.Advance(300 * time.Millisecond)
	app.Settle()

	idx := st.DocIndex.GetUntracked()
	if len(idx.Footnotes) != 2 {
		t.Fatalf("footnotes = %d, want 2: %+v", len(idx.Footnotes), idx.Footnotes)
	}
	if idx.Footnotes[0].Number != 1 || idx.Footnotes[0].Source == "" {
		t.Errorf("footnote[0] = %+v", idx.Footnotes[0])
	}

	var frontmatter, mathBlock, diagram, quote bool
	for _, b := range idx.Blocks {
		if b.Kind == markdown.KindFrontmatter {
			frontmatter = true
		}
		if b.Kind == markdown.KindCode && strings.Contains(b.Source, "```mermaid") {
			diagram = true
		}
		if strings.Contains(b.Source, "$$") {
			mathBlock = true
		}
		if b.Kind == markdown.KindQuote {
			quote = true
		}
	}
	if !frontmatter {
		t.Error("frontmatter block missing")
	}
	if !mathBlock {
		t.Error("math block missing")
	}
	if !diagram {
		t.Error("mermaid block missing")
	}
	if !quote {
		t.Error("quote block missing")
	}

	app.Find("id:doc-preview")
	app.Screenshot("06-reading-syntax-light")

	for _, anchor := range []string{"数学公式", "Mermaid 图表", "链接与图片"} {
		name := markdown.Slug(anchor)
		settled(app, func() { st.HandleLink("#" + name) })
		app.Advance(300 * time.Millisecond)
		app.Settle()
		app.Screenshot("06-" + name + "-light")
	}

	settled(app, func() { st.HandleLink("#锚点-a短章节") })
	app.Settle()
	if st.CursorLine.GetUntracked() == 0 {
		t.Error("anchor jump did not move the caret")
	}

	settled(app, func() { st.HandleLink("#fn-1") })
	app.Advance(150 * time.Millisecond)
	app.Settle()
	if got := st.TopBlock.GetUntracked(); got < len(idx.Blocks)*2/3 {
		t.Errorf("footnote jump TopBlock = %d, want near the end (%d blocks)", got, len(idx.Blocks))
	}

	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) { s.Theme = session.ThemeDark })
	})
	app.Advance(200 * time.Millisecond)
	app.Settle()
	app.Screenshot("06-reading-syntax-dark")
}

func TestReadingExtrasImageViewerAndHistory(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	fixtureDir := filepath.Join(filepath.Dir(thisFile), "docs", "fixtures")
	raw, err := os.ReadFile(filepath.Join(fixtureDir, "reading-syntax.md"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	icon, err := os.ReadFile(filepath.Join(fixtureDir, "Icon.png"))
	if err != nil {
		t.Fatalf("read icon: %v", err)
	}

	wsDir := t.TempDir()
	docPath := filepath.Join(wsDir, "reading-syntax.md")
	iconPath := filepath.Join(wsDir, "Icon.png")
	missingPath := filepath.Join(wsDir, "missing-image.md")
	if err := os.WriteFile(docPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(iconPath, icon, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(missingPath, []byte("# Missing\n\n![](missing.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, wsDir)
	settled(app, func() { st.OpenDocument(docPath) })
	app.Advance(300 * time.Millisecond)
	app.Settle()

	// The lightbox opens over the page and Escape dismisses it.
	settled(app, func() { st.OpenImage(iconPath, "AimiMD") })
	app.Advance(50 * time.Millisecond)
	app.Settle()
	app.Find("id:image-viewer")
	app.Find("id:image-viewer-image")
	if got := app.Find("id:image-viewer-caption-text").Text; !strings.Contains(got, "100%") {
		t.Errorf("lightbox caption = %q, want a fitted 100%%", got)
	}
	app.Screenshot("07-image-viewer")
	app.Key("escape")
	app.Settle()
	if st.ImageViewer.GetUntracked().Open {
		t.Fatal("Escape left the lightbox open")
	}
	app.WaitForGone("id:image-viewer", time.Second)

	// Scrolling back and forth over the inline formulas keeps the preview's
	// re-created formula canvases in step with NSGo's commit checks.
	for _, anchor := range []string{"数学公式", "Mermaid 图表", "数学公式", "链接与图片"} {
		settled(app, func() { st.HandleLink("#" + markdown.Slug(anchor)) })
		app.Advance(150 * time.Millisecond)
		app.Settle()
	}

	// A heading link records the reading place, and Alt+Left returns to it.
	st.ClearNavHistory()
	settled(app, func() { st.TopBlock.Set(0) })
	app.Settle()
	before := st.TopBlock.GetUntracked()
	settled(app, func() { st.HandleLink("#" + markdown.Slug("数学公式")) })
	app.Advance(300 * time.Millisecond)
	app.Settle()
	if st.TopBlock.GetUntracked() == before {
		t.Fatal("heading link did not move the reading place")
	}
	app.Key("alt+left")
	app.Settle()
	if got := st.TopBlock.GetUntracked(); got != before {
		t.Errorf("Alt+Left returned to block %d, want %d", got, before)
	}

	// A picture that cannot load shows a placeholder instead of blank space.
	settled(app, func() { st.OpenDocumentFromUser(missingPath) })
	app.Advance(300 * time.Millisecond)
	app.Settle()
	app.Find("id:preview-image-failed")
	app.Screenshot("08-image-failed")
}

func TestVisualSnapshots(t *testing.T) {
	wsDir := t.TempDir()
	guidesDir := filepath.Join(wsDir, "guides")
	notesDir := filepath.Join(wsDir, "notes")
	_ = os.MkdirAll(guidesDir, 0o755)
	_ = os.MkdirAll(notesDir, 0o755)

	readmePath := filepath.Join(wsDir, "README.md")
	readme := strings.Join([]string{
		"# AimiMD 使用指南",
		"",
		"AimiMD 是一款面向本地 Markdown 文件的原生桌面阅读与写作工具，采用 Quiet.md 风格的黑白灰克制视觉语言，无标签页干扰。",
		"",
		"## 核心特性",
		"",
		"- [x] 文件夹即文库，支持卡片网格与树形导航",
		"- [x] 阅读、分栏、仅编辑三种视图模式随时切换",
		"- [x] 自动保存与外部修改冲突保护，保留原文件编码和行尾",
		"",
		"## 语法与代码高亮",
		"",
		"> 静下来读和写。正文居中，大纲放在左侧，所有低频操作收进右上角菜单。",
		"",
		"```go",
		"package main",
		"",
		"import \"fmt\"",
		"",
		"func main() {",
		"\tfmt.Println(\"Hello, AimiMD!\")",
		"}",
		"```",
		"",
		"| 快捷键 | 作用 |",
		"| --- | --- |",
		"| Ctrl+S | 手动保存 |",
		"| Ctrl+\\\\ | 切换阅读/分栏/编辑 |",
		"| Alt+← | 返回上一级 |",
		"",
		"访问 [NSGo 官网](https://nsgo.dev/zh/) 了解更多原生渲染能力。",
	}, "\n") + "\n"
	_ = os.WriteFile(readmePath, []byte(readme), 0o644)
	_ = os.WriteFile(filepath.Join(wsDir, "设计笔记.md"), []byte("# 设计笔记\n\n界面保持黑白灰基调，控件选中态用近黑，链接保持克制蓝。\n"), 0o644)
	_ = os.WriteFile(filepath.Join(wsDir, "待办清单.md"), []byte("# 本周待办\n\n- [x] 完成首轮架构设计\n- [ ] 真机打磨细节\n"), 0o644)
	_ = os.WriteFile(filepath.Join(guidesDir, "快速上手.md"), []byte("# 快速上手\n\n打开本地文件夹即可开始浏览与编辑。\n"), 0o644)
	_ = os.WriteFile(filepath.Join(guidesDir, "快捷键手册.md"), []byte("# 快捷键手册\n\n常用快捷键一览。\n"), 0o644)
	_ = os.WriteFile(filepath.Join(notesDir, "读书摘录.md"), []byte("# 读书摘录\n\n好工具应当在阅读时退居幕后。\n"), 0o644)

	st, app := startDesktopApp(t, nil)

	// 1. Library card grid view (light).
	openWorkspace(t, app, st, wsDir)
	app.Advance(150 * time.Millisecond)
	app.Settle()
	app.Screenshot("01-library-light")

	// 2. Document Read mode with left outline (light).
	settled(app, func() { st.OpenDocument(readmePath) })
	app.Advance(150 * time.Millisecond)
	app.Settle()
	app.Screenshot("02-document-read-light")

	// 3. Document Split mode with Find bar and Status bar (light).
	settled(app, func() {
		st.SetViewMode(session.ViewSplit)
		st.OpenFind(false)
		st.FindQuery.Set("AimiMD")
	})
	app.Advance(150 * time.Millisecond)
	app.Settle()
	app.Screenshot("03-document-split-light")

	// 4. Full-screen Settings page (light) + appearance sliders + reading dropdown expanded.
	settled(app, func() {
		st.CloseFind()
		st.OpenSettings()
	})
	app.Advance(150 * time.Millisecond)
	app.Settle()
	app.Screenshot("04-settings-light")

	app.Press("id:settings-nav-appearance")
	app.Advance(150 * time.Millisecond)
	app.Settle()
	app.Screenshot("04c-settings-appearance-light")

	app.Press("id:settings-nav-reading")
	app.Press("id:set-reading-width")
	time.Sleep(240 * time.Millisecond)
	app.Advance(240 * time.Millisecond)
	app.Settle()
	app.Hover("id:set-reading-width-2")
	time.Sleep(180 * time.Millisecond)
	app.Advance(180 * time.Millisecond)
	app.Settle()
	app.Screenshot("04b-settings-reading-dropdown-light")
	app.HoverOut()
	app.Key("escape")
	app.Settle()

	// 5. Dark mode Read view.
	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) {
			s.Theme = session.ThemeDark
			s.ViewMode = session.ViewRead
		})
		st.CloseSettings()
	})
	app.Advance(150 * time.Millisecond)
	app.Settle()
	app.Screenshot("05-document-read-dark")
}

func TestMultipleProjectTreesAndRemove(t *testing.T) {
	base := t.TempDir()
	rootA := filepath.Join(base, "alpha")
	rootB := filepath.Join(base, "beta")
	for _, dir := range []string{rootA, rootB} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(rootA, "aa.md"), []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rootB, "bb.md"), []byte("# B\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, rootA)
	settled(app, func() { st.AddWorkspaceRoot(rootB) })
	settled(app, func() {
		st.ToggleDir(rootA)
		st.ToggleDir(rootB)
	})

	// Both dropped folders become top-level project trees.
	app.Find("id:sidebar-tree-wrap >> text:alpha")
	app.Find("id:sidebar-tree-wrap >> text:beta")
	app.Find("id:sidebar-tree-wrap >> text:aa")
	app.Find("id:sidebar-tree-wrap >> text:bb")
	if got := len(st.ProjectTrees.Get()); got != 2 {
		t.Fatalf("project trees = %d, want 2", got)
	}

	settled(app, func() { st.RemoveWorkspaceRoot(rootB) })
	if got := len(st.ProjectTrees.Get()); got != 1 {
		t.Fatalf("project trees after remove = %d, want 1", got)
	}
	if app.Exists("id:sidebar-tree-wrap >> text:beta") {
		t.Errorf("removed project tree is still visible")
	}
}

func TestLoadingPageShowsPath(t *testing.T) {
	st, app := startDesktopApp(t, nil)
	settled(app, func() {
		st.LoadingPath.Set(`C:\notes`)
		st.Page.Set(appui.PageLoading)
	})

	app.Find("id:workspace-loading")
	if got := app.Find("id:workspace-loading-path").Text; got != `C:\notes` {
		t.Fatalf("loading path = %q, want the picked folder", got)
	}
}

func TestOpenWorkspaceFailureRestoresPage(t *testing.T) {
	st, app := startDesktopApp(t, nil)
	notDir := filepath.Join(t.TempDir(), "not-a-folder.md")
	if err := os.WriteFile(notDir, []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	settled(app, func() { st.OpenWorkspace(notDir) })
	waitPage(t, app, st, appui.PageWelcome)
	app.Find("id:welcome-view")
}

func TestCloseBlockedWhenSaveFails(t *testing.T) {
	st, app := startDesktopApp(t, nil)
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := &document.Document{
		Path:       filepath.Join(blocker, "note.md"),
		Text:       "# note\n",
		Encoding:   document.EncodingUTF8,
		LineEnding: document.LineEndingLF,
		Dirty:      true,
	}
	settled(app, func() {
		st.Doc.Set(doc)
		st.DocDirty.Set(true)
	})

	var blocked, stillDirty bool
	settled(app, func() {
		blocked = closeBlocked(st)
		stillDirty = st.DocDirty.GetUntracked()
	})
	if !blocked {
		t.Fatal("a failed save must block closing the window")
	}
	if !stillDirty {
		t.Fatal("a failed save must leave the document dirty")
	}
}

func TestDeleteDirtyDocumentKeepsFileWhenSaveFails(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("a read-only file blocks rename on Windows only")
	}
	target := filepath.Join(t.TempDir(), "dirty.md")
	if err := os.WriteFile(target, []byte("# old\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	st, app := startDesktopApp(t, nil)
	settled(app, func() { st.OpenDocument(target) })
	settled(app, func() {
		st.UpdateSettings(func(s *session.Settings) { s.AutoSave = false })
		st.OnEditorChange("# new\n")
	})
	if !st.DocDirty.GetUntracked() {
		t.Fatal("test document is not dirty")
	}

	// A read-only file makes writeFileAtomic's rename fail.
	if err := os.Chmod(target, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(target, 0o644) })

	settled(app, func() {
		st.DeleteTarget.Set(target)
		st.ConfirmDeleteTarget()
	})

	if _, err := os.Stat(target); err != nil {
		t.Fatalf("file was deleted even though saving it failed: %v", err)
	}
	if st.Doc.GetUntracked() == nil {
		t.Fatal("document was closed even though saving it failed")
	}
}

func TestQuickPanelFilesCommandsAndSearch(t *testing.T) {
	dir := t.TempDir()
	needlePath := filepath.Join(dir, "alpha.md")
	_ = os.WriteFile(needlePath, []byte("# Alpha\n\nthe needle lives here\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "beta.md"), []byte("# Beta\n\nnothing\n"), 0o644)

	st, app := startDesktopApp(t, nil)
	openWorkspace(t, app, st, dir)

	app.Key("mod+p")
	app.Advance(200 * time.Millisecond)
	app.Settle()
	if !st.QuickOpen.GetUntracked() {
		t.Fatal("quick files panel did not open from mod+p")
	}
	app.Find("id:quick-panel")
	app.Find("id:quick-command")
	app.Press("id:quick-panel >> text:alpha")
	app.Settle()
	if doc := st.Doc.GetUntracked(); doc == nil || doc.Path != needlePath {
		t.Fatalf("opened doc = %v, want %s", doc, needlePath)
	}

	app.Key("mod+k")
	app.Advance(100 * time.Millisecond)
	app.Settle()
	if !st.QuickOpen.GetUntracked() {
		t.Fatal("command palette did not open from mod+k")
	}
	app.Find("id:quick-panel")
	settled(app, func() { st.CloseQuick() })

	app.Key("mod+shift+f")
	app.Advance(100 * time.Millisecond)
	app.Settle()
	app.Find("id:quick-panel")
	app.Type("id:quick-panel >> role:textbox", "needle")
	deadline := time.Now().Add(3 * time.Second)
	for len(st.QuickHits.GetUntracked()) == 0 && time.Now().Before(deadline) {
		app.Advance(50 * time.Millisecond)
		app.Settle()
		time.Sleep(5 * time.Millisecond)
	}
	hits := st.QuickHits.GetUntracked()
	if len(hits) == 0 {
		t.Fatal("content search returned no hits")
	}
	if hits[0].Path != needlePath || hits[0].Line != 3 {
		t.Fatalf("hit = %+v, want %s:3", hits[0], needlePath)
	}
	app.Press("text:the needle lives here")
	app.Settle()
	if got := st.CursorLine.GetUntracked(); got != 2 {
		t.Fatalf("cursor line = %d, want 2", got)
	}
}
