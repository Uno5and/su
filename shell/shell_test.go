package shell

import (
	"bytes"
	"image/png"
	"path/filepath"
	"testing"

	"github.com/Uno5and/su/theme"
)

func TestNormalizeOptionsDefaults(t *testing.T) {
	opts := normalizeOptions(AppOptions{Name: "Demo"})
	if opts.Title != "Demo" {
		t.Fatalf("Title = %q, want Demo", opts.Title)
	}
	if opts.Width != defaultWindowWidth || opts.Height != defaultWindowHeight {
		t.Fatalf("size = %dx%d, want %dx%d", opts.Width, opts.Height, defaultWindowWidth, defaultWindowHeight)
	}
	if opts.StateKey != "Demo-main-window" {
		t.Fatalf("StateKey = %q, want Demo-main-window", opts.StateKey)
	}
	if opts.Palette != theme.ChinaMinimal {
		t.Fatal("default palette must be theme.ChinaMinimal")
	}
	if opts.CloseToTray == nil || !*opts.CloseToTray {
		t.Fatal("CloseToTray must default to true")
	}
	if len(opts.TrayIconPNG) == 0 {
		t.Fatal("TrayIconPNG must have fallback bytes")
	}
}

func TestFormatWindowTitle(t *testing.T) {
	if got := formatWindowTitle("Poro 渡口", "Antigravity 会话同步"); got != "Poro 渡口 · Antigravity 会话同步" {
		t.Fatalf("got %q", got)
	}
	if got := formatWindowTitle("Poro", ""); got != "Poro" {
		t.Fatalf("got %q", got)
	}
}

func TestDefaultTrayIconPNGValid(t *testing.T) {
	data := defaultTrayIconPNG()
	pngSig := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if !bytes.HasPrefix(data, pngSig) {
		t.Fatal("fallback tray icon missing PNG header")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png.DecodeConfig failed: %v", err)
	}
	if cfg.Width != 16 || cfg.Height != 16 {
		t.Fatalf("icon dimensions = %dx%d, want 16x16", cfg.Width, cfg.Height)
	}
}

func TestNormalizeOptionsThemeFileAndTrayLabels(t *testing.T) {
	themePath := filepath.Join(t.TempDir(), "assets", "theme.json")
	tok := theme.DefaultTokenConfig()
	tok.BaseSurface = theme.SurfaceBlack
	tok.PrimaryRole = theme.RoleBlue
	if err := theme.SaveTokenFile(themePath, tok); err != nil {
		t.Fatalf("SaveTokenFile failed: %v", err)
	}

	opts := normalizeOptions(AppOptions{
		Name:            "Demo",
		Title:           "Demo App",
		ThemeFile:       themePath,
		TrayToggleLabel: "Show / Hide",
		TrayQuitLabel:   "Quit Demo",
	})
	if opts.token.BaseSurface != theme.SurfaceBlack || opts.token.PrimaryRole != theme.RoleBlue {
		t.Fatalf("ThemeFile not loaded: %+v", opts.token)
	}
	if opts.Palette.BgWindow != theme.InkBlack || opts.Palette.Accent != theme.IndigoBlue {
		t.Fatalf("Palette mismatch from ThemeFile: bg=%+v accent=%+v", opts.Palette.BgWindow, opts.Palette.Accent)
	}
	if opts.TrayToggleLabel != "Show / Hide" || opts.TrayQuitLabel != "Quit Demo" {
		t.Fatalf("custom tray labels lost: toggle=%q quit=%q", opts.TrayToggleLabel, opts.TrayQuitLabel)
	}

	// Explicit Palette takes precedence over ThemeFile.
	explicit := normalizeOptions(AppOptions{
		Name:      "Demo",
		ThemeFile: themePath,
		Palette:   theme.ChinaMinimal,
	})
	if explicit.Palette != theme.ChinaMinimal {
		t.Fatal("explicit Palette should take precedence over ThemeFile")
	}
	if explicit.TrayToggleLabel != "显示 / 隐藏窗口" || explicit.TrayQuitLabel != "退出 Demo" {
		t.Fatalf("default tray labels mismatch: toggle=%q quit=%q", explicit.TrayToggleLabel, explicit.TrayQuitLabel)
	}
}

func TestAppSetTokenAndReloadTheme(t *testing.T) {
	themePath := filepath.Join(t.TempDir(), "theme.json")
	initial := theme.DefaultTokenConfig()
	if err := theme.SaveTokenFile(themePath, initial); err != nil {
		t.Fatalf("SaveTokenFile initial: %v", err)
	}

	app := &App{opts: normalizeOptions(AppOptions{Name: "Demo", ThemeFile: themePath})}
	if app.Token().BaseSurface != theme.SurfaceWhite {
		t.Fatalf("initial BaseSurface = %q, want white", app.Token().BaseSurface)
	}

	next := initial
	next.BaseSurface = theme.SurfaceGray
	next.PrimaryRole = theme.RoleGreen
	app.SetToken(next)
	if app.Token().BaseSurface != theme.SurfaceGray || app.Palette().BgWindow != theme.Gray || app.Palette().Accent != theme.VerdigrisGreen {
		t.Fatalf("SetToken did not update state: tok=%+v bg=%+v accent=%+v", app.Token(), app.Palette().BgWindow, app.Palette().Accent)
	}

	saved := initial
	saved.BaseSurface = theme.SurfaceBlack
	saved.PrimaryRole = theme.RoleRed
	if err := theme.SaveTokenFile(themePath, saved); err != nil {
		t.Fatalf("SaveTokenFile saved: %v", err)
	}

	reloaded := app.ReloadTheme()
	if reloaded.BaseSurface != theme.SurfaceBlack || app.Palette().BgWindow != theme.InkBlack || app.Palette().Accent != theme.Cinnabar {
		t.Fatalf("ReloadTheme mismatch: tok=%+v bg=%+v accent=%+v", reloaded, app.Palette().BgWindow, app.Palette().Accent)
	}
}
