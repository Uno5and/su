// Adapted from Neinote_X kit/tabs.go (MIT / LobeHub). See LICENSE.lobe-mygo.
package components

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/theme"
)

// TabsVariant selects the visual indicator style for Tabs.
type TabsVariant int

const (
	TabsRounded TabsVariant = iota
	TabsSquare
	TabsPoint
)

// TabItem describes one tab entry in Tabs.
type TabItem struct {
	Label    string
	Icon     *ui.SVG
	Disabled bool
}

// TabsOptions configures Tabs.
type TabsOptions struct {
	Items    []TabItem
	Variant  TabsVariant
	Size     ControlSize
	Vertical bool
}

type tabsMatch struct{ selected *int }

var (
	tabSlide = 240 * time.Millisecond
	tabPress = ui.Animation{Duration: 120 * time.Millisecond, Ease: overlayEaseOut}
)

// Tabs renders animated accessible tabs backed by ui.TabsBase with a shared sliding indicator.
func Tabs(c *ui.Context, selected *int, p TabsOptions, panel func(i int)) ui.Element {
	tk := theme.TokensOf(c)
	height, padding, fontSize := float32(32), float32(12), float32(13)
	switch p.Size {
	case SizeSmall:
		height, padding, fontSize = 26, 10, 12
	case SizeLarge:
		height, padding, fontSize = 36, 16, 14
	}

	var root ui.Element
	if p.Vertical {
		root = ui.Row(c).AlignSelf(ui.Stretch).AlignItems(ui.Start)
	} else {
		root = ui.Column(c).AlignSelf(ui.Stretch)
	}
	slide := ui.ElementTransition{Duration: tabSlide, Ease: overlayEaseOut, Match: tabsMatch{selected}}
	root.Children(func() {
		tabs := ui.TabsBase(c, selected, len(p.Items))
		list := tabs.List.Gap(2)
		if p.Vertical {
			list.Column().AlignItems(ui.Stretch)
		} else {
			list.Row().AlignItems(ui.Center).AlignSelf(ui.Start)
		}
		switch p.Variant {
		case TabsRounded:
			list.Padding(3).Gap(4).Radius(tk.BorderRadiusLG).Background(tk.BgLayout)
			if p.Vertical {
				list.AlignSelf(ui.Stretch)
			}
		case TabsSquare:
			list.Gap(16)
			if p.Vertical {
				list.InsetShadow(-1, 0, 0, 0, tk.BorderSecondary)
			} else {
				list.InsetShadow(0, -1, 0, 0, tk.BorderSecondary)
			}
		}
		list.Children(func() {
			for i, it := range p.Items {
				tab := tabs.Tab(i).Disabled(it.Disabled).Gap(6).AlignItems(ui.Center).Justify(ui.Center).
					FontSize(fontSize).FontWeight(500).Shrink(0).
					Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Ease: overlayEaseOut, Colors: true})
				switch p.Variant {
				case TabsSquare:
					tab.PaddingY(8)
				case TabsPoint:
					tab.Padding(8, padding, 14, padding).Radius(tk.BorderRadius)
				default:
					tab.Height(height).PaddingX(padding).Radius(tk.BorderRadius)
				}
				fg := tk.TextSecondary
				switch {
				case it.Disabled:
					fg = tk.TextDisabled
					tab.Cursor(ui.CursorNotAllowed)
				case tab.Hovered():
					fg = tk.Text
					tab.Cursor(ui.CursorPointer)
				case i == *selected:
					fg = tk.Primary
					tab.Cursor(ui.CursorPointer)
				default:
					tab.Cursor(ui.CursorPointer)
				}
				pose := ui.Pose{}
				if tab.Pressed() && !it.Disabled {
					pose.Scale = 0.98
				}
				tab.TextColor(fg).AnimatePose(pose, tabPress)
				tab.Children(func() {
					if i == *selected {
						tabIndicator(c, tk, p.Variant, p.Vertical, slide)
					}
					if it.Icon != nil {
						ui.Icon(c, it.Icon).FontSize(fontSize + 2)
					}
					ui.Text(c, it.Label).SingleLine()
				})
			}
		})
		if panel != nil && *selected >= 0 && *selected < len(p.Items) {
			body := ui.Column(c.Key(*selected)).Grow(1).MinWidth(0)
			if p.Vertical {
				body.Padding(0, 0, 0, 12)
			} else {
				body.Padding(12, 0, 0, 0)
			}
			body.Children(func() { panel(*selected) })
		}
	})
	return root
}

func tabIndicator(c *ui.Context, tk *theme.Tokens, v TabsVariant, vertical bool, slide ui.ElementTransition) {
	ind := ui.Box(c).Absolute().ZIndex(-1).IgnoreInput(true).Transition(slide)
	switch v {
	case TabsSquare:
		ind.Background(tk.Primary)
		if vertical {
			ind.Top(0).Bottom(0).Right(0).Width(2)
		} else {
			ind.Left(0).Right(0).Bottom(0).Height(2)
		}
	case TabsPoint:
		ind.Size(5, 5).Radius(2.5).Background(tk.Primary).Bottom(6).LeftPercent(50).Margin(0, 0, 0, -2.5)
	default:
		ind.Top(0).Left(0).Right(0).Bottom(0).Radius(tk.BorderRadius).Background(tk.BgElevated)
		tooltipShadow(ind, tk)
	}
}
