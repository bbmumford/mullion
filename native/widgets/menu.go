package widgets

import (
	"github.com/bbmumford/mullion/native"
)

func _popupShadow(a *native.AttrSet) {
	a.Blur = 6
	a.Alpha = 0.12
	a.Offset[1] = 2
}

var MenuIcon = TypArrowSortedDown

// MenuButton renders a button that opens a dropdown menu, built by fn, when
// clicked or when Space/Enter is pressed while the trigger is focused. The
// menu closes when one of its items is chosen, the user clicks away, Escape
// is pressed, or Tab moves to the next control.
// NextButton properties configure its trigger. A disabled trigger closes its menu.
//
// Typeahead filtering is opt-in: call MenuFilterQuery (or MenuFilterMatches)
// inside fn. Menus that never call it have no filter field and do not capture
// typing. See MenuFilterQuery.
//
// Up/Down move a keyboard selection (nothing is selected until Down, or
// until Down opens the menu). Enter or Space activates the selection.
// Escape clears the query (filterable) then closes. Tab walks Focusable
// contents (spliced after the trigger); leaving the popup closes it.
func MenuButton(icon IconGlyph, label string, fn func()) {
	attrs := takeButtonAttrs()
	attrs.Icon = icon
	menuButtonExt(label, attrs, DefaultButtonLook(), fn)
}

// CtrlMenuButton renders a menu with compact control-button chrome.
func CtrlMenuButton(icon IconGlyph, label string, fn func()) {
	attrs := takeButtonAttrs()
	attrs.Icon = icon
	menuButtonExt(label, attrs, DefaultCtrlButtonLook(), fn)
}

// ClosePopupPanel closes the popup or menu currently being built, from inside
// its own builder — e.g. from a menu item's handler that should dismiss the menu.
func ClosePopupPanel() {
	if menuStateForUI().trigger != nil {
		*menuStateForUI().trigger = false
	}
}

// menuFilterSession is live only while an open MenuButton is building its
// item list. MenuFilterQuery / MenuItem write through it.
type menuFilterSession struct {
	query     *string
	wants     *bool
	selected  *int // keyboard highlight among visible MenuItems this frame
	itemCount *int // incremented by each MenuItem while the session is live
	composing bool // filter field IME active — suppress Enter-to-activate
}

// MenuFilterQuery returns the typeahead query for the open menu and opts that
// menu into filtering. Call inside a MenuButton builder when the list is long
// enough to search. If the builder never calls it, the menu has no filter UI
// and typing is not captured.
//
// Empty query means "show everything". Pair with fuzzyMatch or
// MenuFilterMatches to hide non-matching MenuItems.
//
// The filter strip is shown when the committed query is non-empty or when
// ProcessTextInput reports IME composition (TextInputState.Composing) —
// so Japanese preedit reveals the field before the first commit.
func MenuFilterQuery() string {
	if menuStateForUI().filter == nil || menuStateForUI().filter.query == nil {
		return ""
	}
	if menuStateForUI().filter.wants != nil {
		*menuStateForUI().filter.wants = true
	}
	return *menuStateForUI().filter.query
}

// MenuFilterMatches reports whether label matches the current menu filter
// (empty query matches all). Opts the menu into filtering like MenuFilterQuery.
func MenuFilterMatches(label string) bool {
	q := MenuFilterQuery()
	if q == "" {
		return true
	}
	return fuzzyMatch(q, label) >= 0
}

// MenuButtonExt renders a menu whose trigger uses the supplied button
// look. The menu behavior and contents are otherwise identical to MenuButton.
// attrs replaces and clears pending NextButton properties in full.
func MenuButtonExt(label string, attrs ButtonAttrs, look ButtonLook, fn func()) {
	nextButtonAttrs = ButtonAttrs{}
	menuButtonExt(label, attrs, look, fn)
}

func menuButtonExt(label string, attrs ButtonAttrs, look ButtonLook, fn func()) {
	MenuButtonStyled(label, attrs, look, resolveButtonStyle(attrs), CurrentColorScheme.FocusRing, fn)
}

