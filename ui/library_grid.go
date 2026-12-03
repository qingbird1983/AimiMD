package ui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"

	"aimimd/internal/session"
	"aimimd/internal/workspace"
	"aimimd/locales"
)

const (
	libBaseCard   = 220.0
	libCardGap    = 20.0
	libThumbBase  = 264.0     // 5:6 height for a 220pt wide card
	libCardAspect = 5.0 / 6.0 // Quiet.md's card proportion, width / height
)

// libScaleByCols keeps every column count at one type and card size, so
// dragging a window only rebuilds the grid when the column count changes.
var libScaleByCols = [8]core.Points{1.30, 1.18, 1.08, 1.00, 0.94, 0.88, 0.82, 0.76}

type libraryMetrics struct {
	Cols  int
	Scale core.Points
}

func libraryMetricsFor(width float32) libraryMetrics {
	if width < 1 {
		width = 1
	}
	cols := int((width + libCardGap) / (libBaseCard + libCardGap))
	cols = min(max(cols, 1), 8)
	return libraryMetrics{Cols: cols, Scale: libScaleByCols[cols-1]}
}

func libraryThumbPoints(scale core.Points) core.Points {
	return core.Points(libThumbBase * scale)
}

// LibraryView is the folder contents as a Quiet.md-style card grid: every
// document card shows a real miniature of its first blocks and every folder
// card lifts three paper sheets on hover.
func LibraryView(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	metrics := core.NewSignal(cx, libraryMetrics{Cols: 3, Scale: 1})

	entries := core.NewMemoFunc(cx, func() []*workspace.Entry {
		_ = st.TreeVersion.Get()
		ws := st.Workspace.Get()
		if ws == nil {
			return nil
		}
		return st.libraryEntries(ws.EntriesIn(st.CurrentFolder.Get()))
	}, func(a, b []*workspace.Entry) bool { return false })

	return core.View{
		TestID: "library-view",
		OnLayout: func(b core.Bounds) {
			next := libraryMetricsFor(float32(b.Size.Width) - 64)
			if next != metrics.GetUntracked() {
				metrics.Set(next)
			}
		},
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Background()}
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				if st.Settings.Get().LibraryView == "list" {
					return libraryList(cx, st, entries, st.FolderChoices(""))
				}
				m := metrics.Get()
				folders := st.FolderChoices("")
				return core.List{
					TestID:        "library-grid",
					NumColumns:    m.Cols,
					Gap:           core.Points(libCardGap * m.Scale),
					ColumnGap:     core.Points(libCardGap * m.Scale),
					EstimatedSize: libraryThumbPoints(m.Scale) + 20*m.Scale,
					Count:         func() int { return len(entries.Get()) },
					Key:           func(i int) any { return i },
					Empty:         libraryEmpty(cx, st),
					Header:        core.View{Style: core.Style{Height: core.Pt(16), FlexShrink: core.Shrink(0)}},
					Footer:        core.View{Style: core.Style{Height: core.Pt(32), FlexShrink: core.Shrink(0)}},
					Style: core.Style{
						FlexGrow:   1,
						FlexShrink: core.Shrink(1),
						MinHeight:  core.Pt(0),
						Padding:    core.Symmetric(0, 32),
					},
					Row: func(cx *core.Scope, row core.ListRow) core.Node {
						entryAt := func() *workspace.Entry {
							list := entries.Get()
							i := row.Index()
							if i < 0 || i >= len(list) {
								return nil
							}
							return list[i]
						}
						return libraryCard(cx, st, entryAt, m.Scale, folders)
					},
				}
			}),
		},
	}
}

// libraryEntries applies the persisted library order to a folder's entries.
func (st *AppState) libraryEntries(list []*workspace.Entry) []*workspace.Entry {
	sess := st.Session.Get()
	return sortLibraryEntries(list, st.Settings.Get(), sess.Opened)
}

// sortLibraryEntries orders entries by pinned state, folder grouping and the
// chosen key; manual keeps the scan order.
func sortLibraryEntries(list []*workspace.Entry, settings session.Settings, opened map[string]int64) []*workspace.Entry {
	out := append([]*workspace.Entry(nil), list...)
	pinned := make(map[string]bool, len(settings.Pinned))
	for _, p := range settings.Pinned {
		pinned[strings.ToLower(filepath.Clean(p))] = true
	}
	visited := func(e *workspace.Entry) int64 {
		return opened[filepath.Clean(e.Path)]
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		pa := pinned[strings.ToLower(filepath.Clean(a.Path))]
		pb := pinned[strings.ToLower(filepath.Clean(b.Path))]
		if pa != pb {
			return pa
		}
		if settings.LibraryFoldersFirst && a.IsDir != b.IsDir {
			return a.IsDir
		}
		switch settings.LibrarySort {
		case "visited":
			va, vb := visited(a), visited(b)
			if va != vb {
				return va > vb
			}
		case "modified":
			if !a.ModTime.Equal(b.ModTime) {
				return a.ModTime.After(b.ModTime)
			}
		case "created":
			if !a.CreatedAt.Equal(b.CreatedAt) {
				return a.CreatedAt.After(b.CreatedAt)
			}
		case "title":
			an, bn := strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName)
			if an != bn {
				return an < bn
			}
		default: // manual: keep the scan order
			return false
		}
		an, bn := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if an != bn {
			return an < bn
		}
		return a.Name < b.Name
	})
	return out
}

