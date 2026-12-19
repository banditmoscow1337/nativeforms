//go:build !android || !cgo

package android

import "github.com/banditmoscow1337/nativeforms/render"

func newDefaultHardwareBackend() (render.Backend, error) {
	return nil, render.ErrUnavailable
}
