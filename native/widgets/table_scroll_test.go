package widgets

import (
	"testing"

	"github.com/bbmumford/mullion/native"
)

func TestTableScrollOffsetPerOwner(t *testing.T) {
	initFontsOnce.Do(native.InitFontSubsystem)
	native.ResetInputSession()

	scope := new(int)
	rows := make([]int, 80)
	for i := range rows {
		rows[i] = i
	}
	cols := []TableColumn[int]{
		{Label: "N", Cell: func(n int) { native.Label("x") }},
	}

	var a, b f32
	a = 400
	owner := &a

	frame := func() {
		native.GetHost().WindowSize = native.Vec2{400, 240}
		native.RunFrameFn(func() {
			native.ModAttrs(func(attrs *native.AttrSet) { attrs.Animations = 0 })
			native.ContainerWithKey(scope, native.Attrs(native.Viewport, native.FixSize(400, 240)), func() {
				TableExt(nil, TableAttrs[int]{
					RowHeight:    20,
					ScrollOffset: owner,
				}, cols, rows, func(n int) any { return n })
			})
		})
	}

	for range 8 {
		frame()
	}
	if native.Absf32(a-400) > 2 {
		t.Fatalf("owner A restore: scroll=%.1f want 400", a)
	}

	owner = &b
	for range 8 {
		frame()
	}
	if native.Absf32(b) > 2 {
		t.Fatalf("owner B should start at 0, got %.1f", b)
	}
	if native.Absf32(a-400) > 2 {
		t.Fatalf("owner A slot changed while B was showing: %.1f", a)
	}

	owner = &a
	for range 8 {
		frame()
	}
	if native.Absf32(a-400) > 2 {
		t.Fatalf("back to A: scroll=%.1f want 400", a)
	}
}
