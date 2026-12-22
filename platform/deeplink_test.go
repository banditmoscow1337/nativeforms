package platform

import (
	"fmt"
	"testing"
)

func TestDeepLinkQueueBufferFlushAndCap(t *testing.T) {
	var nilQueue *DeepLinkQueue
	nilQueue.SetHandler(func(string) {}, nil)
	nilQueue.Dispatch("app://ignored", nil)

	var q DeepLinkQueue
	q.Dispatch("   ", nil)
	q.Dispatch("  app://first  ", nil)
	q.Dispatch("app://second", nil)

	var got []string
	var dispatched int
	run := func(fn func()) {
		dispatched++
		fn()
	}

	q.SetHandler(func(uri string) { got = append(got, uri) }, run)
	if dispatched != 1 {
		t.Fatalf("flush dispatch count = %d, want 1", dispatched)
	}
	if len(got) != 2 || got[0] != "app://first" || got[1] != "app://second" {
		t.Fatalf("flushed URIs = %v, want [app://first app://second]", got)
	}

	q.Dispatch("app://third", run)
	if dispatched != 2 || len(got) != 3 || got[2] != "app://third" {
		t.Fatalf("live dispatch = %v (dispatched=%d)", got, dispatched)
	}

	// Clearing the handler stops delivery and resumes buffering up to 64 entries.
	q.SetHandler(nil, run)
	for i := 0; i < 80; i++ {
		q.Dispatch(fmt.Sprintf("app://item/%d", i), run)
	}
	if len(got) != 3 {
		t.Fatalf("cleared handler unexpectedly received URIs: %v", got)
	}

	var flushed []string
	q.SetHandler(func(uri string) { flushed = append(flushed, uri) }, nil)
	if len(flushed) != maxPendingDeepLinks {
		t.Fatalf("buffered count = %d, want %d", len(flushed), maxPendingDeepLinks)
	}
	if flushed[0] != "app://item/0" || flushed[len(flushed)-1] != "app://item/63" {
		t.Fatalf("unexpected FIFO bounds: first=%q last=%q", flushed[0], flushed[len(flushed)-1])
	}
}

func TestIsDeepLinkURIAndExtract(t *testing.T) {
	valid := []string{
		"myapp://open/123",
		"  timegrid://day/2026-12-22  ",
		"com.example.app+1://callback?code=abc",
		"https://example.com/path",
	}
	for _, v := range valid {
		if !IsDeepLinkURI(v) {
			t.Errorf("IsDeepLinkURI(%q) = false, want true", v)
		}
	}
	invalid := []string{
		"",
		"   ",
		"--flag",
		"-url=https://example.com",
		"/usr/local/bin/app",
		`C:\Users\demo\file.txt`,
		"c://drive",
		"://missing-scheme",
		"123://bad-start",
		"bad_scheme://underscore",
	}
	for _, inv := range invalid {
		if IsDeepLinkURI(inv) {
			t.Errorf("IsDeepLinkURI(%q) = true, want false", inv)
		}
	}
	got := ExtractDeepLinkURIs([]string{"--debug", "/tmp/a", "  myapp://one  ", "myapp://two"})
	if len(got) != 2 || got[0] != "myapp://one" || got[1] != "myapp://two" {
		t.Fatalf("ExtractDeepLinkURIs = %v, want [myapp://one myapp://two]", got)
	}
}
