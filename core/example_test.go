package core_test

import (
	"fmt"

	"github.com/banditmoscow1337/nativeforms/core"
)

func ExampleNew() {
	mgr := core.New()
	defer mgr.Close()

	mgr.SetTheme(core.LightTheme())

	lm := core.NewLanguageManager("en")
	lm.Register("en", map[string]string{"greeting": "Hello"})
	lm.Register("ru", map[string]string{"greeting": "Привет"})
	mgr.SetLanguageManager(lm)

	fmt.Println(mgr.Locale(), mgr.Tr("greeting"))

	mgr.SetLocale("ru")
	fmt.Println(mgr.Locale(), mgr.Tr("greeting"))

	status := "idle"
	mgr.Post(func() {
		status = "updated on UI goroutine"
	})
	mgr.ProcessPending()
	fmt.Println(status)

	// Output:
	// en Hello
	// ru Привет
	// updated on UI goroutine
}
