//go:build android && cgo

package jni

import (
	"errors"

	androidjni "github.com/banditmoscow1337/androidjni"
	"github.com/banditmoscow1337/nativeforms/platform/android"
)

var (
	mRequestFrame       androidjni.MethodID
	mSetKeyboardVisible androidjni.MethodID
	mUpdateCursorRect   androidjni.MethodID
	mClipboardRead      androidjni.MethodID
	mClipboardWrite     androidjni.MethodID
	mHaptic             androidjni.MethodID
	mOpenFileDialog     androidjni.MethodID
	mOpenExternal       androidjni.MethodID
	mShapeText          androidjni.MethodID
)

func init() {
	androidjni.OnLoad(func(env androidjni.Env) error {
		return env.LookupMethods("dev/nativeforms/androidkit/NativeFormsHost",
			androidjni.MethodSpec{Name: "requestFrame", Sig: "()V", Dst: &mRequestFrame},
			androidjni.MethodSpec{Name: "setKeyboardVisible", Sig: "(ZI)V", Dst: &mSetKeyboardVisible},
			androidjni.MethodSpec{Name: "updateCursorRect", Sig: "(FFFF)V", Dst: &mUpdateCursorRect},
			androidjni.MethodSpec{Name: "clipboardRead", Sig: "()Ljava/lang/String;", Dst: &mClipboardRead},
			androidjni.MethodSpec{Name: "clipboardWrite", Sig: "(Ljava/lang/String;)V", Dst: &mClipboardWrite},
			androidjni.MethodSpec{Name: "haptic", Sig: "(I)V", Dst: &mHaptic},
			androidjni.MethodSpec{Name: "openFileDialog", Sig: "(IILjava/lang/String;)V", Dst: &mOpenFileDialog},
			androidjni.MethodSpec{Name: "openExternal", Sig: "(Ljava/lang/String;Ljava/lang/String;)V", Dst: &mOpenExternal},
			androidjni.MethodSpec{Name: "shapeText", Sig: "(Ljava/lang/String;FF)[B", Dst: &mShapeText},
		)
	})
}

type hostAdapter struct {
	ref androidjni.GlobalRef
}

// WrapHost wraps a global JNI reference to a Kotlin NativeFormsHost object as
// an [android.HostCallbacks] implementation.
func WrapHost(ref androidjni.GlobalRef) android.HostCallbacks {
	if ref == 0 {
		return nil
	}
	return &hostAdapter{ref: ref}
}

func (h *hostAdapter) RequestFrame() {
	_ = androidjni.WithEnv(func(env androidjni.Env) error {
		return env.CallVoid(h.ref, mRequestFrame)
	})
}

func (h *hostAdapter) SetKeyboardVisible(visible bool, inputType int32) {
	_ = androidjni.WithEnv(func(env androidjni.Env) error {
		return env.CallVoid(h.ref, mSetKeyboardVisible, androidjni.Bool(visible), androidjni.Int(inputType))
	})
}

func (h *hostAdapter) UpdateCursorRect(x, y, w, hRect float32) {
	_ = androidjni.WithEnv(func(env androidjni.Env) error {
		return env.CallVoid(h.ref, mUpdateCursorRect,
			androidjni.Float(x), androidjni.Float(y), androidjni.Float(w), androidjni.Float(hRect))
	})
}

func (h *hostAdapter) ClipboardRead() string {
	var out string
	_ = androidjni.WithEnv(func(env androidjni.Env) error {
		var err error
		out, err = env.CallString(h.ref, mClipboardRead)
		return err
	})
	return out
}

func (h *hostAdapter) ClipboardWrite(text string) {
	_ = androidjni.WithEnv(func(env androidjni.Env) error {
		return env.WithLocalFrame(4, func() error {
			return env.CallVoid(h.ref, mClipboardWrite, androidjni.Obj(env.NewJString(text)))
		})
	})
}

func (h *hostAdapter) Haptic(kind int32) {
	_ = androidjni.WithEnv(func(env androidjni.Env) error {
		return env.CallVoid(h.ref, mHaptic, androidjni.Int(kind))
	})
}

func (h *hostAdapter) OpenFileDialog(requestID, mode int32, defaultName string) {
	_ = androidjni.WithEnv(func(env androidjni.Env) error {
		return env.WithLocalFrame(4, func() error {
			return env.CallVoid(h.ref, mOpenFileDialog,
				androidjni.Int(requestID), androidjni.Int(mode), androidjni.Obj(env.NewJString(defaultName)))
		})
	})
}

func (h *hostAdapter) OpenExternal(uriOrPath, mimeType string) error {
	var callErr error
	envErr := androidjni.WithEnv(func(env androidjni.Env) error {
		return env.WithLocalFrame(8, func() error {
			callErr = env.CallVoid(h.ref, mOpenExternal,
				androidjni.Obj(env.NewJString(uriOrPath)),
				androidjni.Obj(env.NewJString(mimeType)))
			return nil
		})
	})
	if envErr != nil {
		return envErr
	}
	if callErr != nil {
		if callErr.Error() == "" {
			return errors.New("android openExternal failed")
		}
		return callErr
	}
	return nil
}

func (h *hostAdapter) ShapeText(text string, size, scale float32) []byte {
	var out []byte
	_ = androidjni.WithEnv(func(env androidjni.Env) error {
		return env.WithLocalFrame(8, func() error {
			var err error
			out, err = env.CallBytes(h.ref, mShapeText,
				androidjni.Obj(env.NewJString(text)),
				androidjni.Float(size),
				androidjni.Float(scale))
			return err
		})
	})
	return out
}
