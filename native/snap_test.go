package native

import (
	"image"
	"path/filepath"
	"testing"
)

// compareImageWithin lets a render differ from its golden by up to tol levels
// in each channel of each pixel, and no further; CompareImage stays exact.
func TestCompareImageWithinTolerance(t *testing.T) {
	golden := filepath.Join(t.TempDir(), "g.png")
	base := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for i := range base.Pix { // opaque, so the PNG golden holds these values exactly
		base.Pix[i] = byte(40 * (i % 6))
		if i%4 == 3 {
			base.Pix[i] = 255
		}
	}
	if r := CompareImage("g", golden, base); r.Status != SnapCreated {
		t.Fatalf("first compare: %+v, want the golden created", r)
	}
	shifted := func(i, by int) *image.RGBA {
		m := image.NewRGBA(base.Bounds())
		copy(m.Pix, base.Pix)
		m.Pix[i] = byte(int(m.Pix[i]) + by)
		return m
	}
	other := image.NewRGBA(image.Rect(0, 0, 2, 3))
	copy(other.Pix, base.Pix)
	for _, c := range []struct {
		what string
		img  *image.RGBA
		tol  uint8
		want string
	}{
		{"the same image, exact", base, 0, SnapMatch},
		{"one level up, exact", shifted(5, 1), 0, SnapMismatch},
		{"one level up, within one", shifted(5, 1), 1, SnapMatch},
		{"one level down, within one", shifted(9, -1), 1, SnapMatch},
		{"two levels up, within one", shifted(5, 2), 1, SnapMismatch},
		{"two levels down, within one", shifted(9, -2), 1, SnapMismatch},
		{"the same bytes in other bounds, within one", other, 1, SnapMismatch},
	} {
		if r := compareImageWithin("g", golden, c.img, c.tol); r.Status != c.want {
			t.Errorf("%s: status %v, want %v", c.what, r.Status, c.want)
		}
	}
	if r := CompareImage("g", golden, shifted(5, 1)); r.Status != SnapMismatch {
		t.Errorf("CompareImage with one level up: status %v, want a mismatch", r.Status)
	}
}
