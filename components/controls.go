// Core animated controls adapted from Neinote_X internal/ui/kit (MIT / LobeHub). See LICENSE.lobe-mygo.
package components

import (
	"math"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/icons/lucide"
	"github.com/Uno5and/su/theme"
)

// ControlSize scales control height, padding, and font size consistently.
type ControlSize uint8

const (
	SizeMiddle ControlSize = iota
	SizeSmall
	SizeLarge
)

// PushButtonVariant selects a styled button variant.
type PushButtonVariant uint8

const (
	BtnDefault PushButtonVariant = iota
	BtnPrimary
	BtnDashed
	BtnFilled
	BtnText
	BtnLink
)

// PushButtonOptions configures PushButton.
type PushButtonOptions struct {
	Variant PushButtonVariant
	Size    ControlSize
	Icon    *ui.SVG
}

var (
	controlTransition = ui.ElementTransition{
		Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(0.32, 0.72, 0, 1), Colors: true,
	}
	fieldTransition = ui.ElementTransition{
		Duration: 150 * time.Millisecond, Ease: overlayEaseOut, Colors: true, Shadows: true,
	}
	switchTransition     = ui.ElementTransition{Duration: 200 * time.Millisecond, Ease: overlayEaseOut, Colors: true, Shadows: true}
	switchThumbAnimation = ui.Animation{Spring: ui.SpringOptions{Stiffness: 360, Damping: 24, Mass: 1}}
	thumbRingAnim        = ui.Animation{Duration: 150 * time.Millisecond, Ease: overlayEaseOut}
	checkboxTransition   = ui.ElementTransition{Duration: 150 * time.Millisecond, Ease: overlayEaseOut, Colors: true}
)

// PushButton draws a semantic token-driven button with 6 variants and 3 sizes.
func PushButton(c *ui.Context, label string, opts PushButtonOptions) ui.Element {
	tok := theme.TokensOf(c)
	height, pad, font, radius := float32(32), float32(14), float32(13), tok.BorderRadiusSM
	switch opts.Size {
	case SizeSmall:
		height, pad, font = 24, 8, 12
	case SizeLarge:
		height, pad, font, radius = 40, 16, 14, tok.BorderRadius
	}
	button := ui.ButtonBase(c).Height(height).PaddingX(pad).Gap(6).Radius(radius).
		AlignItems(ui.Center).Justify(ui.Center).
		FontSize(font).FontWeight(500).Cursor(ui.CursorPointer).Transition(controlTransition)
	bg, bd, fg := pushButtonPalette(button, tok, opts.Variant)
	button.Background(bg).Border(1, bd).TextColor(fg)
	switch opts.Variant {
	case BtnDashed:
		button.BorderStyle(ui.BorderDashed)
	case BtnLink:
		button.PaddingX(0)
	}
	if opts.Icon != nil || label != "" {
		button.Children(func() {
			if opts.Icon != nil {
				ui.Icon(c, opts.Icon).FontSize(font + 1).TextColor(fg)
			}
			if label != "" {
				ui.Text(c, label).SingleLine()
			}
		})
	}
	return button
}

func pushButtonPalette(button ui.Element, tok *theme.Tokens, variant PushButtonVariant) (background, border, text ui.Color) {
	pressed, hovered := button.Pressed(), button.Hovered()
	switch variant {
	case BtnPrimary:
		background = tok.Primary
		if pressed {
			background = tok.PrimaryActive
		} else if hovered {
			background = tok.PrimaryHover
		}
		return background, background, tok.PrimaryForeground
	case BtnText:
		if pressed || hovered {
			background = tok.FillSecondary
		}
		return background, ui.Transparent, tok.Text
	case BtnLink:
		text = tok.Primary
		if pressed || hovered {
			text = tok.PrimaryHover
		}
		return ui.Transparent, ui.Transparent, text
	case BtnFilled:
		background = tok.FillTertiary
		if pressed {
			background = tok.Fill
		} else if hovered {
			background = tok.FillSecondary
		}
		return background, ui.Transparent, tok.Text
	default:
		background, border = tok.BgContainer, tok.Border
		if pressed || hovered {
			fill := tok.FillTertiary
			if pressed {
				fill = tok.FillSecondary
			}
			background = theme.Mix(background, ui.RGB(fill.R, fill.G, fill.B), float32(fill.A)/255)
			border = theme.Mix(border, tok.Text, 0.10)
		}
		return background, border, tok.Text
	}
}

// IconVariant selects the visual container for IconControl.
type IconVariant uint8

