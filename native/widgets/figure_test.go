package widgets

import (
	"image"
	"image/color"
	"math"
	"testing"
)

var (
	figRed  = color.NRGBA{255, 0, 0, 255}
	figBlue = color.NRGBA{0, 0, 255, 255}
	figGrey = color.NRGBA{128, 128, 128, 255}
)

// pixelNear reports whether the pixel at (x, y) is opaque want, within a level
// or two of antialiasing.
func pixelNear(img *image.RGBA, x, y float32, want color.NRGBA) bool {
	got := img.RGBAAt(int(x), int(y))
	d := func(a, b uint8) bool { return math.Abs(float64(a)-float64(b)) <= 2 }
	return d(got.R, want.R) && d(got.G, want.G) && d(got.B, want.B) && d(got.A, want.A)
}

func transparentAt(img *image.RGBA, x, y float32) bool {
	return img.RGBAAt(int(x), int(y)).A == 0
}

func TestGaugeFillsTheArcUpToTheValueAndTracksTheRest(t *testing.T) {
	const px, thick = 100, 10
	for _, c := range []struct {
		frac            f32
		filled, tracked []float64
		desc            string
	}{
		{0.5, []float64{0.05, 0.25, 0.45}, []float64{0.55, 0.75, 0.95}, "half"},
		{0, nil, []float64{0.1, 0.5, 0.9}, "empty"},
		{1, []float64{0.1, 0.5, 0.9}, nil, "full"},
		{0.25, []float64{0.1, 0.2}, []float64{0.3, 0.6}, "a quarter"},
	} {
		img := rasterGauge(c.frac, px, thick, figRed, figBlue)
		for _, f := range c.filled {
			if x, y := gaugePoint(px, thick, f); !pixelNear(img, x, y, figRed) {
				t.Errorf("%s: %.2f along the dial is %v, want the fill", c.desc, f, img.RGBAAt(int(x), int(y)))
			}
		}
		for _, f := range c.tracked {
			if x, y := gaugePoint(px, thick, f); !pixelNear(img, x, y, figBlue) {
				t.Errorf("%s: %.2f along the dial is %v, want the track", c.desc, f, img.RGBAAt(int(x), int(y)))
			}
		}
		if !transparentAt(img, px/2, px-thick/2) {
			t.Errorf("%s: the dial is closed at the bottom", c.desc)
		}
		if !transparentAt(img, px/2, px/2) {
			t.Errorf("%s: the dial's centre is painted", c.desc)
		}
	}
	// The dial starts at the lower left and runs clockwise over the top.
	if x, y := gaugePoint(px, thick, 0); !(x < px/2 && y > px/2) {
		t.Errorf("the dial starts at (%.0f, %.0f), want the lower left", x, y)
	}
	if x, y := gaugePoint(px, thick, 0.5); !(math.Abs(float64(x-px/2)) < 1 && y < px/2) {
		t.Errorf("the dial's middle is at (%.0f, %.0f), want the top centre", x, y)
	}
}

func TestChartLineRunsThroughItsValues(t *testing.T) {
	p := chartPlot{Kind: ChartLine, Series: []chartRun{{Values: []f32{0, 1}, Color: figRed}}}
	img := p.raster(100, 50, 4)
	if !pixelNear(img, 50, 25, figRed) {
		t.Errorf("the line's middle is %v, want the series colour", img.RGBAAt(50, 25))
	}
	if !transparentAt(img, 90, 45) || !transparentAt(img, 10, 5) {
		t.Error("the chart is painted away from the line")
	}
}

func TestChartAreaFillsUnderTheLineFaintly(t *testing.T) {
	p := chartPlot{Kind: ChartArea, Series: []chartRun{{Values: []f32{1, 1, 1}, Color: figRed}}, Min: 0, Max: 2}
	img := p.raster(100, 50, 2)
	under := img.RGBAAt(50, 40)
	if under.A == 0 || under.A > 100 {
		t.Errorf("under the line: %v, want the series colour, faint", under)
	}
	if !transparentAt(img, 50, 10) {
		t.Error("the area is filled above the line")
	}
}

func TestChartBarsStandOnZeroBothWays(t *testing.T) {
	p := chartPlot{Kind: ChartBars, Series: []chartRun{{Values: []f32{1, -1}, Color: figBlue}}}
	img := p.raster(100, 40, 2)
	// zero is the middle row; the first bar rises from it, the second hangs.
	if !pixelNear(img, 25, 10, figBlue) || !transparentAt(img, 25, 30) {
		t.Error("the positive bar does not rise from zero")
	}
	if !pixelNear(img, 75, 30, figBlue) || !transparentAt(img, 75, 10) {
		t.Error("the negative bar does not hang from zero")
	}
	if !transparentAt(img, 50, 10) {
		t.Error("the gap between the bars is painted")
	}
}

func TestChartGridLinesDivideTheRange(t *testing.T) {
	p := chartPlot{Kind: ChartLine, GridLines: 3, Grid: figGrey}
	img := p.raster(80, 40, 2)
	for _, y := range []float32{10, 20, 30} {
		if img.RGBAAt(40, int(y)).A == 0 {
			t.Errorf("no grid line at row %.0f", y)
		}
	}
	if !transparentAt(img, 40, 15) {
		t.Error("the chart is painted between the grid lines")
	}
}

func TestChartSpanFollowsTheDataOrTheGivenRange(t *testing.T) {
	for _, c := range []struct {
		p      chartPlot
		lo, hi f32
	}{
		{chartPlot{Series: []chartRun{{Values: []f32{2, 5, 3}}}}, 2, 5},
		{chartPlot{Kind: ChartBars, Series: []chartRun{{Values: []f32{2, 5}}}}, 0, 5},
		{chartPlot{Series: []chartRun{{Values: []f32{4, 4}}}}, 3.5, 4.5},
		{chartPlot{Min: -1, Max: 9, Series: []chartRun{{Values: []f32{2}}}}, -1, 9},
	} {
		if lo, hi := c.p.span(); lo != c.lo || hi != c.hi {
			t.Errorf("%+v: span %v..%v, want %v..%v", c.p, lo, hi, c.lo, c.hi)
		}
	}
}

func TestFigureCacheDrawsOnceAndForgetsTheOldest(t *testing.T) {
	saved := figureCache
	figureCache.images, figureCache.order = map[string]*image.RGBA{}, nil
	defer func() { figureCache = saved }()
	draws := 0
	draw := func() *image.RGBA { draws++; return newFigure(1, 1) }
	a := figureImage("a", draw)
	if b := figureImage("a", draw); b != a || draws != 1 {
		t.Fatalf("the same key drew %d times and returned another image %v", draws, b != a)
	}
	for i := 0; i < figureCacheSize; i++ {
		figureImage(figureKey("t", i), draw)
	}
	if _, ok := figureCache.images["a"]; ok {
		t.Error("the oldest figure is still kept past the cache size")
	}
	if len(figureCache.images) != figureCacheSize {
		t.Errorf("the cache holds %d figures, want %d", len(figureCache.images), figureCacheSize)
	}
	if figureKey("chart", 1, 2) == figureKey("chart", 1, 3) {
		t.Error("different inputs give the same key")
	}
}
