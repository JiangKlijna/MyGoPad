package app

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestEditAtEndOfSelectedLines(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("one\ntwo\nthree\n")

	// Selection from "ne" on line 0 into line 1 creates a caret at the end of
	// each covered line.
	d.St.SetSelections(editor.Selection{Anchor: 1, Head: 5})
	if !a.runCommand("edit.endOfSelectedLines") {
		t.Fatalf("edit.endOfSelectedLines missing or disabled")
	}
	sels := d.St.Selections()
	if len(sels) != 2 {
		t.Fatalf("selections = %d, want 2 carets: %+v", len(sels), sels)
	}
	var pos []int
	for _, s := range sels {
		if s.Anchor != s.Head {
			t.Errorf("selection %+v is not a caret", s)
		}
		pos = append(pos, s.Head)
	}
	sort.Ints(pos)
	if want := []int{3, 7}; pos[0] != want[0] || pos[1] != want[1] {
		t.Errorf("caret positions = %v, want %v", pos, want)
	}

	// A selection ending exactly at the start of the next line covers that
	// line too, matching BowPad's LineFromPosition(selEnd).
	d.St.SetSelections(editor.Selection{Anchor: 0, Head: 4})
	a.editAtEndOfSelectedLines()
	sels = d.St.Selections()
	pos = pos[:0]
	for _, s := range sels {
		pos = append(pos, s.Head)
	}
	sort.Ints(pos)
	if len(pos) != 2 || pos[0] != 3 || pos[1] != 7 {
		t.Errorf("carets for selection ending at line start = %v, want [3 7]", pos)
	}

	// With no selected text, the existing caret is left alone.
	d.St.SetSelections(editor.Selection{Anchor: 2, Head: 2})
	a.editAtEndOfSelectedLines()
	sels = d.St.Selections()
	if len(sels) != 1 || sels[0].Anchor != 2 || sels[0].Head != 2 {
		t.Errorf("caret-only selection changed to %+v", sels)
	}
}

func TestCompactTabPath(t *testing.T) {
	short := `C:\src\app.go`
	if got := compactTabPath(short, 34); got != short {
		t.Errorf("compactTabPath(short) = %q, want unchanged", got)
	}
	long := `C:\Users\someone\Documents\projects\mygopad\internal\folder`
	got := compactTabPath(long, 20)
	if !strings.Contains(got, "…") || !strings.HasSuffix(got, "folder") {
		t.Errorf("compactTabPath(long) = %q, want middle ellipsis and end kept", got)
	}
	if n := len([]rune(got)); n > 20 {
		t.Errorf("compactTabPath(long) length = %d, want <= 20", n)
	}
	if got := compactTabPath("", 20); got != "" {
		t.Errorf("compactTabPath(empty) = %q", got)
	}
}

