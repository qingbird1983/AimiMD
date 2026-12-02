package ui

import (
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"
)

// Shared measures for AimiMD's chrome, kept on a 4pt grid so panels,
// rows and controls across files share one rhythm.
const (
	// iconInline is the tick size for chevrons and inline indicators.
	iconInline core.Points = 12
	// iconStandard is the size of every toolbar, sidebar and button glyph.
	iconStandard core.Points = 18
	// treeRowHeight is one sidebar or outline row.
	treeRowHeight core.Points = 30
	// treeIndentStep is one level of tree nesting.
	treeIndentStep core.Points = 14
	// chromeInset is the sidebar's outer padding, the line every sidebar
	// section aligns to.
	chromeInset core.Points = 14
)

// hoverTransition eases background and border changes on custom rows,
// cards and toggles so hand-built surfaces keep ui's control feel.
var hoverTransition = core.Transition{
	Duration:   140 * time.Millisecond,
	Easing:     core.EaseOut,
	Properties: core.TransitionBackground | core.TransitionBorder,
}

// focusRing is the shared keyboard focus ring for custom rows and cards.
func focusRing(cx *core.Scope) *core.Style {
	return nsui.FocusRing(cx, -2)
}

// toolbarIcon renders one quiet header or find-bar button: a square
// face, one 16pt muted glyph, a hover fill and a visible selected
// state (ui.IconButton's ghost look has none of its own).
type toolbarIcon struct {
	TestID   string
	Icon     func() *core.SVG
	Label    func() string
	Size     core.Points // face side; 32 when 0
	Selected func() bool
	OnPress  func()
}

func (t toolbarIcon) render(cx *core.Scope) core.Node {
	colors := nsui.ColorsOf(cx)
	size := t.Size
	if size == 0 {
		size = 32
	}
	radius := core.Points(8)
	if size <= 28 {
		radius = 6
	}
	button := base.Button{
		TestID:    t.TestID,
		LabelFunc: t.Label,
		Selected:  t.Selected,
		Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		OnPress: func(core.PressEvent) {
			if t.OnPress != nil {
				t.OnPress()
			}
		},
		Style: core.Style{
			Group:          "toolbar-icon",
			Width:          core.Pt(size),
			Height:         core.Pt(size),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			CornerRadius:   radius,
		},
		StyleFunc: func() core.Style {
			s := core.Style{
				Background:   core.Color(0),
				Hover:        &core.Style{Background: nsui.Alpha(colors.Text(), 0.06)},
				Active:       &core.Style{Background: nsui.Alpha(colors.Text(), 0.12)},
				FocusVisible: focusRing(cx),
				Transition:   hoverTransition,
			}
			if t.Selected != nil && t.Selected() {
				s.Background = nsui.Alpha(colors.Text(), 0.10)
			}
			return s
		},
		Children: []core.Node{
			core.Icon{
				SVGFunc: t.Icon,
				StyleFunc: func() core.Style {
					col := colors.Muted()
					if t.Selected != nil && t.Selected() {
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
		},
	}
	return nsui.Tooltip{
		TextFunc: t.Label,
		Trigger:  button,
		Style: core.Style{
			Width:      core.Pt(size),
			Height:     core.Pt(size),
			FlexShrink: core.Shrink(0),
		},
	}
}
