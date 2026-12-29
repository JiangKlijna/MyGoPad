package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// assocOption is one extension offered in the Windows Register dialog.
type assocOption struct {
	Ext   string
	Label string
}

// assocExtensionOptions lists the common text/code extensions offered as
// MyGoPad defaults when registering the Windows integration.
var assocExtensionOptions = []assocOption{
	{"txt", "Plain text"}, {"md", "Markdown"}, {"markdown", "Markdown (long)"},
	{"log", "Log"}, {"json", "JSON"}, {"jsonl", "JSON Lines"},
	{"xml", "XML"}, {"html", "HTML"}, {"htm", "HTML (short)"},
	{"css", "CSS"}, {"scss", "SCSS"}, {"less", "Less"},
	{"js", "JavaScript"}, {"mjs", "ES module"}, {"jsx", "React JSX"},
	{"ts", "TypeScript"}, {"tsx", "React TSX"}, {"vue", "Vue"},
	{"go", "Go"}, {"mod", "Go module"}, {"sum", "Go checksum"},
	{"py", "Python"}, {"java", "Java"}, {"c", "C"}, {"h", "C header"},
	{"cpp", "C++"}, {"hpp", "C++ header"}, {"cs", "C#"}, {"rs", "Rust"},
	{"rb", "Ruby"}, {"php", "PHP"}, {"swift", "Swift"}, {"kt", "Kotlin"},
	{"lua", "Lua"}, {"pl", "Perl"}, {"sh", "Shell"}, {"bat", "Batch"},
	{"cmd", "Command script"}, {"ps1", "PowerShell"}, {"sql", "SQL"},
	{"yaml", "YAML"}, {"yml", "YAML (short)"}, {"toml", "TOML"},
	{"ini", "INI"}, {"cfg", "Config"}, {"conf", "Config (short)"},
	{"properties", "Properties"}, {"csv", "CSV"}, {"diff", "Diff"},
	{"patch", "Patch"}, {"svg", "SVG"}, {"env", "Environment"},
}

func normalizeAssocExt(ext string) (string, bool) {
	ext = strings.ToLower(strings.TrimSpace(ext))
	ext = strings.TrimPrefix(ext, ".")
	if ext == "" {
		return "", false
	}
	for _, r := range ext {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '+' || r == '-' || r == '_') {
			return "", false
		}
	}
	return ext, true
}

func (a *App) initAssociationChecks() {
	a.assocChecks = make(map[string]*ui.Signal[bool], len(assocExtensionOptions))
	for _, opt := range assocExtensionOptions {
		a.assocChecks[opt.Ext] = ui.NewSignal(false)
	}
	a.syncAssociationChecks()
}

func (a *App) syncAssociationChecks() {
	// Default to every offered extension checked; when associations were
	// saved before, restore exactly those.
	selected := map[string]bool{}
	if len(a.cfg.FileAssociations) > 0 {
		for _, raw := range a.cfg.FileAssociations {
			if ext, ok := normalizeAssocExt(raw); ok {
				selected[ext] = true
			}
		}
	} else {
		for _, opt := range assocExtensionOptions {
			selected[opt.Ext] = true
		}
	}
	for ext, sig := range a.assocChecks {
		sig.Set(selected[ext])
	}
}

func (a *App) setAllAssociationChecks(on bool) {
	for _, sig := range a.assocChecks {
		sig.Set(on)
	}
}

func (a *App) selectedAssociationExts() []string {
	out := make([]string, 0, len(assocExtensionOptions))
	for _, opt := range assocExtensionOptions {
		if sig := a.assocChecks[opt.Ext]; sig != nil && sig.Peek() {
			out = append(out, opt.Ext)
		}
	}
	return out
}

func (a *App) integrationSupported() bool {
	return a.shellMenuSupported != nil && a.shellMenuSupported()
}

// openAssociationDialog opens the Windows Register dialog with the current
// associations (or the common defaults when none were chosen yet).
func (a *App) openAssociationDialog() {
	if !a.integrationSupported() {
		a.toast("Windows integration is only available on Windows")
		return
	}
	a.syncAssociationChecks()
	a.assocMsg.Set("")
	a.assocOpen.Set(true)
}

// maybeFirstRunRegistration shows the Bandizip-style first-run prompt on
// Windows so new users can pick which file types open with MyGoPad.
func (a *App) maybeFirstRunRegistration() {
	if !a.integrationSupported() || a.cfg.FileAssocPrompted {
		return
	}
	a.cfg.FileAssocPrompted = true
	_ = saveSettings(a.configDir, a.cfg)
	a.openAssociationDialog()
}

