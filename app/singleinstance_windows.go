//go:build windows

package app

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	singleInstanceKernel32 = syscall.NewLazyDLL("kernel32.dll")
	singleInstanceUser32   = syscall.NewLazyDLL("user32.dll")

	procCreateMutexW          = singleInstanceKernel32.NewProc("CreateMutexW")
	procAllowSetForegroundWnd = singleInstanceUser32.NewProc("AllowSetForegroundWindow")
	singleInstanceMutexHandle uintptr
	singleInstanceMutexName                 = `Local\MyGoPad.SingleInstance`
	errorAlreadyExists        syscall.Errno = 183
)

// acquireSingleInstanceLock creates a per-session named mutex. The handle is
// kept for the whole process lifetime; Windows closes it when the process
// exits, including after a crash. If the mutex already exists another
// MyGoPad instance is running.
func acquireSingleInstanceLock(configDir string) (bool, error) {
	name, err := syscall.UTF16PtrFromString(singleInstanceMutexName)
	if err != nil {
		return true, err
	}
	handle, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	if handle == 0 {
		return true, fmt.Errorf("create single-instance mutex: %v", callErr)
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == errorAlreadyExists {
		syscall.CloseHandle(syscall.Handle(handle))
		return false, nil
	}
	singleInstanceMutexHandle = handle
	return true, nil
}

// allowForegroundFromSecondInstance lets the already-running instance bring
// its window to the front after this newly launched process exits.
func allowForegroundFromSecondInstance() {
	procAllowSetForegroundWnd.Call(uintptr(0xFFFFFFFF)) // ASFW_ANY
}
