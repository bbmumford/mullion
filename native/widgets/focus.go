package widgets

import "github.com/bbmumford/mullion/native"

// widgetFocusOutline uses the space around a small face for its focus cue.
func widgetFocusOutline(size native.Vec2, radius float32, color native.Vec4) {
	const outset float32 = 2
	size = native.Vec2Add(size, native.Vec2{2 * outset, 2 * outset})
	native.Container(native.Attrs(native.Float(-outset, -outset), native.FixSizeVec(size), native.NoClip, native.ClickThrough, native.NoAnimate), func() {
		widgetFocusBorder(size, radius+outset, color)
	})
}

// widgetFocusBorder paints a two-logical-point edge at half the supplied opacity.
// The stroke stays inside its bounds so it also fits clipped trays.
func widgetFocusBorder(size native.Vec2, radius float32, color native.Vec4) {
	if color[3] <= 0 || size[0] <= 0 || size[1] <= 0 {
		return
	}
	color[3] *= .5
	native.Element(native.Attrs(native.Float(0, 0), native.FixSizeVec(size), native.Corners(radius),
		native.BorderWidth(2), native.BorderColorVec(color), native.ClickThrough, native.NoAnimate))
}
