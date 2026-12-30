// Enter/exit animation keep-alive primitives generalized from Neinote_X kit/modal.go (MIT).
package headless

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// DefaultEase is the smooth deceleration curve shared across overlays and controls.
var DefaultEase = ui.CubicBezier(0.215, 0.61, 0.355, 1)

// ModalEase is the crisp sheet/modal curve shared across dialogs.
var ModalEase = ui.CubicBezier(0.32, 0.72, 0, 1)

// PresentMotion defines enter, exit, and backdrop fade animations.
type PresentMotion struct {
	In   ui.Animation
	Out  ui.Animation
	Fade ui.Animation
}

// DefaultDialogMotion returns standard enter/exit timing for modal dialogs.
func DefaultDialogMotion() PresentMotion {
	return PresentMotion{
		In:   ui.Animation{Duration: 220 * time.Millisecond, Ease: ModalEase},
		Out:  ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 1, 1)},
		Fade: ui.Animation{Duration: 180 * time.Millisecond, Ease: ModalEase},
	}
}

// DefaultPanelMotion returns standard enter/exit timing for inline panels, banners, and drawers.
func DefaultPanelMotion() PresentMotion {
	return PresentMotion{
		In:   ui.Animation{Duration: 200 * time.Millisecond, Ease: DefaultEase},
		Out:  ui.Animation{Duration: 130 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 1, 1)},
		Fade: ui.Animation{Duration: 160 * time.Millisecond, Ease: DefaultEase},
	}
}

type presentState struct {
	shown   bool
	closing bool
	entered bool
}

// PresentDialog keeps a ui.DialogBase mounted while its exit animation plays so
// immediate-mode dialogs animate out smoothly instead of vanishing on click.
// Callers inspect shown and dim (both in [0, 1]) to drive scale/opacity/color.
func PresentDialog(
	c *ui.Context,
	open *bool,
	m PresentMotion,
	build func(backdrop, panel ui.Element, shown, dim float32, closing bool),
) {
	if open == nil {
		return
	}
	st := ui.Local(ui.Box(c).Absolute().Size(0, 0), "su-present-dialog", func() presentState { return presentState{} })
	if *open {
		st.shown, st.closing = true, false
	} else if st.shown {
		st.closing = true
	}
	if !st.shown {
		return
	}

	gone := false
	ui.DialogBase(c, &st.shown, func(backdrop, panel ui.Element) {
		if !st.entered {
			st.entered = true
			panel.Jump("shown", 0)
			backdrop.Jump("dim", 0)
		}
		target, anim := float32(1), m.In
		if st.closing {
			target, anim = 0, m.Out
			backdrop.IgnoreInput(true)
		}
		shown := panel.AnimateTo("shown", target, anim)
		dim := backdrop.AnimateTo("dim", target, m.Fade)
		gone = st.closing && shown <= 0.001 && dim <= 0.001
		build(backdrop, panel, shown, dim, st.closing)
	})

	switch {
	case !st.shown:
		// DialogBase itself dismissed (e.g. Escape or backdrop click): keep alive to animate out.
		*open, st.shown, st.closing = false, true, true
		c.Invalidate()
	case gone:
		*st = presentState{}
		c.Invalidate()
	}
}

// PresentPanel keeps an inline subtree mounted while closing until its progress
// reaches zero. Use key to keep animation state stable across sibling changes.
func PresentPanel(
	c *ui.Context,
	key string,
	open bool,
	m PresentMotion,
	build func(shown float32, closing bool),
) {
	anchor := ui.Box(c.Key("su-present-"+key)).Absolute().Size(0, 0)
	st := ui.Local(anchor, "state", func() presentState { return presentState{} })
	if open {
		st.shown, st.closing = true, false
	} else if st.shown {
		st.closing = true
	}
	if !st.shown {
		return
	}

	if !st.entered {
		st.entered = true
		anchor.Jump("shown", 0)
	}
	target, anim := float32(1), m.In
	if st.closing {
		target, anim = 0, m.Out
	}
	shown := anchor.AnimateTo("shown", target, anim)
	if st.closing && shown <= 0.001 {
		*st = presentState{}
		c.Invalidate()
		return
	}
	build(shown, st.closing)
}
