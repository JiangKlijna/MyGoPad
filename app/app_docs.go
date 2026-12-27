package app

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// initDocs opens files named on the command line, or restores the previous
// session, or starts with one untitled document.
func (a *App) initDocs(args []string) {
	var files []string
	for _, arg := range args {
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}
		abs, err := filepath.Abs(arg)
		if err != nil {
			continue
		}
		// Folders are not opened as documents. The file tree follows the
		// folder of the active file, so a folder argument is ignored.
		if st, err := os.Stat(abs); err == nil && st.IsDir() {
			continue
		}
		files = append(files, abs)
	}
	if len(files) > 0 {
		for _, p := range files {
			if _, err := a.openPath(p); err != nil {
				a.startupWarning = fmt.Sprintf("Could not open %s: %v", filepath.Base(p), err)
			}
		}
	} else if a.cfg.RestoreSession {
		a.restoreSession()
	}
	if len(a.docs.Peek()) == 0 {
		a.newUntitled()
	}
	if a.active.Peek() == nil && len(a.docs.Peek()) > 0 {
		a.activateDocument(a.docs.Peek()[0])
	}
}

// newUntitled creates and activates an empty untitled document using the
// default encoding and line ending.
func (a *App) newUntitled() *Document {
	enc := a.cfg.DefaultEncoding
	if enc == "" {
		enc = EncUTF8
	}
	d := a.newDocument("", "", enc, nil, false)
	// An empty buffer has no line breaks to convert yet. Remember the default
	// ending and apply it to the first breaks typed into the document.
	if eol := a.cfg.DefaultEOL; eol != "" && eol != "\n" {
		d.forceEOL = eol
	}
	d.SavedEncoding = d.Encoding
	d.Buf.MarkSaved()
	d.resetDiffBaseFromBuffer()
	d.refreshMeta()
	a.addDocument(d, true)
	return d
}

// newCopyActive creates an untitled copy of the active document with the
// same text, language and encoding, as BowPad's New Copy command. The copy
// is marked unsaved so Save asks for a file name.
func (a *App) newCopyActive() {
	src := a.active.Peek()
	if src == nil {
		return
	}
	text, err := src.rawText()
	if err != nil {
		a.reportError("New Copy", err)
		return
	}
	d := a.newDocument("", text, src.Encoding, src.Buf.Language(), src.AutoLang)
	d.Title.Set("Copy of " + src.displayName())
	// The copy is not on disk yet: an empty saved encoding keeps it dirty
	// until Save As writes it, without altering its real encoding.
	d.SavedEncoding = ""
	d.forceEOL = src.forceEOL
	a.addDocument(d, true)
	d.refreshMeta()
	a.toast("Created " + d.Title.Peek())
}

// addDocument adds d to the tab strip. When activate is set, d becomes the
// document shown in the editor.
func (a *App) addDocument(d *Document, activate bool) {
	list := append(slices.Clone(a.docs.Peek()), d)
	a.docs.Set(list)
	if activate || a.active.Peek() == nil {
		a.activateDocument(d)
	} else {
		a.refreshGutter(d)
	}
	a.startWatch(d)
	a.saveSessionIfEnabled()
}

// openPath opens a file in a tab, focusing its existing tab if it is already
// open. Only files can be opened; a folder is an error because the file
// tree simply follows the active file's folder.
func (a *App) openPath(path string) (*Document, error) {
	if path == "" {
		return nil, fmt.Errorf("empty path")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	if info, err := os.Stat(abs); err == nil && info.IsDir() {
		return nil, fmt.Errorf("%s is a folder; open a file instead (the file tree follows the file's folder)", filepath.Base(abs))
	}
	if d := a.findDocByPath(abs); d != nil {
		a.activateDocument(d)
		return d, nil
	}
	d, err := a.loadDocument(abs, "", a.cfg.DefaultEncoding)
	if err != nil {
		return nil, err
	}
	a.addDocument(d, true)
	a.addRecent(abs)
	return d, nil
}

// openPaths opens every file that can be read and returns the errors of the
// ones that cannot.
func (a *App) openPaths(paths []string) []error {
	var errs []error
	for _, p := range paths {
		if _, err := a.openPath(p); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", filepath.Base(p), err))
		}
	}
	return errs
}

