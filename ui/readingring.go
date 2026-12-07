package ui

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/session"
)

// readingRing draws the document's reading progress as a small ring with a
// percentage in its middle, sitting at the right end of the top bar's action
// row in reading modes. It replaces the former 2pt bar under the header,
// which split the frameless top bar into two visual strips. The canvas takes
// no press handler, so the 48pt bar around it stays fully draggable.
func readingRing(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.Show{
		When: func() bool { return st.Settings.Get().ViewMode != session.ViewEdit },
		Then: func(cx *core.Scope) core.Node {
			return core.Canvas{
				TestID: "reading-progress-ring",
				Style:  core.Style{Width: core.Pt(24), Height: core.Pt(24), FlexShrink: core.NoShrink},
				LabelFunc: func() string {
					return fmt.Sprintf("%d%%", int(math.Round(readingFraction(st)*100)))
				},
				Draw: func(d *core.Drawing, s core.Size) {
					c := float32(s.Width) / 2
					r := c - 2 // leave room for the 2pt stroke inside the 24pt box
					track := nsui.Alpha(colors.Text(), 0.10)
					arc := nsui.Alpha(colors.Text(), 0.45)
					// Full track.
					d.SetStrokeColor(track).SetLineWidth(2).BeginPath().
						Arc(c, c, r, 0, 2*math.Pi, false).Stroke()
					// Progress arc from the top, clockwise.
					p := float32(readingFraction(st))
					if p > 0.001 {
						end := float32(-math.Pi/2 + float64(p)*2*math.Pi)
						if p >= 0.999 {
							end = -math.Pi / 2
						}
						d.SetStrokeColor(arc).SetLineWidth(2).SetLineCap(core.CapRound).BeginPath().
							Arc(c, c, r, -math.Pi/2, end, false).Stroke()
					}
					// Percentage in the ring's middle.
					d.SetFillColor(arc).SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).
						FillText(fmt.Sprintf("%d%%", int(math.Round(float64(p)*100))), c, c+0.5, core.Font{Size: 9})
				},
			}
		},
	}
}

// readingFraction is how far the reading scroll has reached, 0..1, by the
// top visible block's index over the block count (the old bar's formula).
func readingFraction(st *AppState) float64 {
	blocks := len(st.DocIndex.Get().Blocks)
	top := st.TopBlock.Get()
	p := 0.0
	if blocks > 1 {
		p = float64(top) / float64(blocks-1)
	}
	return math.Min(1, math.Max(0, p))
}
