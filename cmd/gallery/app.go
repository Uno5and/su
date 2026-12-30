package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/components"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/icons/lucide"
	"github.com/Uno5and/su/theme"
)

type uiCtx = ui.Context

type dragCard struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Tag   string `json:"tag"`
}

type galleryApp struct {
	invalidateFn func()

	entries        []docEntry
	activeSection  sectionID
	activeID       string
	sidebarOpen    bool
	sidebarFilter  string
	contentTab     int // 0: Preview, 1: Code
	paletteID      string
	appearanceOpen bool

	stack     *headless.OverlayStack
	toasts    *headless.ToastBus
	shortcuts *headless.ShortcutRegistry

	// Command Palette (Ctrl+K)
	paletteOpen     bool
	paletteQuery    string
	paletteNav      headless.ListNav
	paletteFocusCue headless.FocusCue
	searchBtnCue    headless.FocusCue

	// Headless demo states
	presentModalOpen  bool
	presentBannerOpen bool
	presentDrawerOpen bool
	overlayLayer1Open bool
	overlayLayer2Open bool
	overlayInlineOpen bool
	overlayLastEvent  string
	progressPct       float32
	dragCols          [3][]dragCard
	dragSess          headless.DragSession[dragCard]
	navList           headless.ListNav
	navConfirmed      string
	navReturnCue      headless.FocusCue

	// Component demo states
	demoModalOpen    bool
	demoFlushOpen    bool
	demoSettingsTab  int
	demoTabsIdx      int
	demoTabsVariant  int
	demoTabsVertical bool
	demoMenuOpen     bool
	demoMenuLast     string
	demoPopoverOpen  bool
	demoSide         int
	demoSwitchA      bool
	demoSwitchB      bool
	demoCheckA       bool
	demoCheckInd     bool
	demoSegIdx       int
	demoSlider       float64
	demoInput        string
	demoPassword     string
	demoSearch       string
	demoTextArea     string
	demoHotkey       string
	demoAlertClosed  bool
	demoAlertWarnOff bool

	// Icon explorer state
	iconSetIdx int // 0: Lucide (183), 1: Phosphor Thin (43)
	iconQuery  string
}

func newGalleryApp() *galleryApp {
	a := &galleryApp{
		entries:       buildCatalog(),
		activeSection: secHeadless,
		activeID:      "present",
		sidebarOpen:   true,
		paletteID:     string(theme.PaletteChinaIvory),
		stack:         headless.NewOverlayStack(),
		toasts:        headless.NewToastBus(),
		shortcuts:     &headless.ShortcutRegistry{},
	}
	a.shortcuts.Add("Mod+K", "打开命令搜索面板", "全局")
	a.shortcuts.Add("Esc", "按优先级关闭最顶层浮层", "全局")
	a.shortcuts.Add("↑ / ↓ / Enter", "在列表中导航并确认", "交互")
	a.resetAllDemos()

	a.toasts.SetOnChange(func() {
		a.invalidate()
	})
	return a
}

func (a *galleryApp) setInvalidate(fn func()) {
	a.invalidateFn = fn
}

func (a *galleryApp) invalidate() {
	if a.invalidateFn != nil {
		a.invalidateFn()
	}
}

func (a *galleryApp) resetAllDemos() {
	a.presentModalOpen = false
	a.presentBannerOpen = true
	a.presentDrawerOpen = false
	a.overlayLayer1Open = false
	a.overlayLayer2Open = false
	a.overlayInlineOpen = false
	a.overlayLastEvent = "尚未触发关闭"
	a.progressPct = 0
	a.dragCols = [3][]dragCard{
		{
			{ID: "c1", Title: "整理设计 Token", Tag: "主题"},
			{ID: "c2", Title: "抽离 OverlayStack", Tag: "交互"},
		},
		{
			{ID: "c3", Title: "迁移 Lucide 图标", Tag: "图标"},
		},
		{
			{ID: "c4", Title: "打通 WASM 预览", Tag: "展厅"},
		},
	}
	a.dragSess.Cancel()
	a.navList.Index = 0
	a.navConfirmed = "尚未选择"

	a.demoModalOpen = false
	a.demoFlushOpen = false
	a.demoSettingsTab = 0
	a.demoTabsIdx = 0
	a.demoTabsVariant = 0
	a.demoTabsVertical = false
	a.demoMenuOpen = false
	a.demoMenuLast = "—"
	a.demoPopoverOpen = false
	a.demoSide = 1
	a.demoSwitchA = true
	a.demoSwitchB = false
	a.demoCheckA = true
	a.demoCheckInd = false
	a.demoSegIdx = 1
	a.demoSlider = 62
	a.demoInput = "su · 素"
	a.demoPassword = "mygo-native-ui"
	a.demoSearch = ""
	a.demoTextArea = "基于 MyGo v0.11.1 的纯 Go 主题、组件与交互底座。"
	a.demoHotkey = "mod+k"
	a.demoAlertClosed = false
	a.demoAlertWarnOff = false
}

