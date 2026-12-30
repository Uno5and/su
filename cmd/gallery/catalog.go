package main

type sectionID string

const (
	secHeadless   sectionID = "headless"
	secComponents sectionID = "components"
	secTheme      sectionID = "theme"
	secIcons      sectionID = "icons"
)

type apiRow struct {
	Prop    string
	Type    string
	Default string
	Desc    string
}

type docEntry struct {
	ID       string
	Section  sectionID
	Category string
	Title    string
	Summary  string
	Code     string
	API      []apiRow
	Render   func(a *galleryApp, c *uiCtx)
}

type sectionMeta struct {
	ID    sectionID
	Label string
}

var sections = []sectionMeta{
	{ID: secHeadless, Label: "Headless"},
	{ID: secComponents, Label: "Components"},
	{ID: secTheme, Label: "Theme"},
	{ID: secIcons, Label: "Icons"},
}

func buildCatalog() []docEntry {
	return []docEntry{
		// ── Headless (5 core interaction primitives) ──
		{
			ID:       "present",
			Section:  secHeadless,
			Category: "Interaction",
			Title:    "Present",
			Summary:  "进退场动画保活原语：解决 Immediate-Mode 关闭瞬间销毁导致的退场动画丢失。",
			Code: `headless.PresentPanel(c, "banner", open, headless.DefaultPanelMotion(),
    func(shown float32, closing bool) {
        ui.Box(c).Opacity(shown).Scale(0.96+0.04*shown, 0.96+0.04*shown)
    })`,
			API: []apiRow{
				{"PresentDialog", "func(c, *bool, PresentMotion, build)", "—", "保活 ui.DialogBase，退场动画结束后卸载"},
				{"PresentPanel", "func(c, key, open, PresentMotion, build)", "—", "保活内联面板/抽屉/横幅直到进度归零"},
				{"DefaultDialogMotion", "func() PresentMotion", "220ms/120ms", "标准弹窗进退场与遮罩淡入淡出曲线"},
			},
			Render: renderDemoPresent,
		},
		{
			ID:       "overlay-stack",
			Section:  secHeadless,
			Category: "Interaction",
			Title:    "OverlayStack & Escape",
			Summary:  "声明式叠层与 Esc 路由栈：替代 20-case switch，自动按优先级逐层退场并提供防嵌套浮层守卫。",
			Code: `headless.WithOverlayStack(c, stack, func() {
    stack.HandleEscape(c)
    // Modal / Popover 打开时自动向 stack 注册
    components.Modal(c, &open, components.ModalOptions{
        Title: "设置", OverlayID: "settings",
    }, body)
})`,
			API: []apiRow{
				{"Register", "func(OverlayLayer)", "—", "在当前帧声明已打开的浮层与优先级"},
				{"HandleEscape", "func(*ui.Context) bool", "false", "按优先级与顺序关闭最顶层"},
				{"CanOpenNestedPopover", "func() bool", "true", "防嵌套 Popover 闪退守卫"},
				{"SetOnStateChange", "func(func(bool))", "—", "联动贴边窗口暂停自动隐藏"},
			},
			Render: renderDemoOverlayStack,
		},
		{
			ID:       "toast-bus",
			Section:  secHeadless,
			Category: "Interaction",
			Title:    "ToastBus",
			Summary:  "跨组件通知与进度队列：支持相同 ID 原地刷新进度、悬停暂停倒计时、带回调操作按钮。",
			Code: `bus.UpdateProgress("font-dl", "下载字体", 45, "45%")
// 达到 100% 自动切换为 ToastSuccess 并倒计时消失
bus.UpdateProgress("font-dl", "字体已就绪", 100, "已注册")`,
			API: []apiRow{
				{"Push", "func(ToastItem) string", "3.5s", "推送或按 ID 原地更新通知"},
				{"UpdateProgress", "func(id, title, pct, desc)", "sticky", "进度条 Toast，100% 自动转成功态"},
				{"SetPaused", "func(id, bool)", "false", "悬停暂停自动关闭倒计时"},
			},
			Render: renderDemoToastBus,
		},
		{
			ID:       "typed-drag",
			Section:  secHeadless,
			Category: "Interaction",
			Title:    "TypedDrag[T]",
			Summary:  "泛型原生拖放原语：桌面端走 mygo/transfer，同时内置 DragSession 兼容 WASM/触屏点击移放。",
			Code: `var cardSpec = headless.JSONDragSpec[Card](
    transfer.Format("application/x-su-card"),
    func(c Card) string { return c.Title },
)
headless.AttachDrag(el, cardSpec, card, nil, transfer.DragOptions{})
if dropped, ok := headless.ReadDrop(col, cardSpec); ok { ... }`,
			API: []apiRow{
				{"JSONDragSpec[T]", "func(Format, fallback) DragSpec[T]", "—", "自动序列化 JSON 并附带纯文本降级"},
				{"AttachDrag[T]", "func(el, spec, payload, ...)", "—", "挂载原生拖拽源"},
				{"DragSession[T]", "struct", "—", "跨端/WASM 点选移放状态机"},
			},
			Render: renderDemoTypedDrag,
		},
		{
			ID:       "focus-nav",
			Section:  secHeadless,
			Category: "Interaction",
			Title:    "FocusCue & ListNav",
			Summary:  "焦点回落 cue、键盘列表导航（↑/↓/Home/End/Enter）与跨平台快捷键注册表。",
			Code: `if confirmed, _ := nav.HandleKeys(c, listEl, len(items)); confirmed {
    selectItem(items[nav.Index])
}
// 关弹窗后请求焦点精准回落触发按钮
cue.Apply(triggerBtn)`,
			API: []apiRow{
				{"FocusCue.Request/Apply", "method", "—", "下一帧一次性聚焦并在消费后清零"},
				{"ListNav.HandleKeys", "func(c, el, count) (bool, bool)", "—", "循环上下移动与回车确认"},
				{"FormatForPlatform", "func(string) string", "—", "Mod 自动适配 Cmd / Ctrl"},
			},
			Render: renderDemoFocusNav,
		},

		// ── Components ──
		{
			ID:       "modal",
			Section:  secComponents,
			Category: "Overlays",
			Title:    "Modal",
			Summary:  "带进退场动画的模态弹窗，支持标准确认框与 Flush 全出血双栏设置弹窗范式。",
			Code: `components.Modal(c, &open, components.ModalOptions{
    Title: "偏好设置", Width: 680, Flush: true, NoFooter: true,
    OverlayID: "settings-modal",
}, func() { /* 左 L0 导航 + 右 L2 分组卡片 */ })`,
			API: []apiRow{
				{"Flush", "bool", "false", "移除默认内边距/标题栏以支持全出血双栏布局"},
				{"NoFooter", "bool", "false", "隐藏底部默认确认/取消按钮"},
				{"OverlayID", "string", `""`, "自动注册进 headless.OverlayStack"},
			},
			Render: renderDemoModal,
		},
		{
			ID:       "tabs",
			Section:  secComponents,
			Category: "Navigation",
			Title:    "Tabs",
			Summary:  "支持 Rounded / Square / Point 三种风格与横竖排布，共享指示器平滑滑动过渡。",
			Code: `components.Tabs(c, &idx, components.TabsOptions{
    Variant: components.TabsRounded,
    Items: []components.TabItem{{Label: "概览"}, {Label: "交互"}},
}, func(i int) { ... })`,
			API: []apiRow{
				{"Variant", "TabsVariant", "TabsRounded", "Rounded 胶囊 / Square 下划线 / Point 圆点"},
				{"Vertical", "bool", "false", "切换为侧栏纵向标签"},
			},
			Render: renderDemoTabs,
		},
		{
			ID:       "menu",
			Section:  secComponents,
			Category: "Overlays",
			Title:    "Menu & ContextMenu",
			Summary:  "下拉与右键上下文菜单，内置图标、辅助说明、Keycap 快捷键徽章与危险项高亮。",
			Code: `chosen := components.DropdownMenu(c, &open, components.MenuOptions{
    Items: []components.MenuItem{
        {Key: "dup", Label: "创建副本", Hotkey: "mod+d", Icon: lucide.Copy()},
        {Divider: true},
        {Key: "del", Label: "删除", Danger: true, Icon: lucide.Trash2()},
    },
}, func(trigger ui.Element) { ... })`,
			API: []apiRow{
				{"DropdownMenu", "func(c, *bool, MenuOptions, trigger) string", "—", "点击按钮弹出带动画菜单"},
				{"ContextMenu", "func(c, target, MenuOptions) string", "—", "右键点击目标区域弹出菜单"},
			},
			Render: renderDemoMenu,
		},
		{
			ID:       "popover-tooltip",
			Section:  secComponents,
			Category: "Overlays",
			Title:    "Popover & Tooltip",
			Summary:  "四向锚点（Above/Below/Left/Right）挂载浮层与弹簧提示气泡，自带 5 层柔和投影。",
			Code: `components.Tooltip(c, btn, "保存当前配置", components.OverlayAbove)
components.PopoverWithID(c, anchor, &open, components.OverlayBelow, "my-pop", func() {
    ui.Text(c, "浮层内容")
})`,
			API: []apiRow{
				{"OverlaySide", "enum", "OverlayAbove", "Above / Below / Left / Right"},
				{"PopoverWithID", "func(c, anchor, *bool, side, id, fn)", "—", "打开时自动登记到 OverlayStack"},
			},
			Render: renderDemoPopoverTooltip,
		},
		{
			ID:       "buttons",
			Section:  secComponents,
			Category: "Controls",
			Title:    "Button & IconControl",
			Summary:  "6 种语义变体 × 3 种尺寸，及带自动 Tooltip 的方形图标按钮。",
			Code: `components.PushButton(c, "保存草稿", components.PushButtonOptions{
    Variant: components.BtnPrimary,
    Icon:    lucide.Check(),
})`,
			API: []apiRow{
				{"Variant", "PushButtonVariant", "BtnDefault", "Default / Primary / Dashed / Filled / Text / Link"},
				{"Size", "ControlSize", "SizeMiddle", "SizeSmall (24) / SizeMiddle (32) / SizeLarge (40)"},
			},
			Render: renderDemoButtons,
		},
		{
			ID:       "toggles",
			Section:  secComponents,
			Category: "Controls",
			Title:    "Toggle, Checkbox & Segmented",
			Summary:  "弹簧阻尼开关、支持半选态的复选框、共享滑动背景的分段选择器。",
			Code: `components.ToggleControl(c, &on, components.ToggleOptions{})
components.Checkbox(c, &checked, "记住偏好", components.CheckboxOptions{})
components.SegmentedControl(c, &idx, []string{"浅色", "深色", "自动"}, false)`,
			API: []apiRow{
				{"ToggleControl", "func(c, *bool, ToggleOptions)", "SizeMiddle", "弹簧滑块与按压拉伸反馈"},
				{"Checkbox", "func(c, *bool, label, CheckboxOptions)", "Square", "支持 Indeterminate 与 Circle"},
			},
			Render: renderDemoToggles,
		},
		{
			ID:       "slider-progress",
			Section:  secComponents,
			Category: "Controls",
			Title:    "RangeSlider & Progress",
			Summary:  "自绘轨道滑块（悬停光环动画）与带扫光动画的进度条。",
			Code: `components.RangeSlider(c, &val, components.RangeSliderOptions{Min: 0, Max: 100})
components.ActiveProgress(c, float32(val), true)`,
			API: []apiRow{
				{"Step", "float64", "0", "大于 0 时按步长吸附"},
				{"ActiveProgress", "func(c, percent, showPercent)", "—", "0–100 平滑动画与高光扫动"},
			},
			Render: renderDemoSliderProgress,
		},
		{
			ID:       "inputs",
			Section:  secComponents,
			Category: "Forms",
			Title:    "Input, Password & SearchBox",
			Summary:  "统一聚焦描边光晕的输入框、可显隐密码框、带清除按钮与快捷键徽章的搜索框、多行文本域。",
			Code: `components.Input(c, &name, components.InputOptions{Placeholder: "项目名称"})
components.PasswordInput(c, &secret, components.InputOptions{Placeholder: "口令"})
components.SearchBox(c, &query, components.SearchOptions{ShortKey: "mod+k"})`,
			API: []apiRow{
				{"Variant", "FieldVariant", "FieldOutlined", "Outlined / Filled / Borderless"},
				{"Loading", "bool", "false", "SearchBox 显示旋转加载图标"},
			},
			Render: renderDemoInputs,
		},
		{
			ID:       "hotkey",
			Section:  secComponents,
			Category: "Forms",
			Title:    "HotkeyInput & Keycap",
			Summary:  "实时键盘快捷键录制器，自动校验修饰键并支持一键恢复默认。",
			Code: `components.HotkeyInput(c, &shortcut, "mod+k")
components.Keycap(c, shortcut, components.SizeSmall)`,
			API: []apiRow{
				{"HotkeyInput", "func(c, *string, defaultVal)", "—", "实时拦截按键并以 mod+key 持久化"},
				{"Keycap / Hotkey", "func(c, shortcut, ControlSize)", "—", "自动适配 ⌘ / Ctrl 符号"},
			},
			Render: renderDemoHotkey,
		},
		{
			ID:       "tag-alert",
			Section:  secComponents,
			Category: "Feedback",
			Title:    "Tag & Alert",
			Summary:  "4 变体 × 6 语义色的标签徽章，以及可关闭的通知横幅。",
			Code: `components.Tag(c, "已同步", components.TagOptions{Color: components.TagSuccess, Round: true})
components.Alert(c, "提示", components.AlertOptions{Type: components.AlertInfo, Closed: &closed})`,
			API: []apiRow{
				{"TagVariant", "enum", "TagFilled", "Filled / Outlined / Borderless / Solid"},
				{"Alert.Closed", "*bool", "nil", "传入后显示关闭按钮"},
			},
			Render: renderDemoTagAlert,
		},
		{
			ID:       "surfaces",
			Section:  secComponents,
			Category: "Layout",
			Title:    "Surface Elevation",
			Summary:  "源于 Neinote_X shell-theme-system 的 L0/L1/L2/L3 材质层级与毛玻璃浮窗。",
			Code: `components.PanelCard(c, ui.Column(c).Padding(16))
components.FloatingPill(c, ui.Row(c).Padding(8, 14))
components.FloatingOverlay(c, ui.Column(c).Padding(16))`,
			API: []apiRow{
				{"PanelCard", "L1", "Radius 10", "平铺主纸面 + 柔化细边框"},
				{"FloatingPill", "L2", "Radius 10", "轻量悬浮胶囊栏"},
				{"FloatingOverlay", "L3", "Radius 14", "半透明浮层 + 主题色微光边"},
			},
			Render: renderDemoSurfaces,
		},

		// ── Theme ──
		{
			ID:       "presets",
			Section:  secTheme,
			Category: "Color System",
			Title:    "9 Curated Presets",
			Summary:  "3 套 8 色中国风极简预设（默认）+ 6 套 Neinote_X 现代色板，点击即时切换全站语义 Token。",
			Code: `preset, tok := theme.Apply(c, string(theme.PaletteChinaIvory))
// 所有子组件通过 theme.TokensOf(c) 自动响应切换`,
			API: []apiRow{
				{"AllPalettes()", "[]*PalettePreset", "9", "象牙宣纸 / 松烟墨黑 / 素灰案台 + 6 套现代色板"},
				{"BuildTokens(cfg)", "Tokens", "—", "将 8 色 TokenConfig 完整映射为 200+ 语义 Token"},
			},
			Render: renderDemoThemePresets,
		},
		{
			ID:       "tokens-scale",
			Section:  secTheme,
			Category: "Typography",
			Title:    "Tokens & Lazy Fonts",
			Summary:  "字号阶梯、圆角/控件高度 Token，以及 su/fonts 零体积膨胀按需字体加载清单。",
			Code: `fonts.EnsureLoaded("lxgw-xihei", func(st fonts.DownloadState) {
    bus.UpdateProgress("font", "下载字体", st.Percent, st.FontName)
}, onDone)`,
			API: []apiRow{
				{"DefaultOptions", "[]fonts.FontOption", "6", "系统默认 + 5 款开源中文字体 CDN 懒加载"},
				{"SHA256", "string", `""`, "支持校验摘要防篡改，WASM 下跳过落盘"},
			},
			Render: renderDemoTokensScale,
		},

		// ── Icons ──
		{
			ID:       "icon-browser",
			Section:  secIcons,
			Category: "Library",
			Title:    "Icon Explorer",
			Summary:  "内置 183 个 Lucide（描边 2px）与 43 个 Phosphor Thin（细线 1.15px）图标，点击复制 Go 调用代码。",
			Code: `ui.Icon(c, lucide.Sparkles()).FontSize(18).TextColor(tok.Primary)
ui.Icon(c, icons.Cloud()).FontSize(18).TextColor(tok.TextSecondary)`,
			API: []apiRow{
				{"lucide.Catalog()", "[]lucide.Entry", "183", "按名称排序的 Lucide SVG 图标目录"},
				{"icons.Catalog()", "[]icons.Entry", "43", "按名称排序的 Phosphor Thin 细线图标目录"},
			},
			Render: renderDemoIcons,
		},
	}
}