// activateDocument shows d in the editor, autosaving the previous document
// when Auto save is on.
func (a *App) activateDocument(d *Document) {
	if d == nil {
		return
	}
	old := a.active.Peek()
	if old == d {
		return
	}
	if old != nil && !a.restoringSession && a.cfg.AutoSave && old.isDirty() && old.Path != "" {
		if err := a.saveDocument(old, ""); err != nil {
			a.reportError("Auto save", err)
		}
	}
	if old != nil {
		old.pushCursor(old.St.Cursor())
	}
	a.active.Set(d)
	a.syncTreeRoot()
	d.pushCursor(d.St.Cursor())
	a.saveSessionIfEnabled()
}

// nextDocument selects the next tab, wrapping around.
func (a *App) nextDocument() {
	list := a.docs.Peek()
	if len(list) < 2 {
		return
	}
	i := a.activeIndex()
	a.activateDocument(list[(i+1)%len(list)])
}

// prevDocument selects the previous tab, wrapping around.
func (a *App) prevDocument() {
	list := a.docs.Peek()
	if len(list) < 2 {
		return
	}
	i := a.activeIndex()
	a.activateDocument(list[(i-1+len(list))%len(list)])
}

// activeIndex returns the index of the active document, or 0.
func (a *App) activeIndex() int {
	d := a.active.Peek()
	list := a.docs.Peek()
	for i, x := range list {
		if x == d {
			return i
		}
	}
	return 0
}

// selectDocumentIndex activates the document at index i (0-based).
func (a *App) selectDocumentIndex(i int) {
	list := a.docs.Peek()
	if i >= 0 && i < len(list) {
		a.activateDocument(list[i])
	}
}

// moveDocument reorders tabs by dragging.
func (a *App) moveDocument(from, to int) {
	list := slices.Clone(a.docs.Peek())
	if from < 0 || from >= len(list) {
		return
	}
	if to < 0 {
		to = 0
	}
	if to >= len(list) {
		to = len(list) - 1
	}
	d := list[from]
	list = slices.Delete(list, from, from+1)
	if to > len(list) {
		to = len(list)
	}
	list = slices.Insert(list, to, d)
	a.docs.Set(list)
	a.activateDocument(d)
}

