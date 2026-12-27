package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// appBindings returns the editor key bindings that yield keys to MyGoPad's
// window shortcuts. The editor's own defaults still apply to every other
// key.
func appBindings() []editor.Binding {
	c, sh, alt := ui.Cmd, ui.Shift, ui.Alt
	yield := func(mods ui.Modifiers, key ui.Key) editor.Binding {
		return editor.Binding{Mods: mods, Key: key, Command: editor.NoCommand}
	}
	return []editor.Binding{
		// File and window commands.
		yield(c, ui.KeyN), yield(c, ui.KeyT), yield(c, ui.KeyO), yield(c, ui.KeyS),
		yield(c|sh, ui.KeyS), yield(c|alt, ui.KeyS), yield(c, ui.KeyW), yield(c, ui.KeyF4),
		yield(c, ui.KeyQ), yield(c, ui.KeyP), yield(0, ui.KeyF5),
		// Ribbon and panels.
		yield(c|sh, ui.KeyP), yield(c|sh, ui.KeyF), yield(c|sh, ui.KeyD), yield(alt, ui.KeyO), yield(alt, ui.KeyW),
		// Navigation and editing commands BowPad gives different keys.
		yield(c, ui.KeyG), yield(c, ui.KeyM), yield(c, ui.KeyD), yield(c, ui.KeyU), yield(c|sh, ui.KeyU),
		yield(c, ui.KeyB), yield(c, ui.KeyPeriod), yield(c, ui.KeyComma),
		yield(alt, ui.KeyLeft), yield(alt, ui.KeyRight),
		yield(c|alt, ui.KeyD),
		yield(c, ui.KeyEqual), yield(c, ui.KeyMinus), yield(c, ui.Key0),
		yield(c, ui.Key1), yield(c, ui.Key2), yield(c, ui.Key3), yield(c, ui.Key4), yield(c, ui.Key5),
		yield(c, ui.Key6), yield(c, ui.Key7), yield(c, ui.Key8), yield(c, ui.Key9),
	}
}

// appShortcutSpec is one window-wide shortcut: an optional command ID (used
// by user overrides), the chord and what it runs. Specs with an empty ID
// are internal shortcuts users cannot override.
type appShortcutSpec struct {
	ID   string
	Mods ui.Modifiers
	Key  ui.Key
	Run  func()
}

