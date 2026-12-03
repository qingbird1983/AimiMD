package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/updater"

	"aimimd/internal/session"
	"aimimd/internal/translate"
	"aimimd/locales"
)

// SettingsPage renders AimiMD's settings screen using the exact same two-pane
// layout language as the main window: a full-height Chrome/Acrylic left category
// sidebar separated by a 1px divider from an edge-to-edge detail pane on the
// right whose title and grouped cards stay horizontally centered at any width.
func SettingsPage(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	// Shared rounded-rect segmented control styling matching Select & Input radii (8pt outer, 6pt inner).
	segmentedOuter := core.Style{CornerRadius: 8}
	segmentedInner := core.Style{CornerRadius: 6}

	buildCategories := func(cx *core.Scope) []nsui.SettingsCategory {
		tr := locales.For(cx)
		return []nsui.SettingsCategory{
			{
				ID:    "general",
				Title: tr.SettingsGeneral(),
				Icon:  lucide.SlidersHorizontal,
				Groups: []nsui.SettingsGroup{
					{
						ID:    "general-main",
						Title: tr.SettingsGeneral(),
						Items: []nsui.SettingsItem{
							{
								ID:          "language",
								Title:       tr.SetLanguage(),
								Description: tr.SetLanguageDesc(),
								Control: selectField[string]{
									TestID: "set-language",
									Label:  tr.SetLanguage(),
									Value:  func() string { return st.Settings.Get().Language },
									OnChange: func(v string) {
										st.UpdateSettings(func(s *session.Settings) { s.Language = v })
									},
									Options: []nsui.Option[string]{
										{Value: "zh-Hans", Label: tr.LangZhHans()},
										{Value: "en", Label: tr.LangEn()},
									},
									Width: 160,
								},
							},
							{
								ID:          "default-view",
								Title:       tr.SetDefaultView(),
								Description: tr.SetDefaultViewDesc(),
								Control: nsui.Tabs[session.ViewMode]{
									TestID:         "set-default-view",
									Value:          func() session.ViewMode { return st.Settings.Get().ViewMode },
									OnChange:       func(v session.ViewMode) { st.SetViewMode(v) },
									Style:          segmentedOuter,
									TabStyle:       segmentedInner,
									IndicatorStyle: segmentedInner,
									Options: []nsui.Option[session.ViewMode]{
										{Value: session.ViewRead, Label: tr.ViewRead()},
										{Value: session.ViewSplit, Label: tr.ViewSplit()},
										{Value: session.ViewEdit, Label: tr.ViewEdit()},
									},
								},
							},
							{
								ID:          "auto-save",
								Title:       tr.SetAutoSave(),
								Description: tr.SetAutoSaveDesc(),
								Control: nsui.Switch{
									TestID:  "set-autosave",
									Checked: func() bool { return st.Settings.Get().AutoSave },
									OnChange: func(on bool) {
										st.UpdateSettings(func(s *session.Settings) { s.AutoSave = on })
									},
								},
							},
						},
					},
				},
			},
			{
				ID:    "appearance",
				Title: tr.SettingsAppearance(),
				Icon:  lucide.Palette,
				Groups: []nsui.SettingsGroup{
					{
						ID:    "appearance-theme",
						Title: tr.SettingsAppearance(),
						Items: []nsui.SettingsItem{
							{
								ID:          "theme-mode",
								Title:       tr.SetTheme(),
								Description: tr.SetThemeDesc(),
								Control: nsui.Tabs[session.ThemeMode]{
									TestID: "set-theme",
									Value:  func() session.ThemeMode { return st.Settings.Get().Theme },
									OnChange: func(v session.ThemeMode) {
										st.UpdateSettings(func(s *session.Settings) { s.Theme = v })
									},
									Style:          segmentedOuter,
									TabStyle:       segmentedInner,
									IndicatorStyle: segmentedInner,
									Options: []nsui.Option[session.ThemeMode]{
										{Value: session.ThemeSystem, Label: tr.ThemeSystem()},
										{Value: session.ThemeLight, Label: tr.ThemeLight()},
										{Value: session.ThemeDark, Label: tr.ThemeDark()},
									},
								},
							},
							{
								ID:          "sidebar-material",
								Title:       tr.SetSidebarMaterial(),
								Description: tr.SetSidebarMaterialDesc(),
								Control: nsui.Switch{
									TestID:  "set-material",
									Checked: func() bool { return st.Settings.Get().SidebarMaterial },
									OnChange: func(on bool) {
										st.UpdateSettings(func(s *session.Settings) { s.SidebarMaterial = on })
									},
								},
							},
							{
								ID:          "glass-transparency",
								Title:       tr.SetGlassTransparency(),
								Description: tr.SetGlassTransparencyDesc(),
								Control: core.View{
									Style: core.Style{
										Direction:  core.Row,
										AlignItems: core.AlignCenter,
										Gap:        10,
									},
									Children: []core.Node{
										nsui.Slider{
											TestID:   "set-glass-transparency",
											Label:    tr.SetGlassTransparency(),
											Min:      0,
											Max:      100,
											Disabled: func() bool { return !st.Settings.Get().SidebarMaterial },
											Value:    func() float64 { return float64(st.Settings.Get().SidebarGlassTransparency) },
											OnChange: func(v float64) {
												pct := int(math.Round(v))
												st.UpdateSettingsLive(func(s *session.Settings) { s.SidebarGlassTransparency = pct })
											},
											ValueText: func(v float64) string { return fmt.Sprintf("%d%%", int(math.Round(v))) },
											Style:     core.Style{Width: core.Pt(148)},
										},
										core.Text{
											TestID: "set-glass-transparency-val",
											ContentFunc: func() string {
												return fmt.Sprintf("%d%%", st.Settings.Get().SidebarGlassTransparency)
											},
											StyleFunc: func() core.Style {
												col := colors.Muted()
												if !st.Settings.Get().SidebarMaterial {
													col = colors.Faint()
												}
												return core.Style{
													Width:       core.Pt(38),
													TextAlign:   core.TextAlignEnd,
													FontSize:    12,
													FontVariant: core.FontTabularNums,
													Color:       col,
												}
											},
										},
									},
								},
							},
							{
								ID:          "show-outline",
								Title:       tr.SetShowOutline(),
								Description: tr.SetShowOutlineDesc(),
								Control: nsui.Switch{
									TestID:  "set-outline",
									Checked: func() bool { return st.Settings.Get().ShowOutline },
									OnChange: func(on bool) {
										st.UpdateSettings(func(s *session.Settings) { s.ShowOutline = on })
									},
								},
							},
						},
					},
				},
			},
			{
				ID:    "editor",
				Title: tr.SettingsEditor(),
				Icon:  lucide.Code,
				Groups: []nsui.SettingsGroup{
					{
						ID:    "editor-main",
						Title: tr.SettingsEditor(),
						Items: []nsui.SettingsItem{
							{
								ID:          "line-numbers",
								Title:       tr.SetLineNumbers(),
								Description: tr.SetLineNumbersDesc(),
								Control: nsui.Switch{
									TestID:  "set-line-numbers",
									Checked: func() bool { return st.Settings.Get().EditorLineNumbers },
									OnChange: func(on bool) {
										st.UpdateSettings(func(s *session.Settings) { s.EditorLineNumbers = on })
									},
								},
							},
							{
								ID:          "soft-wrap",
								Title:       tr.SetSoftWrap(),
								Description: tr.SetSoftWrapDesc(),
								Control: nsui.Switch{
									TestID:  "set-soft-wrap",
									Checked: func() bool { return st.Settings.Get().EditorSoftWrap },
									OnChange: func(on bool) {
										st.UpdateSettings(func(s *session.Settings) { s.EditorSoftWrap = on })
									},
								},
							},
							{
								ID:          "editor-font-size",
								Title:       tr.SetEditorFontSize(),
								Description: tr.SetEditorFontSizeDesc(),
								Control: selectField[int]{
									TestID: "set-editor-fontsize",
									Label:  tr.SetEditorFontSize(),
									Value:  func() int { return st.Settings.Get().EditorFontSize },
									OnChange: func(v int) {
										st.UpdateSettings(func(s *session.Settings) { s.EditorFontSize = v })
									},
									Options: []nsui.Option[int]{
										{Value: 12, Label: "12 px"},
										{Value: 13, Label: "13 px"},
										{Value: 14, Label: "14 px"},
										{Value: 15, Label: "15 px"},
										{Value: 16, Label: "16 px"},
										{Value: 18, Label: "18 px"},
									},
									Width: 140,
								},
							},
						},
					},
				},
			},
			{
				ID:    "reading",
				Title: tr.SettingsReading(),
				Icon:  lucide.BookOpen,
				Groups: []nsui.SettingsGroup{
					{
						ID:    "reading-typo",
						Title: tr.SettingsReading(),
						Items: []nsui.SettingsItem{
							{
								ID:          "reading-font-size",
								Title:       tr.SetReadingFontSize(),
								Description: tr.SetReadingFontSizeDesc(),
								Control: selectField[int]{
									TestID: "set-reading-fontsize",
									Label:  tr.SetReadingFontSize(),
									Value:  func() int { return st.Settings.Get().FontSize },
									OnChange: func(v int) {
										st.UpdateSettings(func(s *session.Settings) { s.FontSize = v })
									},
									Options: []nsui.Option[int]{
										{Value: 13, Label: tr.FontSmall()},
										{Value: 15, Label: tr.FontStandard()},
										{Value: 17, Label: tr.FontLarge()},
										{Value: 19, Label: tr.FontXLarge()},
									},
									Width: 160,
								},
							},
							{
								ID:          "reading-width",
								Title:       tr.SetReadingWidth(),
								Description: tr.SetReadingWidthDesc(),
								Control: selectField[int]{
									TestID: "set-reading-width",
									Label:  tr.SetReadingWidth(),
									Value:  func() int { return st.Settings.Get().PageWidth },
									OnChange: func(v int) {
										st.UpdateSettings(func(s *session.Settings) { s.PageWidth = v })
									},
									Options: []nsui.Option[int]{
										{Value: 640, Label: tr.PageWidthCompact()},
										{Value: 720, Label: tr.PageWidthStandard()},
										{Value: 880, Label: tr.PageWidthWide()},
										{Value: 0, Label: tr.PageWidthFull()},
									},
									Width: 160,
								},
							},
							{
								ID:          "reading-line-height",
								Title:       tr.SetLineHeight(),
								Description: tr.SetLineHeightDesc(),
								Control: selectField[float64]{
									TestID: "set-line-height",
									Label:  tr.SetLineHeight(),
									Value:  func() float64 { return st.Settings.Get().LineHeight },
									OnChange: func(v float64) {
										st.UpdateSettings(func(s *session.Settings) { s.LineHeight = v })
									},
									Options: []nsui.Option[float64]{
										{Value: 1.6, Label: tr.LineHeightCompact()},
										{Value: 1.85, Label: tr.LineHeightStandard()},
										{Value: 2.1, Label: tr.LineHeightRelaxed()},
									},
									Width: 160,
								},
							},
						},
					},
				},
			},
			{
				ID:    "workspace",
				Title: tr.SettingsWorkspace(),
				Icon:  lucide.Folder,
				Groups: []nsui.SettingsGroup{
					{
						ID:    "workspace-current",
						Title: tr.SettingsWorkspace(),
						Items: []nsui.SettingsItem{
							{
								ID:    "current-workspace",
								Title: tr.SetCurrentWorkspace(),
								Description: func() string {
									if ws := st.Workspace.Get(); ws != nil {
										return ws.Root
									}
									return tr.SetCurrentWorkspaceNone()
								}(),
								Control: nsui.Button{
									Text:    tr.SetChangeWorkspace(),
									Variant: nsui.ButtonSecondary,
									OnPress: st.PickWorkspaceDialog,
								},
							},
							{
								ID:    "clear-recents",
								Title: tr.SetRecentWorkspacesTitle(),
								Control: nsui.Button{
									Text:    tr.SetClearRecents(),
									Variant: nsui.ButtonOutline,
									OnPress: func() {
										sess := st.Session.GetUntracked()
										sess.RecentWorkspaces = nil
										st.Session.Set(sess)
										st.PersistSession()
									},
								},
							},
							{
								ID:    "clear-recent-docs",
								Title: tr.MenuRecentDocs(),
								Control: nsui.Button{
									Text:    tr.ClearRecentDocs(),
									Variant: nsui.ButtonOutline,
									OnPress: func() {
										sess := st.Session.GetUntracked()
										sess.ClearOpened()
										st.Session.Set(sess)
										st.PersistSession()
										st.QuickVersion.Update(func(n int) int { return n + 1 })
									},
								},
							},
						},
					},
				},
			},
			{
				ID:    "translation",
				Title: tr.Translate(),
				Icon:  lucide.Languages,
				Groups: []nsui.SettingsGroup{
					{
						ID:    "translation-endpoint",
						Title: tr.Translate(),
						Items: func() []nsui.SettingsItem {
							items := []nsui.SettingsItem{
								{
									ID:          "translate-engine",
									Title:       tr.TranslateEngine(),
									Description: tr.TranslateEngineDesc(),
									Control: nsui.Tabs[string]{
										TestID:         "set-translate-engine",
										Value:          func() string { return st.translateEngine() },
										OnChange:       func(v string) { st.setTranslateField(func(s *session.Settings) { s.TranslateEngine = v }) },
										Style:          segmentedOuter,
										TabStyle:       segmentedInner,
										IndicatorStyle: segmentedInner,
										Options: []nsui.Option[string]{
											{Value: translate.EngineFree, Label: tr.TranslateEngineFree()},
											{Value: translate.EngineLLM, Label: tr.TranslateEngineLLM()},
										},
									},
								},
							}
							if st.translateEngine() == translate.EngineFree {
								items = append(items, nsui.SettingsItem{
									ID:          "translate-free-provider",
									Title:       tr.TranslateFreeProvider(),
									Description: tr.TranslateFreeProviderDesc(),
									Control: selectField[string]{
										TestID: "set-translate-free-provider",
										Label:  tr.TranslateFreeProvider(),
										Value:  func() string { return string(st.freeProvider()) },
										OnChange: func(v string) {
											st.setTranslateField(func(s *session.Settings) { s.TranslateFreeProvider = v })
										},
										Options: []nsui.Option[string]{
											{Value: "google", Label: tr.TranslateProviderGoogle()},
											{Value: "microsoft", Label: tr.TranslateProviderMicrosoft()},
											{Value: "yandex", Label: tr.TranslateProviderYandex()},
											{Value: "iciba", Label: tr.TranslateProviderICiba()},
										},
										Width: 180,
									},
								})
							}
							if st.translateEngine() == translate.EngineLLM {
								items = append(items,
									nsui.SettingsItem{
										ID:          "translate-base-url",
										Title:       tr.TranslateBaseURL(),
										Description: tr.TranslateBaseURLDesc(),
										Control: base.Input{
											TestID:      "set-translate-base-url",
											Value:       func() string { return st.Settings.Get().TranslateBaseURL },
											OnChange:    func(v string) { st.setTranslateField(func(s *session.Settings) { s.TranslateBaseURL = v }) },
											Placeholder: tr.TranslateBaseURLPlaceholder(),
											Label:       tr.TranslateBaseURL(),
											Style:       core.Style{Width: core.Pt(280), FontSize: 13},
											StyleFunc: func() core.Style {
												return core.Style{Color: colors.Text(), PlaceholderColor: colors.Faint(), SelectionColor: colors.Info()}
											},
										},
									},
									nsui.SettingsItem{
										ID:          "translate-model",
										Title:       tr.TranslateModel(),
										Description: tr.TranslateModelDesc(),
										Control: base.Input{
											TestID:      "set-translate-model",
											Value:       func() string { return st.Settings.Get().TranslateModel },
											OnChange:    func(v string) { st.setTranslateField(func(s *session.Settings) { s.TranslateModel = v }) },
											Placeholder: tr.TranslateModelPlaceholder(),
											Label:       tr.TranslateModel(),
											Style:       core.Style{Width: core.Pt(280), FontSize: 13},
											StyleFunc: func() core.Style {
												return core.Style{Color: colors.Text(), PlaceholderColor: colors.Faint(), SelectionColor: colors.Info()}
											},
										},
									},
									nsui.SettingsItem{
										ID:          "translate-api-key",
										Title:       tr.TranslateAPIKey(),
										Description: tr.TranslateAPIKeyDesc(),
										Control: base.Input{
											TestID:      "set-translate-api-key",
											Value:       func() string { return st.Settings.Get().TranslateAPIKey },
											OnChange:    func(v string) { st.setTranslateField(func(s *session.Settings) { s.TranslateAPIKey = v }) },
											Placeholder: tr.TranslateAPIKeyPlaceholder(),
											Label:       tr.TranslateAPIKey(),
											Masked:      true,
											Style:       core.Style{Width: core.Pt(280), FontSize: 13},
											StyleFunc: func() core.Style {
												return core.Style{Color: colors.Text(), PlaceholderColor: colors.Faint(), SelectionColor: colors.Info()}
											},
										},
									},
								)
							}
							items = append(items, nsui.SettingsItem{
								ID:    "translate-test",
								Title: tr.TranslateTest(),
								Control: nsui.Button{
									Text:    tr.TranslateTest(),
									Variant: nsui.ButtonSecondary,
									OnPress: st.TestTranslateConnection,
								},
							})
							return items
						}(),
					},
					{
						ID:    "translation-cache",
						Title: tr.TranslateClearCache(),
						Items: []nsui.SettingsItem{
							{
								ID:          "translate-clear-cache",
								Title:       tr.TranslateClearCache(),
								Description: tr.TranslateClearCacheDesc(),
								Control: nsui.Button{
									Text:    tr.TranslateClearCache(),
									Variant: nsui.ButtonOutline,
									OnPress: st.ClearTranslationCache,
								},
							},
						},
					},
				},
			},
			{
				ID:    "about",
				Title: tr.SettingsAbout(),
				Icon:  lucide.Info,
				Groups: []nsui.SettingsGroup{
					{
						ID:    "about-info",
						Title: tr.AppName(),
						Items: []nsui.SettingsItem{
							{
								ID:          "version",
								Title:       tr.AboutVersion(),
								Description: tr.AboutLicenseNote(),
								Control: core.Text{
									Content: func() string {
										if v := core.App().Version; v != "" {
											return v
										}
										return "0.1.0"
									}(),
									StyleFunc: func() core.Style {
										return core.Style{FontSize: 13, FontVariant: core.FontTabularNums, Color: colors.Muted()}
									},
								},
							},
							{
								ID:          "check-updates",
								Title:       tr.CheckForUpdates(),
								Description: tr.CheckForUpdatesDesc(),
								Control: nsui.Button{
									Text:    tr.CheckForUpdates(),
									Variant: nsui.ButtonSecondary,
									OnPress: func() { updater.Check(cx) },
								},
							},
							{
								ID:          "tech",
								Title:       tr.AboutTech(),
								Description: tr.AboutTechValue(),
							},
						},
					},
				},
			},
		}
	}

	return core.View{
		TestID: "settings-view",
		Style: core.Style{
			Direction:  core.Row,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				// Re-evaluate category labels whenever active language changes.
				_ = i18n.Language(cx)
				tr := locales.For(cx)
				categories := buildCategories(cx)

				selectedIndex := func() int {
					id := st.SettingsTab.Get()
					for i, c := range categories {
						if c.ID == id {
							return i
						}
					}
					if len(categories) == 0 {
						return -1
					}
					return 0
				}

				// Left category sidebar (aligned with main sidebar chromeInset = 12).
				navButtons := make([]core.Node, 0, len(categories))
				for _, cat := range categories {
					c := cat
					isActive := func() bool {
						if strings.TrimSpace(st.SettingsQuery.Get()) != "" {
							return false
						}
						idx := selectedIndex()
						return idx >= 0 && categories[idx].ID == c.ID
					}
					navButtons = append(navButtons, base.Button{
						TestID: "settings-nav-" + c.ID,
						Label:  c.Title,
						OnPress: func(core.PressEvent) {
							st.SettingsTab.Set(c.ID)
							st.SettingsQuery.Set("")
						},
						StyleFunc: func() core.Style {
							bg := core.Color(0)
							if isActive() {
								bg = colors.Hover()
							}
							return core.Style{
								Group:        "settings-nav-row",
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Width:        core.Pct(100),
								Height:       core.Pt(treeRowHeight),
								Padding:      core.Symmetric(0, 8),
								Gap:          8,
								CornerRadius: 8,
								Background:   bg,
								Hover:        &core.Style{Background: colors.Hover()},
								Active:       &core.Style{Background: colors.Pressed()},
								FocusVisible: focusRing(cx),
								Transition:   hoverTransition,
							}
						},
						Children: []core.Node{
							core.Icon{
								SVG: c.Icon(),
								StyleFunc: func() core.Style {
									col := colors.Faint()
									if isActive() {
										col = colors.Text()
									}
									return core.Style{
										Width:      core.Pt(iconStandard),
										Height:     core.Pt(iconStandard),
										Color:      col,
										FlexShrink: core.Shrink(0),
										GroupStyle: &core.GroupStyle{
											Hover: &core.Style{Color: colors.Text()},
										},
									}
								},
							},
							core.Text{
								Content:  c.Title,
								MaxLines: 1,
								StyleFunc: func() core.Style {
									col := colors.Muted()
									weight := core.FontWeightNormal
									if isActive() {
										col = colors.Text()
										weight = core.FontWeightMedium
									}
									return core.Style{
										FontSize:   13,
										FontWeight: weight,
										Color:      col,
										FlexGrow:   1,
										FlexShrink: core.Shrink(1),
										GroupStyle: &core.GroupStyle{
											Hover: &core.Style{Color: colors.Text()},
										},
									}
								},
							},
						},
					})
				}

				leftPane := core.View{
					TestID: "settings-sidebar",
					Style: core.Style{
						Width:      core.Pt(sidebarDefaultWidth),
						Height:     core.Pct(100),
						MinHeight:  core.Pt(0),
						FlexShrink: core.Shrink(0),
						Overflow:   core.Hidden,
					},
					Children: []core.Node{
						sidebarGlassBackdrop(cx, st),
						// Top draggable row holding the back button aligned with sidebar chromeInset.
						core.View{
							Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
							StyleFunc: func() core.Style {
								safe := core.Insets(cx)
								lead := desktop.TitleBar(cx).Left + safe.Left
								return core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									Height:     core.Pt(nsui.ShellHeaderHeight(cx) + safe.Top),
									Padding: core.Edges{
										Top:   safe.Top,
										Left:  chromeInset + lead,
										Right: chromeInset,
									},
									FlexShrink: core.Shrink(0),
								}
							},
							Children: []core.Node{
								base.Button{
									TestID:    "settings-back-btn",
									LabelFunc: func() string { return locales.BackToLibrary(cx) },
									Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
									OnPress:   func(core.PressEvent) { st.CloseSettings() },
									StyleFunc: func() core.Style {
										return core.Style{
											Group:        "settings-back",
											Direction:    core.Row,
											AlignItems:   core.AlignCenter,
											Height:       core.Pt(treeRowHeight),
											Padding:      core.Symmetric(0, 8),
											Gap:          8,
											CornerRadius: 8,
											Hover:        &core.Style{Background: colors.Hover()},
											Active:       &core.Style{Background: colors.Pressed()},
											FocusVisible: focusRing(cx),
											Transition:   hoverTransition,
										}
									},
									Children: []core.Node{
										core.Icon{
											SVG: lucide.ArrowLeft(),
											StyleFunc: func() core.Style {
												return core.Style{
													Width:      core.Pt(iconStandard),
													Height:     core.Pt(iconStandard),
													Color:      colors.Muted(),
													FlexShrink: core.Shrink(0),
													GroupStyle: &core.GroupStyle{
														Hover: &core.Style{Color: colors.Text()},
													},
												}
											},
										},
										core.Text{
											ContentFunc: func() string { return locales.BackToLibrary(cx) },
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:   13,
													FontWeight: core.FontWeightMedium,
													Color:      colors.Text(),
												}
											},
										},
									},
								},
							},
						},
						// Search box aligned to chromeInset.
						core.View{
							Style: core.Style{
								Padding:    core.Edges{Left: chromeInset, Right: chromeInset, Top: 4, Bottom: 12},
								FlexShrink: core.Shrink(0),
							},
							Children: []core.Node{
								core.View{
									StyleFunc: func() core.Style {
										return core.Style{
											Direction:    core.Row,
											AlignItems:   core.AlignCenter,
											Gap:          8,
											Height:       core.Pt(treeRowHeight),
											Padding:      core.Symmetric(0, 8),
											CornerRadius: 8,
											BorderCurve:  core.BorderCurveContinuous,
											BorderWidth:  1,
											BorderColor:  colors.FieldBorder(),
											Background:   colors.Field(),
										}
									},
									Children: []core.Node{
										core.Icon{
											SVG: lucide.Search(),
											StyleFunc: func() core.Style {
												return core.Style{Width: core.Pt(iconStandard), Height: core.Pt(iconStandard), Color: colors.Faint(), FlexShrink: core.Shrink(0)}
											},
										},
										base.Input{
											TestID:      "settings-search",
											Value:       st.SettingsQuery.Get,
											OnChange:    st.SettingsQuery.Set,
											Placeholder: tr.SearchSettings(),
											Label:       tr.SearchSettings(),
											Style: core.Style{
												FlexGrow:   1,
												FlexShrink: core.Shrink(1),
												MinWidth:   core.Pt(0),
												FontSize:   13,
											},
											StyleFunc: func() core.Style {
												return core.Style{
													Color:            colors.Text(),
													PlaceholderColor: colors.Faint(),
													SelectionColor:   colors.Info(),
												}
											},
										},
									},
								},
							},
						},
						// Scrollable category navigation list.
						core.Scroll{
							Style: core.Style{
								FlexGrow:   1,
								FlexShrink: core.Shrink(1),
								MinHeight:  core.Pt(0),
							},
							Children: []core.Node{
								core.View{
									Style: core.Style{
										Padding: core.Edges{Left: chromeInset, Right: chromeInset, Bottom: 12},
										Gap:     2,
									},
									Children: navButtons,
								},
							},
						},
					},
				}

				// 1px divider separating the left category column and the right settings pane.
				divider := core.View{
					Style: core.Style{
						Width:      core.Pt(1),
						Height:     core.Pct(100),
						FlexShrink: core.Shrink(0),
					},
					StyleFunc: func() core.Style {
						return core.Style{Background: colors.Border()}
					},
				}

				// Right detailed settings pane top draggable band (48pt caption area).
				detailHeader := core.View{
					TestID:  "settings-drag-header",
					Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
					StyleFunc: func() core.Style {
						safe := core.Insets(cx)
						return core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyEnd,
							Height:         core.Pt(nsui.ShellHeaderHeight(cx) + safe.Top),
							Padding: core.Edges{
								Top:   safe.Top,
								Right: titleBarRightReserve(cx) + safe.Right,
							},
							FlexShrink: core.Shrink(0),
						}
					},
					Children: []core.Node{
						windowControls(cx),
					},
				}

				buildItemRow := func(cat nsui.SettingsCategory, item nsui.SettingsItem, showTopBorder bool) core.Node {
					var textCol []core.Node
					if item.Title != "" {
						textCol = append(textCol, core.Text{
							Content: item.Title,
							StyleFunc: func() core.Style {
								return core.Style{
									FontSize:   14,
									FontWeight: core.FontWeightMedium,
									Color:      colors.Text(),
								}
							},
						})
					}
					if item.Description != "" {
						textCol = append(textCol, core.Text{
							Content: item.Description,
							StyleFunc: func() core.Style {
								return core.Style{
									FontSize:   12,
									LineHeight: 18,
									Color:      colors.Muted(),
								}
							},
						})
					}

					rowChildren := []core.Node{
						core.View{
							Style: core.Style{
								FlexGrow:   1,
								FlexShrink: core.Shrink(1),
								MinWidth:   core.Pt(0),
								Gap:        4,
							},
							Children: textCol,
						},
					}
					if item.Control != nil {
						rowChildren = append(rowChildren, core.View{
							Style:    core.Style{FlexShrink: core.Shrink(0)},
							Children: []core.Node{item.Control},
						})
					}

					return core.View{
						TestID: "settings-" + cat.ID + "-" + item.ID,
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        16,
							Padding:    core.Symmetric(16, 20),
						},
						StyleFunc: func() core.Style {
							if !showTopBorder {
								return core.Style{}
							}
							return core.Style{
								Borders:     core.Edges{Top: 1},
								BorderColor: colors.Line(),
							}
						},
						Children: rowChildren,
					}
				}

				wrapCard := func(rows []core.Node) core.Node {
					return core.View{
						StyleFunc: func() core.Style {
							return core.Style{
								Width:        core.Pct(100),
								Background:   colors.Surface(),
								BorderWidth:  1,
								BorderColor:  colors.Border(),
								CornerRadius: 12,
								BorderCurve:  core.BorderCurveContinuous,
								Overflow:     core.Hidden,
							}
						},
						Children: rows,
					}
				}

				detailBody := core.Scroll{
					Style: core.Style{
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinHeight:  core.Pt(0),
					},
					Children: []core.Node{
						core.Dynamic(func(cx *core.Scope) core.Node {
							q := strings.TrimSpace(st.SettingsQuery.Get())
							searching := q != ""
							sel := selectedIndex()
							results := nsui.SearchSettings(categories, q)

							type catSection struct {
								title string
								rows  []core.Node
							}
							var sections []catSection
							for _, r := range results {
								if !searching && r.Category != sel {
									continue
								}
								cat := categories[r.Category]
								item := cat.Groups[r.Group].Items[r.Item]
								if len(sections) == 0 || sections[len(sections)-1].title != cat.Title {
									sections = append(sections, catSection{title: cat.Title})
								}
								cur := &sections[len(sections)-1]
								cur.rows = append(cur.rows, buildItemRow(cat, item, len(cur.rows) > 0))
							}

							var nodes []core.Node
							for i, sec := range sections {
								var sectionNodes []core.Node
								if searching {
									sectionNodes = append(sectionNodes, core.Text{
										Content: sec.title,
										StyleFunc: func() core.Style {
											return core.Style{
												FontSize:   12,
												FontWeight: core.FontWeightMedium,
												Color:      colors.Muted(),
												Padding:    core.Symmetric(0, 4),
											}
										},
									})
								}
								sectionNodes = append(sectionNodes, wrapCard(sec.rows))
								marginTop := core.Points(0)
								if i > 0 {
									marginTop = 20
								}
								nodes = append(nodes, core.View{
									Style: core.Style{
										Width:  core.Pct(100),
										Gap:    8,
										Margin: core.Edges{Top: marginTop},
									},
									Children: sectionNodes,
								})
							}

							if len(nodes) == 0 {
								nodes = append(nodes, core.Text{
									Content: tr.NoMatches(),
									StyleFunc: func() core.Style {
										return core.Style{
											FontSize: 13,
											Color:    colors.Muted(),
											Padding:  core.Symmetric(12, 0),
										}
									},
								})
							}

							headingTitle := tr.SettingsTitle()
							if searching {
								headingTitle = tr.Search()
							} else if sel >= 0 {
								headingTitle = categories[sel].Title
							}

							columnChildren := make([]core.Node, 0, len(nodes)+1)
							columnChildren = append(columnChildren, core.Text{
								TestID:   "settings-detail-title",
								MaxLines: 1,
								Content:  headingTitle,
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   20,
										FontWeight: core.FontWeightSemibold,
										Color:      colors.Text(),
										Margin:     core.Edges{Bottom: 16},
									}
								},
							})
							columnChildren = append(columnChildren, nodes...)

							return core.View{
								Style: core.Style{
									Width:      core.Pct(100),
									AlignItems: core.AlignCenter,
								},
								Children: []core.Node{
									core.View{
										TestID: "settings-detail-column",
										Style: core.Style{
											Width:    core.Pct(100),
											MaxWidth: core.Pt(1080),
											Padding:  core.Edges{Left: 32, Right: 32, Top: 4, Bottom: 32},
										},
										Children: columnChildren,
									},
								},
							}
						}),
					},
				}

				rightPane := core.View{
					TestID: "settings-surface",
					Style: core.Style{
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
						MinHeight:  core.Pt(0),
						Overflow:   core.Hidden,
					},
					StyleFunc: func() core.Style {
						return core.Style{Background: colors.Background()}
					},
					Children: []core.Node{
						detailHeader,
						detailBody,
					},
				}

				return core.View{
					Style: core.Style{
						Direction:  core.Row,
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
						MinHeight:  core.Pt(0),
					},
					Children: []core.Node{
						leftPane,
						divider,
						rightPane,
					},
				}
			}),
		},
	}
}
