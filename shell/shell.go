package shell

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/theme"
)

const (
	defaultTitleBarHeight = 36
	defaultWindowWidth    = 460
	defaultWindowHeight   = 680
	defaultMinWidth       = 360
	defaultMinHeight      = 480
)

// AppOptions configures a unified project_go MyGo desktop application shell
// with the 8-color Chinese minimalist palette, consistent title bar, and system tray.
type AppOptions struct {
	Name              string
	Title             string
	Subtitle          string
	Width             int
	Height            int
	MinWidth          int
	MinHeight         int
	StateKey          string
	ThemeFile         string // Optional module theme JSON (e.g. "assets/theme.json"); falls back to global active_theme.json then ChinaMinimal.
	Palette           theme.Palette
	token             theme.TokenConfig
	uiTheme           *ui.Theme
	IconSVG           *ui.SVG
	TrayIconPNG       []byte
	UseSystemTitleBar bool
	// CloseToTray controls whether clicking the window close button hides to tray.
	// Defaults to true when nil.
	CloseToTray      *bool
	TrayToggleLabel  string
	TrayQuitLabel    string
	ExtraTrayMenu    []*mygo.MenuItem
	TitleBarTrailing func(c *ui.Context, app *App)
	Content          func(c *ui.Context, app *App)
	OnReady          func(app *App)
}

// App exposes lifecycle and window helpers to sub-module content views.
type App struct {
	mu       sync.RWMutex
	opts     AppOptions
	win      *mygo.Window
	tray     *mygo.Tray
	quitting atomic.Bool
}

// TitleBarOptions configures the optional right-side slot of the unified title bar.
type TitleBarOptions struct {
	Title    string
	Subtitle string
	Icon     *ui.SVG
	Palette  theme.Palette
	Trailing func(c *ui.Context)
}

// BoolPtr is a convenience helper for optional boolean fields such as CloseToTray.
func BoolPtr(v bool) *bool { return &v }

func normalizeOptions(opts AppOptions) AppOptions {
	if opts.Name == "" {
		opts.Name = "MyGoApp"
	}
	if opts.Title == "" {
		opts.Title = opts.Name
	}
	if opts.Width <= 0 {
		opts.Width = defaultWindowWidth
	}
	if opts.Height <= 0 {
		opts.Height = defaultWindowHeight
	}
	if opts.MinWidth <= 0 {
		opts.MinWidth = defaultMinWidth
	}
	if opts.MinHeight <= 0 {
		opts.MinHeight = defaultMinHeight
	}
	if opts.StateKey == "" {
		opts.StateKey = opts.Name + "-main-window"
	}
	if opts.Palette == (theme.Palette{}) {
		tok := theme.LoadActiveToken(opts.ThemeFile)
		opts.token = tok
		opts.Palette = theme.BuildPalette(tok)
		opts.uiTheme = theme.BuildUITheme(tok)
	} else {
		opts.token = theme.DefaultTokenConfig()
		if opts.uiTheme == nil {
			opts.uiTheme = opts.Palette.UITheme()
		}
	}
	if opts.CloseToTray == nil {
		opts.CloseToTray = BoolPtr(true)
	}
	if opts.TrayToggleLabel == "" {
		opts.TrayToggleLabel = "显示 / 隐藏窗口"
	}
	if opts.TrayQuitLabel == "" {
		opts.TrayQuitLabel = "退出 " + opts.Title
	}
	if len(opts.TrayIconPNG) == 0 {
		opts.TrayIconPNG = defaultTrayIconPNG()
	}
	return opts
}

func formatWindowTitle(title, subtitle string) string {
	if subtitle == "" {
		return title
	}
	return fmt.Sprintf("%s · %s", title, subtitle)
}

