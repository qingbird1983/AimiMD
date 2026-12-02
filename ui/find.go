package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/session"
	"aimimd/locales"
)

// FindBar renders the inline search (and replace in Edit/Split modes) strip
// pinned above the document content without overlapping text.
func FindBar(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	isEditCapable := func() bool {
		return st.Settings.Get().ViewMode != session.ViewRead
	}

	matchLabel := func() string {
		q := st.FindQuery.Get()
		if q == "" {
			return ""
		}
		tr := locales.For(cx)
		if !isEditCapable() {
			total := st.PreviewSearch.Count()
			if total == 0 {
				return tr.NoMatches()
			}
			cur := st.PreviewSearch.Selected() + 1
			if cur < 1 {
				cur = 1
			}
			return tr.MatchCount(cur, total)
		}
		hits := st.EditorSearchHits.Get()
		if hits.Error != "" {
			return hits.Error
		}
		if hits.Count == 0 {
			return tr.NoMatches()
		}
		cur := hits.Current + 1
		if cur < 0 {
			cur = 0
		}
		return tr.MatchCount(cur, hits.Count)
	}

	// flagToggle renders one 24pt square icon toggle inside the 28pt option
	// pill group with an unambiguous ink-blue active tint.
	flagToggle := func(id string, icon func() *core.SVG, active func() bool, label func() string, toggle func()) core.Node {
		return base.Button{
			TestID:    id,
			LabelFunc: label,
			Selected:  active,
			OnPress:   func(core.PressEvent) { toggle() },
			Style: core.Style{
				Group:          "find-flag",
				Width:          core.Pt(24),
				Height:         core.Pt(24),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				CornerRadius:   6,
			},
			StyleFunc: func() core.Style {
				s := core.Style{
					Background:   core.Color(0),
					Hover:        &core.Style{Background: nsui.Alpha(colors.Text(), 0.06)},
					Active:       &core.Style{Background: nsui.Alpha(colors.Text(), 0.12)},
					FocusVisible: focusRing(cx),
					Transition:   hoverTransition,
				}
				if active() {
					s.Background = nsui.Alpha(colors.Info(), 0.14)
				}
				return s
			},
			Children: []core.Node{
				core.Icon{
					SVGFunc: icon,
					StyleFunc: func() core.Style {
						col := colors.Muted()
						if active() {
							col = colors.Info()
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
			},
		}
	}

	return core.Show{
		When: st.FindOpen.Get,
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "find-bar",
				Style: core.Style{
					FlexShrink: core.Shrink(0),
					Padding:    core.Symmetric(8, 16),
					Gap:        8,
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background:  colors.Inset(),
						Borders:     core.Edges{Bottom: 1},
						BorderColor: colors.Border(),
					}
				},
				Children: []core.Node{
					// Row 1: Find query + option toggle group + count + prev/next + replace toggle + close.
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        8,
						},
						Children: []core.Node{
							nsui.Input{
								TestID:      "find-input",
								Ref:         &st.FindInputRef,
								Value:       st.FindQuery.Get,
								OnChange:    st.FindQuery.Set,
								Placeholder: locales.For(cx).FindPlaceholder(),
								LabelFunc:   func() string { return locales.FindPlaceholder(cx) },
								OnSubmit:    func(string) { st.FindNext() },
								Style: core.Style{
									Width:    core.Pt(240),
									FlexGrow: 0,
								},
							},
							core.View{
								StyleFunc: func() core.Style {
									return core.Style{
										Direction:    core.Row,
										AlignItems:   core.AlignCenter,
										Height:       core.Pt(28),
										Padding:      core.All(1),
										Gap:          2,
										CornerRadius: 8,
										BorderWidth:  1,
										BorderColor:  colors.FieldBorder(),
										Background:   colors.Field(),
									}
								},
								Children: []core.Node{
									flagToggle("find-case", lucide.CaseSensitive, st.FindCase.Get,
										func() string { return locales.CaseSensitive(cx) },
										func() { st.FindCase.Update(func(v bool) bool { return !v }) }),
									flagToggle("find-word", lucide.WholeWord, st.FindWholeWord.Get,
										func() string { return locales.WholeWord(cx) },
										func() { st.FindWholeWord.Update(func(v bool) bool { return !v }) }),
									core.Show{
										When: isEditCapable,
										Then: func(cx *core.Scope) core.Node {
											return core.View{
												Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2},
												Children: []core.Node{
													flagToggle("find-regex", lucide.Regex, st.FindRegex.Get,
														func() string { return locales.UseRegex(cx) },
														func() { st.FindRegex.Update(func(v bool) bool { return !v }) }),
													flagToggle("find-selection", lucide.ScanText, st.FindInSelection.Get,
														func() string { return locales.InSelection(cx) },
														func() { st.FindInSelection.Update(func(v bool) bool { return !v }) }),
												},
											}
										},
									},
								},
							},
							core.Text{
								TestID:      "find-count",
								ContentFunc: matchLabel,
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:    12,
										FontVariant: core.FontTabularNums,
										Color:       colors.Muted(),
										MinWidth:    core.Pt(48),
									}
								},
							},
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
								Children: []core.Node{
									toolbarIcon{
										TestID:  "find-prev",
										Icon:    lucide.ChevronUp,
										Label:   func() string { return locales.FindPrev(cx) },
										Size:    28,
										OnPress: st.FindPrev,
									}.render(cx),
									toolbarIcon{
										TestID:  "find-next",
										Icon:    lucide.ChevronDown,
										Label:   func() string { return locales.FindNext(cx) },
										Size:    28,
										OnPress: st.FindNext,
									}.render(cx),
									core.Show{
										When: isEditCapable,
										Then: func(cx *core.Scope) core.Node {
											return toolbarIcon{
												TestID:   "toggle-replace",
												Icon:     lucide.Replace,
												Label:    func() string { return locales.ReplaceOne(cx) },
												Size:     28,
												Selected: st.ReplaceOpen.Get,
												OnPress:  func() { st.ReplaceOpen.Update(func(v bool) bool { return !v }) },
											}.render(cx)
										},
									},
								},
							},
							nsui.Spacer{},
							toolbarIcon{
								TestID:  "find-close",
								Icon:    lucide.X,
								Label:   func() string { return locales.CloseFind(cx) },
								Size:    28,
								OnPress: st.CloseFind,
							}.render(cx),
						},
					},

					// Row 2: Replace row (Edit & Split modes only).
					core.Show{
						When: func() bool { return st.ReplaceOpen.Get() && isEditCapable() },
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								TestID: "replace-row",
								Style: core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									Gap:        8,
								},
								Children: []core.Node{
									nsui.Input{
										TestID:      "replace-input",
										Value:       st.ReplaceText.Get,
										OnChange:    st.ReplaceText.Set,
										Placeholder: locales.For(cx).ReplacePlaceholder(),
										LabelFunc:   func() string { return locales.ReplacePlaceholder(cx) },
										OnSubmit:    func(string) { st.EditorRef.Replace(st.ReplaceText.GetUntracked()) },
										Style:       core.Style{Width: core.Pt(240)},
									},
									nsui.Button{
										TestID:   "replace-one",
										TextFunc: func() string { return locales.ReplaceOne(cx) },
										Variant:  nsui.ButtonSecondary,
										Size:     nsui.SizeDefault,
										OnPress:  func() { st.EditorRef.Replace(st.ReplaceText.GetUntracked()) },
									},
									nsui.Button{
										TestID:   "replace-all",
										TextFunc: func() string { return locales.ReplaceAll(cx) },
										Variant:  nsui.ButtonSecondary,
										Size:     nsui.SizeDefault,
										OnPress:  func() { st.EditorRef.ReplaceAll(st.ReplaceText.GetUntracked()) },
									},
								},
							}
						},
					},
				},
			}
		},
	}
}
