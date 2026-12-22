//go:build darwin && (amd64 || arm64)

package darwin

import "testing"

func TestParseAppearanceDarkMode(t *testing.T) {
	darkNames := []string{
		"NSAppearanceNameDarkAqua",
		"NSAppearanceNameVibrantDark",
		"NSAppearanceNameAccessibilityHighContrastDarkAqua",
		"Dark",
	}
	for _, name := range darkNames {
		if !parseAppearanceDarkMode(name) {
			t.Errorf("parseAppearanceDarkMode(%q) = false, want true", name)
		}
	}
	lightNames := []string{
		"",
		"NSAppearanceNameAqua",
		"NSAppearanceNameVibrantLight",
		"NSAppearanceNameAccessibilityHighContrastAqua",
	}
	for _, name := range lightNames {
		if parseAppearanceDarkMode(name) {
			t.Errorf("parseAppearanceDarkMode(%q) = true, want false", name)
		}
	}
}

func TestAppThemeHandlerLifecycle(t *testing.T) {
	var nilApp *App
	if nilApp.DarkMode() {
		t.Fatalf("nil App.DarkMode() = true, want false")
	}
	nilApp.OnThemeChanged(func(bool) {})

	app := NewApp()
	// Querying DarkMode caches the current system appearance without panicking.
	_ = app.DarkMode()
	if !app.darkModeKnown.Load() {
		t.Fatalf("expected darkModeKnown to be set after DarkMode()")
	}
	app.OnThemeChanged(func(bool) {})
	app.OnThemeChanged(nil)
}
