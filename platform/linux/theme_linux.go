//go:build linux

package linux

import (
	"sync"
	"time"
)

const (
	portalSettingsIface      = "org.freedesktop.portal.Settings"
	portalAppearanceNS       = "org.freedesktop.appearance"
	portalColorSchemeKey     = "color-scheme"
	portalSettingsMatchRule  = "type='signal',sender='org.freedesktop.portal.Desktop',interface='org.freedesktop.portal.Settings',member='SettingChanged'"
)

func parsePortalColorScheme(val any) (bool, bool) {
	// org.freedesktop.portal.Settings.Read returns a nested variant (v -> v -> u),
	// while SettingChanged passes a single variant (v -> u). Unwrap up to 3 levels.
	cur := val
	for i := 0; i < 3; i++ {
		if dv, ok := cur.(dbValue); ok {
			cur = dv.value
			continue
		}
		break
	}
	code, ok := cur.(uint32)
	if !ok {
		return false, false
	}
	return code == 1, true
}

func parseThemeSettingSignal(m dbMessage) (bool, bool) {
	if m.iface != portalSettingsIface || m.member != "SettingChanged" || len(m.args) < 3 {
		return false, false
	}
	ns, _ := m.args[0].(string)
	key, _ := m.args[1].(string)
	if ns != portalAppearanceNS || key != portalColorSchemeKey {
		return false, false
	}
	return parsePortalColorScheme(m.args[2])
}

func queryPortalDarkMode() (bool, bool) {
	b, err := openDBus(sessionBusAddress())
	if err != nil {
		return false, false
	}
	defer b.close()
	vals, err := b.call(
		portalName,
		portalPath,
		portalSettingsIface,
		"Read",
		[]dbValue{{"s", portalAppearanceNS}, {"s", portalColorSchemeKey}},
		nil,
		300*time.Millisecond,
	)
	if err != nil || len(vals) == 0 {
		return false, false
	}
	return parsePortalColorScheme(vals[0])
}

// DarkMode reports whether the Linux desktop portal currently prefers a dark
// appearance (org.freedesktop.appearance / color-scheme == 1).
func (a *App) DarkMode() bool {
	if a == nil {
		return false
	}
	if a.darkModeKnown.Load() {
		return a.darkMode.Load()
	}
	dark, _ := queryPortalDarkMode()
	a.darkMode.Store(dark)
	a.darkModeKnown.Store(true)
	return dark
}

// OnThemeChanged registers a callback invoked on the Linux UI thread when the
// desktop portal emits org.freedesktop.portal.Settings.SettingChanged for
// org.freedesktop.appearance / color-scheme. Passing nil clears the handler.
func (a *App) OnThemeChanged(fn func(dark bool)) {
	if a == nil {
		return
	}
	a.themeMu.Lock()
	a.themeHandler = fn
	a.themeMu.Unlock()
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
			a.Post(func() { fn(dark) })
		} else {
			fn(dark)
		}
	}
}

type linuxThemeMonitor struct {
	app      *App
	mu       sync.Mutex
	conn     *dbConn
	closed   bool
	stopOnce sync.Once
}

func (a *App) startThemeMonitor() {
	if a == nil {
		return
	}
	mon := &linuxThemeMonitor{app: a}
	a.themeMu.Lock()
	a.themeMonitor = mon
	a.themeMu.Unlock()
	go mon.run()
}

func (a *App) stopThemeMonitor() {
	if a == nil {
		return
	}
	a.themeMu.Lock()
	mon := a.themeMonitor
	a.themeMonitor = nil
	a.themeMu.Unlock()
	if mon != nil {
		mon.close()
	}
}

func (m *linuxThemeMonitor) close() {
	if m == nil {
		return
	}
	m.stopOnce.Do(func() {
		m.mu.Lock()
		m.closed = true
		conn := m.conn
		m.conn = nil
		m.mu.Unlock()
		if conn != nil {
			conn.close()
		}
	})
}

func (m *linuxThemeMonitor) run() {
	conn, err := openDBus(sessionBusAddress())
	if err != nil {
		return
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		conn.close()
		return
	}
	m.conn = conn
	m.mu.Unlock()

	if vals, err := conn.call(
		portalName,
		portalPath,
		portalSettingsIface,
		"Read",
		[]dbValue{{"s", portalAppearanceNS}, {"s", portalColorSchemeKey}},
		nil,
		500*time.Millisecond,
	); err == nil && len(vals) > 0 {
		if dark, ok := parsePortalColorScheme(vals[0]); ok && m.app != nil {
			m.app.darkMode.Store(dark)
			m.app.darkModeKnown.Store(true)
		}
	}
	if err := conn.match(portalSettingsMatchRule); err != nil {
		return
	}
	for {
		select {
		case in := <-conn.incoming:
			if in.err != nil {
				return
			}
			if in.message.kind == 4 {
				if dark, ok := parseThemeSettingSignal(in.message); ok && m.app != nil {
					m.app.applyTheme(dark)
				}
			}
		case <-conn.done:
			return
		}
	}
}
