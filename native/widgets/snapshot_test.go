package widgets

// Full-UI snapshot tests for widget compositions; see native.Snapshot for
// the harness and conventions (UPDATE_SNAPSHOTS=1, .actual.png on mismatch).

import (
	"fmt"
	"testing"

	"github.com/bbmumford/mullion/native"
)

func checkSnap(t *testing.T, r native.SnapResult) {
	t.Helper()
	switch {
	case r.Status == native.SnapSkip:
		t.Skip(r.Reason)
	case r.Err != nil:
		t.Fatal(r.Err)
	case r.Status == native.SnapMismatch:
		t.Errorf("render does not match snapshot %s; wrote %s", native.SnapAbsPath(r.Golden), native.SnapAbsPath(r.Actual))
	case r.Status == native.SnapCreated:
		t.Logf("created snapshot %s; review it and commit it", native.SnapAbsPath(r.Golden))
	}
}

// --- the widget gallery ---

type galleryRow struct {
	Name string
	Size int64
	Hits int
}

// deterministic pseudo-data: enough rows to overflow the viewport so the
// table's virtualization and scrollbar render
var galleryRows = func() []*galleryRow {
	words := []string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel"}
	pkgs := []string{"runtime", "widgets", "mullion", "main"}
	out := make([]*galleryRow, 0, 40)
	for i := 0; i < 40; i++ {
		out = append(out, &galleryRow{
			Name: fmt.Sprintf("%s.%s%02d", pkgs[i%len(pkgs)], words[i%len(words)], i),
			Size: int64(i*i*137 + 42),
			Hits: (i * 31) % 97,
		})
	}
	return out
}()

func galleryColumns() []TableColumn[*galleryRow] {
	return []TableColumn[*galleryRow]{
		{
			Label: "Name",
			Cell:  func(r *galleryRow) { native.Label(r.Name) },
			Less:  func(a, b *galleryRow) bool { return a.Name < b.Name },
		},
		{
			Label: "Size", Width: 90, DefaultDesc: true,
			Cell: func(r *galleryRow) { native.Label(fmt.Sprintf("%d", r.Size)) },
			Less: func(a, b *galleryRow) bool { return a.Size < b.Size },
		},
		{
			Label: "Hits", Width: 70, DefaultDesc: true,
			Cell: func(r *galleryRow) { native.Label(fmt.Sprintf("%d", r.Hits)) },
			Less: func(a, b *galleryRow) bool { return a.Hits < b.Hits },
		},
	}
}

var (
	galleryCheckOn  = true
	galleryCheckOff = false
	galleryOption   = "b"
	gallerySlider   = float32(0.6)
	galleryInput    = "hello 世界"
)

// widgetGallery is a static composition exercising the widget set: buttons
// (incl. disabled), checkboxes, option buttons, a slider, a text input
// (auto-focused: focused styling + caret render), labels in several styles
// and scripts, and a sortable virtualized Table with a scrollbar.
func widgetGallery() {
	native.Container(native.Attrs(native.Row, native.Viewport, native.Background(0, 0, 98, 1)), func() {
		native.Container(native.Attrs(native.FixWidth(300), native.Expand, native.Clip, native.Pad(14), native.Gap(10), native.Background(0, 0, 94, 1)), func() {
			native.Label("Widget Gallery", native.FontWeight(native.WeightBold), native.FontSize(16))
			native.Label("mixed 日本語 and English 123", native.FontSize(12))
			native.Label("subtle italic caption", native.FontStyle(native.StyleItalic), native.FontSize(11), native.TextColor(0, 0, 45, 1))

			NextButtonType(ButtonPrimary)
			Button(NoIcon, "Primary Button")
			native.Container(native.Attrs(native.Row, native.Gap(8)), func() {
				CtrlButton(NoIcon, "Ctrl Button", true)
				CtrlButton(NoIcon, "Disabled", false)
			})

			CheckBox(&galleryCheckOn, "Enabled option")
			CheckBox(&galleryCheckOff, "Disabled option")
			OptionGroup(&galleryOption, func() {
				native.ModAttrs(native.Gap(10))
				OptionButton("Choice A", "a")
				OptionButton("Choice B", "b")
			})

			Slider(&gallerySlider, SliderAttrs{Min: 0, Max: 1, Width: 200})
			TextInput(&galleryInput)
		})

		native.Container(native.Attrs(native.Grow(1), native.Expand, native.Clip), func() {
			Table(nil, 28, galleryColumns(), galleryRows, func(r *galleryRow) any { return r }, 2)
		})
	})
}

