//go:build linux

package linux

import (
	"fmt"
	"os"
	"strings"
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

func (t *linuxTray) sniAllProperties() dbValue {
	opts, _ := t.snapshot()
	title := opts.Title
	if title == "" {
		title = "nativeForms"
	}
	tooltip := opts.Tooltip
	if tooltip == "" {
		tooltip = title
	}
	pixmaps := encodeSNIPixmap(opts.Icon)
	return dbDict(map[string]dbValue{
		"Category":          {"s", "ApplicationStatus"},
		"Id":                {"s", sanitizeSNIID(title)},
		"Title":             {"s", title},
		"Status":            {"s", "Active"},
		"WindowId":          {"u", uint32(0)},
		"IconName":          {"s", ""},
		"IconPixmap":        pixmaps,
		"OverlayIconName":   {"s", ""},
		"AttentionIconName": {"s", ""},
		"ToolTip":           {"(sa(iiay)ss)", []any{"", []any{}, title, tooltip}},
		"ItemIsMenu":        {"b", opts.OnClick == nil && len(opts.Menu) > 0},
		"Menu":              {"o", sniMenuPath},
	})
}

func (t *linuxTray) sniProperty(name string) (dbValue, bool) {
	all := t.sniAllProperties()
	return dbLookup(all.value, name)
}

func menuProperty(name string) (dbValue, bool) {
	switch name {
	case "Version":
		return dbValue{"u", uint32(3)}, true
	case "TextDirection":
		return dbValue{"s", "ltr"}, true
	case "Status":
		return dbValue{"s", "normal"}, true
	case "IconThemePath":
		return dbValue{"as", []any{}}, true
	default:
		return dbValue{}, false
	}
}

func sanitizeSNIID(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "nativeforms-tray"
	}
	return b.String()
}

func encodeSNIPixmap(res *ui.ImageResource) dbValue {
	if res == nil {
		return dbValue{"a(iiay)", []any{}}
	}
	b := res.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 || w > 256 || h > 256 {
		return dbValue{"a(iiay)", []any{}}
	}
	argb := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := res.RGBAAt(b.Min.X+x, b.Min.Y+y)
			r, g, bl, a := c.R, c.G, c.B, c.A
			if a > 0 && a < 255 {
				// Convert premultiplied RGBA to straight-alpha ARGB32 (network byte order).
				aa := uint32(a)
				r = byte(min(255, (uint32(r)*255+aa/2)/aa))
				g = byte(min(255, (uint32(g)*255+aa/2)/aa))
				bl = byte(min(255, (uint32(bl)*255+aa/2)/aa))
			}
			i := (y*w + x) * 4
			argb[i], argb[i+1], argb[i+2], argb[i+3] = a, r, g, bl
		}
	}
	return dbValue{"a(iiay)", []any{[]any{int32(w), int32(h), argb}}}
}

func menuItemProps(item ui.MenuItem) dbValue {
	if item.Separator || item.Label == "-" {
		return dbDict(map[string]dbValue{
			"type":    {"s", "separator"},
			"visible": {"b", true},
		})
	}
	label := item.Label
	if item.Shortcut != "" {
		label = label + " (" + item.Shortcut + ")"
	}
	props := map[string]dbValue{
		"label":   {"s", label},
		"enabled": {"b", !item.Disabled},
		"visible": {"b", true},
	}
	if item.Checked {
		props["toggle-type"] = dbValue{"s", "checkmark"}
		props["toggle-state"] = dbValue{"i", int32(1)}
	}
	return dbDict(props)
}

func menuItemPropsByID(items []ui.MenuItem, id int32) (dbValue, bool) {
	if id == 0 {
		return dbDict(map[string]dbValue{
			"children-display": {"s", "submenu"},
		}), true
	}
	idx := int(id - 1)
	if idx < 0 || idx >= len(items) {
		return dbValue{}, false
	}
	return menuItemProps(items[idx]), true
}

func buildDBusMenuLayout(items []ui.MenuItem, parentID int32) dbValue {
	if parentID != 0 {
		props, ok := menuItemPropsByID(items, parentID)
		if !ok {
			props = dbDict(nil)
		}
		return dbValue{"(ia{sv}av)", []any{parentID, props.value, []any{}}}
	}
	children := make([]any, 0, len(items))
	for i, item := range items {
		props := menuItemProps(item)
		child := dbValue{"(ia{sv}av)", []any{int32(i + 1), props.value, []any{}}}
		children = append(children, child)
	}
	rootProps := dbDict(map[string]dbValue{
		"children-display": {"s", "submenu"},
	})
	return dbValue{"(ia{sv}av)", []any{int32(0), rootProps.value, children}}
}

