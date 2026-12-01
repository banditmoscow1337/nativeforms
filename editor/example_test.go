package editor_test

import (
	"fmt"

	"github.com/banditmoscow1337/nativeforms/editor"
)

func ExampleDocument() {
	doc, err := editor.NewDocument("hello")
	if err != nil {
		panic(err)
	}
	defer doc.Close()

	if _, err := doc.ApplySingle(editor.Edit{Start: 5, End: 5, Text: ", nativeforms"}); err != nil {
		panic(err)
	}
	fmt.Println(doc.Text())

	doc.Undo()
	fmt.Println(doc.Text())
	// Output:
	// hello, nativeforms
	// hello
}
