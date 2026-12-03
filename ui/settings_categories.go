package ui

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/nsgo/updater"

	"aimimd/internal/session"
	"aimimd/internal/translate"
	"aimimd/locales"
)

var (
	settingsSegmentedOuter = core.Style{CornerRadius: 8}
	settingsSegmentedInner = core.Style{CornerRadius: 6}
)

type settingsNavItem struct {
	ID    string
	Title string
	Icon  func() *core.SVG
}

func settingsNavItems(cx *core.Scope) []settingsNavItem {
	tr := locales.For(cx)
	return []settingsNavItem{
		{"general", tr.SettingsGeneral(), lucide.SlidersHorizontal},
		{"appearance", tr.SettingsAppearance(), lucide.Palette},
		{"editor", tr.SettingsEditor(), lucide.Code},
		{"reading", tr.SettingsReading(), lucide.BookOpen},
		{"workspace", tr.SettingsWorkspace(), lucide.Folder},
		{"translation", tr.Translate(), lucide.Languages},
		{"about", tr.SettingsAbout(), lucide.Info},
	}
}

func buildSettingsCategories(cx *core.Scope, st *AppState, engine, wsRoot string) []nsui.SettingsCategory {
	return []nsui.SettingsCategory{
		settingsGeneralCategory(cx, st),
		settingsAppearanceCategory(cx, st),
		settingsEditorCategory(cx, st),
		settingsReadingCategory(cx, st),
		settingsWorkspaceCategory(cx, st, wsRoot),
		settingsTranslationCategory(cx, st, engine),
		settingsAboutCategory(cx),
	}
}

func settingsGeneralCategory(cx *core.Scope, st *AppState) nsui.SettingsCategory {
	tr := locales.For(cx)
	return nsui.SettingsCategory{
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
							Style:          settingsSegmentedOuter,
							TabStyle:       settingsSegmentedInner,
							IndicatorStyle: settingsSegmentedInner,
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
	}
}

func settingsAppearanceCategory(cx *core.Scope, st *AppState) nsui.SettingsCategory {
	tr := locales.For(cx)
	colors := nsui.ColorsOf(cx)
	return nsui.SettingsCategory{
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
							Style:          settingsSegmentedOuter,
							TabStyle:       settingsSegmentedInner,
							IndicatorStyle: settingsSegmentedInner,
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
	}
}

func settingsEditorCategory(cx *core.Scope, st *AppState) nsui.SettingsCategory {
	tr := locales.For(cx)
	return nsui.SettingsCategory{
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
	}
}

func settingsReadingCategory(cx *core.Scope, st *AppState) nsui.SettingsCategory {
	tr := locales.For(cx)
	return nsui.SettingsCategory{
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
	}
}

func settingsWorkspaceCategory(cx *core.Scope, st *AppState, wsRoot string) nsui.SettingsCategory {
	tr := locales.For(cx)
	desc := wsRoot
	if desc == "" {
		desc = tr.SetCurrentWorkspaceNone()
	}
	return nsui.SettingsCategory{
		ID:    "workspace",
		Title: tr.SettingsWorkspace(),
		Icon:  lucide.Folder,
		Groups: []nsui.SettingsGroup{
			{
				ID:    "workspace-current",
				Title: tr.SettingsWorkspace(),
				Items: []nsui.SettingsItem{
					{
						ID:          "current-workspace",
						Title:       tr.SetCurrentWorkspace(),
						Description: desc,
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
	}
}

func settingsTranslationCategory(cx *core.Scope, st *AppState, engine string) nsui.SettingsCategory {
	tr := locales.For(cx)
	colors := nsui.ColorsOf(cx)
	inputStyle := func() core.Style {
		return core.Style{Color: colors.Text(), PlaceholderColor: colors.Faint(), SelectionColor: colors.Info()}
	}

	items := []nsui.SettingsItem{
		{
			ID:          "translate-engine",
			Title:       tr.TranslateEngine(),
			Description: tr.TranslateEngineDesc(),
			Control: nsui.Tabs[string]{
				TestID:         "set-translate-engine",
				Value:          func() string { return st.translateEngine() },
				OnChange:       func(v string) { st.setTranslateField(func(s *session.Settings) { s.TranslateEngine = v }) },
				Style:          settingsSegmentedOuter,
				TabStyle:       settingsSegmentedInner,
				IndicatorStyle: settingsSegmentedInner,
				Options: []nsui.Option[string]{
					{Value: translate.EngineFree, Label: tr.TranslateEngineFree()},
					{Value: translate.EngineLLM, Label: tr.TranslateEngineLLM()},
				},
			},
		},
	}
	if engine == translate.EngineFree {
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
	if engine == translate.EngineLLM {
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
					StyleFunc:   inputStyle,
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
					StyleFunc:   inputStyle,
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
					StyleFunc:   inputStyle,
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

	return nsui.SettingsCategory{
		ID:    "translation",
		Title: tr.Translate(),
		Icon:  lucide.Languages,
		Groups: []nsui.SettingsGroup{
			{
				ID:    "translation-endpoint",
				Title: tr.Translate(),
				Items: items,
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
	}
}

func settingsAboutCategory(cx *core.Scope) nsui.SettingsCategory {
	tr := locales.For(cx)
	colors := nsui.ColorsOf(cx)
	version := core.App().Version
	if version == "" {
		version = "0.1.0"
	}
	return nsui.SettingsCategory{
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
							Content: version,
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
	}
}
