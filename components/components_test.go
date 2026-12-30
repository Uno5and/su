package components

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/theme"
)

func TestButtonColorsMatchPaletteAcrossSurfaces(t *testing.T) {
	surfaces := []string{theme.SurfaceWhite, theme.SurfaceBlack, theme.SurfaceGray}
	for _, sf := range surfaces {
		cfg := theme.DefaultTokenConfig()
		cfg.BaseSurface = sf
		pal := theme.BuildPalette(cfg)

		fg, bg, _, _, hasBorder := ButtonColors(pal, VariantPrimary)
		if fg != pal.FABText || bg != pal.Accent || hasBorder {
			t.Errorf("surface %s primary mismatch: fg=%+v bg=%+v border=%v", sf, fg, bg, hasBorder)
		}

		dfg, dbg, dHover, dBorderColor, dBorder := ButtonColors(pal, VariantDanger)
		wantHover := ui.RGBA(pal.Danger.R, pal.Danger.G, pal.Danger.B, 0.26)
		wantBorder := ui.RGBA(pal.Danger.R, pal.Danger.G, pal.Danger.B, 0.40)
		if dfg != pal.Danger || dbg != pal.DangerBg || !dBorder || dHover != wantHover || dBorderColor != wantBorder {
			t.Errorf("surface %s danger mismatch: fg=%+v bg=%+v hover=%+v borderColor=%+v border=%v",
				sf, dfg, dbg, dHover, dBorderColor, dBorder)
		}
	}
}

func TestDangerButtonDerivesFromPaletteDanger(t *testing.T) {
	pal := theme.ChinaMinimal
	pal.Danger = theme.IndigoBlue
	pal.WarnBg = theme.WaterPink
	_, _, hover, border, _ := ButtonColors(pal, VariantDanger)
	if hover == pal.WarnBg {
		t.Fatal("VariantDanger hover must not reuse WarnBg")
	}
	if hover.R != pal.Danger.R || hover.G != pal.Danger.G || hover.B != pal.Danger.B {
		t.Fatalf("VariantDanger hover RGB = (%d,%d,%d), want Danger (%d,%d,%d)",
			hover.R, hover.G, hover.B, pal.Danger.R, pal.Danger.G, pal.Danger.B)
	}
	if border.R != pal.Danger.R || border.G != pal.Danger.G || border.B != pal.Danger.B {
		t.Fatalf("VariantDanger border RGB = (%d,%d,%d), want Danger (%d,%d,%d)",
			border.R, border.G, border.B, pal.Danger.R, pal.Danger.G, pal.Danger.B)
	}
}

func TestBadgeColorsEnsureReadableWarnInk(t *testing.T) {
	pal := theme.ChinaMinimal
	fg, bg := BadgeColors(pal, ToneWarn)
	if r := theme.ContrastRatio(fg, bg); r < 4.5 {
		t.Fatalf("ToneWarn contrast = %.2f, want >= 4.5 (fg=%+v bg=%+v)", r, fg, bg)
	}
}

func TestKitFromToken(t *testing.T) {
	cfg := theme.DefaultTokenConfig()
	cfg.BaseSurface = theme.SurfaceBlack
	cfg.Radius = 10
	cfg.CardRadius = 14
	cfg.Spacing = 6
	cfg.FontSize = 14

	k := FromToken(cfg)
	if k.Pal.BgWindow != theme.InkBlack || k.Pal.TextPrimary != theme.Ivory {
		t.Fatalf("unexpected Kit palette: bg=%+v fg=%+v", k.Pal.BgWindow, k.Pal.TextPrimary)
	}
	if k.Radius != 10 || k.CardRadius != 14 || k.Spacing != 6 || k.FontSize != 14 {
		t.Fatalf("unexpected Kit sizes: r=%v cr=%v sp=%v fs=%v", k.Radius, k.CardRadius, k.Spacing, k.FontSize)
	}
}
