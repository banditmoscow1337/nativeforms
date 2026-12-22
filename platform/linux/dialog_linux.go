//go:build linux

package linux

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/banditmoscow1337/nativeforms/platform"
)

const portalName = "org.freedesktop.portal.Desktop"
const portalPath = "/org/freedesktop/portal/desktop"

var _ platform.FileDialogs = (*X11Window)(nil)
var _ platform.FileDialogs = (*WaylandWindow)(nil)

var (
	portalProbeOnce   sync.Once
	portalProbeResult bool

	dialogHelperOnce sync.Once
	dialogHelperKind string
	dialogHelperBin  string
)

func portalAvailable() bool {
	portalProbeOnce.Do(func() {
		b, err := openDBus(sessionBusAddress())
		if err != nil {
			return
		}
		defer b.close()
		_, err = b.call(portalName, portalPath, "org.freedesktop.DBus.Properties", "Get", []dbValue{{"s", "org.freedesktop.portal.FileChooser"}, {"s", "version"}}, nil, 300*time.Millisecond)
		portalProbeResult = err == nil
	})
	return portalProbeResult
}

func fallbackDialogHelper() (string, string) {
	dialogHelperOnce.Do(func() {
		for _, candidate := range []string{"zenity", "kdialog"} {
			if bin, err := exec.LookPath(candidate); err == nil && bin != "" {
				dialogHelperKind = candidate
				dialogHelperBin = bin
				return
			}
		}
	})
	return dialogHelperKind, dialogHelperBin
}

func buildFallbackDialogArgs(kind, name string, save, folder bool) []string {
	switch kind {
	case "zenity":
		args := []string{"--file-selection"}
		switch {
		case folder:
			args = append(args, "--directory", "--title=Open project folder")
		case save:
			args = append(args, "--save", "--confirm-overwrite", "--title=Save file")
			if name != "" {
				args = append(args, "--filename="+name)
			}
		default:
			args = append(args, "--title=Open file")
		}
		return args
	case "kdialog":
		switch {
		case folder:
			return []string{"--getexistingdirectory", ".", "--title", "Open project folder"}
		case save:
			target := name
			if target == "" {
				target = "."
			}
			return []string{"--getsavefilename", target, "--title", "Save file"}
		default:
			return []string{"--getopenfilename", ".", "--title", "Open file"}
		}
	default:
		return nil
	}
}

func runFallbackFileDialog(kind, binPath, name string, save, folder bool, pump func() error) (string, error) {
	args := buildFallbackDialogArgs(kind, name, save, folder)
	if binPath == "" || len(args) == 0 {
		return "", platform.Unsupported("linux", platform.FeatureFileDialog)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type result struct {
		out []byte
		err error
	}
	ch := make(chan result, 1)
	go func() {
		cmd := exec.CommandContext(ctx, binPath, args...)
		out, err := cmd.Output()
		ch <- result{out: out, err: err}
	}()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case res := <-ch:
			if res.err != nil {
				var exitErr *exec.ExitError
				if errors.As(res.err, &exitErr) && exitErr.ExitCode() == 1 {
					return "", nil
				}
				return "", fmt.Errorf("linux: %s dialog: %w", kind, res.err)
			}
			selected := strings.TrimRight(string(res.out), "\r\n")
			if selected == "" {
				return "", nil
			}
			if folder {
				if err := validatePortalFolder(selected); err != nil {
					return "", err
				}
			}
			return selected, nil
		case <-ticker.C:
			if pump != nil {
				if err := pump(); err != nil {
					cancel()
					return "", err
				}
			}
		}
	}
}
func portalChooserOptions(token, name string, save, folder bool) (string, string, map[string]dbValue) {
	options := map[string]dbValue{"handle_token": {"s", token}, "modal": {"b", true}}
	method, title := "OpenFile", "Open file"
	if folder {
		title = "Open project folder"
		options["directory"] = dbValue{"b", true}
	} else if save {
		method, title = "SaveFile", "Save file"
		options["current_name"] = dbValue{"s", name}
	}
	return method, title, options
}

func validatePortalFolder(path string) error {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("portal: selected path is not a local folder")
	}
	return nil
}

