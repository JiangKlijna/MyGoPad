package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	ps "github.com/jiangklijna/MyGoPad/internal/printstyle"
)

type TokenStyleSettings = ps.TokenStyleSettings
type StyleColors = ps.StyleColors
type styleTokenDef = ps.TokenDef

var styleTokenDefs = ps.StyleTokenDefs

func styleColorAt(c *StyleColors, key string) *string { return ps.StyleColorAt(c, key) }
func defaultTokenStyleSettings() map[string]TokenStyleSettings {
	return ps.DefaultTokenStyleSettings()
}
func defaultStyleColors() StyleColors { return ps.DefaultStyleColors() }
func styleColorFields(c StyleColors) []struct {
	Label string
	Value string
} {
	return ps.StyleColorFields(c)
}
func parseHexColor(text string) (s.Color, bool) { return ps.ParseHexColor(text) }
func validHexColor(text string) bool            { return ps.ValidHexColor(text) }
func validTokenFont(f string) bool              { return ps.ValidTokenFont(f) }
func validTokenSizeScale(v float64) bool        { return ps.ValidTokenSizeScale(v) }
func validTokenBackground(text string) bool     { return ps.ValidTokenBackground(text) }
func normalizeTokenStyleSettings(a TokenStyleSettings) TokenStyleSettings {
	return ps.NormalizeTokenStyleSettings(a)
}
func normalizeStyleColors(c StyleColors) StyleColors { return ps.NormalizeStyleColors(c) }
func validateStyleColors(c StyleColors) error        { return ps.ValidateStyleColors(c) }
func customEditorTheme(c StyleColors) *editor.Theme  { return ps.CustomEditorTheme(c) }

// setCustomStyle enables or disables custom syntax colors and applies them to
// every open document, persisting the choice in settings.
func (a *App) setCustomStyle(enabled bool, colors StyleColors) error {
	if enabled {
		if err := validateStyleColors(colors); err != nil {
			return err
		}
	} else {
		colors = normalizeStyleColors(colors)
	}
	next := a.cfg
	next.CustomStyle = enabled
	next.StyleColors = colors
	a.setSettings(next)
	return nil
}

// openStyleConfigurator opens the Style Configurator dialog.
func (a *App) openStyleConfigurator() {
	a.styleMsg.Set("")
	a.styleOpen.Set(true)
}

