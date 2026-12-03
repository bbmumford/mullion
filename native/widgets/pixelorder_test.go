package widgets

import (
	"image"
	"testing"

	"github.com/bbmumford/mullion/native"
)

// SoftRenderer BGRA vs RGBA paths must agree after ToRGBA (PixelOrder design).
func TestPixelOrderToRGBAParity(t *testing.T) {
	scene := func() {
		native.ModAttrs(native.Background(220, 80, 50, 1), native.Pad(20), native.Gap(8))
		native.Element(native.Attrs(native.MinSize(80, 40), native.Background(140, 70, 45, 1), native.Corners(8)))
		native.Element(native.Attrs(native.MinSize(60, 20), native.Background(30, 90, 55, 0.7)))
	}

	render := func(order [4]uint8) *image.RGBA {
		// Headless via public RenderToImage mutates host; set order around it.
		h := native.GetHost()
		prev := h.PixelOrder
		h.PixelOrder = order
		defer func() { h.PixelOrder = prev }()
		return native.RenderToImage(200, 120, func() {
			scene()
		})
	}

	a := render(native.PixelOrderBGRA)
	b := render(native.PixelOrderRGBA)
	if a.Bounds() != b.Bounds() {
		t.Fatalf("bounds %v vs %v", a.Bounds(), b.Bounds())
	}
	n := 0
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			n++
			if n <= 6 {
				t.Logf("byte %d: %d vs %d", i, a.Pix[i], b.Pix[i])
			}
		}
	}
	if n > 0 {
		t.Fatalf("%d bytes differ between BGRA and RGBA SoftRenderer paths", n)
	}
}
