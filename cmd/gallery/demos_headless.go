package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/components"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/icons/lucide"
	"github.com/Uno5and/su/theme"
)

var demoCardSpec = headless.JSONDragSpec[dragCard](
	transfer.Format("application/x-su-gallery-card"),
	func(c dragCard) string { return c.Title },
)

func renderDemoPresent(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)

	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		if components.PushButton(c.Key("pr-banner"), "切换内联横幅", components.PushButtonOptions{
			Variant: components.BtnPrimary,
		}).Clicked() {
			a.presentBannerOpen = !a.presentBannerOpen
		}
		if components.PushButton(c.Key("pr-drawer"), "切换滑出抽屉", components.PushButtonOptions{}).Clicked() {
			a.presentDrawerOpen = !a.presentDrawerOpen
		}
		if components.PushButton(c.Key("pr-modal"), "打开保活弹窗", components.PushButtonOptions{}).Clicked() {
			a.presentModalOpen = true
		}
	})

	headless.PresentPanel(c, "demo-banner", a.presentBannerOpen, headless.DefaultPanelMotion(), func(shown float32, closing bool) {
		state := "已挂载 (entered)"
		if closing {
			state = "退场动画保活中 (closing)"
		}
		ui.Row(c).FillWidth().Padding(12, 14).Radius(10).
			Background(tok.PrimaryBg).Border(1, tok.PrimaryBorder).
			Opacity(shown).Scale(0.96+0.04*shown, 0.96+0.04*shown).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).
			Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Icon(c, lucide.Sparkles()).FontSize(16).TextColor(tok.Primary)
					ui.Text(c, fmt.Sprintf("PresentPanel · 进度 %.2f · %s", shown, state)).FontSize(12.5).FontWeight(600).TextColor(tok.Text)
				})
				if components.IconControl(c.Key("pr-x"), lucide.X(), components.IconControlOptions{Size: components.SizeSmall}).Clicked() {
					a.presentBannerOpen = false
				}
			})
	})

	headless.PresentPanel(c, "demo-drawer", a.presentDrawerOpen, headless.DefaultPanelMotion(), func(shown float32, _ bool) {
		ui.Column(c).FillWidth().Padding(14).Radius(10).
			Background(tok.BgContainer).Border(1, tok.Border).
			Opacity(shown).Translate(0, (1-shown)*12).Gap(6).
			Children(func() {
				ui.Text(c, "Animated Drawer Panel").FontSize(13).FontWeight(600).TextColor(tok.Text)
				ui.Text(c, "即使 open 已经置为 false，子树依然保活直到 shown 衰减至 0。").FontSize(12).TextColor(tok.TextSecondary)
			})
	})

	components.Modal(c, &a.presentModalOpen, components.ModalOptions{
		Title: "PresentDialog 退场动画演示", OverlayID: "present-demo-modal",
	}, func() {
		ui.Text(c, "点击取消、右上角 ×、遮罩或按 Esc，观察弹窗缩放淡出而不是瞬间消失。").FontSize(13).TextColor(tok.TextSecondary)
	})
}

