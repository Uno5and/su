package lucide

import "testing"

func TestCatalogParsesAllIcons(t *testing.T) {
	cat := Catalog()
	if len(cat) < 180 {
		t.Fatalf("expected >= 180 lucide icons, got %d", len(cat))
	}
	for _, e := range cat {
		if e.Name == "" || e.Load == nil {
			t.Fatalf("invalid catalog entry: %+v", e)
		}
		if svg := e.Load(); svg == nil {
			t.Fatalf("icon %q returned nil *ui.SVG", e.Name)
		}
	}
}
