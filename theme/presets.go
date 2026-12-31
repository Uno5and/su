// Modern presets adapted from Neinote_X under MIT. See LICENSE.lobe-mygo.
package theme

import "github.com/egoist/mygo/ui"

// PaletteID identifies one of su's curated theme presets.
type PaletteID string

const (
	// 3 Chinese minimalist 8-color presets (default family for project_go).
	PaletteChinaIvory PaletteID = "china-ivory"
	PaletteChinaInk   PaletteID = "china-ink"
	PaletteChinaGray  PaletteID = "china-gray"

	// 6 Neinote_X modern presets (opt-in for cross-project reuse).
	PaletteTeal     PaletteID = "teal"
	PaletteClaude   PaletteID = "claude"
	PaletteLight    PaletteID = "light"
	PaletteDark     PaletteID = "dark"
	PaletteTwilight PaletteID = "twilight"
	PaletteSand     PaletteID = "sand"
)

// PalettePreset holds display metadata and the precomputed native theme Config.
type PalettePreset struct {
	ID         PaletteID
	Name       string
	BadgeLabel string
	Group      string // "chinese" | "modern"
	IsDark     bool
	BgHex      string
	SidebarHex string
	PrimaryHex string
	AccentHex  string
	Config     *Config
}

var (
	presetsOrder = []PaletteID{
		PaletteChinaIvory,
		PaletteChinaInk,
		PaletteChinaGray,
		PaletteTeal,
		PaletteClaude,
		PaletteLight,
		PaletteDark,
		PaletteTwilight,
		PaletteSand,
	}

	presetsMap = map[PaletteID]*PalettePreset{
		PaletteChinaIvory: buildChinesePreset(PaletteChinaIvory, "象牙宣纸", "宣纸", SurfaceWhite, false),
		PaletteChinaInk:   buildChinesePreset(PaletteChinaInk, "松烟墨黑", "墨黑", SurfaceBlack, true),
		PaletteChinaGray:  buildChinesePreset(PaletteChinaGray, "素灰案台", "素灰", SurfaceGray, false),

		PaletteTeal: buildLightPalette(
			PaletteTeal,
			"Teal 薄荷青",
			"薄荷青",
			"#f8fafc",
			"#f1f5f9",
			"#ffffff",
			"#0d9488",
			"#0f766e",
			"#115e59",
			"#ccfbf1",
			"#e2e8f0",
			"#0f172a",
			"#475569",
		),
		PaletteClaude: buildLightPalette(
			PaletteClaude,
			"Claude 暖杏",
			"暖杏色",
			"#faf9f5",
			"#f0eee9",
			"#fdfcf9",
			"#b5490f",
			"#9a3d0c",
			"#7c3109",
			"#eeece7",
			"#ddd9d1",
			"#1f1c18",
			"#6e665e",
		),
		PaletteLight: buildLightPalette(
			PaletteLight,
			"Light 清爽白",
			"清爽白",
			"#f7f7f8",
			"#efeff1",
			"#ffffff",
			"#18181b",
			"#27272a",
			"#3f3f46",
			"#ececee",
			"#e2e2e6",
			"#09090b",
			"#71717a",
		),
		PaletteDark: buildDarkPalette(
			PaletteDark,
			"Dark 沉浸黑",
			"沉浸黑",
			"#17191c",
			"#111316",
			"#1f2227",
			"#2dd4bf",
			"#5eead4",
			"#14b8a6",
			"#1b2e2d",
			"#2c3038",
			"#f4f5f7",
			"#9ca3af",
		),
		PaletteTwilight: buildLightPalette(
			PaletteTwilight,
			"Twilight 暮光紫",
			"暮光紫",
			"#faf8ff",
			"#f3effe",
			"#ffffff",
			"#7c3aed",
			"#6d28d9",
			"#5b21b6",
			"#ede9fe",
			"#e4ddf7",
			"#1b1525",
			"#695d7a",
		),
		PaletteSand: buildLightPalette(
			PaletteSand,
			"Sky 海盐蓝",
			"海盐蓝",
			"#f5f9ff",
			"#eaf2fb",
			"#ffffff",
			"#2563eb",
			"#1d4ed8",
			"#1e40af",
			"#dbeafe",
			"#cfe0f5",
			"#0f172a",
			"#475569",
		),
	}
)

func buildChinesePreset(id PaletteID, name, badge, surface string, isDark bool) *PalettePreset {
	tc := DefaultTokenConfig()
	tc.BaseSurface = surface
	tok := BuildTokens(tc)
	// Pass tok to both slots so explicit preset selection always wins.
	cfg := NewFixedConfig(tok)
	return &PalettePreset{
		ID:         id,
		Name:       name,
		BadgeLabel: badge,
		Group:      "chinese",
		IsDark:     isDark,
		BgHex:      ColorHex(tok.BgContainer),
		SidebarHex: ColorHex(tok.BgLayout),
		PrimaryHex: ColorHex(tok.Primary),
		AccentHex:  ColorHex(tok.PrimaryBg),
		Config:     cfg,
	}
}

