package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"
)

// newTestAppAt builds an App for an existing configuration directory, so a
// test can simulate closing and restarting MyGoPad.
func newTestAppAt(t *testing.T, configDir string) *App {
	t.Helper()
	a := newApp(configDir)
	a.applyNativeTheme = func(themeSelection) {}
	a.writeClipboard = func(string) {}
	a.readClipboard = func() string { return "" }
	a.pickFiles = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	a.pickSave = func(o mygo.SaveDialogOptions) (string, error) { return o.DefaultPath, nil }
	a.pickMessage = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 0}, nil
	}
	return a
}

func TestSessionBackupRestoresDirtyTabs(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	note := filepath.Join(dir, "note.go")
	clean := filepath.Join(dir, "clean.txt")
	const noteOriginal = "package main\n\nfunc main() {}\n"
	const cleanText = "clean\n"
	if err := os.WriteFile(note, []byte(noteOriginal), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(clean, []byte(cleanText), 0o644); err != nil {
		t.Fatal(err)
	}
	dNote, err := a.openPath(note)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.openPath(clean); err != nil {
		t.Fatal(err)
	}
	dNote.St.Insert("// edited\n")
	const noteDirty = "// edited\npackage main\n\nfunc main() {}\n"
	if got := dNote.Buf.String(); got != noteDirty {
		t.Fatalf("dirty note buffer = %q", got)
	}
	u := a.newUntitled()
	u.Title.Set("Scratch Note")
	u.St.Insert("scratch line 1\nscratch line 2\n")
	const scratch = "scratch line 1\nscratch line 2\n"
	if !dNote.isDirty() || !u.isDirty() {
		t.Fatalf("expected dirty saved file and untitled tab")
	}
	if a.active.Peek() != u {
		t.Fatalf("active before close = %v, want scratch tab", a.active.Peek())
	}
	// Auto Save is enabled to check that restoring tabs never autosaves the
	// early restored dirty tab when the session's active tab is activated.
	next := a.cfg
	next.AutoSave = true
	a.setSettings(next)

	a.saveSessionOnClose()

	sess := loadSession(a.configDir)
	if len(sess.Entries) != 3 {
		t.Fatalf("session entries = %d, want 3: %+v", len(sess.Entries), sess.Entries)
	}
	if sess.Entries[0].Path != note || sess.Entries[0].Backup == "" {
		t.Errorf("note entry = %+v, want dirty backup", sess.Entries[0])
	}
	if sess.Entries[1].Path != clean || sess.Entries[1].Backup != "" {
		t.Errorf("clean entry = %+v, want clean path", sess.Entries[1])
	}
	if sess.Entries[2].Path != "" || sess.Entries[2].Backup == "" || sess.Entries[2].Title != "Scratch Note" || !sess.Entries[2].Active {
		t.Errorf("untitled entry = %+v, want backed-up active Scratch Note", sess.Entries[2])
	}
	if len(sess.Files) != 2 || sess.Files[0] != note || sess.Files[1] != clean {
		t.Errorf("session Files = %v, want [%s %s]", sess.Files, note, clean)
	}
	if sess.Active != "" {
		t.Errorf("session Active = %q, want empty for active untitled tab", sess.Active)
	}
	backups, err := os.ReadDir(a.sessionBackupDir())
	if err != nil {
		t.Fatalf("read backup directory: %v", err)
	}
	if len(backups) != 2 {
		t.Errorf("backup files = %d, want 2", len(backups))
	}
	// Closing must not write the unsaved changes to the original file.
	if disk, _ := os.ReadFile(note); string(disk) != noteOriginal {
		t.Errorf("closing wrote unsaved edits to %s: %q", note, disk)
	}

	// Simulate the next start: the same config directory is loaded by a new App.
	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 3 {
		t.Fatalf("restored documents = %d, want 3", len(docs))
	}
	dn, dc, du := docs[0], docs[1], docs[2]
	if !pathsEqual(dn.Path, note) || !dn.isDirty() || dn.Buf.String() != noteDirty {
		t.Errorf("restored note: path=%q dirty=%v text=%q", dn.Path, dn.isDirty(), dn.Buf.String())
	}
	if !pathsEqual(dc.Path, clean) || dc.isDirty() || dc.Buf.String() != cleanText {
		t.Errorf("restored clean: path=%q dirty=%v text=%q", dc.Path, dc.isDirty(), dc.Buf.String())
	}
	if du.Path != "" || !du.Untitled || !du.isDirty() || du.Title.Peek() != "Scratch Note" || du.Buf.String() != scratch {
		t.Errorf("restored untitled: path=%q untitled=%v dirty=%v title=%q text=%q", du.Path, du.Untitled, du.isDirty(), du.Title.Peek(), du.Buf.String())
	}
	if b.active.Peek() != du {
		t.Errorf("restored active = %v, want scratch tab", b.active.Peek())
	}
	if disk, _ := os.ReadFile(note); string(disk) != noteOriginal {
		t.Errorf("restore modified original file on disk (Auto Save during restore?): %q", disk)
	}
	// Backup files are consumed and session.json is rewritten without backups.
	if _, err := os.Stat(b.sessionBackupDir()); !os.IsNotExist(err) {
		t.Errorf("backup directory still exists after restore: %v", err)
	}
	after := loadSession(a.configDir)
	if len(after.Entries) != 3 {
		t.Fatalf("session after restore entries = %d, want 3", len(after.Entries))
	}
	for i, e := range after.Entries {
		if e.Backup != "" {
			t.Errorf("entry %d still has backup %q after restore", i, e.Backup)
		}
	}
	if !after.Entries[2].Active || after.Entries[2].Title != "Scratch Note" {
		t.Errorf("active untitled entry after restore = %+v", after.Entries[2])
	}
	// The restored dirty file can be saved to its original path.
	if err := b.saveDocument(dn, ""); err != nil {
		t.Fatalf("save restored note: %v", err)
	}
	if dn.isDirty() {
		t.Errorf("restored note still dirty after save")
	}
	if disk, _ := os.ReadFile(note); string(disk) != noteDirty {
		t.Errorf("saved note = %q, want %q", disk, noteDirty)
	}
}

func TestSessionBackupOriginalNewerWins(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.txt")
	if err := os.WriteFile(path, []byte("disk old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	d.St.Insert("unsaved ")
	a.saveSessionOnClose()
	// Another program updates the original file after the backup timestamp.
	if err := os.WriteFile(path, []byte("disk newer\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(3 * time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 1 {
		t.Fatalf("restored docs = %d, want 1", len(docs))
	}
	got := docs[0]
	if got.isDirty() || got.Buf.String() != "disk newer\n" {
		t.Errorf("newer original should win: dirty=%v text=%q", got.isDirty(), got.Buf.String())
	}
	if _, err := os.Stat(b.sessionBackupDir()); !os.IsNotExist(err) {
		t.Errorf("superseded backup directory still exists: %v", err)
	}
	after := loadSession(a.configDir)
	if len(after.Entries) != 1 || after.Entries[0].Backup != "" {
		t.Errorf("session after newer-original restore = %+v", after.Entries)
	}
}

func TestSessionBackupEncodingOnlyDirty(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "wide.txt")
	if err := os.WriteFile(path, []byte("abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.setDocumentEncoding(d, EncUTF16LE); err != nil {
		t.Fatal(err)
	}
	if !d.isDirty() || d.Buf.Modified() {
		t.Fatalf("encoding conversion should be dirty without text edits: dirty=%v modified=%v", d.isDirty(), d.Buf.Modified())
	}
	a.saveSessionOnClose()
	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 1 {
		t.Fatalf("restored docs = %d, want 1", len(docs))
	}
	got := docs[0]
	if got.Encoding != EncUTF16LE || got.SavedEncoding != EncUTF8 {
		t.Errorf("restored encodings = %q saved %q, want UTF-16 LE saved as UTF-8", got.Encoding, got.SavedEncoding)
	}
	if !got.isDirty() || got.Buf.String() != "abc\n" {
		t.Errorf("restored encoding-dirty doc: dirty=%v text=%q", got.isDirty(), got.Buf.String())
	}
	if err := b.saveDocument(got, ""); err != nil {
		t.Fatalf("save restored doc: %v", err)
	}
	data, _ := os.ReadFile(path)
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xFE {
		t.Errorf("saved file is not UTF-16 LE with BOM: % x", data[:min(len(data), 6)])
	}
	if got.isDirty() {
		t.Errorf("encoding-dirty doc still dirty after save")
	}
}

func TestSessionBackupToggleDisablesBackup(t *testing.T) {
	a := newTestApp(t)
	if !a.cfg.SessionBackup {
		t.Fatalf("SessionBackup should default to on")
	}
	if !a.runCommand("file.sessionBackup") {
		t.Fatalf("file.sessionBackup missing")
	}
	if a.cfg.SessionBackup {
		t.Errorf("file.sessionBackup did not toggle off")
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Session backup on close: Off") {
		t.Errorf("toast = %q", got)
	}
	if loaded := loadSettings(a.configDir); loaded.SessionBackup {
		t.Errorf("SessionBackup=false was not saved")
	}
	if !a.runCommand("file.sessionBackup") {
		t.Fatalf("file.sessionBackup disabled after first toggle")
	}
	if !a.cfg.SessionBackup {
		t.Errorf("file.sessionBackup did not toggle on")
	}
	if !a.runCommand("file.sessionBackup") {
		t.Fatalf("file.sessionBackup disabled again")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "doc.txt")
	if err := os.WriteFile(path, []byte("orig\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	d.St.Insert("edit ")
	a.saveSessionOnClose()
	sess := loadSession(a.configDir)
	if len(sess.Entries) != 1 || sess.Entries[0].Backup != "" {
		t.Errorf("session with backup disabled = %+v", sess.Entries)
	}
	if _, err := os.Stat(a.sessionBackupDir()); !os.IsNotExist(err) {
		t.Errorf("backup directory created while backup disabled: %v", err)
	}
	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 1 || docs[0].isDirty() || docs[0].Buf.String() != "orig\n" {
		t.Errorf("restore with backup disabled = %+v (dirty %v, text %q)", docs, len(docs) > 0 && docs[0].isDirty(), func() string {
			if len(docs) > 0 {
				return docs[0].Buf.String()
			}
			return ""
		}())
	}
}

// setupDirtyTabPair opens doc.txt and clean.txt, activates doc.txt and makes
// it dirty by inserting "new " at its start.
func setupDirtyTabPair(t *testing.T, a *App) (d, clean *Document, path, cleanPath string) {
	t.Helper()
	dir := t.TempDir()
	path = filepath.Join(dir, "doc.txt")
	cleanPath = filepath.Join(dir, "clean.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cleanPath, []byte("clean\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	clean, err = a.openPath(cleanPath)
	if err != nil {
		t.Fatal(err)
	}
	d.St.Insert("new ")
	if got := d.Buf.String(); got != "new old\n" {
		t.Fatalf("dirty buffer = %q, want 'new old\\n'", got)
	}
	a.activateDocument(d)
	return d, clean, path, cleanPath
}

// TestCloseDirtyTabPromptsAndCancelOrDontSave verifies the in-app close
// contract: closing a tab with unsaved changes asks Save / Don't Save / Cancel.
// Cancel keeps the tab open; Don't Save closes it and discards the changes
// without creating a closed/ backup that would resurrect the tab next start.
func TestCloseDirtyTabPromptsAndCancelOrDontSave(t *testing.T) {
	a := newTestApp(t)
	d, _, path, _ := setupDirtyTabPair(t, a)
	var asked []mygo.MessageOptions
	a.pickMessage = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		asked = append(asked, o)
		return mygo.MessageResult{Button: 2}, nil // Cancel
	}
	closed := true
	a.requestCloseDocumentThen(d, func(ok bool) { closed = ok })
	if len(asked) != 1 {
		t.Fatalf("closing dirty tab prompted %d times, want 1", len(asked))
	}
	if closed {
		t.Error("Cancel should report the tab was not closed")
	}
	if a.docIndex(d) < 0 || len(a.docs.Peek()) != 2 || a.active.Peek() != d {
		t.Fatalf("Cancel changed the tabs: open=%v active=%v docs=%d", a.docIndex(d) >= 0, a.active.Peek() == d, len(a.docs.Peek()))
	}
	prompt := asked[0]
	if prompt.Title != "Unsaved changes" || !strings.Contains(prompt.Message, "doc.txt") || prompt.Detail == "" {
		t.Errorf("save prompt = %+v", prompt)
	}
	if got := strings.Join(prompt.Buttons, "|"); got != "Save|Don't Save|Cancel" {
		t.Errorf("save prompt buttons = %q, want Save|Don't Save|Cancel", got)
	}
	if prompt.DefaultButton != 0 || prompt.CancelButton != 2 || len(prompt.DestructiveButtons) != 1 || prompt.DestructiveButtons[0] != 1 {
		t.Errorf("save prompt defaults = default %d cancel %d destructive %v", prompt.DefaultButton, prompt.CancelButton, prompt.DestructiveButtons)
	}
	if prompt.Type != mygo.MessageWarning {
		t.Errorf("save prompt type = %q, want warning", prompt.Type)
	}
	if disk, _ := os.ReadFile(path); string(disk) != "old\n" {
		t.Errorf("Cancel wrote unsaved edits to disk: %q", disk)
	}
	if _, err := os.Stat(a.closedBackupDir()); !os.IsNotExist(err) {
		t.Errorf("Cancel created a closed backup directory: %v", err)
	}

	// Don't Save closes the tab and discards the edits.
	a.pickMessage = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		asked = append(asked, o)
		return mygo.MessageResult{Button: 1}, nil
	}
	closed = false
	a.requestCloseDocumentThen(d, func(ok bool) { closed = ok })
	if len(asked) != 2 {
		t.Fatalf("Don't Save prompted %d times total, want 2", len(asked))
	}
	if !closed {
		t.Fatal("Don't Save should close the tab")
	}
	if a.docIndex(d) >= 0 {
		t.Fatal("dirty tab was not closed after Don't Save")
	}
	docs := a.docs.Peek()
	if len(docs) != 1 || docs[0].displayName() != "clean.txt" || a.active.Peek() != docs[0] {
		t.Fatalf("remaining tabs = %d, active clean.txt = %v", len(docs), a.active.Peek() == docs[0])
	}
	if disk, _ := os.ReadFile(path); string(disk) != "old\n" {
		t.Errorf("Don't Save wrote unsaved edits to disk: %q", disk)
	}
	if _, err := os.Stat(a.closedBackupDir()); !os.IsNotExist(err) {
		t.Errorf("Don't Save created a closed backup directory: %v", err)
	}
	if sess := loadSession(a.configDir); len(sess.Closed) != 0 {
		t.Errorf("Don't Save recorded closed backups = %+v, want none", sess.Closed)
	}
	// The next start does not resurrect the explicitly discarded tab.
	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	restored := b.docs.Peek()
	if len(restored) != 1 || restored[0].displayName() != "clean.txt" {
		t.Fatalf("restored after Don't Save = %d docs, want only clean.txt", len(restored))
	}
}

// TestCloseDirtyTabPromptSaveWritesFile verifies that choosing Save in the
// close prompt writes the modified file to disk, then closes the tab without
// creating a closed/ backup.
func TestCloseDirtyTabPromptSaveWritesFile(t *testing.T) {
	a := newTestApp(t)
	d, _, path, _ := setupDirtyTabPair(t, a)
	prompts := 0
	a.pickMessage = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		prompts++
		return mygo.MessageResult{Button: 0}, nil // Save
	}
	closed := false
	a.requestCloseDocumentThen(d, func(ok bool) { closed = ok })
	if prompts != 1 {
		t.Fatalf("Save prompted %d times, want 1", prompts)
	}
	if !closed || a.docIndex(d) >= 0 {
		t.Fatalf("Save did not close the tab: closed=%v open=%v", closed, a.docIndex(d) >= 0)
	}
	if disk, _ := os.ReadFile(path); string(disk) != "new old\n" {
		t.Errorf("disk after Save = %q, want 'new old\\n'", disk)
	}
	docs := a.docs.Peek()
	if len(docs) != 1 || docs[0].displayName() != "clean.txt" || a.active.Peek() != docs[0] {
		t.Fatalf("remaining tabs after Save = %d, active clean.txt = %v", len(docs), a.active.Peek() == docs[0])
	}
	if _, err := os.Stat(a.closedBackupDir()); !os.IsNotExist(err) {
		t.Errorf("Save created a closed backup directory: %v", err)
	}
	if sess := loadSession(a.configDir); len(sess.Closed) != 0 {
		t.Errorf("Save recorded closed backups = %+v, want none", sess.Closed)
	}
}

// TestCloseUntitledPromptSaveAsAndCancel verifies that saving an untitled
// dirty tab asks for a path, and that canceling Save As or failing to save
// leaves the tab open and dirty. Choosing Don't Save discards it.
func TestCloseUntitledPromptSaveAsAndCancel(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	target := filepath.Join(dir, "scratch.txt")
	u := a.newUntitled()
	u.St.Insert("scratch\n")
	prompts := 0
	a.pickMessage = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		prompts++
		return mygo.MessageResult{Button: 0}, nil // Save
	}
	var saveOpts mygo.SaveDialogOptions
	a.pickSave = func(o mygo.SaveDialogOptions) (string, error) {
		saveOpts = o
		return target, nil
	}
	closed := false
	a.requestCloseDocumentThen(u, func(ok bool) { closed = ok })
	if prompts != 1 {
		t.Fatalf("untitled Save prompted %d times, want 1", prompts)
	}
	if !closed || a.docIndex(u) >= 0 {
		t.Fatalf("untitled Save did not close the tab: closed=%v open=%v", closed, a.docIndex(u) >= 0)
	}
	if saveOpts.Title != "Save As" || !strings.HasPrefix(saveOpts.DefaultPath, "Untitled") {
		t.Errorf("Save As dialog options = %+v", saveOpts)
	}
	// New untitled documents use the platform's default line ending (CRLF on
	// Windows), so compare the text without its trailing line break.
	if data, err := os.ReadFile(target); err != nil || strings.TrimRight(string(data), "\r\n") != "scratch" {
		t.Errorf("saved untitled file = %q, %v; want scratch text", data, err)
	}
	if _, err := os.Stat(a.closedBackupDir()); !os.IsNotExist(err) {
		t.Errorf("untitled Save created a closed backup directory: %v", err)
	}

	// Save As canceled: the tab stays open, dirty and inactive.
	v := a.newUntitled()
	v.St.Insert("keep me\n")
	a.pickSave = func(mygo.SaveDialogOptions) (string, error) { return "", nil }
	prompts = 0
	closed = true
	a.requestCloseDocumentThen(v, func(ok bool) { closed = ok })
	if prompts != 1 || closed || a.docIndex(v) < 0 || !v.isDirty() || v.Buf.String() != "keep me\n" {
		t.Errorf("canceled Save As: prompts=%d closed=%v open=%v dirty=%v text=%q", prompts, closed, a.docIndex(v) >= 0, v.isDirty(), v.Buf.String())
	}

	// Save failure (unwritable destination): report the error and keep the tab.
	bad := filepath.Join(dir, "missing", "keep.txt")
	a.pickSave = func(mygo.SaveDialogOptions) (string, error) { return bad, nil }
	a.lastError = ""
	prompts = 0
	closed = true
	a.requestCloseDocumentThen(v, func(ok bool) { closed = ok })
	if prompts != 1 || closed || a.docIndex(v) < 0 || !v.isDirty() {
		t.Errorf("failed Save: prompts=%d closed=%v open=%v dirty=%v", prompts, closed, a.docIndex(v) >= 0, v.isDirty())
	}
	if !strings.Contains(a.lastError, "Save") {
		t.Errorf("failed Save error = %q, want a Save error", a.lastError)
	}

	// Don't Save closes the untitled tab and discards it.
	a.pickMessage = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		prompts++
		return mygo.MessageResult{Button: 1}, nil
	}
	prompts = 0
	closed = false
	a.requestCloseDocumentThen(v, func(ok bool) { closed = ok })
	if prompts != 1 || !closed || a.docIndex(v) >= 0 || len(a.docs.Peek()) != 0 || a.active.Peek() != nil {
		t.Errorf("Don't Save untitled: prompts=%d closed=%v open=%v docs=%d active=%v", prompts, closed, a.docIndex(v) >= 0, len(a.docs.Peek()), a.active.Peek())
	}
	if _, err := os.Stat(a.closedBackupDir()); !os.IsNotExist(err) {
		t.Errorf("Don't Save untitled created a closed backup directory: %v", err)
	}
}

// TestCloseDirtyTabWhenPromptDisabledBacksUp covers the explicit
// "Ask before closing unsaved files" opt-out: closing a dirty tab does not
// prompt and keeps the legacy safe backup in closed/ so the tab is restored
// as modified on the next start.
func TestCloseDirtyTabWhenPromptDisabledBacksUp(t *testing.T) {
	a := newTestApp(t)
	d, clean, path, _ := setupDirtyTabPair(t, a)
	next := a.cfg
	next.ConfirmOnClose = false
	a.setSettings(next)
	prompts := 0
	a.pickMessage = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		prompts++
		return mygo.MessageResult{Button: 0}, nil
	}
	a.requestCloseDocument(d)
	if prompts != 0 {
		t.Fatalf("closing a dirty tab with prompts disabled prompted %d times, want 0", prompts)
	}
	if a.docIndex(d) >= 0 {
		t.Fatal("dirty tab was not closed")
	}
	if docs := a.docs.Peek(); len(docs) != 1 || docs[0] != clean {
		t.Fatalf("remaining tabs = %d, want only clean.txt", len(docs))
	}
	if disk, _ := os.ReadFile(path); string(disk) != "old\n" {
		t.Errorf("closing wrote unsaved edits to disk: %q", disk)
	}
	sess := loadSession(a.configDir)
	if len(sess.Closed) != 1 || sess.Closed[0].Backup == "" {
		t.Fatalf("session closed backups = %+v, want one backed-up dirty tab", sess.Closed)
	}
	backups, err := os.ReadDir(a.closedBackupDir())
	if err != nil || len(backups) != 1 {
		t.Fatalf("closed backup files = %v, %v; want one", backups, err)
	}
	// Closing the app afterwards must keep the closed-tab backup too.
	a.saveSessionOnClose()
	if _, err := os.Stat(a.closedBackupDir()); err != nil {
		t.Fatalf("closed backup directory vanished on app close: %v", err)
	}

	// The next start restores the closed dirty tab from its persistent backup.
	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	var restored *Document
	for _, doc := range docs {
		if pathsEqual(doc.Path, path) {
			restored = doc
		}
	}
	if restored == nil || !restored.isDirty() || restored.Buf.String() != "new old\n" {
		t.Fatalf("restored closed dirty tab = %+v in %d docs, want dirty 'new old\\n'", restored, len(docs))
	}
	if disk, _ := os.ReadFile(path); string(disk) != "old\n" {
		t.Errorf("restore wrote unsaved edits to disk: %q", disk)
	}
	if _, err := os.Stat(b.closedBackupDir()); !os.IsNotExist(err) {
		t.Errorf("closed backup directory still exists after restore: %v", err)
	}
}

// TestRequestCloseAllPromptsDirtyTabsAndCancelStops checks batch closing:
// clean tabs close silently, each dirty tab gets its own Save prompt, and
// Cancel stops the sequence with the remaining tabs still open.
func TestRequestCloseAllPromptsDirtyTabsAndCancelStops(t *testing.T) {
	a := newTestApp(t)
	d1 := a.newUntitled()
	d1.Title.Set("One")
	d1.St.Insert("one\n")
	clean := a.newUntitled()
	clean.Title.Set("Clean")
	d2 := a.newUntitled()
	d2.Title.Set("Two")
	d2.St.Insert("two\n")
	var asked []mygo.MessageOptions
	a.pickMessage = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		asked = append(asked, o)
		if len(asked) == 1 {
			return mygo.MessageResult{Button: 1}, nil // Don't Save One
		}
		return mygo.MessageResult{Button: 2}, nil // Cancel Two
	}
	done := true
	a.requestCloseAllThen(func(ok bool) { done = ok })
	if len(asked) != 2 {
		t.Fatalf("Close All prompted %d times, want 2 dirty tabs", len(asked))
	}
	if !strings.Contains(asked[0].Message, "One") || !strings.Contains(asked[1].Message, "Two") {
		t.Errorf("Close All prompt order = %q, %q; want One then Two", asked[0].Message, asked[1].Message)
	}
	if done {
		t.Error("Cancel should make Close All report false")
	}
	docs := a.docs.Peek()
	if len(docs) != 1 || docs[0] != d2 || a.active.Peek() != d2 {
		t.Fatalf("after Close All with Cancel on Two: %d docs, remaining is Two=%v active=%v", len(docs), len(docs) == 1 && docs[0] == d2, a.active.Peek())
	}
	if a.docIndex(d1) >= 0 || a.docIndex(clean) >= 0 {
		t.Errorf("tabs closed before Cancel should be gone: One open=%v Clean open=%v", a.docIndex(d1) >= 0, a.docIndex(clean) >= 0)
	}
	if _, err := os.Stat(a.closedBackupDir()); !os.IsNotExist(err) {
		t.Errorf("Don't Save in Close All created a closed backup directory: %v", err)
	}
}

