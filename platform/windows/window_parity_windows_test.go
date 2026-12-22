//go:build windows && (amd64 || arm64)

package windows

import (
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

func TestWindowGeometryMinSizeAndExStyle(t *testing.T) {
	mgr := ui.New()
	w := New(mgr, Options{
		Title:         "Floating",
		MinWidth:      400,
		MinHeight:     300,
		Floating:      true,
		PopoverWindow: true,
	})
	w.dpi = 144 // 1.5x

	ex := w.windowExStyle()
	if ex&wsExTopmost == 0 || ex&wsExToolWindow == 0 {
		t.Fatalf("windowExStyle = %#x, want WS_EX_TOPMOST|WS_EX_TOOLWINDOW", ex)
	}
	w.SetPosition(120, 80)
	if !w.options.HasPosition || w.options.X != 120 || w.options.Y != 80 {
		t.Fatalf("SetPosition did not store position: %+v", w.options)
	}
	if px, py := logicalToPhysicalPos(120, 80, w.dpiScale()); px != 180 || py != 120 {
		t.Fatalf("logicalToPhysicalPos(120, 80, 1.5) = (%d, %d), want (180, 120)", px, py)
	}
	minW, minH, ok := w.minTrackSize()
	if !ok || minW != 600 || minH != 450 {
		t.Fatalf("minTrackSize(400x300 @ 1.5x) = (%d, %d, %v), want (600, 450, true)", minW, minH, ok)
	}
	w.SetMinSize(-10, 200)
	if w.options.MinWidth != 0 || w.options.MinHeight != 200 {
		t.Fatalf("SetMinSize clamping failed: %dx%d", w.options.MinWidth, w.options.MinHeight)
	}
	w.SetMinSize(0, 0)
	if _, _, ok := w.minTrackSize(); ok {
		t.Fatal("minTrackSize should be disabled when min dimensions are zero")
	}
}
