//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"runtime"
	"structs"
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"github.com/banditmoscow1337/nativeforms/platform"
)

type openFilename struct {
	_                                    structs.HostLayout
	Size                                 uint32
	Owner, Instance                      uintptr
	Filter, CustomFilter                 *uint16
	MaxCustomFilter, FilterIndex         uint32
	File                                 *uint16
	MaxFile                              uint32
	FileTitle                            *uint16
	MaxFileTitle                         uint32
	InitialDir, Title                    *uint16
	Flags                                uint32
	FileOffset, FileExtension            uint16
	DefaultExtension                     *uint16
	CustomData, Hook, Template, Reserved uintptr
	ReservedFlags, FlagsEx               uint32
}

var _ platform.FileDialogs = (*Window)(nil)

type browseInfo struct {
	_                  structs.HostLayout
	Owner, Root        uintptr
	DisplayName, Title *uint16
	Flags              uint32
	Callback, Param    uintptr
	Image              int32
}

func (w *Window) prepareModalDialog() {
	if w.hasCapture {
		w.hasCapture = false
		call(win.releaseCapture)
	}
	if w.manager != nil {
		w.manager.ClearInteraction()
	}
}

var (
	dialogShellOnce sync.Once
	dialogShellErr  error
	dialogShell     struct {
		browse, pathForID, longPath        uintptr
		freeID, coInit, coUninit, coCreate uintptr
	}
	dialogComdlgOnce sync.Once
	dialogComdlgErr  error
	dialogComdlg     struct {
		openFile, saveFile, extErr uintptr
	}
)

func loadDialogShell() error {
	dialogShellOnce.Do(func() {
		shell, err := syscall.LoadLibrary("shell32.dll")
		if err != nil {
			dialogShellErr = err
			return
		}
		ole, err := syscall.LoadLibrary("ole32.dll")
		if err != nil {
			dialogShellErr = err
			return
		}
		browse, err := syscall.GetProcAddress(shell, "SHBrowseForFolderW")
		if err != nil {
			dialogShellErr = err
			return
		}
		pathForID, err := syscall.GetProcAddress(shell, "SHGetPathFromIDListW")
		if err != nil {
			dialogShellErr = err
			return
		}
		freeID, err := syscall.GetProcAddress(ole, "CoTaskMemFree")
		if err != nil {
			dialogShellErr = err
			return
		}
		dialogShell.browse = uintptr(browse)
		dialogShell.pathForID = uintptr(pathForID)
		dialogShell.freeID = uintptr(freeID)
		if lp, err := syscall.GetProcAddress(shell, "SHGetPathFromIDListEx"); err == nil {
			dialogShell.longPath = uintptr(lp)
		}
		if ci, err := syscall.GetProcAddress(ole, "CoInitializeEx"); err == nil {
			dialogShell.coInit = uintptr(ci)
		}
		if cu, err := syscall.GetProcAddress(ole, "CoUninitialize"); err == nil {
			dialogShell.coUninit = uintptr(cu)
		}
		if cc, err := syscall.GetProcAddress(ole, "CoCreateInstance"); err == nil {
			dialogShell.coCreate = uintptr(cc)
		}
	})
	return dialogShellErr
}

func loadDialogComdlg() error {
	dialogComdlgOnce.Do(func() {
		lib, err := syscall.LoadLibrary("comdlg32.dll")
		if err != nil {
			dialogComdlgErr = err
			return
		}
		openFn, err := syscall.GetProcAddress(lib, "GetOpenFileNameW")
		if err != nil {
			dialogComdlgErr = err
			return
		}
		saveFn, err := syscall.GetProcAddress(lib, "GetSaveFileNameW")
		if err != nil {
			dialogComdlgErr = err
			return
		}
		extFn, err := syscall.GetProcAddress(lib, "CommDlgExtendedError")
		if err != nil {
			dialogComdlgErr = err
			return
		}
		dialogComdlg.openFile = uintptr(openFn)
		dialogComdlg.saveFile = uintptr(saveFn)
		dialogComdlg.extErr = uintptr(extFn)
	})
	return dialogComdlgErr
}

