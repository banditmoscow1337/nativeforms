//go:build linux

package linux

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
)

const (
	sniObjectPath = "/StatusNotifierItem"
	sniMenuPath   = "/MenuBar"

	sniInterface      = "org.kde.StatusNotifierItem"
	sniWatcherService = "org.kde.StatusNotifierWatcher"
	sniWatcherPath    = "/StatusNotifierWatcher"
	dbusMenuInterface = "com.canonical.dbusmenu"
	dbusPropsIface    = "org.freedesktop.DBus.Properties"
	dbusIntroIface    = "org.freedesktop.DBus.Introspectable"
)

var linuxTraySeq atomic.Uint32

type linuxTray struct {
	app      *App
	conn     *dbConn
	busName  string
	mu       sync.RWMutex
	opts     TrayOptions
	revision uint32
	stopOnce sync.Once
}

func startLinuxTray(app *App, opts TrayOptions) (*linuxTray, error) {
	conn, err := openDBus(sessionBusAddress())
	if err != nil {
		return nil, fmt.Errorf("linux: tray: %w (%v)", platform.ErrUnsupported, err)
	}
	busName := fmt.Sprintf("org.kde.StatusNotifierItem-%d-%d", os.Getpid(), linuxTraySeq.Add(1))
	if _, err := conn.call(
		"org.freedesktop.DBus",
		"/org/freedesktop/DBus",
		"org.freedesktop.DBus",
		"RequestName",
		[]dbValue{{"s", busName}, {"u", uint32(0)}},
		nil,
		2*time.Second,
	); err != nil {
		conn.close()
		return nil, fmt.Errorf("linux: tray: %w (%v)", platform.ErrUnsupported, err)
	}

	copied := opts
	copied.Menu = append([]ui.MenuItem(nil), opts.Menu...)
	t := &linuxTray{
		app:      app,
		conn:     conn,
		busName:  busName,
		opts:     copied,
		revision: 1,
	}

	serial, err := conn.send(
		sniWatcherService,
		sniWatcherPath,
		sniWatcherService,
		"RegisterStatusNotifierItem",
		[]dbValue{{"s", busName}},
		false,
	)
	if err != nil {
		conn.close()
		return nil, fmt.Errorf("linux: tray: %w (%v)", platform.ErrUnsupported, err)
	}

	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	registered := false
	for !registered {
		select {
		case in := <-conn.incoming:
			if in.err != nil {
				conn.close()
				return nil, fmt.Errorf("linux: tray: %w (%v)", platform.ErrUnsupported, in.err)
			}
			m := in.message
			if m.kind == 1 {
				t.handleCall(m)
				continue
			}
			if m.reply == serial {
				if m.kind == 3 {
					conn.close()
					return nil, fmt.Errorf("linux: tray: %w (%s)", platform.ErrUnsupported, m.errName)
				}
				if m.kind == 2 {
					registered = true
				}
			}
		case <-timer.C:
			conn.close()
			return nil, fmt.Errorf("linux: tray: %w (StatusNotifierWatcher timed out)", platform.ErrUnsupported)
		case <-conn.done:
			return nil, fmt.Errorf("linux: tray: %w (dbus closed)", platform.ErrUnsupported)
		}
	}

	go t.serve()
	return t, nil
}

func (t *linuxTray) update(opts TrayOptions) {
	copied := opts
	copied.Menu = append([]ui.MenuItem(nil), opts.Menu...)
	t.mu.Lock()
	t.opts = copied
	t.revision++
	rev := t.revision
	t.mu.Unlock()

	_ = t.conn.sendSignal(sniObjectPath, sniInterface, "NewTitle", nil)
	_ = t.conn.sendSignal(sniObjectPath, sniInterface, "NewIcon", nil)
	_ = t.conn.sendSignal(sniObjectPath, sniInterface, "NewToolTip", nil)
	_ = t.conn.sendSignal(sniObjectPath, sniInterface, "NewStatus", []dbValue{{"s", "Active"}})
	_ = t.conn.sendSignal(sniMenuPath, dbusMenuInterface, "LayoutUpdated", []dbValue{{"u", rev}, {"i", int32(0)}})
}

func (t *linuxTray) close() {
	if t == nil {
		return
	}
	t.stopOnce.Do(func() {
		if t.conn != nil {
			t.conn.close()
		}
	})
}

func (t *linuxTray) serve() {
	for {
		select {
		case in := <-t.conn.incoming:
			if in.err != nil {
				return
			}
			if in.message.kind == 1 {
				t.handleCall(in.message)
			}
		case <-t.conn.done:
			return
		}
	}
}

func (t *linuxTray) snapshot() (TrayOptions, uint32) {
	t.mu.RLock()
	opts := t.opts
	rev := t.revision
	t.mu.RUnlock()
	return opts, rev
}

func (t *linuxTray) handleCall(m dbMessage) {
	switch m.path {
	case sniObjectPath:
		t.handleSNICall(m)
	case sniMenuPath:
		t.handleMenuCall(m)
	default:
		_ = t.conn.sendError(m.sender, m.serial, "org.freedesktop.DBus.Error.UnknownObject", "unknown object path")
	}
}

