package icons

import "github.com/egoist/mygo/ui"

// Entry describes an icon available for dynamic gallery browsing and lookup.
type Entry struct {
	Name string
	Load func() *ui.SVG
}

var catalog = []Entry{
	{Name: "AlertCircle", Load: AlertCircle},
	{Name: "AlertTriangle", Load: AlertTriangle},
	{Name: "Archive", Load: Archive},
	{Name: "ArrowUpDown", Load: ArrowUpDown},
	{Name: "Check", Load: Check},
	{Name: "CheckSquare", Load: CheckSquare},
	{Name: "ChevronRight", Load: ChevronRight},
	{Name: "CircleCheck", Load: CircleCheck},
	{Name: "Clipboard", Load: Clipboard},
	{Name: "Cloud", Load: Cloud},
	{Name: "Code", Load: Code},
	{Name: "Copy", Load: Copy},
	{Name: "Download", Load: Download},
	{Name: "Eye", Load: Eye},
	{Name: "File", Load: File},
	{Name: "Folder", Load: Folder},
	{Name: "FolderOpen", Load: FolderOpen},
	{Name: "Globe", Load: Globe},
	{Name: "HardDrive", Load: HardDrive},
	{Name: "History", Load: History},
	{Name: "Inbox", Load: Inbox},
	{Name: "Info", Load: Info},
	{Name: "Layers", Load: Layers},
	{Name: "Lock", Load: Lock},
	{Name: "Menu", Load: Menu},
	{Name: "Package", Load: Package},
	{Name: "Plus", Load: Plus},
	{Name: "Power", Load: Power},
	{Name: "QrCode", Load: QrCode},
	{Name: "Radio", Load: Radio},
	{Name: "RefreshCw", Load: RefreshCw},
	{Name: "RotateCcw", Load: RotateCcw},
	{Name: "Search", Load: Search},
	{Name: "Send", Load: Send},
	{Name: "Settings", Load: Settings},
	{Name: "Sliders", Load: Sliders},
	{Name: "Sparkles", Load: Sparkles},
	{Name: "Square", Load: Square},
	{Name: "SquareCheck", Load: SquareCheck},
	{Name: "StickyNote", Load: StickyNote},
	{Name: "Trash2", Load: Trash2},
	{Name: "Upload", Load: Upload},
	{Name: "X", Load: X},
}

// Catalog returns all icons in sorted order.
func Catalog() []Entry {
	out := make([]Entry, len(catalog))
	copy(out, catalog)
	return out
}
