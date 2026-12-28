package app

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Document is one open file (or untitled buffer) and the editor state
// editing it. Documents live in the model; the view binds to their signals.
type Document struct {
	ID            int
	Path          string
	Encoding      string
	SavedEncoding string
	ReadOnly      bool
	Preview       bool // read-only bounded preview of a file too large for available memory
	Untitled      bool
	AutoLang      bool
	ModTime       time.Time
	Size          int64

	Buf   *editor.Buffer
	Saved *editor.Buffer // saved baseline used as DiffBase; nil for large files to avoid a second copy of the text
	St    *editor.State

	Title       *ui.Signal[string]
	Dirty       *ui.Signal[bool]
	ReadOnlySig *ui.Signal[bool]
	EncodingSig *ui.Signal[string]
	EOLSig      *ui.Signal[string]
	LanguageSig *ui.Signal[string]
	ZoomSig     *ui.Signal[int]

	Zoom         int    // 100 = 100%
	forceEOL     string // line ending to apply once an empty buffer gets its first line break
	externWarned bool   // already told the user about an external change while dirty
	Bookmarks    []int
	hist         []int
	histIdx      int
	// Restored scroll position waiting for the editor to be laid out (an
	// inactive tab or a startup restore before the window mounts).
	scrollRestorePending bool
	scrollRestoreY       float64
	scrollRestoreX       float32
	altDrag              altDragState // active Alt+drag column selection gesture
	compVer              uint64
	compItems            []editor.Completion
	offEdit              func()
	SizeSig              *ui.Signal[string]
	LinesSig             *ui.Signal[string]
	ModifiedAt           time.Time
}

// displayName returns the tab title of d.
func (d *Document) displayName() string {
	if d.Path != "" {
		return filepath.Base(d.Path)
	}
	return d.Title.Peek()
}

// isDirty reports whether d has unsaved changes, including an encoding
// conversion not yet written.
func (d *Document) isDirty() bool {
	return d.Buf.Modified() || d.Encoding != d.SavedEncoding
}

// refreshMeta updates the signals shown in the status bar and tab strip.
func (d *Document) refreshMeta() {
	if d.Dirty != nil {
		d.Dirty.Set(d.isDirty())
	}
	d.ReadOnlySig.Set(d.ReadOnly)
	d.EncodingSig.Set(d.Encoding)
	d.LanguageSig.Set(languageName(d.Buf.Language()))
	ending := d.Buf.LineEnding()
	if d.forceEOL != "" && d.Buf.LineCount() <= 1 && !d.Buf.MixedLineEndings() {
		ending = d.forceEOL
	}
	switch {
	case d.Buf.MixedLineEndings():
		d.EOLSig.Set("Mixed")
	case ending == "\r\n":
		d.EOLSig.Set("CRLF")
	case ending == "\r":
		d.EOLSig.Set("CR")
	default:
		d.EOLSig.Set("LF")
	}
	if d.SizeSig != nil {
		if d.Preview {
			d.SizeSig.Set(formatBytes(int64(d.Buf.Len())) + " preview of " + formatBytes(d.Size))
		} else {
			d.SizeSig.Set(formatBytes(d.bufferSize()))
		}
		d.LinesSig.Set(fmt.Sprintf("%d lines", d.Buf.LineCount()))
	}
}

// bufferSize estimates the size of the document on disk in its encoding.
func (d *Document) bufferSize() int64 {
	n := int64(d.Buf.Len())
	switch d.Encoding {
	case EncUTF16LE, EncUTF16BE:
		n *= 2
	case EncUTF32LE, EncUTF32BE:
		n *= 4
	}
	return n + int64(len(encodingBOM(d.Encoding)))
}

// rawText returns the current text with each line's real line ending.
func (d *Document) rawText() (string, error) {
	var b bytes.Buffer
	if _, err := d.Buf.WriteTo(&b); err != nil {
		return "", err
	}
	return b.String(), nil
}

// encodedBytes returns the document as it would be written to disk.
func (d *Document) encodedBytes() ([]byte, error) {
	text, err := d.rawText()
	if err != nil {
		return nil, err
	}
	return encodeWithEncoding(text, d.Encoding)
}

