package ui

import (
	"strconv"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	nsui "github.com/nsgo-dev/nsgo/ui"
)

var dropdownEnterTransition = core.Transition{
	Duration:   160 * time.Millisecond,
	Easing:     core.EaseOut,
	Properties: core.TransitionOpacity | core.TransitionTransform,
}

var chevronRotateTransition = core.Transition{
	Duration:   150 * time.Millisecond,
	Easing:     core.EaseOut,
	Properties: core.TransitionTransform,
}

// selectField renders a settings dropdown that always slides downward from
// below its trigger box (never covering the trigger) with explicit vertical
// spacing between option rows so adjacent selected and hovered highlights stay
// visually distinct.
type selectField[T comparable] struct {
	TestID      string
	Label       string
	Placeholder string
	Value       func() T
	OnChange    func(T)
	Options     []nsui.Option[T]
	Width       core.Points
}

func (s selectField[T]) Render(cx *core.Scope) core.Node {
	colors := nsui.ColorsOf(cx)
	open := core.NewSignal(cx, false)

	defaultWidth := s.Width
	if defaultWidth <= 0 {
		defaultWidth = 160
	}
	triggerWidth := core.NewSignal(cx, defaultWidth)

	chosenLabel := func() string {
		if s.Value != nil {
			cur := s.Value()
			for _, o := range s.Options {
				if o.Value == cur {
					return o.Label
				}
			}
		}
		return s.Placeholder
	}

	hasValue := func() bool {
		if s.Value == nil {
			return false
		}
		cur := s.Value()
		for _, o := range s.Options {
			if o.Value == cur {
				return true
			}
		}
		return false
	}

	triggerFace := core.View{
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          6,
			Width:        core.Pt(defaultWidth),
			Height:       core.Pt(nsui.ButtonHeight),
			Padding:      core.Edges{Left: 10, Right: 8},
			CornerRadius: nsui.RadiusControl,
			BorderCurve:  core.BorderCurveContinuous,
			BorderWidth:  1,
			Transition:   hoverTransition,
		},
		StyleFunc: func() core.Style {
			border := colors.FieldBorder()
			if open.Get() {
				border = colors.Accent()
			}
			return core.Style{
				Background:  colors.Surface(),
				BorderColor: border,
				GroupStyle: &core.GroupStyle{
					Hover:  &core.Style{Background: colors.Hover()},
					Active: &core.Style{Background: colors.Pressed()},
				},
			}
		},
		Children: []core.Node{
			core.Text{
				MaxLines:    1,
				ContentFunc: chosenLabel,
				Style:       nsui.TypeBody.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}),
				StyleFunc: func() core.Style {
					if hasValue() {
						return core.Style{Color: colors.Text()}
					}
					return core.Style{Color: colors.Faint()}
				},
			},
			core.Icon{
				SVG: lucide.ChevronDown(),
				StyleFunc: func() core.Style {
					rot := float32(0)
					if open.Get() {
						rot = 180
					}
					return core.Style{
						Width:      core.Pt(14),
						Height:     core.Pt(14),
						Color:      colors.Muted(),
						FlexShrink: core.Shrink(0),
						Transform:  core.Transform{Rotate: rot},
						Transition: chevronRotateTransition,
					}
				},
			},
		},
	}

	optionNodes := make([]core.Node, 0, len(s.Options))
	for i, opt := range s.Options {
		o := opt
		optID := ""
		if s.TestID != "" {
			optID = s.TestID + "-" + strconv.Itoa(i)
		}
		isSelected := func() bool {
			return s.Value != nil && s.Value() == o.Value
		}
		optionNodes = append(optionNodes, base.Button{
			TestID:   optID,
			Label:    o.Label,
			Selected: isSelected,
			OnPress: func(core.PressEvent) {
				if s.OnChange != nil {
					s.OnChange(o.Value)
				}
				open.Set(false)
			},
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Width:        core.Pct(100),
				MinHeight:    core.Pt(28),
				Padding:      core.Symmetric(0, 8),
				Gap:          6,
				CornerRadius: nsui.RadiusControl - 2,
				Transition:   hoverTransition,
			},
			StyleFunc: func() core.Style {
				bg := core.Color(0)
				if isSelected() {
					bg = nsui.Alpha(colors.Text(), 0.08)
				}
				return core.Style{
					Background:   bg,
					Hover:        &core.Style{Background: colors.Hover()},
					Active:       &core.Style{Background: colors.Pressed()},
					FocusVisible: focusRing(cx),
				}
			},
			Children: []core.Node{
				core.Text{
					Content:  o.Label,
					MaxLines: 1,
					Style:    nsui.TypeBody.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}),
					StyleFunc: func() core.Style {
						w := core.FontWeightNormal
						if isSelected() {
							w = core.FontWeightMedium
						}
						return core.Style{
							Color:      colors.Text(),
							FontWeight: w,
						}
					},
				},
				core.Show{
					When: isSelected,
					Then: func(*core.Scope) core.Node {
						return core.Icon{
							SVG: lucide.Check(),
							StyleFunc: func() core.Style {
								return core.Style{
									Width:      core.Pt(13),
									Height:     core.Pt(13),
									Color:      colors.Muted(),
									FlexShrink: core.Shrink(0),
								}
							},
						}
					},
				},
			},
		})
	}

	popupID := ""
	if s.TestID != "" {
		popupID = s.TestID + "-popup"
	}

	return base.Popover{
		TestID:    s.TestID,
		Label:     s.Label,
		Open:      open.Get,
		Placement: core.PlaceBottom,
		Align:     core.AlignStart,
		Offset:    6,
		Margin:    8,
		OnOpenChange: func(next bool, _ base.Reason) {
			open.Set(next)
		},
		OnLayout: func(b core.Bounds) {
			if b.Size.Width > 0 {
				triggerWidth.Set(b.Size.Width)
			}
		},
		Style: core.Style{
			Group:        "button",
			CornerRadius: nsui.RadiusControl,
		},
		StyleFunc: func() core.Style {
			return core.Style{FocusVisible: nsui.FocusRing(cx, 2)}
		},
		Trigger: triggerFace,
		StartingStyle: core.Style{
			Opacity:   core.Alpha(0),
			Transform: core.Transform{TranslateY: -10},
		},
		PopupStyleFunc: func() core.Style {
			w := triggerWidth.Get()
			if w < defaultWidth {
				w = defaultWidth
			}
			return nsui.FinOf(cx).Menu().Over(core.Style{
				Width:        core.Pt(w),
				Padding:      core.All(4),
				CornerRadius: nsui.RadiusControl + 2,
				BorderWidth:  1,
				Color:        colors.Text(),
			}).Merge(core.Style{
				Transition: dropdownEnterTransition,
			})
		},
		Children: []core.Node{
			core.Scroll{
				Style: core.Style{
					MaxHeight:  core.Pt(312),
					FlexShrink: core.Shrink(1),
					MinHeight:  core.Pt(0),
				},
				Children: []core.Node{
					core.View{
						TestID: popupID,
						Style: core.Style{
							Gap: 2,
						},
						Children: optionNodes,
					},
				},
			},
		},
	}
}