func TestTabListEntriesAndDialog(t *testing.T) {
	a := newTestApp(t)
	dir1, dir2 := filepath.Join(t.TempDir(), "alpha"), filepath.Join(t.TempDir(), "beta")
	for _, d := range []string{dir1, dir2} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	paths := map[string]string{}
	for key, rel := range map[string]string{
		"util1": filepath.Join(dir1, "util.go"),
		"alpha": filepath.Join(dir1, "alpha.txt"),
		"beta":  filepath.Join(dir2, "beta.md"),
		"util2": filepath.Join(dir2, "util.go"),
	} {
		p := rel
		if err := os.WriteFile(p, []byte(key+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		paths[key] = p
	}
	for _, key := range []string{"util1", "alpha", "beta", "util2"} {
		if _, err := a.openPath(paths[key]); err != nil {
			t.Fatal(err)
		}
	}
	active := a.active.Peek()
	if active == nil || active.displayName() != "util.go" || !pathsEqual(active.Path, paths["util2"]) {
		t.Fatalf("active document = %+v, want util.go in beta", active)
	}
	items := tabListEntries(a.docs.Peek(), active)
	var titles []string
	for _, it := range items {
		titles = append(titles, it.Title)
	}
	wantTitles := []string{"alpha.txt", "beta.md", "util.go", "util.go"}
	if strings.Join(titles, ",") != strings.Join(wantTitles, ",") {
		t.Fatalf("sorted titles = %v, want %v", titles, wantTitles)
	}
	// Unique titles have no detail; the duplicate util.go rows show their
	// parent folders and only the active tab is marked active.
	if items[0].Detail != "" || items[1].Detail != "" {
		t.Errorf("unique tab rows have details: %+v", items[:2])
	}
	if !strings.Contains(items[2].Detail, filepath.Base(dir1)) || !strings.Contains(items[3].Detail, filepath.Base(dir2)) {
		t.Errorf("duplicate util.go details = %q, %q", items[2].Detail, items[3].Detail)
	}
	if items[0].Active || items[1].Active || items[2].Active || !items[3].Active {
		t.Errorf("active flags = %v,%v,%v,%v, want only last", items[0].Active, items[1].Active, items[2].Active, items[3].Active)
	}
	if items[3].ID != active.ID {
		t.Errorf("active row ID = %d, want %d", items[3].ID, active.ID)
	}

	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()
	if !a.runCommand("view.tabList") {
		t.Fatalf("view.tabList missing or disabled")
	}
	tt.Frame()
	if !a.tabListOpen.Peek() {
		t.Fatalf("Tab List dialog did not open")
	}
	if !tt.HasText("All open tabs, sorted by title. Click a tab to switch to it.") || !tt.HasText("active") {
		t.Errorf("Tab List dialog texts missing: %q", tt.Texts())
	}
	// Choosing a row closes the dialog and activates that tab.
	alphaID := items[0].ID
	a.chooseTabListItem(alphaID)
	tt.Frame()
	if a.tabListOpen.Peek() {
		t.Errorf("Tab List dialog stayed open after choosing a tab")
	}
	if cur := a.active.Peek(); cur == nil || cur.displayName() != "alpha.txt" || !pathsEqual(cur.Path, paths["alpha"]) {
		t.Errorf("chooseTabListItem did not activate alpha.txt: %+v", cur)
	}
	// An unknown ID only closes the dialog.
	a.openTabList()
	a.chooseTabListItem(-99)
	if a.tabListOpen.Peek() {
		t.Errorf("unknown tab ID left the dialog open")
	}
}

func TestDeleteActiveFileCommand(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "doomed.txt")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	d.Buf.Transact(func() {
		d.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "changed in memory "})
	})
	if !d.isDirty() {
		t.Fatalf("test document should be dirty")
	}
	// Even with Auto Save enabled, Delete File must close without saving: the
	// file is going to be deleted, not overwritten with unsaved edits.
	a.cfg.AutoSave = true
	var asked mygo.MessageOptions
	a.pickMessage = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		asked = o
		return mygo.MessageResult{Button: 1}, nil
	}
	var trashed []string
	a.trashFile = func(p string) error {
		trashed = append(trashed, p)
		return nil
	}
	if !a.runCommand("file.delete") {
		t.Fatalf("file.delete missing or disabled for a saved file")
	}
	if len(trashed) != 1 || trashed[0] != path {
		t.Fatalf("trashed = %v, want [%s]", trashed, path)
	}
	if asked.Title != "Delete file" || !strings.Contains(asked.Message, "doomed.txt") ||
		len(asked.Buttons) != 2 || asked.Buttons[0] != "Cancel" || asked.Buttons[1] != "Delete" || asked.DefaultButton != 0 {
		t.Errorf("confirmation dialog = %+v", asked)
	}
	if len(a.docs.Peek()) != 0 || a.active.Peek() != nil {
		t.Errorf("tab was not closed after Delete File")
	}
	if disk, _ := os.ReadFile(path); string(disk) != "original" {
		t.Errorf("Delete File saved unsaved changes before deleting: %q", disk)
	}

	// Cancel (the default button) leaves the tab and file untouched.
	d, err = a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	a.pickMessage = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 0}, nil
	}
	a.trashFile = func(string) error {
		t.Fatalf("trash called after Cancel")
		return nil
	}
	if !a.runCommand("file.delete") {
		t.Fatalf("file.delete disabled after reopening file")
	}
	if a.active.Peek() != d || len(a.docs.Peek()) != 1 {
		t.Errorf("Cancel closed the tab")
	}

	// A trash failure is reported and the tab is already closed.
	a.pickMessage = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 1}, nil
	}
	a.trashFile = func(string) error { return errors.New("trash locked") }
	a.runCommand("file.delete")
	if !strings.Contains(a.lastError, "trash locked") {
		t.Errorf("lastError = %q, want trash locked", a.lastError)
	}
	if len(a.docs.Peek()) != 0 {
		t.Errorf("tab open after failed delete")
	}

	// Untitled documents have no file to delete.
	u := a.newUntitled()
	if a.runCommand("file.delete") {
		t.Errorf("file.delete enabled for untitled document")
	}
	if a.active.Peek() != u {
		t.Errorf("untitled document disappeared")
	}
}

