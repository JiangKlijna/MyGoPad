package app

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var settingsNumberButtonStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
	s.Width(28), s.Height(28), s.Padding(0), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(5),
	s.Background(s.Palette.Background), s.TextColor(s.Palette.Text),
	s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
	s.Pressed(s.Background(s.Palette.SurfacePressed)))

// settingsDialog shows MyGoPad's settings dialog. Changes apply when Apply is
// pressed and are saved to settings.json.
func (a *App) settingsDialog() {
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		panel.Label("Settings")
		panel.Style(s.Width(700), s.Height(680), s.Padding(20), s.Gap(12), s.Overflow(s.Clip))

		fontSize := ui.NewSignal(a.cfg.FontSize)
		fontFamily := ui.NewSignal(a.cfg.FontFamily)
		fontBold := ui.NewSignal(a.cfg.FontBold)
		fontItalic := ui.NewSignal(a.cfg.FontItalic)
		tabSize := ui.NewSignal(float64(a.cfg.TabSize))
		useTabs := ui.NewSignal(a.cfg.UseTabs)
		folding := ui.NewSignal(a.cfg.Folding)
		highlight := ui.NewSignal(a.cfg.HighlightLine)
		brackets := ui.NewSignal(a.cfg.BracketColors)
		spellLanguage := ui.NewSignal(a.cfg.SpellLanguage)
		spellUpper := ui.NewSignal(a.cfg.SpellCheckUppercase)
		spellAll := ui.NewSignal(a.cfg.SpellCheckAll)
		autoSave := ui.NewSignal(a.cfg.AutoSave)
		sessionBackup := ui.NewSignal(a.cfg.SessionBackup)
		remember := ui.NewSignal(a.cfg.RememberOpenTabs)
		confirm := ui.NewSignal(a.cfg.ConfirmOnClose)
		tabColor := ui.NewSignal(a.cfg.TabColorByPath)
		minimap := ui.NewSignal(a.cfg.Minimap)
		wrapGuide := ui.NewSignal(float64(a.cfg.WrapGuide))
		defaultEnc := ui.NewSignal(a.cfg.DefaultEncoding)
		defaultEOL := ui.NewSignal(a.cfg.DefaultEOL)

		setAll := func(c Settings) {
			fontSize.Set(c.FontSize)
			fontFamily.Set(c.FontFamily)
			fontBold.Set(c.FontBold)
			fontItalic.Set(c.FontItalic)
			tabSize.Set(float64(c.TabSize))
			useTabs.Set(c.UseTabs)
			folding.Set(c.Folding)
			highlight.Set(c.HighlightLine)
			brackets.Set(c.BracketColors)
			spellLanguage.Set(c.SpellLanguage)
			spellUpper.Set(c.SpellCheckUppercase)
			spellAll.Set(c.SpellCheckAll)
			autoSave.Set(c.AutoSave)
			sessionBackup.Set(c.SessionBackup)
			remember.Set(c.RememberOpenTabs)
			confirm.Set(c.ConfirmOnClose)
			tabColor.Set(c.TabColorByPath)
			minimap.Set(c.Minimap)
			wrapGuide.Set(float64(c.WrapGuide))
			defaultEnc.Set(c.DefaultEncoding)
			defaultEOL.Set(c.DefaultEOL)
		}
		apply := func() {
			next := a.cfg
			next.FontSize = fontSize.Peek()
			next.FontFamily = strings.TrimSpace(fontFamily.Peek())
			next.FontBold = fontBold.Peek()
			next.FontItalic = fontItalic.Peek()
			next.TabSize = int(tabSize.Peek())
			next.UseTabs = useTabs.Peek()
			next.Folding = folding.Peek()
			next.HighlightLine = highlight.Peek()
			next.BracketColors = brackets.Peek()
			next.SpellLanguage = spellLanguage.Peek()
			next.SpellCheckUppercase = spellUpper.Peek()
			next.SpellCheckAll = spellAll.Peek()
			next.AutoSave = autoSave.Peek()
			next.SessionBackup = sessionBackup.Peek()
			next.RememberOpenTabs = remember.Peek()
			next.ConfirmOnClose = confirm.Peek()
			next.TabColorByPath = tabColor.Peek()
			next.Minimap = minimap.Peek()
			next.WrapGuide = int(wrapGuide.Peek())
			next.DefaultEncoding = defaultEnc.Peek()
			next.DefaultEOL = defaultEOL.Peek()
			a.setSettings(next)
			a.settingsOpen.Set(false)
			a.toast("Settings saved")
		}

		// numberSetting is a visible numeric control: minus button, the current
		// value shown as text (unlike MyGo's arrow-only Stepper), plus button,
		// and an optional unit suffix.
		clampStepValue := func(v, lo, hi, step float64) float64 {
			v = math.Max(lo, math.Min(hi, v))
			if step > 0 {
				v = math.Min(hi, lo+math.Round((v-lo)/step)*step)
			}
			return v
		}
		numberSetting := func(label string, sig *ui.Signal[float64], lo, hi, step float64, format func(float64) string) ui.Element {
			if format == nil {
				format = func(v float64) string { return strconv.Itoa(int(math.Round(v))) }
			}
			return ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Button("").Label(label + " decrease").Tooltip("Decrease " + label).Style(settingsNumberButtonStyle).
					OnClick(func() { sig.Set(clampStepValue(sig.Peek()-step, lo, hi, step)) }).
					Children(func() { ui.Text("−").Style(s.FontSize(15), s.FontWeight(s.Semibold)) })
				ui.Row().Style(s.Width(46), s.Height(28), s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(5)).Children(func() {
					ui.Text(func() string { return format(sig.Get()) }).Label(label+" value").
						Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
				})
				ui.Button("").Label(label + " increase").Tooltip("Increase " + label).Style(settingsNumberButtonStyle).
					OnClick(func() { sig.Set(clampStepValue(sig.Peek()+step, lo, hi, step)) }).
					Children(func() { ui.Text("+").Style(s.FontSize(15), s.FontWeight(s.Semibold)) })
			})
		}

		// Header.
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(10)).Children(func() {
			iconEl(icSettings, 20).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Settings").Style(s.FontSize(20), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Settings").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.settingsOpen.Set(false) }).Children(func() { iconEl(icClose, 15) })
		})

		section := func(title string, fn func()) {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Text(strings.ToUpper(title)).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.LetterSpacing(0.6))
				ui.Column().Style(s.Gap(8), s.Padding(12, 14), s.Width(s.Fill), s.Radius(8),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(fn)
			})
		}
		row := func(label string, control func()) {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Text(label).Style(s.FontSize(13), s.Grow(1))
				control()
			})
		}
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Gap(16), s.Width(s.Fill), s.Padding(0, 4)).Children(func() {
				section("Font", func() {
					row("Font size (DIPs)", func() {
						numberSetting("Font size", fontSize, 8, 40, 1, nil)
					})
					row("Font family (empty = monospace)", func() {
						ui.TextInput(fontFamily).Label("Font family").Placeholder("e.g. Cascadia Mono").Style(s.Width(220))
					})
					row("Font style", func() {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(16)).Children(func() {
							ui.Checkbox(fontBold, "Bold").Label("Bold font")
							ui.Checkbox(fontItalic, "Italic").Label("Italic font")
						})
					})
				})
				section("Editor", func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Gap(24), s.Width(s.Fill)).Children(func() {
						ui.Column().Style(s.Gap(8), s.Grow(1)).Children(func() {
							ui.Checkbox(highlight, "Highlight active line").Label("Highlight active line")
							ui.Checkbox(minimap, "Show minimap").Label("Show minimap")
							ui.Checkbox(folding, "Folding margin").Label("Folding margin")
						})
						ui.Column().Style(s.Gap(8), s.Grow(1)).Children(func() {
							ui.Checkbox(brackets, "Color matching brackets").Label("Color matching brackets")
							ui.Checkbox(useTabs, "Indent with tabs").Label("Indent with tabs")
						})
					})
					row("Tab size", func() {
						numberSetting("Tab size", tabSize, 1, 16, 1, nil)
					})
					row("Wrap guide column (0 = off)", func() {
						numberSetting("Wrap guide column", wrapGuide, 0, 240, 10, nil)
					})
					ui.Text("Word wrap, line numbers, whitespace, Auto Braces, Autocomplete and Load Session are toggled in Tool → Show.").
						Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
				})
				section("Spell check", func() {
					row("Spell check language", func() {
						ui.SelectNamed(spellLanguage, spellLanguageValues(a.cfg.SpellLanguage), func(v string) string {
							return a.spellLanguageLabel(v)
						}).Label("Spell check language").Style(s.Width(260))
					})
					ui.Row().Style(s.Direction(s.Horizontal), s.Gap(24), s.Width(s.Fill)).Children(func() {
						ui.Checkbox(spellUpper, "Check words with uppercase letters").Label("Check words with uppercase letters")
						ui.Checkbox(spellAll, "Check all words (including code)").Label("Check all words (including code)")
					})
					ui.Text("Turn Spell Check on or off from Tool → Tools → Spelling (or the command palette).").
						Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
				})
				section("Files and session", func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Gap(24), s.Width(s.Fill)).Children(func() {
						ui.Column().Style(s.Gap(8), s.Grow(1)).Children(func() {
							ui.Checkbox(autoSave, "Auto save on tab switch and close").Label("Auto save on tab switch and close")
							ui.Checkbox(sessionBackup, "Back up unsaved changes when closing").Label("Back up unsaved changes when closing")
							ui.Checkbox(remember, "Remember open tabs as they change").Label("Remember open tabs as they change")
						})
						ui.Column().Style(s.Gap(8), s.Grow(1)).Children(func() {
							ui.Checkbox(confirm, "Ask before closing unsaved files").Label("Ask before closing unsaved files")
							ui.Checkbox(tabColor, "Color tabs by file path").Label("Color tabs by file path")
						})
					})
					ui.Row().Style(s.Direction(s.Horizontal), s.Gap(24), s.Width(s.Fill)).Children(func() {
						ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
							ui.Text("Default encoding for new files").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
							ui.Select(defaultEnc, EncodingNames).Label("Default encoding").Style(s.Width(190))
						})
						ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
							ui.Text("Default line ending for new files").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
							ui.SelectNamed(defaultEOL, []string{"\r\n", "\n", "\r"}, func(v string) string {
								switch v {
								case "\n":
									return "Unix (LF)"
								case "\r":
									return "Mac (CR)"
								}
								return "Windows (CRLF)"
							}).Label("Default line ending").Style(s.Width(190))
						})
					})
					ui.Text("Theme and Light/Dark are in Tool → Appearance; file tree width is dragged on its divider; session restore is Tool → Show → Load Session.").
						Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
				})
			})
		})

		// Footer.
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Button("Reset Defaults").OnClick(func() { setAll(defaultSettings()) })
			ui.Box().Style(s.Grow(1))
			ui.Button("Cancel").OnClick(func() { a.settingsOpen.Set(false) })
			ui.PrimaryButton("Apply").OnClick(apply)
		})
	})
}

