package tray

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"

	xdraw "golang.org/x/image/draw"
)

// scaleIcon decodes a PNG and scales it to height pixels, its width following
// the image's proportions (at least one pixel), for the platforms that are
// handed pixels rather than an image they size themselves: the Win32 menu
// bitmap and the StatusNotifierItem menu's icon data. A height of zero, or the
// image's own height, returns the image at its own size.
func scaleIcon(data []byte, height int) (*image.NRGBA, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil, errors.New("tray: the icon has no pixels")
	}
	if height <= 0 || height == b.Dy() {
		out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(out, out.Bounds(), src, b.Min, draw.Src)
		return out, nil
	}
	width := max(1, (b.Dx()*height+b.Dy()/2)/b.Dy())
	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	xdraw.CatmullRom.Scale(out, out.Bounds(), src, b, xdraw.Src, nil)
	return out, nil
}

// scaledIconPNG is scaleIcon re-encoded as PNG, or the original bytes when no
// size is asked for or the image will not decode, so a size the platform
// cannot honour never loses the icon itself.
func scaledIconPNG(data []byte, height int) []byte {
	if height <= 0 {
		return data
	}
	img, err := scaleIcon(data, height)
	if err != nil {
		return data
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return data
	}
	return b.Bytes()
}

// premultipliedBGRA lays img out as the rows of a 32-bit top-down Win32 DIB:
// blue, green, red, alpha, each colour multiplied by alpha, which is what a
// menu draws an item bitmap's transparency from.
func premultipliedBGRA(img *image.NRGBA) []byte {
	b := img.Bounds()
	out := make([]byte, 0, b.Dx()*b.Dy()*4)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := img.Pix[(y-b.Min.Y)*img.Stride:]
		for x := 0; x < b.Dx(); x++ {
			r, g, bl, a := uint32(row[x*4]), uint32(row[x*4+1]), uint32(row[x*4+2]), uint32(row[x*4+3])
			out = append(out, byte((bl*a+127)/255), byte((g*a+127)/255), byte((r*a+127)/255), byte(a))
		}
	}
	return out
}
