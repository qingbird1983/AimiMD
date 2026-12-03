package ui

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/nsgo/core"
	nsui "github.com/nsgo-dev/nsgo/ui"
	_ "golang.org/x/image/webp"
)

// imageViewer is the image lightbox's state: the picture it shows, its
// natural and viewport sizes, and the zoom and pan over the reading page.
type imageViewer struct {
	Open     bool
	Src      string
	Alt      string
	Natural  core.Size
	Viewport core.Size
	Scale    float64
	Fit      float64
	X, Y     float64
	Fitted   bool
}

const (
	viewerMinScale = 0.25
	viewerMaxScale = 4
)

// OpenImage shows src in the lightbox. The size is usually known already
// from the page's own copy; when it is not, the lightbox learns it on load.
func (st *AppState) OpenImage(src, alt string) {
	if src == "" {
		return
	}
	v := imageViewer{Open: true, Src: src, Alt: alt}
	if doc := st.svgDoc(src); doc != nil {
		if w, h := doc.Size(); w > 0 && h > 0 {
			v.Natural = core.Size{Width: core.Points(w), Height: core.Points(h)}
		}
	}
	if n, ok := st.imageSizes.Load(src); ok {
		if size, ok := n.(core.Size); ok && size.Width > 0 && size.Height > 0 {
			v.Natural = size
		}
	}
	if v.Natural.Width == 0 {
		if size, ok := localImageSize(src); ok {
			v.Natural = size
		}
	}
	st.ImageViewer.Set(v)
}

// localImageSize reads a local picture's size before it loads, so the
// lightbox opens fitted instead of blank; formats the standard library
// cannot decode fall back to the load callback.
func localImageSize(path string) (core.Size, bool) {
	f, err := os.Open(path)
	if err != nil {
		return core.Size{}, false
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return core.Size{}, false
	}
	return core.Size{Width: core.Points(cfg.Width), Height: core.Points(cfg.Height)}, true
}

// CloseImage dismisses the lightbox.
func (st *AppState) CloseImage() {
	if !st.ImageViewer.GetUntracked().Open {
		return
	}
	st.viewerDrag = false
	st.ImageViewer.Set(imageViewer{})
}

// updateViewer changes the lightbox's state and keeps its picture in view.
func (st *AppState) updateViewer(f func(imageViewer) imageViewer) {
	st.ImageViewer.Update(func(v imageViewer) imageViewer {
		if !v.Open {
			return v
		}
		v = f(v)
		w := float64(v.Natural.Width) * v.Scale
		h := float64(v.Natural.Height) * v.Scale
		maxX := math.Max(0, (w-float64(v.Viewport.Width))/2)
		maxY := math.Max(0, (h-float64(v.Viewport.Height))/2)
		v.X = math.Min(maxX, math.Max(-maxX, v.X))
		v.Y = math.Min(maxY, math.Max(-maxY, v.Y))
		return v
	})
}

// settleViewer fits a picture into the window once both sizes are known.
func settleViewer(v imageViewer) imageViewer {
	if v.Natural.Width <= 0 || v.Natural.Height <= 0 || v.Viewport.Width <= 0 || v.Viewport.Height <= 0 {
		return v
	}
	fit := math.Min(
		(float64(v.Viewport.Width)-48)/float64(v.Natural.Width),
		(float64(v.Viewport.Height)-96)/float64(v.Natural.Height),
	)
	v.Fit = math.Min(1, math.Max(viewerMinScale, fit))
	if !v.Fitted {
		v.Scale = v.Fit
		v.Fitted = true
	}
	return v
}

