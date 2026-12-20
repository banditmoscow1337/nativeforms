package core

import (
	"testing"
	"time"
)

func TestNotifyActionClickDismissAndConsume(t *testing.T) {
	now := time.Unix(2000, 0)
	mgr := New()
	defer mgr.Close()
	mgr.SetClock(func() time.Time { return now })
	mgr.SetInteractive(true)

	root := newTestWidget(false)
	mgr.SetRoot(root)
	mgr.BeginFrame(400, 600, 0)

	var undone int
	mgr.NotifyAction("Task deleted", "Undo", func() { undone++ }, 4*time.Second)
	mgr.BeginFrame(400, 600, 0)

	if mgr.NotificationCount() != 1 {
		t.Fatalf("expected 1 notification, got %d", mgr.NotificationCount())
	}

	mgr.notificationMu.Lock()
	rect := mgr.notifications[0].rect
	actionRect := mgr.notifications[0].actionRect
	mgr.notificationMu.Unlock()

	if rect.Empty() || actionRect.Empty() {
		t.Fatalf("expected non-empty snackbar rects, rect=%+v actionRect=%+v", rect, actionRect)
	}
	if rect.Y < 400 {
		t.Fatalf("expected bottom snackbar near bottom of 600dp viewport, got rect=%+v", rect)
	}

	// Click outside the snackbar -> delivered to root, snackbar stays open.
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: 20, Y: 20})
	mgr.HandleEvent(Event{Type: PointerUp, Button: MouseLeft, X: 20, Y: 20})
	if root.pointerDowns != 1 || undone != 0 || mgr.NotificationCount() != 1 {
		t.Fatalf("outside click mismatch: rootDowns=%d undone=%d count=%d", root.pointerDowns, undone, mgr.NotificationCount())
	}

	// Click inside the action button -> invokes callback, dismisses snackbar, does NOT reach root.
	cx := actionRect.X + actionRect.W*0.5
	cy := actionRect.Y + actionRect.H*0.5
	if !mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: cx, Y: cy}) {
		t.Fatal("expected snackbar action click to be consumed")
	}
	if undone != 1 {
		t.Fatalf("expected onAction called once, got %d", undone)
	}
	if mgr.NotificationCount() != 0 {
		t.Fatalf("expected snackbar dismissed after action click, got %d", mgr.NotificationCount())
	}
	if root.pointerDowns != 1 {
		t.Fatalf("action click must not leak to root, rootDowns=%d", root.pointerDowns)
	}
}

func TestNotifyActionSafeAreaAndIMEInsets(t *testing.T) {
	const vpW, vpH = 390, 844
	mgr := New()
	defer mgr.Close()
	mgr.SetInteractive(true)
	mgr.SetRoot(newTestWidget(false))
	mgr.SetSafeAreaInsets(Insets{Top: 44, Bottom: 34})

	mgr.NotifyAction("Deleted", "Undo", func() {})
	mgr.BeginFrame(vpW, vpH, 0)

	mgr.notificationMu.Lock()
	rNoIME := mgr.notifications[0].rect
	mgr.notificationMu.Unlock()
	if rNoIME.Y+rNoIME.H > vpH-34 {
		t.Fatalf("snackbar bottom %v overlaps SafeAreaInsets.Bottom (limit %v)", rNoIME.Y+rNoIME.H, vpH-34)
	}

	// Open soft keyboard -> snackbar shifts above IME.
	mgr.SetIMEInsets(Insets{Bottom: 300})
	mgr.BeginFrame(vpW, vpH, 0)

	mgr.notificationMu.Lock()
	rWithIME := mgr.notifications[0].rect
	mgr.notificationMu.Unlock()
	if rWithIME.Y+rWithIME.H > vpH-300 {
		t.Fatalf("snackbar bottom %v overlaps IMEInsets.Bottom (limit %v)", rWithIME.Y+rWithIME.H, vpH-300)
	}
}

func TestNotifyActionSuspendRestoreAndExpiry(t *testing.T) {
	now := time.Unix(3000, 0)
	mgr := New()
	defer mgr.Close()
	mgr.SetClock(func() time.Time { return now })
	mgr.SetInteractive(true)
	mgr.SetRoot(newTestWidget(false))

	var triggered int
	mgr.NotifyAction("Archived", "Undo", func() { triggered++ }, 5*time.Second)
	state := mgr.SuspendNotifications()
	if mgr.NotificationCount() != 0 {
		t.Fatalf("expected 0 notifications while suspended, got %d", mgr.NotificationCount())
	}

	mgr.RestoreNotifications(state)
	mgr.BeginFrame(400, 600, 0)
	mgr.notificationMu.Lock()
	actionRect := mgr.notifications[0].actionRect
	pos := mgr.notifications[0].Position
	mgr.notificationMu.Unlock()
	if pos != NotificationBottom || actionRect.Empty() {
		t.Fatalf("restored snackbar lost state: pos=%v actionRect=%+v", pos, actionRect)
	}

	// Advance past deadline -> clicking old actionRect must not fire callback.
	now = now.Add(6 * time.Second)
	mgr.HandleEvent(Event{Type: PointerDown, Button: MouseLeft, X: actionRect.X + 4, Y: actionRect.Y + 4})
	if triggered != 0 {
		t.Fatalf("expired snackbar should not fire callback, got %d", triggered)
	}
}
