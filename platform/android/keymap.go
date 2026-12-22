package android

import (
	"unicode"
	"unicode/utf8"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

// Hardware key action codes matching Android KeyEvent.ACTION_DOWN and ACTION_UP.
const (
	KeyActionDown int32 = 0
	KeyActionUp   int32 = 1
)

// Android KeyEvent.META_* modifier bitmasks.
const (
	metaShiftOn int32 = 0x00000001
	metaAltOn   int32 = 0x00000002
	metaCtrlOn  int32 = 0x00001000
	metaMetaOn  int32 = 0x00010000
)

func translateModifiers(metaState int32) int {
	mods := 0
	if metaState&metaShiftOn != 0 {
		mods |= ui.ModShift
	}
	if metaState&metaCtrlOn != 0 {
		mods |= ui.ModControl
	}
	if metaState&metaAltOn != 0 {
		mods |= ui.ModAlt
	}
	if metaState&metaMetaOn != 0 {
		mods |= ui.ModSuper
	}
	return mods
}

func translateKeyCode(keyCode int32) ui.Key {
	switch {
	case keyCode >= 7 && keyCode <= 16: // KEYCODE_0..KEYCODE_9
		return ui.KeyDigit0 + ui.Key(keyCode-7)
	case keyCode >= 29 && keyCode <= 54: // KEYCODE_A..KEYCODE_Z
		return ui.LetterKey(rune('A' + (keyCode - 29)))
	case keyCode >= 131 && keyCode <= 142: // KEYCODE_F1..KEYCODE_F12
		return ui.FunctionKey(int(keyCode-131) + 1)
	case keyCode >= 144 && keyCode <= 153: // KEYCODE_NUMPAD_0..KEYCODE_NUMPAD_9
		return ui.KeyDigit0 + ui.Key(keyCode-144)
	}
	switch keyCode {
	case 4: // KEYCODE_BACK
		return ui.KeyBack
	case 19: // KEYCODE_DPAD_UP
		return ui.KeyUpArrow
	case 20: // KEYCODE_DPAD_DOWN
		return ui.KeyDownArrow
	case 21: // KEYCODE_DPAD_LEFT
		return ui.KeyLeftArrow
	case 22: // KEYCODE_DPAD_RIGHT
		return ui.KeyRightArrow
	case 55, 159: // KEYCODE_COMMA, KEYCODE_NUMPAD_COMMA
		return ui.KeyComma
	case 56, 158: // KEYCODE_PERIOD, KEYCODE_NUMPAD_DOT
		return ui.KeyPeriod
	case 61: // KEYCODE_TAB
		return ui.KeyTab
	case 62: // KEYCODE_SPACE
		return ui.KeySpace
	case 66, 160: // KEYCODE_ENTER, KEYCODE_NUMPAD_ENTER
		return ui.KeyEnter
	case 67: // KEYCODE_DEL
		return ui.KeyBackspace
	case 68: // KEYCODE_GRAVE
		return ui.KeyBackquote
	case 69, 156: // KEYCODE_MINUS, KEYCODE_NUMPAD_SUBTRACT
		return ui.KeyMinus
	case 70, 161: // KEYCODE_EQUALS, KEYCODE_NUMPAD_EQUALS
		return ui.KeyEqual
	case 71: // KEYCODE_LEFT_BRACKET
		return ui.KeyLeftBracket
	case 72: // KEYCODE_RIGHT_BRACKET
		return ui.KeyRightBracket
	case 73: // KEYCODE_BACKSLASH
		return ui.KeyBackslash
	case 74: // KEYCODE_SEMICOLON
		return ui.KeySemicolon
	case 75: // KEYCODE_APOSTROPHE
		return ui.KeyQuote
	case 76, 154: // KEYCODE_SLASH, KEYCODE_NUMPAD_DIVIDE
		return ui.KeySlash
	case 92: // KEYCODE_PAGE_UP
		return ui.KeyPageUp
	case 93: // KEYCODE_PAGE_DOWN
		return ui.KeyPageDown
	case 111: // KEYCODE_ESCAPE
		return ui.KeyEscape
	case 112: // KEYCODE_FORWARD_DEL
		return ui.KeyDelete
	case 113, 114: // KEYCODE_CTRL_LEFT, KEYCODE_CTRL_RIGHT
		return ui.KeyControl
	case 122: // KEYCODE_MOVE_HOME
		return ui.KeyHome
	case 123: // KEYCODE_MOVE_END
		return ui.KeyEnd
	case 124: // KEYCODE_INSERT
		return ui.KeyInsert
	default:
		return ui.KeyUnknown
	}
}

func isPrintableUnicode(unicodeChar int32) bool {
	if unicodeChar < 32 || unicodeChar == 0x7f {
		return false
	}
	r := rune(unicodeChar)
	return utf8.ValidRune(r) && r != unicode.ReplacementChar
}
