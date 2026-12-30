package theme

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Primary role keys for the main action button accent.
const (
	RoleYellow = "yellow" // 辅色 1（黄系）
	RoleBlue   = "blue"   // 主色 · 靛蓝
	RoleGreen  = "green"  // 主色 · 铜绿
	RoleRed    = "red"    // 主色 · 朱砂
)

// Base surface modes (selectable among the 3 locked neutral base colors).
const (
	SurfaceWhite = "white" // 象牙白宣纸底（浅色）
	SurfaceBlack = "black" // 松烟墨黑底（深色）
	SurfaceGray  = "gray"  // 素灰案台底（#808080 窗口 + 象牙白浮卡）
)

// TokenConfig defines the customizable 6-fixed + 2-variable theme token schema.
// Base 3 (Ivory, InkBlack, Gray) and Primary 3 (IndigoBlue, VerdigrisGreen, Cinnabar)
// remain locked across all modules; users can switch the active base surface among
// the 3 neutrals and customize the 2 accent hues + layout metrics.
type TokenConfig struct {
	BaseSurface     string  `json:"baseSurface"`     // white | black | gray
	AccentYellowHex string  `json:"accentYellowHex"` // 辅色 1（黄系），默认 #9E8368 明茶褐
	AccentOtherHex  string  `json:"accentOtherHex"`  // 辅色 2（柔系其他），默认 #F3D3E7 水红
	PrimaryRole     string  `json:"primaryRole"`     // yellow | blue | green | red
	Radius          float64 `json:"radius"`          // 控件圆角 (px)
	CardRadius      float64 `json:"cardRadius"`      // 卡片圆角 (px)
	Spacing         float64 `json:"spacing"`         // 基准间距 (px)
	FontSize        float64 `json:"fontSize"`        // 正文字号 (px)
	CardAlpha       float64 `json:"cardAlpha"`       // 卡片透明度 [0, 0.30]
	BorderAlpha     float64 `json:"borderAlpha"`     // 边框透明度 [0.05, 0.85]
}

// DefaultTokenConfig returns the canonical Chinese minimalist token defaults.
func DefaultTokenConfig() TokenConfig {
	return TokenConfig{
		BaseSurface:     SurfaceWhite,
		AccentYellowHex: HexTeaBrown,
		AccentOtherHex:  HexWaterPink,
		PrimaryRole:     RoleYellow,
		Radius:          8,
		CardRadius:      12,
		Spacing:         4,
		FontSize:        13,
		CardAlpha:       0.05,
		BorderAlpha:     0.35,
	}
}

// NormalizeToken fills missing or invalid values with safe defaults.
func NormalizeToken(cfg TokenConfig) TokenConfig {
	def := DefaultTokenConfig()
	switch cfg.BaseSurface {
	case SurfaceWhite, SurfaceBlack, SurfaceGray:
	default:
		cfg.BaseSurface = def.BaseSurface
	}
	if _, _, _, ok := ParseHexRGB(cfg.AccentYellowHex); !ok {
		cfg.AccentYellowHex = def.AccentYellowHex
	} else {
		cfg.AccentYellowHex = normalizeHex(cfg.AccentYellowHex)
	}
	if _, _, _, ok := ParseHexRGB(cfg.AccentOtherHex); !ok {
		cfg.AccentOtherHex = def.AccentOtherHex
	} else {
		cfg.AccentOtherHex = normalizeHex(cfg.AccentOtherHex)
	}
	switch cfg.PrimaryRole {
	case RoleYellow, RoleBlue, RoleGreen, RoleRed:
	default:
		cfg.PrimaryRole = def.PrimaryRole
	}
	if cfg.Radius < 0 || cfg.Radius > 24 {
		cfg.Radius = def.Radius
	}
	if cfg.CardRadius < 0 || cfg.CardRadius > 32 {
		cfg.CardRadius = def.CardRadius
	}
	if cfg.Spacing < 1 || cfg.Spacing > 16 {
		cfg.Spacing = def.Spacing
	}
	if cfg.FontSize < 10 || cfg.FontSize > 22 {
		cfg.FontSize = def.FontSize
	}
	if cfg.CardAlpha < 0 || cfg.CardAlpha > 0.30 {
		cfg.CardAlpha = def.CardAlpha
	}
	if cfg.BorderAlpha < 0.05 || cfg.BorderAlpha > 0.85 {
		cfg.BorderAlpha = def.BorderAlpha
	}
	return cfg
}

