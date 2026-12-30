package headless

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo/ui"
)

// FocusCue requests keyboard focus for an element on the next built frame
// (for example, restoring focus to a trigger button after a modal closes).
type FocusCue struct {
	pending bool
}

// Request schedules focus transfer on the next frame where Apply is called.
func (f *FocusCue) Request() { f.pending = true }

// Pending reports whether a focus transfer is waiting.
func (f *FocusCue) Pending() bool { return f.pending }

// Apply focuses el once when a transfer is pending and clears the flag.
func (f *FocusCue) Apply(el ui.Element) bool {
	if !f.pending {
		return false
	}
	f.pending = false
	el.Focus()
	return true
}

// ListNav manages keyboard active-item navigation for menus, palettes, and lists.
type ListNav struct {
	Index int
}

// Clamp restricts Index to [0, count-1] (or 0 when count <= 0).
func (n *ListNav) Clamp(count int) {
	if count <= 0 {
		n.Index = 0
		return
	}
	if n.Index < 0 {
		n.Index = 0
	}
	if n.Index >= count {
		n.Index = count - 1
	}
}

// Move advances Index by delta wrapping cleanly around count.
func (n *ListNav) Move(delta, count int) {
	if count <= 0 {
		n.Index = 0
		return
	}
	n.Index = ((n.Index+delta)%count + count) % count
}

// Home jumps to the first item.
func (n *ListNav) Home() { n.Index = 0 }

// End jumps to the last item.
func (n *ListNav) End(count int) {
	if count <= 0 {
		n.Index = 0
		return
	}
	n.Index = count - 1
}

// HandleKeys consumes Up/Down/Home/End/Enter shortcuts on el (or c when el is zero).
// It returns whether Enter confirmed the current item and whether selection moved.
func (n *ListNav) HandleKeys(c *ui.Context, el ui.Element, count int) (confirmed, moved bool) {
	prev := n.Index
	hasEl := el != (ui.Element{})
	match := func(mods ui.Modifiers, key ui.Key) bool {
		if hasEl {
			return el.Shortcut(mods, key)
		}
		return c.Shortcut(mods, key)
	}

	switch {
	case match(0, ui.KeyDown):
		n.Move(1, count)
	case match(0, ui.KeyUp):
		n.Move(-1, count)
	case match(0, ui.KeyHome):
		n.Home()
	case match(0, ui.KeyEnd):
		n.End(count)
	case match(0, ui.KeyEnter):
		if count > 0 {
			n.Clamp(count)
			return true, false
		}
	}
	n.Clamp(count)
	return false, n.Index != prev
}

// ShortcutEntry documents a registered keyboard shortcut for palettes and help modals.
type ShortcutEntry struct {
	Keys  string
	Label string
	Group string
}

// ShortcutRegistry stores discoverable shortcut metadata across components.
type ShortcutRegistry struct {
	entries []ShortcutEntry
}

// Add registers a shortcut entry.
func (r *ShortcutRegistry) Add(keys, label, group string) {
	r.entries = append(r.entries, ShortcutEntry{Keys: keys, Label: label, Group: group})
}

// Entries returns a copy of registered shortcuts.
func (r *ShortcutRegistry) Entries() []ShortcutEntry {
	out := make([]ShortcutEntry, len(r.entries))
	copy(out, r.entries)
	return out
}

// FormatForPlatform adapts "Mod+K" style shortcut labels to macOS ("Cmd+K") or Ctrl.
func FormatForPlatform(keys string) string {
	return FormatForOS(keys, runtime.GOOS)
}

// FormatForOS replaces the generic "Mod" token with "Cmd" on darwin and "Ctrl" elsewhere.
func FormatForOS(keys, goos string) string {
	if goos == "darwin" {
		return strings.ReplaceAll(keys, "Mod", "Cmd")
	}
	return strings.ReplaceAll(keys, "Mod", "Ctrl")
}
