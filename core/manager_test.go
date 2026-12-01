package core

import (
	"sync"
	"sync/atomic"
	"testing"
)

type testWidget struct {
	State
	released     atomic.Int32
	focusLost    int
	pointerDowns int
	keyDowns     int
	consumeKeys  bool
}

func newTestWidget(focusable bool) *testWidget {
	w := &testWidget{}
	w.Init(w)
	w.SetFocusable(focusable)
	return w
}

func (w *testWidget) ReleaseDetached() {
	w.released.Add(1)
}

func (w *testWidget) Handle(event Event) bool {
	switch event.Type {
	case FocusLost:
		w.focusLost++
		return true
	case PointerDown:
		w.pointerDowns++
		return true
	case KeyDown:
		w.keyDowns++
		return w.consumeKeys
	}
	return w.State.Handle(event)
}

func TestManagerLifecycleAndReleasable(t *testing.T) {
	mgr := New()
	root := newTestWidget(false)
	child := newTestWidget(true)
	root.Add(child)
	mgr.SetRoot(root)

	popup := newTestWidget(true)
	id := mgr.OpenPopup(popup, Rect{X: 10, Y: 10, W: 100, H: 40}, false)
	if id == 0 || !mgr.IsPopupOpen(id) || mgr.PopupCount() != 1 {
		t.Fatalf("expected open popup, id=%d count=%d", id, mgr.PopupCount())
	}

	mgr.Close()
	if mgr.Root() != nil || mgr.PopupCount() != 0 {
		t.Fatalf("Close did not clear root=%v popups=%d", mgr.Root(), mgr.PopupCount())
	}
	if root.released.Load() != 1 || child.released.Load() != 1 {
		t.Fatalf("expected Release() once per component, got root=%d child=%d", root.released.Load(), child.released.Load())
	}
	// Closing a second time must be a safe no-op.
	mgr.Close()
	var nilMgr *Manager
	nilMgr.Close()
}

func TestManagerPostAndProcessPendingConcurrent(t *testing.T) {
	mgr := New()
	defer mgr.Close()

	mgr.SetRoot(newTestWidget(false))
	mgr.BeginFrame(100, 100, 0)

	var wakes atomic.Int32
	mgr.SetWakeHandler(func() { wakes.Add(1) })

	const workers = 8
	const perWorker = 50
	var ran atomic.Int32

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				mgr.Post(func() { ran.Add(1) })
			}
		}()
	}
	mgr.Post(nil)
	wg.Wait()

	mgr.ProcessPending()
	if got := ran.Load(); got != workers*perWorker {
		t.Fatalf("ProcessPending ran %d callbacks, want %d", got, workers*perWorker)
	}
	if wakes.Load() == 0 {
		t.Fatal("expected wake handler to be called by Post")
	}
}

func TestManagerFocusAndEventRouting(t *testing.T) {
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)

	root := newTestWidget(false)
	a := newTestWidget(true)
	b := newTestWidget(true)
	root.Add(a, b)
	mgr.SetRoot(root)
	mgr.BeginFrame(400, 300, 0)
	a.SetBounds(Rect{X: 0, Y: 0, W: 100, H: 50})
	b.SetBounds(Rect{X: 120, Y: 0, W: 100, H: 50})

	mgr.SetFocus(a)
	if mgr.Focused() != a {
		t.Fatalf("expected focus on a, got focused=%v", mgr.Focused())
	}
	mgr.SetFocus(b)
	if mgr.Focused() != b || a.focusLost != 1 {
		t.Fatalf("expected focus transfer a->b, got focused=%v aLost=%d", mgr.Focused(), a.focusLost)
	}

	if !mgr.HandleEvent(Event{Type: PointerDown, X: 20, Y: 20, Button: MouseLeft}) {
		t.Fatal("expected PointerDown inside a to be handled")
	}
	if a.pointerDowns != 1 {
		t.Fatalf("expected a.pointerDowns=1, got %d", a.pointerDowns)
	}

	var unhandled int
	mgr.SetUnhandledEventHandler(func(e Event) bool {
		unhandled++
		return true
	})
	if !mgr.HandleEvent(Event{Type: KeyDown, Key: KeyF5}) || unhandled != 1 {
		t.Fatalf("expected UnhandledEventHandler to receive unhandled key, count=%d", unhandled)
	}
}

