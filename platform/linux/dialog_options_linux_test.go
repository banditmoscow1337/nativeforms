//go:build linux

package linux

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"

	ui "github.com/banditmoscow1337/nativeforms/core"
	"github.com/banditmoscow1337/nativeforms/platform"
)

func TestPortalChooserOptionsForProjectFolder(t *testing.T) {
	method, title, options := portalChooserOptions("request", "ignored", false, true)
	if method != "OpenFile" || title != "Open project folder" {
		t.Fatalf("folder request: method=%q title=%q", method, title)
	}
	if directory := options["directory"]; directory.sig != "b" || directory.value != true {
		t.Fatalf("portal directory option: %#v", directory)
	}
	if _, exists := options["current_name"]; exists {
		t.Fatal("folder chooser included a save-file name")
	}
	if token := options["handle_token"]; token.value != "request" {
		t.Fatalf("request token: %#v", token)
	}
	method, _, options = portalChooserOptions("save", "main.go", true, false)
	if method != "SaveFile" || options["current_name"].value != "main.go" {
		t.Fatal("save dialog was changed by folder support")
	}
}

func TestSelectedProjectFolderValidation(t *testing.T) {
	dir := t.TempDir()
	if err := validatePortalFolder(dir); err != nil {
		t.Fatalf("existing directory rejected: %v", err)
	}
	file := filepath.Join(dir, "main.go")
	if err := os.WriteFile(file, []byte("package main"), 0600); err != nil {
		t.Fatal(err)
	}
	if validatePortalFolder(file) == nil || validatePortalFolder(filepath.Join(dir, "missing")) == nil {
		t.Fatal("file or missing path accepted as project folder")
	}
}

func TestUnavailablePortalMatchesCapabilities(t *testing.T) {
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	x11 := NewX11(ui.New(), X11Options{})
	x11.conn = conn
	wayland := NewWayland(ui.New(), WaylandOptions{})
	wayland.wire = &waylandWire{}
	for _, window := range []interface {
		platform.FileDialogs
		Capabilities() platform.Capabilities
	}{x11, wayland} {
		if window.Capabilities().FileDialog {
			t.Fatalf("%T advertises an unavailable portal", window)
		}
		_, err := window.OpenFile()
		if !errors.Is(err, platform.ErrUnsupported) {
			t.Fatalf("%T: expected ErrUnsupported, got %v", window, err)
		}
	}
}

func TestFallbackDialogArgsAndCapabilities(t *testing.T) {
	wantZenityOpen := []string{"--file-selection", "--title=Open file"}
	if got := buildFallbackDialogArgs("zenity", "", false, false); !equalStrings(got, wantZenityOpen) {
		t.Fatalf("zenity open = %v, want %v", got, wantZenityOpen)
	}
	wantZenityFolder := []string{"--file-selection", "--directory", "--title=Open project folder"}
	if got := buildFallbackDialogArgs("zenity", "", false, true); !equalStrings(got, wantZenityFolder) {
		t.Fatalf("zenity folder = %v, want %v", got, wantZenityFolder)
	}
	wantZenitySave := []string{"--file-selection", "--save", "--confirm-overwrite", "--title=Save file", "--filename=out.txt"}
	if got := buildFallbackDialogArgs("zenity", "out.txt", true, false); !equalStrings(got, wantZenitySave) {
		t.Fatalf("zenity save = %v, want %v", got, wantZenitySave)
	}
	wantKDialogOpen := []string{"--getopenfilename", ".", "--title", "Open file"}
	if got := buildFallbackDialogArgs("kdialog", "", false, false); !equalStrings(got, wantKDialogOpen) {
		t.Fatalf("kdialog open = %v, want %v", got, wantKDialogOpen)
	}
	wantKDialogFolder := []string{"--getexistingdirectory", ".", "--title", "Open project folder"}
	if got := buildFallbackDialogArgs("kdialog", "", false, true); !equalStrings(got, wantKDialogFolder) {
		t.Fatalf("kdialog folder = %v, want %v", got, wantKDialogFolder)
	}
	wantKDialogSave := []string{"--getsavefilename", "report.pdf", "--title", "Save file"}
	if got := buildFallbackDialogArgs("kdialog", "report.pdf", true, false); !equalStrings(got, wantKDialogSave) {
		t.Fatalf("kdialog save = %v, want %v", got, wantKDialogSave)
	}

	x11 := NewX11(ui.New(), X11Options{})
	x11.dialogKind, x11.dialogHelper = "zenity", "/usr/bin/zenity"
	if !x11.Capabilities().FileDialog {
		t.Fatalf("X11Window with fallback helper must report Capabilities().FileDialog == true")
	}
	wl := NewWayland(ui.New(), WaylandOptions{})
	wl.dialogKind, wl.dialogHelper = "kdialog", "/usr/bin/kdialog"
	if !wl.Capabilities().FileDialog {
		t.Fatalf("WaylandWindow with fallback helper must report Capabilities().FileDialog == true")
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
