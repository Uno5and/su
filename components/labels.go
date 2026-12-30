package components

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// Labels holds default UI captions for upgraded components so su stays free of
// application-specific i18n packages.
type Labels struct {
	Close         string
	Cancel        string
	OK            string
	More          string
	Clear         string
	Search        string
	ShowPassword  string
	HidePassword  string
	HotkeyPrompt  string
	HotkeyInvalid string
	Reset         string
	Scrollbar     string
}

var (
	defaultLabelsZH = Labels{
		Close:         "关闭",
		Cancel:        "取消",
		OK:            "确认",
		More:          "更多",
		Clear:         "清空",
		Search:        "搜索…",
		ShowPassword:  "显示密码",
		HidePassword:  "隐藏密码",
		HotkeyPrompt:  "按下快捷键…",
		HotkeyInvalid: "请至少包含一个修饰键（Ctrl/Cmd/Alt/Shift）",
		Reset:         "重置",
		Scrollbar:     "滚动条",
	}
	defaultLabelsEN = Labels{
		Close:         "Close",
		Cancel:        "Cancel",
		OK:            "OK",
		More:          "More",
		Clear:         "Clear",
		Search:        "Search...",
		ShowPassword:  "Show password",
		HidePassword:  "Hide password",
		HotkeyPrompt:  "Press shortcut...",
		HotkeyInvalid: "Include a modifier key (Ctrl/Cmd/Alt/Shift)",
		Reset:         "Reset",
		Scrollbar:     "Scrollbar",
	}
	customLabels *Labels
)

// SetDefaultLabels overrides built-in UI labels globally. Pass nil to restore defaults.
func SetDefaultLabels(l *Labels) {
	if l == nil {
		customLabels = nil
		return
	}
	copied := *l
	customLabels = &copied
}

func labelsOf(c *ui.Context) Labels {
	if customLabels != nil {
		return *customLabels
	}
	if c != nil && strings.HasPrefix(strings.ToLower(c.Locale()), "en") {
		return defaultLabelsEN
	}
	return defaultLabelsZH
}

func textOr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
