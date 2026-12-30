package components

import (
	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/icons"
)

// PageTitle renders a large, airy top-left page title matching minimalist mobile-inspired layouts.
func (k Kit) PageTitle(c *ui.Context, title string) {
	ui.Text(c, title).
		Padding(4, 2, 2, 2).
		FontSize(22).
		FontWeight(800).
		TextColor(k.Pal.TextPrimary)
}

// SettingsGroup renders an optional external section caption above a rounded grouped list card.
func (k Kit) SettingsGroup(c *ui.Context, title string, fn func()) {
	ui.Column(c).WidthPercent(100).Gap(7).Children(func() {
		if title != "" {
			ui.Text(c, title).
				Padding(0, 0, 0, 12).
				FontSize(12).
				FontWeight(700).
				TextColor(k.Pal.TextSecond)
		}
		ui.Column(c).
			WidthPercent(100).
			Radius(k.CardRadius+4).
			Background(k.Pal.BgCard).
			Border(1, k.Pal.BorderSubtle).
			Clip().
			Children(fn)
	})
}

// SettingsInsetDivider renders a 1px horizontal rule inset past the leading row icon.
func (k Kit) SettingsInsetDivider(c *ui.Context) {
	ui.Box(c).WidthPercent(100).Padding(0, 14, 0, 46).Shrink(0).Children(func() {
		ui.Box(c).WidthPercent(100).Height(1).Background(k.Pal.BorderSubtle)
	})
}

func (k Kit) settingsRowLabel(c *ui.Context, icon *ui.SVG, title, subtitle string) {
	ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Box(c).Size(22, 22).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).FontSize(17).TextColor(k.Pal.TextPrimary)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
			ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(k.Pal.TextPrimary).SingleLine()
			if subtitle != "" {
				ui.Text(c, subtitle).FontSize(10).TextColor(k.Pal.TextSecond).SingleLine()
			}
		})
	})
}

// SettingsNavRow renders a clickable grouped settings row with leading icon, title,
// optional summary value, and trailing chevron.
func (k Kit) SettingsNavRow(c *ui.Context, icon *ui.SVG, title, value string) ui.Element {
	row := ui.ButtonBase(c).
		WidthPercent(100).
		Padding(13, 14).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Cursor(ui.CursorPointer)
	if row.Hovered() {
		row.Background(k.Pal.BgRowHover)
	}
	row.Children(func() {
		ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			k.settingsRowLabel(c, icon, title, "")
			ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0).Children(func() {
				if value != "" {
					ui.Text(c, value).FontSize(12).TextColor(k.Pal.TextSecond).SingleLine()
				}
				ui.Icon(c, icons.ChevronRight()).FontSize(15).TextColor(k.Pal.TextMuted)
			})
		})
	})
	return row
}

// SettingsSwitchRow renders a grouped settings row with a trailing toggle switch.
// It returns true on the frame where *on changes.
func (k Kit) SettingsSwitchRow(c *ui.Context, key string, icon *ui.SVG, title, subtitle string, on *bool) bool {
	before := false
	if on != nil {
		before = *on
	}
	ui.Row(c).
		WidthPercent(100).
		Padding(11, 14).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(10).
		Children(func() {
			k.settingsRowLabel(c, icon, title, subtitle)
			if on != nil {
				ui.Box(c).Shrink(0).Children(func() {
					ui.Switch(c.Key(key), on)
				})
			}
		})
	if on != nil {
		return *on != before
	}
	return false
}

// SettingsControlRow renders a grouped settings row with a custom trailing control.
func (k Kit) SettingsControlRow(c *ui.Context, icon *ui.SVG, title, subtitle string, right func()) {
	ui.Row(c).
		WidthPercent(100).
		Padding(11, 14).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(10).
		Children(func() {
			k.settingsRowLabel(c, icon, title, subtitle)
			if right != nil {
				ui.Box(c).Shrink(0).Children(right)
			}
		})
}