func (a *galleryApp) selectSection(sec sectionID) {
	a.activeSection = sec
	for _, e := range a.entries {
		if e.Section == sec {
			a.activeID = e.ID
			a.contentTab = 0
			return
		}
	}
}

func (a *galleryApp) selectEntry(e docEntry) {
	a.activeSection = e.Section
	a.activeID = e.ID
	a.contentTab = 0
}

func (a *galleryApp) activeEntry() docEntry {
	for _, e := range a.entries {
		if e.ID == a.activeID {
			return e
		}
	}
	return a.entries[0]
}

func (a *galleryApp) sectionEntries(sec sectionID, filter string) []docEntry {
	q := strings.ToLower(strings.TrimSpace(filter))
	var out []docEntry
	for _, e := range a.entries {
		if e.Section != sec {
			continue
		}
		if q != "" &&
			!strings.Contains(strings.ToLower(e.Title), q) &&
			!strings.Contains(strings.ToLower(e.Category), q) &&
			!strings.Contains(strings.ToLower(e.Summary), q) {
			continue
		}
		out = append(out, e)
	}
	return out
}

func (a *galleryApp) view(c *ui.Context) {
	preset, tok := theme.Apply(c, a.paletteID)

	headless.WithOverlayStack(c, a.stack, func() {
		// Global shortcuts (Cmd+K / Ctrl+K opens Command Palette, Esc dismisses top overlay).
		if c.Shortcut(ui.Ctrl, ui.KeyK) || c.Shortcut(ui.Super, ui.KeyK) {
			a.paletteOpen = !a.paletteOpen
			if a.paletteOpen {
				a.paletteQuery = ""
				a.paletteNav.Index = 0
				a.paletteFocusCue.Request()
			} else {
				a.searchBtnCue.Request()
			}
		}
		if a.stack.HandleEscape(c) {
			a.overlayLastEvent = "Esc 关闭了最顶层浮层"
		}

		ui.Column(c).Fill().Background(tok.BgLayout).TextColor(tok.Text).Children(func() {
			a.renderTopBar(c, preset, tok)

			ui.Row(c).Grow(1).MinHeight(0).WidthPercent(100).Children(func() {
				if a.sidebarOpen {
					a.renderSidebar(c, tok)
				}
				padLeft := float32(0)
				if !a.sidebarOpen {
					padLeft = 8
				}
				ui.Box(c).Grow(1).MinWidth(0).FillHeight().Padding(0, 8, 8, padLeft).Children(func() {
					ui.Column(c).
						Fill().
						Radius(10).
						Clip().
						Background(tok.BgContainer).
						Border(1, tok.BorderSecondary.Alpha(0.85)).
						Children(func() {
							a.renderMainStage(c, tok)
						})
				})
			})
		})

		a.renderCommandPalette(c, tok)
		components.ToastViewport(c, a.toasts)
	})
}