type comGUID struct {
	_     structs.HostLayout
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type comObject struct {
	vtable *[32]uintptr
}

var (
	clsidFileOpenDialog = comGUID{Data1: 0xDC1C5A9C, Data2: 0xE88A, Data3: 0x4DDE, Data4: [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidIFileOpenDialog  = comGUID{Data1: 0xD57C7288, Data2: 0xD4AD, Data3: 0x4768, Data4: [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
	clsidFileSaveDialog = comGUID{Data1: 0xC0B4E2F3, Data2: 0xBA21, Data3: 0x4773, Data4: [8]byte{0x8D, 0xBA, 0x33, 0x5E, 0xC9, 0x46, 0xEB, 0x8B}}
	iidIFileSaveDialog  = comGUID{Data1: 0x84BCCD23, Data2: 0x5FDE, Data3: 0x4CDB, Data4: [8]byte{0xAE, 0xA4, 0xAF, 0x64, 0xB8, 0x3D, 0x78, 0xAB}}
)

const (
	clsctxInprocServer = 0x1
	fosOverwritePrompt = 0x00000002
	fosPickFolders     = 0x00000020
	fosForceFileSystem = 0x00000040
	fosPathMustExist   = 0x00000800
	fosFileMustExist   = 0x00001000
	sigdnFileSysPath   = 0x80058000
	hrCancelled        = 0x800704C7
)

// commonItemDialog uses the Vista+ IFileOpenDialog / IFileSaveDialog COM API.
// Returns (path, handled, err); when handled is false, callers may fall back to legacy dialogs.
func (w *Window) commonItemDialog(save, folder bool, title, defaultName string) (string, bool, error) {
	if err := loadDialogShell(); err != nil || dialogShell.coCreate == 0 {
		return "", false, nil
	}
	if dialogShell.coInit != 0 {
		hr := call(dialogShell.coInit, 0, 2) // COINIT_APARTMENTTHREADED
		if (hr == 0 || hr == 1) && dialogShell.coUninit != 0 {
			defer call(dialogShell.coUninit)
		}
	}
	clsid, iid := &clsidFileOpenDialog, &iidIFileOpenDialog
	if save {
		clsid, iid = &clsidFileSaveDialog, &iidIFileSaveDialog
	}
	var dlg *comObject
	hr, _, _ := syscall.SyscallN(dialogShell.coCreate,
		uintptr(unsafe.Pointer(clsid)), 0, clsctxInprocServer,
		uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&dlg)))
	if int32(hr) < 0 || dlg == nil || dlg.vtable == nil {
		return "", false, nil
	}
	defer syscall.SyscallN(dlg.vtable[2], uintptr(unsafe.Pointer(dlg))) // IUnknown::Release

	var opts uint32
	_, _, _ = syscall.SyscallN(dlg.vtable[10], uintptr(unsafe.Pointer(dlg)), uintptr(unsafe.Pointer(&opts))) // GetOptions
	opts |= fosForceFileSystem | fosPathMustExist
	if folder {
		opts |= fosPickFolders
	} else if save {
		opts |= fosOverwritePrompt
	} else {
		opts |= fosFileMustExist
	}
	_, _, _ = syscall.SyscallN(dlg.vtable[9], uintptr(unsafe.Pointer(dlg)), uintptr(opts)) // SetOptions

	if title != "" {
		if wTitle, err := wide(title); err == nil {
			_, _, _ = syscall.SyscallN(dlg.vtable[17], uintptr(unsafe.Pointer(dlg)), uintptr(unsafe.Pointer(&wTitle[0]))) // SetTitle
			runtime.KeepAlive(wTitle)
		}
	}
	if save && defaultName != "" {
		if wName, err := wide(defaultName); err == nil {
			_, _, _ = syscall.SyscallN(dlg.vtable[15], uintptr(unsafe.Pointer(dlg)), uintptr(unsafe.Pointer(&wName[0]))) // SetFileName
			runtime.KeepAlive(wName)
		}
	}

	hr, _, _ = syscall.SyscallN(dlg.vtable[3], uintptr(unsafe.Pointer(dlg)), w.hwnd.Load()) // IModalWindow::Show
	if uint32(hr) == hrCancelled {
		return "", true, nil
	}
	if int32(hr) < 0 {
		return "", true, fmt.Errorf("windows: file dialog failed (HRESULT %#x)", uint32(hr))
	}

	var item *comObject
	hr, _, _ = syscall.SyscallN(dlg.vtable[20], uintptr(unsafe.Pointer(dlg)), uintptr(unsafe.Pointer(&item))) // GetResult
	if int32(hr) < 0 || item == nil || item.vtable == nil {
		return "", true, fmt.Errorf("windows: file dialog result unavailable (HRESULT %#x)", uint32(hr))
	}
	defer syscall.SyscallN(item.vtable[2], uintptr(unsafe.Pointer(item))) // IShellItem::Release

	var pszPath *uint16
	hr, _, _ = syscall.SyscallN(item.vtable[5], uintptr(unsafe.Pointer(item)), sigdnFileSysPath, uintptr(unsafe.Pointer(&pszPath))) // GetDisplayName
	if int32(hr) < 0 || pszPath == nil {
		return "", true, fmt.Errorf("windows: selected item has no filesystem path")
	}
	defer call(dialogShell.freeID, uintptr(unsafe.Pointer(pszPath)))
	raw := unsafe.Slice(pszPath, 32768)
	end := 0
	for end < len(raw) && raw[end] != 0 {
		end++
	}
	return string(utf16.Decode(raw[:end])), true, nil
}

// OpenFolder selects a filesystem directory for a project.
func (w *Window) OpenFolder() (string, error) {
	if w == nil || w.hwnd.Load() == 0 {
		return "", fmt.Errorf("windows: folder dialog needs a running window")
	}
	w.prepareModalDialog()
	if path, handled, err := w.commonItemDialog(false, true, "Select project folder", ""); handled {
		return path, err
	}
	if err := loadDialogShell(); err != nil {
		return "", err
	}
	if dialogShell.coInit != 0 {
		hr := call(dialogShell.coInit, 0, 2) // COINIT_APARTMENTTHREADED
		// S_OK (0) or S_FALSE (1) incremented the COM init count; balance with CoUninitialize.
		if (hr == 0 || hr == 1) && dialogShell.coUninit != 0 {
			defer call(dialogShell.coUninit)
		}
	}
	display := make([]uint16, 260)
	title := utf16.Encode([]rune("Select project folder\x00"))
	info := &browseInfo{
		Owner:       w.hwnd.Load(),
		DisplayName: &display[0],
		Title:       &title[0],
		Flags:       0x0001 | 0x0040, // BIF_RETURNONLYFSDIRS | BIF_NEWDIALOGSTYLE
	}
	var pinner runtime.Pinner
	defer pinner.Unpin()
	pinner.Pin(&display[0])
	pinner.Pin(&title[0])
	pinner.Pin(info)
	id, _, _ := syscall.SyscallN(dialogShell.browse, uintptr(unsafe.Pointer(info)))
	if id == 0 {
		return "", nil
	}
	defer call(dialogShell.freeID, id)
	path := make([]uint16, 32768)
	pinner.Pin(&path[0])
	// Windows 8.1 and newer expose the long-path variant.
	if dialogShell.longPath != 0 {
		if r, _, _ := syscall.SyscallN(dialogShell.longPath, id, uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)), 0); r == 0 {
			return "", fmt.Errorf("windows: selected folder has no filesystem path")
		}
	} else if r, _, _ := syscall.SyscallN(dialogShell.pathForID, id, uintptr(unsafe.Pointer(&path[0]))); r == 0 {
		return "", fmt.Errorf("windows: selected folder has no filesystem path")
	}
	return syscall.UTF16ToString(path), nil
}

// OpenFile displays a native Windows open-file dialog and returns the selected
// path, or an empty string if canceled.
func (w *Window) OpenFile() (string, error) { return w.fileDialog(false, "") }

// SaveFile displays a native Windows save-file dialog prefilled with defaultName
// and returns the selected path, or an empty string if canceled.
func (w *Window) SaveFile(defaultName string) (string, error) {
	return w.fileDialog(true, defaultName)
}

func (w *Window) fileDialog(save bool, defaultName string) (string, error) {
	if w == nil || w.hwnd.Load() == 0 {
		return "", fmt.Errorf("windows: file dialog needs a running window")
	}
	w.prepareModalDialog()
	if path, handled, err := w.commonItemDialog(save, false, "", defaultName); handled {
		return path, err
	}
	if err := loadDialogComdlg(); err != nil {
		return "", err
	}
	name := "GetOpenFileNameW"
	fn := dialogComdlg.openFile
	if save {
		name = "GetSaveFileNameW"
		fn = dialogComdlg.saveFile
	}
	extendedError := dialogComdlg.extErr
	file := make([]uint16, 32768)
	initial := utf16.Encode([]rune(defaultName))
	if len(initial) >= len(file) {
		return "", fmt.Errorf("windows: initial file name is too long")
	}
	copy(file, initial)
	filter := utf16.Encode([]rune("All files\x00*.*\x00\x00"))
	// OFN_EXPLORER | OFN_PATHMUSTEXIST | OFN_NOCHANGEDIR
	flags := uint32(0x00080000 | 0x00000800 | 0x00000008)
	if save {
		flags |= 0x00000002 // OFN_OVERWRITEPROMPT
	} else {
		flags |= 0x00001000 // OFN_FILEMUSTEXIST
	}
	data := &openFilename{
		Size:        uint32(unsafe.Sizeof(openFilename{})),
		Owner:       w.hwnd.Load(),
		Filter:      &filter[0],
		FilterIndex: 1,
		File:        &file[0],
		MaxFile:     uint32(len(file)),
		Flags:       flags,
	}
	var pinner runtime.Pinner
	defer pinner.Unpin()
	pinner.Pin(&file[0])
	pinner.Pin(&filter[0])
	pinner.Pin(data)
	ok, _, _ := syscall.SyscallN(fn, uintptr(unsafe.Pointer(data)))
	if ok == 0 {
		if code := call(extendedError); code != 0 {
			return "", fmt.Errorf("windows: %s failed (CommDlgExtendedError %#x)", name, code)
		}
		return "", nil
	}
	return syscall.UTF16ToString(file), nil
}

func (w *Window) filesDropped(handle uintptr) {
	defer call(win.dragFinish, handle)
	count := call(win.dragQueryFile, handle, ^uintptr(0), 0, 0)
	if count > 4096 {
		return
	}
	files := make([]string, 0, count)
	for i := uintptr(0); i < count; i++ {
		length := call(win.dragQueryFile, handle, i, 0, 0)
		if length == 0 || length > 32767 {
			continue
		}
		buffer := make([]uint16, length+1)
		if r, _, _ := syscall.SyscallN(win.dragQueryFile, handle, i, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer))); r != 0 {
			files = append(files, syscall.UTF16ToString(buffer))
		}
		runtime.KeepAlive(buffer)
	}
	if len(files) != 0 && w.options.OnFilesDropped != nil {
		w.options.OnFilesDropped(files)
	}
}
