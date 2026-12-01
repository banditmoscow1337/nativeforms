package desktop_test

import (
	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform/desktop"
	"github.com/banditmoscow1337/nativeforms/widgets"
)

func ExampleApp() {
	mgr := core.New()
	defer mgr.Close()

	root := widgets.NewStack(core.Vertical, 8)
	root.Add(widgets.NewLabel("Hello, nativeForms"))
	mgr.SetRoot(root)

	app := desktop.NewApp()
	if _, err := app.NewWindow(mgr, desktop.Options{
		Title:  "Hello nativeForms",
		Width:  800,
		Height: 600,
	}); err != nil {
		return
	}
	_ = app.Run()
}
