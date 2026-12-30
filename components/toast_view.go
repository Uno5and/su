package components

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/icons/lucide"
	"github.com/Uno5and/su/theme"
)

// ToastViewport renders active notifications from bus anchored in the bottom-right corner.
func ToastViewport(c *ui.Context, bus *headless.ToastBus) {
	if bus == nil {
		return
	}
	items := bus.Snapshot(time.Now())
	if len(items) == 0 {
		return
	}
	tok := theme.TokensOf(c)

	ui.Overlay(c, func() {
		ui.Box(c).Fill().IgnoreInput(true).Children(func() {
			ui.Column(c).
				Absolute().
				Right(16).
				Bottom(16).
				Width(320).
				MaxWidthPercent(90).
				Gap(8).
				Children(func() {
					for _, item := range items {
						it := item
						card := ui.Column(c.Key("su-toast-"+it.ID)).
							WidthPercent(100).
							Padding(11, 12).
							Radius(tok.BorderRadiusLG).
							Background(tok.BgElevated).
							Border(1, tok.Border).
							Gap(6).
							Transition(ui.ElementTransition{
								Duration: 180 * time.Millisecond,
								Ease:     overlayEaseOut,
								Enter:    &ui.Motion{Y: 10, Scale: 0.96},
								Exit:     &ui.Motion{Y: 6, Scale: 0.97},
							})
						PopupShadow(card, tok)
						bus.SetPaused(it.ID, card.Hovered())

						accent, icon := tok.Info, lucide.Info()
						switch it.Tone {
						case headless.ToastSuccess:
							accent, icon = tok.Success, lucide.CircleCheck()
						case headless.ToastWarning:
							accent, icon = tok.Warning, lucide.AlertTriangle()
						case headless.ToastError:
							accent, icon = tok.Error, lucide.CircleX()
						case headless.ToastProgress:
							accent, icon = tok.Primary, lucide.LoaderCircle()
						}

						card.Children(func() {
							ui.Row(c).WidthPercent(100).AlignItems(ui.Start).Gap(8).Children(func() {
								glyph := ui.Icon(c, icon).FontSize(16).TextColor(accent).Shrink(0).Margin(1, 0, 0, 0)
								if it.Tone == headless.ToastProgress {
									glyph.Rotate(glyph.Loop("su-toast-spin", time.Second, ui.Linear) * 360)
								}
								ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
									ui.Text(c, it.Title).FontSize(12.5).FontWeight(600).TextColor(tok.Text)
									if it.Description != "" {
										ui.Text(c, it.Description).FontSize(11.5).TextColor(tok.TextSecondary)
									}
								})
								closeBtn := ui.ButtonBase(c.Key("su-toast-x-"+it.ID)).
									Label(labelsOf(c).Close).
									Size(20, 20).Radius(5).
									AlignItems(ui.Center).Justify(ui.Center).
									Cursor(ui.CursorPointer).TextColor(tok.TextTertiary)
								if closeBtn.Hovered() {
									closeBtn.Background(tok.FillSecondary).TextColor(tok.Text)
								}
								if closeBtn.Clicked() {
									bus.Dismiss(it.ID)
								}
								closeBtn.Children(func() { ui.Icon(c, lucide.X()).FontSize(12) })
							})

							if it.Tone == headless.ToastProgress {
								ActiveProgress(c, it.Progress, false)
							}

							if it.ActionLabel != "" && it.OnAction != nil {
								ui.Row(c).WidthPercent(100).Justify(ui.End).Children(func() {
									if PushButton(c.Key("su-toast-act-"+it.ID), it.ActionLabel, PushButtonOptions{
										Variant: BtnFilled, Size: SizeSmall,
									}).Clicked() {
										it.OnAction()
										bus.Dismiss(it.ID)
									}
								})
							}
						})
					}
				})
		})
	})
}
