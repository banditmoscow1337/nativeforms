//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"

	ui "github.com/banditmoscow1337/nativeforms/core"
)

// SetTray installs or updates the Windows notification area (system tray) icon
// and context menu.
func (a *App) SetTray(options TrayOptions) error {
	if a == nil {
		return fmt.Errorf("windows: nil app")
	}
	copied := options
	copied.Menu = append([]ui.MenuItem(nil), options.Menu...)
	a.trayMu.Lock()
	a.tray = &copied
	a.trayMu.Unlock()
	a.runOnUI(a.syncTray)
	return nil
}

// RemoveTray removes the Windows system tray icon and releases any custom HICON.
func (a *App) RemoveTray() {
	if a == nil {
		return
	}
	a.trayMu.Lock()
	a.tray = nil
	a.trayMu.Unlock()
	a.runOnUI(a.syncTray)
}

// TrayAnchor returns the screen rectangle of the Windows notification area
// icon in top-left logical coordinates when Shell_NotifyIconGetRect succeeds.
func (a *App) TrayAnchor() (ui.Rect, bool) {
	if a == nil || !a.running.Load() || win.shellNotifyIconGetRect == 0 {
		return ui.Rect{}, false
	}
	query := func() (ui.Rect, bool) {
		if !a.trayAdded || a.trayHWND == 0 {
			return ui.Rect{}, false
		}
		a.trayIdent = notifyIconIdentifier{
			Size: uint32(unsafe.Sizeof(notifyIconIdentifier{})),
			HWND: a.trayHWND,
			ID:   1,
		}
		a.trayRect = rect{}
		hr, _, _ := syscall.SyscallN(
			win.shellNotifyIconGetRect,
			uintptr(unsafe.Pointer(&a.trayIdent)),
			uintptr(unsafe.Pointer(&a.trayRect)),
		)
		keep(a)
		if int32(hr) < 0 {
			return ui.Rect{}, false
		}
		w := a.trayRect.Right - a.trayRect.Left
		h := a.trayRect.Bottom - a.trayRect.Top
		if w <= 0 || h <= 0 {
			return ui.Rect{}, false
		}
		scale := float32(1)
		if len(a.windows) > 0 && a.windows[0] != nil {
			scale = a.windows[0].dpiScale()
		}
		return ui.Rect{
			X: float32(a.trayRect.Left) / scale,
			Y: float32(a.trayRect.Top) / scale,
			W: float32(w) / scale,
			H: float32(h) / scale,
		}, true
	}
	if uint32(call(win.getCurrentThreadId)) == a.threadID.Load() {
		return query()
	}
	type result struct {
		r  ui.Rect
		ok bool
	}
	ch := make(chan result, 1)
	a.Post(func() {
		r, ok := query()
		ch <- result{r: r, ok: ok}
	})
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case res := <-ch:
			return res.r, res.ok
		case <-ticker.C:
			if !a.running.Load() || a.queue.Quitting() {
				return ui.Rect{}, false
			}
		}
	}
}

// SetTrayTitle updates the tray title/tooltip when a tray item is active.
func (a *App) SetTrayTitle(title string) {
	if a == nil {
		return
	}
	a.trayMu.Lock()
	if a.tray != nil {
		a.tray.Title = title
	}
	a.trayMu.Unlock()
	a.runOnUI(a.syncTray)
}

func (a *App) invokeTrayClick() {
	a.trayMu.Lock()
	var fn func()
	if a.tray != nil {
		if a.tray.OnClick != nil {
			fn = a.tray.OnClick
		} else if len(a.tray.Menu) > 0 && a.tray.Menu[0].Action != nil {
			fn = a.tray.Menu[0].Action
		}
	}
	a.trayMu.Unlock()
	if fn != nil {
		fn()
	}
}

