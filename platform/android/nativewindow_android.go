//go:build android && cgo

package android

import (
	"fmt"
	"image"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const windowFormatRGBA8888 int32 = 1

// aNativeWindowBuffer mirrors ANativeWindow_Buffer from <android/native_window.h>.
type aNativeWindowBuffer struct {
	width    int32
	height   int32
	stride   int32
	format   int32
	bits     uintptr
	reserved [6]uint32
}

var (
	libAndroidOnce            sync.Once
	libAndroidErr             error
	aNativeWindowRelease      func(window uintptr)
	aNativeWindowSetGeometry  func(window uintptr, width, height, format int32) int32
	aNativeWindowLock         func(window uintptr, outBuffer *aNativeWindowBuffer, inOutDirtyBounds uintptr) int32
	aNativeWindowUnlockAndPst func(window uintptr) int32
)

func loadLibAndroid() error {
	libAndroidOnce.Do(func() {
		lib, err := purego.Dlopen("libandroid.so", purego.RTLD_LAZY)
		if err != nil {
			libAndroidErr = fmt.Errorf("android: dlopen libandroid.so: %w", err)
			return
		}
		purego.RegisterLibFunc(&aNativeWindowRelease, lib, "ANativeWindow_release")
		purego.RegisterLibFunc(&aNativeWindowSetGeometry, lib, "ANativeWindow_setBuffersGeometry")
		purego.RegisterLibFunc(&aNativeWindowLock, lib, "ANativeWindow_lock")
		purego.RegisterLibFunc(&aNativeWindowUnlockAndPst, lib, "ANativeWindow_unlockAndPost")
	})
	return libAndroidErr
}

type nativeWindowPresenter struct {
	configuredWindow uintptr
	configuredW      int
	configuredH      int
}

func newDefaultPresenter() surfacePresenter {
	return &nativeWindowPresenter{}
}

func (p *nativeWindowPresenter) present(window uintptr, img *image.RGBA) error {
	if window == 0 || img == nil {
		return nil
	}
	if err := loadLibAndroid(); err != nil {
		return err
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	if p.configuredWindow != window || p.configuredW != w || p.configuredH != h {
		if rc := aNativeWindowSetGeometry(window, int32(w), int32(h), windowFormatRGBA8888); rc != 0 {
			return fmt.Errorf("android: ANativeWindow_setBuffersGeometry failed (%d)", rc)
		}
		p.configuredWindow, p.configuredW, p.configuredH = window, w, h
	}
	var buf aNativeWindowBuffer
	if rc := aNativeWindowLock(window, &buf, 0); rc != 0 {
		return fmt.Errorf("android: ANativeWindow_lock failed (%d)", rc)
	}
	if buf.bits != 0 && buf.width > 0 && buf.height > 0 && buf.stride > 0 {
		copyW := min(w, int(buf.width))
		copyH := min(h, int(buf.height))
		dstStrideBytes := int(buf.stride) * 4
		rowBytes := copyW * 4
		totalDstBytes := int(buf.height) * dstStrideBytes
		// SAFETY: buf.bits is locked by ANativeWindow_lock until unlockAndPost.
		dst := unsafe.Slice((*byte)(unsafe.Add(nil, buf.bits)), totalDstBytes)
		if dstStrideBytes == img.Stride && copyW == w {
			copy(dst[:copyH*rowBytes], img.Pix[:copyH*rowBytes])
		} else {
			for y := 0; y < copyH; y++ {
				srcOff := y * img.Stride
				dstOff := y * dstStrideBytes
				copy(dst[dstOff:dstOff+rowBytes], img.Pix[srcOff:srcOff+rowBytes])
			}
		}
	}
	if rc := aNativeWindowUnlockAndPst(window); rc != 0 {
		return fmt.Errorf("android: ANativeWindow_unlockAndPost failed (%d)", rc)
	}
	return nil
}

func (p *nativeWindowPresenter) release(window uintptr) {
	if window == 0 {
		return
	}
	if p.configuredWindow == window {
		p.configuredWindow, p.configuredW, p.configuredH = 0, 0, 0
	}
	if loadLibAndroid() == nil && aNativeWindowRelease != nil {
		aNativeWindowRelease(window)
	}
}