const (
	IconBorderless IconVariant = iota
	IconFilled
	IconOutlined
)

// IconControlOptions configures IconControl.
type IconControlOptions struct {
	Variant IconVariant
	Size    ControlSize
	Title   string
	Active  bool
	Danger  bool
}

// IconControl draws a square icon button with animated tooltip and semantic hover/active states.
func IconControl(c *ui.Context, icon *ui.SVG, opts IconControlOptions) ui.Element {
	return StyleIconControl(c, ui.ButtonBase(c), icon, opts)
}

// StyleIconControl applies icon-button styling to an existing trigger element.
func StyleIconControl(c *ui.Context, button ui.Element, icon *ui.SVG, opts IconControlOptions) ui.Element {
	tok := theme.TokensOf(c)
	box, radius, glyphSize := float32(34), float32(6), float32(18)
	switch opts.Size {
	case SizeSmall:
		box, radius, glyphSize = 26, 6, 14
	case SizeLarge:
		box, radius, glyphSize = 42, 8, 22
	}
	button.Size(box, box).Radius(radius).AlignItems(ui.Center).Justify(ui.Center).
		Cursor(ui.CursorPointer).Transition(controlTransition)
	if opts.Title != "" {
		button.Label(opts.Title)
		Tooltip(c, button, opts.Title, OverlayAbove)
	}

	surface := BtnText
	switch opts.Variant {
	case IconFilled:
		surface = BtnFilled
	case IconOutlined:
		surface = BtnDefault
	}
	bg, border, _ := pushButtonPalette(button, tok, surface)
	pressed, hovered := button.Pressed(), button.Hovered()
	if opts.Active {
		bg = tok.FillSecondary
		if (opts.Variant == IconFilled && pressed) || (opts.Variant == IconOutlined && (pressed || hovered)) {
			bg = tok.Fill
		}
	}
	glyph := tok.TextSecondary
	switch {
	case opts.Danger && pressed:
		glyph = tok.ErrorActive
	case opts.Danger && hovered:
		glyph = tok.Error
	case opts.Danger:
		glyph = tok.Error.Alpha(0.75)
	case opts.Active:
		glyph = tok.Primary
	case pressed || hovered:
		glyph = tok.Text
	}
	button.Background(bg).Border(1, border).TextColor(glyph).
		Children(func() { ui.Icon(c, icon).FontSize(glyphSize) })
	return button
}

// ToggleOptions configures ToggleControl.
type ToggleOptions struct {
	Size ControlSize
}

type switchMetrics struct {
	w, h, thumb, checkedX, pressedCheckedX, pressedWidth float32
}

// ToggleControl renders a spring-animated switch backed by ui.SwitchBase.
func ToggleControl(c *ui.Context, on *bool, p ToggleOptions) ui.Element {
	tk := theme.TokensOf(c)
	m := switchMetrics{36, 22, 18, 14, 10, 22}
	if p.Size == SizeSmall {
		m = switchMetrics{28, 16, 12, 12, 8, 16}
	}

	track := ui.SwitchBase(c, on).Size(m.w, m.h).Padding(2).Radius(100).
		Cursor(ui.CursorPointer).Transition(switchTransition)

	hovered, pressed := track.Hovered() && !track.IsDisabled(), track.Pressed()
	bg := tk.FillSecondary
	switch {
	case *on && hovered:
		bg = tk.PrimaryHover
	case *on:
		bg = tk.Primary
	case hovered:
		bg = tk.Fill
	}
	track.Background(bg)
	if *on {
		track.InsetShadow(0, 1.5, 3, 0, ui.RGBA(0, 0, 0, 0.18))
	} else {
		track.InsetShadow(0, 1.5, 2, 0, ui.RGBA(0, 0, 0, 0.08))
	}

	targetX, targetW := float32(0), m.thumb
	if pressed {
		targetW = m.pressedWidth
	}
	if *on {
		targetX = m.checkedX
		if pressed {
			targetX = m.pressedCheckedX
		}
	}

	track.Children(func() {
		thumb := ui.Box(c).Height(m.thumb).Radius(m.thumb/2).Background(tk.BgContainer).
			Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.05)).
			Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.08)).
			Shadow(0, 3, 8, 0, ui.RGBA(0, 0, 0, 0.14))
		thumb.Width(thumb.AnimateTo("w", targetW, switchThumbAnimation))
		thumb.Translate(thumb.AnimateTo("x", targetX, switchThumbAnimation), 0)
	})
	return track
}

