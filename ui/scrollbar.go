package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"
)

// installScrollbars gives every scroll view one quiet bar that hugs its edge:
// 6pt wide with 1pt of air on the right, at a low opacity until hovered.
func installScrollbars(cx *core.Scope) {
	colors := nsui.ColorsOf(cx)
	theme := nsui.ScrollbarTheme(cx)

	theme.Vertical.Style = core.Style{
		Position: core.Absolute,
		Top:      core.Pt(0),
		Bottom:   core.Pt(0),
		Right:    core.Pt(0),
		Width:    core.Pt(8),
		Padding:  core.Symmetric(2, 1),
	}
	theme.Vertical.ThumbStyleFunc = func() core.Style {
		return core.Style{
			Background: nsui.Alpha(colors.Text(), 0.16),
			Hover:      &core.Style{Background: nsui.Alpha(colors.Text(), 0.26)},
			Active:     &core.Style{Background: nsui.Alpha(colors.Text(), 0.34)},
		}
	}

	theme.Horizontal.Style = core.Style{
		Position: core.Absolute,
		Left:     core.Pt(0),
		Right:    core.Pt(0),
		Bottom:   core.Pt(0),
		Height:   core.Pt(8),
		Padding:  core.Symmetric(1, 2),
	}
	theme.Horizontal.ThumbStyleFunc = theme.Vertical.ThumbStyleFunc

	base.SetScrollbarTheme(cx, theme)
}
