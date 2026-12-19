//go:build !android || !cgo

package android

import "image"

type noopPresenter struct{}

func newDefaultPresenter() surfacePresenter {
	return noopPresenter{}
}

func (noopPresenter) present(uintptr, *image.RGBA) error { return nil }
func (noopPresenter) release(uintptr)                    {}