// defaultAppShortcuts lists MyGoPad's built-in window shortcuts and the
// command each runs. User overrides in settings.KeyBindings replace the
// entries that carry an ID.
func (a *App) defaultAppShortcuts() []appShortcutSpec {
	c, sh, alt := ui.Cmd, ui.Shift, ui.Alt
	return []appShortcutSpec{
		// File.
		{"file.new", c, ui.KeyN, func() { a.newUntitled() }},
		{"file.new", c, ui.KeyT, func() { a.newUntitled() }},
		{"file.open", c, ui.KeyO, a.openFilesDialog},
		{"file.save", c, ui.KeyS, a.saveActive},
		{"file.saveAll", c | sh, ui.KeyS, a.saveAllInteractive},
		{"file.saveAs", c | alt, ui.KeyS, a.saveActiveAs},
		{"file.close", c, ui.KeyW, func() { a.requestCloseDocument(a.active.Peek()) }},
		{"file.close", c, ui.KeyF4, func() { a.requestCloseDocument(a.active.Peek()) }},
		{"file.exit", c, ui.KeyQ, a.quitApp},
		{"file.print", c, ui.KeyP, a.printActive},
		{"file.reload", 0, ui.KeyF5, a.reloadActive},
		{"view.fullScreen", 0, ui.KeyF11, a.toggleFullScreen},

		// Panels and palette.
		{"", c | sh, ui.KeyP, func() { a.palOpen.Set(true) }},
		{"view.fileTree", c | sh, ui.KeyF, a.toggleFileTree},
		{"view.fileTree", c | sh, ui.KeyD, a.toggleFileTree},
		{"edit.findInFiles", alt, ui.KeyO, a.openFindFiles},
		{"view.summary", alt, ui.KeyW, func() { a.summaryOpen.Set(true) }},

		// Editing. The editor handles these itself while focused; the
		// shortcuts keep them working when focus is on a ribbon control or tab.
		{"edit.undo", c, ui.KeyZ, a.undo},
		{"edit.redo", c, ui.KeyY, a.redo},
		{"edit.redo", c | sh, ui.KeyZ, a.redo},
		{"edit.cut", c, ui.KeyX, a.cut},
		{"edit.copy", c, ui.KeyC, a.copySel},
		{"edit.paste", c, ui.KeyV, a.paste},
		{"edit.selectAll", c, ui.KeyA, a.selectAll},
		{"edit.deleteLine", c, ui.KeyD, func() { a.runEditor(editor.DeleteLine) }},
		{"edit.gotoBrace", c, ui.KeyB, a.gotoBrace},
		{"edit.gotoLine", c, ui.KeyG, a.openGotoLine},
		{"edit.bookmarkToggle", c, ui.KeyM, a.toggleBookmark},
		{"edit.bookmarkNext", c, ui.KeyPeriod, a.bookmarkNext},
		{"edit.bookmarkPrev", c, ui.KeyComma, a.bookmarkPrev},
		{"edit.lower", c, ui.KeyU, a.lowerActive},
		{"edit.upper", c | sh, ui.KeyU, a.upperActive},

		// Finding.
		{"edit.find", c, ui.KeyF, func() { a.findReplace(false) }},
		{"edit.replace", c, ui.KeyH, func() { a.findReplace(true) }},
		{"edit.findNext", 0, ui.KeyF3, a.findNext},
		{"edit.findPrev", sh, ui.KeyF3, a.findPrevious},
		{"edit.findSelNext", c, ui.KeyF3, a.findSelectedNext},
		{"edit.findSelPrev", c | sh, ui.KeyF3, a.findSelectedPrevious},

		// Cursor history.
		{"edit.cursorPrev", alt, ui.KeyLeft, a.cursorPrevious},
		{"edit.cursorNext", alt, ui.KeyRight, a.cursorNext},

		// Zoom and theme.
		{"view.zoomIn", c, ui.KeyEqual, a.zoomIn},
		{"view.zoomOut", c, ui.KeyMinus, a.zoomOut},
		{"view.zoomReset", c, ui.Key0, a.zoomReset},
		{"view.toggleTheme", c | alt, ui.KeyD, a.toggleLightDarkTheme},

		// Tabs (internal: these cycle through documents rather than a command).
		{"", c, ui.KeyTab, func() { a.cycleTab(1) }},
		{"", c | sh, ui.KeyTab, func() { a.cycleTab(-1) }},
		{"", c, ui.KeyPageDown, func() { a.cycleTab(1) }},
		{"", c, ui.KeyPageUp, func() { a.cycleTab(-1) }},
		{"", c, ui.Key1, func() { a.selectDocumentIndex(0) }},
		{"", c, ui.Key2, func() { a.selectDocumentIndex(1) }},
		{"", c, ui.Key3, func() { a.selectDocumentIndex(2) }},
		{"", c, ui.Key4, func() { a.selectDocumentIndex(3) }},
		{"", c, ui.Key5, func() { a.selectDocumentIndex(4) }},
		{"", c, ui.Key6, func() { a.selectDocumentIndex(5) }},
		{"", c, ui.Key7, func() { a.selectDocumentIndex(6) }},
		{"", c, ui.Key8, func() { a.selectDocumentIndex(7) }},
		{"", c, ui.Key9, func() {
			if n := len(a.docs.Peek()); n > 0 {
				a.selectDocumentIndex(n - 1)
			}
		}},

		// Header / source uses BowPad's alt/ctrl chord.
		{"edit.headerSource", alt, ui.KeyI, a.headerSource},
	}
}

// parseBinding parses an accelerator stored in settings, returning the zero
// shortcut for an empty or invalid string.
func parseBinding(accel string) ui.KeyShortcut {
	k, err := ui.ParseKeyShortcut(accel)
	if err != nil {
		return ui.KeyShortcut{}
	}
	return k
}