func TestSnapshotWidgetGallery(t *testing.T) {
	checkSnap(t, native.Snapshot(t.Name(), "widget_gallery", 900, 640, widgetGallery))
}

// Pins that the bundled icon fonts (Microns + Typicons) are registered for
// headless renders: a regression turns every glyph below into a missing-glyph
// box. Covers both families through Icon and a Button icon.
func TestSnapshotIconGlyphs(t *testing.T) {
	checkSnap(t, native.Snapshot(t.Name(), "icon_glyphs", 340, 90, func() {
		native.Container(native.Attrs(native.Row, native.Viewport, native.CrossMid, native.Pad(16), native.Gap(14), native.Background(0, 0, 98, 1)), func() {
			Icon(TypArrowUpThick, native.FontSize(24))
			Icon(SymRefresh, native.FontSize(24))
			Button(SymCopy, "Copy")
		})
	}))
}

func TestSnapshotWrappedTextSelection(t *testing.T) {
	checkSnap(t, native.Snapshot(t.Name(), "wrapped_text_selection", 260, 110, func() {
		native.Container(native.Attrs(native.Pad(12), native.Background(0, 0, 98, 1)), func() {
			attrs := native.DefaultTextStyle()
			attrs.FontSize = 14
			shaped := native.ShapeTextMax("alpha beta gamma delta epsilon", attrs, 150)
			native.Container(native.Attrs(native.MaxWidth(150)), func() {
				native.ShapedTextLayout(shaped, attrs, 6, 24)
			})
		})
	}))
}

func TestSnapshotTextEditorSelectionAndTabs(t *testing.T) {
	var doc TextDocument
	doc.SetText("//\tdive\t\thome screen\n//\tdive --open\tbrowse and edit\n\n" +
		"a\tvalue\nabc\tvalue\nabcd\t\tvalue\nabאבcd\tvalue\n\t日本語\tvalue")
	doc.SetSelection(LinePos{0, 2}, LinePos{6, 3})
	checkSnap(t, native.Snapshot(t.Name(), "text_editor_selection_tabs", 680, 260, func() {
		TextEditor(&doc, native.FontSize(16))
	}))
}

func snapshotTextInputIMEState(t *testing.T, name string, committed string, composition string) {
	t.Helper()
	checkSnap(t, native.Snapshot(t.Name(), name, 320, 70, func() {
		native.Container(native.Attrs(native.Pad(14), native.Background(0, 0, 98, 1)), func() {
			buf := committed
			native.GetInputState().Composition = composition
			native.GetInputState().CompositionSel = [2]int{0, len([]rune(composition))}
			activeTextInput().cursor = len([]rune(committed))
			activeTextInput().anchor = activeTextInput().cursor

			attrs := DefaultTextInputAttrs()
			attrs.MinWidth = 260
			TextInputExt(&buf, attrs)
		})
	}))
}

func TestSnapshotTextInputIMEState1(t *testing.T) {
	snapshotTextInputIMEState(t, "textinput_ime_state1_hiragana", "日本語での", "にゅうりょ")
}

func TestSnapshotTextInputIMEState2(t *testing.T) {
	snapshotTextInputIMEState(t, "textinput_ime_state2_converted", "日本語での", "入力")
}

func TestSnapshotTextInputIMEState3(t *testing.T) {
	snapshotTextInputIMEState(t, "textinput_ime_state3_committed", "日本語での入力", "")
}
