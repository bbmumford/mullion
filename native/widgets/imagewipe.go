package widgets

import (
	"fmt"
	"image"
	"image/color"

	"github.com/bbmumford/mullion/native"
	"go.hasen.dev/generic"
)

// Default outline accents for ImageWipe (git-style: green = left/new, red = right/old).
var (
	ImageWipeLeftAccent  = native.Vec4{130, 55, 42, 1} // green
	ImageWipeRightAccent = native.Vec4{8, 70, 48, 1}   // red
	// ImageWipeDiffHighlight is a suggested high-visibility magenta tint
	// (set alpha yourself; 0 means off when used as DiffHighlightColor).
	ImageWipeDiffHighlight = native.Vec4{350, 80, 52, 1}
)

const imageWipeDefaultOutline = 6

// ImageWipeAttrs configures ImageWipe.
//
// Layout of the two images:
//   - RightImage is drawn full-frame (the side revealed when the slider is low).
//   - LeftImage is clipped to the left of the split (grows as OutSlider → 1).
//
// At OutSlider 0 the view is all RightImage; at 1 it is all LeftImage.
// Empty LeftLabel / RightLabel omit the corner tags. Zero accent colors use
// the current scheme. OutlineThickness 0 means the
// default (6); pass a negative value for no outline.
//
// Diff highlight (optional): a full-frame overlay of pixels that differ between
// LeftImage and RightImage, drawn above both images and below the wipe handle
// so it stays visible on both sides of the split. DiffHighlightColor is HSLA;
// its alpha is the overlay opacity (0 = off). Mask is precomputed when the
// source images or tint RGB change; only alpha is applied each frame via Trans.
type ImageWipeAttrs struct {
	LeftImage  native.ImageId
	RightImage native.ImageId
	OutSlider  *float32 // 0..1; written while the user drags

	LeftAccentColor  native.Vec4
	RightAccentColor native.Vec4
	OutlineThickness float32 // 0 → default 6; <0 → no outline

	LeftLabel  string
	RightLabel string

	// DiffHighlightColor tints differing pixels. Alpha is opacity (0 = no
	// highlight). Zero value means off (no default tint).
	DiffHighlightColor native.Vec4

	// MaxSize is an optional max box for the wipe plane (same rule as ImageView:
	// never enlarge). Displayed size is RestrictedSize of the image content
	// into this box. Zero width → GetContentWidth() (caller should pass a
	// real pane width from an Extrinsic parent). Zero height → no height cap.
	// If neither image has dimensions yet, a small placeholder is used.
	//
	// Callers that pre-bake bitmaps to MaxSize×WindowScale (filling the box)
	// get a 1:1 soft-render path when content size matches that bake.
	MaxSize native.Vec2
}

// ImageWipe draws a before/after wipe compare with a draggable vertical split.
// Drag anywhere on the image (or the center knob) to set *OutSlider.
func ImageWipe(attrs ImageWipeAttrs) {
	style := CurrentColorScheme.ImageWipe
	if attrs.LeftAccentColor != (native.Vec4{}) {
		style.Left = attrs.LeftAccentColor
		style.LeftText = native.ContrastingTextColor(style.Left)
	}
	if attrs.RightAccentColor != (native.Vec4{}) {
		style.Right = attrs.RightAccentColor
		style.RightText = native.ContrastingTextColor(style.Right)
	}
	ImageWipeStyled(attrs, style)
}

