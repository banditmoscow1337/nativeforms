//go:build linux

package linux

import "testing"

func TestParsePortalColorScheme(t *testing.T) {
	// Nested variant from Settings.Read (v -> v -> u).
	nestedDark := dbValue{sig: "v", value: dbValue{sig: "u", value: uint32(1)}}
	if dark, ok := parsePortalColorScheme(nestedDark); !ok || !dark {
		t.Fatalf("nested dark = (%v, %v), want (true, true)", dark, ok)
	}
	nestedLight := dbValue{sig: "v", value: dbValue{sig: "u", value: uint32(2)}}
	if dark, ok := parsePortalColorScheme(nestedLight); !ok || dark {
		t.Fatalf("nested light = (%v, %v), want (false, true)", dark, ok)
	}
	// Single variant from SettingChanged signal (v -> u).
	if dark, ok := parsePortalColorScheme(dbValue{sig: "u", value: uint32(0)}); !ok || dark {
		t.Fatalf("default scheme = (%v, %v), want (false, true)", dark, ok)
	}
	if _, ok := parsePortalColorScheme("invalid"); ok {
		t.Fatalf("expected invalid type to fail")
	}
}

func TestParseThemeSettingSignal(t *testing.T) {
	msg := dbMessage{
		kind:   4,
		iface:  portalSettingsIface,
		member: "SettingChanged",
		args: []any{
			portalAppearanceNS,
			portalColorSchemeKey,
			dbValue{sig: "u", value: uint32(1)},
		},
	}
	if dark, ok := parseThemeSettingSignal(msg); !ok || !dark {
		t.Fatalf("signal dark = (%v, %v), want (true, true)", dark, ok)
	}
	other := dbMessage{
		kind:   4,
		iface:  portalSettingsIface,
		member: "SettingChanged",
		args:   []any{"org.freedesktop.appearance", "accent-color", dbValue{sig: "u", value: uint32(1)}},
	}
	if _, ok := parseThemeSettingSignal(other); ok {
		t.Fatalf("expected unrelated SettingChanged key to be ignored")
	}

	app := NewApp()
	var got []bool
	app.OnThemeChanged(func(dark bool) { got = append(got, dark) })
	app.applyTheme(true)
	app.applyTheme(true)
	app.applyTheme(false)
	if len(got) != 2 || !got[0] || got[1] {
		t.Fatalf("theme transitions = %v, want [true false]", got)
	}
}