// MenuButtonStyled uses explicit paint and focus colors for the menu trigger.
// It follows ButtonStyled's attribute and pending-property rules. Popup surfaces
// and the widgets built by fn use their own styling.
func MenuButtonStyled(label string, attrs ButtonAttrs, look ButtonLook, style ButtonStyle, focusRing native.Vec4, fn func()) {
	nextButtonAttrs = ButtonAttrs{}
	native.Container(native.Attrs(), func() {
		native.NextAccessRole("menu")
		native.NextAccessDisabled(attrs.Disabled)
		native.AssignAccess()
		type MenuState struct {
			open   bool
			btnId  native.ContainerId
			menuId native.ContainerId
			// wantsFilter is sticky for this open session once MenuFilterQuery runs.
			wantsFilter bool
			filterQuery string
			// composing is set by the filter field after ProcessTextInput.
			composing bool
			// Keyboard selection among visible MenuItems.
			// -1 means no keyboard selection (default until the user presses Down).
			selected        int
			lastFilterQuery string
			itemCount       int // last frame's count; for clamp
		}
		var state = native.Use[MenuState]("menu-state")
		if ButtonStyled(label, attrs, look, style, focusRing) {
			key := native.GetFrameInput().Key
			// While open, Space/Enter belong to the item list (activate the
			// highlight). A pointer click on the trigger still toggles.
			if state.open && (key == native.KeyEnter || key == native.KeySpace) {
				// leave open
			} else {
				state.open = !state.open
				if state.open {
					// Fresh query/selection each open. Keep wantsFilter sticky so a
					// menu that already opted in still has its filter field on the
					// first frame (no one-frame lag before typing works).
					state.filterQuery = ""
					state.composing = false
					state.selected = -1
					state.lastFilterQuery = ""
					state.itemCount = 0
				}
			}
		}

		state.btnId = native.GetLastId()
		if attrs.Disabled {
			state.open = false
		}
		if !attrs.Disabled && !state.open && native.IdHasFocus(state.btnId) && native.GetFrameInput().Key == native.KeyDown {
			native.ShowFocusIndicator()
			state.open = true
			state.filterQuery = ""
			state.composing = false
			state.selected = 0
			state.lastFilterQuery = ""
			state.itemCount = 0
			native.GetFrameInput().Key = native.KeyCodeNone
		}

		if state.open && menuStateForUI().pressed {
			menuStateForUI().pressed = false
			state.open = false
			native.FocusImmediateOn(state.btnId)
			if menuStateForUI().keyboard {
				native.ShowFocusIndicator()
			}
			menuStateForUI().keyboard = false
		}

		if !state.open {
			state.filterQuery = ""
			state.composing = false
			state.selected = -1
			state.lastFilterQuery = ""
			state.itemCount = 0
			// wantsFilter stays true once this MenuButton has ever filtered.
		}

		if state.open {

			var _prevTrigger = menuStateForUI().trigger
			menuStateForUI().trigger = &state.open
			defer func() {
				menuStateForUI().trigger = _prevTrigger
			}()

			native.Popup(func() {
				// A long menu must never extend past the window: cap its
				// height to the viewport (small margin for the drop shadow)
				// and scroll the items inside. Short menus size intrinsically
				// as before — the cap only engages on overflow.
				maxH := native.GetHost().WindowSize[1] - 8
				native.ContainerWithKey("action-menu", native.Attrs(native.MinWidth(100), native.MaxWidth(600), native.MaxHeight(maxH),
					native.Corners(4), native.Pad2(6, 0), native.Gap(2), native.Clip, native.NoAnimate, native.BackgroundVec(CurrentColorScheme.Menu.Surface.Background), native.AmendTextStyle(native.TextColorVec(CurrentColorScheme.Menu.Surface.Text)), native.BorderWidth(1), native.BorderColorVec(CurrentColorScheme.Menu.Surface.Border), _popupShadow,
					native.TabAfter(state.btnId)), func() {
					native.ModAttrs(native.FloatVec(_getPositionRelativeTo(state.btnId)))
					state.menuId = native.CurrentId()

					// Filter field first when this open session has opted in
					// (sticky wantsFilter). First frame before any
					// MenuFilterQuery: no field — appears next frame.
					if state.wantsFilter {
						const fs f32 = 12
						pad := native.N4(fs / 2)
						// Show strip when there is committed text or IME preedit.
						// ProcessTextInput runs first so same-frame typing can show.
						show := state.filterQuery != "" || state.composing
						var fieldAttrs native.AttrSet
						if show {
							fieldAttrs = native.Attrs(native.Expand, native.Focusable, native.Clip, native.Corners(2),
								native.PadVec(pad),
								native.BackgroundVec(CurrentColorScheme.TextInput.Background),
								native.BorderWidth(1), native.BorderColorVec(CurrentColorScheme.TextInput.Border),
								native.MinHeight(fs+pad[native.PAD_TOP]+pad[native.PAD_BOTTOM]))
						} else {
							// Invisible sink: zero height, not a tab stop.
							fieldAttrs = native.Attrs(native.Expand, native.Clip, native.MaxHeight(0), native.MinHeight(0))
						}
						native.ContainerWithKey("menu-filter", fieldAttrs, func() {
							// AutoFocus only runs on FirstRender; after the menu
							// has been opened once the filter identity often
							// still has prev data, so AutoFocus never re-fires
							// and typing/arrows do nothing. Steal focus every
							// frame while this filterable menu is open (same
							// idea as keeping the filter box focused in
							// FileSelector). Skip on Tab so prologue cycling
							// is not overwritten.
							if native.GetFrameInput().Key != native.KeyTab {
								native.Focus()
							}

							cfg := TextInputConfig{
								FontSize:          fs,
								Padding:           pad,
								MaxLines:          1,
								NoAutoFocus:       true, // Focus() above owns it
								NoUpDownLineEdges: true, // Up/Down navigate the list
							}.withDefaults()
							if !show {
								cfg.Padding = native.N4(0)
							}
							cfg = TextInputConfigWithStyle(cfg, CurrentColorScheme.TextInput)
							st := ProcessTextInput(&state.filterQuery, cfg)
							state.composing = st.Composing
							showNow := state.filterQuery != "" || st.Composing
							if showNow {
								DrawTextInputPlain(st, cfg)
							}
						})
						if state.filterQuery != "" || state.composing {
							native.Element(native.Attrs(native.Expand, native.FixHeight(1), native.BackgroundVec(CurrentColorScheme.Menu.Separator)))
						}

						// Reset keyboard selection when the query changes
						// (nothing selected until Down — avoids a forced first-item highlight).
						if state.filterQuery != state.lastFilterQuery {
							state.selected = -1
							state.lastFilterQuery = state.filterQuery
						}
					}

					native.ScrollOnInput()
					ScrollBars()

					itemCount := 0
					prev := menuStateForUI().filter
					menuStateForUI().filter = &menuFilterSession{
						query:     &state.filterQuery,
						wants:     &state.wantsFilter,
						selected:  &state.selected,
						itemCount: &itemCount,
						composing: state.composing,
					}
					fn()
					menuStateForUI().filter = prev
					state.itemCount = itemCount

					if itemCount == 0 {
						state.selected = -1
					} else if state.selected >= itemCount {
						state.selected = itemCount - 1
					} else if state.selected < -1 {
						state.selected = -1
					}

					// Skip list keys while IME is composing (Enter commits composition).
					if !state.composing {
						switch native.GetFrameInput().Key {
						case native.KeyDown:
							if itemCount > 0 {
								if state.selected < 0 {
									state.selected = 0
								} else if state.selected+1 < itemCount {
									state.selected++
								}
							}
							native.GetFrameInput().Key = native.KeyCodeNone
						case native.KeyUp:
							if state.selected > 0 {
								state.selected--
							} else if state.selected == 0 {
								state.selected = -1
							}
							native.GetFrameInput().Key = native.KeyCodeNone
						case native.KeyEscape:
							if state.filterQuery != "" || state.composing {
								state.filterQuery = ""
								state.composing = false
								state.selected = -1
								state.lastFilterQuery = ""
							} else {
								state.open = false
								native.FocusImmediateOn(state.btnId)
								native.ShowFocusIndicator()
							}
							native.GetFrameInput().Key = native.KeyCodeNone
						}
						// Enter/Space: handled in MenuItem while building (selected match).
					}
				})
			})
		}

		// do this after handling the open menu so that clicks inside the menu can still register!
		if !native.IdIsHovered(state.btnId) && !native.IdIsHovered(state.menuId) && native.GetFrameInput().Mouse.Has(native.MouseClick) { // click outside!
			state.open = false
		}
		if state.open && state.menuId != nil && native.FocusedId() != nil &&
			!native.IdHasFocus(state.btnId) && !native.IdHasFocusWithin(state.menuId) {
			state.open = false
		}
	})
}

