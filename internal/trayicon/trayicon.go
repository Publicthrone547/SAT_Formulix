// Package trayicon renders the menu bar bubble as a 44×44 template PNG
// (black with alpha; macOS tints it for the menu bar).
package trayicon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"
)

const size = 44

var (
	mu    sync.Mutex
	cache = map[string][]byte{}
)

// Render draws the bubble: glyph "filled" when formulas are due, anything
// else for an empty outline.
func Render(glyph string) []byte {
	mu.Lock()
	defer mu.Unlock()
	if b, ok := cache[glyph]; ok {
		return b
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const ss = 4
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			n := 0
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					if inside(glyph, float64(x)+(float64(sx)+0.5)/ss, float64(y)+(float64(sy)+0.5)/ss) {
						n++
					}
				}
			}
			if n > 0 {
				img.SetNRGBA(x, y, color.NRGBA{A: uint8(math.Round(float64(n) / ss / ss * 255))})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	cache[glyph] = buf.Bytes()
	return cache[glyph]
}

// inside reports whether a point is ink: an oval 34 × 24 px (17 × 12 pt)
// with a 3 px outline, or the whole oval when filled.
func inside(glyph string, x, y float64) bool {
	const a, b, w = 17.0, 12.0, 3.0
	e := func(a, b float64) float64 {
		dx, dy := (x-22)/a, (y-22)/b
		return dx*dx + dy*dy
	}
	if e(a, b) > 1 {
		return false
	}
	if glyph == "filled" {
		return true
	}
	return e(a-w, b-w) >= 1
}
