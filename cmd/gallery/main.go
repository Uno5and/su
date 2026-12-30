package main

import (
	"log"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	app := newGalleryApp()
	mygo.App.SetName("su · MyGo UI")
	mygo.App.WhenReady(func() {
		opts := mygo.WindowOptions{
			Title:     "su · MyGo UI Gallery",
			Width:     1280,
			Height:    820,
			MinWidth:  720,
			MinHeight: 520,
			StateKey:  "su-gallery-window",
			Content:   ui.View(app.view),
		}
		if runtime.GOOS != "js" {
			opts.TitleBarStyle = mygo.TitleBarHidden
			opts.TitleBarHeight = 52
		}
		win := mygo.NewWindow(opts)
		app.setInvalidate(win.Invalidate)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
