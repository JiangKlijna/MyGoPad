package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

var (
	themeGalleryVariantStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(5),
		s.Height(28), s.Padding(0, 10), s.Radius(5), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background), s.TextColor(s.Palette.Text), s.FontSize(11),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
		s.Checked(s.Background(s.Palette.Selection), s.BorderColor(s.Palette.Accent), s.FontWeight(s.Medium)),
		s.Disabled(s.Opacity(0.4)))
	themeGalleryCardStyle = s.Of(s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Start), s.Gap(6),
		s.Width(350), s.Padding(9), s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
		s.Checked(s.Background(s.Palette.Selection), s.BorderColor(s.Palette.Accent)))
	themeGalleryPreviewStyle = s.Of(s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Center), s.Gap(1),
		s.Width(s.Fill), s.Height(74), s.Padding(5, 9), s.Radius(5), s.BorderWidth(1), s.Overflow(s.Clip))
	themeGalleryLineStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(0), s.Width(s.Fill), s.NoShrink(true))
	themeGalleryMetaStyle = s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoWrap(true))
)

// themePreviewToken returns the syntax color a gallery preview uses for a
// token kind. Named families show their variant palette; BowPad variants
// keep the adaptive palette and show a representative BowPad sample.
func themePreviewToken(def *themeSpec, kind editor.TokenKind) s.Color {
	if def.Editor != nil {
		if c, ok := def.Editor[kind]; ok && c.IsSet() {
			return c
		}
	}
	pick := func(light, darkHex string) s.Color {
		if def.Dark {
			return s.Hex(darkHex)
		}
		return s.Hex(light)
	}
	switch kind {
	case editor.TokenKeyword, editor.TokenOperator:
		return pick("#0000ff", "#7070ff")
	case editor.TokenFunction:
		return pick("#a21caf", "#e879f9")
	case editor.TokenString, editor.TokenCode:
		return pick("#4b5563", "#bbbbbb")
	case editor.TokenNumber:
		return pick("#c2410c", "#ff9d5c")
	case editor.TokenComment:
		return pick("#008000", "#6a9955")
	default:
		if def.Dark {
			return s.Hex("#d4d4d4")
		}
		return s.Hex("#1f2328")
	}
}

// themePreviewCard builds one clickable Light or Dark variant card of a theme
// family: a miniature editor preview with syntax colors, accent and selection
// swatches, the variant name and an Active badge. Choosing it selects the
// family and that variant at once.
func (a *App) themePreviewCard(fam *themeFamily, def *themeSpec) ui.Element {
	preview := def.UI
	token := func(kind editor.TokenKind) s.Color { return themePreviewToken(def, kind) }
	return ui.Button("").Label("Theme: " + def.Label).Tooltip(def.Description).
		Style(themeGalleryCardStyle).
		Checked(func() bool {
			sel := a.themeSig.Get()
			return sel.Family == fam.ID && sel.Variant == def.Variant
		}).
		OnClick(func() { a.setThemeSelection(fam.ID, def.Variant) }).
		Children(func() {
			ui.Column().Style(themeGalleryPreviewStyle, s.Background(preview.Background), s.BorderColor(preview.Border)).
				Children(func() {
					ui.Text("// preview").Style(s.FontSize(9.5), s.TextColor(token(editor.TokenComment)), s.SingleLine(true), s.NoWrap(true))
					ui.Row().Style(themeGalleryLineStyle).Children(func() {
						ui.Text("func").Style(s.FontSize(9.5), s.TextColor(token(editor.TokenKeyword)), s.SingleLine(true), s.NoWrap(true))
						ui.Text(" main").Style(s.FontSize(9.5), s.TextColor(token(editor.TokenFunction)), s.SingleLine(true), s.NoWrap(true))
						ui.Text("() {").Style(s.FontSize(9.5), s.TextColor(token(editor.TokenText)), s.SingleLine(true), s.NoWrap(true))
					})
					ui.Row().Style(themeGalleryLineStyle).Children(func() {
						ui.Text("  return").Style(s.FontSize(9.5), s.TextColor(token(editor.TokenKeyword)), s.SingleLine(true), s.NoWrap(true))
						ui.Text(" 42").Style(s.FontSize(9.5), s.TextColor(token(editor.TokenNumber)), s.SingleLine(true), s.NoWrap(true))
						ui.Text(" + ").Style(s.FontSize(9.5), s.TextColor(token(editor.TokenText)), s.SingleLine(true), s.NoWrap(true))
						ui.Text("\"ok\"").Style(s.FontSize(9.5), s.TextColor(token(editor.TokenString)), s.SingleLine(true), s.NoWrap(true))
					})
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Width(s.Fill), s.Margin(2, 0, 0, 0)).Children(func() {
						ui.Box().Style(s.Width(30), s.Height(5), s.Radius(3), s.Background(preview.Accent))
						ui.Box().Style(s.Width(46), s.Height(5), s.Radius(3), s.Background(preview.Selection))
						ui.Box().Style(s.Width(22), s.Height(5), s.Radius(3), s.Background(preview.Surface), s.BorderWidth(1), s.BorderColor(preview.Border))
					})
				})
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Width(s.Fill)).Children(func() {
				ui.Text(def.Label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.Grow(1), s.SingleLine(true), s.NoWrap(true))
				ui.Show(func() bool {
					sel := a.themeSig.Get()
					return sel.Family == fam.ID && sel.Variant == def.Variant
				}, func() {
					ui.Text("Active").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				})
			})
			variantName := "Light"
			if def.Variant == themeVariantDark {
				variantName = "Dark"
			}
			ui.Text(fam.Label + " · " + variantName).Style(themeGalleryMetaStyle)
		})
}

