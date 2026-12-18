//go:build darwin

package web

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego/objc"
)

var resWindowStyle atomic.Value // string

// windowStyleScenario opens a WebView window with every window option and one
// with none, and reads back what AppKit was told: the style mask, the level,
// the collection behaviour, whether a borderless window may become key, and a
// MoveTo read back through Position.
func windowStyleScenario() string {
	var problems []string
	check := func(ok bool, f string, a ...any) {
		if !ok {
			problems = append(problems, fmt.Sprintf(f, a...))
		}
	}
	styled, err := NewWithOptions(Options{Undecorated: true, Overlay: true, Quiet: true, Centered: true})
	if err != nil {
		return "new error: " + err.Error()
	}
	defer styled.Destroy()
	styled.SetSize(320, 200, HintNone)
	plain, err := NewWithOptions(Options{})
	if err != nil {
		return "new error: " + err.Error()
	}
	defer plain.Destroy()
	plain.SetSize(320, 200, HintNone)

	sw, pw := objc.ID(uintptr(styled.Window())), objc.ID(uintptr(plain.Window()))
	mask := func(win objc.ID) uint { return objc.Send[uint](win, sel("styleMask")) }
	check(mask(sw) == nsWindowStyleMaskResizable, "undecorated style mask %#x, want only resizable (%#x)", mask(sw), nsWindowStyleMaskResizable)
	check(mask(pw)&nsWindowStyleMaskTitled != 0, "a window with no options lost its title bar: mask %#x", mask(pw))
	level := func(win objc.ID) int { return objc.Send[int](win, sel("level")) }
	check(level(sw) == nsFloatingWindowLevel, "overlay window level %d, want %d", level(sw), nsFloatingWindowLevel)
	check(level(pw) == 0, "a window with no options has level %d, want 0", level(pw))
	behaviour := objc.Send[uint](sw, sel("collectionBehavior"))
	want := uint(nsWindowCollectionBehaviorCanJoinAllSpaces | nsWindowCollectionBehaviorStationary | nsWindowCollectionBehaviorFullScreenAuxiliary)
	check(behaviour&want == want, "overlay collection behaviour %#x, want %#x set", behaviour, want)
	check(objc.Send[bool](sw, sel("canBecomeKeyWindow")), "a borderless window refuses key status, so its page cannot type")
	check(!objc.Send[bool](sw, sel("hidesOnDeactivate")), "an overlay hides when the application deactivates")

	if err := styled.MoveTo(120, 640); err != nil {
		check(false, "MoveTo: %v", err)
	}
	x, y, ok := styled.Position()
	check(ok && x == 120 && y == 640, "after MoveTo(120, 640) Position reads %d, %d (%v)", x, y, ok)
	if err := styled.MoveTo(300, 500); err != nil {
		check(false, "second MoveTo: %v", err)
	}
	x, y, ok = styled.Position()
	check(ok && x == 300 && y == 500, "after MoveTo(300, 500) Position reads %d, %d (%v)", x, y, ok)
	if len(problems) > 0 {
		return strings.Join(problems, "; ")
	}
	return "window-style-ok"
}

func TestWebViewWindowTakesItsStyleAndMoves(t *testing.T) {
	got, _ := resWindowStyle.Load().(string)
	requireGUI(t, got)
	if got != "window-style-ok" {
		t.Fatal(got)
	}
}
