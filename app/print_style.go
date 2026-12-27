package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
	"github.com/jiangklijna/MyGoPad/internal/printstyle"
)

// Compatibility layer over internal/printstyle. The style tables, language
// overrides and token-background helpers live in printstyle; this file adapts
// them to App Settings and the selected theme family.
type printStyle = printstyle.Style
type printStyleTable = printstyle.StyleTable

var printTokenKinds = printstyle.PrintTokenKinds

func printStyleConfig(cfg Settings) printstyle.Config {
	return printstyle.Config{CustomStyle: cfg.CustomStyle, StyleColors: cfg.StyleColors}
}

func styleColorRGB(hex string) uint32 { return printstyle.StyleColorRGB(hex) }
func bowPadDefaultPrintStyles() printStyleTable {
	return printstyle.BowPadDefaultPrintStyles()
}
func bowPadDarkRGB(rgb uint32) uint32        { return printstyle.BowPadDarkRGB(rgb) }
func rgbStyleColor(rgb uint32) s.Color       { return printstyle.RGBStyleColor(rgb) }
func bowPadAdaptiveColor(rgb uint32) s.Color { return printstyle.BowPadAdaptiveColor(rgb) }
func bowPadEditorTheme() *editor.Theme {
	return printstyle.BowPadEditorTheme()
}
func isConfigurablePrintKind(kind editor.TokenKind) bool {
	return printstyle.IsConfigurablePrintKind(kind)
}
func printStylesForSettings(cfg Settings) printStyleTable {
	return printstyle.StylesForSettings(printStyleConfig(cfg))
}
func bowPadLanguageOverrides(langName string) printStyleTable {
	return printstyle.BowPadLanguageOverrides(langName)
}
func applyPrintBaseFontStyle(styles printStyleTable, bold, italic bool) printStyleTable {
	return printstyle.ApplyPrintBaseFontStyle(styles, bold, italic)
}
func applyPrintLanguageStyles(styles printStyleTable, lang *editor.Language, custom bool) printStyleTable {
	return printstyle.ApplyPrintLanguageStyles(styles, lang, custom)
}
func applyLanguageThemeOverrides(th *editor.Theme, lang *editor.Language, custom bool) {
	printstyle.ApplyLanguageThemeOverrides(th, lang, custom)
}

// bowPadEditorThemeFor returns the editor theme for a document: BowPad's
// default palette or the user's custom style, or the syntax colors of the
// selected theme family variant, plus literal language overrides.
func bowPadEditorThemeFor(cfg Settings, lang *editor.Language) *editor.Theme {
	var th *editor.Theme
	if cfg.CustomStyle {
		th = printstyle.CustomEditorTheme(cfg.StyleColors)
	} else {
		th = printstyle.BowPadEditorTheme()
		applyThemeEditorPalette(th, themeSelectionFor(cfg))
	}
	printstyle.ApplyLanguageThemeOverrides(th, lang, cfg.CustomStyle)
	return th
}

func tokenBackgroundRanges(text string, lang *editor.Language, cfg Settings) []editor.TextBackground {
	return printstyle.TokenBackgroundRanges(text, lang, printStyleConfig(cfg))
}
func tokenBackgroundKinds(lang *editor.Language, cfg Settings) map[editor.TokenKind]uint32 {
	return printstyle.TokenBackgroundKinds(lang, printStyleConfig(cfg))
}
func bufferTokenBackgroundRanges(buf *editor.Buffer, lang *editor.Language, cfg Settings) []editor.TextBackground {
	return printstyle.BufferTokenBackgroundRanges(buf, lang, printStyleConfig(cfg))
}
func tokenBackgroundRangesWithKinds(text string, lang *editor.Language, bgByKind map[editor.TokenKind]uint32) []editor.TextBackground {
	return printstyle.TokenBackgroundRangesWithKinds(text, lang, bgByKind)
}