func libraryEmpty(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.View{
		TestID: "library-empty",
		Style: core.Style{
			FlexGrow:       1,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.All(48),
			Gap:            12,
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return locales.EmptyFolderTitle(cx) },
				StyleFunc: func() core.Style {
					return core.Style{FontSize: 14, FontWeight: core.FontWeightMedium, Color: colors.Text()}
				},
			},
			core.Text{
				ContentFunc: func() string { return locales.EmptyFolderDesc(cx) },
				StyleFunc: func() core.Style {
					return core.Style{FontSize: 13, Color: colors.Muted()}
				},
			},
			core.View{
				Style: core.Style{Margin: core.Edges{Top: 4}},
				Children: []core.Node{
					nsui.Button{
						TestID:   "empty-new-file",
						TextFunc: func() string { return locales.CreateFirstDoc(cx) },
						Variant:  nsui.ButtonPrimary,
						OnPress:  func() { st.OpenPromptNewFile(st.CurrentFolder.GetUntracked()) },
					},
				},
			},
		},
	}
}

// libraryCard is one shelf card: a preview sheet, a title, and the hover
// spring shared by the card and its paper sheets.
func libraryCard(cx *core.Scope, st *AppState, entryAt func() *workspace.Entry, s core.Points, folders []*workspace.Entry) core.Node {
	hover := core.NewAnimatedValue(cx, 0)
	papers := [3]*core.AnimatedValue{
		core.NewAnimatedValue(cx, 0),
		core.NewAnimatedValue(cx, 0),
		core.NewAnimatedValue(cx, 0),
	}
	paperSprings := [3]core.SpringConfig{
		{Stiffness: 260, Damping: 21},
		{Stiffness: 230, Damping: 18},
		{Stiffness: 170, Damping: 15.5},
	}
	cardSpring := core.SpringConfig{Stiffness: 320, Damping: 24}
	enter := func(core.MouseEvent) {
		nsui.Spring(cx, hover, 1, cardSpring)
		for i := range papers {
			nsui.Spring(cx, papers[i], 1, paperSprings[i])
		}
	}
	leave := func(core.MouseEvent) {
		nsui.Spring(cx, hover, 0, cardSpring)
		for i := range papers {
			nsui.Spring(cx, papers[i], 0, paperSprings[i])
		}
	}
	cardAnim := &core.AnimatedStyle{
		TranslateY:    core.Mul(hover, core.Constant(-3)),
		ShadowRadius:  core.Add(core.Mul(hover, core.Constant(8)), core.Constant(3)),
		ShadowOpacity: core.Mul(hover, core.Constant(0.10)),
	}

	cardButton := base.Button{
		TestID: "library-card",
		OnPress: func(core.PressEvent) {
			e := entryAt()
			if e == nil {
				return
			}
			if e.IsDir {
				st.OpenFolderInWorkspace(e.Path)
			} else {
				st.OpenDocumentFromUser(e.Path)
			}
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Group:        "lib-card",
				Width:        core.Pct(100),
				CornerRadius: core.Points(12 * s),
				FocusVisible: focusRing(cx),
				ShadowColor:  core.RGBA(0x000000, 0.35),
				ShadowOffset: core.Point{Y: 3},
				Animated:     cardAnim,
			}
		},
		Children: func() []core.Node {
			e := entryAt()
			if e != nil && e.IsDir {
				return []core.Node{folderCard(cx, st, entryAt, s, papers, folders)}
			}
			return []core.Node{libraryThumb(cx, st, entryAt, s)}
		}(),
	}

	return core.View{
		OnMouseEnter: enter,
		OnMouseLeave: leave,
		Style:        core.Style{Width: core.Pct(100)},
		Children: []core.Node{
			nsui.ContextMenu{
				Trigger:  cardButton,
				Children: libraryMenuChildren(cx, st, entryAt, folders),
			},
		},
	}
}

// libraryThumb draws a document card's sheet with its real miniature.
func libraryThumb(cx *core.Scope, st *AppState, entryAt func() *workspace.Entry, s core.Points) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Width:        core.Pct(100),
				AspectRatio:  libCardAspect,
				CornerRadius: core.Points(12 * s),
				BorderCurve:  core.BorderCurveContinuous,
				BorderWidth:  1,
				BorderColor:  colors.Border(),
				Background:   colors.Surface(),
				Overflow:     core.Hidden,
				Position:     core.Relative,
				Transition:   hoverTransition,
				GroupStyle:   &core.GroupStyle{Hover: &core.Style{BorderColor: nsui.Alpha(colors.Text(), 0.24)}},
			}
		},
		Children: []core.Node{documentSheet(cx, st, entryAt, s)},
	}
}

