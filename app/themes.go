package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/jiangklijna/MyGoPad/internal/theme"
)

// Compatibility layer over internal/theme: theme palettes and family metadata
// live in the theme package; this file keeps the application names and binds
// selections to App Settings.

type themeSpec = theme.Spec
type themeFamily = theme.Family
type themeSelection = theme.Selection
type themeColors = theme.Colors

const (
	themeVariantLight    = theme.VariantLight
	themeVariantDark     = theme.VariantDark
	themeVariantSystem   = theme.VariantSystem
	defaultThemeFamilyID = theme.DefaultFamilyID
)

var themeFamilies = theme.Families
var legacyThemeSelections = theme.LegacySelections

func buildUITheme(dark bool, c themeColors) *ui.Theme { return theme.BuildUITheme(dark, c) }
func buildThemeFamilies() []*themeFamily              { return theme.BuildThemeFamilies() }
func themeFamilyByID(id string) *themeFamily          { return theme.FamilyByID(id) }
func themeFamilyOptions() []string                    { return theme.FamilyOptions() }
func themeFamilyLabel(id string) string               { return theme.FamilyLabel(id) }
func themeVariantOptions() []string                   { return theme.VariantOptions() }
func themeVariantLabel(variant string) string         { return theme.VariantLabel(variant) }
func normalizeThemeVariant(variant string) string     { return theme.NormalizeVariant(variant) }
func normalizeThemeSelection(t, v string) themeSelection {
	return theme.NormalizeSelection(t, v)
}
func familyForSelection(sel themeSelection) *themeFamily { return theme.FamilyForSelection(sel) }
func concreteSpec(sel themeSelection, dark bool) *themeSpec {
	return theme.ConcreteSpec(sel, dark)
}
func themeSpecFor(id string) *themeSpec { return theme.SpecFor(id) }
func applyUITheme(ctx *ui.Context, sel themeSelection) {
	theme.ApplyUITheme(ctx, sel)
}
func applyThemeEditorPalette(th *editor.Theme, sel themeSelection) {
	theme.ApplyThemeEditorPalette(th, sel)
}
func nativeThemeIsDark(sel themeSelection) (dark, fixed bool) {
	return theme.NativeThemeIsDark(sel)
}
func themeKeywords(f *themeFamily) string { return theme.ThemeKeywords(f) }

func themeSelectionFor(cfg Settings) themeSelection {
	return theme.NormalizeSelection(cfg.Theme, cfg.ThemeVariant)
}
