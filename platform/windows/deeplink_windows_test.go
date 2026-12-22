//go:build windows && (amd64 || arm64)

package windows

import (
	"encoding/binary"
	"testing"
	"unicode/utf16"
)

func TestDeepLinkQueueAndLaunchArgs(t *testing.T) {
	app := NewApp()
	app.dispatchLaunchArgs([]string{
		"--verbose",
		`C:\Users\demo\file.txt`,
		"c://not-a-scheme",
		"myapp://open/item/42",
		"  timegrid://day/2026-12-22  ",
		"-flag=https://ignored.example",
	})
	var got []string
	app.OnDeepLink(func(uri string) {
		got = append(got, uri)
	})
	if len(got) != 2 || got[0] != "myapp://open/item/42" || got[1] != "timegrid://day/2026-12-22" {
		t.Fatalf("got launch deep links %v, want 2 URIs", got)
	}
	app.DispatchDeepLink("myapp://live")
	if len(got) != 3 || got[2] != "myapp://live" {
		t.Fatalf("DispatchDeepLink did not deliver live URI: %v", got)
	}
}

func TestParseCopyDataDeepLink(t *testing.T) {
	if uri, ok := parseCopyDataDeepLink(DeepLinkCopyDataID, []byte("myapp://from-copydata\x00")); !ok || uri != "myapp://from-copydata" {
		t.Fatalf("tagged UTF-8 = (%q, %v)", uri, ok)
	}
	if uri, ok := parseCopyDataDeepLink(0, []byte("timegrid://untagged\x00")); !ok || uri != "timegrid://untagged" {
		t.Fatalf("untagged UTF-8 = (%q, %v)", uri, ok)
	}
	// Untagged UTF-16LE payload.
	u16 := utf16.Encode([]rune("myapp://utf16/path"))
	buf := make([]byte, (len(u16)+1)*2)
	for i, v := range u16 {
		binary.LittleEndian.PutUint16(buf[i*2:], v)
	}
	if uri, ok := parseCopyDataDeepLink(0, buf); !ok || uri != "myapp://utf16/path" {
		t.Fatalf("untagged UTF-16LE = (%q, %v)", uri, ok)
	}
	// Non-URI untagged payload must be rejected.
	if _, ok := parseCopyDataDeepLink(0, []byte("just plain text")); ok {
		t.Fatalf("expected non-URI untagged payload to be rejected")
	}
	// Unknown dwData tag must be rejected.
	if _, ok := parseCopyDataDeepLink(0x1234, []byte("myapp://ignored")); ok {
		t.Fatalf("expected unknown dwData tag to be rejected")
	}
	// Empty and oversized payloads must be rejected.
	if _, ok := parseCopyDataDeepLink(DeepLinkCopyDataID, nil); ok {
		t.Fatalf("expected empty payload to be rejected")
	}
	if _, ok := parseCopyDataDeepLink(DeepLinkCopyDataID, make([]byte, maxCopyDataDeepLinkBytes+1)); ok {
		t.Fatalf("expected oversized payload to be rejected")
	}
}