// Run boots a pure-Go MyGo native desktop app using the unified shell.
func Run(opts AppOptions) error {
	opts = normalizeOptions(opts)
	app := &App{opts: opts}

	mygo.App.SetName(opts.Name)

	mygo.App.WhenReady(func() {
		winTitle := formatWindowTitle(opts.Title, opts.Subtitle)
		winOpts := mygo.WindowOptions{
			Title:           winTitle,
			Width:           opts.Width,
			Height:          opts.Height,
			MinWidth:        opts.MinWidth,
			MinHeight:       opts.MinHeight,
			StateKey:        opts.StateKey,
			BackgroundColor: theme.ColorHex(opts.Palette.BgWindow),
			Content: ui.View(func(c *ui.Context) {
				app.renderRoot(c)
			}),
		}
		if !opts.UseSystemTitleBar && runtime.GOOS != "js" {
			winOpts.TitleBarStyle = mygo.TitleBarHidden
			winOpts.TitleBarHeight = defaultTitleBarHeight
		}

		win := mygo.NewWindow(winOpts)
		if opts.Palette.BgWindow != theme.Ivory {
			_ = win.SetBackgroundColor(theme.ColorHex(opts.Palette.BgWindow))
		}
		if len(opts.TrayIconPNG) > 0 && runtime.GOOS != "js" {
			_ = win.SetIcon(opts.TrayIconPNG)
		}

		app.mu.Lock()
		app.win = win
		app.mu.Unlock()

		if runtime.GOOS != "js" {
			win.OnClose(func(e *mygo.CloseEvent) {
				if app.quitting.Load() {
					return
				}
				if opts.CloseToTray != nil && *opts.CloseToTray {
					e.PreventDefault()
					win.Hide()
				}
			})

			app.registerTray(opts, winTitle)
		}

		if opts.OnReady != nil {
			opts.OnReady(app)
		}
	})

	mygo.App.OnBeforeQuit(func(_ *mygo.QuitEvent) {
		app.quitting.Store(true)
	})

	return mygo.App.Run()
}

func (a *App) registerTray(opts AppOptions, winTitle string) {
	items := []*mygo.MenuItem{
		{
			ID:    "shell-toggle",
			Label: opts.TrayToggleLabel,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.ToggleWindow()
			},
		},
	}
	if len(opts.ExtraTrayMenu) > 0 {
		items = append(items, &mygo.MenuItem{Type: mygo.MenuItemSeparator})
		items = append(items, opts.ExtraTrayMenu...)
	}
	items = append(items,
		&mygo.MenuItem{Type: mygo.MenuItemSeparator},
		&mygo.MenuItem{
			ID:    "shell-quit",
			Label: opts.TrayQuitLabel,
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				a.Quit()
			},
		},
	)

	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      opts.Name,
		Icon:    opts.TrayIconPNG,
		ToolTip: winTitle,
		Menu:    mygo.NewMenu(items),
	})
	if err != nil {
		return
	}
	tray.OnClick(func() {
		a.ToggleWindow()
	})

	a.mu.Lock()
	a.tray = tray
	a.mu.Unlock()
}

func (a *App) renderRoot(c *ui.Context) {
	a.mu.RLock()
	pal := a.opts.Palette
	uiTh := a.opts.uiTheme
	useSysBar := a.opts.UseSystemTitleBar
	title := a.opts.Title
	subtitle := a.opts.Subtitle
	icon := a.opts.IconSVG
	trailing := a.opts.TitleBarTrailing
	content := a.opts.Content
	a.mu.RUnlock()

	if uiTh == nil {
		uiTh = pal.UITheme()
	}
	semTok := theme.BuildTokens(a.Token())
	ui.Themed(c, uiTh).Fill().Children(func() {
		theme.ApplyNativeTheme(c, uiTh, &semTok)
		ui.Column(c).Fill().Background(pal.BgWindow).Children(func() {
			if !useSysBar {
				var tbTrailing func(c *ui.Context)
				if trailing != nil {
					tbTrailing = func(tc *ui.Context) {
						trailing(tc, a)
					}
				}
				RenderTitleBar(c, TitleBarOptions{
					Title:    title,
					Subtitle: subtitle,
					Icon:     icon,
					Palette:  pal,
					Trailing: tbTrailing,
				})
			}
			ui.Box(c).Grow(1).MinHeight(0).WidthPercent(100).Children(func() {
				if content != nil {
					content(c, a)
				}
			})
		})
	})
}