func normalizeHex(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "#") {
		s = "#" + s
	}
	return strings.ToUpper(s)
}

// ParseHexRGB parses "#RRGGBB" or "RRGGBB" into RGB byte channels.
func ParseHexRGB(s string) (uint8, uint8, uint8, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return 0, 0, 0, false
	}
	var r, g, b uint8
	n, err := fmt.Sscanf(strings.ToUpper(s), "%02X%02X%02X", &r, &g, &b)
	if err != nil || n != 3 {
		return 0, 0, 0, false
	}
	return r, g, b, true
}

// BuildPalette constructs an 8-color Palette strictly keeping the 3 base and
// 3 primary hues fixed while adapting contrast cleanly across all 3 base surfaces.
func BuildPalette(cfg TokenConfig) Palette {
	cfg = NormalizeToken(cfg)
	yr, yg, yb, _ := ParseHexRGB(cfg.AccentYellowHex)
	or, og, ob, _ := ParseHexRGB(cfg.AccentOtherHex)

	accentYellow := ui.RGBA(yr, yg, yb, 1.0)
	accentOther := ui.RGBA(or, og, ob, 1.0)

	ar, ag, ab := yr, yg, yb
	switch cfg.PrimaryRole {
	case RoleBlue:
		ar, ag, ab = 6, 82, 121
	case RoleGreen:
		ar, ag, ab = 84, 150, 136
	case RoleRed:
		ar, ag, ab = 192, 72, 81
	}

	subAlpha := math.Round(cfg.BorderAlpha*0.52*100) / 100
	if subAlpha > 0.45 {
		subAlpha = 0.45
	}

	switch cfg.BaseSurface {
	case SurfaceBlack:
		// 松烟墨黑底：象牙白字 + 象牙白微透明卡片 + 清晰亮色状态表达
		cardAlpha := cfg.CardAlpha
		if cardAlpha < 0.04 {
			cardAlpha = 0.04
		}
		return Palette{
			BgWindow:     InkBlack,
			BgCard:       ui.RGBA(255, 251, 240, float32(cardAlpha)),
			BgDropzone:   ui.RGBA(255, 251, 240, 0.06),
			BgPill:       ui.RGBA(255, 251, 240, 0.10),
			BgPillHover:  ui.RGBA(255, 251, 240, 0.18),
			BgRowHover:   ui.RGBA(255, 251, 240, 0.07),
			BgRowSelect:  ui.RGBA(6, 82, 121, 0.40),
			BgInput:      ui.RGBA(255, 251, 240, 0.08),
			Border:       ui.RGBA(255, 251, 240, float32(math.Min(cfg.BorderAlpha, 0.45))),
			BorderSubtle: ui.RGBA(255, 251, 240, float32(math.Min(subAlpha, 0.24))),
			Accent:       ui.RGBA(ar, ag, ab, 1.0),
			AccentHover:  ui.RGBA(ar, ag, ab, 0.82),
			AccentSoft:   ui.RGBA(ar, ag, ab, 0.26),
			AccentGlow:   ui.RGBA(ar, ag, ab, 0.40),
			AccentBorder: ui.RGBA(ar, ag, ab, 0.72),
			TextPrimary:  Ivory,
			TextSecond:   ui.RGBA(255, 251, 240, 0.68),
			TextMuted:    ui.RGBA(128, 128, 128, 0.85),
			Success:      VerdigrisGreen,
			SuccessBg:    ui.RGBA(84, 150, 136, 0.24),
			Info:         Ivory,
			InfoBg:       ui.RGBA(6, 82, 121, 0.52),
			Warn:         accentYellow,
			WarnBg:       ui.RGBA(or, og, ob, 0.85),
			Danger:       Cinnabar,
			DangerBg:     ui.RGBA(192, 72, 81, 0.24),
			Scrim:        ui.RGBA(31, 30, 28, 0.72),
			FABText:      Ivory,
		}

	case SurfaceGray:
		// 素灰案台底：#808080 窗口与留白 + 象牙白浮卡 + 墨黑文字（兼顾中性气质与高可读性）
		return Palette{
			BgWindow:     Gray,
			BgCard:       Ivory,
			BgDropzone:   ui.RGBA(255, 251, 240, 0.90),
			BgPill:       ui.RGBA(31, 30, 28, 0.08),
			BgPillHover:  ui.RGBA(31, 30, 28, 0.16),
			BgRowHover:   ui.RGBA(31, 30, 28, 0.06),
			BgRowSelect:  ui.RGBA(6, 82, 121, 0.14),
			BgInput:      Ivory,
			Border:       ui.RGBA(31, 30, 28, float32(math.Max(0.18, cfg.BorderAlpha*0.7))),
			BorderSubtle: ui.RGBA(31, 30, 28, 0.14),
			Accent:       ui.RGBA(ar, ag, ab, 1.0),
			AccentHover:  ui.RGBA(31, 30, 28, 0.88),
			AccentSoft:   ui.RGBA(ar, ag, ab, 0.16),
			AccentGlow:   ui.RGBA(ar, ag, ab, 0.30),
			AccentBorder: ui.RGBA(ar, ag, ab, 0.60),
			TextPrimary:  InkBlack,
			TextSecond:   ui.RGBA(31, 30, 28, 0.66),
			TextMuted:    ui.RGBA(31, 30, 28, 0.48),
			Success:      VerdigrisGreen,
			SuccessBg:    ui.RGBA(84, 150, 136, 0.16),
			Info:         IndigoBlue,
			InfoBg:       ui.RGBA(6, 82, 121, 0.12),
			Warn:         accentYellow,
			WarnBg:       accentOther,
			Danger:       Cinnabar,
			DangerBg:     ui.RGBA(or, og, ob, 0.72),
			Scrim:        ui.RGBA(31, 30, 28, 0.45),
			FABText:      Ivory,
		}

	default:
		// 象牙白宣纸底（默认）
		return Palette{
			BgWindow:     Ivory,
			BgCard:       ui.RGBA(yr, yg, yb, float32(cfg.CardAlpha)),
			BgDropzone:   ui.RGBA(yr, yg, yb, 0.08),
			BgPill:       ui.RGBA(yr, yg, yb, 0.12),
			BgPillHover:  ui.RGBA(yr, yg, yb, 0.20),
			BgRowHover:   ui.RGBA(yr, yg, yb, 0.08),
			BgRowSelect:  ui.RGBA(6, 82, 121, 0.10),
			BgInput:      Ivory,
			Border:       ui.RGBA(yr, yg, yb, float32(cfg.BorderAlpha)),
			BorderSubtle: ui.RGBA(yr, yg, yb, float32(subAlpha)),
			Accent:       ui.RGBA(ar, ag, ab, 1.0),
			AccentHover:  ui.RGBA(31, 30, 28, 0.88),
			AccentSoft:   ui.RGBA(ar, ag, ab, 0.14),
			AccentGlow:   ui.RGBA(ar, ag, ab, 0.28),
			AccentBorder: ui.RGBA(ar, ag, ab, 0.55),
			TextPrimary:  InkBlack,
			TextSecond:   Gray,
			TextMuted:    ui.RGBA(128, 128, 128, 0.65),
			Success:      VerdigrisGreen,
			SuccessBg:    ui.RGBA(84, 150, 136, 0.14),
			Info:         IndigoBlue,
			InfoBg:       ui.RGBA(6, 82, 121, 0.12),
			Warn:         accentYellow,
			WarnBg:       accentOther,
			Danger:       Cinnabar,
			DangerBg:     ui.RGBA(or, og, ob, 0.65),
			Scrim:        ui.RGBA(31, 30, 28, 0.35),
			FABText:      Ivory,
		}
	}
}