func _getPositionRelativeTo(anchorId native.ContainerId) native.Vec2 {
	targetRect := native.GetResolvedRectOf(anchorId)

	// naive: place it at the bottom of the target!
	const sp = 4
	var pos = targetRect.Origin
	pos[1] += targetRect.Size[1] + sp

	var selfSize = native.GetResolvedSize()
	if pos[0]+selfSize[0] > native.GetHost().WindowSize[0] {
		pos[0] = native.GetHost().WindowSize[0] - selfSize[0] - sp
	}
	if pos[1]+selfSize[1] > native.GetHost().WindowSize[1] {
		pos[1] = native.GetHost().WindowSize[1] - selfSize[1] - sp
	}

	pos[0] = max(0, pos[0])
	pos[1] = max(0, pos[1])

	return pos
}

// MenuSeparator draws a thin horizontal divider between menu items.
func MenuSeparator() { MenuSeparatorStyled(CurrentColorScheme.Menu.Separator) }

// MenuSeparatorStyled draws a separator with a literal color.
func MenuSeparatorStyled(color native.Vec4) {
	native.Container(native.Attrs(native.Expand, native.Pad2(4, 10)), func() {
		native.Element(native.Attrs(native.BackgroundVec(color), native.MinSize(1, 1), native.Expand))
	})
}

