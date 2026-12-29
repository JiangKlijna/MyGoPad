//go:build !windows

package app

import "errors"

// platformShellMenuSupported reports that Explorer context menu registration
// is only available on Windows.
func platformShellMenuSupported() bool { return false }

var errShellMenuPlatform = errors.New("Explorer context menu registration is only available on Windows")

// registerExplorerContextMenu is unavailable outside Windows.
func registerExplorerContextMenu(exePath string) error { return errShellMenuPlatform }

// unregisterExplorerContextMenu is unavailable outside Windows.
func unregisterExplorerContextMenu() error { return errShellMenuPlatform }

// registerFileAssociations is unavailable outside Windows.
func registerFileAssociations(string, []string) error { return errShellMenuPlatform }

// unregisterFileAssociations is unavailable outside Windows.
func unregisterFileAssociations([]string) error { return errShellMenuPlatform }