// ImageWipeStyled uses literal chrome colors; accent overrides in attrs are ignored.
func ImageWipeStyled(attrs ImageWipeAttrs, style ImageWipeStyle) {
	if attrs.OutSlider == nil {
		return
	}
	t := *attrs.OutSlider
	generic.Clamp(0, &t, 1)
	*attrs.OutSlider = t

	leftAccent := style.Left
	rightAccent := style.Right

	outline := attrs.OutlineThickness
	if outline == 0 {
		outline = imageWipeDefaultOutline
	}
	if outline < 0 {
		outline = 0
	}

	// Base = image pixels. Cap = MaxSize (width-only when MaxSize.y == 0).
	maxW, maxH := attrs.MaxSize[0], attrs.MaxSize[1]
	if maxW < 1 {
		if w := native.GetContentWidth(); w > 1 {
			maxW = w
		}
	}
	if maxW < 1 {
		maxW = 800
	}

	var viewW, viewH float32
	if content := imageWipeContentSize(attrs.LeftImage, attrs.RightImage); content[0] >= 1 && content[1] >= 1 {
		fit := native.RestrictedSize(content, native.Vec2{maxW, maxH})
		viewW, viewH = fit[0], fit[1]
	} else {
		viewW, viewH = 240, 160
	}

	native.Container(native.Attrs(
		native.FixSize(viewW, viewH), native.Clip, native.Focusable, native.NoAnimate,
		native.BackgroundVec(style.Background),
	), func() {
		// Whole surface is the hit target (same idea as ProcessSlider).
		native.PressAction()
		if native.IsActive() && !native.GetInputState().MouseFromTouch {
			origin := native.GetScreenRect().Origin
			x := native.GetInputState().MousePoint[0] - origin[0]
			nt := x / viewW
			generic.Clamp(0, &nt, 1)
			*attrs.OutSlider = nt
			t = nt
		}
		if native.IsTouched() {
			ids := native.TouchingIds(nil)
			if len(ids) > 0 {
				if ti, ok := native.TouchById(ids[0]); ok {
					origin := native.GetScreenRect().Origin
					x := ti.Pos[0] - origin[0]
					nt := x / viewW
					generic.Clamp(0, &nt, 1)
					*attrs.OutSlider = nt
					t = nt
				}
			}
		}

		// Bottom: full right (old / base).
		if attrs.RightImage != 0 {
			native.Container(native.Attrs(native.Float(0, 0), native.FixSize(viewW, viewH), native.NoAnimate, native.ClickThrough), func() {
				native.ImageView(attrs.RightImage, native.Vec2{viewW, viewH})
			})
		}

		// Top: left image clipped to [0, splitX).
		splitX := viewW * t
		if attrs.LeftImage != 0 && splitX > 0.5 {
			native.Container(native.Attrs(native.Float(0, 0), native.FixSize(splitX, viewH), native.Clip, native.NoAnimate, native.ClickThrough), func() {
				native.ImageView(attrs.LeftImage, native.Vec2{viewW, viewH})
			})
		}

		// Diff highlight: full frame, above both images, below the wipe chrome.
		// Not clipped by the split — marks where left and right disagree.
		// Alpha of DiffHighlightColor is opacity; RGB is the tint.
		hl := attrs.DiffHighlightColor[3]
		generic.Clamp(0, &hl, 1)
		if hl > 0.001 {
			tint := attrs.DiffHighlightColor
			tint[3] = 1 // bake opaque pixels; fade with Trans
			if hid := imageWipeDiffHighlight(attrs.LeftImage, attrs.RightImage, tint); hid != 0 {
				// Trans: 0 opaque, 1 invisible. Opacity hl → Trans(1-hl).
				native.Container(native.Attrs(
					native.Float(0, 0), native.FixSize(viewW, viewH),
					native.Trans(1-hl), native.NoAnimate, native.ClickThrough,
				), func() {
					native.ImageView(hid, native.Vec2{viewW, viewH})
				})
			}
		}

		// Soft grip lane + bar + knob (visual only; drag is on the parent).
		const barW float32 = 3
		const gripW float32 = 28
		barX := splitX - barW/2
		if barX < 0 {
			barX = 0
		}
		if barX > viewW-barW {
			barX = viewW - barW
		}
		native.Element(native.Attrs(
			native.Float(splitX-gripW/2, 0), native.FixSize(gripW, viewH),
			native.ClickThrough, native.NoAnimate,
			native.BackgroundVec(style.DividerShadow),
		))
		native.Element(native.Attrs(
			native.Float(barX, 0), native.FixSize(barW, viewH),
			native.ClickThrough, native.NoAnimate,
			native.BackgroundVec(style.Divider),
			native.BorderWidth(1), native.BorderColorVec(style.DividerBorder),
		))
		const knob float32 = 36
		knobY := (viewH - knob) / 2
		native.Container(native.Attrs(
			native.Float(splitX-knob/2, knobY), native.FixSize(knob, knob),
			native.Corners(knob/2), native.ClickThrough, native.NoAnimate, native.Center,
			native.BackgroundVec(style.Handle),
			native.BorderWidth(1), native.BorderColorVec(style.HandleBorder),
			native.BoxShadow(1),
		), func() {
			native.Element(native.Attrs(native.Float(knob*0.35, knob*0.28), native.FixSize(2, knob*0.44),
				native.BackgroundVec(style.Grip), native.ClickThrough, native.NoAnimate))
			native.Element(native.Attrs(native.Float(knob*0.58, knob*0.28), native.FixSize(2, knob*0.44),
				native.BackgroundVec(style.Grip), native.ClickThrough, native.NoAnimate))
		})

		// Split-colored outline: left of the wipe uses left accent, right uses right.
		if outline > 0 {
			imageWipeOutline(viewW, viewH, splitX, outline, leftAccent, rightAccent)
		}

		// Corner labels (optional).
		pad := outline + 6
		if pad < 8 {
			pad = 8
		}
		if attrs.LeftLabel != "" {
			imageWipeTag(attrs.LeftLabel, pad, pad, leftAccent, style.LeftText)
		}
		if attrs.RightLabel != "" {
			// Approximate right-edge placement; tag sizes itself to text.
			imageWipeTagRight(attrs.RightLabel, viewW, pad, rightAccent, style.RightText)
		}
	})
}

