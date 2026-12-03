package widgets

import (
	"slices"
	"strings"
	"testing"

	"github.com/bbmumford/mullion/native"
)

func TestAccessibleFormSnapshot(t *testing.T) {
	initFontsOnce.Do(native.InitFontSubsystem)
	native.ResetInputSession()
	native.GetHost().WindowSize = native.Vec2{600, 500}
	native.GetInputState().MousePoint = offscreen
	checked := true
	volume := float32(40)
	password := "private-password"
	spoken := "Save document"
	show := true
	scope := new(int)
	view := func() {
		native.ModAttrs(native.NoAnimate)
		native.ContainerWithKey(scope, native.Attrs(native.Pad(12), native.Gap(8)), func() {
			native.NextAccessName("form")
			native.NextAccessRole("group")
			native.AssignAccess()
			native.Label("Preferences")
			if show {
				native.ContainerWithKey("save-slot", native.Attrs(), func() {
					native.NextAccessName("save")
					native.NextAccessLabel(spoken)
					Button(NoIcon, "Save")
				})
			}
			native.NextAccessName("check")
			CheckBox(&checked, "Enable sound")
			native.NextAccessName("volume")
			native.NextAccessLabel("Volume")
			Slider(&volume, SliderAttrs{Min: 0, Max: 100, Step: 10})
			native.NextAccessName("disabled")
			ButtonExt("Unavailable", ButtonAttrs{Disabled: true}, DefaultButtonLook())
			native.NextAccessName("password")
			PasswordInput(&password)
		})
	}
	var out native.FrameOutputData
	for range 4 {
		out = native.RunFrameFn(view)
	}
	before := slices.Clone(out.Access)
	if out.AccessChanged {
		t.Fatal("settled snapshot keeps changing")
	}
	save, _ := native.QueryContainer("save")
	form, _ := native.QueryContainer("form")
	if save.Label != spoken || save.ParentID != form.ID || save.Bounds.Size[0] <= 0 {
		t.Fatalf("button semantics: %+v", save)
	}
	check, _ := native.QueryContainer("check")
	if check.Label != "Enable sound" || !check.Checked {
		t.Fatalf("checkbox semantics: %+v", check)
	}
	slider, _ := native.QueryContainer("volume")
	if !slider.Numeric || slider.Number != 40 || slider.Min != 0 || slider.Max != 100 || slider.Step != 10 {
		t.Fatalf("slider semantics: %+v", slider)
	}
	disabled, _ := native.QueryContainer("disabled")
	if !disabled.Disabled || disabled.Focusable {
		t.Fatalf("disabled semantics: %+v", disabled)
	}
	secure, _ := native.QueryContainer("password")
	if !secure.Protected || !secure.Editable || secure.Value != "" {
		t.Fatalf("protected semantics: %+v", secure)
	}
	var static []string
	for _, n := range out.Access {
		if strings.Contains(n.Value+n.Label, password) {
			t.Fatal("password in exported snapshot")
		}
		if n.Role == "statictext" {
			static = append(static, n.Label)
		}
	}
	if !slices.Equal(static, []string{"Preferences"}) {
		t.Fatalf("static text duplicates control labels: %q", static)
	}
	if reply := native.HandleInputCommand("show password"); strings.Contains(reply, password) {
		t.Fatal("password in drive output")
	}
	oldHash := out.SurfacesHash
	spoken = "Store document"
	out = native.RunFrameFn(view)
	if !out.AccessChanged || out.SurfacesHash != oldHash {
		t.Fatal("spoken-label-only change must publish without changing paint")
	}
	after, _ := native.QueryContainer("save")
	if after.ID != save.ID || before[2].Label != "Save document" {
		t.Fatal("unstable identity or retained snapshot")
	}
	native.FocusImmediateOn(save.Container)
	out = native.RunFrameFn(view)
	var focused []uint64
	for _, n := range out.Access {
		if n.KeyboardFocused {
			focused = append(focused, n.ID)
		}
	}
	if !slices.Equal(focused, []uint64{save.ID}) {
		t.Fatalf("exact focus: %v", focused)
	}
	show = false
	out = native.RunFrameFn(view)
	for _, n := range out.Access {
		if n.ID == save.ID {
			t.Fatal("removed button in snapshot")
		}
	}
}

