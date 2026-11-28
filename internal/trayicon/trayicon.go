// Package trayicon renders the menu bar cell, a rounded square like the
// cells of the board, as a 44×44 template PNG (black with alpha; macOS
// tints it for the menu bar).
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

// Render draws the cell: glyph "filled" when formulas are due, anything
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

// inside reports whether a point is ink: a rounded square 28 px wide with
// a 3 px outline, or the whole square when filled.
func inside(glyph string, x, y float64) bool {
	const half, r, w = 14.0, 6.0, 3.0
	in := func(half, r float64) bool {
		dx, dy := math.Abs(x-22)-(half-r), math.Abs(y-22)-(half-r)
		if dx <= 0 || dy <= 0 {
			return math.Abs(x-22) <= half && math.Abs(y-22) <= half
		}
		return dx*dx+dy*dy <= r*r
	}
	if !in(half, r) {
		return false
	}
	if glyph == "filled" {
		return true
	}
	return !in(half-w, r-w)
}
