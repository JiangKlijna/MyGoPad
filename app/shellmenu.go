package app

import (
	"os"
	"path/filepath"
)

// shellMenuCommandLine returns the Explorer command line that opens a file
// with MyGoPad. %1 is replaced by Explorer with the clicked file's path.
func shellMenuCommandLine(exePath string) string {
	return `"` + exePath + `" "%1"`
}

// registrationExecutable returns the absolute path of the running
// executable used by Explorer and file-association registration.
func registrationExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

// registerShellMenu adds "Open with MyGoPad" to the Explorer file context
// menu for the current user.
func (a *App) registerShellMenu() {
	if a.shellMenuSupported != nil && !a.shellMenuSupported() {
		a.toast("Explorer context menu registration is only available on Windows")
		return
	}
	exe, err := registrationExecutable()
	if err != nil {
		a.reportError("Register Explorer Context Menu", err)
		return
	}
	register := a.shellMenuRegister
	if register == nil {
		register = registerExplorerContextMenu
	}
	a.runAsync(func() {
		err := register(exe)
		a.uiDo(func() {
			if err != nil {
				a.reportError("Register Explorer Context Menu", err)
				return
			}
			a.toast(`Registered "Open with MyGoPad" in the Explorer context menu`)
		})
	})
}

// unregisterShellMenu removes "Open with MyGoPad" from the Explorer file
// context menu.
func (a *App) unregisterShellMenu() {
	if a.shellMenuSupported != nil && !a.shellMenuSupported() {
		a.toast("Explorer context menu registration is only available on Windows")
		return
	}
	unregister := a.shellMenuUnregister
	if unregister == nil {
		unregister = unregisterExplorerContextMenu
	}
	a.runAsync(func() {
		err := unregister()
		a.uiDo(func() {
			if err != nil {
				a.reportError("Unregister Explorer Context Menu", err)
				return
			}
			a.toast(`Removed "Open with MyGoPad" from the Explorer context menu`)
		})
	})
}