func TestAccessibleFormActions(t *testing.T) {
	initFontsOnce.Do(native.InitFontSubsystem)
	native.ResetInputSession()
	native.GetHost().WindowSize = native.Vec2{500, 400}
	scope := new(int)
	checked := false
	volume := float32(40)
	clicks, builds := 0, 0
	disabled, show := false, true
	view := func() {
		builds++
		native.ModAttrs(native.NoAnimate)
		native.ContainerWithKey(scope, native.Attrs(native.Pad(12), native.Gap(8)), func() {
			if show {
				native.ContainerWithKey("save-slot", native.Attrs(), func() {
					native.NextAccessName("save")
					if ButtonExt("Save", ButtonAttrs{Disabled: disabled}, DefaultButtonLook()) {
						clicks++
					}
				})
			}
			native.NextAccessName("check")
			CheckBox(&checked, "Sound")
			native.NextAccessName("volume")
			Slider(&volume, SliderAttrs{Min: 0, Max: 100, Step: 10})
			if clicks > 0 {
				native.ContainerWithKey("result", native.Attrs(native.FixSize(100, 20)), func() { _ = native.GetResolvedSize(); native.Label("Saved") })
			}
		})
	}
	for range 3 {
		native.RunFrameFn(view)
	}
	save, _ := native.QueryContainer("save")
	check, _ := native.QueryContainer("check")
	slider, _ := native.QueryContainer("volume")
	if save.Actions != native.AccessPress|native.AccessFocus || slider.Actions != native.AccessFocus|native.AccessIncrement|native.AccessDecrement|native.AccessSetValue {
		t.Fatalf("unsupported advertised actions: button=%v slider=%v", save.Actions, slider.Actions)
	}
	send := func(id uint64, kind native.AccessActionKind, value float32) {
		native.GetFrameInput().AccessAction = native.AccessAction{ID: id, Kind: kind, Value: value}
		native.RunFrameFn(view)
	}
	beforeBuilds := builds
	send(save.ID, native.AccessPress, 0)
	if builds-beforeBuilds < 2 {
		t.Fatal("test requires a settling frame")
	}
	native.RunFrameFn(view)
	if clicks != 1 {
		t.Fatalf("press repeats across settle/idle: %d", clicks)
	}
	send(check.ID, native.AccessPress, 0)
	native.RunFrameFn(view)
	if !checked {
		t.Fatal("checkbox did not toggle exactly once")
	}
	send(slider.ID, native.AccessIncrement, 0)
	if volume != 50 {
		t.Fatalf("increment: %g", volume)
	}
	send(slider.ID, native.AccessDecrement, 0)
	if volume != 40 {
		t.Fatalf("decrement: %g", volume)
	}
	send(slider.ID, native.AccessSetValue, 67)
	if volume != 70 {
		t.Fatalf("set-value bypassed step: %g", volume)
	}
	send(slider.ID, native.AccessSetValue, 500)
	if volume != 100 {
		t.Fatalf("set-value bypassed clamp: %g", volume)
	}
	send(slider.ID, native.AccessFocus, 0)
	if !native.IdHasFocus(slider.Container) {
		t.Fatal("targeted focus missing")
	}
	disabled = true
	// The request comes from the enabled snapshot; current disabled state wins.
	send(save.ID, native.AccessPress, 0)
	if clicks != 1 {
		t.Fatal("disabled button activated")
	}
	show = false
	native.RunFrameFn(view)
	send(save.ID, native.AccessPress, 0)
	send(^uint64(0), native.AccessPress, 0)
	if clicks != 1 {
		t.Fatal("removed/unknown button activated")
	}
	send(check.ID, native.AccessPress|native.AccessFocus, 0)
	if !checked {
		t.Fatal("multi-action request accepted")
	}
}