func TestManagerPopupsAndShortcuts(t *testing.T) {
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)

	root := newTestWidget(false)
	target := newTestWidget(true)
	root.Add(target)
	mgr.SetRoot(root)
	mgr.BeginFrame(400, 300, 0)
	mgr.SetFocus(target)

	var globalHits, scopedHits, modalHits int
	gID := mgr.AddShortcut(Shortcut{
		Key:    KeyS,
		Mods:   ModControl,
		Action: func() { globalHits++ },
	})
	sID := mgr.AddShortcut(Shortcut{
		Key:    KeyK,
		Mods:   ModControl,
		Scope:  target,
		Action: func() { scopedHits++ },
	})
	mID := mgr.AddShortcut(Shortcut{
		Key:          KeyF1,
		AllowInModal: true,
		Action:       func() { modalHits++ },
	})
	if gID == 0 || sID == 0 || mID == 0 {
		t.Fatalf("expected non-zero shortcut IDs, got %d %d %d", gID, sID, mID)
	}

	if !mgr.HandleEvent(Event{Type: KeyDown, Key: KeyS, Mods: ModControl}) || globalHits != 1 {
		t.Fatalf("global shortcut did not fire, hits=%d", globalHits)
	}
	if !mgr.HandleEvent(Event{Type: KeyDown, Key: KeyK, Mods: ModControl}) || scopedHits != 1 {
		t.Fatalf("scoped shortcut did not fire, hits=%d", scopedHits)
	}

	// Open modal popup: non-modal shortcuts must be blocked, AllowInModal must fire.
	modal := newTestWidget(true)
	popID := mgr.OpenPopup(modal, Rect{X: 50, Y: 50, W: 200, H: 120}, true)
	if !mgr.IsPopupOpen(popID) || mgr.PopupContent(0) != modal {
		t.Fatal("modal popup was not registered")
	}
	mgr.HandleEvent(Event{Type: KeyDown, Key: KeyS, Mods: ModControl})
	if globalHits != 1 {
		t.Fatalf("non-modal shortcut fired while modal open, hits=%d", globalHits)
	}
	mgr.HandleEvent(Event{Type: KeyDown, Key: KeyF1})
	if modalHits != 1 {
		t.Fatalf("AllowInModal shortcut did not fire, hits=%d", modalHits)
	}

	if !mgr.CloseTopPopup() || mgr.PopupCount() != 0 {
		t.Fatalf("CloseTopPopup failed, remaining=%d", mgr.PopupCount())
	}

	mgr.RemoveShortcut(gID)
	mgr.HandleEvent(Event{Type: KeyDown, Key: KeyS, Mods: ModControl})
	if globalHits != 1 {
		t.Fatalf("removed shortcut fired, hits=%d", globalHits)
	}
}

func TestLanguageManager(t *testing.T) {
	lm := NewLanguageManager("en")
	lm.Register("en", map[string]string{
		"greeting": "Hello, %s",
		"only_en":  "English Only",
	})
	lm.Register("ru", map[string]string{
		"greeting": "Привет, %s",
	})

	var switched []string
	lm.OnLocaleChanged(func(loc string) { switched = append(switched, loc) })

	revBefore := lm.Revision()
	if !lm.SetLocale("ru") || lm.Locale() != "ru" {
		t.Fatalf("SetLocale(ru) failed, locale=%q", lm.Locale())
	}
	if lm.SetLocale("ru") {
		t.Fatal("SetLocale to same locale should return false")
	}
	if lm.Revision() <= revBefore || len(switched) != 1 || switched[0] != "ru" {
		t.Fatalf("unexpected revision/listener state: rev=%d switched=%v", lm.Revision(), switched)
	}
	if got := lm.Trf("greeting", "Go"); got != "Привет, Go" {
		t.Fatalf("Trf = %q, want %q", got, "Привет, Go")
	}
	if got := lm.Tr("only_en"); got != "English Only" {
		t.Fatalf("fallback Tr = %q, want %q", got, "English Only")
	}
	if got := lm.Tr("missing.key"); got != "missing.key" {
		t.Fatalf("missing key Tr = %q, want key itself", got)
	}
	if got := lm.TrLocale("en", "greeting"); got != "Hello, %s" {
		t.Fatalf("TrLocale(en) = %q, want %q", got, "Hello, %s")
	}

	variants := lm.VariantsInto("greeting", nil)
	if len(variants) != 2 {
		t.Fatalf("VariantsInto = %v, want 2 variants", variants)
	}

	items := []MenuItem{{ID: "1", LabelKey: "only_en"}, {ID: "2", Label: "Static"}}
	TranslateMenuItems(items, lm)
	if items[0].Label != "English Only" || items[1].Label != "Static" {
		t.Fatalf("TranslateMenuItems = %+v", items)
	}
}