func renderDemoOverlayStack(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)
	ids := a.stack.ActiveIDs()
	canNest := a.stack.CanOpenNestedPopover()

	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		if components.PushButton(c.Key("ov-l1"), "打开 L1 弹窗", components.PushButtonOptions{
			Variant: components.BtnPrimary,
		}).Clicked() {
			a.overlayLayer1Open = true
		}
		if components.PushButton(c.Key("ov-l2"), "打开 L2 高优弹窗", components.PushButtonOptions{}).Clicked() {
			a.overlayLayer2Open = true
		}
		if components.PushButton(c.Key("ov-esc"), "模拟按 Esc 关顶层", components.PushButtonOptions{
			Variant: components.BtnFilled,
		}).Clicked() {
			if a.stack.DismissTop() {
				a.overlayLastEvent = "手动调用 DismissTop() 关闭了最顶层"
			} else {
				a.overlayLastEvent = "叠层为空，无事发生"
			}
		}
	})

	ui.Row(c).FillWidth().Padding(12, 14).Radius(10).Background(tok.BgContainer).Border(1, tok.BorderSecondary).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Wrap().Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			components.Tag(c, fmt.Sprintf("活跃层数: %d", len(ids)), components.TagOptions{Color: components.TagInfo, Round: true})
			stackText := "空"
			if len(ids) > 0 {
				stackText = strings.Join(ids, " → ")
			}
			ui.Text(c, "栈顺序(顶→底): "+stackText).Font("monospace").FontSize(12).TextColor(tok.Text)
		})
		guardColor := components.TagSuccess
		guardText := "允许打开 Popover"
		if !canNest {
			guardColor = components.TagWarning
			guardText = "防嵌套守卫已拦截 Popover"
		}
		components.Tag(c, guardText, components.TagOptions{Color: guardColor})
	})

	ui.Text(c, "最近事件："+a.overlayLastEvent).FontSize(12).TextColor(tok.TextSecondary)

	components.Modal(c, &a.overlayLayer1Open, components.ModalOptions{
		Title: "L1 基础弹窗 (Priority 40)", OverlayID: "layer-1-modal", Priority: headless.PriorityModal,
	}, func() {
		ui.Column(c).Gap(10).Children(func() {
			ui.Text(c, "红线示例：不要在弹窗内再嵌套 Popover，改用内联折叠条或高优先级子弹窗。").FontSize(12.5).TextColor(tok.TextSecondary)
			ui.Row(c).Gap(8).Children(func() {
				if components.PushButton(c.Key("ov-inline"), "内联展开筛选条", components.PushButtonOptions{Size: components.SizeSmall}).Clicked() {
					a.overlayInlineOpen = !a.overlayInlineOpen
				}
				if components.PushButton(c.Key("ov-open-l2"), "叠加 L2 子弹窗", components.PushButtonOptions{
					Variant: components.BtnPrimary, Size: components.SizeSmall,
				}).Clicked() {
					a.overlayLayer2Open = true
				}
			})
			if a.overlayInlineOpen {
				ui.Box(c).Padding(10).Radius(8).Background(tok.FillTertiary).Children(func() {
					ui.Text(c, "✓ 安全内联展开区：不会触发 click-outside 闪退").FontSize(12).TextColor(tok.SuccessText)
				})
			}
		})
	})

	components.Modal(c, &a.overlayLayer2Open, components.ModalOptions{
		Title: "L2 高优先级子弹窗 (Priority 50)", Width: 380, OverlayID: "layer-2-confirm", Priority: headless.PriorityPalette,
	}, func() {
		ui.Text(c, "现在按 Esc，会优先关闭此 L2 弹窗，保留底下的 L1 弹窗。").FontSize(12.5).TextColor(tok.TextSecondary)
	})
}

func renderDemoToastBus(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)

	ui.Row(c).Wrap().Gap(8).Children(func() {
		if components.PushButton(c.Key("tb-info"), "Info", components.PushButtonOptions{}).Clicked() {
			a.toasts.Push(headless.ToastItem{Title: "提示信息", Description: "已同步主题配置。", Tone: headless.ToastInfo})
		}
		if components.PushButton(c.Key("tb-ok"), "Success", components.PushButtonOptions{Variant: components.BtnPrimary}).Clicked() {
			a.toasts.Push(headless.ToastItem{Title: "保存成功", Description: "变更已写入本地快照。", Tone: headless.ToastSuccess})
		}
		if components.PushButton(c.Key("tb-warn"), "Warning", components.PushButtonOptions{}).Clicked() {
			a.toasts.Push(headless.ToastItem{Title: "注意", Description: "当前处于离线模式。", Tone: headless.ToastWarning})
		}
		if components.PushButton(c.Key("tb-err"), "Error", components.PushButtonOptions{}).Clicked() {
			a.toasts.Push(headless.ToastItem{Title: "请求失败", Description: "连接超时，请重试。", Tone: headless.ToastError})
		}
		if components.PushButton(c.Key("tb-act"), "带动作 Toast", components.PushButtonOptions{Variant: components.BtnFilled}).Clicked() {
			a.toasts.Push(headless.ToastItem{
				ID: "undo-demo", Title: "已归档 1 项笔记", Tone: headless.ToastInfo,
				ActionLabel: "撤销",
				OnAction: func() {
					a.toasts.Push(headless.ToastItem{Title: "已撤销归档", Tone: headless.ToastSuccess})
				},
			})
		}
		if components.PushButton(c.Key("tb-prog"), "模拟字体下载 (原地进度)", components.PushButtonOptions{
			Variant: components.BtnDashed, Icon: lucide.Download(),
		}).Clicked() {
			a.startSimulatedProgress()
		}
	})

	ui.Text(c, "悬停在右下角 Toast 上可暂停自动关闭倒计时；同一 ID 的进度 Toast 会原地更新并在 100% 时自动转为成功态。").FontSize(12).TextColor(tok.TextSecondary)
}

