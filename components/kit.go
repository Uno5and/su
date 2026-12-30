package components

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/icons"
	"github.com/Uno5and/su/theme"
)

// NavItem describes an entry inside a BottomNav bar.
type NavItem struct {
	Label string
	Icon  *ui.SVG
	Dot   bool // Optional active/online indicator dot (铜绿)
}

// Kit is a lightweight style handle (inspired by mygoui) that binds a Palette
// and sizing tokens so callers can write pure MyGo views without repeating them.
type Kit struct {
	Pal        theme.Palette
	Radius     float32
	CardRadius float32
	Spacing    float32
	FontSize   float32
}

// New creates a Kit handle with explicit palette and sizing tokens.
func New(pal theme.Palette, radius, cardRadius, fontSize float32) Kit {
	if fontSize <= 0 {
		fontSize = 13
	}
	return Kit{
		Pal:        pal,
		Radius:     radius,
		CardRadius: cardRadius,
		Spacing:    4,
		FontSize:   fontSize,
	}
}

// FromToken builds a Kit directly from a theme.TokenConfig.
func FromToken(cfg theme.TokenConfig) Kit {
	cfg = theme.NormalizeToken(cfg)
	k := New(
		theme.BuildPalette(cfg),
		float32(cfg.Radius),
		float32(cfg.CardRadius),
		float32(cfg.FontSize),
	)
	k.Spacing = float32(cfg.Spacing)
	return k
}

func (k Kit) unit() float32 {
	if k.Spacing < 4 {
		return 4
	}
	return k.Spacing
}

// Button renders a styled button and returns the native ui.Element for chaining.
func (k Kit) Button(c *ui.Context, variant ButtonVariant, label string, icon *ui.SVG) ui.Element {
	return Button(c, k.Pal, k.Radius, variant, label, icon)
}

// Badge renders a semantic pill badge.
func (k Kit) Badge(c *ui.Context, tone BadgeTone, label string) {
	Badge(c, k.Pal, tone, label)
}

// Card renders a bordered minimalist card container.
func (k Kit) Card(c *ui.Context, fn func()) {
	u := k.unit()
	ui.Column(c).
		WidthPercent(100).
		Padding(u*4).
		Radius(k.CardRadius).
		Background(k.Pal.BgCard).
		Border(1, k.Pal.Border).
		Gap(u * 3).
		Children(fn)
}

// CardHeader renders a card title and optional subtitle.
func (k Kit) CardHeader(c *ui.Context, title, subtitle string) {
	CardHeader(c, k.Pal, title, subtitle)
}

// SectionLabel renders a subtle bold section caption.
func (k Kit) SectionLabel(c *ui.Context, text string) {
	SectionLabel(c, k.Pal, text)
}

// Divider renders a 1px horizontal separator.
func (k Kit) Divider(c *ui.Context) {
	Divider(c, k.Pal)
}

// Dropzone renders a dashed file drop area.
func (k Kit) Dropzone(c *ui.Context, icon *ui.SVG, title, subtitle string) {
	Dropzone(c, k.Pal, k.CardRadius, icon, title, subtitle)
}

// DropTrigger renders a compact collapsible file-import trigger:
// idle shows only a clean icon; hovering softly highlights and reveals hoverHint;
// dragging highlights it as an active drop cue.
func (k Kit) DropTrigger(c *ui.Context, icon *ui.SVG, hoverHint string, dragging bool) ui.Element {
	btn := ui.ButtonBase(c).
		Height(30).
		Padding(0, 8).
		Radius(k.Radius).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Cursor(ui.CursorPointer)
	hovered := btn.Hovered()
	fg := k.Pal.TextSecond
	switch {
	case dragging:
		btn.Background(k.Pal.AccentSoft).Border(1.5, k.Pal.Accent)
		fg = k.Pal.Accent
	case hovered:
		btn.Background(k.Pal.AccentSoft).Border(1, k.Pal.AccentBorder)
		fg = k.Pal.TextPrimary
	default:
		btn.Background(k.Pal.BgPill).Border(1, k.Pal.BorderSubtle)
	}
	btn.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(14).TextColor(fg)
			}
			if (hovered || dragging) && hoverHint != "" {
				ui.Text(c, hoverHint).FontSize(11).FontWeight(600).TextColor(fg).SingleLine()
			}
		})
	})
	return btn
}