// ImageViewerOverlay is the lightbox over the reading page: a dark backdrop
// with the picture, wheel zoom around the pointer, drag to pan and a double
// click that toggles between fitting the window and its own size.
func ImageViewerOverlay(cx *core.Scope, st *AppState) core.Node {
	return core.Modal{
		TestID: "image-viewer",
		OnRequestClose: func(string) {
			st.CloseImage()
		},
		Children: []core.Node{core.Dynamic(func(cx *core.Scope) core.Node {
			v := st.ImageViewer.Get()
			if !v.Open {
				return core.View{}
			}
			v = settleViewer(v)
			src := v.Src
			caption := v.Alt
			if caption == "" {
				caption = filepath.Base(src)
			}
			var image core.Node = core.View{}
			toggleZoom := func(core.PressEvent) {
				st.updateViewer(func(v imageViewer) imageViewer {
					if math.Abs(v.Scale-v.Fit) < 0.001 {
						v.Scale = 1
					} else {
						v.Scale = v.Fit
					}
					v.X, v.Y = 0, 0
					return v
				})
			}
			style := core.Style{
				Width:        core.Pt(core.Points(float32(float64(v.Natural.Width) * v.Scale))),
				Height:       core.Pt(core.Points(float32(float64(v.Natural.Height) * v.Scale))),
				CornerRadius: 2,
				Transform: core.Transform{
					TranslateX: core.Points(v.X),
					TranslateY: core.Points(v.Y),
				},
			}
			if doc := st.svgDoc(src); doc != nil {
				image = core.SVGView{
					TestID: "image-viewer-image",
					SVG:    doc,
					Label:  caption,
					OnPress: func(e core.PressEvent) {
						if e.Clicks >= 2 {
							toggleZoom(e)
						}
					},
					Style: style,
				}
			} else {
				imgStyle := style
				if v.Natural.Width <= 0 || v.Natural.Height <= 0 {
					// Mount the image off-size until OnLoad reports its natural
					// dimensions, so remote and uncached pictures still load.
					imgStyle = core.Style{
						Width:   core.Pt(1),
						Height:  core.Pt(1),
						Opacity: core.Alpha(0),
					}
				}
				image = core.Image{
					TestID: "image-viewer-image",
					Source: core.Src(src),
					Label:  caption,
					OnLoad: func(size core.Size) {
						st.imageSizes.Store(src, size)
						st.updateViewer(func(v imageViewer) imageViewer {
							if v.Src == src && v.Natural != size {
								v.Natural = size
								return settleViewer(v)
							}
							return v
						})
					},
					OnPress: func(e core.PressEvent) {
						if e.Clicks >= 2 {
							toggleZoom(e)
						}
					},
					Style: imgStyle,
				}
			}
			return core.View{
				TestID: "image-viewer-backdrop",
				Style: core.Style{
					Width:          core.Pct(100),
					Height:         core.Pct(100),
					Background:     core.RGBA(0x0b0b0c, 0.94),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Overflow:       core.Hidden,
					Cursor:         core.CursorGrab,
				},
				OnLayout: func(b core.Bounds) {
					st.updateViewer(func(v imageViewer) imageViewer {
						if v.Viewport == b.Size {
							return v
						}
						v.Viewport = b.Size
						return settleViewer(v)
					})
				},
				OnPress: func(core.PressEvent) {
					st.CloseImage()
				},
				OnWheel: func(e core.WheelEvent) {
					st.updateViewer(func(v imageViewer) imageViewer {
						if e.Touchpad {
							v.X += float64(e.Delta.X)
							v.Y += float64(e.Delta.Y)
							return v
						}
						next := math.Min(viewerMaxScale, math.Max(viewerMinScale, v.Scale*math.Pow(1.12, float64(e.Delta.Y)/33)))
						if next == v.Scale {
							return v
						}
						px := float64(e.Position.X) - float64(v.Viewport.Width)/2
						py := float64(e.Position.Y) - float64(v.Viewport.Height)/2
						r := next / v.Scale
						v.X = px - (px-v.X)*r
						v.Y = py - (py-v.Y)*r
						v.Scale = next
						return v
					})
				},
				OnMouseDown: func(e core.MouseButtonEvent) {
					if e.Button != core.MouseButtonLeft {
						return
					}
					st.viewerDrag = true
					st.viewerLast = e.PagePosition
				},
				OnMouseUp: func(e core.MouseButtonEvent) {
					if e.Button == core.MouseButtonLeft {
						st.viewerDrag = false
					}
				},
				OnMouseMove: func(e core.MouseEvent) {
					if !st.viewerDrag || e.PressedButton != core.MouseButtonLeft {
						return
					}
					dx := float64(e.PagePosition.X - st.viewerLast.X)
					dy := float64(e.PagePosition.Y - st.viewerLast.Y)
					st.viewerLast = e.PagePosition
					if dx == 0 && dy == 0 {
						return
					}
					st.updateViewer(func(v imageViewer) imageViewer {
						v.X += dx
						v.Y += dy
						return v
					})
				},
				Children: []core.Node{
					image,
					core.View{
						TestID:        "image-viewer-caption",
						PointerEvents: core.PointerEventsBoxNone,
						Style: core.Style{
							Position:   core.Absolute,
							Left:       core.Pt(0),
							Right:      core.Pt(0),
							Bottom:     core.Pt(18),
							AlignItems: core.AlignCenter,
						},
						Children: []core.Node{core.Text{
							TestID:  "image-viewer-caption-text",
							Content: fmt.Sprintf("%s  ·  %d%%", caption, int(math.Round(v.Scale*100))),
							StyleFunc: func() core.Style {
								return core.Style{Color: nsui.Alpha(core.RGB(0xffffff), 0.76), FontSize: core.Points(12)}
							},
						}},
					},
				},
			}
		})},
	}
}