// MenuItem renders a clickable menu row with an optional leading icon (pass
// NoIcon for none) and returns true on the frame it is chosen.
func MenuItem(icon IconGlyph, label string) bool {
	return MenuItemExt(label, ButtonAttrs{Icon: icon})
}

// MenuItemExt is MenuItem configured by ButtonAttrs (icon, disabled state,
// accent). Interaction uses ProcessButtonEvents — same building block as
// custom buttons and ButtonExt, with menu-row chrome instead of the
// elevated face.
//
// Each MenuItem takes part in keyboard selection while the parent menu is
// open: the selected row is highlighted, and Enter or Space activates it
// (unless IME composition is active on the filter field). Menu rows are
// not tab stops — arrows move the selection; Tab dismisses the menu.
func MenuItemExt(label string, attrs ButtonAttrs) bool {
	style := CurrentColorScheme.Menu
	if attrs.Accent != (native.Vec4{}) {
		style.Hovered.Background = attrs.Accent
		style.Hovered.Text = native.ContrastingTextColor(attrs.Accent)
		style.Pressed = style.Hovered
	}
	return MenuItemStyled(label, attrs, style)
}

// MenuItemStyled supplies literal item states. Accent and Type are ignored.
func MenuItemStyled(label string, attrs ButtonAttrs, style MenuStyle) bool {
	var action bool
	var keyboardAction bool

	// Keyboard selection index (stable order of MenuItem calls this frame).
	kbSelected := false
	if menuStateForUI().filter != nil && menuStateForUI().filter.itemCount != nil {
		itemIdx := *menuStateForUI().filter.itemCount
		*menuStateForUI().filter.itemCount++
		if menuStateForUI().filter.selected != nil && *menuStateForUI().filter.selected == itemIdx {
			kbSelected = true
		}
		// Enter/Space activate the keyboard-selected row (previous-frame
		// selection index; Up/Down are applied after the item list each frame).
		if kbSelected && !menuStateForUI().filter.composing {
			switch native.GetFrameInput().Key {
			case native.KeyEnter, native.KeySpace:
				action = true
				keyboardAction = true
				native.GetFrameInput().Key = native.KeyCodeNone
			}
		}
	}

	native.Container(native.Attrs(native.Row, native.Expand, native.CrossAlign(native.AlignMiddle), native.BackgroundVec(style.Normal.Background), native.Pad2(4, 8), native.Gap(12)), func() {
		st := ProcessButtonEvents(attrs.Disabled)
		native.NextAccessRole("menuitem")
		native.NextAccessDisabled(attrs.Disabled)
		native.AssignAccess()
		// Rows are arrow-activated, not tab stops.
		native.ModAttrs(func(a *native.AttrSet) { a.Focusable = false })
		if st.Clicked {
			action = true
			keyboardAction = st.FocusVisible
		}

		paint := style.Normal
		switch {
		case attrs.Disabled:
			paint = style.Disabled
		case st.Active:
			paint = style.Pressed
		case st.Hovered || kbSelected:
			paint = style.Hovered
		}
		native.ModAttrs(native.BackgroundVec(paint.Background))
		textColor := paint.Text

		if attrs.Icon.Rune != 0 {
			Icon(attrs.Icon, native.TextColor(textColor[0], textColor[1], textColor[2], textColor[3]))
		}
		native.Label(label, native.FontSize(12), native.TextColor(textColor[0], textColor[1], textColor[2], textColor[3]))
	})
	if attrs.Disabled {
		action = false
	}
	if action {
		menuStateForUI().pressed = true
		menuStateForUI().keyboard = keyboardAction
	}
	return action
}

