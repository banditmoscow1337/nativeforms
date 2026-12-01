package software_test

import (
	"fmt"
	"image"

	"github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/software"
)

func ExampleRenderer() {
	mgr := core.New()
	defer mgr.Close()

	mgr.SetRoot(core.NewMenu([]core.MenuItem{{ID: "ok", Label: "OK"}}, nil))
	mgr.BeginFrame(160, 80, 0)

	r := software.New()
	defer r.Close()

	dst := image.NewRGBA(image.Rect(0, 0, 160, 80))
	err := r.Render(mgr.Frame(), dst)
	fmt.Printf("%s %dx%d ok=%v\n", r.Kind(), dst.Bounds().Dx(), dst.Bounds().Dy(), err == nil)
	// Output:
	// software 160x80 ok=true
}