// RangeSliderOptions configures RangeSlider.
type RangeSliderOptions struct {
	Min, Max float64
	Step     float64
	Disabled bool
}

// RangeSlider draws a custom-painted slider with animated focus/hover ring backed by ui.SliderBase.
func RangeSlider(c *ui.Context, value *float64, p RangeSliderOptions) ui.Element {
	const thumbW, thumbH = float32(10), float32(16)
	tk := theme.TokensOf(c)
	lo, hi := p.Min, p.Max
	if lo == 0 && hi == 0 {
		hi = 100
	}
	s := ui.SliderBase(c, value, lo, hi).Height(22).PaddingX(thumbW / 2).FillWidth().Cursor(ui.CursorPointer)
	if p.Step > 0 {
		s.Step(p.Step)
	}
	if p.Disabled {
		s.Disabled(true).Cursor(ui.CursorNotAllowed)
	}
	fill := tk.Primary
	if p.Disabled {
		fill = tk.TextQuaternary
	}
	ring := float32(0)
	if !p.Disabled && (s.Hovered() || s.Pressed()) {
		ring = 1
	}
	ring = s.AnimateTo("ring", ring, thumbRingAnim)
	frac := float32(0)
	if hi > lo {
		frac = float32(math.Min(math.Max((*value-lo)/(hi-lo), 0), 1))
	}
	track, ringColor, gap := tk.FillSecondary, tk.PrimaryBorder, tk.BgContainer
	s.Draw(func(pt *ui.Painter, r ui.Rect) {
		x0, w := r.X+thumbW/2, r.W-thumbW
		cy := r.Y + r.H/2
		x := x0 + w*frac
		pt.Fill(ui.Rect{X: x0, Y: cy - 2, W: w, H: 4}, track, 2)
		pt.Fill(ui.Rect{X: x0, Y: cy - 2, W: x - x0, H: 4}, fill, 2)
		thumb := ui.Rect{X: x - thumbW/2, Y: cy - thumbH/2, W: thumbW, H: thumbH}
		if ring > 0 {
			o := 2 * ring
			pt.Fill(ui.Rect{X: thumb.X - o, Y: thumb.Y - o, W: thumb.W + 2*o, H: thumb.H + 2*o}, ringColor, thumbW/2+o)
		} else {
			pt.Fill(ui.Rect{X: thumb.X - 1, Y: thumb.Y - 1, W: thumb.W + 2, H: thumb.H + 2}, gap, thumbW/2+1)
		}
		pt.Fill(thumb, fill, thumbW/2)
	})
	return s
}

type segmentIndicator struct{ selection *int }

// SegmentedControl draws a sliding-pill selector backed by ui.SegmentedBase.
func SegmentedControl(c *ui.Context, selected *int, labels []string, fillWidth bool) ui.Element {
	tok := theme.TokensOf(c)
	parts := ui.SegmentedBase(c, selected, len(labels))
	track := parts.Track.Padding(3).Gap(4).Radius(tok.BorderRadiusLG).
		Background(tok.BgLayout).Border(1, tok.BorderSecondary)
	if fillWidth {
		track.AlignSelf(ui.Stretch)
	}
	indicatorTransition := ui.ElementTransition{
		Duration: 240 * time.Millisecond, Ease: overlayEaseOut, Match: segmentIndicator{selected},
	}
	pressTransition := ui.Animation{Duration: 120 * time.Millisecond, Ease: overlayEaseOut}
	track.Children(func() {
		for index, title := range labels {
			item := parts.Segment(index).Height(26).PaddingX(10).Radius(tok.BorderRadius).
				AlignItems(ui.Center).Justify(ui.Center).
				FontSize(12).FontWeight(500).Cursor(ui.CursorPointer)
			if fillWidth {
				item.Grow(1).Basis(0)
			}
			active := index == *selected
			color := tok.TextSecondary
			if active || item.Hovered() {
				color = tok.Text
			}
			pose := ui.Pose{}
			if item.Pressed() {
				pose.Scale = 0.98
			}
			item.TextColor(color).AnimatePose(pose, pressTransition)
			item.Children(func() {
				if active {
					ind := ui.Box(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).
						Radius(tok.BorderRadius).Background(tok.BgElevated).ZIndex(-1).Transition(indicatorTransition)
					tooltipShadow(ind, tok)
				}
				ui.Text(c, title).SingleLine()
			})
		}
	})
	return track
}

// CheckboxShape selects square or circular checkbox corners.
type CheckboxShape int