func (a *galleryApp) startSimulatedProgress() {
	go func() {
		steps := []struct {
			pct  float32
			desc string
		}{
			{15, "连接 CDN…"},
			{42, "下载 LXGWMarkerGothic.ttf (42%)"},
			{78, "校验 SHA-256 摘要…"},
			{100, "已注册字体"},
		}
		for _, s := range steps {
			title := "下载霞鹜晰黑"
			if s.pct >= 100 {
				title = "字体下载完成"
			}
			a.toasts.UpdateProgress("font-sim", title, s.pct, s.desc)
			if s.pct < 100 {
				time.Sleep(550 * time.Millisecond)
			}
		}
	}()
}

func renderDemoTypedDrag(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)
	colTitles := [3]string{"待办", "进行中", "已完成"}

	hint := "提示：桌面端可直接拖拽卡片到目标列；WASM/触屏可点击卡片选中，再点击目标列移入。"
	if a.dragSess.Active {
		hint = fmt.Sprintf("已选中卡片「%s」— 请点击任意目标列放置（或点取消）", a.dragSess.Label)
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
		ui.Text(c, hint).FontSize(12).TextColor(tok.TextSecondary)
		if a.dragSess.Active {
			if components.PushButton(c.Key("dg-cancel"), "取消选择", components.PushButtonOptions{
				Size: components.SizeSmall, Variant: components.BtnText,
			}).Clicked() {
				a.dragSess.Cancel()
			}
		}
	})

	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Start).Children(func() {
		for ci := 0; ci < 3; ci++ {
			colIdx := ci
			col := ui.Column(c.Key(fmt.Sprintf("dg-col-%d", colIdx))).
				Grow(1).MinWidth(0).MinHeight(170).Padding(10).Radius(10).
				Background(tok.BgContainer).Border(1, tok.BorderSecondary).Gap(8)

			over := headless.IsDragOver(col, demoCardSpec)
			if over || a.dragSess.Active {
				col.Border(1.2, tok.PrimaryBorder)
				if over {
					col.Background(tok.PrimaryBg)
				}
			}

			if dropped, ok := headless.ReadDrop(col, demoCardSpec); ok {
				a.moveDragCard(dropped, colIdx)
			}

			col.Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					ui.Text(c, colTitles[colIdx]).FontSize(12.5).FontWeight(600).TextColor(tok.Text)
					ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
						components.Tag(c, fmt.Sprintf("%d", len(a.dragCols[colIdx])), components.TagOptions{Size: components.SizeSmall})
						if a.dragSess.Active {
							if components.PushButton(c.Key(fmt.Sprintf("dg-drop-%d", colIdx)), "移到此处", components.PushButtonOptions{
								Size: components.SizeSmall, Variant: components.BtnFilled,
							}).Clicked() {
								if card, ok := a.dragSess.Take(); ok {
									a.moveDragCard(card, colIdx)
								}
							}
						}
					})
				})

				for _, card := range a.dragCols[colIdx] {
					cd := card
					picked := a.dragSess.Active && a.dragSess.Payload.ID == cd.ID
					el := ui.Row(c.Key("dg-card-"+cd.ID)).
						FillWidth().Padding(9, 10).Radius(8).
						Background(tok.BgLayout).Border(1, tok.BorderSecondary).
						AlignItems(ui.Center).Justify(ui.SpaceBetween).Cursor(ui.CursorPointer)
					if picked {
						el.Background(tok.PrimaryBg).Border(1.5, tok.Primary)
					} else if el.Hovered() {
						el.Border(1, tok.Border)
					}
					headless.AttachDrag(el, demoCardSpec, cd, nil, transfer.DragOptions{})
					el.Children(func() {
						ui.Text(c, cd.Title).FontSize(12.5).FontWeight(500).TextColor(tok.Text).SingleLine()
						components.Tag(c, cd.Tag, components.TagOptions{Size: components.SizeSmall, Color: components.TagPrimary})
					})
					if el.Clicked() {
						if picked {
							a.dragSess.Cancel()
						} else {
							a.dragSess.Start(cd, cd.Title)
						}
					}
				}
			})
		}
	})
}

