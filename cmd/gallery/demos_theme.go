package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/components"
	"github.com/Uno5and/su/fonts"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/icons/lucide"
	"github.com/Uno5and/su/theme"
)

func renderDemoThemePresets(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)

	renderGroup := func(title, group string) {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(tok.TextSecondary)
			ui.Row(c).FillWidth().Wrap().Gap(10).Children(func() {
				for _, p := range theme.AllPalettes() {
					if p.Group != group {
						continue
					}
					preset := p
					selected := a.paletteID == string(preset.ID)
					card := ui.ButtonBase(c.Key("th-card-"+string(preset.ID))).
						Width(196).Padding(12).Radius(10).
						Background(ui.Hex(preset.BgHex)).
						Border(1.2, tok.BorderSecondary).
						Cursor(ui.CursorPointer)
					if selected {
						card.Border(2, ui.Hex(preset.PrimaryHex))
					}
					card.Children(func() {
						ui.Column(c).FillWidth().Gap(8).Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
									ui.Box(c).Size(14, 14).Radius(999).Background(ui.Hex(preset.PrimaryHex))
									ui.Box(c).Size(14, 14).Radius(999).Background(ui.Hex(preset.SidebarHex)).Border(1, ui.RGBA(128, 128, 128, 0.35))
									ui.Box(c).Size(14, 14).Radius(999).Background(ui.Hex(preset.AccentHex)).Border(1, ui.RGBA(128, 128, 128, 0.35))
								})
								if selected {
									ui.Icon(c, lucide.Check()).FontSize(14).TextColor(ui.Hex(preset.PrimaryHex))
								}
							})
							fg := ui.Hex("#1F1E1C")
							if preset.IsDark {
								fg = ui.Hex("#FFFBF0")
							}
							ui.Text(c, preset.Name).FontSize(13).FontWeight(700).TextColor(fg).SingleLine()
							ui.Text(c, string(preset.ID)+" · "+preset.PrimaryHex).Font("monospace").FontSize(10.5).TextColor(fg.Alpha(0.65)).SingleLine()
						})
					})
					if card.Clicked() {
						a.paletteID = string(preset.ID)
						a.toasts.Push(headless.ToastItem{
							ID: "theme-switch", Title: "已切换主题", Description: preset.Name, Tone: headless.ToastSuccess,
						})
					}
				}
			})
		})
	}

	renderGroup("8 色中国风极简（project_go 默认）", "chinese")
	renderGroup("Neinote_X 现代预设（跨项目可选）", "modern")
}

func renderDemoTokensScale(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)

	ui.Column(c).FillWidth().Gap(10).Children(func() {
		ui.Text(c, "Typography & Radius Scale").FontSize(13).FontWeight(600).TextColor(tok.TextSecondary)
		ui.Row(c).FillWidth().Wrap().Gap(10).Children(func() {
			for _, r := range []struct {
				label string
				val   float32
			}{
				{"XS", tok.BorderRadiusXS},
				{"SM", tok.BorderRadiusSM},
				{"Base", tok.BorderRadius},
				{"LG", tok.BorderRadiusLG},
			} {
				ui.Column(c).Width(92).Height(68).Radius(r.val).
					Background(tok.BgContainer).Border(1, tok.Border).
					AlignItems(ui.Center).Justify(ui.Center).Gap(2).Children(func() {
					ui.Text(c, r.label).FontSize(12).FontWeight(600).TextColor(tok.Text)
					ui.Text(c, fmt.Sprintf("%.0fpx", r.val)).Font("monospace").FontSize(11).TextColor(tok.TextTertiary)
				})
			}
		})

		components.HorizontalDivider(c)
		ui.Text(c, "su/fonts 按需字体清单（零二进制体积膨胀）").FontSize(13).FontWeight(600).TextColor(tok.TextSecondary)
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			for _, f := range fonts.DefaultOptions {
				opt := f
				ui.Row(c).FillWidth().Padding(9, 12).Radius(8).
					Background(tok.BgContainer).Border(1, tok.BorderSecondary).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
						ui.Text(c, opt.Name).FontSize(13).FontWeight(600).TextColor(tok.Text)
						if opt.Family != "" {
							ui.Text(c, opt.Family).Font("monospace").FontSize(11).TextColor(tok.TextTertiary)
						}
					})
					if opt.RemoteURL == "" {
						components.Tag(c, "内置系统", components.TagOptions{Size: components.SizeSmall, Color: components.TagSuccess})
					} else {
						components.Tag(c, opt.FileExt+" 按需 CDN", components.TagOptions{Size: components.SizeSmall})
					}
				})
			}
		})
	})
}