// DropOverlay renders a full-window expanded dashed drop zone overlay while
// files are being dragged over the window.
func (k Kit) DropOverlay(c *ui.Context, icon *ui.SVG, title, subtitle string) {
	cardBg := k.Pal.BgWindow
	if cardBg == theme.Gray {
		cardBg = k.Pal.BgCard
	}
	ui.Overlay(c, func() {
		ui.Box(c).
			Fill().
			Background(k.Pal.Scrim).
			Padding(20).
			AlignItems(ui.Center).
			Justify(ui.Center).
			Children(func() {
				ui.Column(c).
					WidthPercent(100).
					HeightPercent(100).
					Radius(k.CardRadius+4).
					Background(cardBg).
					Border(2, k.Pal.Accent).
					BorderStyle(ui.BorderDashed).
					AlignItems(ui.Center).
					Justify(ui.Center).
					Gap(10).
					Shadow(0, 12, 32, 0, k.Pal.Scrim).
					Children(func() {
						if icon != nil {
							ui.Box(c).
								Size(52, 52).
								Radius(999).
								Background(k.Pal.AccentSoft).
								Border(1.5, k.Pal.AccentBorder).
								AlignItems(ui.Center).
								Justify(ui.Center).
								Children(func() {
									ui.Icon(c, icon).FontSize(24).TextColor(k.Pal.Accent)
								})
						}
						ui.Text(c, title).FontSize(15).FontWeight(800).TextColor(k.Pal.TextPrimary)
						if subtitle != "" {
							ui.Text(c, subtitle).FontSize(11).TextColor(k.Pal.TextSecond)
						}
					})
			})
	})
}

// ListRow renders an interactive selectable list row and returns ui.Element.
func (k Kit) ListRow(c *ui.Context, selected bool, fn func()) ui.Element {
	return ListRow(c, k.Pal, k.Radius, selected, fn)
}

// IconButton renders a compact square icon button (ideal for toolbars and close buttons).
func (k Kit) IconButton(c *ui.Context, icon *ui.SVG, active bool) ui.Element {
	btn := ui.ButtonBase(c).
		Size(30, 30).
		Radius(k.Radius).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Cursor(ui.CursorPointer)
	fg := k.Pal.TextSecond
	if active {
		btn.Background(k.Pal.AccentSoft).Border(1, k.Pal.AccentBorder)
		fg = k.Pal.Accent
	} else if btn.Hovered() {
		btn.Background(k.Pal.BgPillHover)
		fg = k.Pal.TextPrimary
	}
	btn.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(15).TextColor(fg)
		}
	})
	return btn
}

// Toolbar renders a compact pill container grouping IconButtons or toggles.
func (k Kit) Toolbar(c *ui.Context, fn func()) {
	ui.Row(c).
		Padding(4).
		Radius(k.Radius+2).
		Background(k.Pal.BgPill).
		Border(1, k.Pal.BorderSubtle).
		AlignItems(ui.Center).
		Gap(2).
		Children(fn)
}

// FilterPills renders a single-select pill filter row. Returns true when selection changed.
func (k Kit) FilterPills(c *ui.Context, keyPrefix string, options []string, selected *int) bool {
	changed := false
	ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
		for i, opt := range options {
			idx := i
			label := opt
			active := selected != nil && *selected == idx
			btn := ui.ButtonBase(c.Key(fmt.Sprintf("%s-%d", keyPrefix, idx))).
				Padding(5, 11).
				Radius(999).
				AlignItems(ui.Center).
				Justify(ui.Center).
				Cursor(ui.CursorPointer)
			fg := k.Pal.TextSecond
			if active {
				btn.Background(k.Pal.AccentSoft).Border(1, k.Pal.AccentBorder)
				fg = k.Pal.TextPrimary
			} else {
				btn.Background(k.Pal.BgPill).Border(1, k.Pal.BorderSubtle)
				if btn.Hovered() {
					btn.Background(k.Pal.BgPillHover)
					fg = k.Pal.TextPrimary
				}
			}
			btn.Children(func() {
				ui.Text(c, label).FontSize(11).FontWeight(600).TextColor(fg).SingleLine()
			})
			if btn.Clicked() && selected != nil && *selected != idx {
				*selected = idx
				changed = true
			}
		}
	})
	return changed
}

