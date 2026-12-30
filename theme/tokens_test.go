package theme

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestBuildPaletteLocksSixAndVariesTwo(t *testing.T) {
	cfg := DefaultTokenConfig()
	cfg.AccentYellowHex = "#B58938" // 秋香
	cfg.AccentOtherHex = "#D6ECF0"  // 月白
	cfg.PrimaryRole = RoleBlue

	pal := BuildPalette(cfg)

	// 6 locked hues must never shift.
	if pal.BgWindow != Ivory {
		t.Errorf("BgWindow shifted: %+v", pal.BgWindow)
	}
	if pal.TextPrimary != MysteriousBlack {
		t.Errorf("TextPrimary shifted: %+v", pal.TextPrimary)
	}
	if pal.TextSecond != Gray {
		t.Errorf("TextSecond shifted: %+v", pal.TextSecond)
	}
	if pal.Info != IndigoBlue {
		t.Errorf("Info shifted: %+v", pal.Info)
	}
	if pal.Success != VerdigrisGreen {
		t.Errorf("Success shifted: %+v", pal.Success)
	}
	if pal.Danger != Cinnabar {
		t.Errorf("Danger shifted: %+v", pal.Danger)
	}

	// Variable accents & primary role apply.
	if pal.Accent != IndigoBlue {
		t.Errorf("Accent = %+v, want IndigoBlue", pal.Accent)
	}
	if pal.Warn != ui.Hex("#B58938") {
		t.Errorf("Warn = %+v, want #B58938", pal.Warn)
	}
	if pal.WarnBg != ui.Hex("#D6ECF0") {
		t.Errorf("WarnBg = %+v, want #D6ECF0", pal.WarnBg)
	}
}

func TestContrastRatioAndWCAGGrade(t *testing.T) {
	bw := ContrastRatio(ui.Hex("#000000"), ui.Hex("#FFFFFF"))
	if math.Abs(bw-21.0) > 0.05 {
		t.Fatalf("black/white ratio = %.2f, want ~21.0", bw)
	}
	if g := WCAGGrade(bw); g != "AAA" {
		t.Fatalf("grade = %q, want AAA", g)
	}

	// MysteriousBlack on Ivory must exceed AA readability.
	ink := ContrastRatio(MysteriousBlack, Ivory)
	if ink < 8.0 {
		t.Fatalf("MysteriousBlack/Ivory ratio = %.2f, expected >= 8.0", ink)
	}
	if g := WCAGGrade(ink); g != "AAA" {
		t.Fatalf("MysteriousBlack/Ivory grade = %q, want AAA", g)
	}
}

func TestTokenFileSaveLoadAndFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets", "theme.json")
	want := DefaultTokenConfig()
	want.AccentYellowHex = "#c89b40"
	want.AccentOtherHex = "e4c6d0"
	want.PrimaryRole = RoleGreen
	want.Radius = 11

	if err := SaveTokenFile(path, want); err != nil {
		t.Fatalf("SaveTokenFile failed: %v", err)
	}
	got, err := LoadTokenFile(path)
	if err != nil {
		t.Fatalf("LoadTokenFile failed: %v", err)
	}
	if got.AccentYellowHex != "#C89B40" || got.AccentOtherHex != "#E4C6D0" || got.PrimaryRole != RoleGreen || got.Radius != 11 {
		t.Fatalf("loaded token mismatch: %+v", got)
	}

	// Missing file falls back cleanly without error.
	fallback := LoadActiveToken(filepath.Join(t.TempDir(), "missing.json"))
	if fallback.PrimaryRole == "" || fallback.AccentYellowHex == "" {
		t.Fatalf("invalid fallback token: %+v", fallback)
	}

	if got := BuildPalette(DefaultTokenConfig()); got != ChinaMinimal {
		t.Fatalf("BuildPalette(DefaultTokenConfig()) != ChinaMinimal:\ngot : %+v\nwant: %+v", got, ChinaMinimal)
	}
}

