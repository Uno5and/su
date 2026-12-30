package icons

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAllIconsParseAndCache(t *testing.T) {
	cases := []struct {
		name string
		fn   func() *ui.SVG
	}{
		{"AlertCircle", AlertCircle},
		{"AlertTriangle", AlertTriangle},
		{"Archive", Archive},
		{"ArrowUpDown", ArrowUpDown},
		{"Check", Check},
		{"CheckSquare", CheckSquare},
		{"CircleCheck", CircleCheck},
		{"Cloud", Cloud},
		{"HardDrive", HardDrive},
		{"History", History},
		{"Inbox", Inbox},
		{"Info", Info},
		{"Package", Package},
		{"Plus", Plus},
		{"Radio", Radio},
		{"RefreshCw", RefreshCw},
		{"RotateCcw", RotateCcw},
		{"Sparkles", Sparkles},
		{"Square", Square},
		{"SquareCheck", SquareCheck},
		{"StickyNote", StickyNote},
		{"Clipboard", Clipboard},
		{"Copy", Copy},
		{"Download", Download},
		{"File", File},
		{"Folder", Folder},
		{"FolderOpen", FolderOpen},
		{"Lock", Lock},
		{"Power", Power},
		{"QrCode", QrCode},
		{"Send", Send},
		{"Settings", Settings},
		{"Trash2", Trash2},
		{"Upload", Upload},
		{"X", X},
		{"Search", Search},
		{"Eye", Eye},
		{"Code", Code},
		{"Sliders", Sliders},
		{"Layers", Layers},
		{"Menu", Menu},
	}

	for _, tc := range cases {
		first := tc.fn()
		if first == nil {
			t.Fatalf("%s() returned nil", tc.name)
		}
		if second := tc.fn(); second != first {
			t.Fatalf("%s() did not return cached pointer", tc.name)
		}
	}
}