func buildLightPalette(
	id PaletteID,
	name, badge string,
	bgHex, sidebarHex, cardHex string,
	primaryHex, primaryHoverHex, primaryActiveHex string,
	accentHex, borderHex string,
	textHex, textSecHex string,
) *PalettePreset {
	tok := *Light()
	tok.Dark = false
	tok.BgBase = ui.Hex(bgHex)
	tok.BgLayout = ui.Hex(sidebarHex)
	tok.BgContainer = ui.Hex(cardHex)
	tok.BgContainerSecondary = ui.Hex(sidebarHex)
	tok.BgElevated = ui.Hex(cardHex)

	tok.Primary = ui.Hex(primaryHex)
	tok.PrimaryHover = ui.Hex(primaryHoverHex)
	tok.PrimaryActive = ui.Hex(primaryActiveHex)
	tok.PrimaryForeground = tok.TextLightSolid
	tok.PrimaryBg = ui.Hex(accentHex)
	tok.PrimaryBgHover = ui.Hex(accentHex)
	tok.PrimaryFill = ui.Hex(accentHex)
	tok.PrimaryFillSecondary = ui.Hex(accentHex)
	tok.PrimaryFillTertiary = ui.Hex(accentHex)
	tok.PrimaryBorder = ui.Hex(primaryHex)
	tok.PrimaryText = ui.Hex(primaryHex)
	tok.PrimaryTextHover = ui.Hex(primaryHoverHex)
	tok.PrimaryTextActive = ui.Hex(primaryActiveHex)

	tok.FillSecondary = ui.Hex(accentHex)
	tok.FillTertiary = ui.Hex(sidebarHex)
	tok.Border = ui.Hex(borderHex)
	tok.BorderSecondary = ui.Hex(borderHex)
	tok.Text = ui.Hex(textHex)
	tok.TextHeading = ui.Hex(textHex)
	tok.TextSecondary = ui.Hex(textSecHex)

	cfg := NewFixedConfig(tok)
	return &PalettePreset{
		ID:         id,
		Name:       name,
		BadgeLabel: badge,
		Group:      "modern",
		IsDark:     false,
		BgHex:      bgHex,
		SidebarHex: sidebarHex,
		PrimaryHex: primaryHex,
		AccentHex:  accentHex,
		Config:     cfg,
	}
}

func buildDarkPalette(
	id PaletteID,
	name, badge string,
	bgHex, sidebarHex, cardHex string,
	primaryHex, primaryHoverHex, primaryActiveHex string,
	accentHex, borderHex string,
	textHex, textSecHex string,
) *PalettePreset {
	tok := *Dark()
	tok.Dark = true
	tok.BgBase = ui.Hex(bgHex)
	tok.BgLayout = ui.Hex(sidebarHex)
	tok.BgContainer = ui.Hex(cardHex)
	tok.BgContainerSecondary = ui.Hex(sidebarHex)
	tok.BgElevated = ui.Hex(cardHex)

	tok.Primary = ui.Hex(primaryHex)
	tok.PrimaryHover = ui.Hex(primaryHoverHex)
	tok.PrimaryActive = ui.Hex(primaryActiveHex)
	tok.PrimaryForeground = ui.Hex("#0b1414")
	tok.PrimaryBg = ui.Hex(accentHex)
	tok.PrimaryBorder = ui.Hex(primaryHex)
	tok.PrimaryText = ui.Hex(primaryHex)
	tok.PrimaryTextHover = ui.Hex(primaryHoverHex)
	tok.PrimaryTextActive = ui.Hex(primaryActiveHex)

	tok.FillSecondary = ui.Hex(accentHex)
	tok.FillTertiary = ui.Hex(sidebarHex)
	tok.Border = ui.Hex(borderHex)
	tok.BorderSecondary = ui.Hex(borderHex)
	tok.Text = ui.Hex(textHex)
	tok.TextHeading = ui.Hex(textHex)
	tok.TextSecondary = ui.Hex(textSecHex)

	cfg := NewFixedConfig(tok)
	return &PalettePreset{
		ID:         id,
		Name:       name,
		BadgeLabel: badge,
		Group:      "modern",
		IsDark:     true,
		BgHex:      bgHex,
		SidebarHex: sidebarHex,
		PrimaryHex: primaryHex,
		AccentHex:  accentHex,
		Config:     cfg,
	}
}

// AllPalettes returns all 9 curated presets in display order.
func AllPalettes() []*PalettePreset {
	list := make([]*PalettePreset, 0, len(presetsOrder))
	for _, id := range presetsOrder {
		list = append(list, presetsMap[id])
	}
	return list
}

// PalettesByGroup returns presets belonging to group ("chinese" or "modern") in display order.
func PalettesByGroup(group string) []*PalettePreset {
	list := make([]*PalettePreset, 0, len(presetsOrder))
	for _, id := range presetsOrder {
		if p := presetsMap[id]; p != nil && p.Group == group {
			list = append(list, p)
		}
	}
	return list
}

// Lookup returns the PalettePreset for id and whether it was found.
func Lookup(id string) (*PalettePreset, bool) {
	p, ok := presetsMap[PaletteID(id)]
	return p, ok
}

// Get returns the PalettePreset for id, falling back to PaletteChinaIvory.
func Get(id string) *PalettePreset {
	if p, ok := presetsMap[PaletteID(id)]; ok {
		return p
	}
	return presetsMap[PaletteChinaIvory]
}

// NextPaletteID cycles to the next preset among all registered presets.
func NextPaletteID(current string) string {
	for i, id := range presetsOrder {
		if string(id) == current {
			next := presetsOrder[(i+1)%len(presetsOrder)]
			return string(next)
		}
	}
	return string(PaletteChinaIvory)
}

// Apply injects the active preset's semantic tokens into c for the current frame.
func Apply(c *ui.Context, paletteID string) (*PalettePreset, *Tokens) {
	preset := Get(paletteID)
	preset.Config.Apply(c)
	return preset, TokensOf(c)
}
