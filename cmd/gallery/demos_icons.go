package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/components"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/icons"
	"github.com/Uno5and/su/icons/lucide"
	"github.com/Uno5and/su/theme"
)

type iconItem struct {
	name   string
	pkg    string
	loader func() *ui.SVG
}

func renderDemoIcons(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)

	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Wrap().Gap(10).Children(func() {
		components.SegmentedControl(c.Key("ic-set"), &a.iconSetIdx, []string{"Lucide (183)", "Phosphor Thin (43)"}, false)
		ui.Box(c).Width(240).MaxWidthPercent(100).Children(func() {
			components.SearchBox(c.Key("ic-filter"), &a.iconQuery, components.SearchOptions{
				Size: components.SizeSmall, Placeholder: "按名称筛选图标…",
			})
		})
	})

	q := strings.ToLower(strings.TrimSpace(a.iconQuery))
	var list []iconItem
	if a.iconSetIdx == 0 {
		for _, e := range lucide.Catalog() {
			if q == "" || strings.Contains(strings.ToLower(e.Name), q) {
				list = append(list, iconItem{name: e.Name, pkg: "lucide", loader: e.Load})
			}
		}
	} else {
		for _, e := range icons.Catalog() {
			if q == "" || strings.Contains(strings.ToLower(e.Name), q) {
				list = append(list, iconItem{name: e.Name, pkg: "icons", loader: e.Load})
			}
		}
	}

	ui.Text(c, fmt.Sprintf("显示 %d 个图标（点击任意图标复制 Go 调用代码）", len(list))).FontSize(12).TextColor(tok.TextSecondary)

	ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
		for _, item := range list {
			it := item
			cell := ui.ButtonBase(c.Key("ico-"+it.pkg+"-"+it.name)).
				Width(104).Height(68).Padding(8, 6).Radius(8).
				Background(tok.BgContainer).Border(1, tok.BorderSecondary).
				Cursor(ui.CursorPointer)
			if cell.Hovered() {
				cell.Background(tok.PrimaryBg).Border(1, tok.PrimaryBorder)
			}
			cell.Children(func() {
				ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Gap(6).Children(func() {
					ui.Icon(c, it.loader()).FontSize(20).TextColor(tok.Text)
					ui.Text(c, it.name).FontSize(10).TextColor(tok.TextSecondary).SingleLine().MaxWidth(92)
				})
			})
			if cell.Clicked() {
				snippet := fmt.Sprintf("%s.%s()", it.pkg, it.name)
				c.WriteClipboard(snippet)
				a.toasts.Push(headless.ToastItem{
					ID: "icon-copy", Title: "已复制图标代码", Description: snippet, Tone: headless.ToastSuccess,
				})
			}
		}
	})
}
