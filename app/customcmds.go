package app

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CustomCommand is a user-defined command line that runs with the active
// document's context. Command may use {file}, {dir}, {name}, {line} and
// {sel} placeholders. Shortcut is an optional accelerator such as
// "Super+Shift+E".
type CustomCommand struct {
	Name     string `json:"name"`
	Command  string `json:"command"`
	Shortcut string `json:"shortcut,omitempty"`
}

// expandCustomCommand replaces the placeholders in a custom command line.
func expandCustomCommand(tpl string, d *Document) string {
	file, dir, name, line, sel := "", "", "", "", ""
	if d != nil {
		if d.Path != "" {
			file = d.Path
			dir = filepath.Dir(d.Path)
		}
		name = d.displayName()
		line = strconv.Itoa(d.St.CursorPos().Line + 1)
		sel = d.St.SelectedText()
	}
	return strings.NewReplacer(
		"{file}", file,
		"{dir}", dir,
		"{name}", name,
		"{line}", line,
		"{sel}", sel,
	).Replace(tpl)
}

// runCustomCommand expands c's command line with the active document and
// runs it in the active file's folder through the platform shell.
func (a *App) runCustomCommand(c CustomCommand) {
	d := a.active.Peek()
	cmdLine := strings.TrimSpace(expandCustomCommand(c.Command, d))
	if cmdLine == "" {
		a.toast("Custom command \"" + c.Name + "\" has no command line")
		return
	}
	dir := ""
	if d != nil && d.Path != "" {
		dir = filepath.Dir(d.Path)
	}
	name := c.Name
	a.runAsync(func() {
		if err := a.runShell(cmdLine, dir); err != nil {
			a.uiDo(func() { a.reportError("Custom command "+name, err) })
			return
		}
		a.uiDo(func() { a.toast("Ran custom command " + name) })
	})
}

// openCustomCommands opens the Custom Commands dialog with empty fields.
func (a *App) openCustomCommands() {
	a.customName.Set("")
	a.customCommand.Set("")
	a.customShortcut.Set(ui.KeyShortcut{})
	a.customMsg.Set("")
	a.refreshCustomList()
	a.customOpen.Set(true)
}

// refreshCustomList updates the signal the Custom Commands dialog lists.
func (a *App) refreshCustomList() {
	a.customList.Set(slices.Clone(a.cfg.CustomCommands))
}

// editCustomCommand loads c into the Custom Commands dialog fields.
func (a *App) editCustomCommand(c CustomCommand) {
	a.customName.Set(c.Name)
	a.customCommand.Set(c.Command)
	a.customShortcut.Set(parseBinding(c.Shortcut))
	a.customMsg.Set("Editing " + c.Name)
}

// saveCustomCommand adds or updates the custom command in the dialog
// fields, persists it in settings and refreshes the shortcut registrations.
func (a *App) saveCustomCommand() bool {
	name := strings.TrimSpace(a.customName.Peek())
	command := strings.TrimSpace(a.customCommand.Peek())
	if name == "" {
		a.customMsg.Set("Enter a command name")
		return false
	}
	if command == "" {
		a.customMsg.Set("Enter the command line to run")
		return false
	}
	k := a.customShortcut.Peek()
	ownerID := "custom:" + name
	if !k.IsZero() {
		if err := a.validateShortcut(k, ownerID); err != nil {
			a.customMsg.Set(err.Error())
			return false
		}
	}
	accel := ""
	if !k.IsZero() {
		accel = k.Accelerator()
	}
	list := slices.Clone(a.cfg.CustomCommands)
	updated := false
	for i := range list {
		if strings.EqualFold(list[i].Name, name) {
			list[i] = CustomCommand{Name: name, Command: command, Shortcut: accel}
			updated = true
			break
		}
	}
	if !updated {
		list = append(list, CustomCommand{Name: name, Command: command, Shortcut: accel})
	}
	next := a.cfg
	next.CustomCommands = list
	a.setSettings(next)
	a.refreshCustomList()
	if updated {
		a.customMsg.Set("Updated custom command " + name)
	} else {
		a.customMsg.Set("Added custom command " + name)
	}
	return true
}

