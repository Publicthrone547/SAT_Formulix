package trayicon

import (
	"bytes"
	"image/png"
	"testing"
)

func TestRender(t *testing.T) {
	for _, g := range []string{"empty", "filled"} {
		img, err := png.Decode(bytes.NewReader(Render(g)))
		if err != nil {
			t.Fatal(err)
		}
		if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
			t.Fatalf("%s: size %v", g, b)
		}
		_, _, _, centre := img.At(22, 22).RGBA()
		if (g == "filled") != (centre > 0) {
			t.Fatalf("%s: centre alpha %d", g, centre)
		}
	}
	if !bytes.Equal(Render("filled"), Render("filled")) {
		t.Fatal("not cached")
	}
}
