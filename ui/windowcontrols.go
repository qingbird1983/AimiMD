package ui

import (
	"sync"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/locales"
)

var (
	winMaximizeIconOnce sync.Once
	winMaximizeIconSVG  *core.SVG

	winRestoreIconOnce sync.Once
	winRestoreIconSVG  *core.SVG
)

// windowMaximizeSVG matches Lucide's 24x24 / stroke-width="2" round-cap stroke
// weight and optical size (13x13 centered at 12,12) so it aligns seamlessly
// with Minus, X, and all 16pt toolbar icons.
func windowMaximizeSVG() *core.SVG {
	winMaximizeIconOnce.Do(func() {
		winMaximizeIconSVG = core.MustParseSVG([]byte(`<svg
  xmlns="http://www.w3.org/2000/svg"
  width="24"
  height="24"
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="2"
  stroke-linecap="round"
  stroke-linejoin="round"
>
  <rect x="5.5" y="5.5" width="13" height="13" rx="2" />
</svg>`))
	})
	return winMaximizeIconSVG
}

// windowRestoreSVG renders the overlapping-squares restore glyph in the exact
// same 24x24 / stroke-width="2" Lucide stroke language, centered at (12, 12).
func windowRestoreSVG() *core.SVG {
	winRestoreIconOnce.Do(func() {
		winRestoreIconSVG = core.MustParseSVG([]byte(`<svg
  xmlns="http://www.w3.org/2000/svg"
  width="24"
  height="24"
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="2"
  stroke-linecap="round"
  stroke-linejoin="round"
>
  <rect x="4.5" y="8" width="11.5" height="11.5" rx="2" />
  <path d="M8.5 8V6.5a2 2 0 0 1 2-2h7a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H16" />
</svg>`))
	})
	return winRestoreIconSVG
}

// usesCustomWindowControls reports whether AimiMD draws its own top-right
// minimize/maximize/close controls (Windows & Linux desktops; macOS keeps its
// native left traffic lights).
func usesCustomWindowControls(cx *core.Scope) bool {
	env := cx.Env()
	return env.Idiom() == core.IdiomDesktop && env.OS() != core.OSMacOS
}

// windowControls renders the top-right minimize, maximize/restore, and close
// buttons using the same 32pt button geometry and 16pt Lucide stroke weight as
// every other toolbar icon, with all three glyphs vertically centered.
func windowControls(cx *core.Scope) core.Node {
	if !usesCustomWindowControls(cx) {
		return nil
	}
	colors := nsui.ColorsOf(cx)

	closeBtn := base.Button{
		TestID:    "win-close-btn",
		LabelFunc: func() string { return locales.WindowClose(cx) },
		Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		OnPress: func(core.PressEvent) {
			if desktop.IsAvailable(cx) {
				desktop.CloseWindow(cx)
			}
		},
		Style: core.Style{
			Group:          "win-close",
			Width:          core.Pt(32),
			Height:         core.Pt(32),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			CornerRadius:   8,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:   core.Color(0),
				Hover:        &core.Style{Background: core.RGB(0xe81123)},
				Active:       &core.Style{Background: core.RGB(0xc42b1c)},
				FocusVisible: focusRing(cx),
				Transition:   hoverTransition,
			}
		},
		Children: []core.Node{
			core.Icon{
				SVG: lucide.X(),
				StyleFunc: func() core.Style {
					return core.Style{
						Width:      core.Pt(iconStandard),
						Height:     core.Pt(iconStandard),
						Color:      colors.Muted(),
						FlexShrink: core.Shrink(0),
						GroupStyle: &core.GroupStyle{
							Hover:  &core.Style{Color: core.RGB(0xffffff)},
							Active: &core.Style{Color: core.RGB(0xffffff)},
						},
					}
				},
			},
		},
	}

	return core.View{
		TestID: "window-controls",
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        4,
			FlexShrink: core.Shrink(0),
		},
		Children: []core.Node{
			toolbarIcon{
				TestID: "win-minimize-btn",
				Icon:   lucide.Minus,
				Label:  func() string { return locales.WindowMinimize(cx) },
				OnPress: func() {
					if desktop.IsAvailable(cx) {
						desktop.MinimizeWindow(cx)
					}
				},
			}.render(cx),
			toolbarIcon{
				TestID: "win-maximize-btn",
				Icon: func() *core.SVG {
					if desktop.Maximized(cx) {
						return windowRestoreSVG()
					}
					return windowMaximizeSVG()
				},
				Label: func() string {
					if desktop.Maximized(cx) {
						return locales.WindowRestore(cx)
					}
					return locales.WindowMaximize(cx)
				},
				OnPress: func() {
					if desktop.IsAvailable(cx) {
						desktop.ToggleMaximize(cx)
					}
				},
			}.render(cx),
			closeBtn,
		},
	}
}
