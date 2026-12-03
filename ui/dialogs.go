package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/document"
	"aimimd/locales"
)

func promptDialog(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	return nsui.Dialog{
		TestID: "prompt-dialog",
		Open:   func() bool { return st.PromptKind.Get() != PromptNone },
		OnClose: func() {
			st.PromptKind.Set(PromptNone)
		},
		OnConfirm: st.SubmitPrompt,
		TitleFunc: func() string {
			tr := locales.For(cx)
			switch st.PromptKind.Get() {
			case PromptNewFile:
				return tr.NewFileTitle()
			case PromptNewFolder:
				return tr.NewFolderTitle()
			case PromptRename:
				return tr.RenameTitle()
			default:
				return ""
			}
		},
		DescriptionFunc: func() string {
			tr := locales.For(cx)
			switch st.PromptKind.Get() {
			case PromptNewFile:
				return tr.NewFilePrompt()
			case PromptNewFolder:
				return tr.NewFolderPrompt()
			case PromptRename:
				return tr.RenamePrompt()
			default:
				return ""
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 8},
				Children: []core.Node{
					nsui.Input{
						TestID:    "prompt-input",
						Value:     st.PromptValue.Get,
						OnChange:  st.PromptValue.Set,
						AutoFocus: true,
						OnSubmit:  func(string) { st.SubmitPrompt() },
					},
					core.Show{
						When: func() bool { return st.PromptError.Get() != "" },
						Then: func(cx *core.Scope) core.Node {
							return core.Text{
								TestID:      "prompt-error",
								ContentFunc: st.PromptError.Get,
								StyleFunc: func() core.Style {
									return core.Style{FontSize: 12, Color: colors.Danger()}
								},
							}
						},
					},
				},
			},
		},
		Footer: []core.Node{
			nsui.Button{
				TestID:   "prompt-cancel",
				TextFunc: func() string { return locales.Cancel(cx) },
				Variant:  nsui.ButtonOutline,
				OnPress:  func() { st.PromptKind.Set(PromptNone) },
			},
			nsui.Button{
				TestID:   "prompt-confirm",
				TextFunc: func() string { return locales.Confirm(cx) },
				Variant:  nsui.ButtonPrimary,
				OnPress:  st.SubmitPrompt,
			},
		},
	}
}

func deleteDialog(cx *core.Scope, st *AppState) core.Node {
	return nsui.AlertDialog{
		TestID: "delete-dialog",
		Open:   func() bool { return st.DeleteTarget.Get() != "" },
		OnClose: func() {
			st.DeleteTarget.Set("")
		},
		Title: locales.For(cx).DeleteTitle(),
		DescriptionFunc: func() string {
			target := st.DeleteTarget.Get()
			if target == "" {
				return ""
			}
			return locales.For(cx).DeleteMessage(filepath.Base(target))
		},
		Actions: []nsui.AlertAction{
			{
				TestID:   "delete-cancel",
				TextFunc: func() string { return locales.Cancel(cx) },
				Variant:  nsui.ButtonOutline,
				OnPress:  func() { st.DeleteTarget.Set("") },
			},
			{
				TestID:   "delete-confirm",
				TextFunc: func() string { return locales.DeleteFile(cx) },
				Variant:  nsui.ButtonDanger,
				OnPress:  st.ConfirmDeleteTarget,
			},
		},
	}
}

func conflictDialog(cx *core.Scope, st *AppState) core.Node {
	return nsui.AlertDialog{
		TestID: "conflict-dialog",
		Open:   st.ConflictOpen.Get,
		OnClose: func() {
			st.pendingAfterSave = nil
			st.ConflictOpen.Set(false)
		},
		Title: locales.For(cx).SaveConflictTitle(),
		DescriptionFunc: func() string {
			doc := st.Doc.Get()
			name := ""
			if doc != nil {
				name = filepath.Base(doc.Path)
			}
			return locales.For(cx).SaveConflictMessage(name)
		},
		Actions: []nsui.AlertAction{
			{
				TestID:   "conflict-cancel",
				TextFunc: func() string { return locales.Cancel(cx) },
				Variant:  nsui.ButtonOutline,
				OnPress: func() {
					st.pendingAfterSave = nil
					st.ConflictOpen.Set(false)
				},
			},
			{
				TestID:   "conflict-save-copy",
				TextFunc: func() string { return locales.ConflictSaveCopy(cx) },
				Variant:  nsui.ButtonSecondary,
				OnPress:  st.SaveConflictCopy,
			},
			{
				TestID:   "conflict-reload",
				TextFunc: func() string { return locales.ConflictReload(cx) },
				Variant:  nsui.ButtonSecondary,
				OnPress:  st.ReloadCurrent,
			},
			{
				TestID:   "conflict-overwrite",
				TextFunc: func() string { return locales.ConflictOverwrite(cx) },
				Variant:  nsui.ButtonDanger,
				OnPress:  func() { st.SaveCurrent(true) },
			},
		},
	}
}