func TestThreeBaseSurfaces(t *testing.T) {
	// White surface
	wCfg := DefaultTokenConfig()
	wCfg.BaseSurface = SurfaceWhite
	wPal := BuildPalette(wCfg)
	if wPal.BgWindow != Ivory || wPal.TextPrimary != InkBlack {
		t.Fatalf("white surface mismatch: bg=%+v fg=%+v", wPal.BgWindow, wPal.TextPrimary)
	}

	// Black surface (InkBlack #1F1E1C)
	bCfg := DefaultTokenConfig()
	bCfg.BaseSurface = SurfaceBlack
	bPal := BuildPalette(bCfg)
	bTh := BuildUITheme(bCfg)
	if bPal.BgWindow != InkBlack || bPal.TextPrimary != Ivory || !bTh.Dark {
		t.Fatalf("black surface mismatch: bg=%+v fg=%+v dark=%v", bPal.BgWindow, bPal.TextPrimary, bTh.Dark)
	}
	if r := ContrastRatio(bPal.TextPrimary, bPal.BgWindow); r < 14.0 {
		t.Fatalf("InkBlack/Ivory contrast = %.2f, want >= 14.0", r)
	}

	// Gray desk surface + Ivory floating card
	gCfg := DefaultTokenConfig()
	gCfg.BaseSurface = SurfaceGray
	gPal := BuildPalette(gCfg)
	if gPal.BgWindow != Gray || gPal.BgCard != Ivory || gPal.TextPrimary != InkBlack {
		t.Fatalf("gray surface mismatch: win=%+v card=%+v fg=%+v", gPal.BgWindow, gPal.BgCard, gPal.TextPrimary)
	}
}

func TestLoadTokenFilePartialJSONPreservesDefaults(t *testing.T) {
	dir := t.TempDir()
	partialPath := filepath.Join(dir, "partial.json")
	if err := os.WriteFile(partialPath, []byte(`{"baseSurface":"black"}`), 0o644); err != nil {
		t.Fatalf("write partial json: %v", err)
	}
	got, err := LoadTokenFile(partialPath)
	if err != nil {
		t.Fatalf("LoadTokenFile(partial): %v", err)
	}
	def := DefaultTokenConfig()
	if got.BaseSurface != SurfaceBlack {
		t.Fatalf("BaseSurface = %q, want %q", got.BaseSurface, SurfaceBlack)
	}
	if got.Radius != def.Radius || got.CardRadius != def.CardRadius || got.CardAlpha != def.CardAlpha {
		t.Fatalf("partial JSON zeroed defaults: got=(%v,%v,%v) want=(%v,%v,%v)",
			got.Radius, got.CardRadius, got.CardAlpha, def.Radius, def.CardRadius, def.CardAlpha)
	}

	explicitZeroPath := filepath.Join(dir, "zero.json")
	if err := os.WriteFile(explicitZeroPath, []byte(`{"radius":0,"cardAlpha":0}`), 0o644); err != nil {
		t.Fatalf("write zero json: %v", err)
	}
	zgot, err := LoadTokenFile(explicitZeroPath)
	if err != nil {
		t.Fatalf("LoadTokenFile(zero): %v", err)
	}
	if zgot.Radius != 0 || zgot.CardAlpha != 0 {
		t.Fatalf("explicit zero overwritten: radius=%v cardAlpha=%v", zgot.Radius, zgot.CardAlpha)
	}
}

func TestSurfaceBlackAccentHoverContrast(t *testing.T) {
	cfg := DefaultTokenConfig()
	cfg.BaseSurface = SurfaceBlack
	pal := BuildPalette(cfg)
	ratio := ContrastRatioOn(pal.FABText, CompositeOver(pal.AccentHover, pal.BgWindow))
	if ratio < 3.0 {
		t.Fatalf("SurfaceBlack AccentHover contrast = %.2f, want >= 3.0", ratio)
	}
}

func TestCompositeOverAndContrastRatioOn(t *testing.T) {
	// Opaque foreground matches ContrastRatio directly.
	if got, want := ContrastRatioOn(InkBlack, Ivory), ContrastRatio(InkBlack, Ivory); math.Abs(got-want) > 1e-9 {
		t.Fatalf("opaque ContrastRatioOn = %v, want %v", got, want)
	}
	// Semi-transparent white over InkBlack yields strictly lower contrast than opaque white.
	full := ContrastRatio(Ivory, InkBlack)
	half := ContrastRatioOn(ui.RGBA(Ivory.R, Ivory.G, Ivory.B, 0.5), InkBlack)
	if !(half > 1.0 && half < full) {
		t.Fatalf("expected 1.0 < half (%.2f) < full (%.2f)", half, full)
	}
}

func TestWatchThemeFileDetectsChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "theme.json")
	initial := DefaultTokenConfig()
	if err := SaveTokenFile(path, initial); err != nil {
		t.Fatalf("SaveTokenFile initial: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := make(chan TokenConfig, 1)
	WatchThemeFile(ctx, path, 20*time.Millisecond, func(cfg TokenConfig) {
		select {
		case ch <- cfg:
		default:
		}
	})

	updated := initial
	updated.BaseSurface = SurfaceBlack
	updated.PrimaryRole = RoleBlue
	if err := SaveTokenFile(path, updated); err != nil {
		t.Fatalf("SaveTokenFile updated: %v", err)
	}

	select {
	case got := <-ch:
		if got.BaseSurface != SurfaceBlack || got.PrimaryRole != RoleBlue {
			t.Fatalf("watched token mismatch: %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for WatchThemeFile callback")
	}
}