// summaryDialog shows the Document Summary window.
func (a *App) summaryDialog() {
	ui.Dialog(a.summaryOpen, func(panel ui.Element) {
		panel.Label("Document Summary")
		panel.Style(s.Width(560), s.MaxHeight(620), s.Padding(18), s.Gap(12))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icInfo, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Document Summary").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Summary").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.summaryOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.ScrollView().Style(s.MaxHeight(430), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Gap(1), s.Width(s.Fill), s.Background(s.Palette.Surface), s.Radius(6),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(4)).Children(func() {
				for _, line := range a.summaryInfo() {
					label, value, _ := strings.Cut(line, ": ")
					ui.Row().Style(s.Direction(s.Horizontal), s.Gap(12), s.Padding(5, 8), s.Width(s.Fill),
						s.Background(s.Palette.Background)).Children(func() {
						ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Width(110))
						ui.Text(value).Style(s.FontSize(12), s.Grow(1), s.NoWrap(true))
					})
				}
			})
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End)).Children(func() {
			ui.PrimaryButton("Close").OnClick(func() { a.summaryOpen.Set(false) })
		})
	})
}

// aboutDialog shows the About MyGoPad window.
func (a *App) aboutDialog() {
	ui.Dialog(a.aboutOpen, func(panel ui.Element) {
		panel.Label("About MyGoPad")
		panel.Style(s.Width(500), s.Padding(24), s.Gap(12), s.Align(s.Center))
		logoEl(84)
		ui.Text("MyGoPad").Style(s.FontSize(26), s.FontWeight(s.Bold))
		ui.Text("Version 1.0.0").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Text("A simple and fast text editor with a ribbon interface, written in Go with MyGo's native UI.").
			Style(s.FontSize(13), s.TextAlign(s.Center), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		ui.Column().Style(s.Gap(5), s.Width(s.Fill)).Children(func() {
			for _, line := range []string{
				"• Syntax highlighting for dozens of languages",
				"• UTF-8, UTF-16, UTF-32, ANSI and East Asian encodings",
				"• Tabs, file tree, bookmarks, find and replace, find in files",
				"• Ribbon toolbar, command palette, and a gallery of classic themes",
				"• No webview: MyGo's GPU-drawn native UI all the way down",
			} {
				ui.Text(line).Style(s.FontSize(12))
			}
		})
		ui.Text("Inspired by BowPad by Stefan Küng. This is an independent native-UI implementation.").
			Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
		ui.PrimaryButton("Close").OnClick(func() { a.aboutOpen.Set(false) })
	})
}

// symbolsDialog shows the Go to Symbol list for the active document.
func (a *App) symbolsDialog() {
	ui.Dialog(a.symbolsOpen, func(panel ui.Element) {
		panel.Label("Go to Symbol")
		panel.Style(s.Width(540), s.Height(520), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		filter := ui.NewSignal("")
		filtered := ui.NewMemoFunc(func() []symbolItem {
			q := strings.ToLower(strings.TrimSpace(filter.Get()))
			all := a.symbolsSig.Get()
			if q == "" {
				return all
			}
			out := make([]symbolItem, 0, len(all))
			for _, sym := range all {
				if strings.Contains(strings.ToLower(sym.Name), q) || strings.Contains(strings.ToLower(sym.Kind), q) {
					out = append(out, sym)
				}
			}
			return out
		}, nil)
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icList, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Go to Symbol").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Symbols").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.symbolsOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.TextInput(filter).Label("Filter symbols").Placeholder("Filter symbols…").AutoFocus().Style(s.Width(s.Fill))
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(s.Palette.Background), s.Radius(6),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("No symbols found").Style(s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Padding(4), s.Width(s.Fill)).Children(func() {
					ui.For(filtered, func(sym symbolItem) string { return fmt.Sprintf("%d:%d:%s", sym.Line, sym.Col, sym.Name) }, func(sym symbolItem) {
						label := fmt.Sprintf("%s  %s  line %d", sym.Name, sym.Kind, sym.Line+1)
						ui.Row().Label(label).Role(ui.RoleButton).Focusable().
							Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(5, 10), s.Width(s.Fill),
								s.Radius(4), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
							OnClick(func() { a.gotoSymbol(sym) }).Children(func() {
							iconEl(icCode, 14).Style(s.TextColor(s.Palette.Accent))
							ui.Text(sym.Name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.Grow(1), s.NoWrap(true))
							ui.Text(sym.Kind).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							ui.Text(strconv.Itoa(sym.Line+1)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(34))
						})
					})
				})
			})
		})
	})
}

// sortDialog shows the Sort Lines options.
func (a *App) sortDialog() {
	ui.Dialog(a.sortOpen, func(panel ui.Element) {
		panel.Label("Sort Lines")
		panel.Style(s.Width(360), s.Padding(18), s.Gap(12))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
			iconEl(icSort, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Sort Lines").Style(s.FontSize(16), s.FontWeight(s.Bold))
		})
		ui.Text("Sorts the selected lines, or the whole document when nothing is selected.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
		ui.Checkbox(a.sortDesc, "Descending order").Label("Descending order")
		ui.Checkbox(a.sortCase, "Match case").Label("Match case")
		ui.Checkbox(a.sortNumeric, "Numeric order").Label("Numeric order")
		ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("Cancel").OnClick(func() { a.sortOpen.Set(false) })
			ui.PrimaryButton("Sort").OnClick(a.applySortActive)
		})
	})
}
