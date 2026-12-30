package theme

import "github.com/egoist/mygo/ui"

// 8 色中国风极简主/辅色常量（全项目严禁超出此 8 种色相）。
const (
	HexTeaBrown        = "#9E8368"   // 明茶褐 Light Tea Brown
	HexIvory           = "#FFFBF0"   // 象牙白 Ivory
	HexInkBlack        = "#1F1E1C"   // 松烟墨黑 Ink Black
	HexMysteriousBlack = HexInkBlack // 兼容别名（已由偏红的 #622A1D 调整为墨黑 #1F1E1C）
	HexGray            = "#808080"   // 灰色 Gray
	HexIndigoBlue      = "#065279"   // 靛蓝 Indigo Blue
	HexWaterPink       = "#F3D3E7"   // 水红 Water Pink
	HexVerdigrisGreen  = "#549688"   // 铜绿 Verdigris Green
	HexCinnabar        = "#C04851"   // 朱砂 Cinnabar
)

// 8 色中国风极简基础色（ui.Color）。
var (
	TeaBrown        = ui.Hex(HexTeaBrown)
	Ivory           = ui.Hex(HexIvory)
	InkBlack        = ui.Hex(HexInkBlack)
	MysteriousBlack = InkBlack
	Gray            = ui.Hex(HexGray)
	IndigoBlue      = ui.Hex(HexIndigoBlue)
	WaterPink       = ui.Hex(HexWaterPink)
	VerdigrisGreen  = ui.Hex(HexVerdigrisGreen)
	Cinnabar        = ui.Hex(HexCinnabar)
)

// Palette holds semantic UI colors for compact MyGo desktop apps.
// Note: ui.RGBA alpha values are floats in [0.0, 1.0].
type Palette struct {
	BgWindow     ui.Color
	BgCard       ui.Color
	BgDropzone   ui.Color
	BgPill       ui.Color
	BgPillHover  ui.Color
	BgRowHover   ui.Color
	BgRowSelect  ui.Color
	BgInput      ui.Color
	Border       ui.Color
	BorderSubtle ui.Color
	Accent       ui.Color
	AccentHover  ui.Color
	AccentSoft   ui.Color
	AccentGlow   ui.Color
	AccentBorder ui.Color
	TextPrimary  ui.Color
	TextSecond   ui.Color
	TextMuted    ui.Color
	Success      ui.Color
	SuccessBg    ui.Color
	Info         ui.Color
	InfoBg       ui.Color
	Warn         ui.Color
	WarnBg       ui.Color
	Danger       ui.Color
	DangerBg     ui.Color
	Scrim        ui.Color
	FABText      ui.Color
}

// ObsidianGold is the Transok-inspired dark obsidian + olive-gold palette.
var ObsidianGold = Palette{
	BgWindow:     ui.Hex("#111214"),
	BgCard:       ui.Hex("#18191D"),
	BgDropzone:   ui.Hex("#151619"),
	BgPill:       ui.Hex("#222429"),
	BgPillHover:  ui.Hex("#2C2F36"),
	BgRowHover:   ui.Hex("#1F2126"),
	BgRowSelect:  ui.RGBA(142, 144, 70, 0.14),
	BgInput:      ui.Hex("#121316"),
	Border:       ui.Hex("#2A2C32"),
	BorderSubtle: ui.Hex("#222429"),
	Accent:       ui.Hex("#8E9046"),
	AccentHover:  ui.Hex("#A2A552"),
	AccentSoft:   ui.RGBA(142, 144, 70, 0.16),
	AccentGlow:   ui.RGBA(142, 144, 70, 0.32),
	AccentBorder: ui.RGBA(142, 144, 70, 0.55),
	TextPrimary:  ui.Hex("#F3F4F6"),
	TextSecond:   ui.Hex("#8B8E95"),
	TextMuted:    ui.Hex("#5C5F66"),
	Success:      ui.Hex("#34D399"),
	SuccessBg:    ui.RGBA(52, 211, 153, 0.14),
	Info:         ui.Hex("#60A5FA"),
	InfoBg:       ui.RGBA(96, 165, 250, 0.14),
	Warn:         ui.Hex("#FBBF24"),
	WarnBg:       ui.RGBA(251, 191, 36, 0.14),
	Danger:       ui.Hex("#F87171"),
	DangerBg:     ui.RGBA(248, 113, 113, 0.14),
	Scrim:        ui.RGBA(0, 0, 0, 0.62),
	FABText:      ui.Hex("#F8F8F2"),
}

