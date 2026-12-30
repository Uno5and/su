package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/components"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/icons/lucide"
	"github.com/Uno5and/su/theme"
)

func renderDemoModal(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)

	ui.Row(c).Wrap().Gap(10).Children(func() {
		if components.PushButton(c.Key("dm-std"), "打开标准弹窗", components.PushButtonOptions{
			Variant: components.BtnPrimary,
		}).Clicked() {
			a.demoModalOpen = true
		}
		if components.PushButton(c.Key("dm-flush"), "打开全出血双栏设置弹窗 (Flush)", components.PushButtonOptions{}).Clicked() {
			a.demoFlushOpen = true
		}
	})
	ui.Text(c, "全出血设置弹窗复刻了 Neinote_X beta-2.3.0 的经典范式：左侧 L0 导航栏 + 右侧 L2 设置分组卡片，无多余外边框。").FontSize(12).TextColor(tok.TextSecondary)

	if components.Modal(c, &a.demoModalOpen, components.ModalOptions{
		Title: "归档当前分支", OkText: "确认归档", OverlayID: "demo-std-modal",
	}, func() {
		ui.Text(c, "归档后的内容仍可通过搜索找回，是否继续？").FontSize(13).TextColor(tok.TextSecondary)
	}) {
		a.demoModalOpen = false
		a.toasts.Push(headless.ToastItem{Title: "已完成归档", Tone: headless.ToastSuccess})
	}

	components.Modal(c, &a.demoFlushOpen, components.ModalOptions{
		Width: 640, Flush: true, NoFooter: true, OverlayID: "demo-flush-modal",
	}, func() {
		ui.Row(c).FillWidth().Height(360).Children(func() {
			ui.Column(c).Width(180).FillHeight().Background(tok.BgLayout).Padding(16, 12).Gap(4).Children(func() {
				ui.Text(c, "偏好设置").FontSize(13).FontWeight(700).TextColor(tok.TextHeading).Padding(0, 8, 8, 8)
				navs := []string{"外观与主题", "快捷键", "同步与存储"}
				for i, label := range navs {
					sel := a.demoSettingsTab == i
					row := ui.ButtonBase(c.Key(fmt.Sprintf("fl-nav-%d", i))).
						FillWidth().Height(32).PaddingX(10).Radius(7).
						AlignItems(ui.Center).Justify(ui.Start).Cursor(ui.CursorPointer)
					if sel {
						row.Background(tok.FillSecondary)
					} else if row.Hovered() {
						row.Background(tok.FillTertiary)
					}
					row.Children(func() {
						ui.Text(c, label).FontSize(12.5).FontWeight(500).TextColor(tok.Text)
					})
					if row.Clicked() {
						a.demoSettingsTab = i
					}
				}
			})
			ui.Column(c).Grow(1).FillHeight().Background(tok.BgElevated).Padding(22, 24).Gap(14).Children(func() {
				titles := []string{"外观与主题", "快捷键", "同步与存储"}
				ui.Column(c).Gap(2).Children(func() {
					ui.Text(c, titles[a.demoSettingsTab]).FontSize(18).FontWeight(700).TextColor(tok.TextHeading)
					ui.Text(c, "L2 浮层内容区 · 弹窗内避免嵌套 Popover/DropdownMenu").FontSize(12).TextColor(tok.TextSecondary)
				})
				ui.Column(c).FillWidth().Radius(12).Background(tok.BgContainer).Border(1, tok.BorderSecondary).Children(func() {
					ui.Row(c).FillWidth().Padding(12, 14).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "启用平滑退场动画").FontSize(13).TextColor(tok.Text)
						components.ToggleControl(c, &a.demoSwitchA, components.ToggleOptions{})
					})
					components.HorizontalDivider(c)
					ui.Row(c).FillWidth().Padding(12, 14).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "自动同步到托盘").FontSize(13).TextColor(tok.Text)
						components.ToggleControl(c, &a.demoSwitchB, components.ToggleOptions{})
					})
				})
			})
		})
	})
}