func libraryNameText(cx *core.Scope, entryAt func() *workspace.Entry, s core.Points) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.Text{
		MaxLines: 1,
		ContentFunc: func() string {
			if e := entryAt(); e != nil {
				return e.DisplayName
			}
			return ""
		},
		StyleFunc: func() core.Style {
			return core.Style{
				FontSize:   core.Points(15 * s),
				FontWeight: core.FontWeightMedium,
				Color:      colors.Text(),
			}
		},
	}
}

func libraryMetaText(cx *core.Scope, entryAt func() *workspace.Entry, s core.Points) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.Text{
		MaxLines: 1,
		ContentFunc: func() string {
			e := entryAt()
			if e == nil {
				return ""
			}
			if e.IsDir {
				return locales.For(cx).FolderDocCount(e.MarkdownCount)
			}
			return formatLibraryDate(e.ModTime)
		},
		StyleFunc: func() core.Style {
			return core.Style{
				FontSize:    core.Points(12 * s),
				FontVariant: core.FontTabularNums,
				Color:       colors.Faint(),
			}
		},
	}
}

// documentSheet renders the document's first blocks as a miniature page,
// fading its bottom into the card so the title below stays legible.
func documentSheet(cx *core.Scope, st *AppState, entryAt func() *workspace.Entry, s core.Points) core.Node {
	colors := nsui.ColorsOf(cx)
	return core.View{
		Style: core.Style{
			Width:    core.Pct(100),
			Height:   core.Pct(100),
			Padding:  core.All(core.Points(14 * s)),
			Overflow: core.Hidden,
			Position: core.Relative,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{FlexGrow: 1, Overflow: core.Hidden},
				Children: []core.Node{
					documentThumbText(cx, st, entryAt, s),
				},
			},
			core.View{
				Style: core.Style{
					Position: core.Absolute,
					Left:     core.Pt(0),
					Right:    core.Pt(0),
					Bottom:   core.Pt(0),
					Height:   core.Pt(110 * s),
					Gradients: []core.Gradient{
						core.LinearGradient(180,
							nsui.Alpha(colors.Surface(), 0),
							nsui.Alpha(colors.Surface(), 0.9),
							nsui.Alpha(colors.Surface(), 1)),
					},
				},
			},
			core.View{
				Style: core.Style{
					Position: core.Absolute,
					Left:     core.Pt(16 * s),
					Right:    core.Pt(16 * s),
					Bottom:   core.Pt(14 * s),
					Gap:      core.Points(2 * s),
				},
				Children: []core.Node{
					libraryNameText(cx, entryAt, s),
					libraryMetaText(cx, entryAt, s),
				},
			},
		},
	}
}

// The folder's two painted layers, traced from Quiet.md's folder_card.rs
// (back_plate and glass) in a 257x310 box: a plate whose top-left tab rises
// into a slanted shoulder, and a front whose top steps down from a raised
// left part, with 18pt corners.
const (
	folderPlateSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="257" height="310" viewBox="0 0 257 310"><path fill="currentColor" d="M0 292V18Q0 0 18 0H80.8L116.8 18.6H239Q257 18.6 257 36.6V292Q257 310 239 310H18Q0 310 0 292Z"/></svg>`
)

// folderFrontSVG is the glass front: its top steps down from a raised left
// part, the sheet below showing through near the top (78%) and the cover
// becoming opaque where the title sits (97% by 42% of its height). The edge
// keeps the white cover apart from the white sheet behind it.
func folderFrontSVG(fill, edge string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" width="257" height="310" viewBox="0 0 257 310"><defs><linearGradient id="glass" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="` + fill + `" stop-opacity="0.68"/><stop offset="0.42" stop-color="` + fill + `" stop-opacity="0.97"/><stop offset="1" stop-color="` + fill + `" stop-opacity="1"/></linearGradient></defs><path fill="url(#glass)" stroke="` + edge + `" stroke-opacity="0.7" stroke-width="1" d="M0 200.9Q0 182.9 18 182.9H97.1L139.1 192.2H239Q257 192.2 257 210.2V292Q257 310 239 310H18Q0 310 0 292Z"/></svg>`
}

var (
	folderSVGOnce sync.Once
	folderPlate   *core.SVG
	folderFronts  sync.Map // "#rrggbb/#rrggbb" → *core.SVG
)

func colorHex(c core.Color) string {
	r, g, b, _ := c.Components()
	return fmt.Sprintf("#%02x%02x%02x", uint8(r*255+0.5), uint8(g*255+0.5), uint8(b*255+0.5))
}

func folderShapes(front, edge core.Color) (*core.SVG, *core.SVG) {
	folderSVGOnce.Do(func() {
		folderPlate = core.MustParseSVG([]byte(folderPlateSVG))
	})
	key := colorHex(front) + "/" + colorHex(edge)
	if v, ok := folderFronts.Load(key); ok {
		return folderPlate, v.(*core.SVG)
	}
	svg := core.MustParseSVG([]byte(folderFrontSVG(colorHex(front), colorHex(edge))))
	folderFronts.Store(key, svg)
	return folderPlate, svg
}