const (
	CheckboxSquare CheckboxShape = iota
	CheckboxCircle
)

// CheckboxOptions configures Checkbox.
type CheckboxOptions struct {
	Indeterminate bool
	Shape         CheckboxShape
	Size          float32
}

// Checkbox draws an accessible square or round checkbox supporting indeterminate state.
func Checkbox(c *ui.Context, checked *bool, label string, p CheckboxOptions) ui.Element {
	tk := theme.TokensOf(c)
	size := p.Size
	if size <= 0 {
		size = 16
	}
	state := ui.CheckOff
	switch {
	case p.Indeterminate:
		state = ui.CheckMixed
	case checked != nil && *checked:
		state = ui.CheckOn
	}
	row := ui.CheckboxStateBase(c, &state).Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
	if row.Changed() && checked != nil {
		*checked = state == ui.CheckOn
	}
	filled := state != ui.CheckOff
	border, bg := tk.Border, tk.BgContainer
	switch {
	case filled && row.Hovered():
		bg, border = tk.PrimaryHover, tk.PrimaryHover
	case filled:
		bg, border = tk.Primary, tk.Primary
	case row.Hovered():
		border = tk.Primary
	}
	radius := float32(4)
	if p.Shape == CheckboxCircle {
		radius = size / 2
	}
	row.Children(func() {
		box := ui.Box(c).Size(size, size).Radius(radius).Background(bg).Border(1.2, border).
			AlignItems(ui.Center).Justify(ui.Center).Transition(checkboxTransition)
		if filled {
			icon := lucide.Check()
			if state == ui.CheckMixed {
				icon = lucide.Minus()
			}
			box.Children(func() {
				ui.Icon(c, icon).FontSize(size - 4).TextColor(tk.PrimaryForeground)
			})
		}
		if label != "" {
			ui.Text(c, label).FontSize(tk.FontSize).TextColor(tk.Text).SingleLine()
		}
	})
	return row
}

// FieldVariant selects outlined, filled, or borderless input styling.
type FieldVariant uint8

const (
	FieldOutlined FieldVariant = iota
	FieldFilled
	FieldBorderless
)

// InputOptions configures Input and PasswordInput.
type InputOptions struct {
	Size        ControlSize
	Variant     FieldVariant
	Placeholder string
}

// TextAreaOptions configures TextArea.
type TextAreaOptions struct {
	Variant          FieldVariant
	Placeholder      string
	MinRows, MaxRows int
}

// SearchOptions configures SearchBox.
type SearchOptions struct {
	Size        ControlSize
	Placeholder string
	ShortKey    string
	Loading     bool
	OnSearch    func(string)
}

func fieldRow(c *ui.Context, tok *theme.Tokens, size ControlSize) ui.Element {
	height, font, pad, radius := float32(32), float32(13), float32(10), tok.BorderRadius
	switch size {
	case SizeSmall:
		height, font, pad, radius = 26, 12, 8, tok.BorderRadiusSM
	case SizeLarge:
		height, font, radius = 40, 15, tok.BorderRadiusLG
	}
	return ui.Row(c).MinHeight(height).PaddingX(pad).Radius(radius).
		AlignItems(ui.Center).FontSize(font).TextColor(tok.Text).Cursor(ui.CursorText).
		Transition(fieldTransition)
}

func styleField(row ui.Element, tok *theme.Tokens, variant FieldVariant, focused bool) {
	hovered := !focused && !row.IsDisabled() && row.Hovered()
	var background, border ui.Color
	switch variant {
	case FieldFilled:
		background = tok.FillTertiary
		if hovered {
			background = tok.FillSecondary
		}
	case FieldBorderless:
	default:
		background, border = tok.BgContainer, tok.BorderSecondary
		if focused {
			border = tok.Primary
			row.Shadow(0, 0, 0, 2, tok.PrimaryBg)
		} else if hovered {
			border = tok.Border
		}
	}
	row.Background(background).Border(1, border)
}

// Input renders a themed single-line text input backed by ui.TextInputBase.
func Input(c *ui.Context, value *string, opts InputOptions) ui.Element {
	return textField(c, value, opts, false)
}

// PasswordInput renders a password input with an eye visibility toggle.
func PasswordInput(c *ui.Context, value *string, opts InputOptions) ui.Element {
	return textField(c, value, opts, true)
}

