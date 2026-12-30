// Color and typography helpers adapted from Neinote_X / LobeHub under MIT. See LICENSE.lobe-mygo.
package theme

import (
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
)

// Mix interpolates colors in premultiplied alpha.
func Mix(from, to ui.Color, fraction float32) ui.Color {
	t := float64(min(max(fraction, 0), 1))
	left := float64(from.A) * (1 - t)
	right := float64(to.A) * t
	alpha := left + right
	if alpha == 0 {
		return ui.Transparent
	}
	channel := func(a, b uint8) uint8 {
		return uint8(math.Round((float64(a)*left + float64(b)*right) / alpha))
	}
	return ui.Color{R: channel(from.R, to.R), G: channel(from.G, to.G), B: channel(from.B, to.B), A: uint8(math.Round(alpha))}
}

// Light returns a copy of the default light semantic Tokens.
func Light() *Tokens {
	tokens := lightTokens
	return &tokens
}

// Dark returns a copy of the default dark semantic Tokens.
func Dark() *Tokens {
	tokens := darkTokens
	return &tokens
}

// Config associates app semantic Tokens with the native MyGo theme for a view.
type Config struct {
	light, dark           Tokens
	lightTheme, darkTheme *ui.Theme
}

type configKey struct{ light, dark Tokens }

var (
	configsMu        sync.Mutex
	configsByPalette = make(map[configKey]*Config)
	tokensByTheme    sync.Map // *ui.Theme -> *Tokens
)

// NewConfig reuses native themes for identical palettes, including skins that
// apply their colors on each frame.
func NewConfig(light, dark Tokens) *Config {
	light.Dark, dark.Dark = false, true
	key := configKey{light, dark}
	configsMu.Lock()
	defer configsMu.Unlock()
	if current := configsByPalette[key]; current != nil {
		return current
	}
	config := &Config{light: light, dark: dark, lightTheme: light.Theme(), darkTheme: dark.Theme()}
	tokensByTheme.Store(config.lightTheme, &config.light)
	tokensByTheme.Store(config.darkTheme, &config.dark)
	configsByPalette[key] = config
	return config
}

// NewFixedConfig creates a Config whose light and dark slots both use tok
// without overriding tok.Dark, so explicit dark or light presets always apply.
func NewFixedConfig(tok Tokens) *Config {
	key := configKey{tok, tok}
	configsMu.Lock()
	defer configsMu.Unlock()
	if current := configsByPalette[key]; current != nil {
		return current
	}
	th := tok.Theme()
	config := &Config{light: tok, dark: tok, lightTheme: th, darkTheme: th}
	tokensByTheme.Store(th, &config.light)
	configsByPalette[key] = config
	return config
}

// Apply injects the light or dark theme into c depending on c.Theme().Dark.
func (cfg *Config) Apply(c *ui.Context) {
	if c.Theme().Dark {
		c.SetTheme(cfg.darkTheme)
		return
	}
	c.SetTheme(cfg.lightTheme)
}

// Tokens returns a copy of the light or dark Tokens snapshot.
func (cfg *Config) Tokens(dark bool) *Tokens {
	tokens := cfg.light
	if dark {
		tokens = cfg.dark
	}
	return &tokens
}

// TokensOf returns the semantic Tokens associated with c's active ui.Theme.
func TokensOf(c *ui.Context) *Tokens {
	if c != nil {
		current := c.Theme()
		if entry, ok := tokensByTheme.Load(current); ok {
			tokens := *entry.(*Tokens)
			return &tokens
		}
		if current != nil && current.Dark {
			return Dark()
		}
	}
	return Light()
}

// ApplyNativeTheme sets th on c while preserving tok in the lookup map so
// nested components calling TokensOf(c) keep the active semantic palette.
func ApplyNativeTheme(c *ui.Context, th *ui.Theme, tok *Tokens) {
	if c == nil || th == nil {
		return
	}
	if tok != nil {
		copied := *tok
		tokensByTheme.LoadOrStore(th, &copied)
	}
	c.SetTheme(th)
}