// BuildUITheme maps a TokenConfig directly to MyGo's native ui.Theme.
func BuildUITheme(cfg TokenConfig) *ui.Theme {
	cfg = NormalizeToken(cfg)
	pal := BuildPalette(cfg)
	th := pal.UIThemeWith(float32(cfg.Radius), float32(cfg.Spacing), float32(cfg.FontSize))
	if cfg.BaseSurface == SurfaceBlack {
		th.Dark = true
		th.Surface = ui.RGBA(255, 251, 240, 0.08)
		th.SurfaceHover = ui.RGBA(255, 251, 240, 0.15)
		th.SurfacePressed = ui.RGBA(255, 251, 240, 0.22)
		th.Text = Ivory
		th.TextMuted = ui.RGBA(255, 251, 240, 0.68)
	} else if cfg.BaseSurface == SurfaceGray {
		th.Background = Ivory
		th.Surface = ui.RGBA(31, 30, 28, 0.07)
		th.SurfaceHover = ui.RGBA(31, 30, 28, 0.14)
		th.Text = InkBlack
		th.TextMuted = ui.RGBA(31, 30, 28, 0.66)
	}
	return th
}

// ColorHex formats a ui.Color's RGB channels as "#RRGGBB".
func ColorHex(c ui.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// ContrastRatio returns the WCAG 2.1 contrast ratio between two opaque colors.
func ContrastRatio(a, b ui.Color) float64 {
	l1 := relativeLuminance(a)
	l2 := relativeLuminance(b)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func relativeLuminance(c ui.Color) float64 {
	ch := func(v uint8) float64 {
		s := float64(v) / 255.0
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
}

// CompositeOver alpha-blends fg over an opaque bg color and returns the resulting opaque color.
func CompositeOver(fg, bg ui.Color) ui.Color {
	a := float64(fg.A) / 255.0
	blend := func(fc, bc uint8) uint8 {
		v := math.Round(float64(fc)*a + float64(bc)*(1.0-a))
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v)
	}
	return ui.Color{
		R: blend(fg.R, bg.R),
		G: blend(fg.G, bg.G),
		B: blend(fg.B, bg.B),
		A: 255,
	}
}

// ContrastRatioOn returns the WCAG 2.1 contrast ratio of fg composited over opaque bg against bg.
func ContrastRatioOn(fg, bg ui.Color) float64 {
	return ContrastRatio(CompositeOver(fg, bg), bg)
}

// WCAGGrade maps a contrast ratio to a concise readability badge label.
func WCAGGrade(ratio float64) string {
	switch {
	case ratio >= 7.0:
		return "AAA"
	case ratio >= 4.5:
		return "AA"
	case ratio >= 3.0:
		return "AA-L"
	default:
		return "Low"
	}
}

// GlobalThemePath returns the shared global theme token file path for project_go apps.
func GlobalThemePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return "active_theme.json"
	}
	return filepath.Join(dir, "project_go", "active_theme.json")
}

