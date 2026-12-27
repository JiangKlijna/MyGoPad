//go:build windows

package app

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// shFileOpStructW mirrors SHFILEOPSTRUCTW from shellapi.h (x64 layout:
// 8 + 4 + 4 pad + 8 + 8 + 2 + 2 pad + 4 + 8 + 8 = 56 bytes).
type shFileOpStructW struct {
	Hwnd                  uintptr
	WFunc                 uint32
	PFrom                 *uint16
	PTo                   *uint16
	FFlags                uint16
	FAnyOperationsAborted int32
	HNameMappings         uintptr
	LpszProgressTitle     *uint16
}

const (
	shFileOpDelete         = 3
	fofSilent              = 0x0004
	fofNoConfirmation      = 0x0010
	fofAllowUndo           = 0x0040
	fofNoErrorUI           = 0x0400
	shFileOpSuccess        = 0
	shellExecuteShowNormal = 5
	shellExecuteMinSuccess = 32
)

var (
	fileOpsShell32       = syscall.NewLazyDLL("shell32.dll")
	procSHFileOperationW = fileOpsShell32.NewProc("SHFileOperationW")
	procShellExecuteW    = fileOpsShell32.NewProc("ShellExecuteW")
)

// platformTrashFile sends path to the Recycle Bin, like BowPad's File
// Delete command (IFileOperation with FOFX_RECYCLEONDELETE). The caller has
// already confirmed the deletion with the user.
func platformTrashFile(path string) error {
	if path == "" {
		return fmt.Errorf("empty file path")
	}
	from, err := syscall.UTF16FromString(path)
	if err != nil {
		return err
	}
	// SHFILEOPSTRUCT requires a double-NUL-terminated list.
	from = append(from, 0)
	op := shFileOpStructW{
		WFunc:  shFileOpDelete,
		PFrom:  &from[0],
		FFlags: fofAllowUndo | fofNoConfirmation | fofSilent | fofNoErrorUI,
	}
	r, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	runtime.KeepAlive(from)
	if r != shFileOpSuccess {
		return fmt.Errorf("recycle %s: shell error %d", path, r)
	}
	if op.FAnyOperationsAborted != 0 {
		return fmt.Errorf("recycle %s: operation aborted", path)
	}
	return nil
}

// platformShowFileProperties opens the Windows Explorer file properties
// dialog for path.
func platformShowFileProperties(path string) error {
	if path == "" {
		return fmt.Errorf("empty file path")
	}
	verb, err := syscall.UTF16PtrFromString("properties")
	if err != nil {
		return err
	}
	file, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	r, _, callErr := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), 0, 0, shellExecuteShowNormal)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(file)
	if r <= shellExecuteMinSuccess {
		if callErr != nil && callErr != syscall.Errno(0) {
			return fmt.Errorf("show file properties: %w", callErr)
		}
		return fmt.Errorf("show file properties: shell error %d", r)
	}
	return nil
}

// platformFilePropertiesSupported reports whether opening the system file
// properties dialog is available.
func platformFilePropertiesSupported() bool { return true }
