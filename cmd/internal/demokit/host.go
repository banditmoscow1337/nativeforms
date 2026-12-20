package demokit

import (
	"github.com/banditmoscow1337/nativeforms/core"
)

// Host holds shared dependencies and optional platform callbacks injected by
// desktop (cmd/demo) or mobile (cmd/android-demo/mobile) shells.
type Host struct {
	Manager    *core.Manager
	Lang       *core.LanguageManager
	DarkTheme  core.Theme
	LightTheme core.Theme
	Icons      []*core.ImageResource
	BannerImg  *core.ImageResource
	AltBanner  *core.ImageResource

	// Compact enables mobile sizing, CompactButton, and MinimumSize resets for 360dp viewports.
	Compact bool

	// Platform callbacks (any may be nil; helper methods treat nil as a safe no-op).
	Logf            func(format string, args ...any)
	OnHaptic        func(kind int32)
	CopyText        func(text string)
	IsStressRunning func() bool
	OnStateSync     func()
}

// Tr translates key using Manager (falling back to Lang if Manager is nil).
func (h *Host) Tr(key string) string {
	if h == nil {
		return key
	}
	if h.Manager != nil {
		return h.Manager.Tr(key)
	}
	if h.Lang != nil {
		return h.Lang.Tr(key)
	}
	return key
}

// Trf formats a localized string for key using Manager (falling back to Lang).
func (h *Host) Trf(key string, args ...any) string {
	if h == nil {
		return key
	}
	if h.Manager != nil {
		return h.Manager.Trf(key, args...)
	}
	if h.Lang != nil {
		return h.Lang.Trf(key, args...)
	}
	return key
}

// Log emits a formatted message to the platform logger callback, if configured.
func (h *Host) Log(format string, args ...any) {
	if h != nil && h.Logf != nil {
		h.Logf(format, args...)
	}
}

// Haptic triggers platform haptic feedback, if configured.
func (h *Host) Haptic(kind int32) {
	if h != nil && h.OnHaptic != nil {
		h.OnHaptic(kind)
	}
}

// Copy writes text to the platform clipboard, if configured.
func (h *Host) Copy(text string) {
	if h != nil && h.CopyText != nil {
		h.CopyText(text)
	}
}

// Sync invokes the platform state-synchronization callback (e.g. Back status or tray).
func (h *Host) Sync() {
	if h != nil && h.OnStateSync != nil {
		h.OnStateSync()
	}
}

// StressRunning reports whether the demo stress workload is currently active.
func (h *Host) StressRunning() bool {
	if h != nil && h.IsStressRunning != nil {
		return h.IsStressRunning()
	}
	return false
}