func (a *App) showTrayMenu(hwnd uintptr) {
	a.trayMu.Lock()
	var items []ui.MenuItem
	if a.tray != nil && len(a.tray.Menu) > 0 {
		items = append([]ui.MenuItem(nil), a.tray.Menu...)
	}
	a.trayMu.Unlock()
	if len(items) == 0 {
		a.invokeTrayClick()
		return
	}
	if win.createPopupMenu == 0 || win.appendMenu == 0 || win.trackPopupMenu == 0 || win.destroyMenu == 0 {
		a.invokeTrayClick()
		return
	}
	menu := call(win.createPopupMenu)
	if menu == 0 {
		return
	}
	defer call(win.destroyMenu, menu)

	for i, item := range items {
		if item.Separator || item.Label == "-" {
			call(win.appendMenu, menu, mfSeparator, 0, 0)
			continue
		}
		label := item.Label
		if item.Shortcut != "" {
			label = label + "\t" + item.Shortcut
		}
		wLabel, err := wide(label)
		if err != nil {
			continue
		}
		flags := uintptr(mfString)
		if item.Disabled {
			flags |= mfDisabled | mfGrayed
		}
		if item.Checked {
			flags |= mfChecked
		}
		_, _, _ = syscall.SyscallN(win.appendMenu, menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(&wLabel[0])))
		keep(wLabel)
	}
	if win.getCursorPos != 0 {
		_, _, _ = syscall.SyscallN(win.getCursorPos, uintptr(unsafe.Pointer(&a.trayCursor)))
	}
	if win.setForegroundWindow != 0 {
		call(win.setForegroundWindow, hwnd)
	}
	cmd := int(call(win.trackPopupMenu, menu, tpmRightButton|tpmBottomAlign|tpmNonotify|tpmReturnCmd,
		uintptr(a.trayCursor.X), uintptr(a.trayCursor.Y), 0, hwnd, 0))
	call(win.postMessage, hwnd, 0, 0, 0)
	keep(a)
	if cmd > 0 && cmd <= len(items) {
		selected := items[cmd-1]
		if !selected.Disabled && selected.Action != nil {
			selected.Action()
		}
	}
}