// FormField renders a labeled text input (with optional password masking).
// Returns true when the text value changed during this frame.
func (k Kit) FormField(c *ui.Context, key, label, placeholder string, value *string, password bool) bool {
	prev := ""
	if value != nil {
		prev = *value
	}
	ui.Column(c).WidthPercent(100).Gap(k.unit()).Children(func() {
		if label != "" {
			ui.Text(c, label).FontSize(11).FontWeight(600).TextColor(k.Pal.TextSecond)
		}
		in := ui.TextInput(c.Key(key), value).
			WidthPercent(100).
			Padding(7, 10).
			Radius(k.Radius).
			Background(k.Pal.BgInput).
			Border(1, k.Pal.Border).
			FontSize(k.FontSize).
			TextColor(k.Pal.TextPrimary).
			Placeholder(placeholder).
			PlaceholderColor(k.Pal.TextMuted)
		if password {
			in.Password()
		}
	})
	return value != nil && *value != prev
}

// SearchInput renders a compact filter/search input with leading icon and clear button.
// Returns true when the text value changed (including via clear button) during this frame.
func (k Kit) SearchInput(c *ui.Context, key, placeholder string, value *string) bool {
	prev := ""
	if value != nil {
		prev = *value
	}
	ui.Row(c).
		WidthPercent(100).
		Padding(5, 8).
		Radius(k.Radius).
		Background(k.Pal.BgInput).
		Border(1, k.Pal.Border).
		AlignItems(ui.Center).
		Gap(6).
		Children(func() {
			ui.Icon(c, icons.Search()).FontSize(13).TextColor(k.Pal.TextSecond).Shrink(0)
			ui.TextInputBase(c.Key(key), value).
				Grow(1).
				MinWidth(0).
				FontSize(max(k.FontSize-1, 11)).
				TextColor(k.Pal.TextPrimary).
				Placeholder(placeholder).
				PlaceholderColor(k.Pal.TextMuted)
			if value != nil && *value != "" {
				clr := ui.ButtonBase(c.Key(key+"-clear")).
					Size(18, 18).
					Radius(9).
					AlignItems(ui.Center).
					Justify(ui.Center).
					Cursor(ui.CursorPointer)
				if clr.Hovered() {
					clr.Background(k.Pal.BgPillHover)
				}
				clr.Children(func() {
					ui.Icon(c, icons.X()).FontSize(11).TextColor(k.Pal.TextSecond)
				})
				if clr.Clicked() {
					*value = ""
				}
			}
		})
	return value != nil && *value != prev
}

// BottomNav renders a minimalist bottom navigation bar. Returns true when tab changed.
func (k Kit) BottomNav(c *ui.Context, keyPrefix string, items []NavItem, selected *int) bool {
	changed := false
	ui.Column(c).WidthPercent(100).Background(k.Pal.BgCard).Shrink(0).Children(func() {
		k.Divider(c)
		ui.Row(c).
			WidthPercent(100).
			Height(58).
			Padding(6, 12).
			AlignItems(ui.Center).
			Justify(ui.SpaceAround).
			Children(func() {
				for i, it := range items {
					idx := i
					item := it
					active := selected != nil && *selected == idx
					btn := ui.ButtonBase(c.Key(fmt.Sprintf("%s-%d", keyPrefix, idx))).
						Grow(1).
						Padding(4, 0).
						Radius(k.Radius).
						AlignItems(ui.Center).
						Justify(ui.Center).
						Cursor(ui.CursorPointer)
					if btn.Hovered() && !active {
						btn.Background(k.Pal.BgRowHover)
					}
					fg := k.Pal.TextSecond
					if active {
						fg = k.Pal.TextPrimary
					}
					btn.Children(func() {
						ui.Column(c).AlignItems(ui.Center).Gap(3).Children(func() {
							pill := ui.Box(c).Padding(4, 16).Radius(999).AlignItems(ui.Center).Justify(ui.Center)
							if active {
								pill.Background(k.Pal.AccentSoft).Border(1, k.Pal.AccentBorder)
							}
							pill.Children(func() {
								ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
									if item.Icon != nil {
										ui.Icon(c, item.Icon).FontSize(16).TextColor(fg)
									}
									if item.Dot {
										ui.Box(c).Size(6, 6).Radius(3).Background(k.Pal.Success)
									}
								})
							})
							ui.Text(c, item.Label).FontSize(10).FontWeight(700).TextColor(fg).SingleLine()
						})
					})
					if btn.Clicked() && selected != nil && *selected != idx {
						*selected = idx
						changed = true
					}
				}
			})
	})
	return changed
}

