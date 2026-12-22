//go:build darwin && (amd64 || arm64)

package darwin

import (
	"strings"

	"github.com/ebitengine/purego/objc"
)

const appleInterfaceThemeChangedNotification = "AppleInterfaceThemeChangedNotification"

func parseAppearanceDarkMode(name string) bool {
	return strings.Contains(strings.ToLower(strings.TrimSpace(name)), "dark")
}

func querySystemDarkMode() bool {
	if loadAppKit() != nil {
		return false
	}
	pool := msgSend0(clsNSAutoreleasePool, selNew)
	defer msgSend0(pool, selDrain)
	if onMainThread() != 0 {
		app := class("NSApplication").Send(selector("sharedApplication"))
		if app != 0 {
			appearance := app.Send(selector("effectiveAppearance"))
			if appearance != 0 {
				names := class("NSMutableArray").Send(selector("arrayWithCapacity:"), uint64(2))
				if names != 0 {
					names.Send(selector("addObject:"), nsString("NSAppearanceNameAqua"))
					names.Send(selector("addObject:"), nsString("NSAppearanceNameDarkAqua"))
					if match := appearance.Send(selector("bestMatchFromAppearancesWithNames:"), names); match != 0 {
						return parseAppearanceDarkMode(stringValue(match))
					}
				}
				if name := appearance.Send(selector("name")); name != 0 {
					return parseAppearanceDarkMode(stringValue(name))
				}
			}
		}
	}
	defaults := class("NSUserDefaults").Send(selector("standardUserDefaults"))
	if defaults != 0 {
		if style := defaults.Send(selector("stringForKey:"), nsString("AppleInterfaceStyle")); style != 0 {
			return parseAppearanceDarkMode(stringValue(style))
		}
	}
	return false
}

// DarkMode reports whether macOS currently prefers a dark appearance.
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

// OnThemeChanged registers a callback invoked on the AppKit main thread when
// macOS switches between dark and light appearance. Passing nil clears the
// handler.
func (a *App) OnThemeChanged(fn func(dark bool)) {
	if a == nil {
		return
	}
	a.themeMu.Lock()
	a.themeHandler = fn
	a.themeMu.Unlock()
}

func (a *App) registerThemeObserver() {
	if a == nil || appDelegateID == 0 || a.themeObserverRegistered {
		return
	}
	center := class("NSDistributedNotificationCenter").Send(selector("defaultCenter"))
	if center == 0 {
		return
	}
	center.Send(
		selector("addObserver:selector:name:object:"),
		appDelegateID,
		selector("interfaceThemeChanged:"),
		nsString(appleInterfaceThemeChangedNotification),
		objc.ID(0),
	)
	a.themeObserverRegistered = true
}

func (a *App) unregisterThemeObserver() {
	if a == nil || appDelegateID == 0 || !a.themeObserverRegistered {
		return
	}
	center := class("NSDistributedNotificationCenter").Send(selector("defaultCenter"))
	if center != 0 {
		center.Send(
			selector("removeObserver:name:object:"),
			appDelegateID,
			nsString(appleInterfaceThemeChangedNotification),
			objc.ID(0),
		)
	}
	a.themeObserverRegistered = false
}

func (a *App) handleThemeNotification() {
	if a == nil {
		return
	}
	dark := querySystemDarkMode()
	prevKnown := a.darkModeKnown.Swap(true)
	prevDark := a.darkMode.Swap(dark)
	if prevKnown && prevDark == dark {
		return
	}
	a.themeMu.Lock()
	fn := a.themeHandler
	a.themeMu.Unlock()
	if fn != nil {
		a.runOnMain(func() { fn(dark) })
	}
}
