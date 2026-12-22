//go:build linux

package linux

import (
	"os"
	"strings"
	"sync"
	"time"

	"github.com/banditmoscow1337/nativeforms/platform"
)

const (
	fdoApplicationIface    = "org.freedesktop.Application"
	fdoAppIntrospectXML    = `<!DOCTYPE node PUBLIC "-//freedesktop//DTD D-BUS Object Introspection 1.0//EN" "http://www.freedesktop.org/standards/dbus/1.0/introspect.dtd"><node><interface name="org.freedesktop.Application"><method name="Activate"><arg name="platform_data" type="a{sv}" direction="in"/></method><method name="Open"><arg name="uris" type="as" direction="in"/><arg name="platform_data" type="a{sv}" direction="in"/></method></interface><interface name="org.freedesktop.DBus.Introspectable"><method name="Introspect"><arg name="xml_data" type="s" direction="out"/></method></interface></node>`
)

// DispatchDeepLink delivers a deep-link URI to the handler registered via
// [App.OnDeepLink] on the Linux UI thread, or buffers it until a handler is
// installed. It is safe for concurrent use.
func (a *App) DispatchDeepLink(uri string) {
	a.dispatchDeepLink(uri)
}

func (a *App) dispatchLaunchArgs(args []string) {
	for _, uri := range platform.ExtractDeepLinkURIs(args) {
		a.dispatchDeepLink(uri)
	}
}

type linuxDeepLinkHost struct {
	app      *App
	mu       sync.Mutex
	conn     *dbConn
	closed   bool
	stopOnce sync.Once
}

func (a *App) startDeepLinkHost() {
	if a == nil {
		return
	}
	host := &linuxDeepLinkHost{app: a}
	a.deepLinkMu.Lock()
	a.deepLinkHost = host
	a.deepLinkMu.Unlock()
	go host.run()
}

func (a *App) stopDeepLinkHost() {
	if a == nil {
		return
	}
	a.deepLinkMu.Lock()
	host := a.deepLinkHost
	a.deepLinkHost = nil
	a.deepLinkMu.Unlock()
	if host != nil {
		host.close()
	}
}

func (h *linuxDeepLinkHost) close() {
	if h == nil {
		return
	}
	h.stopOnce.Do(func() {
		h.mu.Lock()
		h.closed = true
		conn := h.conn
		h.conn = nil
		h.mu.Unlock()
		if conn != nil {
			conn.close()
		}
	})
}

func (h *linuxDeepLinkHost) run() {
	conn, err := openDBus(sessionBusAddress())
	if err != nil {
		return
	}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		conn.close()
		return
	}
	h.conn = conn
	h.mu.Unlock()

	if busName := linuxDeepLinkBusName(os.Getenv); busName != "" {
		// Best-effort registration for .desktop DBusActivatable=true apps;
		// ignore errors if another instance owns the name or bus rejects it.
		_, _ = conn.call(
			"org.freedesktop.DBus",
			"/org/freedesktop/DBus",
			"org.freedesktop.DBus",
			"RequestName",
			[]dbValue{{"s", busName}, {"u", uint32(0)}},
			nil,
			2*time.Second,
		)
	}

	for {
		select {
		case in := <-conn.incoming:
			if in.err != nil {
				return
			}
			if in.message.kind == 1 {
				h.handleCall(conn, in.message)
			}
		case <-conn.done:
			return
		}
	}
}

func (h *linuxDeepLinkHost) handleCall(conn *dbConn, m dbMessage) {
	switch m.iface {
	case dbusIntroIface:
		if m.member == "Introspect" {
			_ = conn.sendReply(m.sender, m.serial, []dbValue{{"s", fdoAppIntrospectXML}})
			return
		}
	case fdoApplicationIface, "":
		switch m.member {
		case "Open":
			for _, uri := range extractOpenURIs(m.args) {
				if h.app != nil {
					h.app.dispatchDeepLink(uri)
				}
			}
			_ = conn.sendReply(m.sender, m.serial, nil)
			return
		case "Activate":
			_ = conn.sendReply(m.sender, m.serial, nil)
			return
		}
	}
	_ = conn.sendError(m.sender, m.serial, "org.freedesktop.DBus.Error.UnknownMethod", "unknown method")
}

func extractOpenURIs(args []any) []string {
	if len(args) == 0 {
		return nil
	}
	rawList, ok := args[0].([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, item := range rawList {
		if s, ok := item.(string); ok {
			if trimmed := strings.TrimSpace(s); trimmed != "" {
				out = append(out, trimmed)
			}
		}
	}
	return out
}

func linuxDeepLinkBusName(getenv func(string) string) string {
	for _, key := range []string{"NATIVEFORMS_APP_ID", "FLATPAK_ID"} {
		if id := strings.TrimSpace(getenv(key)); validDBusAppID(id) {
			return id
		}
	}
	return ""
}

func validDBusAppID(id string) bool {
	if len(id) == 0 || len(id) > 255 || !strings.Contains(id, ".") {
		return false
	}
	for _, part := range strings.Split(id, ".") {
		if len(part) == 0 {
			return false
		}
		for i := 0; i < len(part); i++ {
			c := part[i]
			isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
			isDigit := c >= '0' && c <= '9'
			if i == 0 && isDigit {
				return false
			}
			if !isAlpha && !isDigit && c != '_' && c != '-' {
				return false
			}
		}
	}
	return true
}