// writeBufferFile writes buf to path in enc. UTF-8 and UTF-8-with-BOM are
// streamed from the buffer in small pieces so saving or backing up a large
// file does not build a second full copy in memory.
func writeBufferFile(path string, buf *editor.Buffer, enc string, perm os.FileMode) error {
	if enc != EncUTF8 && enc != EncUTF8BOM {
		var b bytes.Buffer
		if _, err := buf.WriteTo(&b); err != nil {
			return err
		}
		data, err := encodeWithEncoding(b.String(), enc)
		if err != nil {
			return err
		}
		return os.WriteFile(path, data, perm)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	w := bufio.NewWriterSize(f, 1<<20)
	if enc == EncUTF8BOM {
		if _, err := w.Write(encodingBOM(EncUTF8BOM)); err != nil {
			f.Close()
			return err
		}
	}
	if _, err := buf.WriteTo(w); err != nil {
		f.Close()
		return err
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// writeDocumentFile writes d's text to path in its encoding.
func writeDocumentFile(path string, d *Document) error {
	return writeBufferFile(path, d.Buf, d.Encoding, 0o644)
}

// countInBuffer counts non-overlapping occurrences of sub in buf without
// copying the whole buffer out; chunks are bridged by a short overlap.
func countInBuffer(buf *editor.Buffer, sub string) int {
	if buf == nil || sub == "" {
		return 0
	}
	snap := buf.Snapshot()
	if snap.Len() == 0 {
		return 0
	}
	n := 0
	carry := ""
	ok := true
	snap.Chunks(0, snap.Len(), func(chunk string) bool {
		s := chunk
		if carry != "" {
			s = carry + chunk
		}
		pos := 0
		for pos <= len(s)-len(sub) {
			i := strings.Index(s[pos:], sub)
			if i < 0 {
				break
			}
			n++
			pos += i + len(sub)
		}
		if len(sub) == 1 {
			carry = ""
			return true
		}
		start := len(s) - (len(sub) - 1)
		if start < pos {
			start = pos
		}
		if start < 0 {
			start = 0
		}
		if start < len(s) {
			carry = s[start:]
		} else {
			carry = ""
		}
		return ok
	})
	return n
}

// maxDiffBaseBytes is the largest document that keeps a second Saved buffer
// for change-gutter markers. Log files and other large documents skip it: a
// duplicate buffer plus the line diff would double both memory and load time.
const maxDiffBaseBytes = 4 << 20

// maxSessionHistoryBytes is the largest document whose undo/redo history is
// captured into the session file. Large files keep their text backup but not a
// full replay history.
const maxSessionHistoryBytes = 4 << 20

// setDiffBaseText replaces d's Saved diff-base buffer with text. For documents
// over maxDiffBaseBytes it drops the diff base instead, so the editor shows no
// change marks and does not keep a second copy of the text.
func (d *Document) setDiffBaseText(text string) {
	if d == nil {
		return
	}
	if len(text) > maxDiffBaseBytes {
		d.Saved = nil
		if d.St != nil {
			d.St.DiffBase = nil
		}
		return
	}
	if d.Saved == nil {
		d.Saved = editor.NewBuffer(text)
	} else {
		d.Saved.Reset(text)
	}
	if d.Buf != nil {
		d.Saved.SetLanguage(d.Buf.Language())
	}
	if d.St != nil {
		d.St.DiffBase = d.Saved
	}
}

// resetDiffBaseFromBuffer resets the Saved buffer to d's current text, or
// drops it when the document is too large to keep a duplicate.
func (d *Document) resetDiffBaseFromBuffer() {
	if d == nil || d.Buf == nil || d.Buf.Len() > maxDiffBaseBytes {
		if d != nil {
			d.Saved = nil
			if d.St != nil {
				d.St.DiffBase = nil
			}
		}
		return
	}
	d.setDiffBaseText(d.Buf.String())
}

// setSavedLanguage sets the Saved diff base's language when it exists.
func (d *Document) setSavedLanguage(lang *editor.Language) {
	if d != nil && d.Saved != nil {
		d.Saved.SetLanguage(lang)
	}
}

// newDocument builds a Document around text, wiring editor callbacks and
// signals. The caller adds it to the app.
func (a *App) newDocument(path, text, enc string, lang *editor.Language, autoLang bool) *Document {
	id := a.nextDocID
	a.nextDocID++
	d := &Document{
		ID: id, Path: path, Encoding: enc, SavedEncoding: enc, AutoLang: autoLang,
		Untitled: path == "", Zoom: 100,
		Title:       ui.NewSignal(""),
		Dirty:       ui.NewSignal(false),
		ReadOnlySig: ui.NewSignal(false),
		EncodingSig: ui.NewSignal(enc),
		EOLSig:      ui.NewSignal("LF"),
		LanguageSig: ui.NewSignal("Plain Text"),
		ZoomSig:     ui.NewSignal(100),
		SizeSig:     ui.NewSignal("0 B"),
		LinesSig:    ui.NewSignal("0 lines"),
		ModifiedAt:  time.Now(),
	}
	if path != "" {
		d.Title.Set(filepath.Base(path))
	} else {
		d.Title.Set(fmt.Sprintf("Untitled %d", id))
	}
	if lang == nil && autoLang {
		lang = languageForFile(path, text)
	}
	buf := editor.NewBuffer(text)
	buf.SetLanguage(lang)
	d.Buf = buf
	d.St = &editor.State{Buffer: buf}
	// Keep a Saved diff-base buffer only for documents small enough to make
	// change markers worth a second copy of the text.
	if len(text) <= maxDiffBaseBytes {
		d.Saved = editor.NewBuffer(text)
		d.Saved.SetLanguage(lang)
		d.St.DiffBase = d.Saved
	}
	a.wireDocument(d)
	a.applyEditorOptions(d)
	d.refreshMeta()
	return d
}

// wireDocument attaches the callbacks that connect edits in d to the model
// and the editor to MyGoPad's completions, hovers, bookmarks and context
// menu.
func (a *App) wireDocument(d *Document) {
	st := d.St
	d.offEdit = d.Buf.OnEdit(func(old, new editor.Snapshot, changes []editor.Change) {
		d.ModifiedAt = time.Now()
		// An empty document created with a default line ending other than
		// LF has no breaks to convert yet. Once the first break is typed,
		// make every break use the default ending, and let later breaks
		// follow it.
		if d.forceEOL != "" && d.Buf.LineCount() > 1 {
			eol := d.forceEOL
			d.forceEOL = ""
			d.Buf.SetLineEnding(eol)
		}
		// A line-ending conversion or an undo can change any signal.
		d.refreshMeta()
		a.refreshGutter(d)
		a.checkSpelling(d)
	})
	st.OnCompletion = func(r editor.CompletionRequest) {
		if !a.cfg.AutoComplete && !r.Explicit {
			return
		}
		items := a.completionsFor(d, r.Prefix)
		if !r.Explicit && len(r.Prefix) == 0 && len(items) == 0 {
			return
		}
		st.ShowCompletions(r.Offset-len(r.Prefix), items)
	}
	st.OnHover = func(r editor.HoverRequest) {
		word, start, end := wordAtOffset(d.Buf, r.Offset)
		if word == "" {
			return
		}
		if text := hoverInfo(d, word); text != "" {
			st.ShowHover(start, end, text, nil)
			return
		}
		count := countInBuffer(d.Buf, word)
		plural := "s"
		if count == 1 {
			plural = ""
		}
		st.ShowHover(start, end, fmt.Sprintf("%s — %d occurrence%s in %s", word, count, plural, d.displayName()), nil)
	}
	st.OnGutterClick = func(line int) {
		d.toggleBookmarkAt(line)
		a.refreshGutter(d)
		a.syncStatus()
	}
	st.OnGutterMarkClick = func(line int) {
		d.toggleBookmarkAt(line)
		a.refreshGutter(d)
		a.syncStatus()
	}
	st.OnDefinition = func(offset int) {
		word, _, _ := wordAtOffset(d.Buf, offset)
		if word != "" {
			a.gotoDefinition(d, word)
		}
	}
	st.ContextMenu = func(m *ui.Menu) {
		line := st.CursorPos().Line
		has := d.hasBookmark(line)
		m.Item("Toggle Bookmark").Shortcut(ui.Cmd, ui.KeyM).OnClick(func() { a.toggleBookmark() })
		if has {
			m.Item("Remove Bookmark").OnClick(func() {
				d.toggleBookmarkAt(line)
				a.refreshGutter(d)
			})
		}
		if issue, bad := a.spellingIssueAt(d, st.Cursor()); bad {
			m.Submenu("Spelling: "+issue.Word, func(sm *ui.Menu) { a.spellingMenu(sm, d, issue) })
		}
		m.Item("Check Spelling").Checked(a.cfg.SpellCheck).OnClick(a.toggleSpellCheck)
		m.Separator()
		m.Item("Go to Line…").Shortcut(ui.Cmd, ui.KeyG).OnClick(func() { a.openGotoLine() })
		m.Item("Find / Replace…").Shortcut(ui.Cmd, ui.KeyF).OnClick(func() { a.findReplace(false) })
		m.Item("Show Clipboard History").OnClick(a.openClipboardHistory)
		m.Item("Command Palette…").Shortcut(ui.Cmd|ui.Shift, ui.KeyP).OnClick(func() { a.palOpen.Set(true) })
		if d.Path != "" {
			m.Separator()
			m.Item("Copy Full Path").OnClick(func() { a.copyPath(d) })
			m.Item("Copy File Name").OnClick(func() { a.copyName(d) })
			m.Item("Reveal in File Explorer").OnClick(func() { a.revealInExplorer(d) })
		}
	}
}

// loadDocument reads path from disk and returns a document for it. When
// forcedEncoding is empty the encoding is detected; fallbackEncoding is used
// for files that are neither BOM-marked nor valid UTF-8.
func (a *App) loadDocument(path, forcedEncoding, fallbackEncoding string) (*Document, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a folder", path)
	}
	text, enc, preview, err := loadFileText(path, info.Size(), forcedEncoding, fallbackEncoding)
	if err != nil {
		return nil, err
	}
	autoLang := forcedEncoding == ""
	lang := languageForFile(path, text)
	d := a.newDocument(path, text, enc, lang, autoLang)
	d.SavedEncoding = enc
	d.ModTime = info.ModTime()
	d.Size = info.Size()
	d.ReadOnly = info.Mode().Perm()&0o222 == 0
	d.Preview = preview
	if preview {
		d.ReadOnly = true
		d.Title.Set(filepath.Base(path) + " (preview)")
	}
	d.ReadOnlySig.Set(d.ReadOnly)
	d.St.ReadOnly = d.ReadOnly
	d.Buf.MarkSaved()
	d.refreshMeta()
	if preview {
		a.toast(fmt.Sprintf("Showing first %s of %s (%s) as a read-only preview",
			formatBytes(int64(d.Buf.Len())), filepath.Base(path), formatBytes(info.Size())))
	}
	return d, nil
}

// saveDocument writes d to path (or its existing path) in its encoding. It
// marks the buffer saved and updates the title, recent files, saved base and
// modification time.
func (a *App) saveDocument(d *Document, path string) error {
	if path == "" {
		path = d.Path
	}
	if path == "" {
		return fmt.Errorf("no file name")
	}
	if d.Preview {
		return fmt.Errorf("%s is a read-only preview of a file too large for available memory; it cannot be saved over the original", filepath.Base(d.Path))
	}
	if d.ReadOnly && path == d.Path {
		return fmt.Errorf("%s is read-only; turn off Read-only to save it", filepath.Base(path))
	}
	if err := writeDocumentFile(path, d); err != nil {
		return err
	}
	oldPath := d.Path
	d.Path = path
	d.Untitled = false
	if !pathsEqual(oldPath, path) {
		a.cfg.Recent = addRecent(a.cfg.Recent, path)
		_ = saveSettings(a.configDir, a.cfg)
		if a.cfg.Recent != nil {
			a.recentSig.Set(a.cfg.Recent)
		}
		// Follow the file at its new path for external changes.
		a.startWatch(d)
	}
	d.SavedEncoding = d.Encoding
	d.Buf.MarkSaved()
	d.Buf.EndGroup()
	d.resetDiffBaseFromBuffer()
	if d.AutoLang {
		lang := languageForBuffer(path, d.Buf)
		d.Buf.SetLanguage(lang)
		d.setSavedLanguage(lang)
	}
	if info, err := os.Stat(path); err == nil {
		d.ModTime = info.ModTime()
		d.Size = info.Size()
	}
	d.Title.Set(filepath.Base(path))
	d.externWarned = false
	d.refreshMeta()
	a.applyEditorOptions(d)
	a.refreshGutter(d)
	if !pathsEqual(oldPath, path) {
		// The file was saved under a new name or from an untitled document:
		// make the file tree follow the active file's folder.
		a.syncTreeRoot()
	}
	return nil
}

// saveDocumentAs asks for a path, then saves d there. It runs on a goroutine;
// dialogs block and the caller is typically a menu or button handler.
func (a *App) saveDocumentAs(d *Document) error {
	defaultPath := d.Path
	if defaultPath == "" {
		defaultPath = d.displayName() + ".txt"
	}
	path, err := a.pickSave(mygo.SaveDialogOptions{Parent: a.win, Title: "Save As", DefaultPath: defaultPath})
	if err != nil {
		return err
	}
	if path == "" {
		return nil
	}
	return a.saveDocument(d, path)
}

// reloadDocument rereads d from disk, replacing its text and clearing undo
// history, and resets its language from the file name.
func (a *App) reloadDocument(d *Document) error {
	if d.Path == "" {
		return nil
	}
	info, err := os.Stat(d.Path)
	if err != nil {
		return err
	}
	text, _, preview, err := loadFileText(d.Path, info.Size(), d.Encoding, d.Encoding)
	if err != nil {
		return err
	}
	d.Buf.Reset(text)
	d.setDiffBaseText(text)
	if d.AutoLang {
		lang := languageForFile(d.Path, text)
		d.Buf.SetLanguage(lang)
		d.setSavedLanguage(lang)
	}
	d.ModTime = info.ModTime()
	d.Size = info.Size()
	wasPreview := d.Preview
	d.Preview = preview
	if preview {
		d.ReadOnly = true
		d.ReadOnlySig.Set(true)
		d.St.ReadOnly = true
		d.Title.Set(filepath.Base(d.Path) + " (preview)")
	} else if wasPreview {
		d.ReadOnly = info.Mode().Perm()&0o222 == 0
		d.ReadOnlySig.Set(d.ReadOnly)
		d.St.ReadOnly = d.ReadOnly
		d.Title.Set(filepath.Base(d.Path))
	}
	d.SavedEncoding = d.Encoding
	d.forceEOL = ""
	d.externWarned = false
	d.Buf.MarkSaved()
	d.refreshMeta()
	a.applyEditorOptions(d)
	a.refreshGutter(d)
	return nil
}

// setDocumentEncoding converts d to enc. The text stays as it is in memory;
// saving writes it in the new encoding. It refuses encodings that cannot
// represent every rune in the text.
func (a *App) setDocumentEncoding(d *Document, enc string) error {
	if enc == d.Encoding {
		return nil
	}
	text, err := d.rawText()
	if err != nil {
		return err
	}
	if _, err := encodeWithEncoding(text, enc); err != nil {
		return err
	}
	d.Encoding = enc
	d.refreshMeta()
	if !d.Buf.Modified() && d.Encoding != d.SavedEncoding {
		// Encoding alone makes the document dirty.
		d.Dirty.Set(true)
	}
	return nil
}

// setEOL converts every line ending in d to ending ("\r\n", "\n" or "\r").
// A document without any line breaks remembers the choice for its first
// break.
func (a *App) setEOL(d *Document, ending string) {
	if d.Buf.LineCount() <= 1 && !d.Buf.MixedLineEndings() {
		d.forceEOL = ""
		if ending != "\n" {
			d.forceEOL = ending
		}
		d.refreshMeta()
		return
	}
	d.forceEOL = ""
	if d.Buf.LineEnding() == ending && !d.Buf.MixedLineEndings() {
		d.refreshMeta()
		return
	}
	d.Buf.SetLineEnding(ending)
	d.refreshMeta()
}

// setReadOnly toggles write protection for d.
func (a *App) setReadOnly(d *Document, ro bool) {
	if d.Preview {
		ro = true
	}
	d.ReadOnly = ro
	d.ReadOnlySig.Set(ro)
	d.St.ReadOnly = ro
	d.St.Refresh()
	a.refreshGutter(d)
}

// setZoom sets d's zoom percentage, clamped to 50..300, and applies it.
func (a *App) setZoom(d *Document, zoom int) {
	zoom = max(50, min(300, zoom))
	d.Zoom = zoom
	d.ZoomSig.Set(zoom)
	a.applyEditorOptions(d)
}

// toggleBookmarkAt adds or removes a bookmark on a zero-based line.
func (d *Document) toggleBookmarkAt(line int) bool {
	if line < 0 || line >= d.Buf.LineCount() {
		return false
	}
	i, found := slices.BinarySearch(d.Bookmarks, line)
	if found {
		d.Bookmarks = slices.Delete(d.Bookmarks, i, i+1)
		return false
	}
	d.Bookmarks = slices.Insert(d.Bookmarks, i, line)
	return true
}

// hasBookmark reports whether line has a bookmark.
func (d *Document) hasBookmark(line int) bool {
	_, ok := slices.BinarySearch(d.Bookmarks, line)
	return ok
}

// pushCursor records the current caret offset for previous/next navigation.
func (d *Document) pushCursor(off int) {
	if n := len(d.hist); d.histIdx >= 0 && d.histIdx < n && d.hist[d.histIdx] == off {
		return
	}
	if d.histIdx+1 < len(d.hist) {
		d.hist = d.hist[:d.histIdx+1]
	}
	d.hist = append(d.hist, off)
	if len(d.hist) > 100 {
		d.hist = d.hist[len(d.hist)-100:]
	}
	d.histIdx = len(d.hist) - 1
}

// prevCursor moves to the previous cursor position in d's history.
func (d *Document) prevCursor() bool {
	if d.histIdx <= 0 {
		return false
	}
	d.histIdx--
	off := min(d.hist[d.histIdx], d.Buf.Len())
	d.St.Select(off, off)
	d.St.ScrollTo(d.Buf.Pos(off).Line)
	return true
}

// nextCursor moves to the next cursor position in d's history.
func (d *Document) nextCursor() bool {
	if d.histIdx < 0 || d.histIdx+1 >= len(d.hist) {
		return false
	}
	d.histIdx++
	off := min(d.hist[d.histIdx], d.Buf.Len())
	d.St.Select(off, off)
	d.St.ScrollTo(d.Buf.Pos(off).Line)
	return true
}

// wordAtOffset returns the identifier around offset and its byte range.
func wordAtOffset(b *editor.Buffer, off int) (string, int, int) {
	if off < 0 || off > b.Len() {
		return "", 0, 0
	}
	p := b.Pos(off)
	line := b.Line(p.Line)
	isWord := func(c byte) bool {
		return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
	}
	a, z := p.Col, p.Col
	if a == len(line) && a > 0 && !isWord(line[a-1]) {
		return "", 0, 0
	}
	for a > 0 && isWord(line[a-1]) {
		a--
	}
	for z < len(line) && isWord(line[z]) {
		z++
	}
	if a == z {
		return "", 0, 0
	}
	start := off - (p.Col - a)
	return line[a:z], start, start + z - a
}

// hoverInfo returns rich hover text for numbers in several bases and for
// color literals, or "" for an ordinary word.
func hoverInfo(d *Document, word string) string {
	lower := strings.ToLower(word)
	if strings.HasPrefix(lower, "#") && (len(word) == 4 || len(word) == 7 || len(word) == 9) {
		hex := strings.TrimPrefix(lower, "#")
		if len(hex) == 3 {
			hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
		}
		if len(hex) == 6 || len(hex) == 8 {
			if n, err := strconv.ParseUint(hex[:6], 16, 32); err == nil {
				r, g, b := byte(n>>16), byte(n>>8), byte(n)
				return fmt.Sprintf("Color #%s\nRGB(%d, %d, %d)\nHex 0x%06X", strings.ToUpper(hex), r, g, b, n)
			}
		}
	}
	// Integers in decimal, hex, binary and octal.
	clean := strings.ReplaceAll(word, "_", "")
	if n, err := strconv.ParseInt(clean, 0, 64); err == nil {
		return fmt.Sprintf("%s\nDec %d\nHex 0x%X\nBin %b\nOct %o", word, n, n, n, n)
	}
	if n, err := strconv.ParseUint(clean, 10, 64); err == nil {
		return fmt.Sprintf("%s\nHex 0x%X\nBin %b\nOct %o", word, n, n, n)
	}
	return ""
}

// formatBytes formats a byte count as BowPad's status bar does.
func formatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit && exp < 4; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f KB", float64(n)/float64(div))
}

// wordRunes splits text into identifier words for completion.
func wordRunes(text string, fn func(string)) {
	start := -1
	for i, r := range text {
		if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			if start < 0 {
				start = i
			}
			continue
		}
		if start >= 0 {
			fn(text[start:i])
			start = -1
		}
	}
	if start >= 0 {
		fn(text[start:])
	}
}
