package core

import (
	"fmt"
	"time"

	"github.com/banditmoscow1337/nativeforms/font"
)

// Notify displays a top toast notification with text for duration (default 2.5s),
// coalescing duplicate consecutive messages and keeping at most 4 active.
func (manager *Manager) Notify(text string, duration ...time.Duration) {
	if text == "" {
		return
	}
	lifetime := 2500 * time.Millisecond
	if len(duration) > 0 {
		lifetime = duration[0]
	}
	if lifetime <= 0 {
		return
	}
	deadline := manager.Now().Add(lifetime)
	manager.notificationMu.Lock()
	if count := len(manager.notifications); count > 0 {
		last := &manager.notifications[count-1]
		if last.text == text && last.ActionLabel == "" && last.Position == NotificationTop {
			last.deadline = deadline
			manager.notificationMu.Unlock()
			manager.InvalidatePaint()
			return
		}
	}
	manager.nextNotifID++
	manager.notifications = append(manager.notifications, notification{
		id:       manager.nextNotifID,
		text:     text,
		deadline: deadline,
		Position: NotificationTop,
	})
	if len(manager.notifications) > 4 {
		manager.notifications = manager.notifications[len(manager.notifications)-4:]
	}
	manager.notificationMu.Unlock()
	manager.InvalidatePaint()
}

// NotifyAction displays an interactive bottom snackbar with an action button
// (for example, "Undo"). Clicking the action button invokes onAction and
// dismisses the snackbar. Default duration is 5 seconds.
func (manager *Manager) NotifyAction(text, actionLabel string, onAction func(), duration ...time.Duration) {
	if text == "" {
		return
	}
	lifetime := 5 * time.Second
	if len(duration) > 0 {
		lifetime = duration[0]
	}
	if lifetime <= 0 {
		return
	}
	deadline := manager.Now().Add(lifetime)
	manager.notificationMu.Lock()
	manager.nextNotifID++
	manager.notifications = append(manager.notifications, notification{
		id:          manager.nextNotifID,
		text:        text,
		deadline:    deadline,
		ActionLabel: actionLabel,
		OnAction:    onAction,
		Position:    NotificationBottom,
	})
	if len(manager.notifications) > 4 {
		manager.notifications = manager.notifications[len(manager.notifications)-4:]
	}
	manager.notificationMu.Unlock()
	manager.InvalidatePaint()
}

// Notifyf formats a message with [fmt.Sprintf] and displays it via [Manager.Notify].
func (manager *Manager) Notifyf(format string, args ...any) {
	manager.Notify(fmt.Sprintf(format, args...))
}

// ShowMessage displays a toast notification; when a single numeric arg is
// passed, it is interpreted as the display duration in seconds.
func (manager *Manager) ShowMessage(format string, args ...any) {
	if len(args) == 1 {
		var seconds float64
		switch value := args[0].(type) {
		case float64:
			seconds = value
		case float32:
			seconds = float64(value)
		case int:
			seconds = float64(value)
		case int32:
			seconds = float64(value)
		default:
			manager.Notifyf(format, args...)
			return
		}
		manager.Notify(format, time.Duration(seconds*float64(time.Second)))
		return
	}
	manager.Notifyf(format, args...)
}

// ClearNotifications dismisses all active toast and snackbar notifications.
func (manager *Manager) ClearNotifications() {
	manager.notificationMu.Lock()
	manager.notifications = manager.notifications[:0]
	manager.notificationMu.Unlock()
	manager.InvalidatePaint()
}

func (manager *Manager) handleNotificationClick(x, y float32) bool {
	now := manager.Now()
	manager.notificationMu.Lock()
	for i := len(manager.notifications) - 1; i >= 0; i-- {
		item := manager.notifications[i]
		if !now.Before(item.deadline) {
			continue
		}
		if item.ActionLabel != "" && !item.actionRect.Empty() && item.actionRect.Contains(x, y) {
			onAction := item.OnAction
			manager.notifications = append(manager.notifications[:i], manager.notifications[i+1:]...)
			manager.notificationMu.Unlock()
			manager.InvalidatePaint()
			if onAction != nil {
				onAction()
			}
			return true
		}
	}
	manager.notificationMu.Unlock()
	return false
}

