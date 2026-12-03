package widgets

import (
	"testing"

	"github.com/bbmumford/mullion/native"
)

// TestTextInputFocusedRender: an input must survive gaining focus and being
// typed into. Regression for the ModAttrs-after-children panic: the input
// draws decoration child elements, and the focused-restyle ModAttrs must
// stay ahead of them — which no headless snapshot verifies, because nothing
// ever focuses an input in a snapshot.
func TestTextInputFocusedRender(t *testing.T) {
	initFontsOnce.Do(native.InitFontSubsystem)
	native.ResetInputSession()

	var buf string
	attrs := DefaultTextInputAttrs()
	attrs.NoAutoFocus = true
	view := func() {
		native.Container(native.Attrs(native.Pad(20)), func() {
			TextInputExt(&buf, attrs)
		})
	}

	scope := new(int)
	inside := native.Vec2{60, 40} // well within the input's min size + padding
	runSemFrame(scope, semFrameInput{mouse: offscreen}, view)
	runSemFrame(scope, semFrameInput{mouse: inside, action: native.MouseClick}, view)
	runSemFrame(scope, semFrameInput{mouse: inside, action: native.MouseRelease}, view)
	// the frame after focus is where the ModAttrs ordering bug lived
	runSemFrame(scope, semFrameInput{mouse: inside}, view)
	if !native.GetHost().WantsKeyboard {
		t.Fatal("focused TextInput must assert GetHost().WantsKeyboard for the frame")
	}
	runSemFrame(scope, semFrameInput{mouse: inside, text: "hello"}, view)
	if buf != "hello" {
		t.Fatalf("typed text did not land in the buffer: %q", buf)
	}
	// Click far away and release so the field loses focus; next idle frame
	// must not keep requesting a keyboard.
	runSemFrame(scope, semFrameInput{mouse: offscreen, action: native.MouseClick}, view)
	runSemFrame(scope, semFrameInput{mouse: offscreen, action: native.MouseRelease}, view)
	runSemFrame(scope, semFrameInput{mouse: offscreen}, view)
	if native.GetHost().WantsKeyboard {
		t.Fatal("unfocused TextInput must not leave GetHost().WantsKeyboard set")
	}
}

func TestTabLeavesTextInputWithoutWidgetCall(t *testing.T) {
	initFontsOnce.Do(native.InitFontSubsystem)
	native.ResetInputSession()
	native.GetHost().WindowSize = native.Vec2{400, 200}

	var buf string
	var other native.ContainerId
	attrs := DefaultTextInputAttrs()
	attrs.FixedWidth = true
	view := func() {
		native.Container(native.Attrs(native.Pad(20), native.Gap(8)), func() {
			TextInputExt(&buf, attrs)
			other = native.Container(native.Attrs(native.Focusable, native.FixSize(40, 20)), func() {})
		})
	}

	native.RunFrameFn(view) // AutoFocus requests the field
	native.RunFrameFn(view) // field holds focus
	if native.IdHasFocus(other) {
		t.Fatal("setup: the trailing control must not start focused")
	}

	native.GetFrameInput().Key = native.KeyTab
	native.RunFrameFn(view)
	native.RunFrameFn(view)
	if !native.IdHasFocus(other) {
		t.Fatal("Tab should leave the text field for the next Focusable")
	}
}
