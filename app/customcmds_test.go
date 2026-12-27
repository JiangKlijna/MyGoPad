package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

func TestCustomCommandExpansionValidationAndRun(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("hello world\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	d.St.Select(0, 5)
	if got, want := expandCustomCommand("{name}|{line}|{sel}|{dir}|{file}", d),
		"note.txt|1|hello|"+dir+"|"+path; got != want {
		t.Errorf("expandCustomCommand = %q, want %q", got, want)
	}

	// Save a custom command with a shortcut.
	a.openCustomCommands()
	if !a.customOpen.Peek() {
		t.Fatal("Custom Commands dialog did not open")
	}
	chord := ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyE}
	a.customName.Set("Echo")
	a.customCommand.Set("echo {name} {line} {sel}")
	a.customShortcut.Set(chord)
	if !a.saveCustomCommand() {
		t.Fatalf("saveCustomCommand: %s", a.customMsg.Peek())
	}
	if len(a.cfg.CustomCommands) != 1 || a.cfg.CustomCommands[0].Name != "Echo" ||
		a.cfg.CustomCommands[0].Shortcut != chord.Accelerator() {
		t.Fatalf("saved commands = %+v", a.cfg.CustomCommands)
	}
	if got := a.customList.Peek(); len(got) != 1 || got[0].Name != "Echo" {
		t.Errorf("custom list signal = %+v", got)
	}
	data, err := os.ReadFile(filepath.Join(a.configDir, "settings.json"))
	if err != nil || !strings.Contains(string(data), "Echo") {
		t.Fatalf("settings.json missing custom command: %q, err=%v", data, err)
	}
	a2 := newApp(a.configDir)
	if len(a2.cfg.CustomCommands) != 1 || a2.cfg.CustomCommands[0].Command != "echo {name} {line} {sel}" {
		t.Errorf("custom command not reloaded: %+v", a2.cfg.CustomCommands)
	}

	// The palette lists it and shows its shortcut.
	item, ok := findCommandItem(a.commandItems(), "custom:Echo")
	if !ok {
		t.Fatalf("custom command missing from command palette")
	}
	if item.Title != "Echo" || item.Shortcut != chord || item.Disabled {
		t.Errorf("palette item = %+v", item)
	}

	// Running it expands placeholders and runs in the file's folder.
	a.customOpen.Set(false) // close the dialog so window shortcuts are active
	var ranCmd, ranDir string
	a.runShell = func(command, dir string) error {
		ranCmd, ranDir = command, dir
		return nil
	}
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyE)
	if ranCmd != "echo note.txt 1 hello" || ranDir != dir {
		t.Fatalf("shortcut ran command %q in %q, want expanded echo in %q", ranCmd, ranDir, dir)
	}
	ranCmd, ranDir = "", ""
	if !a.runCommand("custom:Echo") {
		t.Fatalf("custom command not found or disabled")
	}
	if ranCmd != "echo note.txt 1 hello" || ranDir != dir {
		t.Errorf("runCommand ran %q in %q", ranCmd, ranDir)
	}

	// A conflicting shortcut is rejected and names the command that owns it.
	a.customName.Set("Other")
	a.customCommand.Set("echo other")
	a.customShortcut.Set(chord)
	if a.saveCustomCommand() {
		t.Fatalf("conflicting shortcut accepted")
	}
	if !strings.Contains(a.customMsg.Peek(), "Echo") {
		t.Errorf("conflict message = %q, want it to name Echo", a.customMsg.Peek())
	}
	if len(a.cfg.CustomCommands) != 1 {
		t.Errorf("rejected command was saved: %+v", a.cfg.CustomCommands)
	}
	// Empty name and command are rejected.
	a.customName.Set("")
	a.customShortcut.Set(ui.KeyShortcut{})
	if a.saveCustomCommand() || !strings.Contains(a.customMsg.Peek(), "name") {
		t.Errorf("empty name accepted or message missing: %q", a.customMsg.Peek())
	}

	// Updating the same name replaces the command; clearing the shortcut
	// removes it from the active shortcuts.
	a.customName.Set("Echo")
	a.customCommand.Set("echo updated")
	a.customShortcut.Set(ui.KeyShortcut{})
	if !a.saveCustomCommand() {
		t.Fatalf("update Echo: %s", a.customMsg.Peek())
	}
	if len(a.cfg.CustomCommands) != 1 || a.cfg.CustomCommands[0].Command != "echo updated" || a.cfg.CustomCommands[0].Shortcut != "" {
		t.Fatalf("updated commands = %+v", a.cfg.CustomCommands)
	}
	for _, sp := range a.effectiveAppShortcuts() {
		if sp.ID == "custom:Echo" {
			t.Errorf("cleared custom shortcut still active: %+v", sp)
		}
	}
	ranCmd = ""
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyE)
	if ranCmd != "" {
		t.Errorf("cleared shortcut still ran %q", ranCmd)
	}

	// An untitled document expands file/dir to empty strings.
	untitled := a.newUntitled()
	if got := expandCustomCommand("[{file}][{dir}][{name}][{sel}]", untitled); got != "[][][Untitled 2][]" {
		t.Errorf("untitled expansion = %q", got)
	}

	// Deleting from the dialog removes the command and clears the fields.
	a.customName.Set("Echo")
	a.deleteCustomCommandFromDialog()
	if len(a.cfg.CustomCommands) != 0 {
		t.Errorf("command not deleted: %+v", a.cfg.CustomCommands)
	}
	if a.customName.Peek() != "" || a.customCommand.Peek() != "" {
		t.Errorf("dialog fields not cleared after delete")
	}
	if a.runCommand("custom:Echo") {
		t.Errorf("deleted custom command still runs")
	}
}