func TestRequestCloseAppThenNeverPrompts(t *testing.T) {
	a := newTestApp(t)
	path := filepath.Join(t.TempDir(), "doc.txt")
	if err := os.WriteFile(path, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, _ := a.openPath(path)
	d.St.Insert("new ")
	a.cfg.ConfirmOnClose = true
	prompts := 0
	a.pickMessage = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		prompts++
		return mygo.MessageResult{Button: 0}, nil
	}
	allowed := false
	a.requestCloseAppThen(func(ok bool) { allowed = ok })
	if !allowed {
		t.Fatal("closing the app should be allowed without a prompt")
	}
	if prompts != 0 {
		t.Errorf("closing the app prompted %d times, want no prompt", prompts)
	}
	if len(a.docs.Peek()) != 1 || !d.isDirty() {
		t.Errorf("closing the app should leave dirty tabs for backup")
	}
	if disk, _ := os.ReadFile(path); string(disk) != "old\n" {
		t.Errorf("closing the app wrote to disk: %q", disk)
	}
	a.saveSessionOnClose()
	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 1 || !docs[0].isDirty() || docs[0].Buf.String() != "new old\n" {
		t.Fatalf("restored after app close = %d docs, dirty=%v text=%q", len(docs), len(docs) > 0 && docs[0].isDirty(), func() string {
			if len(docs) > 0 {
				return docs[0].Buf.String()
			}
			return ""
		}())
	}
}