// LoadTokenFile reads and normalizes a TokenConfig JSON file.
// Missing fields inherit DefaultTokenConfig() rather than zero values.
func LoadTokenFile(path string) (TokenConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return TokenConfig{}, err
	}
	cfg := DefaultTokenConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return TokenConfig{}, err
	}
	return NormalizeToken(cfg), nil
}

// SaveTokenFile writes a normalized TokenConfig JSON file, creating parent directories.
func SaveTokenFile(path string, cfg TokenConfig) error {
	cfg = NormalizeToken(cfg)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// LoadActiveToken resolves the active theme with precedence:
// moduleThemeFile -> GlobalThemePath() -> DefaultTokenConfig().
func LoadActiveToken(moduleThemeFile string) TokenConfig {
	if moduleThemeFile != "" {
		if cfg, err := LoadTokenFile(moduleThemeFile); err == nil {
			return cfg
		}
	}
	if cfg, err := LoadTokenFile(GlobalThemePath()); err == nil {
		return cfg
	}
	return DefaultTokenConfig()
}

// ActivePalette returns the resolved Palette for a module.
func ActivePalette(moduleThemeFile string) Palette {
	return BuildPalette(LoadActiveToken(moduleThemeFile))
}

// ActiveUITheme returns the resolved native ui.Theme for a module.
func ActiveUITheme(moduleThemeFile string) *ui.Theme {
	return BuildUITheme(LoadActiveToken(moduleThemeFile))
}

// WatchThemeFile polls moduleThemeFile (and global fallback) at interval and
// invokes onChange whenever the resolved TokenConfig changes. Stops when ctx is canceled.
func WatchThemeFile(ctx context.Context, moduleThemeFile string, interval time.Duration, onChange func(TokenConfig)) {
	if onChange == nil {
		return
	}
	if interval <= 0 {
		interval = time.Second
	}
	last := LoadActiveToken(moduleThemeFile)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cur := LoadActiveToken(moduleThemeFile)
				if cur != last {
					last = cur
					onChange(cur)
				}
			}
		}
	}()
}