// RenderTitleBar draws the unified project_go minimalist top title bar.
// It reserves room for native OS window buttons via ui.Context.TitleBar()
// and enables drag-to-move / double-click-maximize via DragWindow().
func RenderTitleBar(c *ui.Context, opts TitleBarOptions) {
	pal := opts.Palette
	if pal == (theme.Palette{}) {
		pal = theme.Default
	}
	bar := c.TitleBar()
	h := max(bar.Height, float32(defaultTitleBarHeight))
	padLeft := bar.Left + 12
	padRight := bar.Right + 10

	barBg := pal.BgWindow
	if pal.BgWindow == theme.Gray {
		barBg = pal.BgCard
	}
	ui.Column(c).WidthPercent(100).Background(barBg).Shrink(0).Children(func() {
		ui.Row(c).
			WidthPercent(100).
			Height(h).
			Padding(0, padRight, 0, padLeft).
			AlignItems(ui.Center).
			Justify(ui.SpaceBetween).
			DragWindow().
			Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).MinWidth(0).Children(func() {
					if opts.Icon != nil {
						ui.Box(c).Size(18, 18).Radius(4).Clip().AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
							ui.Image(c, opts.Icon).Size(18, 18)
						})
					} else {
						ui.Box(c).Size(16, 16).Radius(4).Background(pal.Accent).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).Children(func() {
							ui.Box(c).Size(6, 6).Radius(2).Background(pal.BgWindow)
						})
					}

					ui.Row(c).AlignItems(ui.Center).Gap(5).MinWidth(0).Children(func() {
						ui.Text(c, opts.Title).FontSize(12).FontWeight(700).TextColor(pal.TextPrimary).SingleLine()
						if opts.Subtitle != "" {
							ui.Text(c, "·").FontSize(12).TextColor(pal.TextMuted)
							ui.Text(c, opts.Subtitle).FontSize(11).FontWeight(500).TextColor(pal.TextSecond).SingleLine()
						}
					})
				})

				if opts.Trailing != nil {
					ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0).Children(func() {
						opts.Trailing(c)
					})
				}
			})

		ui.Box(c).WidthPercent(100).Height(1).Background(pal.BorderSubtle)
	})
}

// Window returns the main window, or nil before App.WhenReady completes.
func (a *App) Window() *mygo.Window {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.win
}

// Tray returns the registered system tray icon, or nil if unavailable.
func (a *App) Tray() *mygo.Tray {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.tray
}

// Palette returns the active palette.
func (a *App) Palette() theme.Palette {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.opts.Palette
}

// Token returns the resolved theme TokenConfig for building a components.Kit.
func (a *App) Token() theme.TokenConfig {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.opts.token
}

// SetToken applies a new theme TokenConfig at runtime, updates the native window
// background color, and schedules a redraw.
func (a *App) SetToken(cfg theme.TokenConfig) {
	cfg = theme.NormalizeToken(cfg)
	pal := theme.BuildPalette(cfg)
	uiTh := theme.BuildUITheme(cfg)

	a.mu.Lock()
	a.opts.token = cfg
	a.opts.Palette = pal
	a.opts.uiTheme = uiTh
	win := a.win
	a.mu.Unlock()

	if win != nil {
		_ = win.SetBackgroundColor(theme.ColorHex(pal.BgWindow))
		win.Invalidate()
	}
}

// ReloadTheme re-resolves the active token from ThemeFile -> global fallback -> defaults
// and applies it at runtime via SetToken.
func (a *App) ReloadTheme() theme.TokenConfig {
	a.mu.RLock()
	themeFile := a.opts.ThemeFile
	a.mu.RUnlock()

	tok := theme.LoadActiveToken(themeFile)
	a.SetToken(tok)
	return tok
}

// ShowWindow restores and focuses the main window.
func (a *App) ShowWindow() {
	win := a.Window()
	if win == nil {
		return
	}
	win.Show()
	win.Restore()
	win.Focus()
}

// HideWindow hides the main window to the system tray.
func (a *App) HideWindow() {
	if win := a.Window(); win != nil {
		win.Hide()
	}
}

// ToggleWindow shows the window when hidden, or hides it when visible.
func (a *App) ToggleWindow() {
	win := a.Window()
	if win == nil {
		return
	}
	if win.IsVisible() {
		win.Hide()
		return
	}
	a.ShowWindow()
}

// Invalidate schedules a native UI redraw.
func (a *App) Invalidate() {
	if win := a.Window(); win != nil {
		win.Invalidate()
	}
}

// Quit marks the app as quitting, destroys the tray icon, and exits cleanly.
func (a *App) Quit() {
	a.quitting.Store(true)
	a.mu.RLock()
	tray := a.tray
	a.mu.RUnlock()
	if tray != nil {
		tray.Destroy()
	}
	mygo.App.Quit()
}
