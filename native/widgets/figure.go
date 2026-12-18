package widgets

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/vector"

	"github.com/bbmumford/mullion/native"
)

// The gauge and the chart are drawn as images: the surface lays out boxes,
// text and images, and has no paths, so an arc or a polyline is rasterised in
// Go at the window's pixel density and shown with native.ImageViewAt. A figure
// is drawn again only when what it shows changes: figureCache keeps each
// image under a key made from its inputs, and native.UseImage, given the same
// key and the same pixels, only marks the image as still in use.

// figureCacheSize bounds the images kept between frames. A window shows a few
// figures at once; the bound only stops a figure whose values change every
// frame from keeping each old image.
const figureCacheSize = 32

var figureCache = struct {
	images map[string]*image.RGBA
	order  []string
}{images: map[string]*image.RGBA{}}

// figureImage returns the image cached under key, drawing it with draw the
// first time. It runs inside a frame, under the frame lock, which is what
// serialises the cache.
func figureImage(key string, draw func() *image.RGBA) *image.RGBA {
	if img, ok := figureCache.images[key]; ok {
		return img
	}
	img := draw()
	figureCache.images[key] = img
	figureCache.order = append(figureCache.order, key)
	if len(figureCache.order) > figureCacheSize {
		delete(figureCache.images, figureCache.order[0])
		figureCache.order = figureCache.order[1:]
	}
	return img
}

// figureKey hashes a figure's inputs into its cache key.
func figureKey(kind string, parts ...any) string {
	h := fnv.New64a()
	_, _ = fmt.Fprint(h, parts...)
	return fmt.Sprintf("widgets.%s.%x", kind, h.Sum64())
}

// showFigure puts img in a box of size points.
func showFigure(key string, img *image.RGBA, size native.Vec2) {
	native.ImageViewAt(native.UseImage(key, img), size)
}

// windowScale is the window's pixels per point, one where the backend has not
// said.
func windowScale() f32 {
	if s := native.GetHost().WindowScale; s > 0 {
		return s
	}
	return 1
}

// fillPolygon fills the closed polygon pts (pixel coordinates) on dst in c,
// antialiased.
func fillPolygon(dst *image.RGBA, pts [][2]float32, c color.NRGBA) {
	if len(pts) < 3 {
		return
	}
	b := dst.Bounds()
	r := vector.NewRasterizer(b.Dx(), b.Dy())
	r.MoveTo(pts[0][0], pts[0][1])
	for _, p := range pts[1:] {
		r.LineTo(p[0], p[1])
	}
	r.ClosePath()
	r.Draw(dst, b, image.NewUniform(c), image.Point{})
}

// strokeLine draws the segment a-b, width w pixels wide with round ends, on
// dst in c: a quadrilateral along the segment and a disc at each end, so the
// segments of a polyline join without gaps.
func strokeLine(dst *image.RGBA, a, b [2]float32, w float32, c color.NRGBA) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l := float32(math.Hypot(float64(dx), float64(dy)))
	if l > 0 {
		nx, ny := -dy/l*w/2, dx/l*w/2
		fillPolygon(dst, [][2]float32{{a[0] + nx, a[1] + ny}, {b[0] + nx, b[1] + ny}, {b[0] - nx, b[1] - ny}, {a[0] - nx, a[1] - ny}}, c)
	}
	fillDisc(dst, a, w/2, c)
	fillDisc(dst, b, w/2, c)
}

// fillDisc fills a disc of radius r pixels around p.
func fillDisc(dst *image.RGBA, p [2]float32, r float32, c color.NRGBA) {
	if r <= 0 {
		return
	}
	const n = 24
	pts := make([][2]float32, n)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / n
		pts[i] = [2]float32{p[0] + r*float32(math.Cos(a)), p[1] + r*float32(math.Sin(a))}
	}
	fillPolygon(dst, pts, c)
}

// newFigure is a transparent w x h pixel image.
func newFigure(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	draw.Draw(img, img.Bounds(), image.Transparent, image.Point{}, draw.Src)
	return img
}
