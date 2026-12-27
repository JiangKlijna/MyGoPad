package app

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/jiangklijna/MyGoPad/internal/bowpadlang"
)

// Compatibility wrappers over internal/bowpadlang so the application keeps
// using its short names while language definitions live in their own package.
var customLanguages = bowpadlang.CustomLanguages

func languageForFile(filename, text string) *editor.Language {
	return bowpadlang.LanguageForFile(filename, text)
}

func languageForBuffer(filename string, buf *editor.Buffer) *editor.Language {
	return bowpadlang.LanguageForBuffer(filename, buf)
}

func languageByToken(token string) *editor.Language {
	return bowpadlang.LanguageByToken(token)
}

func languageName(l *editor.Language) string {
	return bowpadlang.LanguageName(l)
}

func languageNames() []string {
	return bowpadlang.LanguageNames()
}
