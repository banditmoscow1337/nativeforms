//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"image"
	"syscall"
	"time"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/internal/vksurface"
	"github.com/banditmoscow1337/nativeforms/platform"
	"github.com/banditmoscow1337/nativeforms/render"
	"github.com/banditmoscow1337/nativeforms/software"
)

func (w *Window) releaseDIB() {
	w.dib = nil
	if w.memDC != 0 && w.oldBitmap != 0 {
		call(win.selectObject, w.memDC, w.oldBitmap)
		w.oldBitmap = 0
	}
	if w.dibBitmap != 0 {
		call(win.deleteObject, w.dibBitmap)
		w.dibBitmap = 0
	}
	if w.memDC != 0 {
		call(win.deleteDC, w.memDC)
		w.memDC = 0
	}
	w.dibBitsPtr = nil
}

func (w *Window) ensureBuffers(dc uintptr, width, height int) bool {
	if w.fbWidth == width && w.fbHeight == height && w.framebuffer != nil && len(w.dib) == width*height*4 {
		return false
	}
	w.releaseDIB()
	w.framebuffer = nil
	needed := width * height * 4
	if cap(w.fbPix) < needed {
		w.fbPix = nil
		w.fbPix = make([]byte, needed)
	} else {
		w.fbPix = w.fbPix[:needed]
	}
	w.framebuffer = &image.RGBA{
		Pix:    w.fbPix,
		Stride: width * 4,
		Rect:   image.Rect(0, 0, width, height),
	}
	w.bmi = bitmapInfo{
		Size:        bitmapInfoHeaderSize,
		Width:       int32(width),
		Height:      -int32(height),
		Planes:      1,
		BitCount:    32,
		Compression: biRGB,
	}
	if win.createCompatibleDC != 0 && win.createDIBSection != 0 && win.selectObject != 0 && win.bitBlt != 0 {
		memDC := call(win.createCompatibleDC, dc)
		if memDC != 0 {
			w.dibBitsPtr = nil
			hbmp, _, _ := syscall.SyscallN(win.createDIBSection, memDC, uintptr(unsafe.Pointer(&w.bmi)), dibRGBColors, uintptr(unsafe.Pointer(&w.dibBitsPtr)), 0, 0)
			if hbmp != 0 && w.dibBitsPtr != nil {
				w.memDC = memDC
				w.dibBitmap = hbmp
				w.oldBitmap = call(win.selectObject, memDC, hbmp)
				w.dib = unsafe.Slice((*byte)(w.dibBitsPtr), needed)
			} else {
				if hbmp != 0 {
					call(win.deleteObject, hbmp)
				}
				call(win.deleteDC, memDC)
			}
		}
	}
	if w.dib == nil {
		if cap(w.dibFallback) < needed {
			w.dibFallback = nil
			w.dibFallback = make([]byte, needed)
		} else {
			w.dibFallback = w.dibFallback[:needed]
		}
		w.dib = w.dibFallback
	}
	w.fbWidth, w.fbHeight = width, height
	w.dibValid = false
	keep(w)
	return true
}