func (manager *Manager) paintNotifications(canvas *Canvas, viewport Rect, now time.Time) {
	manager.notificationMu.Lock()
	active := manager.notifications[:0]
	for _, item := range manager.notifications {
		if now.Before(item.deadline) {
			active = append(active, item)
		}
	}
	manager.notifications = active
	var items [4]notification
	count := copy(items[:], active)
	manager.notificationMu.Unlock()

	if count == 0 {
		return
	}

	safe := manager.SafeAreaInsets()
	ime := manager.IMEInsets()
	topY := float32(32) + safe.Top
	bottomInset := MaxFloat32(safe.Bottom, ime.Bottom)
	bottomY := viewport.Y + viewport.H - bottomInset - 16
	radius := canvas.theme.CornerRadius

	for i := 0; i < count; i++ {
		item := &items[i]
		textSize := canvas.MeasureText(item.text, font.Spec{Size: canvas.theme.FontSize})
		var width, height float32
		var btnW, btnH float32
		const padX = float32(14)
		const gap = float32(12)
		hasAction := item.ActionLabel != ""
		if hasAction {
			actionSize := canvas.MeasureText(item.ActionLabel, font.Spec{Size: canvas.theme.FontSize})
			btnW = MaxFloat32(56, actionSize.X+24)
			btnH = MaxFloat32(30, actionSize.Y+10)
			desiredW := padX + textSize.X + gap + btnW + padX
			width = MinFloat32(viewport.W-32, MaxFloat32(260, desiredW))
			height = MaxFloat32(44, MaxFloat32(textSize.Y+16, btnH+12))
		} else {
			width = MinFloat32(viewport.W-32, MaxFloat32(220, textSize.X+36))
			height = MaxFloat32(42, textSize.Y+14)
		}

		var y float32
		if item.Position == NotificationBottom {
			y = MaxFloat32(viewport.Y+safe.Top, bottomY-height)
			bottomY = y - 8
		} else {
			y = topY
			topY += height + 8
		}

		rect := Rect{X: viewport.X + (viewport.W-width)*0.5, Y: y, W: width, H: height}
		item.rect = rect
		canvas.RoundedRect(rect, radius, canvas.theme.PanelAlt)
		canvas.RoundedBorder(rect, radius, 1, canvas.theme.Accent)

		if hasAction {
			btnX := rect.X + rect.W - padX - btnW
			btnY := rect.Y + (rect.H-btnH)*0.5
			actionRect := Rect{X: btnX, Y: btnY, W: btnW, H: btnH}
			item.actionRect = actionRect

			textRect := Rect{
				X: rect.X + padX,
				Y: rect.Y + 4,
				W: MaxFloat32(0, btnX-gap-(rect.X+padX)),
				H: rect.H - 8,
			}
			canvas.Text(item.text, textRect, canvas.theme.FontSize, TextLeft, canvas.theme.Text)

			btnRadius := MaxFloat32(4, radius-2)
			canvas.RoundedRect(actionRect, btnRadius, canvas.theme.Accent.WithAlpha(0.18))
			canvas.RoundedBorder(actionRect, btnRadius, 1, canvas.theme.Accent)
			canvas.Text(item.ActionLabel, actionRect, canvas.theme.FontSize, TextCenter, canvas.theme.Accent)
		} else {
			item.actionRect = Rect{}
			canvas.Text(item.text, rect.Inset(Symmetric(12, 4)), canvas.theme.FontSize, TextCenter, canvas.theme.Text)
		}
	}

	manager.notificationMu.Lock()
	for i := range manager.notifications {
		for j := 0; j < count; j++ {
			if manager.notifications[i].id == items[j].id {
				manager.notifications[i].rect = items[j].rect
				manager.notifications[i].actionRect = items[j].actionRect
				break
			}
		}
	}
	manager.notificationMu.Unlock()
}
