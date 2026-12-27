package bowpadlang

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
	"github.com/jiangklijna/MyGoPad/internal/printstyle"
)

// Helpers adapting the language tests to the pure printstyle tables. Print
// layout and editor-theme tests live in the app package.

func defaultSettings() printstyle.Config { return printstyle.Config{} }

func bowPadLanguageOverrides(name string) printstyle.StyleTable {
	return printstyle.BowPadLanguageOverrides(name)
}

func tokenBackgroundRanges(text string, lang *editor.Language, cfg printstyle.Config) []editor.TextBackground {
	return printstyle.TokenBackgroundRanges(text, lang, cfg)
}

func rgbStyleColor(rgb uint32) s.Color { return printstyle.RGBStyleColor(rgb) }