func (a *App) makeTrayIcon(res *ui.ImageResource) uintptr {
	if res == nil || win.createDIBSection == 0 || win.createBitmap == 0 || win.createIconIndirect == 0 || win.deleteObject == 0 {
		return 0
	}
	b := res.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 || w > 256 || h > 256 {
		return 0
	}
	a.iconBMI = bitmapInfo{
		Size:        bitmapInfoHeaderSize,
		Width:       int32(w),
		Height:      -int32(h),
		Planes:      1,
		BitCount:    32,
		Compression: biRGB,
	}
	var bits unsafe.Pointer
	colorBmp, _, _ := syscall.SyscallN(win.createDIBSection, 0, uintptr(unsafe.Pointer(&a.iconBMI)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if colorBmp == 0 || bits == nil {
		if colorBmp != 0 {
			call(win.deleteObject, colorBmp)
		}
		return 0
	}
	defer call(win.deleteObject, colorBmp)

	dst := unsafe.Slice((*byte)(bits), w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := res.RGBAAt(b.Min.X+x, b.Min.Y+y)
			i := (y*w + x) * 4
			dst[i], dst[i+1], dst[i+2], dst[i+3] = c.B, c.G, c.R, c.A
		}
	}
	maskBmp := call(win.createBitmap, uintptr(w), uintptr(h), 1, 1, 0)
	if maskBmp == 0 {
		return 0
	}
	defer call(win.deleteObject, maskBmp)

	a.iconInfo = iconInfo{
		Icon:       1,
		MaskBitmap: maskBmp,
		ColorBmp:   colorBmp,
	}
	hicon, _, _ := syscall.SyscallN(win.createIconIndirect, uintptr(unsafe.Pointer(&a.iconInfo)))
	keep(a)
	return hicon
}

func (a *App) destroyCustomTrayIcon() {
	if a.trayIcon != 0 && win.destroyIcon != 0 {
		call(win.destroyIcon, a.trayIcon)
		a.trayIcon = 0
	}
}

func (a *App) ensureTrayHostHWND() uintptr {
	if a.trayHostHWND != 0 {
		return a.trayHostHWND
	}
	if win.createWindow == 0 || len(className) == 0 {
		return 0
	}
	title, err := wide("nativeFormsTrayHost")
	if err != nil {
		return 0
	}
	hInstance := call(win.getModuleHandle, 0)
	hwnd, _, _ := syscall.SyscallN(
		win.createWindow,
		0,
		uintptr(unsafe.Pointer(&className[0])),
		uintptr(unsafe.Pointer(&title[0])),
		0,
		0, 0, 0, 0,
		0, 0, hInstance, 0,
	)
	keep(className, title)
	if hwnd == 0 {
		return 0
	}
	trayAppsMu.Lock()
	trayAppsByHandle[hwnd] = a
	trayAppsMu.Unlock()
	a.trayHostHWND = hwnd
	return hwnd
}

func (a *App) destroyTrayHostHWND() {
	hwnd := a.trayHostHWND
	if hwnd == 0 {
		return
	}
	a.trayHostHWND = 0
	trayAppsMu.Lock()
	delete(trayAppsByHandle, hwnd)
	trayAppsMu.Unlock()
	if win.destroyWindow != 0 {
		call(win.destroyWindow, hwnd)
	}
}

func (a *App) syncTray() {
	if win.shellNotifyIcon == 0 {
		return
	}
	a.trayMu.Lock()
	opts := a.tray
	a.trayMu.Unlock()
	if opts == nil {
		if a.trayAdded && a.trayHWND != 0 {
			a.nid = notifyIconData{
				Size: uint32(unsafe.Sizeof(notifyIconData{})),
				HWND: a.trayHWND,
				ID:   1,
			}
			_, _, _ = syscall.SyscallN(win.shellNotifyIcon, nimDelete, uintptr(unsafe.Pointer(&a.nid)))
			keep(a)
			a.trayAdded = false
			a.trayHWND = 0
		}
		a.destroyCustomTrayIcon()
		return
	}
	hwnd := a.ensureTrayHostHWND()
	if hwnd == 0 {
		for _, w := range a.windows {
			if h := w.hwnd.Load(); h != 0 {
				hwnd = h
				break
			}
		}
	}
	if hwnd == 0 {
		return
	}
	if a.trayAdded && a.trayHWND != 0 && a.trayHWND != hwnd {
		a.nid = notifyIconData{
			Size: uint32(unsafe.Sizeof(notifyIconData{})),
			HWND: a.trayHWND,
			ID:   1,
		}
		_, _, _ = syscall.SyscallN(win.shellNotifyIcon, nimDelete, uintptr(unsafe.Pointer(&a.nid)))
		a.trayAdded = false
		a.trayHWND = 0
	}
	tip := opts.Tooltip
	if tip == "" {
		tip = opts.Title
	}
	if tip == "" {
		tip = "nativeForms"
	}
	a.destroyCustomTrayIcon()
	icon := a.makeTrayIcon(opts.Icon)
	if icon != 0 {
		a.trayIcon = icon
	} else {
		icon = call(win.loadIcon, 0, idiApplication)
	}
	a.nid = notifyIconData{
		Size:            uint32(unsafe.Sizeof(notifyIconData{})),
		HWND:            hwnd,
		ID:              1,
		Flags:           nifMessage | nifIcon | nifTip,
		CallbackMessage: wmTrayCallback,
		Icon:            icon,
	}
	if wTip, err := wide(tip); err == nil {
		copy(a.nid.Tip[:], wTip)
	}
	action := uintptr(nimAdd)
	if a.trayAdded && a.trayHWND == hwnd {
		action = nimModify
	}
	_, _, _ = syscall.SyscallN(win.shellNotifyIcon, action, uintptr(unsafe.Pointer(&a.nid)))
	keep(a)
	a.trayAdded = true
	a.trayHWND = hwnd
}