// BuildTokens maps project_go's 8-color Chinese minimalist TokenConfig into a
// full semantic Tokens struct strictly derived from the 8 base hues.
func BuildTokens(cfg TokenConfig) Tokens {
	cfg = NormalizeToken(cfg)
	yr, yg, yb, _ := ParseHexRGB(cfg.AccentYellowHex)
	or, og, ob, _ := ParseHexRGB(cfg.AccentOtherHex)
	accentYellow := ui.RGBA(yr, yg, yb, 1.0)
	accentOther := ui.RGBA(or, og, ob, 1.0)

	primary := accentYellow
	switch cfg.PrimaryRole {
	case RoleBlue:
		primary = IndigoBlue
	case RoleGreen:
		primary = VerdigrisGreen
	case RoleRed:
		primary = Cinnabar
	}

	var tok Tokens
	if cfg.BaseSurface == SurfaceBlack {
		tok = *Dark()
		tok.Dark = true
		tok.BgBase = InkBlack
		tok.BgLayout = InkBlack
		tok.BgContainer = Mix(InkBlack, Ivory, 0.04)
		tok.BgContainerSecondary = Mix(InkBlack, Ivory, 0.07)
		tok.BgElevated = Mix(InkBlack, Ivory, 0.09)
		tok.BgMask = InkBlack.Alpha(0.72)
		tok.BgBlur = InkBlack.Alpha(0.82)
		tok.BgSpotlight = Mix(InkBlack, Ivory, 0.14)
		tok.BgSolid = Ivory
		tok.BgSolidHover = Ivory.Alpha(0.90)
		tok.BgSolidActive = Ivory.Alpha(0.80)
		tok.BgTextHover = Ivory.Alpha(0.08)
		tok.BgTextActive = Ivory.Alpha(0.14)
		tok.BgContainerDisabled = Ivory.Alpha(0.05)

		tok.Text = Ivory
		tok.TextBase = Ivory
		tok.TextHeading = Ivory
		tok.TextLabel = Ivory.Alpha(0.88)
		tok.TextSecondary = Ivory.Alpha(0.68)
		tok.TextDescription = Gray.Alpha(0.88)
		tok.TextTertiary = Gray.Alpha(0.80)
		tok.TextQuaternary = Gray.Alpha(0.60)
		tok.TextPlaceholder = Gray.Alpha(0.72)
		tok.TextDisabled = Gray.Alpha(0.50)
		tok.TextLightSolid = Ivory

		tok.Fill = Ivory.Alpha(0.16)
		tok.FillSecondary = Ivory.Alpha(0.12)
		tok.FillTertiary = Ivory.Alpha(0.08)
		tok.FillQuaternary = Ivory.Alpha(0.05)
		tok.FillAlter = Ivory.Alpha(0.06)
		tok.FillContent = Ivory.Alpha(0.10)
		tok.FillContentHover = Ivory.Alpha(0.16)

		tok.Border = Ivory.Alpha(float32(min(cfg.BorderAlpha, 0.35)))
		tok.BorderSecondary = Ivory.Alpha(float32(min(cfg.BorderAlpha*0.50, 0.18)))
		tok.BorderDisabled = Ivory.Alpha(0.10)
		tok.BorderBg = tok.BgContainer
		tok.Split = tok.BorderSecondary
		tok.Shadow = InkBlack.Alpha(0.52)

		tok.Primary = primary
		tok.PrimaryHover = Mix(primary, Ivory, 0.16)
		tok.PrimaryActive = Mix(primary, InkBlack, 0.14)
		tok.PrimaryForeground = Ivory
		tok.PrimaryBg = primary.Alpha(0.24)
		tok.PrimaryBgHover = primary.Alpha(0.34)
		tok.PrimaryFill = primary.Alpha(0.22)
		tok.PrimaryFillSecondary = primary.Alpha(0.18)
		tok.PrimaryFillTertiary = primary.Alpha(0.14)
		tok.PrimaryFillQuaternary = primary.Alpha(0.10)
		tok.PrimaryBorder = primary.Alpha(0.68)
		tok.PrimaryBorderHover = primary
		tok.PrimaryText = Mix(primary, Ivory, 0.24)
		tok.PrimaryTextHover = Mix(primary, Ivory, 0.36)
		tok.PrimaryTextActive = primary

		tok.Success = VerdigrisGreen
		tok.SuccessHover = Mix(VerdigrisGreen, Ivory, 0.16)
		tok.SuccessActive = Mix(VerdigrisGreen, InkBlack, 0.14)
		tok.SuccessBg = VerdigrisGreen.Alpha(0.22)
		tok.SuccessBgHover = VerdigrisGreen.Alpha(0.30)
		tok.SuccessBorder = VerdigrisGreen.Alpha(0.55)
		tok.SuccessText = Mix(VerdigrisGreen, Ivory, 0.25)

		tok.Error = Cinnabar
		tok.ErrorHover = Mix(Cinnabar, Ivory, 0.16)
		tok.ErrorActive = Mix(Cinnabar, InkBlack, 0.14)
		tok.ErrorBg = Cinnabar.Alpha(0.22)
		tok.ErrorBgHover = Cinnabar.Alpha(0.30)
		tok.ErrorBorder = Cinnabar.Alpha(0.55)
		tok.ErrorText = Mix(Cinnabar, Ivory, 0.25)

		tok.Info = IndigoBlue
		tok.InfoHover = Mix(IndigoBlue, Ivory, 0.22)
		tok.InfoActive = Mix(IndigoBlue, InkBlack, 0.12)
		tok.InfoBg = IndigoBlue.Alpha(0.34)
		tok.InfoBgHover = IndigoBlue.Alpha(0.44)
		tok.InfoBorder = Mix(IndigoBlue, Ivory, 0.35).Alpha(0.65)
		tok.InfoText = Ivory

		tok.Warning = accentYellow
		tok.WarningHover = Mix(accentYellow, Ivory, 0.16)
		tok.WarningActive = Mix(accentYellow, InkBlack, 0.14)
		tok.WarningBg = accentOther.Alpha(0.20)
		tok.WarningBgHover = accentOther.Alpha(0.28)
		tok.WarningBorder = accentYellow.Alpha(0.55)
		tok.WarningText = Mix(accentYellow, Ivory, 0.22)
	} else {
		tok = *Light()
		tok.Dark = false
		if cfg.BaseSurface == SurfaceGray {
			tok.BgBase = Gray
			tok.BgLayout = Gray
			tok.BgContainer = Ivory
			tok.BgContainerSecondary = Mix(Ivory, Gray, 0.08)
			tok.BgElevated = Ivory
			tok.TextSecondary = InkBlack.Alpha(0.66)
			tok.TextDescription = InkBlack.Alpha(0.58)
			tok.TextTertiary = InkBlack.Alpha(0.52)
			tok.TextQuaternary = InkBlack.Alpha(0.38)
			tok.TextPlaceholder = InkBlack.Alpha(0.42)
			tok.Border = InkBlack.Alpha(float32(max(0.18, cfg.BorderAlpha*0.70)))
			tok.BorderSecondary = InkBlack.Alpha(0.14)
		} else {
			tok.BgBase = Ivory
			tok.BgLayout = Mix(Ivory, accentYellow, 0.08)
			tok.BgContainer = Ivory
			tok.BgContainerSecondary = Mix(Ivory, accentYellow, 0.05)
			tok.BgElevated = Ivory
			tok.TextSecondary = Gray
			tok.TextDescription = Gray.Alpha(0.85)
			tok.TextTertiary = Gray.Alpha(0.75)
			tok.TextQuaternary = Gray.Alpha(0.55)
			tok.TextPlaceholder = Gray.Alpha(0.65)
			tok.Border = accentYellow.Alpha(float32(cfg.BorderAlpha))
			tok.BorderSecondary = accentYellow.Alpha(float32(min(cfg.BorderAlpha*0.52, 0.45)))
		}

		tok.BgMask = InkBlack.Alpha(0.35)
		tok.BgBlur = Ivory.Alpha(0.84)
		tok.BgSpotlight = InkBlack
		tok.BgSolid = InkBlack
		tok.BgSolidHover = InkBlack.Alpha(0.88)
		tok.BgSolidActive = InkBlack.Alpha(0.76)
		tok.BgTextHover = accentYellow.Alpha(0.08)
		tok.BgTextActive = accentYellow.Alpha(0.14)
		tok.BgContainerDisabled = accentYellow.Alpha(0.06)

		tok.Text = InkBlack
		tok.TextBase = InkBlack
		tok.TextHeading = InkBlack
		tok.TextLabel = InkBlack.Alpha(0.88)
		tok.TextDisabled = Gray.Alpha(0.50)
		tok.TextLightSolid = Ivory

		tok.Fill = accentYellow.Alpha(0.18)
		tok.FillSecondary = accentYellow.Alpha(0.12)
		tok.FillTertiary = accentYellow.Alpha(0.08)
		tok.FillQuaternary = accentYellow.Alpha(0.05)
		tok.FillAlter = accentYellow.Alpha(0.06)
		tok.FillContent = accentYellow.Alpha(0.10)
		tok.FillContentHover = accentYellow.Alpha(0.16)

		tok.BorderDisabled = accentYellow.Alpha(0.16)
		tok.BorderBg = tok.BgContainer
		tok.Split = tok.BorderSecondary
		tok.Shadow = InkBlack.Alpha(0.16)

		tok.Primary = primary
		tok.PrimaryHover = Mix(primary, InkBlack, 0.14)
		tok.PrimaryActive = Mix(primary, InkBlack, 0.24)
		tok.PrimaryForeground = Ivory
		tok.PrimaryBg = primary.Alpha(0.14)
		tok.PrimaryBgHover = primary.Alpha(0.22)
		tok.PrimaryFill = primary.Alpha(0.16)
		tok.PrimaryFillSecondary = primary.Alpha(0.12)
		tok.PrimaryFillTertiary = primary.Alpha(0.09)
		tok.PrimaryFillQuaternary = primary.Alpha(0.06)
		tok.PrimaryBorder = primary.Alpha(0.55)
		tok.PrimaryBorderHover = primary
		tok.PrimaryText = primary
		tok.PrimaryTextHover = Mix(primary, InkBlack, 0.14)
		tok.PrimaryTextActive = Mix(primary, InkBlack, 0.24)

		tok.Success = VerdigrisGreen
		tok.SuccessHover = Mix(VerdigrisGreen, InkBlack, 0.14)
		tok.SuccessActive = Mix(VerdigrisGreen, InkBlack, 0.24)
		tok.SuccessBg = VerdigrisGreen.Alpha(0.14)
		tok.SuccessBgHover = VerdigrisGreen.Alpha(0.22)
		tok.SuccessBorder = VerdigrisGreen.Alpha(0.45)
		tok.SuccessText = VerdigrisGreen

		tok.Error = Cinnabar
		tok.ErrorHover = Mix(Cinnabar, InkBlack, 0.14)
		tok.ErrorActive = Mix(Cinnabar, InkBlack, 0.24)
		tok.ErrorBg = accentOther.Alpha(0.65)
		tok.ErrorBgHover = accentOther.Alpha(0.82)
		tok.ErrorBorder = Cinnabar.Alpha(0.45)
		tok.ErrorText = Cinnabar

		tok.Info = IndigoBlue
		tok.InfoHover = Mix(IndigoBlue, InkBlack, 0.12)
		tok.InfoActive = Mix(IndigoBlue, InkBlack, 0.22)
		tok.InfoBg = IndigoBlue.Alpha(0.12)
		tok.InfoBgHover = IndigoBlue.Alpha(0.20)
		tok.InfoBorder = IndigoBlue.Alpha(0.42)
		tok.InfoText = IndigoBlue

		tok.Warning = accentYellow
		tok.WarningHover = Mix(accentYellow, InkBlack, 0.14)
		tok.WarningActive = Mix(accentYellow, InkBlack, 0.24)
		tok.WarningBg = accentOther
		tok.WarningBgHover = Mix(accentOther, accentYellow, 0.12)
		tok.WarningBorder = accentYellow.Alpha(0.48)
		tok.WarningText = InkBlack
	}

	tok.Link = IndigoBlue
	tok.LinkHover = Mix(IndigoBlue, InkBlack, 0.16)
	tok.LinkActive = Mix(IndigoBlue, InkBlack, 0.24)
	tok.Icon = tok.TextSecondary
	tok.IconHover = tok.Text
	tok.Highlight = Cinnabar
	tok.White = Ivory
	tok.Gray = Gray

	// Map named tag colors strictly onto the 8 Chinese hues so components stay cohesive.
	tok.Red = Cinnabar
	tok.Volcano = Cinnabar
	tok.Magenta = accentOther
	tok.Orange = accentYellow
	tok.Gold = accentYellow
	tok.Yellow = accentYellow
	tok.Green = VerdigrisGreen
	tok.Lime = VerdigrisGreen
	tok.Cyan = VerdigrisGreen
	tok.Blue = IndigoBlue
	tok.Geekblue = IndigoBlue
	tok.Purple = IndigoBlue

	tok.BorderRadius = float32(cfg.Radius)
	tok.BorderRadiusLG = float32(cfg.CardRadius)
	tok.BorderRadiusSM = float32(max(cfg.Radius-2, 2))
	tok.BorderRadiusXS = float32(max(cfg.Radius-4, 2))
	tok.FontSize = float32(cfg.FontSize)
	tok.FontSizeSM = float32(max(cfg.FontSize-1, 10))
	tok.FontSizeLG = float32(cfg.FontSize + 2)
	tok.FontSizeXL = float32(cfg.FontSize + 6)
	return tok
}