func textField(c *ui.Context, value *string, opts InputOptions, password bool) ui.Element {
	tok := theme.TokensOf(c)
	row := fieldRow(c, tok, opts.Size).Gap(8)
	var input ui.Element
	row.Children(func() {
		input = ui.TextInputBase(c, value).Grow(1).MinWidth(0).FocusRing(false).
			Placeholder(opts.Placeholder).PlaceholderColor(tok.TextPlaceholder)
		if password {
			shown := ui.Local(row, "su-pw-visible", func() bool { return false })
			lbl := labelsOf(c)
			tip, icon := lbl.ShowPassword, lucide.EyeOff()
			if *shown {
				tip, icon = lbl.HidePassword, lucide.Eye()
			} else {
				input.Password()
			}
			btn := ui.ButtonBase(c.Key("su-pw-toggle")).Label(tip).Size(20, 20).
				AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
				Cursor(ui.CursorPointer).TextColor(tok.TextTertiary)
			if btn.Hovered() {
				btn.TextColor(tok.Text)
			}
			if btn.Clicked() {
				*shown = !*shown
			}
			btn.Children(func() { ui.Icon(c, icon).FontSize(14) })
		}
	})
	styleField(row, tok, opts.Variant, input.Focused())
	return input
}

// TextArea renders a themed multi-line input backed by ui.TextAreaBase.
func TextArea(c *ui.Context, value *string, opts TextAreaOptions) ui.Element {
	tok := theme.TokensOf(c)
	row := ui.Column(c).PaddingX(10).PaddingY(8).Radius(tok.BorderRadius).
		FontSize(tok.FontSize).TextColor(tok.Text).Cursor(ui.CursorText).Transition(fieldTransition)
	lo, hi := opts.MinRows, opts.MaxRows
	if lo <= 0 {
		lo = 2
	}
	if hi <= 0 {
		hi = 6
	}
	var input ui.Element
	row.Children(func() {
		input = ui.TextAreaBase(c, value).Lines(lo, hi).FocusRing(false).
			Placeholder(opts.Placeholder).PlaceholderColor(tok.TextPlaceholder)
	})
	styleField(row, tok, opts.Variant, input.Focused())
	return input
}

// SearchBox renders a search field with spinner state, clear button, and optional shortcut cap.
func SearchBox(c *ui.Context, value *string, opts SearchOptions) ui.Element {
	tok := theme.TokensOf(c)
	lbl := labelsOf(c)
	placeholder := textOr(opts.Placeholder, lbl.Search)
	row := fieldRow(c, tok, opts.Size).Gap(6)
	var input ui.Element
	row.Children(func() {
		icon := lucide.Search()
		if opts.Loading {
			icon = lucide.LoaderCircle()
		}
		glyph := ui.Icon(c.Key(opts.Loading), icon).FontSize(14).TextColor(tok.TextPlaceholder).Shrink(0)
		if opts.Loading {
			glyph.Rotate(glyph.Loop("su-search-spin", time.Second, ui.Linear) * 360)
		}
		input = ui.TextInputBase(c, value).Grow(1).MinWidth(0).FocusRing(false).
			Placeholder(placeholder).PlaceholderColor(tok.TextPlaceholder)
		if input.Submitted() && opts.OnSearch != nil {
			opts.OnSearch(*value)
		}
		if *value != "" {
			clearBtn := ui.ButtonBase(c.Key("su-search-clear")).Label(lbl.Clear).Size(18, 18).
				Radius(9).AlignItems(ui.Center).Justify(ui.Center).Shrink(0).
				Cursor(ui.CursorPointer).TextColor(tok.TextTertiary)
			if clearBtn.Hovered() {
				clearBtn.TextColor(tok.Text)
			}
			if clearBtn.Clicked() {
				*value = ""
				input.Focus()
			}
			clearBtn.Children(func() { ui.Icon(c, lucide.X()).FontSize(12) })
		} else if opts.ShortKey != "" && !input.Focused() {
			Keycap(c, opts.ShortKey, SizeSmall)
		}
	})
	styleField(row, tok, FieldOutlined, input.Focused())
	return input
}

// Keycap displays a shortcut combination in a single compact badge.
func Keycap(c *ui.Context, shortcut string, size ControlSize) ui.Element {
	parts := splitHotkeyParts(shortcut)
	return hotkeyCap(c, size).Gap(3).Children(func() {
		for i, k := range parts {
			if i > 0 && runtime.GOOS != "darwin" {
				ui.Text(c, "+").FontSize(10).TextColor(theme.TokensOf(c).TextTertiary)
			}
			ui.Text(c, formatKeyToken(k, runtime.GOOS == "darwin")).SingleLine()
		}
	})
}

