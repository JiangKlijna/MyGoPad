//go:build windows

package plugins

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000 // CREATE_NO_WINDOW

// hideCommandWindow keeps shell commands spawned by the GUI app from flashing
// a black console window (cmd.exe and its children inherit the hidden
// console).
func hideCommandWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