// themeGalleryDialog renders the visual theme chooser. A theme is a family
// (BowPad, VS Code, Eclipse, IntelliJ IDEA, Solarized) and each family has
// its own Light and Dark variants; the top Appearance strip switches the
// current family's Light/Dark/Follow System appearance, while each variant
// card selects a family and appearance together. Changes apply live.
func (a *App) themeGalleryDialog() {
	ui.Dialog(a.themeGalleryOpen, func(panel ui.Element) {
		panel.Label("Theme Gallery")
		panel.Style(s.Width(790), s.Height(750), s.Padding(20), s.Gap(9), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(9), s.Width(s.Fill)).Children(func() {
			iconEl(icPalette, 20).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Theme Gallery").Style(s.FontSize(20), s.FontWeight(s.Bold), s.Grow(1))
			ui.Text(func() string { return "Current: " + a.themeSig.Get().Label() }).
				Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoWrap(true))
			ui.Button("").Label("Close Themes").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.themeGalleryOpen.Set(false) }).Children(func() { iconEl(icClose, 15) })
		})
		ui.Text("Pick a theme, then choose that theme's Light or Dark appearance. Every theme keeps its own look and syntax colors in both variants.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7), s.Width(s.Fill)).Children(func() {
			ui.Text("Appearance").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
			for _, opt := range []struct {
				variant string
				icon    *ui.SVG
			}{
				{themeVariantLight, icSun},
				{themeVariantDark, icMoon},
				{themeVariantSystem, icMonitor},
			} {
				opt := opt
				ui.Button("").Label("Appearance: " + themeVariantLabel(opt.variant)).Tooltip("Switch the current theme to " + themeVariantLabel(opt.variant)).
					Style(themeGalleryVariantStyle).
					Checked(func() bool { return a.themeSig.Get().Variant == opt.variant }).
					OnClick(func() { a.setThemeVariant(opt.variant) }).
					Children(func() {
						tintedIconEl(opt.icon, 13)
						ui.Text(themeVariantLabel(opt.variant)).Style(s.FontSize(11), s.SingleLine(true), s.NoWrap(true))
					})
			}
			ui.Text("Follow System uses the selected theme's own Light or Dark variant to match the desktop.").
				Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.SingleLine(true), s.NoWrap(true))
		})
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Gap(12), s.Width(s.Fill), s.Padding(0, 4, 6, 0)).Children(func() {
				for _, fam := range themeFamilies {
					fam := fam
					ui.Column().Style(s.Gap(5), s.Width(s.Fill)).Children(func() {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
							ui.Text(fam.Label).Style(s.FontSize(13), s.FontWeight(s.Semibold)).Tooltip(fam.Description)
							ui.Text("Light and Dark variants").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoWrap(true))
						})
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12), s.Width(s.Fill)).Children(func() {
							a.themePreviewCard(fam, fam.Light)
							a.themePreviewCard(fam, fam.Dark)
						})
					})
				}
			})
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Text("Tip: the ribbon Light / Dark buttons switch the current theme's variant; Ctrl+Alt+D does the same.").
				Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Grow(1))
			ui.PrimaryButton("Done").OnClick(func() { a.themeGalleryOpen.Set(false) })
		})
	})
}