// folderCard is the folder: a slanted plate, up to two sheets peeking out,
// and a front carrying the title and its actions.
func folderCard(cx *core.Scope, st *AppState, entryAt func() *workspace.Entry, s core.Points, papers [3]*core.AnimatedValue, folders []*workspace.Entry) core.Node {
	colors := nsui.ColorsOf(cx)
	plate, front := folderShapes(colors.Surface(), nsui.Mix(colors.Surface(), colors.Text(), 0.12))
	// SVG layers need a pixel height: percentages of an aspect-only box do not
	// resolve for canvases, which drew the shapes at half the card's height.
	width := core.NewSignal(cx, core.Points(libBaseCard))
	height := func() core.Points { return width.Get() * 6 / 5 }
	svgStyle := func(color core.Color) core.Style {
		w := width.Get()
		return core.Style{
			Position: core.Absolute,
			Left:     core.Pt(0),
			Top:      core.Pt(0),
			Width:    core.Pt(w),
			Height:   core.Pt(height()),
			Color:    color,
		}
	}
	return core.View{
		OnLayout: func(b core.Bounds) {
			if w := core.Points(b.Size.Width); w > 1 && w != width.GetUntracked() {
				width.Set(w)
			}
		},
		StyleFunc: func() core.Style {
			return core.Style{Width: core.Pct(100), Height: core.Pt(height()), Position: core.Relative}
		},
		Children: []core.Node{
			core.SVGView{
				SVG:       plate,
				StyleFunc: func() core.Style { return svgStyle(nsui.Mix(colors.Surface(), colors.Text(), 0.105)) },
			},
			core.View{
				Style: core.Style{
					Position:     core.Absolute,
					Left:         core.Pt(0),
					Top:          core.Pt(0),
					Right:        core.Pt(0),
					Bottom:       core.Pt(0),
					Overflow:     core.Hidden,
					CornerRadius: core.Points(16 * s),
				},
				Children: []core.Node{folderSheets(cx, st, entryAt(), s, papers)},
			},
			core.SVGView{
				SVG:       front,
				StyleFunc: func() core.Style { return svgStyle(colors.Surface()) },
			},
			core.View{
				Style: core.Style{
					Position:   core.Absolute,
					Left:       core.Pt(18 * s),
					Right:      core.Pt(16 * s),
					Bottom:     core.Pt(14 * s),
					Direction:  core.Row,
					AlignItems: core.AlignEnd,
					Gap:        core.Points(8 * s),
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0), Gap: core.Points(2 * s)},
						Children: []core.Node{
							libraryNameText(cx, entryAt, s),
							libraryMetaText(cx, entryAt, s),
						},
					},
					core.View{
						Style: core.Style{
							Direction: core.Row,
							Gap:       core.Points(6 * s),
							Animated: &core.AnimatedStyle{
								Opacity: core.Mul(papers[0], core.Constant(1)),
							},
						},
						Children: []core.Node{
							folderActionButton(cx, s, lucide.Plus, "library-folder-new", func() {
								if cur := entryAt(); cur != nil {
									st.OpenPromptNewFile(cur.Path)
								}
							}),
							nsui.ContextMenu{
								Trigger:  folderActionButton(cx, s, lucide.Ellipsis, "library-folder-more", nil),
								Children: libraryMenuChildren(cx, st, entryAt, folders),
							},
						},
					},
				},
			},
		},
	}
}

func folderActionButton(cx *core.Scope, s core.Points, icon func() *core.SVG, testID string, onPress func()) base.Button {
	colors := nsui.ColorsOf(cx)
	return base.Button{
		TestID: testID,
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Width:          core.Pt(30 * s),
				Height:         core.Pt(30 * s),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				CornerRadius:   15 * s,
				Background:     colors.Surface(),
				BorderWidth:    1,
				BorderColor:    colors.Line(),
				Hover:          &core.Style{Background: colors.Hover()},
				Active:         &core.Style{Background: colors.Pressed()},
				FocusVisible:   focusRing(cx),
				Transition:     hoverTransition,
			}
		},
		Children: []core.Node{
			core.Icon{
				SVG: icon(),
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(16 * s), Height: core.Pt(16 * s), Color: colors.Muted()}
				},
			},
		},
	}
}

// folderSheets frees the first two documents from under the folder cover:
// one sheet for one item, two sheets for two or more. The front sheet carries
// the first document's real miniature; the back one shows a faint face.
func folderSheets(cx *core.Scope, st *AppState, folder *workspace.Entry, s core.Points, papers [3]*core.AnimatedValue) core.Node {
	colors := nsui.ColorsOf(cx)
	docs := documentEntries(folder, 2)
	if len(docs) == 0 {
		return core.View{}
	}
	sheet := func(v *core.AnimatedValue, left, top, rot, rise, turn core.Points, body core.Node) core.Node {
		return core.View{
			StyleFunc: func() core.Style {
				return core.Style{
					Position:     core.Absolute,
					Left:         core.Pct(float32(left)),
					Top:          core.Pct(float32(top)),
					Width:        core.Pct(84),
					Height:       core.Pct(80),
					Background:   colors.Surface(),
					BorderWidth:  1,
					BorderColor:  colors.Line(),
					CornerRadius: core.Points(10 * s),
					Overflow:     core.Hidden,
					Padding:      core.All(core.Points(12 * s)),
					ShadowColor:  nsui.Alpha(colors.Text(), 0.08),
					ShadowOffset: core.Point{Y: 2},
					ShadowRadius: 8,
					Animated: &core.AnimatedStyle{
						TranslateY: core.Mul(v, core.Constant(-rise)),
						Rotate:     core.Add(core.Constant(rot), core.Mul(v, core.Constant(turn))),
					},
				}
			},
			Children: []core.Node{body},
		}
	}
	nodes := make([]core.Node, 0, 2)
	if len(docs) > 1 {
		nodes = append(nodes, sheet(papers[1], 11, 11, 2.5, 9, 1.5, sheetSketch(cx, s)))
	}
	nodes = append(nodes, sheet(papers[0], 8, 13.4, 0, 6, 0,
		documentThumbText(cx, st, func() *workspace.Entry { return docs[0] }, s)))
	return core.View{
		Style:    core.Style{Width: core.Pct(100), Height: core.Pct(100), Position: core.Relative},
		Children: nodes,
	}
}

