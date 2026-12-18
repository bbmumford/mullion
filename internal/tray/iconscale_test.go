package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func pngOf(t *testing.T, w, h int, c color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestScaleIconKeepsTheProportionsAtTheAskedHeight(t *testing.T) {
	src := pngOf(t, 40, 20, color.NRGBA{10, 20, 30, 255})
	for _, c := range []struct{ height, wantW, wantH int }{
		{10, 20, 10}, {32, 64, 32}, {0, 40, 20}, {20, 40, 20}, {1, 2, 1},
	} {
		img, err := scaleIcon(src, c.height)
		if err != nil {
			t.Fatalf("height %d: %v", c.height, err)
		}
		if img.Rect.Dx() != c.wantW || img.Rect.Dy() != c.wantH {
			t.Errorf("height %d: got %dx%d, want %dx%d", c.height, img.Rect.Dx(), img.Rect.Dy(), c.wantW, c.wantH)
		}
		if got := img.NRGBAAt(img.Rect.Dx()/2, img.Rect.Dy()/2); !near(got, color.NRGBA{10, 20, 30, 255}) {
			t.Errorf("height %d: the middle pixel is %v, want the source colour", c.height, got)
		}
	}
	if _, err := scaleIcon([]byte("not a png"), 16); err == nil {
		t.Error("an undecodable icon scaled without an error")
	}
}

func TestScaledIconPNGReencodesAtTheSizeOrKeepsTheOriginal(t *testing.T) {
	src := pngOf(t, 8, 8, color.NRGBA{255, 0, 0, 255})
	if got := scaledIconPNG(src, 0); !bytes.Equal(got, src) {
		t.Error("no size asked for, yet the icon bytes changed")
	}
	bad := []byte("not a png")
	if got := scaledIconPNG(bad, 16); !bytes.Equal(got, bad) {
		t.Error("an undecodable icon was replaced instead of passed on")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(scaledIconPNG(src, 24)))
	if err != nil || cfg.Width != 24 || cfg.Height != 24 {
		t.Errorf("scaled to 24: %dx%d (%v), want 24x24", cfg.Width, cfg.Height, err)
	}
}

func TestPremultipliedBGRALaysOutDIBRows(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(0, 0, color.NRGBA{200, 100, 50, 128})
	img.SetNRGBA(1, 0, color.NRGBA{255, 255, 255, 0})
	got := premultipliedBGRA(img)
	want := []byte{25, 50, 100, 128, 0, 0, 0, 0}
	if !bytes.Equal(got, want) {
		t.Fatalf("got % d, want % d (blue, green, red premultiplied, then alpha)", got, want)
	}
}

// near allows the one level a resampling filter's rounding can move a channel.
func near(a, b color.NRGBA) bool {
	d := func(x, y uint8) bool { return x-y <= 1 || y-x <= 1 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}