func renderDemoTabs(a *galleryApp, c *ui.Context) {
	ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
		components.SegmentedControl(c.Key("dt-var"), &a.demoTabsVariant, []string{"Rounded", "Square", "Point"}, false)
		components.Checkbox(c.Key("dt-vert"), &a.demoTabsVertical, "纵向布局 (Vertical)", components.CheckboxOptions{})
	})

	tok := theme.TokensOf(c)
	components.Tabs(c.Key("dt-tabs"), &a.demoTabsIdx, components.TabsOptions{
		Variant:  components.TabsVariant(a.demoTabsVariant),
		Vertical: a.demoTabsVertical,
		Items: []components.TabItem{
			{Label: "概览", Icon: lucide.LayoutGrid()},
			{Label: "交互逻辑", Icon: lucide.Workflow()},
			{Label: "主题参数", Icon: lucide.Palette()},
		},
	}, func(i int) {
		descs := []string{
			"基于 ui.TabsBase 构建，自带无障碍角色与方向键切换。",
			"选中指示器通过 Match 键在标签间共享位置实现丝滑位移。",
			"三种视觉风格均消费当前 semantic Tokens，零硬编码色值。",
		}
		ui.Box(c).FillWidth().Padding(16).Radius(10).Background(tok.BgContainer).Border(1, tok.BorderSecondary).Children(func() {
			ui.Text(c, descs[i]).FontSize(13).TextColor(tok.Text)
		})
	})
}

func renderDemoMenu(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)
	items := []components.MenuItem{
		{Key: "open", Label: "打开预览", Hotkey: "mod+o", Icon: lucide.ExternalLink()},
		{Key: "copy", Label: "复制副本", Extra: "JSON", Hotkey: "mod+d", Icon: lucide.Copy()},
		{Divider: true},
		{Key: "disabled", Label: "导出 PDF（暂不可用）", Disabled: true, Icon: lucide.FileDown()},
		{Key: "delete", Label: "删除项目", Danger: true, Icon: lucide.Trash2()},
	}

	ui.Row(c).Wrap().Gap(14).AlignItems(ui.Center).Children(func() {
		chosen := components.DropdownMenu(c.Key("dm-dd"), &a.demoMenuOpen, components.MenuOptions{
			Items: items, OverlayID: "demo-dropdown",
		}, func(trigger ui.Element) {
			trigger.Height(32).PaddingX(14).Gap(6).Radius(tok.BorderRadiusSM).
				Background(tok.Primary).TextColor(tok.PrimaryForeground).
				AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
			if trigger.Hovered() {
				trigger.Background(tok.PrimaryHover)
			}
			trigger.Children(func() {
				ui.Icon(c, lucide.MoreHorizontal()).FontSize(14).TextColor(tok.PrimaryForeground)
				ui.Text(c, "操作菜单").FontSize(13).FontWeight(500).SingleLine()
			})
		})
		if chosen != "" {
			a.demoMenuLast = chosen
			a.toasts.Push(headless.ToastItem{ID: "menu", Title: "触发菜单动作", Description: chosen, Tone: headless.ToastInfo})
		}

		ctxZone := ui.Row(c.Key("dm-ctx")).
			Height(56).PaddingX(24).Radius(10).
			Background(tok.BgContainer).Border(1, tok.Border).BorderStyle(ui.BorderDashed).
			AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer)
		ctxZone.Children(func() {
			ui.Text(c, "在此区域右键点击（ContextMenu）").FontSize(12.5).TextColor(tok.TextSecondary)
		})
		if chosenCtx := components.ContextMenu(c, ctxZone, components.MenuOptions{Items: items, OverlayID: "demo-ctx"}); chosenCtx != "" {
			a.demoMenuLast = "ctx:" + chosenCtx
			a.toasts.Push(headless.ToastItem{ID: "menu", Title: "触发右键菜单", Description: chosenCtx, Tone: headless.ToastInfo})
		}
	})
	ui.Text(c, "最近触发："+a.demoMenuLast).FontSize(12).TextColor(tok.TextSecondary)
}