// sheetSketch is the faint face of a sheet behind the front one.
func sheetSketch(cx *core.Scope, s core.Points) core.Node {
	colors := nsui.ColorsOf(cx)
	bar := func(fraction float64) core.Node {
		return core.View{
			Style: core.Style{
				Height:       core.Pt(2 * s),
				Width:        core.Pct(float32(fraction)),
				CornerRadius: core.Points(2 * s),
				Background:   colors.Line(),
			},
		}
	}
	return core.View{
		Style: core.Style{Padding: core.All(core.Points(12 * s)), Gap: core.Points(5 * s), Overflow: core.Hidden},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Height:       core.Pt(4 * s),
					Width:        core.Pct(60),
					CornerRadius: core.Points(2 * s),
					Background:   nsui.Alpha(colors.Text(), 0.18),
				},
			},
			bar(86), bar(78), bar(64), bar(72),
		},
	}
}

// documentThumbText renders the parsed head with a type scale sized to the
// card, falling back to a skeleton until the head read lands.
func documentThumbText(cx *core.Scope, st *AppState, entryAt func() *workspace.Entry, s core.Points) core.Node {
	colors := nsui.ColorsOf(cx)
	e := entryAt()
	if e == nil {
		return core.View{}
	}
	doc, ok := st.ThumbFor(e)
	if !ok {
		return thumbSkeleton(cx, s)
	}
	body := core.Points(5.2 * s)
	line := core.Points(7.6 * s)
	code := core.Points(4.4 * s)
	codeLine := core.Points(6.4 * s)
	return nsui.TextView{
		TestID:     "library-thumb",
		Document:   doc,
		Selectable: false,
		OpenLinks:  false,
		StyleOf: func(p textview.Part) core.Style {
			switch p {
			case textview.PartRoot:
				return core.Style{FontSize: body, LineHeight: line, Color: colors.Text(), Gap: core.Points(4 * s)}
			case textview.PartParagraph:
				return core.Style{FontSize: body, LineHeight: line}
			case textview.PartHeading:
				return core.Style{FontSize: core.Points(6 * s), LineHeight: core.Points(8 * s), FontWeight: core.FontWeightSemibold, Color: colors.Text(), Margin: core.Edges{Top: 3 * s, Bottom: 1 * s}}
			case textview.PartHeading1:
				return core.Style{FontSize: core.Points(6.8 * s), LineHeight: core.Points(9 * s), FontWeight: core.FontWeightSemibold, Color: colors.Text(), Margin: core.Edges{Top: 3 * s, Bottom: 1 * s}}
			case textview.PartHeading2:
				return core.Style{FontSize: core.Points(6.1 * s), LineHeight: core.Points(8.2 * s), FontWeight: core.FontWeightSemibold, Color: colors.Text(), Margin: core.Edges{Top: 2 * s, Bottom: 1 * s}}
			case textview.PartHeading3:
				return core.Style{FontSize: core.Points(5.6 * s), LineHeight: core.Points(7.8 * s), FontWeight: core.FontWeightSemibold, Color: colors.Text(), Margin: core.Edges{Top: 2 * s}}
			case textview.PartCodeBlock:
				return core.Style{Background: colors.Inset(), CornerRadius: core.Points(2 * s), Padding: core.All(core.Points(3 * s))}
			case textview.PartCodeBlockCode, textview.PartCode:
				return core.Style{FontSize: code, LineHeight: codeLine, FontFamily: core.FontMonospace, Color: colors.Code()}
			case textview.PartLink:
				return core.Style{Color: LinkColor(cx), TextDecoration: core.TextDecorationUnderline}
			case textview.PartBlockquote:
				return core.Style{Borders: core.Edges{Left: 1.5}, BorderColors: core.EdgeColors{Left: colors.FieldBorder()}, Color: colors.Muted(), Padding: core.Edges{Left: core.Points(4 * s)}}
			case textview.PartTable:
				return core.Style{Gap: 0, Borders: core.Edges{Top: 1, Bottom: 1, Left: 1, Right: 1}, BorderColor: colors.Line()}
			case textview.PartTableCell:
				return core.Style{FontSize: code, LineHeight: codeLine, Padding: core.Symmetric(1*s, 2*s), BorderColor: colors.Line(), Borders: core.Edges{Bottom: 1, Right: 1}}
			case textview.PartTableHeaderCell:
				return core.Style{FontSize: code, LineHeight: codeLine, FontWeight: core.FontWeightMedium, Padding: core.Symmetric(1*s, 2*s), BorderColor: colors.Line(), Borders: core.Edges{Bottom: 1, Right: 1}}
			case textview.PartRule:
				return core.Style{Background: colors.Line(), Height: core.Pt(1), Margin: core.Symmetric(3*s, 0)}
			case textview.PartImage:
				return core.Style{Height: core.Pt(54 * s), AlignSelf: core.AlignStretch}
			default:
				return core.Style{}
			}
		},
		RenderImage: func(cx *core.Scope, im textview.Image) core.Node {
			return core.Image{
				Source:     core.Src(resolveThumbAsset(e.Path, im.Src)),
				Label:      im.Alt,
				ResizeMode: core.Cover,
				Style: core.Style{
					Width:        core.Pct(100),
					Height:       core.Pt(54 * s),
					CornerRadius: core.Points(2 * s),
					Background:   colors.Inset(),
					Margin:       core.Symmetric(2*s, 0),
				},
			}
		},
	}
}

