// Elevation surface helpers adapted from Neinote_X kit/surface.go (MIT).
package components

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/theme"
)

var outlinedSurfaceTransition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     overlayEaseOut,
	Colors:   true,
}

// OutlinedSurface draws a bordered container using the active semantic Tokens.
func OutlinedSurface(c *ui.Context, clickable bool) ui.Element {
	tok := theme.TokensOf(c)
	surface := newSurface(c, tok, clickable)
	border := tok.BorderSecondary
	if clickable && surface.Hovered() {
		border = tok.Border
	}
	return surface.Border(1, border).Background(tok.BgContainer)
}

// FilledSurface draws a neutral tinted container using the active semantic Tokens.
func FilledSurface(c *ui.Context, clickable bool) ui.Element {
	tok := theme.TokensOf(c)
	surface := newSurface(c, tok, clickable)
	background := tok.FillTertiary
	if clickable && surface.Hovered() {
		background = tok.FillSecondary
	}
	return surface.Background(background)
}

func newSurface(c *ui.Context, tok *theme.Tokens, clickable bool) ui.Element {
	var surface ui.Element
	if clickable {
		surface = ui.ButtonBase(c).Column().AlignItems(ui.Stretch).Justify(ui.Start).Cursor(ui.CursorPointer)
	} else {
		surface = ui.Box(c)
	}
	return surface.Radius(tok.BorderRadius).Transition(outlinedSurfaceTransition)
}

// HorizontalDivider draws a one-DIP line across its parent using semantic BorderSecondary.
func HorizontalDivider(c *ui.Context) ui.Element {
	return ui.Box(c).Shrink(0).Height(1).AlignSelf(ui.Stretch).Background(theme.TokensOf(c).BorderSecondary)
}

// RaisedSurface draws a non-interactive outlined container with layered subtle shadows.
func RaisedSurface(c *ui.Context) ui.Element {
	tok := theme.TokensOf(c)
	return OutlinedSurface(c, false).
		Shadow(0, 1, 0, -1, tok.Border).
		Shadow(0, 1, 2, -0.5, tok.Border).
		Shadow(0, 2, 2, -1, tok.BorderSecondary).
		Shadow(0, 3, 6, -4, tok.BorderSecondary)
}

// PanelCard applies Level 1 elevation (flat hairline card) sourced from TokensOf(c).
func PanelCard(c *ui.Context, el ui.Element) ui.Element {
	tok := theme.TokensOf(c)
	return el.Radius(10).
		Background(tok.BgContainer).
		Border(1, tok.BorderSecondary.Alpha(0.85))
}

// FloatingPill applies Level 2 elevation (floating canvas bar / capsule).
func FloatingPill(c *ui.Context, el ui.Element) ui.Element {
	tok := theme.TokensOf(c)
	shadowAlpha := float32(0.10)
	if tok.Dark {
		shadowAlpha = 0.42
	}
	return el.Radius(10).
		Background(tok.BgElevated).
		Border(1, tok.BorderSecondary.Alpha(0.75)).
		Shadow(0, 2, 12, 0, ui.RGBA(0, 0, 0, shadowAlpha))
}

// FloatingPopover applies Level 3 elevation (popover / config panel).
func FloatingPopover(c *ui.Context, el ui.Element) ui.Element {
	return applyFloatingSurface(c, el, 12)
}

// FloatingOverlay applies translucent tinted floating surface styling with airy shadow and glow hairline.
func FloatingOverlay(c *ui.Context, el ui.Element) ui.Element {
	return applyFloatingSurface(c, el, 14)
}

func applyFloatingSurface(c *ui.Context, el ui.Element, radius float32) ui.Element {
	tok := theme.TokensOf(c)
	shadowAlpha := float32(0.14)
	if tok.Dark {
		shadowAlpha = 0.48
	}
	bg := tok.BgLayout.Alpha(0.95)
	if tok.Dark {
		bg = tok.BgElevated.Alpha(0.96)
	}
	border := tok.Border.Alpha(0.88)
	glow := tok.Primary.Alpha(0.14)
	return el.Radius(radius).
		Background(bg).
		Border(1, border).
		Shadow(0, 0, 0, 1, glow).
		Shadow(0, 10, 28, -4, ui.RGBA(0, 0, 0, shadowAlpha)).
		Shadow(0, 2, 6, -1, ui.RGBA(0, 0, 0, shadowAlpha*0.5))
}
