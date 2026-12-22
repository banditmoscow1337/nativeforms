//go:build windows && (amd64 || arm64)

package windows

import (
	"testing"
	"unicode/utf16"
)

func TestParseAppsUseLightTheme(t *testing.T) {
	if !parseAppsUseLightTheme(0, true) {
		t.Fatalf("AppsUseLightTheme=0 must be dark")
	}
	if parseAppsUseLightTheme(1, true) {
		t.Fatalf("AppsUseLightTheme=1 must be light")
	}
	if parseAppsUseLightTheme(0, false) {
		t.Fatalf("missing registry value must default to light")
	}
}

func TestParseSettingChangeUTF16(t *testing.T) {
	match := append(utf16.Encode([]rune("ImmersiveColorSet")), 0)
	if !parseSettingChangeUTF16(match) {
		t.Fatalf("expected ImmersiveColorSet to match")
	}
	lower := append(utf16.Encode([]rune("immersivecolorset")), 0)
	if !parseSettingChangeUTF16(lower) {
		t.Fatalf("expected case-insensitive ImmersiveColorSet to match")
	}
	other := append(utf16.Encode([]rune("Environment")), 0)
	if parseSettingChangeUTF16(other) {
		t.Fatalf("unexpected match for Environment")
	}
}

func TestAppThemeDeduplication(t *testing.T) {
	app := NewApp()
	var events []bool
	app.OnThemeChanged(func(dark bool) {
		events = append(events, dark)
	})
	app.applyTheme(true)
	app.applyTheme(true) // duplicate ignored
	app.applyTheme(false)
	if len(events) != 2 || !events[0] || events[1] {
		t.Fatalf("theme events = %v, want [true false]", events)
	}
	if app.DarkMode() {
		t.Fatalf("DarkMode() = true, want false")
	}
}
