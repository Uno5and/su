package headless

import (
	"sort"
	"sync"

	"github.com/egoist/mygo/ui"
)

// Priority constants for common overlay layers. Higher values dismiss first.
const (
	PriorityInline  = 10
	PriorityDrawer  = 20
	PriorityPopover = 30
	PriorityModal   = 40
	PriorityPalette = 50
)

// OverlayLayer describes a currently open dismissible layer registered with OverlayStack.
type OverlayLayer struct {
	ID        string
	Priority  int
	Modal     bool
	Popover   bool
	OnDismiss func()
	order     int
}

// OverlayStack coordinates layered overlays, Escape routing, and nested popover guards
// so applications replace ad-hoc giant switch statements with declarative registration.
type OverlayStack struct {
	mu      sync.RWMutex
	current []OverlayLayer
	prev    []OverlayLayer
	seq     int
	changed func(hasOverlay bool)
}

// NewOverlayStack creates an empty OverlayStack coordinator.
func NewOverlayStack() *OverlayStack {
	return &OverlayStack{}
}

// SetOnStateChange registers a callback fired when active overlay presence changes
// (for example, to pause edge auto-hide while a popover or modal is open).
func (s *OverlayStack) SetOnStateChange(fn func(hasOverlay bool)) {
	s.mu.Lock()
	s.changed = fn
	s.mu.Unlock()
}

// BeginFrame rotates the previous frame's active layers as the Escape fallback
// and clears the current frame's registration buffer.
func (s *OverlayStack) BeginFrame() {
	s.mu.Lock()
	had := len(s.current) > 0 || len(s.prev) > 0
	s.prev = append(s.prev[:0], s.current...)
	s.current = s.current[:0]
	s.seq = 0
	has := len(s.prev) > 0
	cb := s.changed
	s.mu.Unlock()
	if cb != nil && had != has {
		cb(has)
	}
}

// CommitFrame finalizes the current frame's registered overlays and notifies state listeners.
func (s *OverlayStack) CommitFrame() {
	s.mu.Lock()
	had := len(s.prev) > 0
	s.prev = append(s.prev[:0], s.current...)
	has := len(s.current) > 0
	cb := s.changed
	s.mu.Unlock()
	if cb != nil && had != has {
		cb(has)
	}
}

// Register declares layer as open for the current frame. Duplicate IDs update in place.
func (s *OverlayStack) Register(layer OverlayLayer) {
	if s == nil || layer.ID == "" {
		return
	}
	s.mu.Lock()
	s.seq++
	layer.order = s.seq
	replaced := false
	for i := range s.current {
		if s.current[i].ID == layer.ID {
			s.current[i] = layer
			replaced = true
			break
		}
	}
	if !replaced {
		s.current = append(s.current, layer)
	}
	s.mu.Unlock()
}

func (s *OverlayStack) activeSortedLocked() []OverlayLayer {
	src := s.current
	if len(src) == 0 {
		src = s.prev
	}
	if len(src) == 0 {
		return nil
	}
	out := make([]OverlayLayer, len(src))
	copy(out, src)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		return out[i].order > out[j].order
	})
	return out
}

// ActiveIDs returns currently active layer IDs ordered from topmost to bottommost.
func (s *OverlayStack) ActiveIDs() []string {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	sorted := s.activeSortedLocked()
	s.mu.RUnlock()
	if len(sorted) == 0 {
		return nil
	}
	ids := make([]string, len(sorted))
	for i, l := range sorted {
		ids[i] = l.ID
	}
	return ids
}

// ActiveCount reports how many layers are currently registered.
func (s *OverlayStack) ActiveCount() int {
	if s == nil {
		return 0
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.current) > 0 {
		return len(s.current)
	}
	return len(s.prev)
}

// HasActiveOverlay reports whether at least one overlay layer is open.
func (s *OverlayStack) HasActiveOverlay() bool {
	return s.ActiveCount() > 0
}

// HasModal reports whether any modal layer is currently open.
func (s *OverlayStack) HasModal() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, l := range s.activeSortedLocked() {
		if l.Modal {
			return true
		}
	}
	return false
}

// CanOpenNestedPopover codifies the anti-nested-popover rule: returns false
// while a popover or modal layer is already active so callers use inline expansion.
func (s *OverlayStack) CanOpenNestedPopover() bool {
	if s == nil {
		return true
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, l := range s.activeSortedLocked() {
		if l.Popover || l.Modal {
			return false
		}
	}
	return true
}

// DismissTop removes and invokes OnDismiss for the topmost registered layer.
func (s *OverlayStack) DismissTop() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	sorted := s.activeSortedLocked()
	if len(sorted) == 0 {
		s.mu.Unlock()
		return false
	}
	top := sorted[0]
	s.current = removeLayerByID(s.current, top.ID)
	s.prev = removeLayerByID(s.prev, top.ID)
	has := len(s.current) > 0 || len(s.prev) > 0
	cb := s.changed
	s.mu.Unlock()

	if top.OnDismiss != nil {
		top.OnDismiss()
	}
	if cb != nil && !has {
		cb(false)
	}
	return true
}

func removeLayerByID(layers []OverlayLayer, id string) []OverlayLayer {
	out := layers[:0]
	for _, l := range layers {
		if l.ID != id {
			out = append(out, l)
		}
	}
	return out
}

// HandleEscape dismisses the topmost layer when Escape is pressed on c.
func (s *OverlayStack) HandleEscape(c *ui.Context) bool {
	if s == nil || c == nil || !s.HasActiveOverlay() {
		return false
	}
	if c.Shortcut(0, ui.KeyEscape) {
		return s.DismissTop()
	}
	return false
}

// activeOverlayStack holds the OverlayStack scoped to the current UI frame build.
// MyGo builds frames on a single main UI thread.
var activeOverlayStack *OverlayStack

// WithOverlayStack binds stack as the active coordinator for fn() during a frame build.
func WithOverlayStack(c *ui.Context, stack *OverlayStack, fn func()) {
	if stack == nil {
		if fn != nil {
			fn()
		}
		return
	}
	prev := activeOverlayStack
	activeOverlayStack = stack
	stack.BeginFrame()
	defer func() {
		stack.CommitFrame()
		activeOverlayStack = prev
	}()
	if fn != nil {
		fn()
	}
}

// OverlayStackOf returns the stack bound by WithOverlayStack for the current frame, or nil.
func OverlayStackOf(_ *ui.Context) *OverlayStack {
	return activeOverlayStack
}
