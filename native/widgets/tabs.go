package widgets

import "github.com/bbmumford/mullion/native"

// TabStyle supplies literal colors for flat tabs and their strip.
type TabStyle struct {
	Surface, Hovered, Selected SurfaceColors
	FocusRing                  native.Vec4
	ScrollBar                  ScrollBarStyle
}

// TabStyleForScheme uses canvas for the strip and panel for the active tab.
func TabStyleForScheme(s ColorScheme) TabStyle {
	return TabStyle{Surface: s.Surfaces.Canvas, Hovered: s.List.Hovered, Selected: s.Surfaces.Panel, FocusRing: s.FocusRing, ScrollBar: s.ScrollBar}
}

// TabStrip lays out horizontally scrollable tabs and an optional fixed trailing
// control. Call TabItem in tabs; trailing can hold a new-tab button. The application
// owns tab order, selection, and close requests.
func TabStrip(tabs, trailing func()) {
	TabStripStyled(tabs, trailing, TabStyleForScheme(CurrentColorScheme))
}

// TabStripStyled renders a tab strip using literal supplied colors.
func TabStripStyled(tabs, trailing func(), style TabStyle) {
	native.Container(native.Attrs(native.Row, native.Expand, native.FixHeight(32), native.BackgroundVec(style.Surface.Background), native.AmendTextStyle(native.TextColorVec(style.Surface.Text))), func() {
		native.Container(native.Attrs(native.Row, native.Grow(1), native.Extrinsic, native.Clip, native.Expand), func() {
			native.ScrollOnInput()
			ScrollBarStyled(ScrollBarAttrs{}, style.ScrollBar)
			native.Container(native.Attrs(native.Row), tabs)
		})
		if trailing != nil {
			native.Container(native.Attrs(native.Row, native.CrossMid, native.Expand, native.Pad2(0, 10)), trailing)
		}
	})
	native.Element(native.Attrs(native.Expand, native.FixHeight(1), native.BackgroundVec(style.Selected.Border)))
}

// TabItem renders a flat tab with an active underline and returns true when pressed.
// content appends optional details or TabCloseButton after the label. Defer
// removing a closed tab until after the loop that renders the strip.
func TabItem(key any, label string, selected bool, content func()) bool {
	return TabItemStyled(key, label, selected, content, TabStyleForScheme(CurrentColorScheme))
}

// TabItemStyled renders a tab using literal supplied colors.
func TabItemStyled(key any, label string, selected bool, content func(), style TabStyle) (clicked bool) {
	native.ContainerWithKey(key, native.Attrs(native.Row, native.CrossMid, native.Gap(10), native.Pad2(0, 12), native.FixHeight(32), native.BackgroundVec(style.Surface.Background), native.AmendTextStyle(native.TextColorVec(style.Surface.Text))), func() {
		native.NextAccessRole("tab")
		native.NextAccessChecked(selected)
		native.AssignAccess()
		st := ProcessButtonEvents(false)
		clicked = st.Clicked
		if st.Hovered {
			native.ModAttrs(native.BackgroundVec(style.Hovered.Background), native.AmendTextStyle(native.TextColorVec(style.Hovered.Text)))
		}
		if st.FocusVisible {
			native.ModAttrs(native.BorderWidth(1), native.BorderColorVec(style.FocusRing))
		}
		if selected {
			native.ModAttrs(native.BackgroundVec(style.Selected.Background), native.AmendTextStyle(native.TextColorVec(style.Selected.Text)))
			native.Element(native.Attrs(native.Float(0, 30), native.FixSize(native.GetResolvedWidth(), 2), native.BackgroundVec(style.FocusRing)))
		}
		native.Container(native.Attrs(native.MaxWidth(180), native.Clip), func() {
			weight := native.WeightNormal
			if selected {
				weight = native.WeightBold
			}
			native.Label(label, native.FontWeight(weight))
		})
		if content != nil {
			content()
		}
	})
	return clicked
}

// TabCloseButton is the compact mouse- and keyboard-accessible close control
// for a tab. It consumes pending accessibility attributes like other buttons.
func TabCloseButton() bool {
	return TabCloseButtonStyled(TabStyleForScheme(CurrentColorScheme))
}

// TabCloseButtonStyled renders a close control using literal supplied colors.
func TabCloseButtonStyled(style TabStyle) (clicked bool) {
	native.Container(native.Attrs(native.Pad(3), native.Corners(3)), func() {
		native.NextAccessRole("button")
		native.NextAccessLabel("Close tab")
		native.AssignAccess()
		st := ProcessButtonEvents(false)
		clicked = st.Clicked
		color := style.Surface.Text
		if st.Hovered || st.FocusVisible {
			native.ModAttrs(native.BackgroundVec(style.Hovered.Background))
			color = style.Hovered.Text
		}
		Icon(TypTimes, native.FontSize(10), native.TextColorVec(color))
	})
	return clicked
}