// Hotkey displays each key of a shortcut in its own cap.
func Hotkey(c *ui.Context, shortcut string, size ControlSize) ui.Element {
	return ui.Row(c).Gap(3).AlignItems(ui.Center).Shrink(0).Children(func() {
		for i, k := range splitHotkeyParts(shortcut) {
			hotkeyCap(c.Key(i), size).Children(func() {
				ui.Text(c, formatKeyToken(k, runtime.GOOS == "darwin")).SingleLine()
			})
		}
	})
}

func hotkeyCap(c *ui.Context, size ControlSize) ui.Element {
	tok := theme.TokensOf(c)
	h, pad, font := float32(22), float32(7), float32(11)
	if size == SizeSmall {
		h, pad, font = 18, 5, 10
	}
	return ui.Row(c).Height(h).MinWidth(h).PaddingX(pad).Radius(tok.BorderRadiusSM).
		FontSize(font).AlignItems(ui.Center).Justify(ui.Center).
		TextColor(tok.TextSecondary).Background(tok.FillTertiary).
		Border(1, tok.BorderSecondary).Shrink(0)
}

func splitHotkeyParts(s string) []string {
	raw := strings.Split(strings.ToLower(strings.TrimSpace(s)), "+")
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		if t := strings.TrimSpace(r); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func formatKeyToken(tok string, apple bool) string {
	switch tok {
	case "mod":
		if apple {
			return "⌘"
		}
		return "Ctrl"
	case "ctrl":
		if apple {
			return "⌃"
		}
		return "Ctrl"
	case "meta", "cmd", "super":
		if apple {
			return "⌘"
		}
		return "Win"
	case "alt", "option":
		if apple {
			return "⌥"
		}
		return "Alt"
	case "shift":
		if apple {
			return "⇧"
		}
		return "Shift"
	case "enter":
		return "↵"
	case "escape", "esc":
		return "Esc"
	case "space":
		return "Space"
	case "backspace":
		return "⌫"
	default:
		return strings.ToUpper(tok)
	}
}

// HotkeyInput records a live keyboard shortcut in mod+key format.
func HotkeyInput(c *ui.Context, value *string, defaultValue string) {
	tok := theme.TokensOf(c)
	lbl := labelsOf(c)
	ui.Column(c).Gap(6).FillWidth().Children(func() {
		row := fieldRow(c, tok, SizeMiddle).Gap(8)
		invalid := ui.Local(row, "su-hotkey-invalid", func() bool { return false })
		var focused bool
		row.Children(func() {
			input := ui.ButtonBase(c).Role(ui.RoleTextField).Grow(1).MinWidth(0).
				AlignSelf(ui.Stretch).AlignItems(ui.Center).Justify(ui.Start).
				Cursor(ui.CursorText).FocusRing(false)
			input.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind != ui.InputKeyDown || (ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0) {
					return false
				}
				keys, ok := encodeHotkey(ev.Mods, ev.Key, runtime.GOOS == "darwin")
				if ok {
					*invalid = ev.Mods&(ui.Ctrl|ui.Super|ui.Alt|ui.Shift) == 0
					if !*invalid && value != nil {
						*value = keys
					}
				}
				return true
			})
			focused = input.Focused()
			input.Children(func() {
				if value == nil || *value == "" {
					ui.Text(c, lbl.HotkeyPrompt).FontSize(12).TextColor(tok.TextDescription).SingleLine()
				} else {
					Hotkey(c, *value, SizeMiddle)
				}
			})
			if !focused && defaultValue != "" && value != nil && *value != "" && *value != defaultValue {
				if IconControl(c, lucide.Undo2(), IconControlOptions{
					Size: SizeSmall, Variant: IconFilled, Title: lbl.Reset,
				}).Clicked() {
					*value, *invalid = defaultValue, false
				}
			}
		})
		styleField(row, tok, FieldOutlined, focused)
		if *invalid {
			row.Border(1, tok.Error)
			ui.Text(c, lbl.HotkeyInvalid).FontSize(11).TextColor(tok.Error)
		}
	})
}

