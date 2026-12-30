// Overlay positioning, spring tooltips, and layered shadows adapted from Neinote_X kit/overlay.go (MIT).
package components

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/theme"
)

var overlayEaseOut = headless.DefaultEase

// OverlaySide selects which edge of the anchor an overlay attaches to.
type OverlaySide uint8

const (
	OverlayAbove OverlaySide = iota
	OverlayBelow
	OverlayLeft
	OverlayRight
)

// AttachOverlay attaches panel to anchor along side with a 6 DIP gap.
func AttachOverlay(panel, anchor ui.Element, side OverlaySide) {
	const gap = 6
	switch side {
	case OverlayBelow:
		panel.AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Margin(gap, 0, 0, 0)
	case OverlayLeft:
		panel.AttachTo(anchor, ui.AnchorLeft, ui.AnchorRight).Margin(0, gap, 0, 0)
	case OverlayRight:
		panel.AttachTo(anchor, ui.AnchorRight, ui.AnchorLeft).Margin(0, 0, 0, gap)
	default:
		panel.AttachTo(anchor, ui.AnchorTop, ui.AnchorBottom).Margin(0, 0, gap, 0)
	}
	panel.AttachedOrigin()
}

func overlayMotion(side OverlaySide, scale, distance float32) ui.Motion {
	motion := ui.Motion{Scale: scale, Flip: true}
	switch side {
	case OverlayBelow:
		motion.Y = -distance
	case OverlayLeft:
		motion.X = distance
	case OverlayRight:
		motion.X = -distance
	default:
		motion.Y = distance
	}
	return motion
}

// Tooltip attaches an animated spring tooltip to anchor.
func Tooltip(c *ui.Context, anchor ui.Element, title string, side OverlaySide) {
	if title == "" {
		return
	}
	tok := theme.TokensOf(c)
	anchor.Description(title)
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		AttachOverlay(tip, anchor, side)
		motion := overlayMotion(side, 0.97, 3)
		tip.Padding(4, 8).Radius(tok.BorderRadiusSM).MaxWidth(320).
			Background(tok.BgElevated).TextColor(tok.TextLabel).FontSize(tok.FontSizeSM).
			Transition(ui.ElementTransition{
				Animation:    &ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 662.88, Damping: 36.045}},
				ExitDuration: 100 * time.Millisecond, ExitEase: ui.CubicBezier(0.4, 0, 1, 1),
				Colors: true,
				Enter:  &motion,
				Exit:   &motion,
			})
		tooltipShadow(tip, tok)
		tip.Children(func() {
			ui.Row(c.Key(title)).Gap(6).Transition(ui.ElementTransition{
				Duration: 120 * time.Millisecond, Ease: overlayEaseOut, Enter: &ui.Motion{},
			}).Children(func() { ui.Text(c, title) })
		})
	})
}

func popupRing(tok *theme.Tokens) ui.Color {
	if tok.Dark {
		return ui.RGBA(255, 255, 255, 0.16)
	}
	return ui.RGBA(0, 0, 0, 0.06)
}

// StylePopup styles a floating popup panel with directional enter/exit motion and 5-layer shadow.
func StylePopup(panel ui.Element, tok *theme.Tokens, side OverlaySide) {
	motion := overlayMotion(side, 0.96, 6)
	panel.Radius(tok.BorderRadius).Background(tok.BgElevated).
		Transition(ui.ElementTransition{
			Duration: 150 * time.Millisecond, Ease: overlayEaseOut,
			ExitDuration: 75 * time.Millisecond, ExitEase: ui.CubicBezier(0.42, 0, 1, 1),
			Enter: &motion, Exit: &motion,
		})
	PopupShadow(panel, tok)
}

// PopupShadow applies a soft 5-layer elevation shadow and hairline ring to panel.
func PopupShadow(panel ui.Element, tok *theme.Tokens) {
	for _, shadow := range [...]struct{ y, blur, spread, light, dark float32 }{
		{17.5, 23.4, 0, 0.04, 0.06},
		{9.4, 12.5, 0, 0.03, 0.05},
		{5.25, 7, 0, 0.02, 0.03},
		{2.8, 3.7, -2, 0.01, 0.02},
		{1.2, 1.5, 0, 0.01, 0.02},
	} {
		alpha := shadow.light
		if tok.Dark {
			alpha = shadow.dark
		}
		panel.Shadow(0, shadow.y, shadow.blur, shadow.spread, ui.RGBA(0, 0, 0, alpha))
	}
	panel.Shadow(0, 0, 0, 1, popupRing(tok))
}

func tooltipShadow(element ui.Element, tok *theme.Tokens) {
	near, far := float32(0.04), float32(0.02)
	if tok.Dark {
		near, far = 0.06, 0.03
	}
	element.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, near)).
		Shadow(0, 2, 4, 0, ui.RGBA(0, 0, 0, far)).
		Shadow(0, 0, 0, 1, popupRing(tok))
}
