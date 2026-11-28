// Command genicon draws Formulix's app icon: a corner of the board, a 4 × 4
// grid of cells lighting up from one corner, on a dark rounded square.
//
//	go run ./tools/genicon build/appicon.png
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const (
	size = 1024
	ss   = 3 // supersampling per axis
)

type rgba struct{ r, g, b, a float64 }

func hex(s string) rgba {
	var r, g, b int
	fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return rgba{float64(r) / 255, float64(g) / 255, float64(b) / 255, 1}
}

var (
	night = hex("#12151B")
	off   = hex("#232936")
	amber = hex("#FFC247")
)

// rounded reports whether (x, y) is inside a square centred at (cx, cy) with
// the given half side and corner radius.
func rounded(x, y, cx, cy, half, r float64) bool {
	dx, dy := math.Abs(x-cx)-(half-r), math.Abs(y-cy)-(half-r)
	if dx <= 0 || dy <= 0 {
		return math.Abs(x-cx) <= half && math.Abs(y-cy) <= half
	}
	return dx*dx+dy*dy <= r*r
}

// lit is the 4 × 4 board on the icon: the cells that are on, from dim to
// bright (0 is off).
var lit = [4][4]float64{
	{1, 1, 1, 0.55},
	{1, 1, 0.55, 0.3},
	{1, 0.55, 0.3, 0},
	{0.55, 0.3, 0, 0},
}

func sample(x, y float64) rgba {
	if !rounded(x, y, 512, 512, 412, 185) {
		return rgba{}
	}
	const cell, gap = 124.0, 28.0
	start := 512 - (4*cell+3*gap)/2
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			cx := start + float64(col)*(cell+gap) + cell/2
			cy := start + float64(row)*(cell+gap) + cell/2
			if !rounded(x, y, cx, cy, cell/2, 26) {
				continue
			}
			k := lit[row][col]
			return rgba{off.r + (amber.r-off.r)*k, off.g + (amber.g-off.g)*k, off.b + (amber.b-off.b)*k, 1}
		}
	}
	return night
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: genicon <out.png>")
		os.Exit(2)
	}
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					c := sample(float64(px)+(float64(sx)+0.5)/ss, float64(py)+(float64(sy)+0.5)/ss)
					r += c.r * c.a
					g += c.g * c.a
					b += c.b * c.a
					a += c.a
				}
			}
			if a == 0 {
				continue
			}
			n := float64(ss * ss)
			img.SetNRGBA(px, py, color.NRGBA{
				R: uint8(math.Round(r / a * 255)), G: uint8(math.Round(g / a * 255)),
				B: uint8(math.Round(b / a * 255)), A: uint8(math.Round(a / n * 255)),
			})
		}
	}
	f, err := os.Create(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
