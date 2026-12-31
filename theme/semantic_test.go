package theme

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBuildTokensChineseSurfaces(t *testing.T) {
	for _, s := range []struct {
		surface string
		wantDk  bool
		wantBg  ui.Color
	}{
		{SurfaceWhite, false, Ivory},
		{SurfaceBlack, true, InkBlack},
		{SurfaceGray, false, Gray},
	} {
		cfg := DefaultTokenConfig()
		cfg.BaseSurface = s.surface
		tok := BuildTokens(cfg)
		if tok.Dark != s.wantDk {
			t.Errorf("surface %q: Dark=%v, want %v", s.surface, tok.Dark, s.wantDk)
		}
		if tok.BgBase != s.wantBg {
			t.Errorf("surface %q: BgBase=%v, want %v", s.surface, tok.BgBase, s.wantBg)
		}
		if ContrastRatioOn(tok.Text, tok.BgContainer) < 4.5 {
			t.Errorf("surface %q: text/container contrast too low: %.2f", s.surface, ContrastRatioOn(tok.Text, tok.BgContainer))
		}
		if tok.BorderRadius <= 0 || tok.FontSize <= 0 {
			t.Errorf("surface %q: expected positive metrics", s.surface)
		}
	}
}

func TestAllPalettesAndApply(t *testing.T) {
	list := AllPalettes()
	if len(list) != 9 {
		t.Fatalf("len(AllPalettes()) = %d, want 9", len(list))
	}
	if Get("nonexistent").ID != PaletteChinaIvory {
		t.Fatalf("expected fallback to PaletteChinaIvory")
	}
	for _, p := range list {
		tt := ui.NewTester(func(c *ui.Context) {
			preset, tok := Apply(c, string(p.ID))
			if preset.ID != p.ID {
				t.Errorf("Apply(%q) returned %q", p.ID, preset.ID)
			}
			if tok.Dark != p.IsDark {
				t.Errorf("Apply(%q) Dark=%v, want %v", p.ID, tok.Dark, p.IsDark)
			}
			if got := TokensOf(c); got.Primary != tok.Primary {
				t.Errorf("TokensOf mismatch for %q", p.ID)
			}
			// Verify ApplyNativeTheme preserves TokensOf lookup.
			custom := *c.Theme()
			custom.Radius = 11
			ApplyNativeTheme(c, &custom, tok)
			if got := TokensOf(c); got.Primary != tok.Primary {
				t.Errorf("ApplyNativeTheme lost TokensOf for %q", p.ID)
			}
		}, 320, 200)
		tt.Frame()
	}
}

func TestLookupAndPalettesByGroup(t *testing.T) {
	p, ok := Lookup(string(PaletteTeal))
	if !ok || p == nil || p.ID != PaletteTeal {
		t.Fatalf("Lookup(%q) = (%v, %v), want PaletteTeal", PaletteTeal, p, ok)
	}
	if p, ok := Lookup("does-not-exist"); ok || p != nil {
		t.Fatalf("Lookup(missing) = (%v, %v), want (nil, false)", p, ok)
	}

	chinese := PalettesByGroup("chinese")
	if len(chinese) != 3 {
		t.Fatalf("len(PalettesByGroup(\"chinese\")) = %d, want 3", len(chinese))
	}

	modern := PalettesByGroup("modern")
	wantModern := []PaletteID{
		PaletteTeal,
		PaletteClaude,
		PaletteLight,
		PaletteDark,
		PaletteTwilight,
		PaletteSand,
	}
	if len(modern) != len(wantModern) {
		t.Fatalf("len(PalettesByGroup(\"modern\")) = %d, want %d", len(modern), len(wantModern))
	}
	for i, want := range wantModern {
		if modern[i].ID != want {
			t.Errorf("modern[%d].ID = %q, want %q", i, modern[i].ID, want)
		}
	}
}