func renderDemoPopoverTooltip(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)
	components.SegmentedControl(c.Key("dp-side"), &a.demoSide, []string{"Above", "Below", "Left", "Right"}, false)
	side := components.OverlaySide(a.demoSide)

	ui.Row(c).FillWidth().MinHeight(120).AlignItems(ui.Center).Justify(ui.Center).Gap(20).Children(func() {
		tipBtn := components.PushButton(c.Key("dp-tip"), "悬停查看 Tooltip", components.PushButtonOptions{})
		components.Tooltip(c, tipBtn, "弹簧动画提示气泡 (662 stiffness)", side)

		popBtn := components.PushButton(c.Key("dp-pop"), "点击展开 Popover", components.PushButtonOptions{
			Variant: components.BtnPrimary,
		})
		components.PopoverWithID(c, popBtn, &a.demoPopoverOpen, side, "demo-popover", func() {
			ui.Column(c).Width(210).Gap(8).Children(func() {
				ui.Text(c, "四向锚点浮层").FontSize(13).FontWeight(600).TextColor(tok.Text)
				ui.Text(c, "5 层柔和阴影 + 1px 描边环，打开时自动登记至 OverlayStack。").FontSize(12).TextColor(tok.TextSecondary)
				if components.PushButton(c.Key("dp-close"), "关闭", components.PushButtonOptions{
					Size: components.SizeSmall, Variant: components.BtnFilled,
				}).Clicked() {
					a.demoPopoverOpen = false
				}
			})
		})
	})
}

func renderDemoButtons(a *galleryApp, c *ui.Context) {
	ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
		if components.PushButton(c.Key("b-pri"), "Primary", components.PushButtonOptions{Variant: components.BtnPrimary, Icon: lucide.Check()}).Clicked() {
			a.toasts.Push(headless.ToastItem{Title: "Primary clicked", Tone: headless.ToastSuccess})
		}
		components.PushButton(c.Key("b-def"), "Default", components.PushButtonOptions{Variant: components.BtnDefault})
		components.PushButton(c.Key("b-fil"), "Filled", components.PushButtonOptions{Variant: components.BtnFilled})
		components.PushButton(c.Key("b-dsh"), "Dashed", components.PushButtonOptions{Variant: components.BtnDashed})
		components.PushButton(c.Key("b-txt"), "Text", components.PushButtonOptions{Variant: components.BtnText})
		components.PushButton(c.Key("b-lnk"), "Link", components.PushButtonOptions{Variant: components.BtnLink})
	})
	ui.Row(c).Wrap().Gap(10).AlignItems(ui.Center).Children(func() {
		components.PushButton(c.Key("b-sm"), "Small", components.PushButtonOptions{Variant: components.BtnPrimary, Size: components.SizeSmall})
		components.PushButton(c.Key("b-md"), "Middle", components.PushButtonOptions{Variant: components.BtnPrimary, Size: components.SizeMiddle})
		components.PushButton(c.Key("b-lg"), "Large", components.PushButtonOptions{Variant: components.BtnPrimary, Size: components.SizeLarge})
		components.IconControl(c.Key("ic-1"), lucide.Settings(), components.IconControlOptions{Variant: components.IconOutlined, Title: "Outlined"})
		components.IconControl(c.Key("ic-2"), lucide.Pin(), components.IconControlOptions{Variant: components.IconFilled, Active: true, Title: "Pinned"})
		components.IconControl(c.Key("ic-3"), lucide.Trash2(), components.IconControlOptions{Variant: components.IconBorderless, Danger: true, Title: "Danger"})
	})
}

func renderDemoToggles(a *galleryApp, c *ui.Context) {
	ui.Column(c).Gap(14).Children(func() {
		ui.Row(c).Wrap().Gap(18).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				components.ToggleControl(c.Key("tg-a"), &a.demoSwitchA, components.ToggleOptions{})
				ui.Text(c, "Middle Switch").FontSize(12.5)
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				components.ToggleControl(c.Key("tg-b"), &a.demoSwitchB, components.ToggleOptions{Size: components.SizeSmall})
				ui.Text(c, "Small Switch").FontSize(12.5)
			})
			components.Checkbox(c.Key("cb-a"), &a.demoCheckA, "方形复选框", components.CheckboxOptions{})
			components.Checkbox(c.Key("cb-b"), &a.demoCheckInd, "半选态 (Indeterminate)", components.CheckboxOptions{Indeterminate: true, Shape: components.CheckboxCircle})
		})
		components.SegmentedControl(c.Key("tg-seg"), &a.demoSegIdx, []string{"日视图", "周视图", "月视图", "年视图"}, false)
	})
}

