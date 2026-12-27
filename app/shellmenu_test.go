package app

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestShellMenuCommandLine(t *testing.T) {
	const exe = `C:\Program Files\MyGoPad\mygopad.exe`
	if got, want := shellMenuCommandLine(exe), `"`+exe+`" "%1"`; got != want {
		t.Errorf("shellMenuCommandLine = %q, want %q", got, want)
	}
}

func TestShellMenuRegistrationCommands(t *testing.T) {
	a := newTestApp(t)
	a.shellMenuSupported = func() bool { return true }
	var gotExe string
	regCalls, unregCalls := 0, 0
	a.shellMenuRegister = func(exe string) error {
		regCalls++
		gotExe = exe
		return nil
	}
	a.shellMenuUnregister = func() error {
		unregCalls++
		return nil
	}

	if !a.runCommand("tools.registerContextMenu") {
		t.Fatalf("tools.registerContextMenu missing or disabled on a supported platform")
	}
	if regCalls != 1 {
		t.Fatalf("register calls = %d, want 1", regCalls)
	}
	if gotExe == "" || !filepath.IsAbs(gotExe) {
		t.Errorf("registered executable = %q, want an absolute path", gotExe)
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Registered") {
		t.Errorf("register toast = %q", got)
	}

	if !a.runCommand("tools.unregisterContextMenu") {
		t.Fatalf("tools.unregisterContextMenu missing or disabled on a supported platform")
	}
	if unregCalls != 1 {
		t.Errorf("unregister calls = %d, want 1", unregCalls)
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Removed") {
		t.Errorf("unregister toast = %q", got)
	}

	// Registration errors are reported through the error toast.
	a.shellMenuRegister = func(exe string) error { return errors.New("access denied") }
	a.registerShellMenu()
	if !strings.Contains(a.lastError, "access denied") {
		t.Errorf("lastError = %q, want access denied", a.lastError)
	}

	// On platforms without the integration the commands are disabled and a
	// direct call only shows a hint.
	a.shellMenuSupported = func() bool { return false }
	if a.runCommand("tools.registerContextMenu") {
		t.Errorf("register command enabled when the platform is unsupported")
	}
	if a.runCommand("tools.unregisterContextMenu") {
		t.Errorf("unregister command enabled when the platform is unsupported")
	}
	a.unregisterShellMenu()
	if got := a.toastText.Peek(); !strings.Contains(got, "only available on Windows") {
		t.Errorf("unsupported platform toast = %q", got)
	}
}
