//go:build !windows

package app

import (
	"errors"
	"os"
)

// platformTrashFile removes path on platforms without the Windows Recycle
// Bin. The caller has already confirmed the deletion with the user.
func platformTrashFile(path string) error {
	if path == "" {
		return errors.New("empty file path")
	}
	return os.Remove(path)
}

var errFilePropertiesPlatform = errors.New("file properties are only available on Windows")

// platformShowFileProperties is unavailable outside Windows.
func platformShowFileProperties(string) error { return errFilePropertiesPlatform }

// platformFilePropertiesSupported reports that the Windows file properties
// dialog is unavailable.
func platformFilePropertiesSupported() bool { return false }