var hotkeyKeyNames = map[ui.Key]string{
	ui.KeyEnter: "enter", ui.KeyEscape: "escape", ui.KeyBackspace: "backspace",
	ui.KeyTab: "tab", ui.KeySpace: "space", ui.KeyDelete: "delete",
	ui.KeyHome: "home", ui.KeyEnd: "end", ui.KeyPageUp: "pageup", ui.KeyPageDown: "pagedown",
	ui.KeyLeft: "left", ui.KeyRight: "right", ui.KeyUp: "up", ui.KeyDown: "down",
	ui.KeyMinus: "minus", ui.KeyEqual: "equal", ui.KeyComma: "comma",
	ui.KeyPeriod: "period", ui.KeySlash: "slash", ui.KeySemicolon: "semicolon",
	ui.KeyF1: "f1", ui.KeyF2: "f2", ui.KeyF3: "f3", ui.KeyF4: "f4",
	ui.KeyF5: "f5", ui.KeyF6: "f6", ui.KeyF7: "f7", ui.KeyF8: "f8",
	ui.KeyF9: "f9", ui.KeyF10: "f10", ui.KeyF11: "f11", ui.KeyF12: "f12",
}

func encodeHotkey(mods ui.Modifiers, key ui.Key, apple bool) (string, bool) {
	var name string
	switch {
	case key >= ui.KeyA && key <= ui.KeyA+25:
		name = string(rune('a' + key - ui.KeyA))
	case key >= ui.Key0 && key <= ui.Key0+9:
		name = string(rune('0' + key - ui.Key0))
	default:
		name = hotkeyKeyNames[key]
	}
	if name == "" {
		return "", false
	}
	var parts []string
	cmd, other, otherName := ui.Ctrl, ui.Super, "meta"
	if apple {
		cmd, other, otherName = ui.Super, ui.Ctrl, "ctrl"
	}
	if mods&cmd != 0 {
		parts = append(parts, "mod")
	}
	if mods&other != 0 {
		parts = append(parts, otherName)
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "shift")
	}
	return strings.Join(append(parts, name), "+"), true
}

// TagVariant selects tag fill and border style.
type TagVariant uint8

const (
	TagFilled TagVariant = iota
	TagOutlined
	TagBorderless
	TagSolid
)

// TagColor names semantic tag palettes.
type TagColor string

const (
	TagNeutral TagColor = ""
	TagError   TagColor = "error"
	TagWarning TagColor = "warning"
	TagSuccess TagColor = "success"
	TagInfo    TagColor = "info"
	TagPrimary TagColor = "primary"
)

// TagOptions configures Tag.
type TagOptions struct {
	Variant TagVariant
	Size    ControlSize
	Color   TagColor
	Round   bool
}

// Tag renders a compact semantic label badge.
func Tag(c *ui.Context, text string, opts TagOptions) ui.Element {
	tok := theme.TokensOf(c)
	h, pad, radius, font := float32(22), float32(8), float32(4), float32(11)
	switch opts.Size {
	case SizeSmall:
		h, pad, font = 18, 6, 10
	case SizeLarge:
		h, pad, radius, font = 26, 10, 6, 12
	}
	if opts.Round {
		radius = 999
	}

	base, fg, fill := tok.Border, tok.TextSecondary, tok.FillTertiary
	switch opts.Color {
	case TagError:
		base, fg, fill = tok.Error, tok.ErrorText, tok.ErrorBg
	case TagWarning:
		base, fg, fill = tok.Warning, tok.WarningText, tok.WarningBg
	case TagSuccess:
		base, fg, fill = tok.Success, tok.SuccessText, tok.SuccessBg
	case TagInfo:
		base, fg, fill = tok.Info, tok.InfoText, tok.InfoBg
	case TagPrimary:
		base, fg, fill = tok.Primary, tok.PrimaryText, tok.PrimaryBg
	}

	el := ui.Row(c).Height(h).PaddingX(pad).Radius(radius).
		AlignItems(ui.Center).Justify(ui.Center).Shrink(0)
	switch opts.Variant {
	case TagOutlined:
		el.Background(ui.Transparent).Border(1, base.Alpha(0.55)).TextColor(fg)
	case TagBorderless:
		el.Background(ui.Transparent).TextColor(fg)
	case TagSolid:
		solidText := tok.PrimaryForeground
		if opts.Color == TagNeutral {
			base, solidText = tok.BgSolid, tok.TextLightSolid
		}
		el.Background(base).TextColor(solidText)
	default:
		el.Background(fill).TextColor(fg)
	}
	el.Children(func() {
		ui.Text(c, text).FontSize(font).FontWeight(500).SingleLine()
	})
	return el
}

// AlertType selects the semantic icon and palette for Alert.
type AlertType int

const (
	AlertInfo AlertType = iota
	AlertSuccess
	AlertWarning
	AlertError
	AlertSecondary
)

// AlertVariant selects the container surface of Alert.
type AlertVariant int

