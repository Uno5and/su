package theme

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestChinaMinimalHexConstants(t *testing.T) {
	want := map[string]string{
		"TeaBrown":        "#9E8368",
		"Ivory":           "#FFFBF0",
		"MysteriousBlack": "#1F1E1C",
		"Gray":            "#808080",
		"IndigoBlue":      "#065279",
		"WaterPink":       "#F3D3E7",
		"VerdigrisGreen":  "#549688",
		"Cinnabar":        "#C04851",
	}
	got := map[string]string{
		"TeaBrown":        HexTeaBrown,
		"Ivory":           HexIvory,
		"MysteriousBlack": HexMysteriousBlack,
		"Gray":            HexGray,
		"IndigoBlue":      HexIndigoBlue,
		"WaterPink":       HexWaterPink,
		"VerdigrisGreen":  HexVerdigrisGreen,
		"Cinnabar":        HexCinnabar,
	}
	if len(got) > 8 {
		t.Fatalf("palette exceeds 8-color limit: %d", len(got))
	}
	for k, w := range want {
		if g := got[k]; g != w {
			t.Errorf("%s = %q, want %q", k, g, w)
		}
	}
}

func TestDefaultIsChinaMinimal(t *testing.T) {
	if Default != ChinaMinimal {
		t.Fatal("Default palette must equal ChinaMinimal")
	}
	fields := []struct {
		name  string
		color ui.Color
	}{
		{"BgWindow", ChinaMinimal.BgWindow},
		{"BgCard", ChinaMinimal.BgCard},
		{"Border", ChinaMinimal.Border},
		{"Accent", ChinaMinimal.Accent},
		{"TextPrimary", ChinaMinimal.TextPrimary},
		{"TextSecond", ChinaMinimal.TextSecond},
		{"Success", ChinaMinimal.Success},
		{"Info", ChinaMinimal.Info},
		{"Warn", ChinaMinimal.Warn},
		{"WarnBg", ChinaMinimal.WarnBg},
		{"Danger", ChinaMinimal.Danger},
		{"DangerBg", ChinaMinimal.DangerBg},
		{"FABText", ChinaMinimal.FABText},
	}
	for _, f := range fields {
		if f.color.A == 0 {
			t.Errorf("ChinaMinimal.%s has zero alpha", f.name)
		}
	}
	if ChinaMinimal.BgWindow != Ivory {
		t.Errorf("BgWindow = %+v, want Ivory %+v", ChinaMinimal.BgWindow, Ivory)
	}
	if ChinaMinimal.TextPrimary != MysteriousBlack {
		t.Errorf("TextPrimary = %+v, want MysteriousBlack %+v", ChinaMinimal.TextPrimary, MysteriousBlack)
	}
}

func TestObsidianGoldPreserved(t *testing.T) {
	if ObsidianGold.BgWindow != ui.Hex("#111214") {
		t.Fatalf("ObsidianGold.BgWindow changed unexpectedly: %+v", ObsidianGold.BgWindow)
	}
}

func TestChinaMinimalUITheme(t *testing.T) {
	th := ChinaMinimal.UITheme()
	if th == nil {
		t.Fatal("UITheme() returned nil")
	}
	if th.Background != Ivory {
		t.Errorf("Background = %+v, want Ivory", th.Background)
	}
	if th.Text != MysteriousBlack {
		t.Errorf("Text = %+v, want MysteriousBlack", th.Text)
	}
	if th.Accent != TeaBrown {
		t.Errorf("Accent = %+v, want TeaBrown", th.Accent)
	}
	if th.Danger != Cinnabar {
		t.Errorf("Danger = %+v, want Cinnabar", th.Danger)
	}
	if th.Success != VerdigrisGreen {
		t.Errorf("Success = %+v, want VerdigrisGreen", th.Success)
	}
	if th.Radius != 8 || th.Spacing != 4 || th.FontSize != 13 {
		t.Errorf("defaults = (%v, %v, %v), want (8, 4, 13)", th.Radius, th.Spacing, th.FontSize)
	}

	custom := ChinaMinimal.UIThemeWith(12, 6, 15)
	if custom.Radius != 12 || custom.Spacing != 6 || custom.FontSize != 15 {
		t.Errorf("custom = (%v, %v, %v), want (12, 6, 15)", custom.Radius, custom.Spacing, custom.FontSize)
	}
}