func renderDemoSliderProgress(a *galleryApp, c *ui.Context) {
	ui.Column(c).FillWidth().MaxWidth(440).Gap(16).Children(func() {
		components.RangeSlider(c.Key("rs-1"), &a.demoSlider, components.RangeSliderOptions{Min: 0, Max: 100, Step: 1})
		components.ActiveProgress(c.Key("ap-1"), float32(a.demoSlider), true)
	})
}

func renderDemoInputs(a *galleryApp, c *ui.Context) {
	ui.Column(c).FillWidth().MaxWidth(440).Gap(12).Children(func() {
		components.Input(c.Key("in-1"), &a.demoInput, components.InputOptions{Placeholder: "Outlined input"})
		components.PasswordInput(c.Key("in-pw"), &a.demoPassword, components.InputOptions{Placeholder: "Password"})
		components.SearchBox(c.Key("in-sb"), &a.demoSearch, components.SearchOptions{Placeholder: "输入关键词…", ShortKey: "mod+k"})
		components.TextArea(c.Key("in-ta"), &a.demoTextArea, components.TextAreaOptions{MinRows: 2, MaxRows: 5, Variant: components.FieldFilled})
	})
}

func renderDemoHotkey(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)
	ui.Column(c).FillWidth().MaxWidth(380).Gap(10).Children(func() {
		components.HotkeyInput(c.Key("hk-in"), &a.demoHotkey, "mod+k")
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "持久化值:").FontSize(12).TextColor(tok.TextSecondary)
			ui.Text(c, a.demoHotkey).Font("monospace").FontSize(12).FontWeight(600).TextColor(tok.Primary)
		})
	})
}

func renderDemoTagAlert(a *galleryApp, c *ui.Context) {
	ui.Row(c).Wrap().Gap(8).Children(func() {
		components.Tag(c, "默认 Filled", components.TagOptions{})
		components.Tag(c, "Primary", components.TagOptions{Color: components.TagPrimary, Round: true})
		components.Tag(c, "Success", components.TagOptions{Color: components.TagSuccess, Variant: components.TagOutlined})
		components.Tag(c, "Warning", components.TagOptions{Color: components.TagWarning, Variant: components.TagSolid})
		components.Tag(c, "Info", components.TagOptions{Color: components.TagInfo, Round: true})
		components.Tag(c, "Error", components.TagOptions{Color: components.TagError, Variant: components.TagOutlined})
	})
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		components.Alert(c.Key("al-1"), "已接入 8 色中国风与 Neinote 6 套现代色板", components.AlertOptions{
			Type: components.AlertInfo, Description: "点击右上角 × 可关闭此横幅；点上方 Reset 恢复。", Closed: &a.demoAlertClosed,
		})
		components.Alert(c.Key("al-2"), "透明度铁律", components.AlertOptions{
			Type: components.AlertWarning, Variant: components.AlertOutlined,
			Description: "ui.RGBA 的第 4 参数 alpha 必须为 [0.0, 1.0] 浮点数。", Closed: &a.demoAlertWarnOff,
		})
	})
}

func renderDemoSurfaces(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)
	ui.Row(c).FillWidth().Gap(14).Wrap().Children(func() {
		components.PanelCard(c, ui.Column(c).Width(200).Padding(16).Gap(4)).Children(func() {
			ui.Text(c, "L1 · PanelCard").FontSize(13).FontWeight(700).TextColor(tok.Text)
			ui.Text(c, "主内容纸面 + 柔化细边框").FontSize(11.5).TextColor(tok.TextSecondary)
		})
		components.FloatingPill(c, ui.Column(c).Width(200).Padding(16).Gap(4)).Children(func() {
			ui.Text(c, "L2 · FloatingPill").FontSize(13).FontWeight(700).TextColor(tok.Text)
			ui.Text(c, "悬浮工具条 / 胶囊面").FontSize(11.5).TextColor(tok.TextSecondary)
		})
		components.FloatingOverlay(c, ui.Column(c).Width(200).Padding(16).Gap(4)).Children(func() {
			ui.Text(c, "L3 · FloatingOverlay").FontSize(13).FontWeight(700).TextColor(tok.Text)
			ui.Text(c, "半透明浮层 + 主题色微光").FontSize(11.5).TextColor(tok.TextSecondary)
		})
	})
}