// BottomSheet renders a modal drawer anchored at the bottom when *open is true.
func (k Kit) BottomSheet(c *ui.Context, open *bool, icon *ui.SVG, title, subtitle string, body func()) {
	if open == nil || !*open {
		return
	}
	sheetBg := k.Pal.BgWindow
	if sheetBg == theme.Gray {
		sheetBg = k.Pal.BgCard
	}
	ui.Overlay(c, func() {
		scrim := ui.Box(c).Fill().Background(k.Pal.Scrim).Absolute().Top(0).Left(0)
		if scrim.Clicked() {
			*open = false
		}

		ui.Column(c).
			Absolute().
			Left(0).
			Right(0).
			Bottom(0).
			Padding(20, 20, 22, 20).
			Radius(k.CardRadius+6, k.CardRadius+6, 0, 0).
			Background(sheetBg).
			Border(1, k.Pal.Border).
			Shadow(0, -8, 28, 0, k.Pal.Scrim).
			Gap(k.unit() * 3).
			Children(func() {
				ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
						if icon != nil {
							ui.Box(c).Size(32, 32).Radius(k.Radius).
								Background(k.Pal.AccentSoft).Border(1, k.Pal.AccentBorder).
								AlignItems(ui.Center).Justify(ui.Center).
								Children(func() {
									ui.Icon(c, icon).FontSize(16).TextColor(k.Pal.Accent)
								})
						}
						ui.Column(c).Gap(2).Children(func() {
							ui.Text(c, title).FontSize(k.FontSize + 2).FontWeight(700).TextColor(k.Pal.TextPrimary)
							if subtitle != "" {
								ui.Text(c, subtitle).FontSize(11).TextColor(k.Pal.TextSecond)
							}
						})
					})
					if k.IconButton(c.Key("su-sheet-close-"+title), icons.X(), false).Clicked() {
						*open = false
					}
				})

				k.Divider(c)
				if body != nil {
					body()
				}
			})
	})
}

// FAB renders a floating primary pill action button.
func (k Kit) FAB(c *ui.Context, icon *ui.SVG, label string) ui.Element {
	btn := ui.ButtonBase(c).
		Padding(11, 20).
		Radius(999).
		Background(k.Pal.Accent).
		Shadow(0, 6, 18, 0, k.Pal.AccentGlow).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Cursor(ui.CursorPointer)
	if btn.Hovered() {
		btn.Background(k.Pal.AccentHover)
	}
	btn.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(15).TextColor(k.Pal.FABText)
			}
			ui.Text(c, label).FontSize(13).FontWeight(700).TextColor(k.Pal.FABText).SingleLine()
		})
	})
	return btn
}

// ActionTile renders a compact icon-above-label quick action tile.
func (k Kit) ActionTile(c *ui.Context, icon *ui.SVG, label string) ui.Element {
	tile := ui.ButtonBase(c).
		Grow(1).
		Padding(12, 8).
		Radius(k.CardRadius).
		Background(k.Pal.BgInput).
		Border(1, k.Pal.BorderSubtle).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Cursor(ui.CursorPointer)
	if tile.Hovered() {
		tile.Background(k.Pal.BgRowHover).BorderColor(k.Pal.AccentBorder)
	}
	tile.Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(6).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(18).TextColor(k.Pal.Accent)
			}
			ui.Text(c, label).FontSize(11).FontWeight(600).TextColor(k.Pal.TextPrimary).SingleLine()
		})
	})
	return tile
}

// EmptyState renders a calm minimalist empty placeholder card.
func (k Kit) EmptyState(c *ui.Context, icon *ui.SVG, title, subtitle string) {
	ui.Column(c).
		WidthPercent(100).
		Padding(28, 16).
		Radius(k.CardRadius).
		Background(k.Pal.BgCard).
		Border(1, k.Pal.BorderSubtle).
		AlignItems(ui.Center).
		Gap(k.unit() * 2).
		Children(func() {
			if icon != nil {
				ui.Box(c).Size(38, 38).Radius(999).Background(k.Pal.BgPill).
					AlignItems(ui.Center).Justify(ui.Center).
					Children(func() {
						ui.Icon(c, icon).FontSize(18).TextColor(k.Pal.TextSecond)
					})
			}
			ui.Text(c, title).FontSize(k.FontSize).FontWeight(700).TextColor(k.Pal.TextPrimary)
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(11).TextColor(k.Pal.TextSecond)
			}
		})
}