func portalFile(parent, name string, save, folder bool, pump func() error) (string, error) {
	b, err := openDBus(sessionBusAddress())
	if err != nil {
		return "", fmt.Errorf("linux: desktop portal unavailable: %w (%v)", platform.ErrUnsupported, err)
	}
	defer b.close()

	if err = b.match("type='signal',sender='org.freedesktop.portal.Desktop',interface='org.freedesktop.portal.Request',member='Response'"); err != nil {
		return "", err
	}
	token := fmt.Sprintf("nativeforms_%d", time.Now().UnixNano())
	handle := "/org/freedesktop/portal/desktop/request/" + strings.ReplaceAll(strings.TrimPrefix(b.name, ":"), ".", "_") + "/" + token
	responses := make(map[string]dbMessage)
	b.signal = func(m dbMessage) {
		if m.iface == "org.freedesktop.portal.Request" && m.member == "Response" && len(responses) < 16 {
			responses[m.path] = m
		}
	}
	method, title, options := portalChooserOptions(token, name, save, folder)

	completed := false
	defer func() {
		if !completed {
			_, _ = b.send(portalName, handle, "org.freedesktop.portal.Request", "Close", nil, true)
		}
	}()
	values, err := b.call(portalName, portalPath, "org.freedesktop.portal.FileChooser", method, []dbValue{{"s", parent}, {"s", title}, dbDict(options)}, pump, 10*time.Second)
	if err != nil {
		return "", err
	}
	if len(values) != 1 {
		return "", fmt.Errorf("portal: missing request handle")
	}
	h, ok := values[0].(string)
	if !ok || !strings.HasPrefix(h, "/org/freedesktop/portal/desktop/request/") {
		return "", fmt.Errorf("portal: invalid request handle")
	}
	handle = h
	for {
		if m, ok := responses[handle]; ok {
			completed = true
			if len(m.args) != 2 {
				return "", fmt.Errorf("portal: invalid response")
			}
			code, ok := m.args[0].(uint32)
			if !ok {
				return "", fmt.Errorf("portal: invalid response code")
			}
			if code == 1 {
				return "", nil
			}
			if code != 0 {
				return "", fmt.Errorf("portal: file chooser failed (%d)", code)
			}
			value, ok := dbLookup(m.args[1], "uris")
			if !ok || value.sig != "as" {
				return "", fmt.Errorf("portal: missing file URI")
			}
			uris, ok := value.value.([]any)
			if !ok || len(uris) != 1 {
				return "", fmt.Errorf("portal: expected one file")
			}
			uri, ok := uris[0].(string)
			if !ok {
				return "", fmt.Errorf("portal: invalid URI")
			}
			files := waylandDroppedFiles([]byte(uri))
			if len(files) != 1 {
				return "", fmt.Errorf("portal: selected URI is not a local file")
			}
			if folder {
				if err := validatePortalFolder(files[0]); err != nil {
					return "", err
				}
			}
			return files[0], nil
		}
		if err = b.poll(); err != nil {
			return "", err
		}
		if err = pump(); err != nil {
			return "", err
		}
	}
}

// OpenFile opens an XDG desktop portal file-open dialog parented to w.
func (w *X11Window) OpenFile() (string, error) { return w.fileDialog("", false, false) }

// SaveFile opens an XDG desktop portal save-file dialog prefilled with name.
func (w *X11Window) SaveFile(name string) (string, error) { return w.fileDialog(name, true, false) }

// OpenFolder opens an XDG desktop portal folder chooser parented to w.
func (w *X11Window) OpenFolder() (string, error) { return w.fileDialog("", false, true) }
func (w *X11Window) fileDialog(name string, save, folder bool) (string, error) {
	if w == nil || w.conn == nil || w.modal {
		return "", fmt.Errorf("x11: file dialog needs an available running window")
	}
	if !w.portal && w.dialogHelper == "" {
		return "", platform.Unsupported("x11", platform.FeatureFileDialog)
	}
	w.modal = true
	defer func() { w.modal = false }()
	if w.ime != nil {
		w.ime.focusOut()
	}
	w.compose.reset(w.manager)
	pump := func() error {
		if w.closeRequested.Load() {
			return fmt.Errorf("x11: window closed")
		}
		if w.manager.NeedsFrame() {
			if err := w.paint(); err != nil {
				return err
			}
		}
		packet, err := w.clipboardPacket(time.Now().Add(10 * time.Millisecond))
		if e, ok := err.(net.Error); ok && e.Timeout() {
			return nil
		}
		if err != nil {
			return err
		}
		return w.clipboardDispatch(packet)
	}
	if w.portal {
		return portalFile(fmt.Sprintf("x11:%x", w.id), name, save, folder, pump)
	}
	return runFallbackFileDialog(w.dialogKind, w.dialogHelper, name, save, folder, pump)
}

// OpenFile opens an XDG desktop portal file-open dialog for w.
func (w *WaylandWindow) OpenFile() (string, error) { return w.fileDialog("", false, false) }

// SaveFile opens an XDG desktop portal save-file dialog prefilled with name.
func (w *WaylandWindow) SaveFile(name string) (string, error) { return w.fileDialog(name, true, false) }

// OpenFolder opens an XDG desktop portal folder chooser for w.
func (w *WaylandWindow) OpenFolder() (string, error) { return w.fileDialog("", false, true) }
func (w *WaylandWindow) fileDialog(name string, save, folder bool) (string, error) {
	if w == nil || w.wire == nil || w.modal {
		return "", fmt.Errorf("wayland: file dialog needs an available running window")
	}
	if !w.portal && w.dialogHelper == "" {
		return "", platform.Unsupported("wayland", platform.FeatureFileDialog)
	}
	w.modal = true
	defer func() { w.modal = false }()

	w.repeatCode = 0
	if err := w.syncTextInput(false); err != nil {
		return "", err
	}
	pump := func() error {
		if w.closing.Load() {
			return fmt.Errorf("wayland: window closed")
		}
		if w.ready && w.Manager.NeedsFrame() {
			if err := w.paint(); err != nil {
				return err
			}
		}
		object, opcode, payload, err := w.wire.read(time.Now().Add(10 * time.Millisecond))
		if e, ok := err.(net.Error); ok && e.Timeout() {
			return nil
		}
		if err != nil {
			return err
		}
		return w.handle(object, opcode, payload)
	}
	if w.portal {
		return portalFile("", name, save, folder, pump)
	}
	return runFallbackFileDialog(w.dialogKind, w.dialogHelper, name, save, folder, pump)
}