// forceCloseDocument closes d without asking, autosaving it when Auto save
// is enabled and it has a path.
func (a *App) forceCloseDocument(d *Document) bool {
	if d == nil {
		return false
	}
	found := false
	for _, x := range a.docs.Peek() {
		if x == d {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	if a.cfg.AutoSave && d.isDirty() && d.Path != "" {
		if err := a.saveDocument(d, ""); err != nil {
			a.reportError("Auto save", err)
			return false
		}
	}
	return a.closeDocumentWithoutSaving(d)
}

// closeDocumentTab removes d's tab from the window. When backup is true and d
// has unsaved changes, its buffer is first persisted to the closed-backup
// directory so the next start restores it as a modified tab; backup is false
// for an explicit "Don't Save" (discard) and for already-clean tabs.
func (a *App) closeDocumentTab(d *Document, backup bool) bool {
	if d == nil {
		return false
	}
	list := a.docs.Peek()
	i := -1
	for j, x := range list {
		if x == d {
			i = j
			break
		}
	}
	if i < 0 {
		return false
	}
	if backup && d.isDirty() {
		if err := a.writeClosedBackup(d); err != nil {
			a.reportError("Backup "+d.displayName(), err)
		}
	}
	a.stopWatch(d)
	if d.offEdit != nil {
		d.offEdit()
	}
	wasActive := a.active.Peek() == d
	list = slices.Delete(slices.Clone(list), i, i+1)
	a.docs.Set(list)
	if wasActive {
		if len(list) == 0 {
			a.active.Set(nil)
			a.syncTreeRoot()
		} else {
			next := list[min(i, len(list)-1)]
			a.active.Set(nil)
			a.activateDocument(next)
		}
	}
	a.saveSessionIfEnabled()
	a.requestCloseGC()
	return true
}

// closeDocumentWithoutSaving closes d without asking, backing up a dirty
// buffer to closed/ first. It is used by operations that have their own
// confirmation or replacement semantics (Delete File, Random File, tree
// deletion) and when the user turned off "Ask before closing unsaved files".
func (a *App) closeDocumentWithoutSaving(d *Document) bool {
	return a.closeDocumentTab(d, true)
}

// closeDocumentAfterPrompt removes d's tab after the user chose Save or
// Don't Save in the close prompt. Saved documents are clean; for Don't Save
// the changes are discarded and are not written to closed/.
func (a *App) closeDocumentAfterPrompt(d *Document) bool {
	return a.closeDocumentTab(d, false)
}

// saveChangesPrompt is the native prompt shown when closing a tab with
// unsaved changes inside the application. Button 0 saves, button 1 discards
// the changes and closes, and button 2 cancels (leaving the tab open).
func (a *App) saveChangesPrompt(d *Document) mygo.MessageOptions {
	return mygo.MessageOptions{
		Parent:             a.win,
		Type:               mygo.MessageWarning,
		Title:              "Unsaved changes",
		Message:            fmt.Sprintf("Do you want to save the changes you made to %q?", d.displayName()),
		Detail:             "Your changes will be lost if you don't save them.",
		Buttons:            []string{"Save", "Don't Save", "Cancel"},
		DefaultButton:      0,
		CancelButton:       2,
		DestructiveButtons: []int{1},
	}
}

// promptCloseDirtyThen asks whether to save a modified tab and calls done
// with whether the tab was closed. Cancel leaves the tab open. Save writes
// the existing path, or asks for a path first for an untitled document; a
// canceled Save As or a save error also leaves the tab open. Don't Save
// closes the tab and discards its changes.
func (a *App) promptCloseDirtyThen(d *Document, done func(bool)) {
	finish := func(closed bool) {
		if done != nil {
			done(closed)
		}
	}
	path := d.Path
	name := d.displayName()
	opts := a.saveChangesPrompt(d)
	// The native prompt (and Save As for untitled documents) may block, so
	// run them off the UI thread when a window exists; headless tests run the
	// callback synchronously and remain deterministic.
	a.runAsync(func() {
		res, err := a.pickMessage(opts)
		if err != nil || (res.Button != 0 && res.Button != 1) {
			a.uiDo(func() { finish(false) })
			return
		}
		if res.Button == 1 {
			// Don't Save: explicitly discard the unsaved changes.
			a.uiDo(func() {
				if a.docIndex(d) < 0 {
					finish(false)
					return
				}
				finish(a.closeDocumentAfterPrompt(d))
			})
			return
		}
		// Save: an existing document writes back to its path; an untitled
		// document (or one without a path) asks for a save location first.
		if path == "" {
			saveOpts := mygo.SaveDialogOptions{Parent: a.win, Title: "Save As", DefaultPath: name + ".txt"}
			chosen, err := a.pickSave(saveOpts)
			if err != nil {
				a.uiDo(func() {
					a.reportError("Save As", err)
					finish(false)
				})
				return
			}
			if chosen == "" {
				// Save As was canceled: keep the tab open.
				a.uiDo(func() { finish(false) })
				return
			}
			path = chosen
		}
		a.uiDo(func() {
			if a.docIndex(d) < 0 {
				finish(false)
				return
			}
			if err := a.saveDocument(d, path); err != nil {
				a.reportError("Save "+d.displayName(), err)
				finish(false)
				return
			}
			a.toast("Saved " + filepath.Base(path))
			finish(a.closeDocumentAfterPrompt(d))
		})
	})
}

// requestCloseDocumentThen closes d, calling done with whether it was closed.
// Clean tabs close immediately. A modified tab asks Save / Don't Save /
// Cancel when "Ask before closing unsaved files" is enabled (the default);
// with that setting off, closing a modified tab keeps the legacy behavior of
// backing it up to closed/ without prompting.
func (a *App) requestCloseDocumentThen(d *Document, done func(bool)) {
	if d == nil || a.docIndex(d) < 0 {
		if done != nil {
			done(false)
		}
		return
	}
	if !d.isDirty() {
		closed := a.closeDocumentTab(d, false)
		if done != nil {
			done(closed)
		}
		return
	}
	if !a.cfg.ConfirmOnClose {
		closed := a.closeDocumentWithoutSaving(d)
		if done != nil {
			done(closed)
		}
		return
	}
	a.promptCloseDirtyThen(d, done)
}

// requestCloseDocument closes d, prompting to save when it has unsaved
// changes and "Ask before closing unsaved files" is on.
func (a *App) requestCloseDocument(d *Document) {
	a.requestCloseDocumentThen(d, nil)
}

// requestCloseAppThen always allows the application to close without
// prompting: unsaved tabs are backed up by saveSessionOnClose and restored
// as modified tabs on the next start. Closing a tab inside the application
// goes through requestCloseDocumentThen instead.
func (a *App) requestCloseAppThen(done func(bool)) {
	if done != nil {
		done(true)
	}
}

// requestCloseAllThen closes every open tab in order. Each dirty tab is
// handled by requestCloseDocumentThen (save prompt by default); Cancel stops
// the sequence and reports false.
func (a *App) requestCloseAllThen(done func(bool)) {
	list := slices.Clone(a.docs.Peek())
	var next func(int)
	next = func(i int) {
		if i >= len(list) {
			if done != nil {
				done(true)
			}
			return
		}
		d := list[i]
		a.requestCloseDocumentThen(d, func(closed bool) {
			if !closed {
				if done != nil {
					done(false)
				}
				return
			}
			next(i + 1)
		})
	}
	next(0)
}

// docIndex returns d's current position in the open document list, or -1.
func (a *App) docIndex(d *Document) int {
	for i, x := range a.docs.Peek() {
		if x == d {
			return i
		}
	}
	return -1
}

// requestCloseDocumentsThen closes targets one at a time, asking about each
// dirty document's unsaved changes and stopping if the user cancels.
func (a *App) requestCloseDocumentsThen(targets []*Document, done func(bool)) {
	list := slices.Clone(targets)
	var next func(int)
	next = func(i int) {
		if i >= len(list) {
			if done != nil {
				done(true)
			}
			return
		}
		a.requestCloseDocumentThen(list[i], func(closed bool) {
			if !closed {
				if done != nil {
					done(false)
				}
				return
			}
			next(i + 1)
		})
	}
	next(0)
}

// closeTabsOtherThan closes every open tab except d.
func (a *App) closeTabsOtherThan(d *Document) {
	idx := a.docIndex(d)
	if idx < 0 {
		return
	}
	list := a.docs.Peek()
	targets := make([]*Document, 0, len(list)-1)
	for i, x := range list {
		if i != idx {
			targets = append(targets, x)
		}
	}
	a.requestCloseDocumentsThen(targets, nil)
}

// closeTabsLeftOf closes the tabs before d, nearest first.
func (a *App) closeTabsLeftOf(d *Document) {
	idx := a.docIndex(d)
	if idx <= 0 {
		return
	}
	list := a.docs.Peek()
	targets := make([]*Document, 0, idx)
	for i := idx - 1; i >= 0; i-- {
		targets = append(targets, list[i])
	}
	a.requestCloseDocumentsThen(targets, nil)
}

// closeTabsRightOf closes the tabs after d, nearest first.
func (a *App) closeTabsRightOf(d *Document) {
	idx := a.docIndex(d)
	list := a.docs.Peek()
	if idx < 0 || idx >= len(list)-1 {
		return
	}
	a.requestCloseDocumentsThen(slices.Clone(list[idx+1:]), nil)
}

// saveAll saves every modified document that has a path and reports the
// first failure.
func (a *App) saveAll() error {
	for _, d := range a.docs.Peek() {
		if d.isDirty() && d.Path != "" {
			if err := a.saveDocument(d, ""); err != nil {
				return fmt.Errorf("%s: %w", d.displayName(), err)
			}
		}
	}
	return nil
}

// applyEditorOptions copies the app's settings and d's per-document options
// onto d's editor state and redraws it.
func (a *App) applyEditorOptions(d *Document) {
	st := d.St
	cfg := a.cfg
	weight := 400
	if cfg.FontBold {
		weight = 700
	}
	st.Font = editor.Font{Family: cfg.FontFamily, Size: float32(cfg.FontSize) * float32(d.Zoom) / 100, Weight: weight, Italic: cfg.FontItalic}
	st.TabSize = cfg.TabSize
	if cfg.UseTabs {
		st.Indent = editor.IndentTabs
	} else {
		st.Indent = editor.IndentSpaces
	}
	st.SoftWrap = cfg.WordWrap
	st.WrapIndent = editor.WrapIndentNone
	if cfg.WrapIndent {
		st.WrapIndent = editor.WrapIndentSame
		if cfg.WrapIndentDeeper {
			st.WrapIndent = editor.WrapIndentDeeper
		}
	}
	st.LineNumbers = editor.LineNumbersOff
	if cfg.LineNumbers {
		st.LineNumbers = editor.LineNumbersOn
	}
	switch cfg.ShowWhitespace {
	case "all":
		st.Whitespace = editor.WhitespaceAll
	case "trailing":
		st.Whitespace = editor.WhitespaceTrailing
	case "none":
		st.Whitespace = editor.WhitespaceNone
	default:
		st.Whitespace = editor.WhitespaceSelection
	}
	st.NoActiveLine = !cfg.HighlightLine
	st.BracketColors = cfg.BracketColors
	st.NoAutoClose = !cfg.AutoBraces
	st.NoFolding = !cfg.Folding
	if cfg.WrapGuide > 0 {
		st.WrapGuides = []int{cfg.WrapGuide}
	} else {
		st.WrapGuides = nil
	}
	st.ReadOnly = d.ReadOnly
	st.DiffBase = d.Saved
	st.Theme = bowPadEditorThemeFor(cfg, d.Buf.Language())
	st.Bindings = a.editorBindings()
	// Ctrl + mouse wheel (Cmd + wheel on macOS) zooms the editor font instead
	// of scrolling; a plain wheel keeps scrolling normally.
	st.OnInput = func(ev editor.InputEvent) bool {
		if ev.Kind != editor.InputScroll || ev.Mods&ui.Cmd == 0 || ev.DY == 0 {
			return false
		}
		a.zoomByWheel(d, ev.DY)
		return true
	}
	if d.offEdit == nil {
		a.wireDocument(d)
	}
	st.Refresh()
	a.refreshGutter(d)
	a.checkSpelling(d)
}

// zoomByWheel changes d's zoom for a Ctrl+wheel notch: wheel up (negative DY)
// zooms in and wheel down (positive DY) zooms out, in 10% steps, scaled by how
// far one event scrolls (a standard notch is 40 DIPs).
func (a *App) zoomByWheel(d *Document, dy float32) {
	if d == nil || dy == 0 {
		return
	}
	steps := int(math.Round(math.Abs(float64(dy)) / 40))
	if steps < 1 {
		steps = 1
	}
	delta := 10 * steps
	if dy > 0 {
		delta = -delta
	}
	a.setZoom(d, d.Zoom+delta)
}

// applyAllOptions refreshes every open document after a settings change.
func (a *App) applyAllOptions() {
	for _, d := range a.docs.Peek() {
		a.applyEditorOptions(d)
	}
}

// refreshGutter updates the bookmark marks in the gutter and the navigation
// hints in the vertical scroll bar.
func (a *App) refreshGutter(d *Document) {
	if d == nil || d.St == nil {
		return
	}
	st := d.St
	lines := d.Buf.LineCount()
	marks := make([]editor.GutterMark, 0, len(d.Bookmarks))
	scroll := make([]editor.ScrollMark, 0, len(d.Bookmarks)+8)
	for _, line := range d.Bookmarks {
		if line < 0 || line >= lines {
			continue
		}
		marks = append(marks, editor.GutterMark{Line: line, Color: s.Palette.Accent, Icon: editor.GutterBookmark, Tooltip: "Bookmark"})
		scroll = append(scroll, editor.ScrollMark{Start: line, End: line + 1, Color: s.Palette.Accent})
	}
	bgs, markScroll := a.customMarkHighlights(d)
	// Token backgrounds from BowPad's literal per-language styles (for example
	// Diff ADDED/DELETED/HEADER) paint under custom-mark highlights (which are
	// appended after them, so they blend over the token background).
	bgs = append(bufferTokenBackgroundRanges(d.Buf, d.Buf.Language(), a.cfg), bgs...)
	scroll = append(scroll, markScroll...)
	slices.SortStableFunc(scroll, func(x, y editor.ScrollMark) int {
		if x.Start != y.Start {
			return x.Start - y.Start
		}
		return x.End - y.End
	})
	st.GutterMarkColumn = true
	st.GutterMarks = marks
	st.ScrollMarks = scroll
	st.TextBackgrounds = bgs
	st.GutterMarkHint = editor.GutterMark{Color: s.Palette.TextMuted, Icon: editor.GutterBookmark, Tooltip: "Click to add a bookmark"}
	st.Refresh()
}

// syncStatus is kept for callers that refresh derived chrome after a
// bookmark or title change; the status bar is bound to editor signals.
func (a *App) syncStatus() {}

// effectiveRootDir returns the folder shown in the file tree, which is the
// folder of the active document (empty for untitled documents).
func (a *App) effectiveRootDir() string {
	if r := a.rootDir.Peek(); r != "" {
		return r
	}
	if d := a.active.Peek(); d != nil && d.Path != "" {
		return filepath.Dir(d.Path)
	}
	return ""
}

// allSyntaxLanguageNames returns the names offered by language menus.
func allSyntaxLanguageNames() []string {
	return languageNames()
}