// thumbSkeleton holds the card's shape while the head read is in flight.
func thumbSkeleton(cx *core.Scope, s core.Points) core.Node {
	colors := nsui.ColorsOf(cx)
	bar := func(width float64, height core.Points, alpha float32) core.Node {
		return core.View{Style: core.Style{Width: core.Pct(float32(width)), Height: core.Pt(height * s), CornerRadius: core.Points(2 * s), Background: nsui.Alpha(colors.Text(), alpha)}}
	}
	return core.View{
		Style: core.Style{Width: core.Pct(100), Gap: core.Points(5 * s)},
		Children: []core.Node{
			bar(62, 6, 0.16),
			bar(96, 3, 0.08), bar(88, 3, 0.08), bar(94, 3, 0.08),
			bar(70, 3, 0.08), bar(90, 3, 0.08),
		},
	}
}

// documentEntries collects up to limit documents under e, preferring the
// folder's own documents over ones nested deeper.
func documentEntries(e *workspace.Entry, limit int) []*workspace.Entry {
	out := make([]*workspace.Entry, 0, limit)
	if e == nil {
		return out
	}
	for _, c := range e.Children {
		if len(out) >= limit {
			return out
		}
		if c != nil && !c.IsDir {
			out = append(out, c)
		}
	}
	var walk func(*workspace.Entry)
	walk = func(n *workspace.Entry) {
		for _, c := range n.Children {
			if len(out) >= limit {
				return
			}
			if c == nil {
				continue
			}
			if c.IsDir {
				walk(c)
				continue
			}
			out = append(out, c)
		}
	}
	for _, c := range e.Children {
		if len(out) >= limit {
			return out
		}
		if c != nil && c.IsDir {
			walk(c)
		}
	}
	return out
}

// resolveThumbAsset turns a document-relative picture path into a local one,
// without the app's current-document base.
func resolveThumbAsset(docPath, src string) string {
	src = strings.TrimSpace(src)
	if src == "" || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "asset:") {
		return src
	}
	lower := strings.ToLower(src)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "file:") {
		return src
	}
	if i := strings.IndexAny(src, "?#"); i >= 0 {
		src = src[:i]
	}
	if filepath.IsAbs(src) {
		return filepath.Clean(src)
	}
	return filepath.Clean(filepath.Join(filepath.Dir(docPath), filepath.FromSlash(src)))
}

func formatLibraryDate(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	now := time.Now()
	y, m, d := t.Date()
	ny, nm, nd := now.Date()
	if y == ny && m == nm && d == nd {
		return t.Format("15:04")
	}
	if y == ny {
		return fmt.Sprintf("%d月%d日 %s", int(m), d, t.Format("15:04"))
	}
	return t.Format("2006年1月2日")
}