// deleteCustomCommand removes the command with the given name.
func (a *App) deleteCustomCommand(name string) bool {
	name = strings.TrimSpace(name)
	list := slices.Clone(a.cfg.CustomCommands)
	for i := range list {
		if strings.EqualFold(list[i].Name, name) {
			list = slices.Delete(list, i, i+1)
			next := a.cfg
			next.CustomCommands = list
			a.setSettings(next)
			a.refreshCustomList()
			a.customMsg.Set("Deleted custom command " + name)
			return true
		}
	}
	a.customMsg.Set("No custom command named " + name)
	return false
}

// deleteCustomCommandFromDialog removes the command named in the dialog
// fields and clears them when it succeeded.
func (a *App) deleteCustomCommandFromDialog() {
	if a.deleteCustomCommand(a.customName.Peek()) {
		a.customName.Set("")
		a.customCommand.Set("")
		a.customShortcut.Set(ui.KeyShortcut{})
	}
}

// customCommandsDialog renders the Custom Commands manager.
func (a *App) customCommandsDialog() {
	ui.Dialog(a.customOpen, func(panel ui.Element) {
		panel.Label("Custom Commands")
		panel.Style(s.Width(700), s.Height(660), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icCustomCmd, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Custom Commands").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Custom Commands").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.customOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("Custom commands run through the system shell in the active file's folder. Placeholders: {file}, {dir}, {name}, {line}, {sel}.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))

		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("YOUR COMMANDS").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
			ui.Box().Style(s.Height(140), s.Width(s.Fill), s.Background(s.Palette.Background), s.Radius(6),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
				ui.Show(func() bool { return len(a.customList.Get()) == 0 }, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text("No custom commands yet").Style(s.TextColor(s.Palette.TextMuted))
					})
				})
				ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Gap(1), s.Padding(3), s.Width(s.Fill)).Children(func() {
						ui.For(a.customList, func(c CustomCommand) string { return c.Name }, func(c CustomCommand) {
							label := c.Name
							if c.Shortcut != "" {
								label += "  ·  " + parseBinding(c.Shortcut).String()
							}
							ui.Row().Label(label).Role(ui.RoleButton).Focusable().
								Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(4, 8), s.Width(s.Fill),
									s.Radius(4), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
								OnClick(func() { a.editCustomCommand(c) }).Children(func() {
								ui.Text(c.Name).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
								ui.Text(c.Command).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1))
								if c.Shortcut != "" {
									ui.Text(parseBinding(c.Shortcut).String()).Style(s.FontSize(11), s.TextColor(s.Palette.Accent), s.NoShrink(true))
								}
							})
						})
					})
				})
			})
		})

		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("Name").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.customName).Placeholder("e.g. Format JSON").Label("Command name").Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("Command line").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.customCommand).Placeholder(`e.g. tool --check "{file}"`).Label("Command line").Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("Shortcut (optional)").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.ShortcutRecorder(a.customShortcut).Label("Shortcut").Placeholder("None").
				Validate(func(k ui.KeyShortcut) error {
					if k.IsZero() {
						return nil
					}
					return a.validateShortcut(k, "custom:"+strings.TrimSpace(a.customName.Peek()))
				})
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.PrimaryButton("Save Command").OnClick(func() { a.saveCustomCommand() })
			ui.Button("Run").OnClick(func() {
				if c, ok := a.lookupCustomCommand(a.customName.Peek()); ok {
					a.runCustomCommand(c)
					return
				}
				a.customMsg.Set("Save the command before running it")
			})
			ui.Button("Delete").OnClick(a.deleteCustomCommandFromDialog)
			ui.Button("New").OnClick(func() {
				a.customName.Set("")
				a.customCommand.Set("")
				a.customShortcut.Set(ui.KeyShortcut{})
				a.customMsg.Set("")
			})
			ui.Box().Style(s.Grow(1))
			ui.Text(a.customMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	})
}

// lookupCustomCommand finds a saved custom command by name.
func (a *App) lookupCustomCommand(name string) (CustomCommand, bool) {
	name = strings.TrimSpace(name)
	for _, c := range a.cfg.CustomCommands {
		if strings.EqualFold(c.Name, name) {
			return c, true
		}
	}
	return CustomCommand{}, false
}

// shortcutCandidates returns the built-in commands that have a default
// shortcut, which are the commands the Keyboard Shortcuts editor offers.
func (a *App) shortcutCandidates() []cmdDef {
	var out []cmdDef
	for _, d := range a.commandDefs() {
		if strings.HasPrefix(d.ID, "custom:") || d.Shortcut.IsZero() {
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
		ui.Text("Choose a command and record a new shortcut. Shortcuts of custom commands are edited in Custom Commands.").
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
