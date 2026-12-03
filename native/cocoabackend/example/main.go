//go:build darwin

// Manual test harness for the cocoa backend. Run with:
//
//	go run ./mullion/cocoabackend/example
//
// At this stage (M0-M2) it exercises rect rendering only: solid fills, rounded
// corners, vertical gradients, borders, clipping, and transparency. No text yet.
package main

import (
	"flag"
	"fmt"
	"os"

	app "github.com/bbmumford/mullion/native/cocoabackend"

	"github.com/bbmumford/mullion/native"
	"github.com/bbmumford/mullion/native/widgets"
)

// optional image to exercise the image-drawing path; set via MULLION_IMAGE.
var imagePath = os.Getenv("MULLION_IMAGE")

func main() {
	// `example --png out.png` renders one frame offscreen and exits (headless
	// verification); otherwise it opens a live window. RenderToPNG is core
	// mullion's (via the dot-import) — software rendering lives in core, so
	// PNG dumping isn't backend-specific.
	png := flag.String("png", "", "write one settled frame to PATH and exit")
	flag.Parse()
	if *png != "" {
		if err := native.RenderToPNG(*png, 640, 480, frameFn); err != nil {
			fmt.Println("render to png failed:", err)
		}
		return
	}
	app.SetupWindow("mullion — cocoa backend", 640, 480)
	app.Run(frameFn)
}

func frameFn() {
	native.Container(native.Attrs(native.Viewport, native.Pad(20), native.Gap(16), native.Background(220, 30, 96, 1)), func() {
		// row 1: solid+shadow, gradient, bordered, rounded, and an image
		native.Container(native.Attrs(native.Row, native.Gap(16), native.CrossAlign(native.AlignMiddle)), func() {
			native.Element(native.Attrs(native.FixSize(130, 90), native.Corners(8), native.Background(0, 70, 60, 1), native.BoxShadow(8)))
			native.Element(native.Attrs(native.FixSize(130, 90), native.Corners(8), native.Background(120, 75, 55, 1), native.Grad(0, 0, 25, 0)))
			native.Element(native.Attrs(native.FixSize(110, 90), native.Corners(8), native.Background(210, 60, 92, 1), native.BorderWidth(2), native.BorderColor(210, 40, 40, 1)))
			native.Element(native.Attrs(native.FixSize(80, 80), native.Corners(40), native.Background(280, 70, 60, 1)))
			if imagePath != "" {
				native.Image(imagePath, native.Vec2{80, 80})
			}
		})

		// row 2: gradient sweep + a transparent overlay over a clipped box
		native.Container(native.Attrs(native.Row, native.Gap(16)), func() {
			native.Element(native.Attrs(native.FixSize(200, 120), native.Corners(12), native.Background(30, 85, 55, 1), native.Grad(50, 0, -25, 0)))

			// clipping: an oversized child clipped to a rounded parent
			native.Container(native.Attrs(native.FixSize(200, 120), native.Corners(12), native.Clip, native.Background(0, 0, 100, 1)), func() {
				native.Element(native.Attrs(native.Float(-20, -20), native.FixSize(160, 160), native.Background(340, 80, 60, 1)))
				native.Element(native.Attrs(native.Float(80, 40), native.FixSize(160, 160), native.Corners(20), native.Trans(0.35), native.Background(200, 80, 55, 1)))
			})
		})

		// row 3: text — Latin, weights/sizes, and Japanese (the IME target script)
		native.Container(native.Attrs(native.Gap(6), native.Pad(4)), func() {
			native.Label("The quick brown fox jumps over the lazy dog.", native.TextColor(0, 0, 15, 1))
			native.Label("Bold heading at size 22", native.FontSize(22), native.FontWeight(native.WeightBold), native.TextColor(210, 70, 40, 1))
			native.Label("日本語の入力 — こんにちは世界", native.FontSize(20), native.TextColor(0, 0, 20, 1))
			native.Label("mixed 日本語 and English 123", native.FontSize(16), native.TextColor(140, 60, 35, 1))
		})

		// row 4: interactive widgets (live input test)
		native.Container(native.Attrs(native.Row, native.Gap(12), native.CrossAlign(native.AlignMiddle), native.Pad(4)), func() {
			native.Label("Type:")
			widgets.TextInput(&inputText)

			if PressableButton("Click me") {
				clickCount++
			}
			native.Label(fmt.Sprintf("clicks: %d", clickCount))
		})
	})
}

var inputText = "edit me"
var clickCount int

// PressableButton is a tiny inline button (the widgets package button API
// varies; this keeps the example self-contained).
func PressableButton(label string) bool {
	clicked := false
	native.Container(native.Attrs(native.Pad2(6, 12), native.Corners(4), native.Background(210, 50, 55, 1), native.Grad(0, 0, 8, 0)), func() {
		if native.PressAction() {
			clicked = true
		}
		if native.IsHovered() {
			native.ModAttrs(native.Background(210, 55, 48, 1))
		}
		native.Label(label, native.TextColor(0, 0, 100, 1))
	})
	return clicked
}
