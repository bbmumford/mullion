//go:build darwin

package tray

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/bbmumford/mullion/internal/tray/darwin"
)

// nsAttribute reads attribute name of an attributed string's first character.
func nsAttribute(str objc.ID, name string) objc.ID {
	key := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), name)
	return objc.Send[objc.ID](str, objc.RegisterName("attribute:atIndex:effectiveRange:"), key, uint(0), uintptr(0))
}

func TestMenuItemImageTakesTheAskedSizeAndTheTitleItsStyle(t *testing.T) {
	var failures []string
	fail := func(f string, a ...any) { failures = append(failures, fmt.Sprintf(f, a...)) }
	wideIcon := pngOf(t, 40, 20, color.NRGBA{0, 0, 255, 255})
	onMain(func() {
		tr, ok := NewPlatformTray(&Callbacks{}).(*darwinTray)
		if !ok {
			fail("NewPlatformTray is not the darwin tray")
			return
		}
		if err := tr.Create(); err != nil {
			fail("Create: %v", err)
			return
		}
		defer tr.Destroy()
		menu := NewMenu()
		wide := menu.AddWithIcon("wide", wideIcon, func() {})
		wide.IconSize = 16
		wide.Style = TextStyle{Color: color.NRGBA{255, 0, 0, 255}, HasColor: true, Bold: true}
		plain := menu.AddWithIcon("plain", wideIcon, func() {})
		italic := menu.Add("italic", func() {})
		italic.Style = TextStyle{Italic: true}
		if err := tr.SetMenu(menu); err != nil {
			fail("SetMenu: %v", err)
			return
		}
		size := func(item *MenuItem) darwin.NSSize {
			img := objc.ID(tr.nsItems[item.ID()]).Send(objc.RegisterName("image"))
			if img == 0 {
				return darwin.NSSize{}
			}
			return objc.Send[darwin.NSSize](img, objc.RegisterName("size"))
		}
		if s := size(wide); s.Width != 32 || s.Height != 16 {
			fail("a 40x20 icon asked for at 16 points is %vx%v, want 32x16", s.Width, s.Height)
		}
		if s := size(plain); s.Width != 22 || s.Height != 22 {
			fail("an icon asked for at no size is %vx%v, want the 22-point row square", s.Width, s.Height)
		}
		manager := objc.ID(objc.GetClass("NSFontManager")).Send(objc.RegisterName("sharedFontManager"))
		traits := func(item *MenuItem) (uint, bool) {
			title := objc.ID(tr.nsItems[item.ID()]).Send(objc.RegisterName("attributedTitle"))
			font := nsAttribute(title, "NSFont")
			if font == 0 {
				return 0, false
			}
			return objc.Send[uint](manager, objc.RegisterName("traitsOfFont:"), font), true
		}
		if got, ok := traits(wide); !ok || got&nsBoldFontMask == 0 {
			fail("the bold item's title font traits are %#x (font found %v), want bold", got, ok)
		}
		if got, ok := traits(italic); !ok || got&nsItalicFontMask == 0 || got&nsBoldFontMask != 0 {
			fail("the italic item's title font traits are %#x (font found %v), want italic and not bold", got, ok)
		}
		title := objc.ID(tr.nsItems[wide.ID()]).Send(objc.RegisterName("attributedTitle"))
		c := nsAttribute(title, "NSColor")
		if c == 0 {
			fail("the styled item's title has no colour")
			return
		}
		srgb := objc.ID(objc.GetClass("NSColorSpace")).Send(objc.RegisterName("sRGBColorSpace"))
		c = c.Send(objc.RegisterName("colorUsingColorSpace:"), srgb)
		r := objc.Send[float64](c, objc.RegisterName("redComponent"))
		b := objc.Send[float64](c, objc.RegisterName("blueComponent"))
		if math.Abs(r-1) > 0.01 || math.Abs(b) > 0.01 {
			fail("the styled item's title colour is red %.3f blue %.3f, want pure red", r, b)
		}
		plainTitle := objc.ID(tr.nsItems[plain.ID()]).Send(objc.RegisterName("attributedTitle"))
		if nsAttribute(plainTitle, "NSColor") != 0 {
			fail("an item with no style was given a colour")
		}
	})
	for _, f := range failures {
		t.Error(f)
	}
}