func TestRestoreSessionLegacyFilesFormat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.txt")
	if err := os.WriteFile(path, []byte("legacy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	configDir := t.TempDir()
	if err := saveSession(configDir, Session{Files: []string{path}, Active: path}); err != nil {
		t.Fatal(err)
	}
	a := newTestAppAt(t, configDir)
	a.initDocs(nil)
	docs := a.docs.Peek()
	if len(docs) != 1 || !pathsEqual(docs[0].Path, path) || a.active.Peek() != docs[0] {
		t.Fatalf("legacy session restore: docs=%d active=%v", len(docs), a.active.Peek())
	}
}

func TestSessionBackupUndoRestoresDiskBaseline(t *testing.T) {
	a := newTestApp(t)
	path := filepath.Join(t.TempDir(), "doc.txt")
	if err := os.WriteFile(path, []byte("disk\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	d.St.Insert("unsaved ")
	a.saveSessionOnClose()
	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 1 || !docs[0].isDirty() {
		t.Fatalf("backup not restored dirty")
	}
	// The restoration edit is undoable, returning to the text on disk.
	docs[0].St.SetSelections(editor.Selection{Anchor: 0, Head: 0})
	docs[0].St.Run(editor.Undo)
	if docs[0].Buf.String() != "disk\n" || docs[0].isDirty() {
		t.Errorf("undo after restore = %q dirty=%v, want disk baseline", docs[0].Buf.String(), docs[0].isDirty())
	}
}
