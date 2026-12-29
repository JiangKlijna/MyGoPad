//go:build windows

package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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
	shellProgID       = "MyGoPad.Document"
	shellAppKey       = `Software\MyGoPad`
	shellCapKey       = `Software\MyGoPad\Capabilities`
	shellHKEYCurrent  = uintptr(0x80000001)
	shellRegKeyWrite  = 0x20006
	shellRegKeyRead   = 0x20019
	shellRegSZ        = 1
	shellRegExpandSZ  = 2
	shellAssocChanged = 0x08000000
	shellIDList       = 0x0000
)

var (
	shellAdvapi32 = syscall.NewLazyDLL("advapi32.dll")
	shellShell32  = syscall.NewLazyDLL("shell32.dll")

	procRegCreateKeyExW  = shellAdvapi32.NewProc("RegCreateKeyExW")
	procRegSetValueExW   = shellAdvapi32.NewProc("RegSetValueExW")
	procRegDeleteTreeW   = shellAdvapi32.NewProc("RegDeleteTreeW")
	procRegDeleteValueW  = shellAdvapi32.NewProc("RegDeleteValueW")
	procRegOpenKeyExW    = shellAdvapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueExW = shellAdvapi32.NewProc("RegQueryValueExW")
	procRegCloseKey      = shellAdvapi32.NewProc("RegCloseKey")
	procSHChangeNotify   = shellShell32.NewProc("SHChangeNotify")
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

// regGetShellString reads a REG_SZ/REG_EXPAND_SZ value under HKCU. found is
// false when the key or value does not exist.
func regGetShellString(subkey, name string) (value string, found bool, err error) {
	subPtr, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return "", false, err
	}
	var h uintptr
	r, _, _ := procRegOpenKeyExW.Call(shellHKEYCurrent, uintptr(unsafe.Pointer(subPtr)), 0,
		shellRegKeyRead, uintptr(unsafe.Pointer(&h)))
	runtime.KeepAlive(subPtr)
	if r != 0 {
		if r == 2 { // ERROR_FILE_NOT_FOUND
			return "", false, nil
		}
		return "", false, fmt.Errorf("open registry key %s: %w", subkey, syscall.Errno(r))
	}
	defer procRegCloseKey.Call(h)
	var namePtr uintptr
	if name != "" {
		np, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			return "", false, err
		}
		namePtr = uintptr(unsafe.Pointer(np))
		defer runtime.KeepAlive(np)
	}
	var typ, size uint32
	r, _, _ = procRegQueryValueExW.Call(h, namePtr, 0, uintptr(unsafe.Pointer(&typ)), 0,
		uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		if r == 2 { // value missing
			return "", false, nil
		}
		return "", false, fmt.Errorf("query registry value %s\\%s: %w", subkey, name, syscall.Errno(r))
	}
	if typ != shellRegSZ && typ != shellRegExpandSZ {
		return "", false, nil
	}
	buf := make([]uint16, size/2+1)
	size = uint32(len(buf) * 2)
	r, _, _ = procRegQueryValueExW.Call(h, namePtr, 0, uintptr(unsafe.Pointer(&typ)),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return "", false, fmt.Errorf("read registry value %s\\%s: %w", subkey, name, syscall.Errno(r))
	}
	n := int(size / 2)
	if n > len(buf) {
		n = len(buf)
	}
	return syscall.UTF16ToString(buf[:n]), true, nil
}

// regDeleteShellValue deletes one value under HKCU; a missing key or value is
// not an error.
func regDeleteShellValue(subkey, name string) error {
	subPtr, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return err
	}
	var h uintptr
	r, _, _ := procRegOpenKeyExW.Call(shellHKEYCurrent, uintptr(unsafe.Pointer(subPtr)), 0,
		shellRegKeyWrite, uintptr(unsafe.Pointer(&h)))
	runtime.KeepAlive(subPtr)
	if r != 0 {
		if r == 2 { // key missing
			return nil
		}
		return fmt.Errorf("open registry key %s: %w", subkey, syscall.Errno(r))
	}
	defer procRegCloseKey.Call(h)
	var namePtr uintptr
	if name != "" {
		np, err := syscall.UTF16PtrFromString(name)
		if err != nil {
			return err
		}
		namePtr = uintptr(unsafe.Pointer(np))
		defer runtime.KeepAlive(np)
	}
	r, _, _ = procRegDeleteValueW.Call(h, namePtr)
	if r != 0 && r != 2 { // value missing
		return fmt.Errorf("delete registry value %s\\%s: %w", subkey, name, syscall.Errno(r))
	}
	return nil
}