func docInfoDialog(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	infoRow := func(label func() string, value func() string, numeric bool) core.Node {
		return core.View{
			Style: core.Style{
				Direction:      core.Row,
				JustifyContent: core.JustifySpaceBetween,
				Gap:            16,
				Padding:        core.Symmetric(4, 0),
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: label,
					StyleFunc:   func() core.Style { return core.Style{FontSize: 13, Color: colors.Muted(), FlexShrink: core.Shrink(0)} },
				},
				core.Text{
					ContentFunc: value,
					MaxLines:    2,
					StyleFunc: func() core.Style {
						s := core.Style{
							FontSize:   13,
							Color:      colors.Text(),
							FlexShrink: core.Shrink(1),
							TextAlign:  core.TextAlignEnd,
						}
						if numeric {
							s.FontVariant = core.FontTabularNums
						}
						return s
					},
				},
			},
		}
	}

	return nsui.Dialog{
		TestID:    "doc-info-dialog",
		Open:      st.DocInfoOpen.Get,
		OnClose:   func() { st.DocInfoOpen.Set(false) },
		TitleFunc: func() string { return locales.DocInfoTitle(cx) },
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 4},
				Children: []core.Node{
					infoRow(func() string { return locales.DocInfoPath(cx) }, func() string {
						if d := st.Doc.Get(); d != nil {
							return d.Path
						}
						return ""
					}, false),
					infoRow(func() string { return locales.DocInfoWords(cx) }, func() string {
						return fmt.Sprintf("%d", st.DocIndex.Get().WordCount)
					}, true),
					infoRow(func() string { return locales.DocInfoChars(cx) }, func() string {
						return fmt.Sprintf("%d", st.DocIndex.Get().CharCount)
					}, true),
					infoRow(func() string { return locales.DocInfoLines(cx) }, func() string {
						return fmt.Sprintf("%d", st.DocIndex.Get().LineCount)
					}, true),
					infoRow(func() string { return locales.DocInfoEncoding(cx) }, func() string {
						d := st.Doc.Get()
						if d == nil {
							return ""
						}
						if d.Encoding == document.EncodingUnsupported {
							return locales.EncodingUnsupported(cx)
						}
						return string(d.Encoding)
					}, false),
					infoRow(func() string { return locales.DocInfoLineEnding(cx) }, func() string {
						if d := st.Doc.Get(); d != nil {
							return string(d.LineEnding)
						}
						return ""
					}, false),
				},
			},
		},
		Footer: []core.Node{
			nsui.Button{
				TextFunc: func() string { return locales.Close(cx) },
				Variant:  nsui.ButtonPrimary,
				OnPress:  func() { st.DocInfoOpen.Set(false) },
			},
		},
	}
}

func shortcutsDialog(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	keycap := func(k string) core.Node {
		return core.View{
			StyleFunc: func() core.Style {
				return core.Style{
					Background:   colors.Inset(),
					BorderWidth:  1,
					BorderColor:  colors.Border(),
					CornerRadius: 6,
					Padding:      core.Symmetric(2, 6),
					MinWidth:     core.Pt(24),
					AlignItems:   core.AlignCenter,
				}
			},
			Children: []core.Node{
				core.Text{
					Content: k,
					StyleFunc: func() core.Style {
						return core.Style{
							FontFamily: core.FontMonospace,
							FontSize:   12,
							Color:      colors.Text(),
						}
					},
				},
			},
		}
	}
	shortcutRow := func(keys string, desc func() string) core.Node {
		var caps []core.Node
		for _, chord := range strings.Split(keys, " / ") {
			if len(caps) > 0 {
				caps = append(caps, core.Text{
					Content:   "/",
					StyleFunc: func() core.Style { return core.Style{FontSize: 12, Color: colors.Faint()} },
				})
			}
			for _, k := range strings.Split(chord, "+") {
				caps = append(caps, keycap(k))
			}
		}
		return core.View{
			Style: core.Style{
				Direction:      core.Row,
				JustifyContent: core.JustifySpaceBetween,
				AlignItems:     core.AlignCenter,
				Padding:        core.Symmetric(4, 0),
				Gap:            16,
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: desc,
					StyleFunc:   func() core.Style { return core.Style{FontSize: 13, Color: colors.Text()} },
				},
				core.View{
					Style: core.Style{
						Direction:  core.Row,
						AlignItems: core.AlignCenter,
						Gap:        4,
						FlexShrink: core.Shrink(0),
					},
					Children: caps,
				},
			},
		}
	}

	return nsui.Dialog{
		TestID:    "shortcuts-dialog",
		Open:      st.ShortcutsOpen.Get,
		OnClose:   func() { st.ShortcutsOpen.Set(false) },
		TitleFunc: func() string { return locales.ShortcutsTitle(cx) },
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 4},
				Children: []core.Node{
					shortcutRow("Ctrl+O", func() string { return locales.OpenFile(cx) }),
					shortcutRow("Ctrl+Shift+O", func() string { return locales.OpenFolder(cx) }),
					shortcutRow("Ctrl+N", func() string { return locales.NewFile(cx) }),
					shortcutRow("Ctrl+P", func() string { return locales.QuickOpen(cx) }),
					shortcutRow("Ctrl+K", func() string { return locales.QuickCommandPalette(cx) }),
					shortcutRow("Ctrl+Shift+F", func() string { return locales.SearchInLibrary(cx) }),
					shortcutRow("Ctrl+S", func() string { return locales.MenuSave(cx) }),
					shortcutRow("Ctrl+\\", func() string { return locales.MenuCycleView(cx) }),
					shortcutRow("Alt+←", func() string { return locales.BackToParent(cx) }),
					shortcutRow("Ctrl+F", func() string { return locales.MenuFind(cx) }),
					shortcutRow("Ctrl+H", func() string { return locales.MenuReplace(cx) }),
					shortcutRow("F3 / Shift+F3", func() string { return locales.FindNext(cx) }),
					shortcutRow("Ctrl+,", func() string { return locales.Settings(cx) }),
				},
			},
		},
		Footer: []core.Node{
			nsui.Button{
				TextFunc: func() string { return locales.Close(cx) },
				Variant:  nsui.ButtonPrimary,
				OnPress:  func() { st.ShortcutsOpen.Set(false) },
			},
		},
	}
}