func findCommandItem(items []command.Item, id string) (command.Item, bool) {
	for _, it := range items {
		if it.ID == id {
			return it, true
		}
	}
	return command.Item{}, false
}

func TestCustomCommandsDialogUI(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("View"); err != nil {
		t.Fatalf("click View tab: %v", err)
	}
	if err := tt.Click("Custom Cmds"); err != nil {
		t.Fatalf("open Custom Commands: %v", err)
	}
	if !a.customOpen.Peek() || !tt.HasText("Save Command") || !tt.HasText("YOUR COMMANDS") {
		t.Fatalf("Custom Commands dialog did not open: %q", tt.Texts())
	}
	if err := tt.Click("Command name"); err != nil {
		t.Fatalf("focus Command name: %v", err)
	}
	tt.Type("Say Hi")
	if err := tt.Click("Command line"); err != nil {
		t.Fatalf("focus Command line: %v", err)
	}
	tt.Type("echo hi")
	if err := tt.Click("Save Command"); err != nil {
		t.Fatalf("Save Command: %v", err)
	}
	if len(a.cfg.CustomCommands) != 1 || a.cfg.CustomCommands[0].Name != "Say Hi" || a.cfg.CustomCommands[0].Command != "echo hi" {
		t.Fatalf("command saved from dialog = %+v (message %q)", a.cfg.CustomCommands, a.customMsg.Peek())
	}
	if !tt.HasText("Added custom command Say Hi") {
		t.Errorf("dialog did not confirm the save: %q", tt.Texts())
	}
	ran := ""
	a.runShell = func(command, dir string) error {
		ran = command
		return nil
	}
	if err := tt.Click("Run"); err != nil {
		t.Fatalf("Run custom command: %v", err)
	}
	if ran != "echo hi" {
		t.Errorf("Run button executed %q, want echo hi", ran)
	}
}

func TestShortcutOverridesAndKeyboardShortcutsDialog(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("one\ntwo\n")
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("View"); err != nil {
		t.Fatalf("click View tab: %v", err)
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
