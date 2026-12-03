package widgets

import (
	"fmt"
	"testing"

	"github.com/bbmumford/mullion/native"
)

func TestStockWidgetsStampAccess(t *testing.T) {
	initFontsOnce.Do(native.InitFontSubsystem)
	native.ResetInputSession()
	native.GetHost().WindowSize = native.Vec2{600, 400}

	on := true
	choice := 1
	buf := "hello"
	sw := false
	vol := float32(0.25)
	scope := new(int)
	view := func() {
		native.ContainerWithKey(scope, native.Attrs(native.Gap(8), native.Pad(8)), func() {
			native.NextAccessName("save")
			Button(NoIcon, "Save")
			native.NextAccessName("ts")
			CheckBox(&on, "Show timestamps")
			native.NextAccessName("search")
			TextInput(&buf)
			native.NextAccessName("opts")
			OptionGroup(&choice, func() {
				native.NextAccessName("opt_a")
				OptionButton("A", 1)
				native.NextAccessName("opt_b")
				OptionButton("B", 2)
			})
			native.NextAccessName("pwr")
			ToggleSwitch(&sw)
			native.NextAccessName("open")
			MenuItem(NoIcon, "Open")
			native.NextAccessName("vol")
			Slider(&vol, SliderAttrs{Min: 0, Max: 1})
			native.NextAccessName("load")
			ProgressBarExt(0.4, ProgressBarAttrs{})
			native.NextAccessName("view")
			SegmentedControl(&choice, func() {
				native.NextAccessName("seg_a")
				SegmentedCell("A", 1)
				native.NextAccessName("seg_b")
				SegmentedCell("B", 2)
			})
			native.NextAccessName("file")
			MenuButton(NoIcon, "File", func() {})
			native.NextAccessName("dir")
			DirectoryBrowse(&buf)
			native.NextAccessName("find")
			FileSelector(FileSelectorAttrs{Width: 200, MaxRows: 2})
		})
	}
	native.RunFrameFn(view)

	btn, ok := native.QueryContainer("save")
	if !ok || btn.Role != "button" {
		t.Fatalf("button: %+v ok=%v", btn, ok)
	}
	cb, ok := native.QueryContainer("ts")
	if !ok || cb.Role != "checkbox" || !cb.Checked {
		t.Fatalf("checkbox: %+v ok=%v", cb, ok)
	}
	tf, ok := native.QueryContainer("search")
	if !ok || tf.Role != "text" || tf.Value != "hello" {
		t.Fatalf("text: %+v ok=%v", tf, ok)
	}
	og, ok := native.QueryContainer("opts")
	if !ok || og.Role != "radiogroup" {
		t.Fatalf("option group: %+v ok=%v", og, ok)
	}
	ra, ok := native.QueryContainer("opt_a")
	if !ok || ra.Role != "radio" || !ra.Checked {
		t.Fatalf("radio a: %+v ok=%v", ra, ok)
	}
	rb, ok := native.QueryContainer("opt_b")
	if !ok || rb.Role != "radio" || rb.Checked {
		t.Fatalf("radio b: %+v ok=%v", rb, ok)
	}
	tg, ok := native.QueryContainer("pwr")
	if !ok || tg.Role != "switch" || tg.Checked {
		t.Fatalf("switch: %+v ok=%v", tg, ok)
	}
	mi, ok := native.QueryContainer("open")
	if !ok || mi.Role != "menuitem" {
		t.Fatalf("menuitem: %+v ok=%v", mi, ok)
	}
	sl, ok := native.QueryContainer("vol")
	if !ok || sl.Role != "slider" || sl.Value != "0.25" {
		t.Fatalf("slider: %+v ok=%v", sl, ok)
	}
	pb, ok := native.QueryContainer("load")
	if !ok || pb.Role != "progressbar" || pb.Value != "0.4" {
		t.Fatalf("progressbar: %+v ok=%v", pb, ok)
	}
	vg, ok := native.QueryContainer("view")
	if !ok || vg.Role != "radiogroup" {
		t.Fatalf("segmented group: %+v ok=%v", vg, ok)
	}
	sa, ok := native.QueryContainer("seg_a")
	if !ok || sa.Role != "radio" || !sa.Checked {
		t.Fatalf("seg a: %+v ok=%v", sa, ok)
	}
	mb, ok := native.QueryContainer("file")
	if !ok || mb.Role != "menu" {
		t.Fatalf("menu: %+v ok=%v", mb, ok)
	}
	dir, ok := native.QueryContainer("dir")
	if !ok || dir.Role != "group" {
		t.Fatalf("directory browse: %+v ok=%v", dir, ok)
	}
	fs, ok := native.QueryContainer("find")
	if !ok || fs.Role != "group" {
		t.Fatalf("file selector: %+v ok=%v", fs, ok)
	}
}

func TestInputCommandClickCheckbox(t *testing.T) {
	initFontsOnce.Do(native.InitFontSubsystem)
	native.ResetInputSession()
	native.GetHost().WindowSize = native.Vec2{600, 400}

	on := false
	scope := new(int)
	view := func() {
		native.ContainerWithKey(scope, native.Attrs(native.Pad(8)), func() {
			native.NextAccessName("ts")
			CheckBox(&on, "Show")
		})
	}
	native.RunFrameFn(view)
	n, ok := native.QueryContainer("ts")
	if !ok {
		t.Fatal("no ts")
	}
	cx := n.Rect.Origin[0] + n.Rect.Size[0]/2
	cy := n.Rect.Origin[1] + n.Rect.Size[1]/2
	if native.HandleInputCommand(fmt.Sprintf("move %g %g", cx, cy)) != "" {
		t.Fatal("move")
	}
	native.RunFrameFn(view)
	if native.HandleInputCommand("mouse_down") != "" {
		t.Fatal("mouse_down")
	}
	native.RunFrameFn(view)
	if native.HandleInputCommand("mouse_up") != "" {
		t.Fatal("mouse_up")
	}
	native.RunFrameFn(view)
	if !on {
		t.Fatal("checkbox did not toggle")
	}
}