func (t *Tokens) FillBorder() ui.Color {
	if t.Dark {
		return t.FillSecondary
	}
	return t.Fill
}

func (t *Tokens) FillBorderStrong() ui.Color {
	if t.Dark {
		return t.Fill
	}
	return Mix(t.Fill, t.Text, 0.15)
}

func (t *Tokens) Theme() *ui.Theme {
	return &ui.Theme{
		Dark:            t.Dark,
		Background:      t.BgLayout,
		Surface:         t.FillTertiary,
		SurfaceHover:    t.FillSecondary,
		SurfacePressed:  t.Fill,
		Border:          t.FillBorder(),
		Text:            t.Text,
		TextMuted:       t.TextSecondary,
		Accent:          t.Primary,
		AccentHover:     t.PrimaryHover,
		AccentPressed:   t.PrimaryActive,
		AccentText:      t.PrimaryForeground,
		Danger:          t.Error,
		Warning:         t.Warning,
		Success:         t.Success,
		Selection:       t.Primary.Alpha(0.26),
		Focus:           t.Info.Alpha(0.9),
		FocusRingWidth:  2,
		FocusRingOffset: 2,
		Scrollbar:       t.TextQuaternary,
		ScrollbarWidth:  6,
		Radius:          t.BorderRadius,
		Spacing:         4,
		FontSize:        t.FontSize,
	}
}
