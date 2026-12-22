//go:build !android || !cgo

package jni

import (
	"sync"

	androidjni "github.com/banditmoscow1337/androidjni"
	"github.com/banditmoscow1337/nativeforms/platform/android"
)

type bridgeEntry struct {
	bridge  Bridge
	onClose func()
}

var (
	factoryMu sync.RWMutex
	factory   Factory

	bridges = androidjni.NewHandleTable[*bridgeEntry]()
)

// WrapHost returns nil outside android/cgo builds.
func WrapHost(ref androidjni.GlobalRef) android.HostCallbacks { return nil }

// RegisterFactory stores the session factory for android/cgo builds.
func RegisterFactory(fn Factory) {
	factoryMu.Lock()
	factory = fn
	factoryMu.Unlock()
}

// RegisterBridge registers b in the handle table and returns its positive handle.
func RegisterBridge(b Bridge, onClose func()) int64 {
	if b == nil {
		return 0
	}
	return bridges.Add(&bridgeEntry{bridge: b, onClose: onClose})
}

// UnregisterBridge removes handle from the table and runs its optional onClose callback.
func UnregisterBridge(handle int64) {
	entry, ok := bridges.Delete(handle)
	if !ok || entry == nil {
		return
	}
	if entry.onClose != nil {
		entry.onClose()
	}
}