// effectiveAppShortcuts returns the shortcuts that are active right now:
// built-in defaults not replaced by a user override, user overrides, and
// custom command shortcuts.
func (a *App) effectiveAppShortcuts() []appShortcutSpec {
	seen := map[ui.KeyShortcut]bool{}
	var out []appShortcutSpec
	add := func(sp appShortcutSpec) {
		if sp.Key == ui.KeyUnknown {
			return
		}
		k := ui.KeyShortcut{Mods: sp.Mods, Key: sp.Key}
		if seen[k] {
			return
		}
		seen[k] = true
		out = append(out, sp)
	}
	for _, sp := range a.defaultAppShortcuts() {
		if sp.ID != "" {
			if _, overridden := a.cfg.KeyBindings[sp.ID]; overridden {
				continue
			}
		}
		add(sp)
	}
	for id, accel := range a.cfg.KeyBindings {
		k := parseBinding(accel)
		if k.IsZero() {
			continue
		}
		cmdID := id
		add(appShortcutSpec{ID: cmdID, Mods: k.Mods, Key: k.Key, Run: func() { a.runCommand(cmdID) }})
	}
	for _, c := range a.cfg.CustomCommands {
		k := parseBinding(c.Shortcut)
		if k.IsZero() {
			continue
		}
		cmd := c
		add(appShortcutSpec{ID: "custom:" + cmd.Name, Mods: k.Mods, Key: k.Key, Run: func() { a.runCustomCommand(cmd) }})
	}
	return out
}

// builtinShortcut returns the first default shortcut of the command with id.
func (a *App) builtinShortcut(id string) ui.KeyShortcut {
	for _, sp := range a.defaultAppShortcuts() {
		if sp.ID == id {
			return ui.KeyShortcut{Mods: sp.Mods, Key: sp.Key}
		}
	}
	return ui.KeyShortcut{}
}

// commandShortcut returns the shortcut currently shown for the command id:
// its user override when one is set (the zero shortcut when cleared), and
// otherwise def.
func (a *App) commandShortcut(id string, def ui.KeyShortcut) ui.KeyShortcut {
	if accel, ok := a.cfg.KeyBindings[id]; ok {
		return parseBinding(accel)
	}
	return def
}

// bindingLabel names whoever currently owns shortcut k, skipping ownerID.
// It returns "" when no active shortcut uses k.
func (a *App) bindingLabel(k ui.KeyShortcut, ownerID string) string {
	for _, sp := range a.effectiveAppShortcuts() {
		if sp.Mods != k.Mods || sp.Key != k.Key {
			continue
		}
		if sp.ID == ownerID {
			continue
		}
		if sp.ID == "" {
			return "an internal shortcut"
		}
		for _, d := range a.commandDefs() {
			if d.ID == sp.ID {
				return d.Title
			}
		}
		return sp.ID
	}
	return ""
}

// validateShortcut reports an error when k is already used by another
// command. ownerID names the command being edited, whose own current
// binding is ignored.
func (a *App) validateShortcut(k ui.KeyShortcut, ownerID string) error {
	if k.IsZero() {
		return nil
	}
	if owner := a.bindingLabel(k, ownerID); owner != "" {
		return errShortcutTaken(owner)
	}
	return nil
}

type shortcutTakenError struct{ owner string }

func (e shortcutTakenError) Error() string { return "Shortcut is already used by " + e.owner }

func errShortcutTaken(owner string) error { return shortcutTakenError{owner: owner} }

// registerAppShortcuts registers the active shortcuts in the view's reactive
// scope, so a later change of keyVersion replaces them.
func (a *App) registerAppShortcuts() {
	for _, sp := range a.effectiveAppShortcuts() {
		sp := sp
		ui.Shortcut(sp.Mods, sp.Key, sp.Run)
	}
}

// editorBindings returns the editor key bindings that yield keys to window
// shortcuts, including the chords of user-defined shortcuts so they work
// while the editor has focus.
func (a *App) editorBindings() []editor.Binding {
	out := appBindings()
	seen := map[ui.KeyShortcut]bool{}
	for _, b := range out {
		seen[ui.KeyShortcut{Mods: b.Mods, Key: b.Key}] = true
	}
	for _, sp := range a.effectiveAppShortcuts() {
		k := ui.KeyShortcut{Mods: sp.Mods, Key: sp.Key}
		if sp.Key == ui.KeyUnknown || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, editor.Binding{Mods: sp.Mods, Key: sp.Key, Command: editor.NoCommand})
	}
	return out
}

// notifyBindingChange makes the view rebuild its window shortcuts after
// custom commands or key bindings change. Editor bindings are refreshed by
// applyAllOptions, which setSettings runs first.
func (a *App) notifyBindingChange() {
	if a.keyVersion == nil {
		return
	}
	a.keyVersion.Update(func(n int) int { return n + 1 })
}