// ChinaMinimal is the default 8-color Chinese minimalist palette.
// All surface, border, hover, and scrim tones are strictly derived via alpha
// over the 8 base hues without introducing any 9th hue.
var ChinaMinimal = Palette{
	BgWindow:     Ivory,
	BgCard:       ui.RGBA(158, 131, 104, 0.05),
	BgDropzone:   ui.RGBA(158, 131, 104, 0.08),
	BgPill:       ui.RGBA(158, 131, 104, 0.12),
	BgPillHover:  ui.RGBA(158, 131, 104, 0.20),
	BgRowHover:   ui.RGBA(158, 131, 104, 0.08),
	BgRowSelect:  ui.RGBA(6, 82, 121, 0.10),
	BgInput:      Ivory,
	Border:       ui.RGBA(158, 131, 104, 0.35),
	BorderSubtle: ui.RGBA(158, 131, 104, 0.18),
	Accent:       TeaBrown,
	AccentHover:  ui.RGBA(31, 30, 28, 0.88),
	AccentSoft:   ui.RGBA(158, 131, 104, 0.14),
	AccentGlow:   ui.RGBA(158, 131, 104, 0.28),
	AccentBorder: ui.RGBA(158, 131, 104, 0.55),
	TextPrimary:  InkBlack,
	TextSecond:   Gray,
	TextMuted:    ui.RGBA(128, 128, 128, 0.65),
	Success:      VerdigrisGreen,
	SuccessBg:    ui.RGBA(84, 150, 136, 0.14),
	Info:         IndigoBlue,
	InfoBg:       ui.RGBA(6, 82, 121, 0.12),
	Warn:         TeaBrown,
	WarnBg:       WaterPink,
	Danger:       Cinnabar,
	DangerBg:     ui.RGBA(243, 211, 231, 0.65),
	Scrim:        ui.RGBA(31, 30, 28, 0.35),
	FABText:      Ivory,
}

// Default is the unified default palette for project_go apps.
var Default = ChinaMinimal

// UITheme maps the palette to MyGo's native ui.Theme with standard sizing.
func (p Palette) UITheme() *ui.Theme {
	return p.UIThemeWith(8, 4, 13)
}

// UIThemeWith maps the palette to MyGo's native ui.Theme with custom radius,
// spacing, and base font size parameters.
func (p Palette) UIThemeWith(radius, spacing, fontSize float32) *ui.Theme {
	return &ui.Theme{
		Background:      p.BgWindow,
		Surface:         p.BgPill,
		SurfaceHover:    p.BgPillHover,
		SurfacePressed:  p.AccentSoft,
		Border:          p.Border,
		Text:            p.TextPrimary,
		TextMuted:       p.TextSecond,
		Accent:          p.Accent,
		AccentHover:     p.AccentHover,
		AccentPressed:   p.TextPrimary,
		AccentText:      p.FABText,
		Danger:          p.Danger,
		Warning:         p.Warn,
		Success:         p.Success,
		Selection:       p.BgRowSelect,
		Focus:           p.AccentBorder,
		FocusRingWidth:  2,
		FocusRingOffset: 1,
		Scrollbar:       p.Border,
		Radius:          radius,
		Spacing:         spacing,
		FontSize:        fontSize,
	}
}
