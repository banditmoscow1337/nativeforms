//go:build windows && (amd64 || arm64)

package windows

import (
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	personalizeRegPath = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`
	appsUseLightValue  = "AppsUseLightTheme"
)

func parseAppsUseLightTheme(val uint32, ok bool) bool {
	return ok && val == 0
}

func parseSettingChangeUTF16(units []uint16) bool {
	end := len(units)
	for i, u := range units {
		if u == 0 {
			end = i
			break
		}
	}
	return strings.EqualFold(string(utf16.Decode(units[:end])), "ImmersiveColorSet")
}

func isThemeSettingChange(lp uintptr) bool {
	if lp == 0 {
		return true
	}
	var units [64]uint16
	n := 0
	for n < len(units) {
		u := *(*uint16)(unsafe.Add(nil, lp+uintptr(n)*2))
		if u == 0 {
			break
		}
		units[n] = u
		n++
	}
	return parseSettingChangeUTF16(units[:n])
}

func querySystemDarkMode() bool {
	apiOnce.Do(func() { apiError = load() })
	if win.regGetValue == 0 {
		return false
	}
	subKey, err := wide(personalizeRegPath)
	if err != nil {
		return false
	}
	valueName, err := wide(appsUseLightValue)
	if err != nil {
		return false
	}
	var dword uint32
	size := uint32(unsafe.Sizeof(dword))
	ret, _, _ := syscall.SyscallN(
		win.regGetValue,
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(&subKey[0])),
		uintptr(unsafe.Pointer(&valueName[0])),
		rrfRtRegDword,
		0,
		uintptr(unsafe.Pointer(&dword)),
		uintptr(unsafe.Pointer(&size)),
	)
	keep(subKey, valueName)
	return parseAppsUseLightTheme(dword, ret == 0)
}

// DarkMode reports whether Windows currently prefers a dark app theme
// (HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize\AppsUseLightTheme == 0).
func (a *App) DarkMode() bool {
	if a == nil {
		return false
	}
	if a.darkModeKnown.Load() {
		return a.darkMode.Load()
	}
	dark := querySystemDarkMode()
	a.darkMode.Store(dark)
	a.darkModeKnown.Store(true)
	return dark
}

// OnThemeChanged registers a callback invoked on the Win32 UI thread when
// Windows switches between dark and light app theme. Passing nil clears the
// handler.
func (a *App) OnThemeChanged(fn func(dark bool)) {
	if a == nil {
		return
	}
	a.themeMu.Lock()
	a.themeHandler = fn
	a.themeMu.Unlock()
}

func (a *App) refreshTheme() {
	if a == nil {
		return
	}
	a.applyTheme(querySystemDarkMode())
}

func (a *App) applyTheme(dark bool) {
	if a == nil {
		return
	}
	prevKnown := a.darkModeKnown.Swap(true)
	prevDark := a.darkMode.Swap(dark)
	if prevKnown && prevDark == dark {
		return
	}
	a.themeMu.Lock()
	fn := a.themeHandler
	a.themeMu.Unlock()
	if fn != nil {
		if a.running.Load() {
			a.runOnUI(func() { fn(dark) })
		} else {
			fn(dark)
		}
	}
}