// registerIntegration registers the Explorer context menu and the selected
// default file associations in one step. The registry and Windows 11 package
// work runs on a background goroutine so the UI never blocks; results and
// settings updates return to the main thread through uiDo.
func (a *App) registerIntegration() {
	if !a.integrationSupported() {
		a.toast("Windows integration is only available on Windows")
		return
	}
	if a.assocBusy.Peek() {
		return
	}
	exe, err := registrationExecutable()
	if err != nil {
		a.reportError("Register MyGoPad", err)
		return
	}
	exts := a.selectedAssociationExts()
	regMenu, regAssoc := a.shellMenuRegister, a.shellAssocRegister
	a.assocBusy.Set(true)
	a.assocMsg.Set("Registering MyGoPad…")
	a.runAsync(func() {
		var errs []error
		if regMenu != nil {
			if err := regMenu(exe); err != nil {
				errs = append(errs, err)
			}
		}
		if regAssoc != nil {
			if err := regAssoc(exe, exts); err != nil {
				errs = append(errs, err)
			}
		}
		joined := errors.Join(errs...)
		a.uiDo(func() {
			a.assocBusy.Set(false)
			if joined != nil {
				a.assocMsg.Set("")
				a.reportError("Register MyGoPad", joined)
				return
			}
			a.cfg.FileAssociations = exts
			a.cfg.FileAssocPrompted = true
			_ = saveSettings(a.configDir, a.cfg)
			if len(exts) > 0 {
				a.toast(fmt.Sprintf("Registered MyGoPad: Explorer context menu and %d default file type(s)", len(exts)))
			} else {
				a.toast("Registered MyGoPad in the Explorer context menu (no default file types selected)")
			}
			a.assocMsg.Set("Registered. Windows may still ask you to confirm the default app for some file types.")
			a.assocOpen.Set(false)
		})
	})
}

// unregisterIntegration removes the Explorer context menu and the file
// associations MyGoPad registered, off the main thread.
func (a *App) unregisterIntegration() {
	if !a.integrationSupported() {
		a.toast("Windows integration is only available on Windows")
		return
	}
	if a.assocBusy.Peek() {
		return
	}
	exts := slices.Clone(a.cfg.FileAssociations)
	unregAssoc, unregMenu := a.shellAssocUnregister, a.shellMenuUnregister
	a.assocBusy.Set(true)
	a.assocMsg.Set("Unregistering MyGoPad…")
	a.runAsync(func() {
		var errs []error
		if unregAssoc != nil {
			if err := unregAssoc(exts); err != nil {
				errs = append(errs, err)
			}
		}
		if unregMenu != nil {
			if err := unregMenu(); err != nil {
				errs = append(errs, err)
			}
		}
		joined := errors.Join(errs...)
		a.uiDo(func() {
			a.assocBusy.Set(false)
			if joined != nil {
				a.assocMsg.Set("")
				a.reportError("Unregister MyGoPad", joined)
				return
			}
			a.cfg.FileAssociations = nil
			a.cfg.FileAssocPrompted = true
			_ = saveSettings(a.configDir, a.cfg)
			for _, sig := range a.assocChecks {
				sig.Set(false)
			}
			a.assocMsg.Set("")
			a.toast("Removed MyGoPad from the Explorer context menu and default file associations")
		})
	})
}

// associationDialog renders the Windows Register/Unregister dialog: choose
// the extensions that should open with MyGoPad by default, along with the
// Explorer context menu registration.
func (a *App) associationDialog() {
	ui.Dialog(a.assocOpen, func(panel ui.Element) {
		panel.Label("Register MyGoPad")
		panel.Style(s.Width(760), s.Height(650), s.Padding(20), s.Gap(12), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icShield, 20).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Register MyGoPad").Style(s.FontSize(18), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Register").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.assocOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("Register MyGoPad in the Windows Explorer right-click menu and choose which file extensions should open with MyGoPad by default. Like Bandizip's first-run setup, every offered extension starts selected; untick any you do not want. You can change this later from Tool → Tools → Register / Unregister.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Button("Select All").OnClick(func() { a.setAllAssociationChecks(true) })
			ui.Button("Clear Selection").OnClick(func() { a.setAllAssociationChecks(false) })
			ui.Box().Style(s.Grow(1))
			ui.Text(func() string {
				n := 0
				for _, opt := range assocExtensionOptions {
					if sig := a.assocChecks[opt.Ext]; sig != nil && sig.Get() {
						n++
					}
				}
				return fmt.Sprintf("%d selected", n)
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(s.Palette.Background), s.Radius(6),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(6), s.Padding(10), s.Width(s.Fill)).Children(func() {
					const perRow = 4
					for i := 0; i < len(assocExtensionOptions); i += perRow {
						row := assocExtensionOptions[i:min(i+perRow, len(assocExtensionOptions))]
						ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill)).Children(func() {
							for _, opt := range row {
								opt := opt
								ui.Box().Style(s.Width(170), s.NoShrink(true)).Tooltip(opt.Label).Children(func() {
									ui.Checkbox(a.assocChecks[opt.Ext], "."+opt.Ext).Label("Associate ." + opt.Ext)
								})
							}
						})
					}
				})
			})
		})
		ui.Text("Windows 10/11 may still ask you to confirm MyGoPad as the default app for an extension; the Explorer context menu and Windows 11 menu entry are installed at the same time.").
			Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		ui.Text(a.assocMsg).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Button("Unregister").Disabled(func() bool { return a.assocBusy.Get() }).
				OnClick(a.unregisterIntegration)
			ui.Box().Style(s.Grow(1))
			ui.Button("Cancel").Disabled(func() bool { return a.assocBusy.Get() }).
				OnClick(func() { a.assocOpen.Set(false) })
			ui.PrimaryButton("Register").Disabled(func() bool { return a.assocBusy.Get() }).
				OnClick(a.registerIntegration)
		})
	})
}
