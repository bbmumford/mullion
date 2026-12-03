package widgets

import (
	"slices"
	"testing"

	"github.com/bbmumford/mullion/native"
)

// decodeEditKeys is pure, so key bindings are pinned as tables — no
// fonts, frames, or focus. Both primary-modifier mappings (Cmd on mac,
// Ctrl elsewhere) are exercised regardless of the host platform.

func TestDecodeEditKeys(t *testing.T) {
	cases := []struct {
		name     string
		key      native.KeyCode
		mods     native.Modifiers
		text     string
		primary  native.Modifiers
		noUpDown bool
		vertical bool
		newlines bool
		want     []_EditCommand
	}{
		// char motion and deletion
		{name: "left", key: native.KeyLeft, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveLeft}}},
		{name: "shift+right extends", key: native.KeyRight, mods: native.ModShift, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveRight, Extend: true}}},
		{name: "backspace", key: native.KeyDeleteBackward, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditDeleteBackward}}},
		{name: "forward delete", key: native.KeyDeleteForward, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditDeleteForward}}},
		{name: "typed text", key: native.KeyA, text: "a", primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditInsert, Text: "a"}}},
		{name: "typed text is sanitized as single-line", key: native.KeyCodeNone, text: "a\nb\tc", primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditInsert, Text: "a b c"}}},
		{name: "empty sanitized text emits no insert", key: native.KeyCodeNone, text: "\x00\x7f", primary: native.ModCmd,
			want: nil},

		// word granularity: Option everywhere, Ctrl where Ctrl is primary
		{name: "opt+left = word left", key: native.KeyLeft, mods: native.ModAlt, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveWordLeft}}},
		{name: "opt+shift+right extends by word", key: native.KeyRight, mods: native.ModAlt | native.ModShift, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveWordRight, Extend: true}}},
		{name: "ctrl+left = word left (non-mac)", key: native.KeyLeft, mods: native.ModCtrl, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditMoveWordLeft}}},
		{name: "opt+backspace = delete word", key: native.KeyDeleteBackward, mods: native.ModAlt, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditDeleteWordBackward}}},
		{name: "ctrl+backspace = delete word (non-mac)", key: native.KeyDeleteBackward, mods: native.ModCtrl, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditDeleteWordBackward}}},
		{name: "opt+forward-delete = delete word forward", key: native.KeyDeleteForward, mods: native.ModAlt, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditDeleteWordForward}}},

		// line edges: Cmd+arrows on mac, Home/End everywhere
		// (mac laptops send Home/End for fn+Left/Right)
		{name: "cmd+left = line start (mac)", key: native.KeyLeft, mods: native.ModCmd, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveLineStart}}},
		{name: "cmd+shift+right extends to line end", key: native.KeyRight, mods: native.ModCmd | native.ModShift, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveLineEnd, Extend: true}}},
		{name: "home", key: native.KeyHome, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveLineStart}}},
		{name: "shift+end extends", key: native.KeyEnd, mods: native.ModShift, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveLineEnd, Extend: true}}},
		{name: "ctrl+home = document start (non-mac)", key: native.KeyHome, mods: native.ModCtrl, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditMoveTo, Pos: 0}}},
		{name: "ctrl+shift+home extends to document start (non-mac)", key: native.KeyHome, mods: native.ModCtrl | native.ModShift, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditMoveTo, Pos: 0, Extend: true}}},
		{name: "ctrl+end = document end (non-mac)", key: native.KeyEnd, mods: native.ModCtrl, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditMoveTo, Pos: int(^uint(0) >> 1)}}},
		{name: "ctrl+shift+end extends to document end (non-mac)", key: native.KeyEnd, mods: native.ModCtrl | native.ModShift, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditMoveTo, Pos: int(^uint(0) >> 1), Extend: true}}},
		{name: "cmd+backspace = delete to line start (mac)", key: native.KeyDeleteBackward, mods: native.ModCmd, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditDeleteToLineStart}}},

		// up/down are line edges unless the widget reserves them
		{name: "up = line start", key: native.KeyUp, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveLineStart}}},
		{name: "shift+down extends to end", key: native.KeyDown, mods: native.ModShift, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditMoveLineEnd, Extend: true}}},
		{name: "up reserved for the app", key: native.KeyUp, primary: native.ModCmd, noUpDown: true,
			want: nil},

		// multiline opts: Up/Down are geometry commands, and primary
		// Up/Down target document edges with MoveTo.
		{name: "vertical up", key: native.KeyUp, primary: native.ModCmd, vertical: true,
			want: []_EditCommand{{Op: _EditMoveUp}}},
		{name: "vertical shift+down extends", key: native.KeyDown, mods: native.ModShift, primary: native.ModCmd, vertical: true,
			want: []_EditCommand{{Op: _EditMoveDown, Extend: true}}},
		{name: "cmd+up = document start", key: native.KeyUp, mods: native.ModCmd, primary: native.ModCmd, vertical: true,
			want: []_EditCommand{{Op: _EditMoveTo, Pos: 0}}},
		{name: "cmd+shift+down extends to document end", key: native.KeyDown, mods: native.ModCmd | native.ModShift, primary: native.ModCmd, vertical: true,
			want: []_EditCommand{{Op: _EditMoveTo, Pos: int(^uint(0) >> 1), Extend: true}}},

		// chords outside the rule do nothing (no char-step fallback)
		{name: "cmd+alt+left is nothing", key: native.KeyLeft, mods: native.ModCmd | native.ModAlt, primary: native.ModCmd,
			want: nil},
		{name: "ctrl+left on mac is nothing", key: native.KeyLeft, mods: native.ModCtrl, primary: native.ModCmd,
			want: nil},

		// undo/redo
		{name: "cmd+z undoes", key: native.KeyZ, mods: native.ModCmd, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditUndo}}},
		{name: "cmd+shift+z redoes", key: native.KeyZ, mods: native.ModCmd | native.ModShift, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditRedo}}},
		{name: "ctrl+z undoes (non-mac)", key: native.KeyZ, mods: native.ModCtrl, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditUndo}}},
		{name: "ctrl+y redoes (non-mac)", key: native.KeyY, mods: native.ModCtrl, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditRedo}}},
		{name: "ctrl+shift+z redoes (non-mac)", key: native.KeyZ, mods: native.ModCtrl | native.ModShift, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditRedo}}},
		{name: "cmd+y is nothing on mac", key: native.KeyY, mods: native.ModCmd, primary: native.ModCmd,
			want: nil},

		// clipboard combos: primary modifier, exactly
		{name: "cmd+v pastes", key: native.KeyV, mods: native.ModCmd, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditPaste}}},
		{name: "cmd+c copies", key: native.KeyC, mods: native.ModCmd, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditCopy}}},
		{name: "cmd+x cuts", key: native.KeyX, mods: native.ModCmd, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditCut}}},
		{name: "cmd+a selects all", key: native.KeyA, mods: native.ModCmd, primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditSelectAll}}},
		{name: "ctrl+v pastes (non-mac)", key: native.KeyV, mods: native.ModCtrl, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditPaste}}},
		{name: "shift+insert pastes (non-mac)", key: native.KeyInsert, mods: native.ModShift, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditPaste}}},
		{name: "ctrl+insert copies (non-mac)", key: native.KeyInsert, mods: native.ModCtrl, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditCopy}}},
		{name: "shift+delete cuts (non-mac)", key: native.KeyDeleteForward, mods: native.ModShift, primary: native.ModCtrl,
			want: []_EditCommand{{Op: _EditCut}}},
		{name: "ctrl+shift+insert is nothing", key: native.KeyInsert, mods: native.ModCtrl | native.ModShift, primary: native.ModCtrl,
			want: nil},
		{name: "plain insert is nothing", key: native.KeyInsert, primary: native.ModCtrl,
			want: nil},
		{name: "cmd+shift+v is not paste", key: native.KeyV, mods: native.ModCmd | native.ModShift, primary: native.ModCmd,
			want: nil},
		{name: "ctrl+v on mac is not paste", key: native.KeyV, mods: native.ModCtrl, primary: native.ModCmd,
			want: nil},
		{name: "shift+insert on mac is nothing", key: native.KeyInsert, mods: native.ModShift, primary: native.ModCmd,
			want: nil},
		{name: "ctrl+insert on mac is nothing", key: native.KeyInsert, mods: native.ModCtrl, primary: native.ModCmd,
			want: nil},
		{name: "plain v with text is just insert", key: native.KeyV, text: "v", primary: native.ModCmd,
			want: []_EditCommand{{Op: _EditInsert, Text: "v"}}},

		// newline insertion is opt-in for multiline fields
		{name: "enter ignored in single-line fields", key: native.KeyEnter, primary: native.ModCmd,
			want: nil},
		{name: "plain enter inserts newline when enabled", key: native.KeyEnter, primary: native.ModCmd, newlines: true,
			want: []_EditCommand{{Op: _EditInsert, Text: "\n"}}},
		{name: "enter key text does not duplicate newline", key: native.KeyEnter, text: "\n", primary: native.ModCmd, newlines: true,
			want: []_EditCommand{{Op: _EditInsert, Text: "\n"}}},
		{name: "modified enter remains unbound", key: native.KeyEnter, mods: native.ModCmd, primary: native.ModCmd, newlines: true,
			want: nil},
		{name: "modified enter text remains unbound", key: native.KeyEnter, mods: native.ModCmd, text: "\n", primary: native.ModCmd, newlines: true,
			want: nil},
		{name: "multiline text keeps newlines and tabs", key: native.KeyCodeNone, text: "a\r\nb\tc\x00d", primary: native.ModCmd, newlines: true,
			want: []_EditCommand{{Op: _EditInsert, Text: "a\nb\tcd"}}},

		{name: "no input, no commands", key: native.KeyCodeNone, primary: native.ModCmd,
			want: nil},
	}
	for _, c := range cases {
		opts := editKeyOpts{UpDownLineEdges: !c.noUpDown}
		if c.vertical {
			opts.VerticalMotion = true
			opts.UpDownLineEdges = false
		}
		if c.newlines {
			opts.Newlines = true
		}
		got := decodeEditKeys(c.key, c.mods, c.text, c.primary, opts)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: decode = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestSanitizeSingleLine(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "hello"},
		{"日本語 ok", "日本語 ok"},
		{"a\nb", "a b"},
		{"a\r\nb", "a b"}, // CRLF is one break, one space
		{"a\rb", "a b"},
		{"a\tb", "a b"},
		{"one\ntwo\r\nthree", "one two three"},
		{"a\x1b[0m", "a[0m"}, // escape dropped, printable rest kept
		{"\x7f\x00", ""},
	}
	for _, c := range cases {
		if got := sanitizeSingleLine(c.in); got != c.want {
			t.Errorf("sanitizeSingleLine(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSanitizeMultiline(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "hello"},
		{"a\nb", "a\nb"},
		{"a\r\nb", "a\nb"}, // CRLF is one break
		{"a\rb", "a\nb"},
		{"a\tb", "a\tb"},
		{"a\x1b[0m", "a[0m"}, // escape dropped, printable rest kept
		{"\x7f\x00", ""},
	}
	for _, c := range cases {
		if got := sanitizeEditText(c.in, true); got != c.want {
			t.Errorf("sanitizeEditText(%q, true) = %q, want %q", c.in, got, c.want)
		}
	}
}
