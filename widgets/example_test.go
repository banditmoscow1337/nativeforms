package widgets_test

import (
	"fmt"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/widgets"
)

func ExampleNewStack() {
	mgr := core.New()
	defer mgr.Close()

	root := widgets.NewStack(core.Vertical, 8)
	root.Add(
		widgets.NewLabel("Hello, nativeForms"),
		widgets.NewButton("Save", nil),
	)
	mgr.SetRoot(root)
	mgr.BeginFrame(320, 200, 0)

	bounds := root.Bounds()
	fmt.Printf("children=%d laid_out=%v\n", len(root.Children()), bounds.W > 0 && bounds.H > 0)
	// Output:
	// children=2 laid_out=true
}