func (a *galleryApp) renderTopBar(c *ui.Context, preset *theme.PalettePreset, tok *theme.Tokens) {
	bar := c.TitleBar()
	padLeft := bar.Left + 12
	padRight := bar.Right + 14

	ui.Row(c).
		WidthPercent(100).
		Height(52).
		Padding(0, padRight, 0, padLeft).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(10).
		DragWindow().
		Shrink(0).
		Children(func() {
			// Left cluster: sidebar toggle, brand mark, section tabs
			ui.Row(c).AlignItems(ui.Center).Gap(10).MinWidth(0).Children(func() {
				toggleBtn := components.IconControl(c.Key("nav-sidebar"), lucide.PanelLeft(), components.IconControlOptions{
					Size: components.SizeSmall, Title: "切换侧栏", Active: a.sidebarOpen,
				})
				if toggleBtn.Clicked() {
					a.sidebarOpen = !a.sidebarOpen
				}

				ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0).Children(func() {
					ui.Box(c).Size(24, 24).Radius(6).Background(tok.Primary).
						AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						ui.Text(c, "素").FontSize(13).FontWeight(700).TextColor(tok.PrimaryForeground)
					})
					ui.Text(c, "su").FontSize(15).FontWeight(700).TextColor(tok.TextHeading).SingleLine()
					components.Tag(c, "UI", components.TagOptions{Size: components.SizeSmall, Color: components.TagPrimary})
				})

				ui.Box(c).Width(1).Height(18).Background(tok.BorderSecondary).Shrink(0)

				ui.Row(c).AlignItems(ui.Center).Gap(2).Children(func() {
					for _, sec := range sections {
						active := a.activeSection == sec.ID
						btn := ui.ButtonBase(c.Key("sec-" + string(sec.ID))).
							Height(30).PaddingX(10).Radius(7).
							AlignItems(ui.Center).Cursor(ui.CursorPointer)
						fg := tok.TextSecondary
						if active {
							btn.Background(tok.BgContainer).Border(1, tok.BorderSecondary.Alpha(0.85))
							fg = tok.Text
						} else if btn.Hovered() {
							btn.Background(tok.FillTertiary)
							fg = tok.Text
						}
						btn.Children(func() {
							ui.Text(c, sec.Label).FontSize(13).FontWeight(600).TextColor(fg).SingleLine()
						})
						if btn.Clicked() {
							a.selectSection(sec.ID)
						}
					}
				})
			})

			// Right cluster: Ctrl+K search trigger, Appearance popover, light/dark toggle, GitHub link
			ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(0).Children(func() {
				searchTrigger := ui.ButtonBase(c.Key("tb-cmdk")).
					Height(30).Width(176).PaddingX(10).Radius(8).
					Background(tok.BgContainer).Border(1, tok.BorderSecondary).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Cursor(ui.CursorPointer)
				a.searchBtnCue.Apply(searchTrigger)
				if searchTrigger.Hovered() {
					searchTrigger.Border(1, tok.Border)
				}
				searchTrigger.Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Icon(c, lucide.Search()).FontSize(13).TextColor(tok.TextTertiary)
						ui.Text(c, "Search").FontSize(12).TextColor(tok.TextSecondary).SingleLine()
					})
					components.Keycap(c, "mod+k", components.SizeSmall)
				})
				if searchTrigger.Clicked() {
					a.paletteOpen = true
					a.paletteQuery = ""
					a.paletteNav.Index = 0
					a.paletteFocusCue.Request()
				}

				appearBtn := components.PushButton(c.Key("tb-appear"), "Appearance", components.PushButtonOptions{
					Size: components.SizeSmall, Icon: lucide.SlidersHorizontal(),
				}).Height(30)
				components.PopoverWithID(c, appearBtn, &a.appearanceOpen, components.OverlayBelow, "appearance-pop", func() {
					ui.Column(c).Width(260).Gap(8).Children(func() {
						ui.Text(c, "中国风 8 色（默认）").FontSize(11).FontWeight(600).TextColor(tok.TextSecondary)
						a.renderPresetChips(c, tok, "chinese")
						components.HorizontalDivider(c)
						ui.Text(c, "Neinote_X 现代色板").FontSize(11).FontWeight(600).TextColor(tok.TextSecondary)
						a.renderPresetChips(c, tok, "modern")
					})
				})

				modeIcon := lucide.Moon()
				if preset.IsDark {
					modeIcon = lucide.Sun()
				}
				if components.IconControl(c.Key("tb-dark"), modeIcon, components.IconControlOptions{
					Size: components.SizeSmall, Title: "切换明暗底色",
				}).Clicked() {
					if preset.IsDark {
						a.paletteID = string(theme.PaletteChinaIvory)
					} else {
						a.paletteID = string(theme.PaletteChinaInk)
					}
					a.toasts.Push(headless.ToastItem{
						ID: "theme-switch", Title: "已切换主题", Description: theme.Get(a.paletteID).Name, Tone: headless.ToastInfo,
					})
				}

				if components.IconControl(c.Key("tb-gh"), lucide.ExternalLink(), components.IconControlOptions{
					Size: components.SizeSmall, Title: "GitHub: Uno5and/su",
				}).Clicked() {
					c.OpenURL("https://github.com/Uno5and/su")
				}
			})
		})
}