// imageWipeContentSize returns the pixel bounding box that covers both sides
// (max width × max height). Zero ImageId or unloaded images contribute nothing.
func imageWipeContentSize(left, right native.ImageId) native.Vec2 {
	var w, h float32
	for _, id := range []native.ImageId{left, right} {
		if id == 0 {
			continue
		}
		img := native.LookupImage(id)
		if img == nil {
			continue
		}
		iw, ih := float32(img.Width), float32(img.Height)
		if iw > w {
			w = iw
		}
		if ih > h {
			h = ih
		}
	}
	return native.Vec2{w, h}
}

// imageWipeDiffHighlight builds (or reuses) an image with DiffHighlightColor on
// differing pixels and full transparency elsewhere. Cached by source ids +
// generations + tint so opacity can change every frame without recomputing.
func imageWipeDiffHighlight(left, right native.ImageId, tint native.Vec4) native.ImageId {
	if left == 0 || right == 0 {
		return 0
	}
	la := native.LookupImage(left)
	ra := native.LookupImage(right)
	if la == nil || ra == nil || len(la.Pix) == 0 || len(ra.Pix) == 0 {
		return 0
	}
	// Alpha is applied at paint time; cache key is tint RGB only.
	key := fmt.Sprintf("imagewipe-hl/%d@%d/%d@%d/%.0f-%.0f-%.0f",
		left, la.Generation, right, ra.Generation, tint[0], tint[1], tint[2])
	// Fast path: already registered under this key.
	if id := native.GetImageId(key); id != 0 {
		if native.LookupImage(id) != nil {
			return id
		}
	}
	mask := buildDiffHighlightRGBA(&la.RGBA, &ra.RGBA, tint)
	if mask == nil {
		return 0
	}
	return native.UseImage(key, mask)
}

