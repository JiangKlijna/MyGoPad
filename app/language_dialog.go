package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// openLanguageDialog shows the searchable language picker for the active
// document instead of a long dropdown menu.
func (a *App) openLanguageDialog() {
	if a.active.Peek() == nil {
		return
	}
	a.langFilter.Set("")
	a.langOpen.Set(true)
}

// chooseLanguage applies the selected syntax language and closes the picker.
func (a *App) chooseLanguage(name string) {
	a.setLanguageActive(name)
	a.langOpen.Set(false)
}

// languageDialog renders the Select Language dialog: a filter field above a
// scrollable list of every available syntax language, with the current one
// highlighted.
func (a *App) languageDialog() {
	ui.Dialog(a.langOpen, func(panel ui.Element) {
		panel.Label("Select Language")
		panel.Style(s.Width(520), s.Height(620), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		names := languageNames()
		filtered := ui.NewMemoFunc(func() []string {
			q := strings.ToLower(strings.TrimSpace(a.langFilter.Get()))
			if q == "" {
				return names
			}
			out := make([]string, 0, len(names))
			for _, name := range names {
				if strings.Contains(strings.ToLower(name), q) {
					out = append(out, name)
				}
			}
			return out
		}, nil)
		isCurrent := func(name string) bool {
			d := a.active.Get()
			return d != nil && languageName(d.Buf.Language()) == name
		}

		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icCode, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Select Language").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Language").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.langOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("Choose a syntax highlighting language. Type to filter the list.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.TextInput(a.langFilter).Label("Filter languages").Placeholder("Filter languages…").
			AutoFocus().Style(s.Width(s.Fill))
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(s.Palette.Background), s.Radius(6),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("No languages found").Style(s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(1), s.Padding(4), s.Width(s.Fill)).Children(func() {
					ui.For(filtered, func(name string) string { return name }, func(name string) {
						row := ui.Row().Label(name).Role(ui.RoleButton).Focusable().
							Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(5, 10), s.Width(s.Fill),
								s.Radius(4), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.Dynamic(func() s.Attr {
									if isCurrent(name) {
										return s.Background(s.Palette.SurfacePressed)
									}
									return s.Of()
								}))
						row.OnClick(func() { a.chooseLanguage(name) }).Children(func() {
							iconEl(icCode, 14).Style(s.TextColor(s.Palette.Accent))
							ui.Text(name).Style(s.FontSize(13), s.Grow(1), s.SingleLine(true), s.NoWrap(true))
							ui.Show(func() bool { return isCurrent(name) }, func() {
								ui.Text("active").Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
							})
						})
					})
				})
			})
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Button("Close").OnClick(func() { a.langOpen.Set(false) })
		})
	})
}
