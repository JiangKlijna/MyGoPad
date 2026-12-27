//go:build windows

package app

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/jiangklijna/MyGoPad/internal/win11menu"
)

// Per-user Explorer context menu registration ("Open with MyGoPad" on any
// file: HKCU\Software\Classes\*\shell\MyGoPad). It is the classic menu entry
// used on Windows 10 and as a fallback on Windows 11 (shown under "Show more
// options"). On Windows 11 the combined registration below additionally
// installs the modern top-level menu entry through an MSIX sparse package
// and the ExplorerCommandVerb.dll IExplorerCommand server.

const (
	shellMenuRegPath  = `Software\Classes\*\shell\MyGoPad`
	shellHKEYCurrent  = uintptr(0x80000001)
	shellRegKeyWrite  = 0x20006
	shellRegSZ        = 1
	shellAssocChanged = 0x08000000
	shellIDList       = 0x0000
)

var (
	shellAdvapi32 = syscall.NewLazyDLL("advapi32.dll")
	shellShell32  = syscall.NewLazyDLL("shell32.dll")

	procRegCreateKeyExW = shellAdvapi32.NewProc("RegCreateKeyExW")
	procRegSetValueExW  = shellAdvapi32.NewProc("RegSetValueExW")
	procRegDeleteTreeW  = shellAdvapi32.NewProc("RegDeleteTreeW")
	procRegCloseKey     = shellAdvapi32.NewProc("RegCloseKey")
	procSHChangeNotify  = shellShell32.NewProc("SHChangeNotify")
)

// platformShellMenuSupported reports whether per-user Explorer context menu
// registration is available.
func platformShellMenuSupported() bool { return true }

// regSetShellString creates subkey under HKCU and sets its string value name
// to value.
func regSetShellString(subkey, name, value string) error {
	subPtr, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return err
	}
	var h uintptr
	r, _, _ := procRegCreateKeyExW.Call(shellHKEYCurrent, uintptr(unsafe.Pointer(subPtr)), 0, 0, 0,
		shellRegKeyWrite, 0, uintptr(unsafe.Pointer(&h)), 0)
	runtime.KeepAlive(subPtr)
	if r != 0 {
		return fmt.Errorf("create registry key %s: %w", subkey, syscall.Errno(r))
	}
	defer procRegCloseKey.Call(h)
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	val, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	r, _, _ = procRegSetValueExW.Call(h, uintptr(unsafe.Pointer(namePtr)), 0, shellRegSZ,
		uintptr(unsafe.Pointer(&val[0])), uintptr(len(val)*2))
	runtime.KeepAlive(namePtr)
	runtime.KeepAlive(val)
	if r != 0 {
		return fmt.Errorf("set registry value %s: %w", name, syscall.Errno(r))
	}
	return nil
}

// notifyShellAssocChanged tells Explorer to refresh file associations and
// context menus.
func notifyShellAssocChanged() {
	procSHChangeNotify.Call(shellAssocChanged, shellIDList, 0, 0)
}

// registerClassicExplorerContextMenu creates the per-user classic context
// menu entry for exePath.
func registerClassicExplorerContextMenu(exePath string) error {
	if exePath == "" {
		return fmt.Errorf("empty executable path")
	}
	if err := regSetShellString(shellMenuRegPath, "", "Open with MyGoPad"); err != nil {
		return err
	}
	if err := regSetShellString(shellMenuRegPath, "Icon", exePath+",0"); err != nil {
		return err
	}
	if err := regSetShellString(shellMenuRegPath+`\command`, "", shellMenuCommandLine(exePath)); err != nil {
		return err
	}
	return nil
}

// unregisterClassicExplorerContextMenu removes the classic context menu
// entry and its subkeys. A missing entry is not an error.
func unregisterClassicExplorerContextMenu() error {
	subPtr, err := syscall.UTF16PtrFromString(shellMenuRegPath)
	if err != nil {
		return err
	}
	r, _, _ := procRegDeleteTreeW.Call(shellHKEYCurrent, uintptr(unsafe.Pointer(subPtr)))
	runtime.KeepAlive(subPtr)
	if r != 0 && r != 2 { // 2 = ERROR_FILE_NOT_FOUND
		return fmt.Errorf("remove context menu registry key: %w", syscall.Errno(r))
	}
	return nil
}

// registerExplorerContextMenu installs the Explorer context menu entries for
// exePath. The classic per-user registry entry is always written so the
// command remains available on Windows 10 and as a fallback. On Windows 11
// the modern top-level menu entry is registered too through an MSIX sparse
// package; if that fails the classic entry stays installed and the error is
// returned so the user is told why the modern entry is missing.
func registerExplorerContextMenu(exePath string) error {
	if err := registerClassicExplorerContextMenu(exePath); err != nil {
		return err
	}
	if win11menu.IsWindows11OrLater() {
		if err := win11menu.RegisterExplorerContextMenu(exePath); err != nil {
			notifyShellAssocChanged()
			return fmt.Errorf("classic Explorer menu registered, but the Windows 11 modern menu failed: %w", err)
		}
	}
	notifyShellAssocChanged()
	return nil
}

// unregisterExplorerContextMenu removes both the classic registry entry and
// the Windows 11 sparse package. Missing entries are not errors.
func unregisterExplorerContextMenu() error {
	var errs []error
	if err := unregisterClassicExplorerContextMenu(); err != nil {
		errs = append(errs, err)
	}
	if win11menu.IsWindows11OrLater() {
		if err := win11menu.UnregisterExplorerContextMenu(); err != nil {
			errs = append(errs, err)
		}
	}
	notifyShellAssocChanged()
	return errors.Join(errs...)
}
