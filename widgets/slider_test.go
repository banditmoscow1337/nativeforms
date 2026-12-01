package widgets

import (
	"math"
	"testing"

	"github.com/banditmoscow1337/nativeforms/core"
)

func TestSliderStepStartsAtMinimumAndIncludesMaximum(t *testing.T) {
	var changes []float32
	slider := NewSlider("Volume", 3, 10, 4.1, 2, func(v float32) {
		changes = append(changes, v)
	})
	if slider.Value != 5 || len(changes) != 0 {
		t.Fatalf("initial value = %v, callbacks = %v; want 5 and none", slider.Value, changes)
	}
	slider.SetValue(4.9)
	slider.SetValue(7.2)
	slider.SetValue(9.4)
	slider.SetValue(9.5)
	slider.SetValue(20)
	slider.SetValue(float32(math.NaN()))
	slider.SetValue(float32(math.Inf(1)))
	if slider.Value != 10 {
		t.Fatalf("maximum is not reachable: got %v", slider.Value)
	}
	want := []float32{7, 9, 10}
	if len(changes) != len(want) {
		t.Fatalf("callbacks = %v; want %v", changes, want)
	}
	for i := range want {
		if changes[i] != want[i] {
			t.Fatalf("callbacks = %v; want %v", changes, want)
		}
	}

	reversed := NewSlider("Gain", 10, 3, 10, 2, nil)
	if reversed.Min != 3 || reversed.Max != 10 || reversed.Value != 10 {
		t.Fatalf("reversed range: min=%v max=%v value=%v", reversed.Min, reversed.Max, reversed.Value)
	}
	reversed.Min, reversed.Max = 10, 3 // Public fields may also be changed after construction.
	reversed.SetValue(5)
	if reversed.Value != 5 || reversed.Min != 10 || reversed.Max != 3 {
		t.Fatalf("setting a value unexpectedly changed the range: %+v", reversed)
	}
}

func TestSliderPointerDragAndKeyboard(t *testing.T) {
	slider := NewSlider("Volume", 0, 100, 50, 1, nil)
	manager := core.New()
	manager.SetInteractive(true)
	manager.SetRoot(slider)
	manager.BeginFrame(360, 80, 0)
	track := slider.trackRect()

	if !manager.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, X: track.X, Y: track.Y}) || slider.Value != 0 {
		t.Fatalf("pointer down: value = %v; want 0", slider.Value)
	}
	if !manager.HandleEvent(core.Event{Type: core.PointerMove, X: track.X + track.W + 60, Y: -10}) || slider.Value != 100 {
		t.Fatalf("captured drag outside: value = %v; want 100", slider.Value)
	}
	if !manager.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseLeft, X: track.X + track.W + 60, Y: -10}) || manager.Captured() != nil {
		t.Fatal("pointer release did not end the drag")
	}
	manager.HandleEvent(core.Event{Type: core.PointerMove, X: track.X, Y: track.Y})
	if slider.Value != 100 {
		t.Fatal("slider changed after pointer release")
	}
	manager.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseRight, X: track.X, Y: track.Y})
	manager.HandleEvent(core.Event{Type: core.PointerUp, Button: core.MouseRight, X: track.X, Y: track.Y})
	if slider.Value != 100 {
		t.Fatal("right mouse button changed the value")
	}

	manager.SetFocus(slider)
	for _, tc := range []struct {
		key  core.Key
		want float32
	}{
		{core.KeyLeftArrow, 99}, {core.KeyDownArrow, 98}, {core.KeyHome, 0},
		{core.KeyUpArrow, 1}, {core.KeyEnd, 100},
	} {
		if !manager.HandleEvent(core.Event{Type: core.KeyDown, Key: tc.key}) || slider.Value != tc.want {
			t.Fatalf("key %v: value = %v; want %v", tc.key, slider.Value, tc.want)
		}
	}
	slider.SetEnabled(false)
	if manager.HandleEvent(core.Event{Type: core.PointerDown, Button: core.MouseLeft, X: track.X, Y: track.Y}) || slider.Value != 100 {
		t.Fatal("disabled slider accepted pointer input")
	}

	continuous := NewSlider("Continuous", 0, 100, 50, 0, nil)
	continuous.Handle(core.Event{Type: core.KeyDown, Key: core.KeyRightArrow})
	if continuous.Value != 55 {
		t.Fatalf("continuous keyboard increment = %v; want 55", continuous.Value)
	}
}

func TestSliderAccessibilityUsesSameStep(t *testing.T) {
	slider := NewSlider("Gain", 3, 10, 5, 2, nil)
	manager := core.New()
	manager.SetRoot(slider)
	manager.SetInteractive(true)
	manager.BeginFrame(360, 80, 0)
	id := slider.AccessibilityID()
	node, ok := manager.AccessibilitySnapshot().Node(id)
	if !ok || node.Role != core.RoleSlider || node.Range == nil ||
		node.Range.Min != 3 || node.Range.Max != 10 || node.Range.Value != 5 || node.Range.Step != 2 {
		t.Fatalf("unexpected slider accessibility node: %+v, found=%v", node, ok)
	}
	if !manager.PerformAccessibilityAction(id, core.AccessibilityIncrement, "") || slider.Value != 7 {
		t.Fatalf("accessibility increment = %v; want 7", slider.Value)
	}
	if !manager.PerformAccessibilityAction(id, core.AccessibilitySetValue, "9.5") || slider.Value != 10 {
		t.Fatalf("accessibility maximum = %v; want 10", slider.Value)
	}
	if manager.PerformAccessibilityAction(id, core.AccessibilitySetValue, "NaN") || slider.Value != 10 {
		t.Fatal("accessibility accepted a non-finite value")
	}
}

func TestToggleKeyboardRequestsRepaint(t *testing.T) {
	toggle := NewToggle("Mute", false, nil)
	manager := core.New()
	manager.SetInteractive(true)
	manager.SetRoot(toggle)
	manager.BeginFrame(320, 60, 0)
	manager.SetFocus(toggle)
	manager.BeginFrame(320, 60, 0)

	if !manager.HandleEvent(core.Event{Type: core.KeyDown, Key: core.KeySpace}) || !toggle.Value || !manager.NeedsFrame() {
		t.Fatal("keyboard toggle did not update its value and request a frame")
	}
}