func (a *galleryApp) renderPresetChips(c *ui.Context, tok *theme.Tokens, group string) {
	ui.Column(c).Gap(4).Children(func() {
		for _, p := range theme.AllPalettes() {
			if p.Group != group {
				continue
			}
			preset := p
			selected := a.paletteID == string(preset.ID)
			row := ui.ButtonBase(c.Key("pop-preset-" + string(preset.ID))).
				WidthPercent(100).Height(30).PaddingX(8).Radius(7).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Cursor(ui.CursorPointer)
			if selected {
				row.Background(tok.PrimaryBg).Border(1, tok.PrimaryBorder)
			} else if row.Hovered() {
				row.Background(tok.FillTertiary)
			}
			row.Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Box(c).Size(12, 12).Radius(999).Background(ui.Hex(preset.PrimaryHex)).Border(1, tok.BorderSecondary)
					ui.Box(c).Size(12, 12).Radius(999).Background(ui.Hex(preset.BgHex)).Border(1, tok.Border)
					ui.Text(c, preset.Name).FontSize(12).FontWeight(500).TextColor(tok.Text).SingleLine()
				})
				if selected {
					ui.Icon(c, lucide.Check()).FontSize(13).TextColor(tok.Primary)
				}
			})
			if row.Clicked() {
				a.paletteID = string(preset.ID)
				a.appearanceOpen = false
				a.toasts.Push(headless.ToastItem{
					ID: "theme-switch", Title: "已应用主题", Description: preset.Name, Tone: headless.ToastSuccess,
				})
			}
		}
	})
}

func (a *galleryApp) renderSidebar(c *ui.Context, tok *theme.Tokens) {
	items := a.sectionEntries(a.activeSection, a.sidebarFilter)
	totalInSec := len(a.sectionEntries(a.activeSection, ""))

	ui.Column(c).Width(236).Shrink(0).FillHeight().Padding(4, 10, 12, 12).Gap(10).Children(func() {
		ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Box(c).Grow(1).MinWidth(0).Children(func() {
				components.SearchBox(c.Key("sb-filter"), &a.sidebarFilter, components.SearchOptions{
					Size: components.SizeSmall, Placeholder: fmt.Sprintf("Filter %s", a.activeSection),
				})
			})
			ui.Text(c, fmt.Sprintf("%d", totalInSec)).FontSize(11).TextColor(tok.TextTertiary).Shrink(0)
		})

		ui.Scroll(c.Key("sb-scroll")).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				// Group entries preserving order.
				var catOrder []string
				grouped := map[string][]docEntry{}
				for _, e := range items {
					if _, seen := grouped[e.Category]; !seen {
						catOrder = append(catOrder, e.Category)
					}
					grouped[e.Category] = append(grouped[e.Category], e)
				}
				for _, cat := range catOrder {
					list := grouped[cat]
					ui.Row(c).FillWidth().Padding(8, 8, 4, 8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, cat).FontSize(11.5).FontWeight(600).TextColor(tok.TextSecondary)
						ui.Text(c, fmt.Sprintf("%d", len(list))).FontSize(11).TextColor(tok.TextTertiary)
					})
					for _, e := range list {
						entry := e
						selected := a.activeID == entry.ID
						btn := ui.ButtonBase(c.Key("nav-" + entry.ID)).
							FillWidth().Height(30).PaddingX(10).Radius(7).
							AlignItems(ui.Center).Justify(ui.Start).Cursor(ui.CursorPointer)
						fg := tok.TextSecondary
						fw := 500
						if selected {
							btn.Background(tok.BgContainer).Border(1, tok.BorderSecondary.Alpha(0.75))
							fg = tok.Text
							fw = 600
						} else if btn.Hovered() {
							btn.Background(tok.FillTertiary)
							fg = tok.Text
						}
						btn.Children(func() {
							ui.Text(c, entry.Title).FontSize(12.5).FontWeight(fw).TextColor(fg).SingleLine()
						})
						if btn.Clicked() {
							a.selectEntry(entry)
						}
					}
				}
				if len(items) == 0 {
					ui.Text(c, "无匹配项").FontSize(12).TextColor(tok.TextTertiary).Padding(12, 8)
				}
			})
		})

		ui.Row(c).FillWidth().Padding(6, 6, 0, 6).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, "su · MyGo v0.11.1").FontSize(11).TextColor(tok.TextTertiary)
			ui.Text(c, "WASM Ready").FontSize(10.5).TextColor(tok.Success)
		})
	})
}

