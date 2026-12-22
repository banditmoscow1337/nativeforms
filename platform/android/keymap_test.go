package android

import (
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/widgets"
)

func TestHardwareKeyboardKeyMapAndBridge(t *testing.T) {
	// Verify representative Android KEYCODE_* mappings across all groups.
	cases := []struct {
		code int32
		want ui.Key
	}{
		{4, ui.KeyBack},
		{7, ui.KeyDigit0},
		{16, ui.KeyDigit9},
		{19, ui.KeyUpArrow},
		{20, ui.KeyDownArrow},
		{21, ui.KeyLeftArrow},
		{22, ui.KeyRightArrow},
		{29, ui.KeyA},
		{31, ui.KeyC},
		{50, ui.KeyV},
		{54, ui.KeyZ},
		{55, ui.KeyComma},
		{56, ui.KeyPeriod},
		{61, ui.KeyTab},
		{62, ui.KeySpace},
		{66, ui.KeyEnter},
		{67, ui.KeyBackspace},
		{68, ui.KeyBackquote},
		{69, ui.KeyMinus},
		{70, ui.KeyEqual},
		{71, ui.KeyLeftBracket},
		{72, ui.KeyRightBracket},
		{73, ui.KeyBackslash},
		{74, ui.KeySemicolon},
		{75, ui.KeyQuote},
		{76, ui.KeySlash},
		{92, ui.KeyPageUp},
		{93, ui.KeyPageDown},
		{111, ui.KeyEscape},
		{112, ui.KeyDelete},
		{113, ui.KeyControl},
		{122, ui.KeyHome},
		{123, ui.KeyEnd},
		{124, ui.KeyInsert},
		{131, ui.KeyF1},
		{142, ui.KeyF12},
		{144, ui.KeyDigit0},
		{160, ui.KeyEnter},
		{999, ui.KeyUnknown},
	}
	for _, tc := range cases {
		if got := translateKeyCode(tc.code); got != tc.want {
			t.Errorf("translateKeyCode(%d) = %v, want %v", tc.code, got, tc.want)
		}
	}

	allMods := translateModifiers(metaShiftOn | metaCtrlOn | metaAltOn | metaMetaOn)
	if allMods != ui.ModShift|ui.ModControl|ui.ModAlt|ui.ModSuper {
		t.Fatalf("translateModifiers = %d, want all 4 mods", allMods)
	}

	mgr := ui.New()
	field := widgets.NewTextField("", nil)
	root := widgets.NewPanel(ui.Vertical)
	root.Add(field)
	mgr.SetRoot(root)

	host := &fakeHost{}
	app, err := NewApp(mgr, host, Options{})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	defer app.Quit()
	app.presenter = &fakePresenter{}
	bridge := NewBridge(app)
	bridge.OnSurfaceCreated(1, 400, 200, 1.0)
	bridge.OnFrame(16_000_000)
	mgr.Focus(field)

	// Printable hardware key presses insert text and support Shift.
	if !bridge.OnKeyEvent(KeyActionDown, 36, metaShiftOn, 'H', false) { // KEYCODE_H
		t.Fatalf("expected 'H' key event to be handled")
	}
	bridge.OnKeyEvent(KeyActionUp, 36, metaShiftOn, 'H', false)
	if !bridge.OnKeyEvent(KeyActionDown, 37, 0, 'i', false) { // KEYCODE_I
		t.Fatalf("expected 'i' key event to be handled")
	}
	// Repeat press inserts repeated character.
	if !bridge.OnKeyEvent(KeyActionDown, 7, metaShiftOn, '!', true) {
		t.Fatalf("expected repeated '!' key event to be handled")
	}
	if field.Text != "Hi!" {
		t.Fatalf("field.Text = %q, want %q", field.Text, "Hi!")
	}

	// Ctrl+A selects all, Ctrl+C copies, Backspace clears, Ctrl+V pastes, Ctrl+Z undoes.
	if !bridge.OnKeyEvent(KeyActionDown, 29, metaCtrlOn, 'a', false) { // Ctrl+A
		t.Fatalf("expected Ctrl+A to be handled")
	}
	if !bridge.OnKeyEvent(KeyActionDown, 31, metaCtrlOn, 'c', false) { // Ctrl+C
		t.Fatalf("expected Ctrl+C to be handled")
	}
	if clip, err := app.ClipboardText(); err != nil || clip != "Hi!" {
		t.Fatalf("clipboard after Ctrl+C = (%q, %v), want %q", clip, err, "Hi!")
	}
	if !bridge.OnKeyEvent(KeyActionDown, 67, 0, 0, false) { // KEYCODE_DEL
		t.Fatalf("expected Backspace to be handled")
	}
	if field.Text != "" {
		t.Fatalf("field.Text after Backspace = %q, want empty", field.Text)
	}
	if !bridge.OnKeyEvent(KeyActionDown, 50, metaCtrlOn, 'v', false) { // Ctrl+V
		t.Fatalf("expected Ctrl+V to be handled")
	}
	if field.Text != "Hi!" {
		t.Fatalf("field.Text after Ctrl+V = %q, want %q", field.Text, "Hi!")
	}
	if !bridge.OnKeyEvent(KeyActionDown, 54, metaCtrlOn, 'z', false) { // Ctrl+Z
		t.Fatalf("expected Ctrl+Z to be handled")
	}
	if field.Text != "" {
		t.Fatalf("field.Text after Ctrl+Z = %q, want empty", field.Text)
	}

	// Unknown action and combining accent dead keys are ignored.
	if bridge.OnKeyEvent(99, 29, 0, 'a', false) {
		t.Fatalf("unknown key action must return false")
	}
	if bridge.OnKeyEvent(KeyActionDown, 999, 0, int32(-0x80000000|'~'), false) {
		t.Fatalf("combining dead key with unknown keycode must return false")
	}

	// After Quit, OnKeyEvent returns false.
	app.Quit()
	if bridge.OnKeyEvent(KeyActionDown, 29, 0, 'a', false) {
		t.Fatalf("OnKeyEvent after Quit must return false")
	}
}
