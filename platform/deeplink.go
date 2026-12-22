package platform

import (
	"strings"
	"sync"
)

const maxPendingDeepLinks = 64

// DeepLinkQueue buffers incoming deep-link URIs delivered before an application
// registers its handler and dispatches them in FIFO order once set. It is safe
// for concurrent use.
type DeepLinkQueue struct {
	mu      sync.Mutex
	handler func(string)
	pending []string
}

// SetHandler installs fn as the deep-link callback and flushes any queued URIs
// via run (or directly when run is nil). Passing nil clears the handler and
// resumes buffering subsequent URIs.
func (q *DeepLinkQueue) SetHandler(fn func(string), run func(func())) {
	if q == nil {
		return
	}
	q.mu.Lock()
	q.handler = fn
	var queued []string
	if fn != nil && len(q.pending) > 0 {
		queued = q.pending
		q.pending = nil
	}
	q.mu.Unlock()
	if len(queued) == 0 {
		return
	}
	deliver := func() {
		for _, uri := range queued {
			fn(uri)
		}
	}
	if run != nil {
		run(deliver)
	} else {
		deliver()
	}
}

// Dispatch trims rawURI and either delivers it to the registered handler via
// run (or directly when run is nil), or buffers up to 64 URIs until a handler
// is registered. Blank URIs are ignored.
func (q *DeepLinkQueue) Dispatch(rawURI string, run func(func())) {
	if q == nil {
		return
	}
	uri := strings.TrimSpace(rawURI)
	if uri == "" {
		return
	}
	q.mu.Lock()
	fn := q.handler
	if fn == nil {
		if len(q.pending) < maxPendingDeepLinks {
			q.pending = append(q.pending, uri)
		}
		q.mu.Unlock()
		return
	}
	q.mu.Unlock()
	if run != nil {
		run(func() { fn(uri) })
	} else {
		fn(uri)
	}
}

// IsDeepLinkURI reports whether raw looks like a valid RFC 3986 URI with an
// explicit scheme followed by "://" (at least two scheme characters, so
// single-letter Windows drive paths and CLI flags are excluded).
func IsDeepLinkURI(raw string) bool {
	s := strings.TrimSpace(raw)
	if len(s) < 5 {
		return false
	}
	idx := strings.Index(s, "://")
	if idx < 2 {
		return false
	}
	for i := 0; i < idx; i++ {
		c := s[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isAlpha {
				return false
			}
			continue
		}
		if !isAlpha && !isDigit && c != '+' && c != '-' && c != '.' {
			return false
		}
	}
	return true
}

// ExtractDeepLinkURIs filters command-line arguments (typically os.Args[1:])
// and returns trimmed elements that match [IsDeepLinkURI].
func ExtractDeepLinkURIs(args []string) []string {
	var uris []string
	for _, arg := range args {
		if IsDeepLinkURI(arg) {
			uris = append(uris, strings.TrimSpace(arg))
		}
	}
	return uris
}