const sniIntrospectXML = `<!DOCTYPE node PUBLIC "-//freedesktop//DTD D-BUS Object Introspection 1.0//EN" "http://www.freedesktop.org/standards/dbus/1.0/introspect.dtd">
<node>
  <interface name="org.kde.StatusNotifierItem">
    <property name="Category" type="s" access="read"/>
    <property name="Id" type="s" access="read"/>
    <property name="Title" type="s" access="read"/>
    <property name="Status" type="s" access="read"/>
    <property name="WindowId" type="u" access="read"/>
    <property name="IconName" type="s" access="read"/>
    <property name="IconPixmap" type="a(iiay)" access="read"/>
    <property name="OverlayIconName" type="s" access="read"/>
    <property name="AttentionIconName" type="s" access="read"/>
    <property name="ToolTip" type="(sa(iiay)ss)" access="read"/>
    <property name="ItemIsMenu" type="b" access="read"/>
    <property name="Menu" type="o" access="read"/>
    <method name="ContextMenu"><arg name="x" type="i" direction="in"/><arg name="y" type="i" direction="in"/></method>
    <method name="Activate"><arg name="x" type="i" direction="in"/><arg name="y" type="i" direction="in"/></method>
    <method name="SecondaryActivate"><arg name="x" type="i" direction="in"/><arg name="y" type="i" direction="in"/></method>
    <method name="Scroll"><arg name="delta" type="i" direction="in"/><arg name="orientation" type="s" direction="in"/></method>
    <signal name="NewTitle"/>
    <signal name="NewIcon"/>
    <signal name="NewToolTip"/>
    <signal name="NewStatus"><arg name="status" type="s"/></signal>
  </interface>
  <interface name="org.freedesktop.DBus.Properties">
    <method name="Get"><arg name="interface" type="s" direction="in"/><arg name="property" type="s" direction="in"/><arg name="value" type="v" direction="out"/></method>
    <method name="GetAll"><arg name="interface" type="s" direction="in"/><arg name="props" type="a{sv}" direction="out"/></method>
  </interface>
  <interface name="org.freedesktop.DBus.Introspectable">
    <method name="Introspect"><arg name="xml" type="s" direction="out"/></method>
  </interface>
</node>`

const dbusMenuIntrospectXML = `<!DOCTYPE node PUBLIC "-//freedesktop//DTD D-BUS Object Introspection 1.0//EN" "http://www.freedesktop.org/standards/dbus/1.0/introspect.dtd">
<node>
  <interface name="com.canonical.dbusmenu">
    <property name="Version" type="u" access="read"/>
    <property name="TextDirection" type="s" access="read"/>
    <property name="Status" type="s" access="read"/>
    <property name="IconThemePath" type="as" access="read"/>
    <method name="GetLayout">
      <arg name="parentId" type="i" direction="in"/>
      <arg name="recursionDepth" type="i" direction="in"/>
      <arg name="propertyNames" type="as" direction="in"/>
      <arg name="revision" type="u" direction="out"/>
      <arg name="layout" type="(ia{sv}av)" direction="out"/>
    </method>
    <method name="GetGroupProperties">
      <arg name="ids" type="ai" direction="in"/>
      <arg name="propertyNames" type="as" direction="in"/>
      <arg name="properties" type="a(ia{sv})" direction="out"/>
    </method>
    <method name="GetProperty">
      <arg name="id" type="i" direction="in"/>
      <arg name="name" type="s" direction="in"/>
      <arg name="value" type="v" direction="out"/>
    </method>
    <method name="Event">
      <arg name="id" type="i" direction="in"/>
      <arg name="eventId" type="s" direction="in"/>
      <arg name="data" type="v" direction="in"/>
      <arg name="timestamp" type="u" direction="in"/>
    </method>
    <method name="EventGroup">
      <arg name="events" type="a(isvu)" direction="in"/>
      <arg name="idErrors" type="ai" direction="out"/>
    </method>
    <method name="AboutToShow">
      <arg name="id" type="i" direction="in"/>
      <arg name="needUpdate" type="b" direction="out"/>
    </method>
    <method name="AboutToShowGroup">
      <arg name="ids" type="ai" direction="in"/>
      <arg name="updatesNeeded" type="ai" direction="out"/>
      <arg name="idErrors" type="ai" direction="out"/>
    </method>
    <signal name="LayoutUpdated">
      <arg name="revision" type="u"/>
      <arg name="parent" type="i"/>
    </signal>
  </interface>
  <interface name="org.freedesktop.DBus.Properties">
    <method name="Get"><arg name="interface" type="s" direction="in"/><arg name="property" type="s" direction="in"/><arg name="value" type="v" direction="out"/></method>
    <method name="GetAll"><arg name="interface" type="s" direction="in"/><arg name="props" type="a{sv}" direction="out"/></method>
  </interface>
  <interface name="org.freedesktop.DBus.Introspectable">
    <method name="Introspect"><arg name="xml" type="s" direction="out"/></method>
  </interface>
</node>`
