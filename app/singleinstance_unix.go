//go:build !windows

package app

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

var singleInstanceLockFile *os.File

// acquireSingleInstanceLock takes a non-blocking exclusive flock on a lock
// file in the config directory. The open file is kept for the process
// lifetime so the kernel releases the lock on exit or crash.
func acquireSingleInstanceLock(configDir string) (bool, error) {
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return true, err
	}
	f, err := os.OpenFile(filepath.Join(configDir, "instance.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return true, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return false, nil
		}
		return true, err
	}
	singleInstanceLockFile = f
	return true, nil
}

func allowForegroundFromSecondInstance() {}
