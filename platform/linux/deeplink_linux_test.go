//go:build linux

package linux

import "testing"

func TestDeepLinkQueueAndLaunchArgs(t *testing.T) {
	app := NewApp()
	app.dispatchLaunchArgs([]string{
		"--flag",
		"/home/user/doc.txt",
		"myapp://open/7",
		"  timegrid://quickadd  ",
	})
	var got []string
	app.OnDeepLink(func(uri string) {
		got = append(got, uri)
	})
	if len(got) != 2 || got[0] != "myapp://open/7" || got[1] != "timegrid://quickadd" {
		t.Fatalf("launch URIs = %v, want 2 URIs", got)
	}
	app.DispatchDeepLink("myapp://dbus")
	if len(got) != 3 || got[2] != "myapp://dbus" {
		t.Fatalf("DispatchDeepLink = %v", got)
	}
}

func TestExtractOpenURIs(t *testing.T) {
	uris := extractOpenURIs([]any{
		[]any{"  myapp://a  ", "", "   ", 42, "myapp://b"},
		[]any{},
	})
	if len(uris) != 2 || uris[0] != "myapp://a" || uris[1] != "myapp://b" {
		t.Fatalf("extractOpenURIs = %v, want [myapp://a myapp://b]", uris)
	}
	if got := extractOpenURIs(nil); len(got) != 0 {
		t.Fatalf("extractOpenURIs(nil) = %v, want empty", got)
	}
}

func TestLinuxDeepLinkBusName(t *testing.T) {
	env := map[string]string{
		"NATIVEFORMS_APP_ID": "dev.nativeforms.Demo",
		"FLATPAK_ID":         "org.example.Fallback",
	}
	if got := linuxDeepLinkBusName(func(k string) string { return env[k] }); got != "dev.nativeforms.Demo" {
		t.Fatalf("busName = %q, want dev.nativeforms.Demo", got)
	}
	delete(env, "NATIVEFORMS_APP_ID")
	if got := linuxDeepLinkBusName(func(k string) string { return env[k] }); got != "org.example.Fallback" {
		t.Fatalf("fallback busName = %q, want org.example.Fallback", got)
	}
	for _, bad := range []string{"", "nodot", ".leading", "trailing.", "1bad.name", "bad/slash.name"} {
		if validDBusAppID(bad) {
			t.Errorf("validDBusAppID(%q) = true, want false", bad)
		}
	}
}
