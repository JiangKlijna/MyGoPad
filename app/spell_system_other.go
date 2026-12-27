//go:build !windows

package app

import "errors"

// newSystemSpeller reports that no operating-system spell checker is
// available on this platform; MyGoPad then falls back to its bundled
// English dictionary.
func newSystemSpeller(lang string) (systemSpeller, error) {
	return nil, errors.New("system spell checking is not available on this platform")
}

// systemSpellLanguages returns no languages on platforms without a system
// spell checker.
func systemSpellLanguages() []string { return nil }