func (a *galleryApp) renderMainStage(c *ui.Context, tok *theme.Tokens) {
	entry := a.activeEntry()
	ui.Scroll(c.Key("stage-scroll-" + entry.ID)).Fill().Children(func() {
		ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(24, 28, 40, 28).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(920).Gap(18).Children(func() {
				// Breadcrumb
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, sectionLabel(entry.Section)).FontSize(12).TextColor(tok.TextTertiary)
					ui.Text(c, ">").FontSize(11).TextColor(tok.TextTertiary)
					ui.Text(c, entry.Category).FontSize(12).TextColor(tok.TextTertiary)
					ui.Text(c, ">").FontSize(11).TextColor(tok.TextTertiary)
					ui.Text(c, entry.Title).FontSize(12).FontWeight(600).TextColor(tok.Text)
				})

				// Header
				ui.Column(c).Gap(6).Children(func() {
					ui.Text(c, entry.Title).FontSize(28).FontWeight(700).TextColor(tok.TextHeading)
					ui.Text(c, entry.Summary).FontSize(13.5).TextColor(tok.TextSecondary)
				})

				// Preview / Code switcher + Reset
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(10).Children(func() {
					components.Tabs(c.Key("stage-tabs"), &a.contentTab, components.TabsOptions{
						Variant: components.TabsSquare,
						Size:    components.SizeMiddle,
						Items: []components.TabItem{
							{Label: "Preview", Icon: lucide.Eye()},
							{Label: "Code", Icon: lucide.Code()},
						},
					}, nil)

					resetBtn := components.PushButton(c.Key("stage-reset"), "Reset", components.PushButtonOptions{
						Variant: components.BtnText, Size: components.SizeSmall, Icon: lucide.RotateCcw(),
					})
					if resetBtn.Clicked() {
						a.resetAllDemos()
						a.toasts.Push(headless.ToastItem{
							ID: "reset", Title: "已重置演示状态", Tone: headless.ToastInfo,
						})
					}
				})

				if a.contentTab == 0 {
					// Interactive preview frame
					ui.Column(c.Key("preview-"+entry.ID)).
						FillWidth().
						MinHeight(220).
						Padding(24).
						Radius(12).
						Background(tok.BgLayout.Alpha(0.55)).
						Border(1, tok.BorderSecondary).
						Gap(14).
						Children(func() {
							entry.Render(a, c)
						})
				} else {
					// Code block
					ui.Column(c.Key("code-"+entry.ID)).
						FillWidth().
						Padding(18).
						Radius(12).
						Background(tok.BgLayout).
						Border(1, tok.BorderSecondary).
						Gap(12).
						Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								ui.Text(c, "Go Usage").FontSize(11.5).FontWeight(600).TextColor(tok.TextSecondary)
								if components.PushButton(c.Key("copy-code"), "复制代码", components.PushButtonOptions{
									Variant: components.BtnFilled, Size: components.SizeSmall, Icon: lucide.Copy(),
								}).Clicked() {
									c.WriteClipboard(entry.Code)
									a.toasts.Push(headless.ToastItem{
										ID: "copy", Title: "已复制 Go 代码片段", Tone: headless.ToastSuccess,
									})
								}
							})
							ui.Text(c, entry.Code).Font("monospace").FontSize(12.5).TextColor(tok.Text)
						})
				}

				// API reference table
				if len(entry.API) > 0 {
					ui.Column(c).FillWidth().Gap(8).Padding(12, 0, 0, 0).Children(func() {
						ui.Text(c, "API Reference").FontSize(17).FontWeight(700).TextColor(tok.TextHeading)
						ui.Column(c).FillWidth().Radius(10).Clip().Border(1, tok.BorderSecondary).Children(func() {
							ui.Row(c).FillWidth().Padding(8, 14).Background(tok.BgLayout).Gap(12).Children(func() {
								ui.Text(c, "Prop / Method").Width(170).FontSize(11.5).FontWeight(600).TextColor(tok.TextSecondary)
								ui.Text(c, "Type / Signature").Width(210).FontSize(11.5).FontWeight(600).TextColor(tok.TextSecondary)
								ui.Text(c, "Default").Width(100).FontSize(11.5).FontWeight(600).TextColor(tok.TextSecondary)
								ui.Text(c, "Description").Grow(1).FontSize(11.5).FontWeight(600).TextColor(tok.TextSecondary)
							})
							for _, r := range entry.API {
								components.HorizontalDivider(c)
								ui.Row(c).FillWidth().Padding(9, 14).Background(tok.BgContainer).Gap(12).AlignItems(ui.Center).Children(func() {
									ui.Text(c, r.Prop).Width(170).Font("monospace").FontSize(12).FontWeight(600).TextColor(tok.Primary)
									ui.Text(c, r.Type).Width(210).Font("monospace").FontSize(11.5).TextColor(tok.TextSecondary)
									ui.Text(c, r.Default).Width(100).Font("monospace").FontSize(11.5).TextColor(tok.TextTertiary)
									ui.Text(c, r.Desc).Grow(1).FontSize(12).TextColor(tok.Text)
								})
							}
						})
					})
				}
			})
		})
	})
}

