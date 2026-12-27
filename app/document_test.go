package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestSettingsPersistenceAndDefaults(t *testing.T) {
	dir := t.TempDir()
	s := defaultSettings()
	if s.Theme != "bowpad" || s.ThemeVariant != "system" || s.FontSize != 13 || s.TabSize != 4 || !s.LineNumbers || !s.AutoComplete || s.WordWrap {
		t.Fatalf("unexpected defaults: %+v", s)
	}
	s.Theme = "vscode"
	s.ThemeVariant = "dark"
	s.FontSize = 16
	s.WordWrap = true
	s.TabSize = 2
	s.Recent = addRecent(nil, `C:\a\one.txt`)
	if err := saveSettings(dir, s); err != nil {
		t.Fatal(err)
	}
	got := loadSettings(dir)
	if got.Theme != "vscode" || got.ThemeVariant != "dark" || got.FontSize != 16 || !got.WordWrap || got.TabSize != 2 {
		t.Errorf("loaded settings = %+v", got)
	}
	if len(got.Recent) != 1 || got.Recent[0] != `C:\a\one.txt` {
		t.Errorf("recent = %v", got.Recent)
	}
	// Missing fields keep their defaults; an older combined theme ID
	// ("light") migrates to BowPad + Light.
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"theme":"light","fontSize":15}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got = loadSettings(dir)
	if got.Theme != "bowpad" || got.ThemeVariant != "light" || got.FontSize != 15 {
		t.Errorf("legacy settings not migrated/loaded: %+v", got)
	}
	if !got.LineNumbers || !got.AutoBraces || !got.AutoComplete || !got.RestoreSession {
		t.Errorf("defaults for absent true settings were lost: %+v", got)
	}
	// Invalid values are replaced by defaults.
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"theme":"neon","themeVariant":"weird","fontSize":999,"tabSize":0,"showWhitespace":"weird","defaultEncoding":"EBCDIC"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got = loadSettings(dir)
	if got.Theme != "bowpad" || got.ThemeVariant != "system" || got.FontSize != 13 || got.TabSize != 4 || got.ShowWhitespace != "selection" || got.DefaultEncoding != EncUTF8 {
		t.Errorf("invalid values not normalized: %+v", got)
	}
	// Corrupt JSON falls back to the defaults rather than panicking.
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := loadSettings(dir); got.Theme != "bowpad" || got.ThemeVariant != "system" || got.FontSize != 13 {
		t.Errorf("corrupt file loaded as %+v", got)
	}
}

func TestRecentList(t *testing.T) {
	var recent []string
	for _, p := range []string{"a", "b", "c"} {
		recent = addRecent(recent, p)
	}
	recent = addRecent(recent, "b")
	if len(recent) != 3 || recent[0] != "b" || recent[1] != "c" || recent[2] != "a" {
		t.Errorf("recent after re-add = %v", recent)
	}
	recent = removeRecent(recent, "c")
	if len(recent) != 2 || recent[0] != "b" || recent[1] != "a" {
		t.Errorf("recent after remove = %v", recent)
	}
	for i := 0; i < 30; i++ {
		recent = addRecent(recent, strings.Repeat("x", i+1))
	}
	if len(recent) != 20 {
		t.Errorf("recent length = %d, want 20", len(recent))
	}
}

