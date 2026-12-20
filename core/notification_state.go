package core

import "time"

type suspendedNotification struct {
	text        string
	remaining   time.Duration
	actionLabel string
	onAction    func()
	position    NotificationPosition
}

// NotificationState tracks active toast notifications displayed by [Manager].
type NotificationState struct{ items []suspendedNotification }

// SuspendNotifications removes all active notifications from manager and
// returns a [NotificationState] snapshot capturing their remaining lifetimes.
func (manager *Manager) SuspendNotifications() NotificationState {
	now := manager.Now()
	manager.notificationMu.Lock()
	state := NotificationState{}
	for _, item := range manager.notifications {
		if remaining := item.deadline.Sub(now); remaining > 0 {
			state.items = append(state.items, suspendedNotification{
				text:        item.text,
				remaining:   remaining,
				actionLabel: item.ActionLabel,
				onAction:    item.OnAction,
				position:    item.Position,
			})
		}
	}
	manager.notifications = nil
	manager.notificationMu.Unlock()
	manager.InvalidatePaint()
	return state
}

// RestoreNotifications reinstates notifications previously saved by
// [Manager.SuspendNotifications] with deadlines anchored to the current time.
func (manager *Manager) RestoreNotifications(state NotificationState) {
	now := manager.Now()
	manager.notificationMu.Lock()
	manager.notifications = manager.notifications[:0]
	for _, item := range state.items {
		manager.nextNotifID++
		manager.notifications = append(manager.notifications, notification{
			id:          manager.nextNotifID,
			text:        item.text,
			deadline:    now.Add(item.remaining),
			ActionLabel: item.actionLabel,
			OnAction:    item.onAction,
			Position:    item.position,
		})
	}
	manager.notificationMu.Unlock()
	manager.InvalidatePaint()
}
