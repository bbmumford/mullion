//go:build darwin

package tray

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/bbmumford/mullion/internal/tray/darwin"
)

// testPNG is a small opaque square for the status item's image.
func testPNG(t *testing.T, size int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+3] = 0xff, 0xff
	}
	img.Set(0, 0, color.NRGBA{0, 0, 0xff, 0xff})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// buttonTitleIs reports whether the status bar button's title equals want, by
// Objective-C string comparison.
func buttonTitleIs(btn darwin.ID, want string) bool {
	title := btn.Send(darwin.RegisterSelector("title"))
	expected := darwin.NewNSString(want)
	defer releaseRetained(expected)
	return !title.IsNil() && !title.SendPtr(darwin.RegisterSelector("isEqualToString:"), expected.Ptr()).IsNil()
}

func TestStatusItemTitleSitsBesideTheIcon(t *testing.T) {
	var failures []string
	fail := func(s string) { failures = append(failures, s) }
	icon := testPNG(t, 18)
	onMain(func() {
		tr, ok := NewPlatformTray(&Callbacks{}).(*darwinTray)
		if !ok {
			fail("NewPlatformTray is not the darwin tray")
			return
		}
		if err := tr.Create(); err != nil {
			fail("Create: " + err.Error())
			return
		}
		defer tr.Destroy()
		if err := tr.SetIcon(icon); err != nil {
			fail("SetIcon: " + err.Error())
			return
		}
		position := func() int64 { return int64(tr.btn.Send(darwin.RegisterSelector("imagePosition"))) }
		if err := tr.SetTitle("42%"); err != nil {
			fail("SetTitle: " + err.Error())
			return
		}
		if !buttonTitleIs(tr.btn, "42%") {
			fail("the button's title is not the one set")
		}
		if p := position(); p != nsImageLeft {
			fail(fmt.Sprintf("with a title the image position is %d, want %d (the icon left of the text)", p, nsImageLeft))
		}
		if err := tr.SetTitle(""); err != nil {
			fail("SetTitle(\"\"): " + err.Error())
			return
		}
		if !buttonTitleIs(tr.btn, "") {
			fail("an empty title left text on the button")
		}
		if p := position(); p != nsImageOnly {
			fail(fmt.Sprintf("with no title the image position is %d, want %d (the icon alone)", p, nsImageOnly))
		}
	})
	for _, f := range failures {
		t.Error(f)
	}
}
