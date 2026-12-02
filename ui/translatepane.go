package ui

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/locales"
)

// TranslatePane is the read-only translated document. The toolbar above carries
// progress and retry, so the page is only the block list.
func TranslatePane(cx *core.Scope, st *AppState) core.Node {
	return core.View{
		TestID: "translate-pane",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{TranslatePreviewPane(cx, st)},
	}
}

// translateProgress sits left of the translate button: done/total while the
// request queue runs, or a retry action when blocks failed.
func translateProgress(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)

	return core.Show{
		When: func() bool {
			if !st.TranslateMode.Get() {
				return false
			}
			return st.TranslateBusy.Get() || len(st.TranslateFailures.Get()) > 0
		},
		Then: func(cx *core.Scope) core.Node {
			if n := len(st.TranslateFailures.Get()); n > 0 {
				return base.Button{
					TestID:  "translate-progress-retry",
					OnPress: func(core.PressEvent) { st.RetryFailed() },
					Style: core.Style{
						Height:         core.Pt(24),
						Padding:        core.Symmetric(0, 8),
						CornerRadius:   6,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
					},
					StyleFunc: func() core.Style {
						return core.Style{
							Background:   core.Color(0),
							Hover:        &core.Style{Background: nsui.Alpha(colors.Text(), 0.06)},
							Active:       &core.Style{Background: nsui.Alpha(colors.Text(), 0.12)},
							FocusVisible: focusRing(cx),
						}
					},
					Children: []core.Node{
						core.Text{
							ContentFunc: func() string {
								return locales.TranslateFailedBlocks(cx, fmt.Sprintf("%d", n))
							},
							StyleFunc: func() core.Style {
								return core.Style{FontSize: 11, Color: colors.Warn()}
							},
						},
					},
				}
			}
			return core.Text{
				TestID: "translate-progress",
				ContentFunc: func() string {
					return fmt.Sprintf("%d/%d", st.TranslateDone.Get(), st.TranslateTotal.Get())
				},
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize:    11,
						Color:       colors.Muted(),
						FontVariant: core.FontTabularNums,
					}
				},
			}
		},
	}
}
