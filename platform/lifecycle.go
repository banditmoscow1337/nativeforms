package platform

import "sync"

// CloseAction is the result of a native close request (for example the window's
// close button). A programmatic Window.Close always destroys the window.
type CloseAction uint8

// Actions returned from a window's OnCloseRequest callback.
const (
	CloseWindow CloseAction = iota // Destroy the requested window.
	HideWindow                     // Hide the window without destroying it.
	QuitApp                        // Terminate the application event loop.
	CancelClose                    // Ignore the close request and keep the window open.
)

// AppQueue serializes application callbacks on the UI goroutine. A native
// adapter supplies a wake function while its event loop is active. Callbacks
// posted by a callback run on the next drain, never reentrantly.
type AppQueue struct {
	mu       sync.Mutex
	pending  []func()
	wake     func()
	quitting bool
}

// SetWake installs the native event-loop wakeup callback and invokes it
// immediately if work or quit is pending. It is safe for concurrent use.
func (q *AppQueue) SetWake(wake func()) {
	q.mu.Lock()
	q.wake = wake
	queued := len(q.pending) != 0 || q.quitting
	q.mu.Unlock()
	if queued && wake != nil {
		wake()
	}
}

// Post enqueues fn for execution on the UI goroutine and wakes the event loop.
// Nil callbacks and posts after [AppQueue.Quit] are ignored. It is safe for
// concurrent use.
func (q *AppQueue) Post(fn func()) {
	if fn == nil {
		return
	}
	q.mu.Lock()
	if q.quitting {
		q.mu.Unlock()
		return
	}
	q.pending = append(q.pending, fn)
	wake := q.wake
	q.mu.Unlock()
	if wake != nil {
		wake()
	}
}

// HasPending reports whether callbacks or a quit request are queued. It is
// safe for concurrent use.
func (q *AppQueue) HasPending() bool {
	q.mu.Lock()
	has := len(q.pending) != 0 || q.quitting
	q.mu.Unlock()
	return has
}

// Drain runs all currently queued callbacks in FIFO order on the UI goroutine
// and reports whether [AppQueue.Quit] has been requested.
func (q *AppQueue) Drain() bool {
	q.mu.Lock()
	pending := q.pending
	q.pending = nil
	quitting := q.quitting
	q.mu.Unlock()
	if quitting {
		return true
	}
	for _, fn := range pending {
		fn()
		if q.Quitting() {
			return true
		}
	}
	q.mu.Lock()
	quitting = q.quitting
	q.mu.Unlock()
	return quitting
}

// Quit marks the queue as shutting down, discards pending callbacks, and wakes
// the event loop. It is safe for concurrent use.
func (q *AppQueue) Quit() {
	q.mu.Lock()
	if q.quitting {
		q.mu.Unlock()
		return
	}
	q.quitting = true
	q.pending = nil
	wake := q.wake
	q.mu.Unlock()
	if wake != nil {
		wake()
	}
}

// Quitting reports whether [AppQueue.Quit] has been called. It is safe for
// concurrent use.
func (q *AppQueue) Quitting() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.quitting
}
