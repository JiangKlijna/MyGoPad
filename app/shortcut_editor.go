package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shortcutCandidates returns the built-in commands that have a default
// shortcut, which are the commands the Keyboard Shortcuts editor offers.
func (a *App) shortcutCandidates() []cmdDef {
	var out []cmdDef
	for _, d := range a.commandDefs() {
		if strings.HasPrefix(d.ID, "plugin:") || d.Shortcut.IsZero() {
			continue
		}
		out = append(out, d)
	}
	return out
}

// openShortcutEditor opens the Keyboard Shortcuts dialog.
func (a *App) openShortcutEditor() {
	a.shortcutMsg.Set("")
	cands := a.shortcutCandidates()
	id := a.shortcutPick.Peek()
	found := false
	for _, c := range cands {
		if c.ID == id {
			found = true
			break
		}
	}
	if !found && len(cands) > 0 {
		id = cands[0].ID
		a.shortcutPick.Set(id)
	}
	a.loadShortcutValue(id)
	a.shortcutOpen.Set(true)
}

// loadShortcutValue shows the current shortcut of command id in the
// Keyboard Shortcuts editor.
func (a *App) loadShortcutValue(id string) {
	for _, d := range a.shortcutCandidates() {
		if d.ID == id {
			a.shortcutValue.Set(a.commandShortcut(d.ID, d.Shortcut))
			return
		}
	}
	a.shortcutValue.Set(ui.KeyShortcut{})
}

// saveShortcutOverride stores the recorded shortcut for the selected command
// as a user override. Setting it to the command's default removes the
// override.
func (a *App) saveShortcutOverride() bool {
	id := a.shortcutPick.Peek()
	var def cmdDef
	found := false
	for _, d := range a.shortcutCandidates() {
		if d.ID == id {
			def, found = d, true
			break
		}
	}
	if !found {
		a.shortcutMsg.Set("Choose a command")
		return false
	}
	k := a.shortcutValue.Peek()
	if k.IsZero() {
		a.shortcutMsg.Set("Record a shortcut first, or use Reset to Default")
		return false
	}
	if err := a.validateShortcut(k, id); err != nil {
		a.shortcutMsg.Set(err.Error())
		return false
	}
	next := a.cfg
	next.KeyBindings = map[string]string{}
	for key, v := range a.cfg.KeyBindings {
		next.KeyBindings[key] = v
	}
	if k == a.builtinShortcut(id) {
		delete(next.KeyBindings, id)
		a.shortcutMsg.Set(def.Title + " uses its default shortcut " + k.String())
	} else {
		next.KeyBindings[id] = k.Accelerator()
		a.shortcutMsg.Set("Shortcut for " + def.Title + " set to " + k.String())
	}
	a.setSettings(next)
	return true
}

// resetShortcutOverride drops the user override of the selected command.
func (a *App) resetShortcutOverride() bool {
	id := a.shortcutPick.Peek()
	def, ok := func() (cmdDef, bool) {
		for _, d := range a.shortcutCandidates() {
			if d.ID == id {
				return d, true
			}
		}
		return cmdDef{}, false
	}()
	if !ok {
		a.shortcutMsg.Set("Choose a command")
		return false
	}
	next := a.cfg
	next.KeyBindings = map[string]string{}
	for key, v := range a.cfg.KeyBindings {
		next.KeyBindings[key] = v
	}
	delete(next.KeyBindings, id)
	a.setSettings(next)
	a.shortcutValue.Set(def.Shortcut)
	a.shortcutMsg.Set(def.Title + " reset to " + def.Shortcut.String())
	return true
}

// shortcutEditorDialog renders the Keyboard Shortcuts dialog for overriding
// built-in command shortcuts.
func (a *App) shortcutEditorDialog() {
	ui.Dialog(a.shortcutOpen, func(panel ui.Element) {
		panel.Label("Keyboard Shortcuts")
		panel.Style(s.Width(640), s.Height(420), s.Padding(18), s.Gap(12), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icKeyboard, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Keyboard Shortcuts").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Keyboard Shortcuts").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.shortcutOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("Choose a command and record a new shortcut. Shortcuts of plugins are edited in the Plugins manager.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		cands := a.shortcutCandidates()
		ids := make([]string, 0, len(cands))
		titles := map[string]string{}
		for _, d := range cands {
			ids = append(ids, d.ID)
			titles[d.ID] = d.Title
		}
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("Command").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.SelectNamed(a.shortcutPick, ids, func(id string) string {
				d := cmdDef{ID: id}
				for _, c := range a.shortcutCandidates() {
					if c.ID == id {
						d = c
						break
					}
				}
				k := a.commandShortcut(id, d.Shortcut)
				label := titles[id]
				if k.IsZero() {
					return label + "  (none)"
				}
				if _, overridden := a.cfg.KeyBindings[id]; overridden {
					return label + "  (" + k.String() + ", customized)"
				}
				return label + "  (" + k.String() + ")"
			}).Label("Command").Style(s.Width(s.Fill))
		})
		ui.Watch(func() string { return a.shortcutPick.Get() }, func(id, _ string) {
			a.loadShortcutValue(id)
		})
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("Shortcut").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.ShortcutRecorder(a.shortcutValue).Label("Shortcut").Placeholder("None").Validate(func(k ui.KeyShortcut) error {
				return a.validateShortcut(k, a.shortcutPick.Peek())
			})
		})
		ui.Text(a.shortcutMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Button("Reset to Default").OnClick(func() { a.resetShortcutOverride() })
			ui.Box().Style(s.Grow(1))
			ui.Button("Cancel").OnClick(func() { a.shortcutOpen.Set(false) })
			ui.PrimaryButton("Save Shortcut").OnClick(func() { a.saveShortcutOverride() })
		})
	})
}
