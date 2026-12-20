package font_test

import (
	"fmt"
	"strings"

	"github.com/banditmoscow1337/nativeforms/font"
)

func ExampleNewContext() {
	ctx := font.NewContext()
	spec := font.Spec{Size: 14, Scale: 1}

	w, h := ctx.Measure("Hello, nativeforms", spec)
	fmt.Printf("measured: %v x %v\n", w > 0, h > 0)

	wrapped := font.WrapText("Hello nativeforms GUI", 90, 14)
	fmt.Printf("lines: %d\n", len(strings.Split(wrapped, "\n")))

	// Output:
	// measured: true x true
	// lines: 3
}
