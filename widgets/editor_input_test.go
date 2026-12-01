package widgets

import (
	"testing"

	"github.com/banditmoscow1337/nativeforms/core"
)

func TestTextFieldTypingDoesNotNavigateAndBlurCommits(t *testing.T) {
	root := NewPanel()
	field := NewTextField("123", nil)
	other := NewButton("other", nil)
	root.Add(field, other)
	manager := core.New()
	manager.SetInteractive(true)
	manager.SetRoot(root)
	manager.SetFocus(field)
	committed := ""
	field.OnSubmit = func(value string) { committed = value }
	manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyW})
	if manager.Focused() != field {
		t.Fatal("typing W moved focus")
	}
	manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeyA, Mods: core.ModControl})
	manager.HandleEvent(core.Event{Type: core.TextInput, Rune: '7'})
	manager.SetFocus(other)
	if field.Text != "7" || committed != "7" {
		t.Fatal("select-all replacement or blur commit failed")
	}
}

func TestSecondaryReleaseDoesNotDropPrimaryCapture(t *testing.T) {
	root := NewPanel()
	root.Arrange(core.Rect{W: 100, H: 100})
	manager := core.New()
	manager.SetInteractive(true)
	manager.SetRoot(root)
	manager.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, X: 10, Y: 10})
	manager.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseRight, X: 10, Y: 10})
	manager.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseRight, X: 10, Y: 10})
	if manager.Captured() != root {
		t.Fatal("right release cancelled left drag")
	}
	manager.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, X: 10, Y: 10})
	if manager.Captured() != nil {
		t.Fatal("left release did not end capture")
	}
}
