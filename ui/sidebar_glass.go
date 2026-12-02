package ui

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	nsui "github.com/nsgo-dev/nsgo/ui"
)

// sidebarGlassTint computes the theme-matched neutral tint overlay placed over
// Windows 11's DWM Acrylic backdrop for a transparency setting in [0, 100]
// (0 = fully opaque sidebar, 100 = fully see-through raw Acrylic).
func sidebarGlassTint(dark bool, transparency int) core.Color {
	if transparency < 0 {
		transparency = 0
	} else if transparency > 100 {
		transparency = 100
	}
	if transparency == 100 {
		return 0
	}
	if transparency == 0 {
		if dark {
			return core.RGB(0x101010)
		}
		return core.RGB(0xf0f0f0)
	}
	alpha := float32(1.0 - float64(transparency)/100.0)
	if dark {
		return nsui.Alpha(core.RGB(0x121212), alpha)
	}
	return nsui.Alpha(core.RGB(0xf0f0f0), alpha)
}

// sidebarGlassBackdrop renders the customizable transparency overlay behind a
// sidebar's controls whenever the system Acrylic material is active.
func sidebarGlassBackdrop(cx *core.Scope, st *AppState) core.Node {
	env := cx.Env()
	return core.Show{
		When: func() bool {
			return st.Settings.Get().SidebarMaterial && desktop.ShowsMaterial(cx)
		},
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID:        "sidebar-glass-backdrop",
				PointerEvents: core.PointerEventsNone,
				Style: core.Style{
					Position: core.Absolute,
					Top:      core.Pt(0),
					Left:     core.Pt(0),
					Right:    core.Pt(0),
					Bottom:   core.Pt(0),
				},
				StyleFunc: func() core.Style {
					s := st.Settings.Get()
					return core.Style{
						Background: sidebarGlassTint(env.Dark(), s.SidebarGlassTransparency),
					}
				},
			}
		},
	}
}