// PopupPanel shows a floating panel, built by fn and styled by a, anchored to
// anchorId while *toggle is true. It closes (setting *toggle to false) when the
// user clicks outside it or presses Escape (unless fn already consumed the
// key). anchorId is typically the ContainerId of the control that toggles it.
func PopupPanel(toggle *bool, anchorId native.ContainerId, a native.AttrSet, fn func()) {
	PopupPanelStyled(toggle, anchorId, a, CurrentColorScheme.Menu.Surface, fn)
}

// PopupPanelStyled supplies literal popup surface colors; fn owns its child styling.
func PopupPanelStyled(toggle *bool, anchorId native.ContainerId, a native.AttrSet, style SurfaceColors, fn func()) {
	if *toggle {
		var _prevTrigger = menuStateForUI().trigger
		menuStateForUI().trigger = toggle
		defer func() {
			menuStateForUI().trigger = _prevTrigger
		}()
		var selfId native.ContainerId
		native.Popup(func() {
			native.Container(native.AttrsWith(a, native.BackgroundVec(style.Background), native.AmendTextStyle(native.TextColorVec(style.Text)), native.BorderWidth(1), native.BorderColorVec(style.Border), _popupShadow, native.Clip, native.NoAnimate, native.TabAfter(anchorId)), func() {
				native.ModAttrs(native.FloatVec(_getPositionRelativeTo(anchorId)))
				selfId = native.CurrentId()
				fn()
			})

			// After fn so inner content can consume Escape (e.g. a nested
			// field). Same idea as Modal.
			if native.GetFrameInput().Key == native.KeyEscape {
				*toggle = false
				native.FocusImmediateOn(anchorId)
				native.ShowFocusIndicator()
				native.GetFrameInput().Key = native.KeyCodeNone
			}

			// do this after handling the open menu so that clicks inside the
			// menu can still register, but inside the popup call so that the
			// selfid has been set

			if !native.IdIsHovered(anchorId) && !native.IdIsHovered(selfId) && native.GetFrameInput().Mouse.Has(native.MouseClick) { // click outside!
				*toggle = false
			}
			if *toggle && selfId != nil && native.FocusedId() != nil &&
				!native.IdHasFocus(anchorId) && !native.IdHasFocusWithin(selfId) {
				*toggle = false
			}
		})

	}
}

type menuState struct {
	pressed, keyboard bool
	trigger           *bool
	filter            *menuFilterSession
}

func menuStateForUI() *menuState { return native.LocalState[menuState]("widgets.menu") }