func (t *linuxTray) handleSNICall(m dbMessage) {
	switch m.iface {
	case dbusIntroIface:
		if m.member == "Introspect" {
			_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"s", sniIntrospectXML}})
			return
		}
	case dbusPropsIface:
		switch m.member {
		case "Get":
			if len(m.args) == 2 {
				iface, _ := m.args[0].(string)
				prop, _ := m.args[1].(string)
				if iface == "" || iface == sniInterface {
					if val, ok := t.sniProperty(prop); ok {
						_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"v", val}})
						return
					}
				}
			}
			_ = t.conn.sendError(m.sender, m.serial, "org.freedesktop.DBus.Error.UnknownProperty", "unknown property")
			return
		case "GetAll":
			_ = t.conn.sendReply(m.sender, m.serial, []dbValue{t.sniAllProperties()})
			return
		}
	case sniInterface, "":
		switch m.member {
		case "Activate":
			opts, _ := t.snapshot()
			fn := opts.OnClick
			if fn == nil && len(opts.Menu) > 0 {
				for _, item := range opts.Menu {
					if !item.Separator && !item.Disabled && item.Action != nil {
						fn = item.Action
						break
					}
				}
			}
			if fn != nil && t.app != nil {
				t.app.Post(fn)
			}
			_ = t.conn.sendReply(m.sender, m.serial, nil)
			return
		case "ContextMenu", "SecondaryActivate", "Scroll":
			_ = t.conn.sendReply(m.sender, m.serial, nil)
			return
		}
	}
	_ = t.conn.sendError(m.sender, m.serial, "org.freedesktop.DBus.Error.UnknownMethod", "unknown method")
}

func (t *linuxTray) handleMenuCall(m dbMessage) {
	switch m.iface {
	case dbusIntroIface:
		if m.member == "Introspect" {
			_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"s", dbusMenuIntrospectXML}})
			return
		}
	case dbusPropsIface:
		switch m.member {
		case "Get":
			if len(m.args) == 2 {
				prop, _ := m.args[1].(string)
				if val, ok := menuProperty(prop); ok {
					_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"v", val}})
					return
				}
			}
			_ = t.conn.sendError(m.sender, m.serial, "org.freedesktop.DBus.Error.UnknownProperty", "unknown property")
			return
		case "GetAll":
			_ = t.conn.sendReply(m.sender, m.serial, []dbValue{dbDict(map[string]dbValue{
				"Version":       {"u", uint32(3)},
				"TextDirection": {"s", "ltr"},
				"Status":        {"s", "normal"},
				"IconThemePath": {"as", []any{}},
			})})
			return
		}
	case dbusMenuInterface, "":
		switch m.member {
		case "GetLayout":
			opts, rev := t.snapshot()
			parentID := int32(0)
			if len(m.args) >= 1 {
				parentID, _ = m.args[0].(int32)
			}
			layout := buildDBusMenuLayout(opts.Menu, parentID)
			_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"u", rev}, layout})
			return
		case "GetGroupProperties":
			opts, _ := t.snapshot()
			var ids []int32
			if len(m.args) >= 1 {
				if rawIDs, ok := m.args[0].([]any); ok {
					for _, raw := range rawIDs {
						if id, ok := raw.(int32); ok {
							ids = append(ids, id)
						}
					}
				}
			}
			out := make([]any, 0, len(ids))
			for _, id := range ids {
				if props, ok := menuItemPropsByID(opts.Menu, id); ok {
					out = append(out, []any{id, props.value})
				}
			}
			_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"a(ia{sv})", out}})
			return
		case "GetProperty":
			opts, _ := t.snapshot()
			if len(m.args) >= 2 {
				id, _ := m.args[0].(int32)
				name, _ := m.args[1].(string)
				if props, ok := menuItemPropsByID(opts.Menu, id); ok {
					if val, found := dbLookup(props.value, name); found {
						_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"v", val}})
						return
					}
				}
			}
			_ = t.conn.sendError(m.sender, m.serial, "org.freedesktop.DBus.Error.InvalidArgs", "unknown menu property")
			return
		case "Event":
			if len(m.args) >= 2 {
				id, _ := m.args[0].(int32)
				eventID, _ := m.args[1].(string)
				if eventID == "clicked" {
					t.triggerMenuItem(id)
				}
			}
			_ = t.conn.sendReply(m.sender, m.serial, nil)
			return
		case "EventGroup":
			if len(m.args) >= 1 {
				if events, ok := m.args[0].([]any); ok {
					for _, ev := range events {
						fields, ok := ev.([]any)
						if ok && len(fields) >= 2 {
							id, _ := fields[0].(int32)
							eventID, _ := fields[1].(string)
							if eventID == "clicked" {
								t.triggerMenuItem(id)
							}
						}
					}
				}
			}
			_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"ai", []any{}}})
			return
		case "AboutToShow":
			_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"b", false}})
			return
		case "AboutToShowGroup":
			_ = t.conn.sendReply(m.sender, m.serial, []dbValue{{"ai", []any{}}, {"ai", []any{}}})
			return
		}
	}
	_ = t.conn.sendError(m.sender, m.serial, "org.freedesktop.DBus.Error.UnknownMethod", "unknown method")
}

func (t *linuxTray) triggerMenuItem(id int32) {
	if id <= 0 || t.app == nil {
		return
	}
	opts, _ := t.snapshot()
	idx := int(id - 1)
	if idx < 0 || idx >= len(opts.Menu) {
		return
	}
	item := opts.Menu[idx]
	if item.Separator || item.Disabled || item.Action == nil {
		return
	}
	t.app.Post(item.Action)
}
