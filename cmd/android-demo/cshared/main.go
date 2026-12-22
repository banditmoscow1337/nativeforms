//go:build android && cgo

// Command cshared builds the nativeForms Android demo as a direct NDK
// c-shared library (libnativeforms_demo.so) using androidjni and
// platform/android/jni (without gomobile).
package main

import (
	"github.com/banditmoscow1337/nativeforms/cmd/android-demo/mobile"
	"github.com/banditmoscow1337/nativeforms/platform/android"
	nfjni "github.com/banditmoscow1337/nativeforms/platform/android/jni"
)

func init() {
	nfjni.RegisterFactory(func(host android.HostCallbacks) (nfjni.Bridge, func(), error) {
		sess, err := mobile.NewSession(host)
		if err != nil {
			return nil, nil, err
		}
		return sess, sess.Close, nil
	})
}

func main() {}