const (
	AlertSoft AlertVariant = iota
	AlertOutlined
	AlertPlain
)

// AlertOptions configures Alert.
type AlertOptions struct {
	Type        AlertType
	Variant     AlertVariant
	Description string
	NoIcon      bool
	Closed      *bool
}

// Alert renders a dismissible semantic notice banner.
func Alert(c *ui.Context, title string, p AlertOptions) ui.Element {
	if p.Closed != nil && *p.Closed {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)
	lbl := labelsOf(c)

	fg, bg, border, icon := tok.Info, tok.InfoBg, tok.InfoBorder, lucide.Info()
	switch p.Type {
	case AlertSuccess:
		fg, bg, border, icon = tok.Success, tok.SuccessBg, tok.SuccessBorder, lucide.CircleCheck()
	case AlertWarning:
		fg, bg, border, icon = tok.Warning, tok.WarningBg, tok.WarningBorder, lucide.AlertTriangle()
	case AlertError:
		fg, bg, border, icon = tok.Error, tok.ErrorBg, tok.ErrorBorder, lucide.CircleX()
	case AlertSecondary:
		fg, bg, border, icon = tok.TextSecondary, tok.FillTertiary, tok.BorderSecondary, lucide.Info()
	}

	root := ui.Row(c).FillWidth().Padding(10, 12).Radius(tok.BorderRadius).Gap(8).AlignItems(ui.Start)
	switch p.Variant {
	case AlertOutlined:
		root.Background(tok.BgContainer).Border(1, border)
	case AlertPlain:
		root.Background(ui.Transparent)
	default:
		root.Background(bg).Border(1, border.Alpha(0.5))
	}

	root.Children(func() {
		if !p.NoIcon {
			ui.Icon(c, icon).FontSize(16).TextColor(fg).Shrink(0).Margin(1, 0, 0, 0)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			if title != "" {
				ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(tok.Text)
			}
			if p.Description != "" {
				ui.Text(c, p.Description).FontSize(12).TextColor(tok.TextSecondary)
			}
		})
		if p.Closed != nil {
			btn := ui.ButtonBase(c.Key("su-alert-close")).Label(lbl.Close).Size(22, 22).
				Radius(tok.BorderRadiusSM).AlignItems(ui.Center).Justify(ui.Center).
				Cursor(ui.CursorPointer).TextColor(tok.TextTertiary)
			if btn.Hovered() {
				btn.Background(tok.FillSecondary).TextColor(tok.Text)
			}
			if btn.Clicked() {
				*p.Closed = true
			}
			btn.Children(func() { ui.Icon(c, lucide.X()).FontSize(13) })
		}
	})
	return root
}

// ActiveProgress draws an animated progress bar with subtle shine sweep.
func ActiveProgress(c *ui.Context, percent float32, showPercent bool) ui.Element {
	tok := theme.TokensOf(c)
	percent = min(max(percent, 0), 100)
	root := ui.Column(c).Gap(6).FillWidth().Role(ui.RoleProgress).Range(0, 100, float64(percent))
	shown := root.AnimateTo("progress", percent, ui.Animation{
		Duration: 280 * time.Millisecond, Ease: ui.CubicBezier(0.25, 0.1, 0.25, 1),
	})
	root.Children(func() {
		if showPercent {
			ui.Row(c).Gap(12).Justify(ui.SpaceBetween).FontSize(11).TextColor(tok.TextSecondary).
				Children(func() {
					ui.Text(c, "进度")
					ui.Text(c, strconv.Itoa(int(math.Round(float64(percent))))+"%").
						Font("monospace").TextColor(tok.Text).SingleLine()
				})
		}
		track := ui.Box(c).FillWidth().Height(4).Radius(2).Clip().Background(tok.FillTertiary)
		track.Children(func() {
			fill := ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).WidthPercent(shown).Radius(2).
				Background(tok.Primary).Clip()
			if percent > 0 && percent < 100 {
				phase := fill.Loop("su-prog-shine", 1200*time.Millisecond, ui.Linear)
				x := -80 + (track.Bounds().W+80)*phase
				fill.Children(func() {
					ui.Box(c).Absolute().Top(0).Bottom(0).Width(80).Left(x).LinearGradient(ui.LinearGradient{
						Angle: 90,
						Stops: []ui.GradientStop{
							{Color: ui.Transparent, At: 0},
							{Color: ui.RGBA(255, 255, 255, 0.35), At: 0.5},
							{Color: ui.Transparent, At: 1},
						},
					})
				})
			}
		})
	})
	return root
}
