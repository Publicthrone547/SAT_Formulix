// Command genicon draws Formulix's app icon: three answer bubbles on a sheet
// of answer-sheet paper, the middle one filled in.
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
	paper    = hex("#FAFBF8")
	form     = hex("#1F7A5C")
	graphite = hex("#2B2E33")
)

func roundedSquare(x, y float64) bool {
	const half, r = 412.0, 185.0
	dx, dy := math.Abs(x-512)-(half-r), math.Abs(y-512)-(half-r)
	if dx <= 0 || dy <= 0 {
		return math.Abs(x-512) <= half && math.Abs(y-512) <= half
	}
	return dx*dx+dy*dy <= r*r
}

// ellipse returns the normalised radius of (x, y) for an ellipse centred at
// (cx, cy) with semi-axes a and b: 1 on the curve.
func ellipse(x, y, cx, cy, a, b float64) float64 {
	dx, dy := (x-cx)/a, (y-cy)/b
	return math.Sqrt(dx*dx + dy*dy)
}

func sample(x, y float64) rgba {
	if !roundedSquare(x, y) {
		return rgba{}
	}
	const a, b, stroke, gap = 92.0, 64.0, 22.0, 44.0
	for i, cx := range []float64{512 - 2*a - gap, 512, 512 + 2*a + gap} {
		outer := ellipse(x, y, cx, 512, a+stroke/2, b+stroke/2)
		inner := ellipse(x, y, cx, 512, a-stroke/2, b-stroke/2)
		if i == 1 && outer <= 1 {
			return graphite
		}
		if outer <= 1 && inner >= 1 {
			return form
		}
	}
	return paper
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
