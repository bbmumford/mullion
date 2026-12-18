package widgets

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"go.hasen.dev/generic"

	"github.com/bbmumford/mullion/native"
)

// GaugeAttrs configures Gauge.
type GaugeAttrs struct {
	Size      f32         // the dial's width in points; zero → 96
	Thickness f32         // the arc's width in points; zero → an eighth of Size
	Fill      native.Vec4 // the arc up to the value; zero → scheme progress fill
	Track     native.Vec4 // the rest of the arc; zero → scheme progress track
	Label     string      // text under the dial, such as "72%"; empty → none
}

// gaugeSweep is the dial's arc: 270 degrees, open at the bottom.
const gaugeSweep = 1.5 * math.Pi

// gaugeStart is where the arc begins, at the lower left, in the image's
// clockwise-from-the-x-axis angles (y grows downward).
const gaugeStart = 0.75 * math.Pi

// Gauge draws a dial for frac in [0, 1]: an arc sweeping clockwise from the
// lower left to the lower right, filled from its start up to frac, with the
// label, if any, under it. frac is clamped. For a value with no natural
// fraction, divide by its range first.
func Gauge(frac f32, attrs GaugeAttrs) {
	generic.Clamp(0, &frac, 1)
	size := attrs.Size
	if size <= 0 {
		size = 96
	}
	size = comfort(size)
	thick := attrs.Thickness
	if thick <= 0 {
		thick = size / 8
	}
	style := CurrentColorScheme.Progress
	if attrs.Fill != (native.Vec4{}) {
		style.Fill = attrs.Fill
	}
	if attrs.Track != (native.Vec4{}) {
		style.Track = attrs.Track
	}
	scale := windowScale()
	px := int(math.Round(float64(size * scale)))
	fill, track := native.HSLAColor(style.Fill), native.HSLAColor(style.Track)
	key := figureKey("gauge", frac, px, thick*scale, fill, track)
	img := figureImage(key, func() *image.RGBA { return rasterGauge(frac, px, thick*scale, fill, track) })
	native.Container(native.Attrs(native.CrossMid, native.Gap(4)), func() {
		native.NextAccessRole("meter")
		native.NextAccessValue(fmt.Sprintf("%g", frac))
		if attrs.Label != "" {
			native.NextAccessLabel(attrs.Label)
		}
		native.AssignAccess()
		showFigure(key, img, native.Vec2{size, size})
		if attrs.Label != "" {
			native.Label(attrs.Label)
		}
	})
}

// rasterGauge draws the dial on a px x px image: the track along the whole
// sweep, then the fill from the start to frac of it, each thick pixels wide
// with round ends.
func rasterGauge(frac f32, px int, thick f32, fill, track color.NRGBA) *image.RGBA {
	img := newFigure(px, px)
	c := [2]float32{float32(px) / 2, float32(px) / 2}
	r := float32(px)/2 - thick/2 - 1
	if r <= 0 {
		return img
	}
	strokeArc(img, c, r, thick, gaugeStart, gaugeStart+gaugeSweep, track)
	if frac > 0 {
		strokeArc(img, c, r, thick, gaugeStart, gaugeStart+gaugeSweep*float64(frac), fill)
	}
	return img
}

// gaugePoint is the pixel at fraction f along a rasterGauge dial's centre line,
// for tests and for anything placed on the dial.
func gaugePoint(px int, thick f32, f float64) (x, y float32) {
	c := float32(px) / 2
	r := float32(px)/2 - thick/2 - 1
	a := gaugeStart + gaugeSweep*f
	return c + r*float32(math.Cos(a)), c + r*float32(math.Sin(a))
}

// strokeArc fills the band between radii r-w/2 and r+w/2 from angle a0 to a1,
// with a disc at each end for a round cap.
func strokeArc(img *image.RGBA, c [2]float32, r, w float32, a0, a1 float64, col color.NRGBA) {
	steps := max(2, int(math.Ceil((a1-a0)/(math.Pi/90))))
	pts := make([][2]float32, 0, 2*(steps+1))
	at := func(rad float32, a float64) [2]float32 {
		return [2]float32{c[0] + rad*float32(math.Cos(a)), c[1] + rad*float32(math.Sin(a))}
	}
	for i := 0; i <= steps; i++ {
		pts = append(pts, at(r+w/2, a0+(a1-a0)*float64(i)/float64(steps)))
	}
	for i := steps; i >= 0; i-- {
		pts = append(pts, at(r-w/2, a0+(a1-a0)*float64(i)/float64(steps)))
	}
	fillPolygon(img, pts, col)
	fillDisc(img, at(r, a0), w/2, col)
	fillDisc(img, at(r, a1), w/2, col)
}