func (a *galleryApp) renderCommandPalette(c *ui.Context, tok *theme.Tokens) {
	if !a.paletteOpen {
		return
	}
	var matches []docEntry
	q := strings.ToLower(strings.TrimSpace(a.paletteQuery))
	for _, e := range a.entries {
		if q == "" ||
			strings.Contains(strings.ToLower(e.Title), q) ||
			strings.Contains(strings.ToLower(e.Summary), q) ||
			strings.Contains(strings.ToLower(e.Category), q) {
			matches = append(matches, e)
		}
	}

	components.Modal(c, &a.paletteOpen, components.ModalOptions{
		Width: 540, Flush: true, NoFooter: true, OverlayID: "cmd-palette", Priority: headless.PriorityPalette,
	}, func() {
		ui.Column(c).FillWidth().Padding(14).Gap(10).Children(func() {
			in := components.SearchBox(c.Key("cmdk-input"), &a.paletteQuery, components.SearchOptions{
				Size: components.SizeLarge, Placeholder: "搜索 Headless 交互、组件、主题、图标…",
			})
			a.paletteFocusCue.Apply(in)
			if confirmed, _ := a.paletteNav.HandleKeys(c, in, len(matches)); confirmed && len(matches) > 0 {
				a.selectEntry(matches[a.paletteNav.Index])
				a.paletteOpen = false
				a.searchBtnCue.Request()
			}
			components.HorizontalDivider(c)
			ui.Scroll(c.Key("cmdk-list")).MaxHeight(320).Children(func() {
				ui.Column(c).FillWidth().Gap(2).Children(func() {
					for i, m := range matches {
						entry := m
						selected := i == a.paletteNav.Index
						row := ui.ButtonBase(c.Key("cmdk-" + entry.ID)).
							FillWidth().Height(36).PaddingX(10).Radius(7).
							AlignItems(ui.Center).Justify(ui.SpaceBetween).Cursor(ui.CursorPointer)
						if selected {
							row.Background(tok.PrimaryBg)
						} else if row.Hovered() {
							row.Background(tok.FillTertiary)
						}
						row.Children(func() {
							ui.Row(c).AlignItems(ui.Center).Gap(8).MinWidth(0).Children(func() {
								ui.Text(c, entry.Title).FontSize(13).FontWeight(600).TextColor(tok.Text).SingleLine()
								ui.Text(c, sectionLabel(entry.Section)+" / "+entry.Category).FontSize(11).TextColor(tok.TextTertiary).SingleLine()
							})
							if selected {
								ui.Icon(c, lucide.CornerDownLeft()).FontSize(13).TextColor(tok.Primary)
							}
						})
						if row.Clicked() {
							a.selectEntry(entry)
							a.paletteOpen = false
							a.searchBtnCue.Request()
						}
					}
					if len(matches) == 0 {
						ui.Text(c, "没有找到匹配条目").FontSize(12).TextColor(tok.TextTertiary).Padding(12)
					}
				})
			})
		})
	})
}

func sectionLabel(sec sectionID) string {
	for _, s := range sections {
		if s.ID == sec {
			return s.Label
		}
	}
	return string(sec)
}
