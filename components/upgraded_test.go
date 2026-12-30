package components

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/Uno5and/su/headless"
	"github.com/Uno5and/su/icons/lucide"
	"github.com/Uno5and/su/theme"
)

func TestUpgradedComponentsAcrossPresets(t *testing.T) {
	for _, pid := range []theme.PaletteID{theme.PaletteChinaIvory, theme.PaletteDark} {
		t.Run(string(pid), func(t *testing.T) {
			openModal := true
			tabIdx := 0
			segIdx := 1
			sw := true
			cb := true
			slider := 42.0
			text := "hello"
			pw := "secret"
			hk := "mod+k"
			alertClosed := false
			stack := headless.NewOverlayStack()
			bus := headless.NewToastBus()
			bus.Push(headless.ToastItem{ID: "t1", Title: "已保存", Tone: headless.ToastSuccess})

			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c, string(pid))
				headless.WithOverlayStack(c, stack, func() {
					ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
						PushButton(c, "Primary", PushButtonOptions{Variant: BtnPrimary, Icon: lucide.Check()})
						IconControl(c, lucide.Search(), IconControlOptions{Size: SizeSmall, Title: "Search"})
						ToggleControl(c, &sw, ToggleOptions{})
						RangeSlider(c, &slider, RangeSliderOptions{Min: 0, Max: 100})
						SegmentedControl(c, &segIdx, []string{"A", "B", "C"}, false)
						Checkbox(c, &cb, "Accept", CheckboxOptions{})
						Input(c, &text, InputOptions{Placeholder: "input"})
						PasswordInput(c, &pw, InputOptions{Placeholder: "pw"})
						SearchBox(c, &text, SearchOptions{ShortKey: "mod+k"})
						HotkeyInput(c, &hk, "mod+k")
						Tag(c, "OK", TagOptions{Color: TagSuccess, Round: true})
						Alert(c, "Notice", AlertOptions{Type: AlertInfo, Description: "Desc", Closed: &alertClosed})
						ActiveProgress(c, 65, true)
						Tabs(c, &tabIdx, TabsOptions{Items: []TabItem{{Label: "One"}, {Label: "Two"}}}, func(i int) {
							ui.Text(c, "Tab body")
						})
						Modal(c, &openModal, ModalOptions{Title: "Demo", OverlayID: "demo-modal"}, func() {
							ui.Text(c, "Modal body")
						})
						ToastViewport(c, bus)
					})
				})
			}, 640, 600)
			tt.Frame()
			if !stack.HasModal() {
				t.Fatalf("expected Modal to register with OverlayStack")
			}
			if !stack.DismissTop() || openModal {
				t.Fatalf("expected DismissTop to close openModal")
			}
		})
	}
}