func TestNewUntitledDefaultsAndSession(t *testing.T) {
	a := newTestApp(t)
	a.cfg.DefaultEncoding = EncUTF16LE
	a.cfg.DefaultEOL = "\r\n"
	d := a.newUntitled()
	if d.Encoding != EncUTF16LE || d.EOLSig.Peek() != "CRLF" {
		t.Errorf("new document encoding=%s eol=%s", d.Encoding, d.EOLSig.Peek())
	}
	if d.isDirty() {
		t.Errorf("new untitled document starts dirty")
	}
	if !strings.HasPrefix(d.displayName(), "Untitled ") {
		t.Errorf("untitled name = %q", d.displayName())
	}
	// Saving writes the defaults and clears the dirty state.
	path := filepath.Join(t.TempDir(), "new.txt")
	d.Buf.Reset("line one\nline two\n")
	if err := a.saveDocument(d, path); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xFE {
		t.Errorf("saved text is not UTF-16 LE with BOM: % x", data[:min(6, len(data))])
	}
	decoded, _ := decodeWithEncoding(data, EncUTF16LE)
	if decoded != "line one\r\nline two\r\n" {
		t.Errorf("saved text = %q", decoded)
	}
	if d.isDirty() || d.Path != path || d.displayName() != "new.txt" {
		t.Errorf("after save: dirty=%v path=%q name=%q", d.isDirty(), d.Path, d.displayName())
	}
	if len(a.cfg.Recent) == 0 || a.cfg.Recent[0] != path {
		t.Errorf("recent = %v", a.cfg.Recent)
	}
	// Session persists open tabs and the active one. No folder is stored:
	// the file tree follows the active file when the session is restored.
	a.saveSessionNow()
	sess := loadSession(a.configDir)
	if len(sess.Files) != 1 || sess.Files[0] != path || sess.Active != path {
		t.Errorf("session = %+v", sess)
	}
	if !a.treeOpen.Peek() || a.rootDir.Peek() != filepath.Dir(path) {
		t.Errorf("file tree should follow the saved active file's folder: open=%v root=%q", a.treeOpen.Peek(), a.rootDir.Peek())
	}
}

func TestOpenActivateCloseAndAutoSave(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	p1 := filepath.Join(dir, "one.txt")
	p2 := filepath.Join(dir, "two.txt")
	_ = os.WriteFile(p1, []byte("one\n"), 0o644)
	_ = os.WriteFile(p2, []byte("two\n"), 0o644)
	d1, err := a.openPath(p1)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := a.openPath(p2)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.docs.Peek()) != 2 || a.active.Peek() != d2 {
		t.Fatalf("docs=%d active=%v", len(a.docs.Peek()), a.active.Peek())
	}
	// Opening an already-open file activates its tab rather than duplicating it.
	again, err := a.openPath(p1)
	if err != nil || again != d1 || a.active.Peek() != d1 {
		t.Errorf("reopen existing: d=%v err=%v active=%v", again, err, a.active.Peek())
	}
	// Previous / next wrap around.
	a.prevDocument()
	if a.active.Peek() != d2 {
		t.Errorf("prevDocument did not wrap to two.txt")
	}
	a.nextDocument()
	if a.active.Peek() != d1 {
		t.Errorf("nextDocument did not move to one.txt")
	}
	// Auto save writes a dirty document when switching away.
	a.cfg.AutoSave = true
	d1.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "changed "})
	a.activateDocument(d2)
	data, _ := os.ReadFile(p1)
	if string(data) != "changed one\n" {
		t.Errorf("auto save wrote %q", data)
	}
	if d1.isDirty() {
		t.Errorf("auto-saved document still dirty")
	}
	// Closing the active tab activates its neighbour.
	a.forceCloseDocument(d2)
	if len(a.docs.Peek()) != 1 || a.active.Peek() != d1 {
		t.Errorf("after close: docs=%d active=%v", len(a.docs.Peek()), a.active.Peek())
	}
	a.forceCloseDocument(d1)
	if len(a.docs.Peek()) != 0 || a.active.Peek() != nil {
		t.Errorf("after closing all: docs=%d active=%v", len(a.docs.Peek()), a.active.Peek())
	}
}