func TestFileTogglesAndPropertiesCommand(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	if d.St.NoAutoClose {
		t.Fatalf("AutoBraces should default to on")
	}
	if !a.runCommand("view.autoBraces") {
		t.Fatalf("view.autoBraces missing")
	}
	if a.cfg.AutoBraces || !d.St.NoAutoClose {
		t.Errorf("after Auto Braces off: cfg=%v NoAutoClose=%v", a.cfg.AutoBraces, d.St.NoAutoClose)
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Auto braces: Off") {
		t.Errorf("toast = %q", got)
	}
	if loaded := loadSettings(a.configDir); loaded.AutoBraces {
		t.Errorf("AutoBraces=false was not saved")
	}
	a.toggleAutoBraces()
	if !a.cfg.AutoBraces || d.St.NoAutoClose {
		t.Errorf("after Auto Braces on: cfg=%v NoAutoClose=%v", a.cfg.AutoBraces, d.St.NoAutoClose)
	}

	if !a.runCommand("view.autoComplete") {
		t.Fatalf("view.autoComplete missing")
	}
	if a.cfg.AutoComplete {
		t.Errorf("AutoComplete did not toggle off")
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Autocomplete: Off") {
		t.Errorf("toast = %q", got)
	}
	a.toggleAutoComplete()
	if !a.cfg.AutoComplete {
		t.Errorf("AutoComplete did not toggle on")
	}

	if a.cfg.AutoSave {
		t.Fatalf("AutoSave should default to off")
	}
	if !a.runCommand("file.saveAuto") {
		t.Fatalf("file.saveAuto missing")
	}
	if !a.cfg.AutoSave {
		t.Errorf("AutoSave did not toggle on")
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Auto save on tab switch and close: On") {
		t.Errorf("toast = %q", got)
	}
	if loaded := loadSettings(a.configDir); !loaded.AutoSave {
		t.Errorf("AutoSave=true was not saved")
	}

	if !a.cfg.RestoreSession {
		t.Fatalf("RestoreSession should default to on")
	}
	if !a.runCommand("view.restoreSession") {
		t.Fatalf("view.restoreSession missing")
	}
	if a.cfg.RestoreSession {
		t.Errorf("RestoreSession did not toggle off")
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Load session on start: Off") {
		t.Errorf("toast = %q", got)
	}

	if !a.cfg.SessionBackup {
		t.Fatalf("SessionBackup should default to on")
	}
	if !a.runCommand("file.sessionBackup") {
		t.Fatalf("file.sessionBackup missing")
	}
	if a.cfg.SessionBackup {
		t.Errorf("SessionBackup did not toggle off")
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Session backup on close: Off") {
		t.Errorf("toast = %q", got)
	}
	if loaded := loadSettings(a.configDir); loaded.SessionBackup {
		t.Errorf("SessionBackup=false was not saved")
	}
	a.toggleSessionBackup()
	if !a.cfg.SessionBackup {
		t.Errorf("SessionBackup did not toggle on")
	}

	if !a.cfg.SpellCheckAll || !a.cfg.SpellCheckUppercase {
		t.Fatalf("spell check options should default to on")
	}
	if !a.runCommand("tools.spellCheckAll") {
		t.Fatalf("tools.spellCheckAll missing")
	}
	if a.cfg.SpellCheckAll {
		t.Errorf("SpellCheckAll did not toggle off")
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Check all words (including code): Off") {
		t.Errorf("toast = %q", got)
	}
	if loaded := loadSettings(a.configDir); loaded.SpellCheckAll {
		t.Errorf("SpellCheckAll=false was not saved")
	}
	a.toggleSpellCheckAll()
	if !a.cfg.SpellCheckAll {
		t.Errorf("SpellCheckAll did not toggle on")
	}
	if !a.runCommand("tools.spellCheckUpper") {
		t.Fatalf("tools.spellCheckUpper missing")
	}
	if a.cfg.SpellCheckUppercase {
		t.Errorf("SpellCheckUppercase did not toggle off")
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Check words with uppercase letters: Off") {
		t.Errorf("toast = %q", got)
	}
	if loaded := loadSettings(a.configDir); loaded.SpellCheckUppercase {
		t.Errorf("SpellCheckUppercase=false was not saved")
	}
	a.toggleSpellCheckUpper()
	if !a.cfg.SpellCheckUppercase {
		t.Errorf("SpellCheckUppercase did not toggle on")
	}

	// Load Last Session opens the files listed in session.json.
	dir := t.TempDir()
	sessPath := filepath.Join(dir, "remember.txt")
	if err := os.WriteFile(sessPath, []byte("remember me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := saveSession(a.configDir, Session{Files: []string{sessPath}, Active: sessPath}); err != nil {
		t.Fatal(err)
	}
	if !a.runCommand("file.loadSession") {
		t.Fatalf("file.loadSession missing or disabled")
	}
	if cur := a.active.Peek(); cur == nil || !pathsEqual(cur.Path, sessPath) {
		t.Errorf("Load Last Session active = %+v, want %s", cur, sessPath)
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Loaded last session") {
		t.Errorf("toast = %q", got)
	}

	// Show File Properties opens the system dialog for the active file.
	dir = t.TempDir()
	path := filepath.Join(dir, "doc.txt")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.openPath(path); err != nil {
		t.Fatal(err)
	}
	var shown string
	a.filePropsSupported = func() bool { return true }
	a.showProperties = func(p string) error { shown = p; return nil }
	if !a.runCommand("file.properties") {
		t.Fatalf("file.properties missing or disabled for a saved file")
	}
	if !pathsEqual(shown, path) {
		t.Errorf("showProperties path = %q, want %q", shown, path)
	}
	// Unsupported platforms disable the command.
	a.filePropsSupported = func() bool { return false }
	if a.runCommand("file.properties") {
		t.Errorf("file.properties enabled when unsupported")
	}
	// Untitled documents have no file properties.
	a.filePropsSupported = func() bool { return true }
	a.newUntitled()
	if a.runCommand("file.properties") {
		t.Errorf("file.properties enabled for an untitled document")
	}
}