func buildDiffHighlightRGBA(a, b *image.RGBA, tintHSLA native.Vec4) *image.RGBA {
	if a == nil || b == nil {
		return nil
	}
	w := a.Bounds().Dx()
	h := a.Bounds().Dy()
	if bw := b.Bounds().Dx(); bw > w {
		w = bw
	}
	if bh := b.Bounds().Dy(); bh > h {
		h = bh
	}
	if w < 1 || h < 1 {
		return nil
	}
	nrgba := native.HSLAColor(tintHSLA)
	tr, tg, tb, ta := nrgba.R, nrgba.G, nrgba.B, nrgba.A
	if ta == 0 {
		ta = 255
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	aw, ah := a.Bounds().Dx(), a.Bounds().Dy()
	bw, bh := b.Bounds().Dx(), b.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			inA := x < aw && y < ah
			inB := x < bw && y < bh
			var ca, cb color.RGBA
			if inA {
				i := a.PixOffset(x, y)
				ca = color.RGBA{a.Pix[i], a.Pix[i+1], a.Pix[i+2], a.Pix[i+3]}
			}
			if inB {
				i := b.PixOffset(x, y)
				cb = color.RGBA{b.Pix[i], b.Pix[i+1], b.Pix[i+2], b.Pix[i+3]}
			}
			if !inA || !inB || ca != cb {
				i := out.PixOffset(x, y)
				out.Pix[i+0] = tr
				out.Pix[i+1] = tg
				out.Pix[i+2] = tb
				out.Pix[i+3] = ta
			}
			// else leave transparent zero
		}
	}
	return out
}

func imageWipeOutline(w, h, splitX, th float32, left, right native.Vec4) {
	// Clamp split into the interior so both colors can show when thickness is large.
	if splitX < 0 {
		splitX = 0
	}
	if splitX > w {
		splitX = w
	}
	// Left edge
	native.Element(native.Attrs(native.Float(0, 0), native.FixSize(th, h), native.ClickThrough, native.NoAnimate, native.BackgroundVec(left)))
	// Right edge
	native.Element(native.Attrs(native.Float(w-th, 0), native.FixSize(th, h), native.ClickThrough, native.NoAnimate, native.BackgroundVec(right)))
	// Top: left portion + right portion
	if splitX > 0 {
		lw := splitX
		if lw > w {
			lw = w
		}
		native.Element(native.Attrs(native.Float(0, 0), native.FixSize(lw, th), native.ClickThrough, native.NoAnimate, native.BackgroundVec(left)))
	}
	if splitX < w {
		native.Element(native.Attrs(native.Float(splitX, 0), native.FixSize(w-splitX, th), native.ClickThrough, native.NoAnimate, native.BackgroundVec(right)))
	}
	// Bottom
	if splitX > 0 {
		lw := splitX
		if lw > w {
			lw = w
		}
		native.Element(native.Attrs(native.Float(0, h-th), native.FixSize(lw, th), native.ClickThrough, native.NoAnimate, native.BackgroundVec(left)))
	}
	if splitX < w {
		native.Element(native.Attrs(native.Float(splitX, h-th), native.FixSize(w-splitX, th), native.ClickThrough, native.NoAnimate, native.BackgroundVec(right)))
	}
}

func imageWipeTag(text string, x, y float32, accent, fg native.Vec4) {
	bg := accent
	native.Container(native.Attrs(
		native.Float(x, y), native.Pad2(4, 6), native.Corners(4), native.ClickThrough, native.NoAnimate,
		native.BackgroundVec(bg),
	), func() {
		native.Label(text, native.FontSize(11), native.FontWeight(native.WeightBold), native.TextColorVec(fg))
	})
}

// imageWipeTagRight places a tag whose right edge sits near viewW - pad.
// Uses a float from the left with a temporary measure: we draw at an estimated
// x from the right by building the tag and accepting a slight overshoot when
// the label is very long (caller can shorten). For simplicity we float from
// the right via negative... Mullion Float is top-left based, so estimate width.
func imageWipeTagRight(text string, viewW, pad float32, accent, fg native.Vec4) {
	// Rough width from rune count; good enough for short corner tags.
	est := float32(len(text))*7 + 16
	x := viewW - pad - est
	if x < pad {
		x = pad
	}
	imageWipeTag(text, x, pad, accent, fg)
}