// libraryMenuChildren is the card and row menu shared by both layouts.
func libraryMenuChildren(cx *core.Scope, st *AppState, entryAt func() *workspace.Entry, folders []*workspace.Entry) []core.Node {
	e := entryAt()
	if e == nil {
		return nil
	}
	src := e.Path
	isDir := e.IsDir
	openNew := func() {
		url := "file:///" + filepath.ToSlash(src)
		st.CX.OpenURL(url, func(ok bool) {
			if ok {
				return
			}
			if isDir {
				st.OpenFolderInWorkspace(src)
			} else {
				st.OpenDocumentFromUser(src)
			}
		})
	}
	var moveChildren []core.Node
	for _, dir := range folders {
		if len(moveChildren) >= 24 {
			// shortcut: the submenu holds a page of folders; a full tree
			// picker can replace it when the library grows huge.
			break
		}
		if underPath(dir.Path, src) {
			continue
		}
		target := dir
		moveChildren = append(moveChildren, nsui.MenuItem{
			Text:     target.DisplayName,
			Icon:     lucide.Folder,
			OnSelect: func() { st.MoveEntryTo(src, target.Path) },
		})
	}
	pinText := func() string {
		if st.IsPinned(src) {
			return locales.UnpinEntry(cx)
		}
		return locales.PinToTop(cx)
	}

	var out []core.Node
	if isDir {
		out = append(out, nsui.MenuItem{
			TextFunc: func() string { return locales.NewChildDoc(cx) },
			Icon:     lucide.FilePlus,
			OnSelect: func() { st.OpenPromptNewFile(src) },
		})
	}
	out = append(out,
		nsui.MenuItem{
			TextFunc: func() string { return locales.OpenInNewWindow(cx) },
			Icon:     lucide.SquareArrowOutUpRight,
			OnSelect: openNew,
		},
		nsui.MenuSeparator{},
		nsui.MenuItem{
			TextFunc: func() string { return locales.DuplicateEntry(cx) },
			Icon:     lucide.Copy,
			OnSelect: func() { st.DuplicateEntry(src) },
		},
		nsui.Submenu{
			Text:     locales.MoveTo(cx),
			Back:     locales.BackToParent(cx),
			Children: moveChildren,
		},
		nsui.MenuItem{
			TextFunc: func() string { return locales.RevealInExplorer(cx) },
			Icon:     lucide.FolderOpen,
			OnSelect: func() {
				if desktop.IsAvailable(cx) {
					desktop.RevealFile(cx, src, nil)
				}
			},
		},
		nsui.MenuSeparator{},
		nsui.MenuItem{
			TextFunc: pinText,
			Icon:     lucide.Pin,
			OnSelect: func() { st.TogglePin(src) },
		},
		nsui.MenuItem{
			TextFunc: func() string { return locales.RenameFile(cx) },
			Icon:     lucide.Pencil,
			OnSelect: func() { st.OpenPromptRename(src) },
		},
		nsui.MenuSeparator{},
		nsui.MenuItem{
			TextFunc: func() string { return locales.DeleteFile(cx) },
			Icon:     lucide.Trash,
			Variant:  nsui.MenuItemDanger,
			OnSelect: func() { st.DeleteTarget.Set(src) },
		},
	)
	return out
}

// libraryLayoutMenu switches grid/list and the persisted order.
func libraryLayoutMenu(cx *core.Scope, st *AppState) core.Node {
	colors := nsui.ColorsOf(cx)
	setView := func(v string) {
		st.UpdateSettings(func(s *session.Settings) { s.LibraryView = v })
	}
	setSort := func(v string) {
		st.UpdateSettings(func(s *session.Settings) { s.LibrarySort = v })
	}
	sortItem := func(testID string, label func() string, key string) core.Node {
		return nsui.MenuItem{
			TestID:   testID,
			TextFunc: label,
			Icon:     lucide.ArrowDownUp,
			Checked:  func() bool { return st.Settings.Get().LibrarySort == key },
			OnSelect: func() { setSort(key) },
		}
	}
	return nsui.Menu{
		TestID:    "library-layout-menu",
		LabelFunc: func() string { return locales.LibraryLayout(cx) },
		Trigger: nsui.Button{
			Variant:  nsui.ButtonGhost,
			Icon:     lucide.LayoutGrid,
			IconSize: iconStandard,
			Side:     32,
			Tint:     colors.Muted,
		},
		Children: []core.Node{
			nsui.MenuLabel{Text: locales.LibraryLayout(cx)},
			nsui.MenuItem{
				TestID:   "library-view-grid",
				TextFunc: func() string { return locales.LibraryGrid(cx) },
				Icon:     lucide.LayoutGrid,
				Checked:  func() bool { return st.Settings.Get().LibraryView != "list" },
				OnSelect: func() { setView("grid") },
			},
			nsui.MenuItem{
				TestID:   "library-view-list",
				TextFunc: func() string { return locales.LibraryList(cx) },
				Icon:     lucide.List,
				Checked:  func() bool { return st.Settings.Get().LibraryView == "list" },
				OnSelect: func() { setView("list") },
			},
			nsui.MenuSeparator{},
			nsui.MenuLabel{Text: locales.LibrarySort(cx)},
			sortItem("library-sort-manual", func() string { return locales.SortManual(cx) }, "manual"),
			sortItem("library-sort-visited", func() string { return locales.SortVisited(cx) }, "visited"),
			sortItem("library-sort-modified", func() string { return locales.SortModified(cx) }, "modified"),
			sortItem("library-sort-created", func() string { return locales.SortCreated(cx) }, "created"),
			sortItem("library-sort-title", func() string { return locales.SortTitle(cx) }, "title"),
			nsui.MenuSeparator{},
			nsui.MenuItem{
				TestID:   "library-folders-first",
				TextFunc: func() string { return locales.FoldersFirst(cx) },
				Icon:     lucide.Folder,
				Checked:  func() bool { return st.Settings.Get().LibraryFoldersFirst },
				OnSelect: func() {
					st.UpdateSettings(func(s *session.Settings) { s.LibraryFoldersFirst = !s.LibraryFoldersFirst })
				},
			},
		},
	}
}

