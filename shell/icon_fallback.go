package shell

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"sync"
)

var (
	fallbackIconOnce sync.Once
	fallbackIconPNG  []byte
)

// defaultTrayIconPNG generates a crisp 16x16 Chinese minimalist seal icon
// (Ivory inner mark on TeaBrown rounded square) in pure Go without external assets.
func defaultTrayIconPNG() []byte {
	fallbackIconOnce.Do(func() {
		const size = 16
		img := image.NewNRGBA(image.Rect(0, 0, size, size))

		teaBrown := color.NRGBA{R: 0x9E, G: 0x83, B: 0x68, A: 0xFF}
		ivory := color.NRGBA{R: 0xFF, G: 0xFB, B: 0xF0, A: 0xFF}
		inkBlack := color.NRGBA{R: 0x1F, G: 0x1E, B: 0x1C, A: 0xFF}

		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				// Soft 2px rounded-corner cutout for clean taskbar silhouette.
				if (x == 0 || x == size-1) && (y == 0 || y == size-1) {
					continue
				}
				// Thin outer tea-brown seal body, ivory ring, ink-black center dot.
				c := teaBrown
				if (x >= 3 && x <= 12 && (y == 3 || y == 12)) ||
					(y >= 3 && y <= 12 && (x == 3 || x == 12)) {
					c = ivory
				} else if x >= 6 && x <= 9 && y >= 6 && y <= 9 {
					c = inkBlack
				}
				img.SetNRGBA(x, y, c)
			}
		}

		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err == nil {
			fallbackIconPNG = buf.Bytes()
		}
	})
	return fallbackIconPNG
}