// regDeleteShellTree removes subkey and its children under HKCU; a missing
// key is not an error.
func regDeleteShellTree(subkey string) error {
	subPtr, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return err
	}
	r, _, _ := procRegDeleteTreeW.Call(shellHKEYCurrent, uintptr(unsafe.Pointer(subPtr)))
	runtime.KeepAlive(subPtr)
	if r != 0 && r != 2 { // ERROR_FILE_NOT_FOUND
		return fmt.Errorf("remove registry key %s: %w", subkey, syscall.Errno(r))
	}
	return nil
}

// fileExtKey returns Explorer's per-extension settings key under HKCU.
func fileExtKey(ext string) string {
	return `Software\Microsoft\Windows\CurrentVersion\Explorer\FileExts\.` + ext
}

// clearUserChoice removes the protected default-app choice keys Windows 10/11
// keep for an extension (UserChoice and, on newer Windows 11, UserChoiceLatest).
// Once gone, the next default resolution falls back to HKCU\Software\Classes\.ext,
// which registerFileAssociations sets to MyGoPad.Document, so existing
// associations such as a .md already pointing at another editor are overridden.
func clearUserChoice(ext string) error {
	base := fileExtKey(ext)
	var errs []error
	for _, sub := range []string{"UserChoice", "UserChoiceLatest"} {
		if err := regDeleteShellTree(base + `\` + sub); err != nil {
			errs = append(errs, fmt.Errorf("override default app for .%s (%s): %w", ext, sub, err))
		}
	}
	return errors.Join(errs...)
}

// userChoiceProgID returns the ProgID currently recorded in UserChoice or
// UserChoiceLatest for ext, if any.
func userChoiceProgID(ext string) string {
	base := fileExtKey(ext)
	if v, found, err := regGetShellString(base+`\UserChoiceLatest\ProgId`, "ProgId"); err == nil && found {
		return v
	}
	if v, found, err := regGetShellString(base+`\UserChoice`, "ProgId"); err == nil && found {
		return v
	}
	return ""
}

// registerFileAssociations writes the per-user ProgID, Applications entry,
// RegisteredApplications capabilities and .ext -> ProgID defaults for the
// chosen extensions. Existing UserChoice/UserChoiceLatest overrides are
// cleared first so already-associated extensions such as .md switch to
// MyGoPad too. Windows may still ask the user to confirm the default app on
// Windows 10/11, but the association is registered and visible to Explorer
// and the Open With / Default Apps surfaces.
func registerFileAssociations(exePath string, exts []string) error {
	if exePath == "" {
		return fmt.Errorf("empty executable path")
	}
	exeName := filepath.Base(exePath)
	progKey := `Software\Classes\` + shellProgID
	steps := []struct{ key, name, value string }{
		{progKey, "", "MyGoPad Text Document"},
		{progKey + `\DefaultIcon`, "", exePath + ",0"},
		{progKey + `\shell\open\command`, "", shellMenuCommandLine(exePath)},
		{`Software\Classes\Applications\` + exeName + `\shell\open\command`, "", shellMenuCommandLine(exePath)},
		{shellCapKey, "ApplicationName", "MyGoPad"},
		{shellCapKey, "ApplicationDescription", "MyGoPad native text editor"},
		{shellCapKey, "ApplicationIcon", exePath + ",0"},
		{`Software\RegisteredApplications`, "MyGoPad", shellCapKey},
	}
	for _, st := range steps {
		if err := regSetShellString(st.key, st.name, st.value); err != nil {
			return err
		}
	}
	norm := make([]string, 0, len(exts))
	var choiceErrs []error
	for _, raw := range exts {
		ext, ok := normalizeAssocExt(raw)
		if !ok {
			continue
		}
		norm = append(norm, ext)
		// Windows 10/11 resolves UserChoice/UserChoiceLatest before the
		// Classes default; clear them so an existing association (for
		// example .md already bound to another editor) can be overridden.
		if err := clearUserChoice(ext); err != nil {
			choiceErrs = append(choiceErrs, err)
		}
		dotExt := "." + ext
		extKey := `Software\Classes\` + dotExt
		if err := regSetShellString(extKey, "", shellProgID); err != nil {
			return err
		}
		if err := regSetShellString(extKey+`\OpenWithProgids`, shellProgID, ""); err != nil {
			return err
		}
		if err := regSetShellString(`Software\Classes\Applications\`+exeName+`\SupportedTypes`, dotExt, ""); err != nil {
			return err
		}
		if err := regSetShellString(shellCapKey+`\FileAssociations`, dotExt, shellProgID); err != nil {
			return err
		}
	}
	// Keep a plain list of the extensions we registered so Unregister can
	// clean up even if settings.json was lost or reset.
	if err := regSetShellString(shellAppKey, "FileAssociations", strings.Join(norm, ";")); err != nil {
		return err
	}
	notifyShellAssocChanged()
	return errors.Join(choiceErrs...)
}

// unregisterFileAssociations removes the ProgID, capability registration and
// the .ext defaults that still point to MyGoPad, leaving any association the
// user later gave to another app alone.
func unregisterFileAssociations(exts []string) error {
	var errs []error
	exeName := ""
	if exe, err := os.Executable(); err == nil {
		exeName = filepath.Base(exe)
	}
	// Include the list recorded at registration time so extensions are
	// cleaned even when settings were reset.
	if recorded, found, err := regGetShellString(shellAppKey, "FileAssociations"); err != nil {
		errs = append(errs, err)
	} else if found {
		for _, ext := range strings.Split(recorded, ";") {
			if ext = strings.TrimSpace(ext); ext != "" {
				exts = append(exts, ext)
			}
		}
	}
	for _, raw := range exts {
		ext, ok := normalizeAssocExt(raw)
		if !ok {
			continue
		}
		dotExt := "." + ext
		extKey := `Software\Classes\` + dotExt
		if v, found, err := regGetShellString(extKey, ""); err != nil {
			errs = append(errs, err)
		} else if found && strings.EqualFold(v, shellProgID) {
			if err := regDeleteShellValue(extKey, ""); err != nil {
				errs = append(errs, err)
			}
		}
		// If Explorer recorded MyGoPad as the user's choice, clear that too;
		// never touch a choice belonging to another app.
		if strings.EqualFold(userChoiceProgID(ext), shellProgID) {
			if err := clearUserChoice(ext); err != nil {
				errs = append(errs, err)
			}
		}
		if err := regDeleteShellValue(extKey+`\OpenWithProgids`, shellProgID); err != nil {
			errs = append(errs, err)
		}
		if exeName != "" {
			if err := regDeleteShellValue(`Software\Classes\Applications\`+exeName+`\SupportedTypes`, dotExt); err != nil {
				errs = append(errs, err)
			}
		}
	}
	if err := regDeleteShellTree(`Software\Classes\` + shellProgID); err != nil {
		errs = append(errs, err)
	}
	if exeName != "" {
		if err := regDeleteShellTree(`Software\Classes\Applications\` + exeName); err != nil {
			errs = append(errs, err)
		}
	}
	if err := regDeleteShellValue(`Software\RegisteredApplications`, "MyGoPad"); err != nil {
		errs = append(errs, err)
	}
	if err := regDeleteShellTree(shellAppKey); err != nil {
		errs = append(errs, err)
	}
	notifyShellAssocChanged()
	return errors.Join(errs...)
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