func (w *Window) paint(hwnd, dc uintptr) error {
	if w.painting {
		return nil
	}
	w.painting = true
	defer func() { w.painting = false }()

	if r, _, _ := syscall.SyscallN(win.getClientRect, hwnd, uintptr(unsafe.Pointer(&w.clientRect))); r == 0 {
		keep(w)
		return nil
	}
	width, height := int(w.clientRect.Right-w.clientRect.Left), int(w.clientRect.Bottom-w.clientRect.Top)
	if width <= 0 || height <= 0 {
		return nil
	}
	if width > 16384 || height > 16384 || int64(width)*int64(height) > 64*1024*1024 {
		return fmt.Errorf("windows: framebuffer exceeds 64 megapixels")
	}
	w.manager.ProcessPending()
	renderScale := w.scale()
	var frame ui.Frame
	var trace *ui.FrameTrace
	hasFrame := false
	if gpu, ok := w.renderer.(*vksurface.Backend); ok {
		logicalWidth := platform.LogicalSize(width, renderScale)
		logicalHeight := platform.LogicalSize(height, renderScale)
		now := time.Now()
		delta := now.Sub(w.lastFrame).Seconds()
		w.lastFrame = now
		w.manager.BeginFrame(logicalWidth, logicalHeight, delta)
		trace = w.manager.FrameTrace()
		frame = w.manager.Frame()
		hasFrame = true
		gpu.SetDrawableSize(width, height)
		err := gpu.RenderAtScale(frame, nil, renderScale)
		trace.RecordRenderStats(gpu.RenderStats())
		if err == nil {
			trace.RecordDamage(width, height)
			trace.Finish("hardware/vulkan", w.fallbackReason)
			w.armFrameTimer(hwnd)
			return nil
		}
		// Present the same frame in software GDI after any Vulkan failure.
		w.fallbackReason = err.Error()
		fallback, fbErr := render.Failover(gpu, err, func() (render.Backend, error) { return software.New(), nil })
		if fbErr != nil {
			return fmt.Errorf("windows: Vulkan fallback: %w", fbErr)
		}
		w.renderer = fallback
	}
	resized := w.ensureBuffers(dc, width, height)
	if w.lastRenderScale != renderScale {
		w.lastRenderScale = renderScale
		w.dibValid = false
	}
	wasDibValid := w.dibValid && !resized
	if !wasDibValid {
		w.prevList = nil
	}
	rendered := hasFrame || !wasDibValid || w.manager.NeedsFrame()
	var dirty image.Rectangle
	if rendered {
		if !hasFrame {
			logicalWidth := platform.LogicalSize(width, renderScale)
			logicalHeight := platform.LogicalSize(height, renderScale)
			now := time.Now()
			delta := now.Sub(w.lastFrame).Seconds()
			w.lastFrame = now
			w.manager.BeginFrame(logicalWidth, logicalHeight, delta)
			trace = w.manager.FrameTrace()
			frame = w.manager.Frame()
		}
		rasterStart := trace.Start()
		if regionRenderer, ok := w.renderer.(interface {
			RenderAtScaleRegion(ui.Frame, *image.RGBA, float32, image.Rectangle) error
		}); ok {
			list, err := render.Freeze(frame, w.prevList)
			if err != nil {
				return err
			}
			damage := w.framebuffer.Bounds()
			if wasDibValid && w.prevList != nil {
				damage = software.ScaleDamage(list.Damage(), renderScale, w.framebuffer.Bounds())
			}
			w.prevList = list
			if !damage.Empty() {
				if err := regionRenderer.RenderAtScaleRegion(frame, w.framebuffer, renderScale, damage); err != nil {
					return err
				}
			}
			trace.Record(ui.PhaseRaster, rasterStart)
			uploadStart := trace.Start()
			dirty = software.UpdateBGRARegion(w.dib, w.framebuffer, damage)
			trace.RecordDamage(dirty.Dx(), dirty.Dy())
			w.dibValid = true
			trace.Record(ui.PhaseUpload, uploadStart)
		} else {
			err := w.renderer.RenderAtScale(frame, w.framebuffer, renderScale)
			trace.Record(ui.PhaseRaster, rasterStart)
			if err != nil {
				return err
			}
			uploadStart := trace.Start()
			dirty = software.UpdateBGRA(w.dib, w.framebuffer, w.dibValid)
			trace.RecordDamage(dirty.Dx(), dirty.Dy())
			w.dibValid = true
			trace.Record(ui.PhaseUpload, uploadStart)
		}
	}
	fullRect := image.Rect(0, 0, width, height)
	osDirty := image.Rect(int(w.ps.Paint.Left), int(w.ps.Paint.Top), int(w.ps.Paint.Right), int(w.ps.Paint.Bottom)).Intersect(fullRect)
	blitRect := fullRect
	if wasDibValid {
		blitRect = dirty.Union(osDirty).Intersect(fullRect)
	}
	presentStart := trace.Start()
	if w.memDC != 0 && w.dibBitmap != 0 {
		if !blitRect.Empty() {
			if rendered && !dirty.Empty() && win.gdiFlush != 0 {
				call(win.gdiFlush)
			}
			call(win.bitBlt, dc, uintptr(blitRect.Min.X), uintptr(blitRect.Min.Y),
				uintptr(blitRect.Dx()), uintptr(blitRect.Dy()),
				w.memDC, uintptr(blitRect.Min.X), uintptr(blitRect.Min.Y), srccopy)
		}
	} else if len(w.dib) >= width*height*4 {
		w.bmi = bitmapInfo{
			Size:        bitmapInfoHeaderSize,
			Width:       int32(width),
			Height:      -int32(height),
			Planes:      1,
			BitCount:    32,
			Compression: biRGB,
		}
		_, _, _ = syscall.SyscallN(win.stretchDIBits, dc, 0, 0, uintptr(width), uintptr(height), 0, 0,
			uintptr(width), uintptr(height), uintptr(unsafe.Pointer(&w.dib[0])), uintptr(unsafe.Pointer(&w.bmi)), dibRGBColors, srccopy)
	}
	trace.Record(ui.PhasePresent, presentStart)
	keep(w)
	if rendered {
		trace.Finish("software/gdi", w.fallbackReason)
		w.armFrameTimer(hwnd)
	}
	return nil
}

func (w *Window) syncCandidateIfNeeded(hwnd uintptr) {
	if !w.manager.TextInputFocused() {
		return
	}
	caret, ok := w.manager.FocusedCaretRect()
	if !ok {
		return
	}
	scale := w.scale()
	if caret != w.lastCaretRect || scale != w.lastCaretScale {
		w.lastCaretRect = caret
		w.lastCaretScale = scale
		w.placeCandidate(hwnd)
	}
}