func TestReadOnlyReloadAndSaveAs(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "ro.txt")
	if err := os.WriteFile(path, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if !d.ReadOnly || !d.ReadOnlySig.Peek() {
		t.Fatalf("read-only file not marked read-only")
	}
	d.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "x"})
	if err := a.saveDocument(d, ""); err == nil {
		t.Errorf("saving a read-only file in place should fail")
	}
	// Save As to a new writable path works and clears read-only? The flag
	// remains until toggled, so turn it off first as the UI asks.
	a.setReadOnly(d, false)
	other := filepath.Join(dir, "copy.txt")
	if err := a.saveDocument(d, other); err != nil {
		t.Fatalf("save as: %v", err)
	}
	if d.Path != other || strings.Join(a.cfg.Recent[:1], ",") != other {
		t.Errorf("save as path=%q recent=%v", d.Path, a.cfg.Recent)
	}
	if got, _ := os.ReadFile(other); string(got) != "xoriginal\n" {
		t.Errorf("save as wrote %q", got)
	}
	// Reload picks up an external change and discards unsaved edits.
	if err := os.WriteFile(other, []byte("outside\r\nchange\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "unsaved "})
	if err := a.reloadDocument(d); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got := d.Buf.String(); got != "outside\nchange\n" {
		t.Errorf("reloaded text = %q", got)
	}
	if d.isDirty() || d.EOLSig.Peek() != "CRLF" {
		t.Errorf("after reload dirty=%v eol=%s", d.isDirty(), d.EOLSig.Peek())
	}
}

func TestSaveAllAndEOLConversion(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")}
	for _, p := range paths {
		_ = os.WriteFile(p, []byte("a\nb\n"), 0o644)
	}
	d1, _ := a.openPath(paths[0])
	d2, _ := a.openPath(paths[1])
	d1.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "1 "})
	d2.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "2 "})
	a.setEOL(d1, "\r\n")
	if d1.EOLSig.Peek() != "CRLF" || !d1.isDirty() {
		t.Errorf("EOL conversion: eol=%s dirty=%v", d1.EOLSig.Peek(), d1.isDirty())
	}
	if err := a.saveAll(); err != nil {
		t.Fatal(err)
	}
	b1, _ := os.ReadFile(paths[0])
	b2, _ := os.ReadFile(paths[1])
	if string(b1) != "1 a\r\nb\r\n" {
		t.Errorf("saved a = %q", b1)
	}
	if string(b2) != "2 a\nb\n" {
		t.Errorf("saved b = %q", b2)
	}
	// CR-only endings save as CR.
	a.setEOL(d2, "\r")
	_ = a.saveDocument(d2, "")
	b2, _ = os.ReadFile(paths[1])
	if string(b2) != "2 a\rb\r" {
		t.Errorf("CR saved b = %q", b2)
	}
}

func TestZoomAndReadOnlyToggle(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	a.zoomIn()
	a.zoomIn()
	if d.Zoom != 120 || d.ZoomSig.Peek() != 120 {
		t.Errorf("zoom = %d signal=%d", d.Zoom, d.ZoomSig.Peek())
	}
	a.zoomOut()
	if d.Zoom != 110 {
		t.Errorf("zoom after out = %d", d.Zoom)
	}
	a.zoomReset()
	if d.Zoom != 100 {
		t.Errorf("zoom after reset = %d", d.Zoom)
	}
	for i := 0; i < 40; i++ {
		a.zoomIn()
	}
	if d.Zoom != 300 {
		t.Errorf("zoom clamped high = %d, want 300", d.Zoom)
	}
	for i := 0; i < 60; i++ {
		a.zoomOut()
	}
	if d.Zoom != 50 {
		t.Errorf("zoom clamped low = %d, want 50", d.Zoom)
	}
	a.toggleReadOnlyActive()
	if !d.ReadOnly || !d.St.ReadOnly || !d.ReadOnlySig.Peek() {
		t.Errorf("toggle read-only did not set the flag")
	}
	a.toggleReadOnlyActive()
	if d.ReadOnly || d.St.ReadOnly {
		t.Errorf("toggle read-only did not clear the flag")
	}
}