// SwitchRow renders a settings row with a title, optional subtitle, and native toggle switch.
// Returns true when *checked changed during this frame.
func (k Kit) SwitchRow(c *ui.Context, key, title, subtitle string, checked *bool) bool {
	prev := false
	if checked != nil {
		prev = *checked
	}
	ui.Row(c).
		WidthPercent(100).
		Padding(10, 12).
		Radius(k.Radius).
		Background(k.Pal.BgInput).
		Border(1, k.Pal.BorderSubtle).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(k.unit() * 3).
		Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, title).FontSize(k.FontSize).FontWeight(600).TextColor(k.Pal.TextPrimary).SingleLine()
				if subtitle != "" {
					ui.Text(c, subtitle).FontSize(11).TextColor(k.Pal.TextSecond)
				}
			})
			ui.Switch(c.Key(key), checked)
		})
	return checked != nil && *checked != prev
}

// InlineAlert renders a compact semantic notice banner.
func (k Kit) InlineAlert(c *ui.Context, tone BadgeTone, icon *ui.SVG, title, message string) {
	fg, bg := BadgeColors(k.Pal, tone)
	borderColor := ui.RGBA(fg.R, fg.G, fg.B, 0.32)
	if tone == ToneNeutral {
		borderColor = k.Pal.Border
	}
	ui.Row(c).
		WidthPercent(100).
		Padding(10, 12).
		Radius(k.Radius).
		Background(bg).
		Border(1, borderColor).
		AlignItems(ui.Start).
		Gap(k.unit() * 2).
		Children(func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(15).TextColor(fg).Shrink(0)
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				if title != "" {
					ui.Text(c, title).FontSize(max(k.FontSize-1, 11)).FontWeight(700).TextColor(fg)
				}
				if message != "" {
					ui.Text(c, message).FontSize(11).TextColor(fg)
				}
			})
		})
}

// ConfirmDialog renders a centered modal confirmation dialog when *open is true.
// Returns true if the user clicked the confirm button.
func (k Kit) ConfirmDialog(c *ui.Context, open *bool, title, message, cancelLabel, confirmLabel string, danger bool) bool {
	if open == nil || !*open {
		return false
	}
	if cancelLabel == "" {
		cancelLabel = "取消"
	}
	if confirmLabel == "" {
		confirmLabel = "确认"
	}
	dialogBg := k.Pal.BgWindow
	if dialogBg == theme.Gray {
		dialogBg = k.Pal.BgCard
	}
	confirmed := false
	ui.Overlay(c, func() {
		ui.Box(c).Fill().Background(k.Pal.Scrim).AlignItems(ui.Center).Justify(ui.Center).Padding(20).Children(func() {
			scrim := ui.Box(c).Fill().Absolute().Top(0).Left(0)
			if scrim.Clicked() {
				*open = false
			}

			ui.Column(c).
				Width(360).
				MaxWidthPercent(100).
				Padding(20).
				Radius(k.CardRadius+2).
				Background(dialogBg).
				Border(1, k.Pal.Border).
				Shadow(0, 12, 32, 0, k.Pal.Scrim).
				Gap(k.unit() * 3).
				Children(func() {
					ui.Text(c, title).FontSize(k.FontSize + 2).FontWeight(700).TextColor(k.Pal.TextPrimary)
					if message != "" {
						ui.Text(c, message).FontSize(max(k.FontSize-1, 11)).TextColor(k.Pal.TextSecond)
					}
					k.Divider(c)
					ui.Row(c).WidthPercent(100).Justify(ui.End).Gap(8).Children(func() {
						if k.Button(c.Key("su-confirm-cancel-"+title), VariantSecondary, cancelLabel, nil).Clicked() {
							*open = false
						}
						variant := VariantPrimary
						if danger {
							variant = VariantDanger
						}
						if k.Button(c.Key("su-confirm-ok-"+title), variant, confirmLabel, nil).Clicked() {
							*open = false
							confirmed = true
						}
					})
				})
		})
	})
	return confirmed
}
