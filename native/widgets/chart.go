package widgets

import (
	"image"
	"image/color"
	"math"

	"github.com/bbmumford/mullion/native"
)

// ChartKind is how Chart draws its series.
type ChartKind int

const (
	// ChartLine joins each series' values with a line.
	ChartLine ChartKind = iota
	// ChartArea is ChartLine with the space under each line filled, faintly.
	ChartArea
	// ChartBars draws each value as a bar from zero, the series of one index
	// side by side.
	ChartBars
)

// A ChartSeries is one run of values, drawn left to right at equal steps.
type ChartSeries struct {
	Values []f32
	Color  native.Vec4 // zero → the scheme's progress fill
}

// ChartAttrs configures Chart.
type ChartAttrs struct {
	Width, Height f32       // the plot in points; zero → 240 x 120
	Kind          ChartKind // line, area or bars
	// Min and Max are the values at the bottom and top. When both are zero
	// they follow the data, with zero included for bars.
	Min, Max  f32
	GridLines int         // horizontal lines dividing the range; zero → none
	Grid      native.Vec4 // their colour; zero → the scheme's progress track
	LineWidth f32         // a line's width in points; zero → 2
	Label     string      // what the chart shows, for assistive technology
}

// Chart draws series as a line, area or bar chart in a fixed box. It draws
// values only: a caption, axis labels or a legend are laid out around it with
// the usual widgets.
func Chart(series []ChartSeries, attrs ChartAttrs) {
	w, h := attrs.Width, attrs.Height
	if w <= 0 {
		w = 240
	}
	if h <= 0 {
		h = 120
	}
	lw := attrs.LineWidth
	if lw <= 0 {
		lw = 2
	}
	grid := attrs.Grid
	if grid == (native.Vec4{}) {
		grid = CurrentColorScheme.Progress.Track
	}
	plot := chartPlot{
		Kind: attrs.Kind, Min: attrs.Min, Max: attrs.Max, GridLines: attrs.GridLines,
		Grid: native.HSLAColor(grid),
	}
	for _, s := range series {
		c := s.Color
		if c == (native.Vec4{}) {
			c = CurrentColorScheme.Progress.Fill
		}
		plot.Series = append(plot.Series, chartRun{Values: s.Values, Color: native.HSLAColor(c)})
	}
	scale := windowScale()
	wpx, hpx := int(math.Round(float64(w*scale))), int(math.Round(float64(h*scale)))
	key := figureKey("chart", plot, wpx, hpx, lw*scale)
	img := figureImage(key, func() *image.RGBA { return plot.raster(wpx, hpx, lw*scale) })
	native.NextAccessRole("img")
	if attrs.Label != "" {
		native.NextAccessLabel(attrs.Label)
	}
	native.AssignAccess()
	showFigure(key, img, native.Vec2{w, h})
}

// chartPlot is what Chart draws, with colours resolved, so the drawing is a
// pure function of it.
type chartPlot struct {
	Kind      ChartKind
	Min, Max  f32
	GridLines int
	Grid      color.NRGBA
	Series    []chartRun
}

type chartRun struct {
	Values []f32
	Color  color.NRGBA
}

// span is the value range the plot covers: Min and Max when either is set,
// otherwise the data's, widened to include zero for bars and to a unit range
// when every value is the same.
func (p chartPlot) span() (lo, hi f32) {
	if p.Min != 0 || p.Max != 0 {
		return p.Min, p.Max
	}
	first := true
	for _, s := range p.Series {
		for _, v := range s.Values {
			if first {
				lo, hi, first = v, v, false
			}
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	if p.Kind == ChartBars {
		lo, hi = min(lo, 0), max(hi, 0)
	}
	if hi == lo {
		lo, hi = lo-0.5, hi+0.5
	}
	return lo, hi
}

// y is the pixel row of value v on an h-pixel plot.
func (p chartPlot) y(v f32, h int) float32 {
	lo, hi := p.span()
	return float32(h) - (v-lo)/(hi-lo)*float32(h)
}

// raster draws the plot on a w x h pixel image, lines lw pixels wide.
func (p chartPlot) raster(w, h int, lw f32) *image.RGBA {
	img := newFigure(w, h)
	for i := 1; i <= p.GridLines; i++ {
		y := float32(h) * float32(i) / float32(p.GridLines+1)
		fillPolygon(img, [][2]float32{{0, y - 0.5}, {float32(w), y - 0.5}, {float32(w), y + 0.5}, {0, y + 0.5}}, p.Grid)
	}
	switch p.Kind {
	case ChartBars:
		p.bars(img, w, h)
	default:
		for _, s := range p.Series {
			p.line(img, s, w, h, lw)
		}
	}
	return img
}

// pointX is the pixel column of index i of n values across w pixels, inset by
// half a line so the ends are not clipped.
func pointX(i, n, w int, inset float32) float32 {
	if n <= 1 {
		return float32(w) / 2
	}
	return inset + (float32(w)-2*inset)*float32(i)/float32(n-1)
}

func (p chartPlot) line(img *image.RGBA, s chartRun, w, h int, lw f32) {
	n := len(s.Values)
	if n == 0 {
		return
	}
	pts := make([][2]float32, n)
	for i, v := range s.Values {
		pts[i] = [2]float32{pointX(i, n, w, lw/2), p.y(v, h)}
	}
	if p.Kind == ChartArea && n > 1 {
		under := s.Color
		under.A /= 4
		area := append([][2]float32{{pts[0][0], float32(h)}}, pts...)
		area = append(area, [2]float32{pts[n-1][0], float32(h)})
		fillPolygon(img, area, under)
	}
	if n == 1 {
		fillDisc(img, pts[0], lw, s.Color)
		return
	}
	for i := 1; i < n; i++ {
		strokeLine(img, pts[i-1], pts[i], lw, s.Color)
	}
}

// bars draws index i of every series in the i-th of n equal slots, each slot
// split among the series with a gap around the group.
func (p chartPlot) bars(img *image.RGBA, w, h int) {
	n := 0
	for _, s := range p.Series {
		n = max(n, len(s.Values))
	}
	if n == 0 || len(p.Series) == 0 {
		return
	}
	slot := float32(w) / float32(n)
	gap := slot / 5
	bw := (slot - gap) / float32(len(p.Series))
	zero := p.y(0, h)
	for si, s := range p.Series {
		for i, v := range s.Values {
			x0 := float32(i)*slot + gap/2 + float32(si)*bw
			y := p.y(v, h)
			top, bottom := min(y, zero), max(y, zero)
			fillPolygon(img, [][2]float32{{x0, top}, {x0 + bw, top}, {x0 + bw, bottom}, {x0, bottom}}, s.Color)
		}
	}
}
