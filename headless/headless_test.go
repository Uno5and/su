package headless

import (
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func TestOverlayStackPriorityAndEscape(t *testing.T) {
	stack := NewOverlayStack()
	var events []string

	var stateChanges []bool
	stack.SetOnStateChange(func(has bool) {
		stateChanges = append(stateChanges, has)
	})

	stack.BeginFrame()
	stack.Register(OverlayLayer{ID: "drawer", Priority: PriorityDrawer, OnDismiss: func() { events = append(events, "drawer") }})
	stack.Register(OverlayLayer{ID: "modal", Priority: PriorityModal, Modal: true, OnDismiss: func() { events = append(events, "modal") }})
	stack.Register(OverlayLayer{ID: "popover", Priority: PriorityPopover, Popover: true, OnDismiss: func() { events = append(events, "popover") }})
	stack.CommitFrame()

	if !stack.HasActiveOverlay() || !stack.HasModal() {
		t.Fatalf("expected active modal overlay")
	}
	if stack.CanOpenNestedPopover() {
		t.Fatalf("expected CanOpenNestedPopover() == false while popover/modal active")
	}
	ids := stack.ActiveIDs()
	if len(ids) != 3 || ids[0] != "modal" || ids[1] != "popover" || ids[2] != "drawer" {
		t.Fatalf("unexpected priority order: %v", ids)
	}

	if !stack.DismissTop() || !stack.DismissTop() || !stack.DismissTop() {
		t.Fatalf("expected all 3 dismissals to succeed")
	}
	if stack.DismissTop() {
		t.Fatalf("expected empty stack dismiss to return false")
	}
	if len(events) != 3 || events[0] != "modal" || events[1] != "popover" || events[2] != "drawer" {
		t.Fatalf("unexpected dismiss sequence: %v", events)
	}
	if len(stateChanges) == 0 || stateChanges[len(stateChanges)-1] {
		t.Fatalf("expected state change listener notified of false, got %v", stateChanges)
	}
}

func TestToastBusUpdateProgressAndExpiry(t *testing.T) {
	bus := NewToastBus()
	bus.SetMaxVisible(3)
	changes := 0
	bus.SetOnChange(func() { changes++ })

	bus.Push(ToastItem{ID: "a", Title: "A", Tone: ToastInfo, Duration: 20 * time.Millisecond})
	bus.UpdateProgress("dl", "下载字体", 40, "40%")
	bus.UpdateProgress("dl", "下载字体", 80, "80%")

	snap := bus.Snapshot(time.Now())
	if len(snap) != 2 {
		t.Fatalf("expected 2 toasts (in-place progress update), got %d", len(snap))
	}
	if snap[1].Progress != 80 || snap[1].Tone != ToastProgress {
		t.Fatalf("unexpected progress toast: %+v", snap[1])
	}

	// Progress hitting 100 transitions to success.
	bus.UpdateProgress("dl", "下载完成", 100, "已注册")
	snap = bus.Snapshot(time.Now())
	if snap[1].Tone != ToastSuccess {
		t.Fatalf("expected ToastSuccess at 100%%, got %v", snap[1].Tone)
	}

	// Hover pause keeps expiring toast alive.
	bus.SetPaused("a", true)
	time.Sleep(30 * time.Millisecond)
	if len(bus.Snapshot(time.Now())) != 2 {
		t.Fatalf("expected paused toast to remain visible")
	}
	bus.SetPaused("a", false)
	bus.Dismiss("a")
	if len(bus.Snapshot(time.Now())) != 1 {
		t.Fatalf("expected 1 toast after dismiss")
	}
	if changes < 4 {
		t.Fatalf("expected multiple change callbacks, got %d", changes)
	}
}

func TestTypedDragJSONAndSession(t *testing.T) {
	type card struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	spec := JSONDragSpec[card](transfer.Format("application/x-su-test"), func(c card) string { return c.Name })
	raw, err := spec.Encode(card{ID: "1", Name: "墨"})
	if err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	got, err := spec.Decode(raw)
	if err != nil || got.ID != "1" || got.Name != "墨" {
		t.Fatalf("Decode mismatch: %+v err=%v", got, err)
	}

	var sess DragSession[card]
	sess.Start(card{ID: "2", Name: "素"}, "素")
	if !sess.Active {
		t.Fatal("expected active session")
	}
	taken, ok := sess.Take()
	if !ok || taken.ID != "2" || sess.Active {
		t.Fatalf("Take mismatch: taken=%+v ok=%v active=%v", taken, ok, sess.Active)
	}
}

func TestListNavAndFocusCue(t *testing.T) {
	var nav ListNav
	nav.Move(-1, 3)
	if nav.Index != 2 {
		t.Fatalf("wrap backward failed: got %d, want 2", nav.Index)
	}
	nav.Move(1, 3)
	if nav.Index != 0 {
		t.Fatalf("wrap forward failed: got %d, want 0", nav.Index)
	}
	nav.End(5)
	if nav.Index != 4 {
		t.Fatalf("End(5) = %d, want 4", nav.Index)
	}

	if got := FormatForOS("Mod+K", "darwin"); got != "Cmd+K" {
		t.Fatalf("FormatForOS darwin = %q", got)
	}
	if got := FormatForOS("Mod+K", "windows"); got != "Ctrl+K" {
		t.Fatalf("FormatForOS windows = %q", got)
	}

	var cue FocusCue
	cue.Request()
	tt := ui.NewTester(func(c *ui.Context) {
		el := ui.ButtonBase(c).Size(60, 24)
		cue.Apply(el)
	}, 200, 120)
	tt.Frame()
	if cue.Pending() {
		t.Fatal("expected FocusCue cleared after Apply")
	}
}

func TestPresentPanelAndDialogRender(t *testing.T) {
	open := true
	panelOpen := true
	tt := ui.NewTester(func(c *ui.Context) {
		PresentPanel(c, "banner", panelOpen, DefaultPanelMotion(), func(shown float32, _ bool) {
			ui.Box(c).Size(100, 30).Opacity(shown)
		})
		PresentDialog(c, &open, DefaultDialogMotion(), func(backdrop, panel ui.Element, shown, dim float32, _ bool) {
			backdrop.Opacity(dim)
			panel.Size(120, 80).Opacity(shown)
		})
	}, 320, 240)
	tt.Frame()
	open = false
	panelOpen = false
	tt.Frame()
}
