package widgets

import (
	"testing"

	"github.com/banditmoscow1337/nativeforms/core"
)

func TestScrollIntoViewRespectsIMEInsets(t *testing.T) {
	mgr := core.New()
	mgr.SetInteractive(true)

	content := NewPanel(core.Vertical)
	content.SetGap(8)
	for range 8 {
		lbl := NewLabel("Spacer row")
		lbl.SetPreferredSize(core.Vec2{X: 200, Y: 36})
		content.Add(lbl)
	}
	field := NewTextField("edit me", nil)
	field.SetPreferredSize(core.Vec2{X: 200, Y: 40})
	content.Add(field)

	scroll := NewScrollPanel(content)
	mgr.SetRoot(scroll)
	mgr.BeginFrame(300, 400, 0)

	// Focus field near the bottom of the 400dp viewport.
	mgr.SetFocus(field)
	mgr.BeginFrame(300, 400, 0)

	// Soft keyboard appears covering bottom 200dp (Y = 200..400).
	mgr.SetIMEInsets(core.Insets{Bottom: 200})

	bounds := field.UIState().Bounds()
	if bounds.Y+bounds.H > 200.5 {
		t.Fatalf("focused TextField bottom (%.1f) should scroll above IME top (200.0); offset=%.1f", bounds.Y+bounds.H, scroll.Offset)
	}
}