func (a *galleryApp) moveDragCard(card dragCard, targetCol int) {
	colNames := [3]string{"待办", "进行中", "已完成"}
	for ci := 0; ci < 3; ci++ {
		filtered := a.dragCols[ci][:0]
		for _, existing := range a.dragCols[ci] {
			if existing.ID != card.ID {
				filtered = append(filtered, existing)
			}
		}
		a.dragCols[ci] = filtered
	}
	a.dragCols[targetCol] = append(a.dragCols[targetCol], card)
	a.toasts.Push(headless.ToastItem{
		ID: "drag-move", Title: "已移动卡片", Description: fmt.Sprintf("「%s」→ %s", card.Title, colNames[targetCol]), Tone: headless.ToastSuccess,
	})
}

func renderDemoFocusNav(a *galleryApp, c *ui.Context) {
	tok := theme.TokensOf(c)
	items := []string{"Present — 进退场保活", "OverlayStack — 叠层与 Esc", "ToastBus — 通知队列", "TypedDrag — 泛型拖放", "FocusCue — 焦点回落"}

	ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Start).Children(func() {
		listBox := ui.Column(c.Key("fn-list")).
			Grow(1).MinWidth(0).Padding(8).Radius(10).
			Background(tok.BgContainer).Border(1, tok.BorderSecondary).Gap(4).Focusable()
		a.navReturnCue.Apply(listBox)
		if confirmed, _ := a.navList.HandleKeys(c, listBox, len(items)); confirmed {
			a.navConfirmed = items[a.navList.Index]
			a.toasts.Push(headless.ToastItem{
				ID: "nav-ok", Title: "Enter 确认选择", Description: a.navConfirmed, Tone: headless.ToastSuccess,
			})
		}
		listBox.Children(func() {
			ui.Text(c, "点击此列表获得焦点，然后用 ↑ / ↓ / Home / End / Enter 操作").FontSize(11.5).TextColor(tok.TextTertiary).Padding(2, 6)
			for i, label := range items {
				selected := i == a.navList.Index
				row := ui.ButtonBase(c.Key(fmt.Sprintf("fn-item-%d", i))).
					FillWidth().Height(32).PaddingX(10).Radius(7).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Cursor(ui.CursorPointer)
				if selected {
					row.Background(tok.PrimaryBg).Border(1, tok.PrimaryBorder)
				} else if row.Hovered() {
					row.Background(tok.FillTertiary)
				}
				row.Children(func() {
					ui.Text(c, label).FontSize(12.5).FontWeight(500).TextColor(tok.Text)
					if selected {
						ui.Icon(c, lucide.CornerDownLeft()).FontSize(13).TextColor(tok.Primary)
					}
				})
				if row.Clicked() {
					a.navList.Index = i
					a.navConfirmed = label
				}
			}
		})

		ui.Column(c).Width(250).Shrink(0).Padding(12).Radius(10).
			Background(tok.BgContainer).Border(1, tok.BorderSecondary).Gap(10).Children(func() {
			ui.Text(c, "当前确认项").FontSize(11.5).FontWeight(600).TextColor(tok.TextSecondary)
			ui.Text(c, a.navConfirmed).FontSize(12.5).FontWeight(600).TextColor(tok.Primary)
			if components.PushButton(c.Key("fn-cue"), "聚焦回左侧列表 (FocusCue)", components.PushButtonOptions{
				Size: components.SizeSmall, Variant: components.BtnFilled,
			}).Clicked() {
				a.navReturnCue.Request()
			}
			components.HorizontalDivider(c)
			ui.Text(c, "快捷键注册表").FontSize(11.5).FontWeight(600).TextColor(tok.TextSecondary)
			for _, sc := range a.shortcuts.Entries() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
					ui.Text(c, sc.Label).FontSize(11.5).TextColor(tok.TextSecondary)
					components.Keycap(c, sc.Keys, components.SizeSmall)
				})
			}
		})
	})
}
