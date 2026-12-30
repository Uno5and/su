// Adapted from Neinote_X kit/menu.go (MIT).
package components

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/theme"
)

// MenuOptions configures DropdownMenu and ContextMenu.
type MenuOptions struct {
	Items     []MenuItem
	OverlayID string
}

// MenuItem describes one entry inside RenderMenu.
type MenuItem struct {
	Key, Label, Extra, Hotkey string
	Icon                      *ui.SVG
	Danger, Disabled, Divider bool
}

// DropdownMenu binds a trigger builder to an animated dropdown menu.
func DropdownMenu(c *ui.Context, open *bool, options MenuOptions, trigger func(ui.Element)) string {
	if open != nil && *open && options.OverlayID != "" {
		if stack := headless.OverlayStackOf(c); stack != nil {
			stack.Register(headless.OverlayLayer{
				ID:        options.OverlayID,
				Priority:  headless.PriorityPopover,
				Popover:   true,
				OnDismiss: func() { *open = false },
			})
		}
	}
	menu := ui.MenuBase(c, open)
	trigger(menu.Trigger)
	return RenderMenu(c, menu, false, options.Items...)
}

// ContextMenu attaches a secondary-click menu to target.
func ContextMenu(c *ui.Context, target ui.Element, options MenuOptions) string {
	open := ui.Local(target, "su-context-menu", func() bool { return false })
	if *open && options.OverlayID != "" {
		if stack := headless.OverlayStackOf(c); stack != nil {
			stack.Register(headless.OverlayLayer{
				ID:        options.OverlayID,
				Priority:  headless.PriorityPopover,
				Popover:   true,
				OnDismiss: func() { *open = false },
			})
		}
	}
	return RenderMenu(c, ui.ContextMenuBase(c, target, open), true, options.Items...)
}

// Popover toggles an anchored floating panel when anchor is clicked.
func Popover(c *ui.Context, anchor ui.Element, open *bool, side OverlaySide, content func()) {
	PopoverWithID(c, anchor, open, side, "", content)
}

// PopoverWithID behaves like Popover and registers with headless.OverlayStackOf(c) when overlayID is non-empty.
func PopoverWithID(c *ui.Context, anchor ui.Element, open *bool, side OverlaySide, overlayID string, content func()) {
	if anchor.Clicked() && open != nil {
		*open = !*open
	}
	if open != nil && *open && overlayID != "" {
		if stack := headless.OverlayStackOf(c); stack != nil {
			stack.Register(headless.OverlayLayer{
				ID:        overlayID,
				Priority:  headless.PriorityPopover,
				Popover:   true,
				OnDismiss: func() { *open = false },
			})
		}
	}
	tok := theme.TokensOf(c)
	ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		AttachOverlay(panel, anchor, side)
		panel.Padding(12).MinWidth(140).TextColor(tok.Text).FontSize(tok.FontSize)
		StylePopup(panel, tok, side)
		panel.Children(content)
	})
}

// RenderMenu renders styled menu items with icons, Extra captions, Keycap hotkeys, and danger states.
func RenderMenu(c *ui.Context, menu ui.MenuParts, contextMenu bool, items ...MenuItem) string {
	tok := theme.TokensOf(c)
	minW := float32(120)
	for _, it := range items {
		if it.Extra != "" || it.Hotkey != "" {
			minW = 180
			break
		}
	}
	var chosen string
	menu.Popup(func(panel ui.Element) {
		panel.Padding(4).MinWidth(minW).AttachedOrigin()
		if !contextMenu {
			panel.Margin(4, 0, 0, 0)
		}
		StylePopup(panel, tok, OverlayBelow)
		panel.Children(func() {
			for i, item := range items {
				if item.Divider {
					ui.Box(c.Key(i)).Height(1).Margin(3, 0).AlignSelf(ui.Stretch).Background(tok.BorderSecondary)
					continue
				}
				row := menu.Item().Disabled(item.Disabled).PaddingY(5).PaddingX(8).MinHeight(28).
					Radius(tok.BorderRadiusSM).AlignSelf(ui.Stretch).FontSize(12).
					Transition(ui.ElementTransition{Duration: 140 * time.Millisecond, Ease: overlayEaseOut, Colors: true})
				textColor, iconColor := tok.Text, tok.TextSecondary
				if item.Danger {
					textColor, iconColor = tok.Error, tok.Error
				}
				switch {
				case item.Disabled:
					textColor, iconColor = tok.TextDisabled, tok.TextDisabled
					row.Opacity(0.5)
				case row.Pressed():
					row.Background(tok.FillSecondary)
				case row.Highlighted() && item.Danger:
					row.Background(tok.ErrorBg)
				case row.Highlighted():
					row.Background(tok.FillTertiary)
				}
				row.TextColor(textColor).Children(func() {
					ui.Row(c).Grow(1).AlignItems(ui.Center).Children(func() {
						if item.Icon != nil {
							ui.Icon(c, item.Icon).FontSize(13).TextColor(iconColor).Margin(0, 8, 0, 0)
						}
						ui.Text(c, item.Label).Grow(1).SingleLine()
						if item.Extra != "" {
							ui.Text(c, item.Extra).Font("monospace").FontSize(10.5).TextColor(tok.TextTertiary).
								Padding(0, 0, 0, 10).SingleLine()
						}
						if item.Hotkey != "" {
							Keycap(c, item.Hotkey, SizeSmall).Margin(-1, -4, -1, 10)
						}
					})
				})
				if row.Clicked() && !item.Disabled {
					chosen = item.Key
				}
			}
		})
	})
	return chosen
}
