package lucide

import "github.com/egoist/mygo/ui"

func MoveHorizontal() *ui.SVG {
	return load("move-horizontal", `<path d="m18 8 4 4-4 4"/><path d="m6 8-4 4 4 4"/><path d="M2 12h20"/>`)
}