// libraryList shows the same entries as a table with four columns.
func libraryList(cx *core.Scope, st *AppState, entries *core.Memo[[]*workspace.Entry], folders []*workspace.Entry) core.Node {
	colors := nsui.ColorsOf(cx)
	headerStyle := core.Style{
		FontSize:   12,
		Color:      colors.Muted(),
		FontWeight: core.FontWeightMedium,
	}
	column := func(label string) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(140), FlexShrink: core.Shrink(0)},
			Children: []core.Node{
				core.Text{Content: label, MaxLines: 1, Style: headerStyle},
			},
		}
	}
	return core.View{
		TestID: "library-list",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinHeight:  core.Pt(0),
			Padding:    core.Symmetric(0, 32),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:   core.Row,
					AlignItems:  core.AlignCenter,
					Height:      core.Pt(36),
					Padding:     core.Symmetric(0, 10),
					Gap:         12,
					Borders:     core.Edges{Bottom: 1},
					BorderColor: colors.Line(),
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{FlexGrow: 1, MinWidth: core.Pt(0)},
						Children: []core.Node{
							core.Text{Content: locales.ColumnTitle(cx), MaxLines: 1, Style: headerStyle},
						},
					},
					column(locales.ColumnModified(cx)),
					column(locales.ColumnCreated(cx)),
					column(locales.ColumnVisited(cx)),
				},
			},
			core.List{
				TestID:        "library-list-rows",
				EstimatedSize: 48,
				Count:         func() int { return len(entries.Get()) },
				Key:           func(i int) any { return i },
				Empty:         libraryEmpty(cx, st),
				Footer:        core.View{Style: core.Style{Height: core.Pt(32), FlexShrink: core.Shrink(0)}},
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
				},
				Row: func(cx *core.Scope, row core.ListRow) core.Node {
					return libraryListRow(cx, st, entries, folders, row.Index())
				},
			},
		},
	}
}

func libraryListRow(cx *core.Scope, st *AppState, entries *core.Memo[[]*workspace.Entry], folders []*workspace.Entry, index int) core.Node {
	colors := nsui.ColorsOf(cx)
	entryAt := func() *workspace.Entry {
		list := entries.Get()
		if index < 0 || index >= len(list) {
			return nil
		}
		return list[index]
	}
	e := entryAt()
	if e == nil {
		return core.View{}
	}
	selected := func() bool {
		cur := entryAt()
		if cur == nil {
			return false
		}
		if cur.IsDir {
			return strings.EqualFold(filepath.Clean(st.CurrentFolder.Get()), filepath.Clean(cur.Path))
		}
		doc := st.Doc.Get()
		return doc != nil && strings.EqualFold(filepath.Clean(doc.Path), filepath.Clean(cur.Path))
	}
	visited := "—"
	sess := st.Session.Get()
	if at, ok := sess.DocumentOpened(e.Path); ok && at > 0 {
		visited = formatLibraryDate(time.Unix(at, 0))
	}
	timeCell := func(value string) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(140), FlexShrink: core.Shrink(0)},
			Children: []core.Node{
				core.Text{
					Content:  value,
					MaxLines: 1,
					Style:    core.Style{FontSize: 12, Color: colors.Faint(), FontVariant: core.FontTabularNums},
				},
			},
		}
	}
	icon := lucide.FileText
	if e.IsDir {
		icon = lucide.Folder
	}
	rowButton := base.Button{
		TestID: "library-row",
		OnPress: func(core.PressEvent) {
			cur := entryAt()
			if cur == nil {
				return
			}
			if cur.IsDir {
				st.OpenFolderInWorkspace(cur.Path)
			} else {
				st.OpenDocumentFromUser(cur.Path)
			}
		},
		StyleFunc: func() core.Style {
			s := core.Style{
				Group:        "library-row",
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Width:        core.Pct(100),
				Height:       core.Pt(48),
				Padding:      core.Symmetric(0, 10),
				Gap:          12,
				CornerRadius: 8,
				Hover:        &core.Style{Background: colors.Hover()},
				Active:       &core.Style{Background: colors.Pressed()},
				FocusVisible: focusRing(cx),
				Transition:   hoverTransition,
				Borders:      core.Edges{Bottom: 1},
				BorderColor:  colors.Line(),
			}
			if selected() {
				s.Background = nsui.Alpha(colors.Text(), 0.05)
			}
			return s
		},
		Children: []core.Node{
			core.Icon{
				SVG: icon(),
				StyleFunc: func() core.Style {
					return core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: colors.Muted(), FlexShrink: core.Shrink(0)}
				},
			},
			core.View{
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Text{
						Content:  e.DisplayName,
						MaxLines: 1,
						Style:    core.Style{FontSize: 13, Color: colors.Text()},
					},
				},
			},
			timeCell(formatLibraryDate(e.ModTime)),
			timeCell(formatLibraryDate(e.CreatedAt)),
			timeCell(visited),
		},
	}
	return nsui.ContextMenu{
		Trigger:  rowButton,
		Children: libraryMenuChildren(cx, st, entryAt, folders),
	}
}