// styleConfigDialog renders the Style Configurator.
func (a *App) styleConfigDialog() {
	ui.Dialog(a.styleOpen, func(panel ui.Element) {
		panel.Label("Style Configurator")
		panel.Style(s.Width(900), s.Height(700), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		useCustom := ui.NewSignal(a.cfg.CustomStyle)
		colors := normalizeStyleColors(a.cfg.StyleColors)
		type styleRow struct {
			def                     styleTokenDef
			color                   *ui.Signal[string]
			background              *ui.Signal[string]
			bold, italic, underline *ui.Signal[bool]
			font                    *ui.Signal[string]
			size                    *ui.Signal[float64]
		}
		rows := make([]styleRow, 0, len(styleTokenDefs))
		for _, d := range styleTokenDefs {
			attr := colors.Attributes[d.Key]
			size := attr.SizeScale
			if size <= 0 {
				size = 1
			}
			rows = append(rows, styleRow{
				def:        d,
				color:      ui.NewSignal(*styleColorAt(&colors, d.Key)),
				background: ui.NewSignal(attr.Background),
				bold:       ui.NewSignal(attr.Bold),
				italic:     ui.NewSignal(attr.Italic),
				underline:  ui.NewSignal(attr.Underline),
				font:       ui.NewSignal(attr.Font),
				size:       ui.NewSignal(size),
			})
		}
		setFields := func(c StyleColors) {
			c = normalizeStyleColors(c)
			for i := range rows {
				r := &rows[i]
				r.color.Set(*styleColorAt(&c, r.def.Key))
				attr := c.Attributes[r.def.Key]
				size := attr.SizeScale
				if size <= 0 {
					size = 1
				}
				r.background.Set(attr.Background)
				r.bold.Set(attr.Bold)
				r.italic.Set(attr.Italic)
				r.underline.Set(attr.Underline)
				r.font.Set(attr.Font)
				r.size.Set(size)
			}
		}
		buildColors := func() StyleColors {
			var out StyleColors
			out.Attributes = make(map[string]TokenStyleSettings, len(rows))
			for _, r := range rows {
				if p := styleColorAt(&out, r.def.Key); p != nil {
					*p = r.color.Peek()
				}
				out.Attributes[r.def.Key] = TokenStyleSettings{
					Bold:       r.bold.Peek(),
					Italic:     r.italic.Peek(),
					Underline:  r.underline.Peek(),
					Font:       r.font.Peek(),
					SizeScale:  r.size.Peek(),
					Background: r.background.Peek(),
				}
			}
			return out
		}
		apply := func() {
			if err := a.setCustomStyle(useCustom.Peek(), buildColors()); err != nil {
				a.styleMsg.Set(err.Error())
				return
			}
			a.styleOpen.Set(false)
			a.styleMsg.Set("")
			a.toast("Style settings saved")
		}

		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icPalette, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Style Configurator").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Style Configurator").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.styleOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("Choose custom syntax colors, optional token background colors (empty = default paper/editor background), and token font attributes: Bold (B), Italic (I), Underline (U), font family (empty = editor font) and size scale (1 = editor size). Editor background, text, selection and other chrome continue to follow the light or dark theme.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		ui.Checkbox(useCustom, "Use custom syntax colors").Label("Use custom syntax colors")
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Gap(4), s.Width(s.Fill), s.Padding(0, 4)).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill), s.Padding(2, 2)).Children(func() {
					ui.Text("Token").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(82))
					ui.Box().Style(s.Width(22))
					ui.Text("Color").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(100))
					ui.Box().Style(s.Width(22))
					ui.Text("Background").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(100))
					ui.Text("B / I / U").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(104))
					ui.Text("Font family").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(120))
					ui.Text("Size").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(86))
				})
				for _, r := range rows {
					r := r
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill), s.Padding(2, 4)).Children(func() {
						ui.Text(r.def.Label).Style(s.FontSize(13), s.Width(82), s.NoShrink(true))
						ui.Box().Style(s.Width(22), s.Height(22), s.Radius(5), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.Background(func() s.Color {
								if c, ok := parseHexColor(r.color.Get()); ok {
									return c
								}
								return s.Palette.Surface
							}))
						ui.TextInput(r.color).Label(r.def.Label + " color").Style(s.Width(100))
						ui.Box().Style(s.Width(22), s.Height(22), s.Radius(5), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.Background(func() s.Color {
								if c, ok := parseHexColor(r.background.Get()); ok {
									return c
								}
								return s.Palette.Surface
							}))
						ui.TextInput(r.background).Label(r.def.Label + " background").Placeholder("Default").Style(s.Width(100))
						ui.Checkbox(r.bold, "B").Label(r.def.Label + " bold").Tooltip("Bold")
						ui.Checkbox(r.italic, "I").Label(r.def.Label + " italic").Tooltip("Italic")
						ui.Checkbox(r.underline, "U").Label(r.def.Label + " underline").Tooltip("Underline")
						ui.TextInput(r.font).Label(r.def.Label + " font").Placeholder("Default").Style(s.Width(120))
						ui.Stepper(r.size, 0.5, 3.0, 0.1).Label(r.def.Label + " size scale").Tooltip("Size scale (1 = editor font size)").Style(s.Width(86))
					})
				}
			})
		})
		ui.Show(func() bool { return a.styleMsg.Get() != "" }, func() {
			ui.Text(a.styleMsg).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Button("Reset Defaults").OnClick(func() {
				useCustom.Set(true)
				setFields(defaultStyleColors())
				a.styleMsg.Set("")
			})
			ui.Box().Style(s.Grow(1))
			ui.Button("Cancel").OnClick(func() { a.styleOpen.Set(false) })
			ui.PrimaryButton("Apply").OnClick(apply)
		})
	})
}
