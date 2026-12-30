// Adapted from Neinote_X kit/modal.go (MIT / LobeHub). See LICENSE.lobe-mygo.
package components

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/icons/lucide"
	"github.com/Uno5and/su/theme"
)

func modalShadow(panel ui.Element, tok *theme.Tokens) {
	for _, layer := range [...]struct{ offset, blur, light, dark float32 }{
		{40, 80, 0.06, 0.09}, {20, 40, 0.05, 0.08}, {10, 20, 0.04, 0.06},
		{5, 10, 0.03, 0.05}, {2, 4, 0.02, 0.03},
	} {
		alpha := layer.light
		if tok.Dark {
			alpha = layer.dark
		}
		panel.Shadow(0, layer.offset, layer.blur, 0, ui.RGBA(0, 0, 0, alpha))
	}
	panel.Shadow(0, 0, 0, 1, popupRing(tok))
}

// ModalOptions configures Modal.
type ModalOptions struct {
	Title      string
	Width      float32 // 520 DIPs when zero
	OkText     string
	CancelText string
	NoFooter   bool
	// Flush removes default title bar, scroll wrapper, and inner padding for
	// full-bleed two-pane settings dialogs.
	Flush bool
	// OverlayID registers the modal with headless.OverlayStackOf(c) when set.
	OverlayID string
	// Priority overrides headless.PriorityModal when > 0.
	Priority int
}

var dialogCloseTransition = ui.ElementTransition{Duration: 160 * time.Millisecond, Ease: headless.ModalEase, Colors: true}

// Modal renders an animated dialog over the window while *open is true, using
// headless.PresentDialog to keep exit animations smooth. Returns true in the
// frame OK is clicked (leaving *open to the caller).
func Modal(c *ui.Context, open *bool, p ModalOptions, content func()) bool {
	if open != nil && *open {
		if stack := headless.OverlayStackOf(c); stack != nil && p.OverlayID != "" {
			prio := p.Priority
			if prio <= 0 {
				prio = headless.PriorityModal
			}
			stack.Register(headless.OverlayLayer{
				ID:        p.OverlayID,
				Priority:  prio,
				Modal:     true,
				OnDismiss: func() { *open = false },
			})
		}
	}

	tk := theme.TokensOf(c)
	lbl := labelsOf(c)
	ok := false
	motion := headless.DefaultDialogMotion()
	headless.PresentDialog(c, open, motion, func(backdrop, panel ui.Element, shown, dim float32, closing bool) {
		scrimColor := tk.BgMask
		if scrimColor.A == 0 {
			scrimColor = ui.RGBA(0, 0, 0, 0.35)
		}
		backdrop.Padding(32, 16).Background(scrimColor.Alpha(float32(scrimColor.A) / 255.0 * dim))
		width := p.Width
		if width == 0 {
			width = 520
		}
		from := float32(0.97)
		if closing {
			from = 0.98
		}
		scale := from + (1-from)*shown
		panel.Width(width).MaxWidthPercent(100).MaxHeightPercent(100).Radius(12).Clip().
			Background(tk.BgElevated).TextColor(tk.Text).FontSize(tk.FontSize).
			Scale(scale, scale).Opacity(shown)
		modalShadow(panel, tk)
		panel.Children(func() {
			if p.Flush {
				if content != nil {
					content()
				}
			} else {
				if p.Title != "" {
					ui.Row(c).MinHeight(48).Padding(8, 56, 8, 16).AlignItems(ui.Center).Children(func() {
						ui.Text(c, p.Title).FontSize(14).FontWeight(600).TextColor(tk.TextHeading)
					})
				}
				ui.Scroll(c).Shrink(1).Children(func() {
					col := ui.Column(c).Padding(0, 16, 16, 16)
					if p.Title == "" {
						col.Padding(16)
					}
					col.Children(func() {
						if content != nil {
							content()
						}
					})
				})
				if !p.NoFooter {
					ui.Row(c).Gap(8).Padding(12, 16).Justify(ui.End).Children(func() {
						if PushButton(c, textOr(p.CancelText, lbl.Cancel), PushButtonOptions{}).Clicked() {
							*open = false
						}
						if PushButton(c, textOr(p.OkText, lbl.OK), PushButtonOptions{Variant: BtnPrimary}).Clicked() {
							ok = true
						}
					})
				}
			}
			closeTop := float32(8)
			closeRight := float32(12)
			if p.Flush {
				closeTop, closeRight = 14, 16
			}
			if dialogClose(c, tk, lbl.Close, 18).Absolute().Top(closeTop).Right(closeRight).Radius(12).Clicked() {
				*open = false
			}
		})
	})
	return ok
}

func dialogClose(c *ui.Context, tk *theme.Tokens, label string, glyph float32) ui.Element {
	b := ui.ButtonBase(c).Label(label).Size(32, 32).Radius(8).
		AlignItems(ui.Center).Justify(ui.Center).
		Cursor(ui.CursorPointer).Transition(dialogCloseTransition)
	if b.Hovered() {
		b.Background(tk.FillSecondary).TextColor(tk.Text)
	} else {
		b.TextColor(tk.TextTertiary)
	}
	b.Children(func() { ui.Icon(c, lucide.X()).FontSize(glyph) })
	return b
}
