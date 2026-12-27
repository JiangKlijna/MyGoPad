package app

import "os"

// statFile is os.Stat behind a small helper, so tests and summaryInfo share
// one call.
func statFile(path string) (os.FileInfo, error) {
	return os.Stat(path)
}
