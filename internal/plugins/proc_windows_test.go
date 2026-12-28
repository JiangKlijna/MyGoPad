//go:build windows

package plugins

import (
	"os/exec"
	"testing"
)

func TestShellCommandHidesConsoleWindow(t *testing.T) {
	cmd := exec.Command("cmd", "/C", "echo hi")
	hideCommandWindow(cmd)
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow || cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Errorf("Windows command attributes do not hide the console window: %+v", cmd.SysProcAttr)
	}
}
