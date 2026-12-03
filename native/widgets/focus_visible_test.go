package widgets

import (
	"testing"

	"github.com/bbmumford/mullion/native"
)

// Exercise the real control paint and input paths across multiple frames.
func TestFocusIndicatorPaint(t *testing.T) {
	initFontsOnce.Do(native.InitFontSubsystem)
	oldScheme := CurrentColorScheme
	defer func() { CurrentColorScheme = oldScheme; native.ResetInputSession() }()
	CurrentColorScheme = LightColorScheme()
	ring := CurrentColorScheme.FocusRing
	checked := false
	value := float32(50)
	choice := "one"
	text := "edit"
	for _, tc := range []struct {
		name    string
		view    func()
		key     native.KeyCode
		editing bool
	}{
		{"button", func() { Button(NoIcon, "Button") }, native.KeySpace, false},
		{"checkbox", func() { CheckBox(&checked, "Check") }, native.KeySpace, false},
		{"slider", func() { Slider(&value, SliderAttrs{Min: 0, Max: 100, Step: 1}) }, native.KeyRight, false},
		{"segment", func() {
			SegmentedControl(&choice, func() {
				native.NextAccessName("control")
				SegmentedCell("One", "one")
				SegmentedCell("Two", "two")
			})
		}, native.KeyRight, false},
		{"text", func() { TextInput(&text) }, native.KeyRight, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			native.ResetInputSession()
			native.GetHost().WindowSize = native.Vec2{400, 150}
			scope := new(int)
			view := func() {
				native.ModAttrs(native.NoAnimate)
				native.ContainerWithKey(scope, native.Attrs(native.Pad(12)), func() {
					if tc.name != "segment" {
						native.NextAccessName("control")
					}
					tc.view()
				})
			}
			var out native.FrameOutputData
			frame := func() { out = native.RunFrameFn(view) }
			for range 4 {
				frame()
			}
			n, ok := native.QueryContainer("control")
			if !ok {
				t.Fatal("missing control")
			}
			bounds := n.Bounds
			checkPaint := func(want bool) {
				t.Helper()
				edge := ring
				if !tc.editing {
					edge[3] *= .5
				}
				found := false
				for _, s := range out.Surfaces {
					if s.Stroke > 0 && s.Color1 == edge {
						found = true
						if !tc.editing && s.Stroke != 2 {
							t.Fatal("focus edge is not two logical points")
						}
					}
				}
				if found != want {
					t.Fatalf("focus paint=%v, want %v", found, want)
				}
				if after, _ := native.QueryContainer("control"); after.Bounds != bounds {
					t.Fatal("focus indicator changes control geometry")
				}
			}
			click := func() {
				native.GetInputState().MousePoint = native.Vec2Add(bounds.Origin, native.Vec2Mul(bounds.Size, .5))
				native.GetFrameInput().Mouse = native.MouseClick
				frame()
				native.GetFrameInput().Mouse = native.MouseRelease
				frame()
				frame()
			}
			click()
			if !native.IdHasFocus(n.Container) {
				t.Fatal("click loses actual keyboard focus")
			}
			checkPaint(tc.editing)
			native.GetFrameInput().Key = tc.key
			frame()
			frame()
			checkPaint(true)
			click()
			checkPaint(tc.editing)
			native.GetFrameInput().Key = native.KeyTab
			frame()
			frame()
			checkPaint(true)
			native.GetFrameInput().Motion = native.Vec2{1, 0}
			frame()
			checkPaint(true)
			click()
			native.GetFrameInput().AccessAction = native.AccessAction{ID: n.ID, Kind: native.AccessFocus}
			frame()
			frame()
			checkPaint(true)
		})
	}
}
