package headless

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ToastTone describes the semantic role of a toast notification.
type ToastTone uint8

const (
	ToastInfo ToastTone = iota
	ToastSuccess
	ToastWarning
	ToastError
	ToastProgress
)

// ToastItem describes one notification entry managed by ToastBus.
type ToastItem struct {
	ID          string
	Title       string
	Description string
	Tone        ToastTone
	Progress    float32 // [0, 100] when Tone == ToastProgress
	ActionLabel string
	OnAction    func()
	Duration    time.Duration // 0 uses default (3.5s, or sticky for ToastProgress)
	CreatedAt   time.Time
	ExpiresAt   time.Time // Zero means sticky until explicitly dismissed or updated
	Paused      bool
}

// ToastBus coordinates transient notifications and live in-place progress updates
// across decoupled components and background goroutines.
type ToastBus struct {
	mu         sync.Mutex
	items      []ToastItem
	seq        atomic.Uint64
	maxVisible int
	onChange   func()
}

// NewToastBus creates a ToastBus keeping up to 4 visible notifications at once.
func NewToastBus() *ToastBus {
	return &ToastBus{maxVisible: 4}
}

// SetMaxVisible changes the maximum number of simultaneous visible toasts.
func (b *ToastBus) SetMaxVisible(n int) {
	if n < 1 {
		n = 1
	}
	b.mu.Lock()
	b.maxVisible = n
	b.mu.Unlock()
}

// SetOnChange registers a listener invoked whenever notifications change
// (for example, calling win.Invalidate()).
func (b *ToastBus) SetOnChange(fn func()) {
	b.mu.Lock()
	b.onChange = fn
	b.mu.Unlock()
}

// Push adds a toast or updates an existing toast with the same ID in place.
// It returns the resolved toast ID.
func (b *ToastBus) Push(item ToastItem) string {
	if b == nil {
		return ""
	}
	now := time.Now()
	if item.ID == "" {
		item.ID = fmt.Sprintf("toast-%d", b.seq.Add(1))
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	if item.Duration == 0 && item.Tone != ToastProgress {
		item.Duration = 3500 * time.Millisecond
	}
	if item.Duration > 0 {
		item.ExpiresAt = now.Add(item.Duration)
	} else {
		item.ExpiresAt = time.Time{}
	}

	b.mu.Lock()
	updated := false
	for i := range b.items {
		if b.items[i].ID == item.ID {
			item.CreatedAt = b.items[i].CreatedAt
			item.Paused = b.items[i].Paused
			b.items[i] = item
			updated = true
			break
		}
	}
	if !updated {
		b.items = append(b.items, item)
	}
	cb := b.onChange
	b.mu.Unlock()

	if cb != nil {
		cb()
	}
	return item.ID
}

// UpdateProgress creates or updates a progress toast in place, switching to
// ToastSuccess and auto-dismissing once percent reaches 100.
func (b *ToastBus) UpdateProgress(id, title string, percent float32, desc string) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	item := ToastItem{
		ID:          id,
		Title:       title,
		Description: desc,
		Tone:        ToastProgress,
		Progress:    percent,
	}
	if percent >= 100 {
		item.Tone = ToastSuccess
		item.Duration = 2600 * time.Millisecond
	}
	return b.Push(item)
}

// SetPaused pauses or resumes expiration countdown for a toast (e.g. on hover).
func (b *ToastBus) SetPaused(id string, paused bool) {
	if b == nil {
		return
	}
	b.mu.Lock()
	for i := range b.items {
		if b.items[i].ID == id && b.items[i].Paused != paused {
			b.items[i].Paused = paused
			if !paused && b.items[i].Duration > 0 {
				b.items[i].ExpiresAt = time.Now().Add(min(b.items[i].Duration, 1800*time.Millisecond))
			}
		}
	}
	b.mu.Unlock()
}

// Dismiss removes the toast matching id.
func (b *ToastBus) Dismiss(id string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	out := b.items[:0]
	removed := false
	for _, it := range b.items {
		if it.ID == id {
			removed = true
			continue
		}
		out = append(out, it)
	}
	b.items = out
	cb := b.onChange
	b.mu.Unlock()
	if removed && cb != nil {
		cb()
	}
}

// Clear removes all notifications.
func (b *ToastBus) Clear() {
	if b == nil {
		return
	}
	b.mu.Lock()
	had := len(b.items) > 0
	b.items = nil
	cb := b.onChange
	b.mu.Unlock()
	if had && cb != nil {
		cb()
	}
}

// Snapshot prunes expired non-paused items and returns the newest MaxVisible toasts.
func (b *ToastBus) Snapshot(now time.Time) []ToastItem {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	alive := b.items[:0]
	for _, it := range b.items {
		if !it.Paused && !it.ExpiresAt.IsZero() && now.After(it.ExpiresAt) {
			continue
		}
		alive = append(alive, it)
	}
	b.items = alive
	if len(alive) == 0 {
		return nil
	}
	start := 0
	if len(alive) > b.maxVisible {
		start = len(alive) - b.maxVisible
	}
	out := make([]ToastItem, len(alive)-start)
	copy(out, alive[start:])
	return out
}
