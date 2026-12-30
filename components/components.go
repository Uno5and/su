// Package components provides minimalist native UI primitives for project_go apps.
//
// Prefer using a Kit handle created via FromToken(s.Token()) as the primary API.
// Standalone functions in this file remain exported for backwards compatibility.
package components

import (
	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/theme"
)

// ButtonVariant selects a shadcn-inspired minimalist button style.
type ButtonVariant uint8

const (
	VariantPrimary ButtonVariant = iota
	VariantSecondary
	VariantGhost
	VariantDanger
)

// BadgeTone selects a semantic pill badge color role.
type BadgeTone uint8

const (
	ToneNeutral BadgeTone = iota
	ToneSuccess
	ToneInfo
	ToneWarn
	ToneDanger
)

// ButtonColors resolves foreground, background, hover background, and border
// strictly from the active theme.Palette without introducing extra hues.
func ButtonColors(pal theme.Palette, v ButtonVariant) (fg, bg, hoverBg, border ui.Color, hasBorder bool) {
	switch v {
	case VariantPrimary:
		return pal.FABText, pal.Accent, pal.AccentHover, pal.Accent, false
	case VariantGhost:
		return pal.TextPrimary, ui.Color{}, pal.BgRowHover, ui.Color{}, false
	case VariantDanger:
		return pal.Danger, pal.DangerBg, ui.RGBA(pal.Danger.R, pal.Danger.G, pal.Danger.B, 0.26), ui.RGBA(pal.Danger.R, pal.Danger.G, pal.Danger.B, 0.40), true
	default:
		return pal.TextPrimary, pal.BgPill, pal.BgPillHover, pal.Border, true
	}
}

// BadgeColors resolves foreground and background colors for a semantic badge tone.
func BadgeColors(pal theme.Palette, t BadgeTone) (fg, bg ui.Color) {
	switch t {
	case ToneSuccess:
		return pal.Success, pal.SuccessBg
	case ToneInfo:
		return pal.Info, pal.InfoBg
	case ToneWarn:
		// WarnBg is a soft accent hue; pick readable ink against it.
		if theme.ContrastRatio(theme.InkBlack, pal.WarnBg) >= theme.ContrastRatio(theme.Ivory, pal.WarnBg) {
			return theme.InkBlack, pal.WarnBg
		}
		return theme.Ivory, pal.WarnBg
	case ToneDanger:
		return pal.Danger, pal.DangerBg
	default:
		return pal.TextPrimary, pal.BgPill
	}
}

// Button renders a compact, consistent button element and returns it for Clicked() checks.
func Button(c *ui.Context, pal theme.Palette, radius float32, variant ButtonVariant, label string, icon *ui.SVG) ui.Element {
	fg, bg, hoverBg, border, hasBorder := ButtonColors(pal, variant)
	btn := ui.ButtonBase(c).
		Padding(7, 14).
		Radius(radius).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Cursor(ui.CursorPointer)
	if bg.A > 0 {
		btn.Background(bg)
	}
	if hasBorder {
		btn.Border(1, border)
	}
	if btn.Hovered() {
		btn.Background(hoverBg)
	}
	btn.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(13).TextColor(fg)
			}
			ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(fg).SingleLine()
		})
	})
	return btn
}

// Badge renders a crisp semantic status pill.
func Badge(c *ui.Context, pal theme.Palette, tone BadgeTone, label string) {
	fg, bg := BadgeColors(pal, tone)
	ui.Box(c).Padding(3, 9).Radius(999).Background(bg).Shrink(0).Children(func() {
		ui.Text(c, label).FontSize(11).FontWeight(600).TextColor(fg).SingleLine()
	})
}

// Card renders a shadcn-style bordered minimalist container.
func Card(c *ui.Context, pal theme.Palette, radius float32, fn func()) {
	ui.Column(c).
		WidthPercent(100).
		Padding(16).
		Radius(radius).
		Background(pal.BgCard).
		Border(1, pal.Border).
		Gap(12).
		Children(fn)
}

// CardHeader renders a consistent card title and optional description.
func CardHeader(c *ui.Context, pal theme.Palette, title, subtitle string) {
	ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, title).FontSize(14).FontWeight(700).TextColor(pal.TextPrimary)
		if subtitle != "" {
			ui.Text(c, subtitle).FontSize(11).TextColor(pal.TextSecond)
		}
	})
}

// SectionLabel renders a subtle uppercase/bold section caption.
func SectionLabel(c *ui.Context, pal theme.Palette, text string) {
	ui.Text(c, text).FontSize(11).FontWeight(700).TextColor(pal.TextSecond)
}

// Divider renders a 1px subtle horizontal separator.
func Divider(c *ui.Context, pal theme.Palette) {
	ui.Box(c).WidthPercent(100).Height(1).Background(pal.BorderSubtle).Shrink(0)
}

// Dropzone renders a dashed file-import area matching the active surface palette.
func Dropzone(c *ui.Context, pal theme.Palette, radius float32, icon *ui.SVG, title, subtitle string) {
	ui.Column(c).
		WidthPercent(100).
		Padding(18, 16).
		Radius(radius).
		Background(pal.BgDropzone).
		Border(1.5, pal.Border).
		BorderStyle(ui.BorderDashed).
		AlignItems(ui.Center).
		Gap(6).
		Children(func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(18).TextColor(pal.Accent)
			}
			ui.Text(c, title).FontSize(13).FontWeight(700).TextColor(pal.TextPrimary)
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(11).TextColor(pal.TextSecond)
			}
		})
}

// ListRow renders an interactive selectable row with clean hover and active states.
func ListRow(c *ui.Context, pal theme.Palette, radius float32, selected bool, fn func()) ui.Element {
	row := ui.ButtonBase(c).
		WidthPercent(100).
		Padding(10, 12).
		Radius(radius).
		Cursor(ui.CursorPointer)
	if selected {
		row.Background(pal.BgRowSelect).Border(1, pal.AccentBorder)
	} else {
		row.Background(pal.BgInput).Border(1, pal.BorderSubtle)
		if row.Hovered() {
			row.Background(pal.BgRowHover)
		}
	}
	row.Children(fn)
	return row
}
