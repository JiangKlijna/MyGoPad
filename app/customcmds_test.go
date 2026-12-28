package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

func findCommandItem(items []command.Item, id string) (command.Item, bool) {
	for _, it := range items {
		if it.ID == id {
			return it, true
		}
	}
	return command.Item{}, false
}

func TestShortcutOverridesAndKeyboardShortcutsDialog(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("one\ntwo\n")
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Tool"); err != nil {
		t.Fatalf("click Tool tab: %v", err)
	}
	if err := tt.Click("Shortcuts"); err != nil {
		t.Fatalf("open Keyboard Shortcuts: %v", err)
	}
	if !a.shortcutOpen.Peek() || !tt.HasText("Save Shortcut") || !tt.HasText("Reset to Default") {
		t.Fatalf("Keyboard Shortcuts dialog did not open: %q", tt.Texts())
	}

	// Selecting a command loads its current shortcut into the recorder.
	a.shortcutPick.Set("edit.deleteLine")
	tt.Frame()
	if got := a.shortcutValue.Peek(); got != (ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyD}) {
		t.Fatalf("recorded shortcut for Delete Line = %v, want Ctrl+D", got)
	}

	// A conflicting chord is refused (Ctrl+N belongs to New File).
	a.shortcutValue.Set(ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyN})
	if a.saveShortcutOverride() {
		t.Fatalf("conflicting shortcut accepted")
	}
	if !strings.Contains(a.shortcutMsg.Peek(), "New File") {
		t.Errorf("conflict message = %q, want it to name New File", a.shortcutMsg.Peek())
	}
	if _, ok := a.cfg.KeyBindings["edit.deleteLine"]; ok {
		t.Errorf("conflicting override was saved")
	}

	// Record Ctrl+Shift+E for Delete Line and save it.
	chord := ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyE}
	a.shortcutValue.Set(chord)
	tt.Frame()
	if err := tt.Click("Save Shortcut"); err != nil {
		t.Fatalf("Save Shortcut: %v", err)
	}
	if got := a.cfg.KeyBindings["edit.deleteLine"]; got != chord.Accelerator() {
		t.Fatalf("override = %q, want %q", got, chord.Accelerator())
	}
	loaded := loadSettings(a.configDir)
	if loaded.KeyBindings["edit.deleteLine"] != chord.Accelerator() {
		t.Errorf("override not persisted: %+v", loaded.KeyBindings)
	}
	if item, ok := findCommandItem(a.commandItems(), "edit.deleteLine"); !ok || item.Shortcut != chord {
		t.Errorf("palette does not show the overridden shortcut: %+v", item)
	}
	if label := a.bindingLabel(chord, "edit.lower"); label != "Delete Line" {
		t.Errorf("bindingLabel = %q, want Delete Line", label)
	}

	// Close the dialog: the new chord deletes the line, the old one no longer does.
	a.shortcutOpen.Set(false)
	tt.Frame()
	d.St.Select(0, 0)
	tt.Key(ui.Cmd, ui.KeyD)
	if got := d.Buf.String(); got != "one\ntwo\n" {
		t.Errorf("old Ctrl+D shortcut still deletes: %q", got)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyE)
	if got := d.Buf.String(); got != "two\n" {
		t.Errorf("new shortcut did not delete the line: %q", got)
	}

	// Resetting the command restores Ctrl+D.
	a.openShortcutEditor()
	tt.Frame()
	a.shortcutPick.Set("edit.deleteLine")
	tt.Frame()
	if got := a.shortcutValue.Peek(); got != chord {
		t.Errorf("recorder shows %v, want the current override Ctrl+Shift+E", got)
	}
	if !a.resetShortcutOverride() {
		t.Fatalf("resetShortcutOverride: %s", a.shortcutMsg.Peek())
	}
	if _, ok := loadSettings(a.configDir).KeyBindings["edit.deleteLine"]; ok {
		t.Errorf("reset did not remove the override")
	}
	if a.shortcutValue.Peek() != (ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyD}) {
		t.Errorf("after reset recorder = %v, want default Ctrl+D", a.shortcutValue.Peek())
	}
	a.shortcutOpen.Set(false)
	tt.Frame()
	d.Buf.Reset("alpha\nbeta\n")
	d.St.Select(0, 0)
	tt.Key(ui.Cmd, ui.KeyD)
	if got := d.Buf.String(); got != "beta\n" {
		t.Errorf("default Ctrl+D not restored: %q", got)
	}
}
