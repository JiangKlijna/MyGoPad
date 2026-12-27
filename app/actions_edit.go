package app

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// runEditor executes an editor command on the active document.
func (a *App) runEditor(cmd editor.Command) bool {
	d := a.active.Peek()
	if d == nil {
		return false
	}
	return d.St.Run(cmd)
}

// undo/redo/cut/copy/paste/delete/selectAll operate on the active editor.
func (a *App) undo() { a.runEditor(editor.Undo) }
func (a *App) redo() { a.runEditor(editor.Redo) }

// cut and copySel record the text the editor put on the clipboard in the
// clipboard history. In the running app the native clipboard watcher also
// reports changes; captureClipboard deduplicates the entry.
func (a *App) cut() {
	if a.runEditor(editor.Cut) {
		a.captureClipboard(a.readClipboardText())
	}
}

func (a *App) copySel() {
	if a.runEditor(editor.Copy) {
		a.captureClipboard(a.readClipboardText())
	}
}

func (a *App) paste()     { a.runEditor(editor.Paste) }
func (a *App) deleteSel() { a.runEditor(editor.Delete) }
func (a *App) selectAll() { a.runEditor(editor.SelectAll) }

// findReplace opens the editor's find bar, with replace when replace is set.
func (a *App) findReplace(replace bool) {
	if replace {
		a.runEditor(editor.FindReplace)
	} else {
		a.runEditor(editor.Find)
	}
}

// findNext/findPrevious step through matches, opening the find bar when
// there is no query yet.
func (a *App) findNext()     { a.runEditor(editor.FindNext) }
func (a *App) findPrevious() { a.runEditor(editor.FindPrevious) }

// findSelectedNext/findSelectedPrevious search for the selected text.
func (a *App) findSelectedNext() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	if strings.TrimSpace(d.St.SelectedText()) != "" {
		d.St.Run(editor.UseSelectionForFind)
	}
	d.St.Run(editor.FindNext)
}

func (a *App) findSelectedPrevious() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	if strings.TrimSpace(d.St.SelectedText()) != "" {
		d.St.Run(editor.UseSelectionForFind)
	}
	d.St.Run(editor.FindPrevious)
}

// openFindFiles opens the Find in Files dialog with the current selection
// as the query when there is one.
func (a *App) openFindFiles() {
	if d := a.active.Peek(); d != nil {
		if sel := strings.TrimSpace(d.St.SelectedText()); sel != "" && !strings.ContainsAny(sel, "\r\n") {
			a.ffQuery.Set(sel)
		}
	}
	folder := a.effectiveRootDir()
	if folder != "" {
		a.ffFolder.Set(folder)
	}
	a.findFilesOpen.Set(true)
}

// openGotoLine shows the non-modal Go to Line bar. It stays open while the
// user edits text and can be refocused at any time.
func (a *App) openGotoLine() {
	if a.active.Peek() == nil {
		return
	}
	if a.gotoLineOpen.Peek() {
		a.gotoLineFocus.Set(a.gotoLineFocus.Peek() + 1)
		return
	}
	a.gotoLineText.Set("")
	a.gotoLineOpen.Set(true)
}

// applyGotoLineLive moves the active editor's caret as the Go to Line input
// changes. It accepts "line" or "line:column" and does not close the bar.
func (a *App) applyGotoLineLive() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	text := strings.TrimSpace(a.gotoLineText.Peek())
	if text == "" {
		return
	}
	linePart, colPart, hasCol := strings.Cut(text, ":")
	n, err := strconv.Atoi(strings.TrimSpace(linePart))
	if err != nil {
		return
	}
	col := 0
	if hasCol {
		colPart = strings.TrimSpace(colPart)
		if colPart == "" {
			return
		}
		c, err := strconv.Atoi(colPart)
		if err != nil {
			return
		}
		col = max(0, c-1)
	}
	line := max(0, min(n-1, d.Buf.LineCount()-1))
	col = min(col, len(d.Buf.Line(line)))
	cur := d.St.CursorPos()
	if cur.Line == line && cur.Col == col {
		return
	}
	d.pushCursor(d.St.Cursor())
	d.St.GoTo(editor.Pos{Line: line, Col: col})
	d.St.ScrollTo(line)
}

// openSymbols shows the symbol list for the active document.
func (a *App) openSymbols() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	syms := findSymbols(d)
	a.symbolsSig.Set(syms)
	a.symbolsOpen.Set(true)
	if len(syms) == 0 {
		a.toast("No symbols found in this document")
	}
}

// gotoSymbol moves the caret to sym in the active document.
func (a *App) gotoSymbol(sym symbolItem) {
	d := a.active.Peek()
	if d == nil {
		return
	}
	line := max(0, min(sym.Line, d.Buf.LineCount()-1))
	col := max(0, min(sym.Col, len(d.Buf.Line(line))))
	d.pushCursor(d.St.Cursor())
	d.St.GoTo(editor.Pos{Line: line, Col: col})
	d.St.ScrollTo(line)
	a.symbolsOpen.Set(false)
}

// gotoDefinition jumps to a definition of word in the active document: a
// line that declares word, else the first other occurrence of word.
func (a *App) gotoDefinition(d *Document, word string) {
	if d == nil || word == "" {
		return
	}
	w := regexp.QuoteMeta(word)
	decl := regexp.MustCompile(`(?m)^[^\n]*\b(?:func|function|def|class|struct|interface|enum|trait|fn|fun|type|const|let|var|sub|procedure)\b[^\n]*\b` + w + `\b`)
	snap := d.Buf.Snapshot()
	text := snap.String()
	cur := d.St.Cursor()
	// Prefer a declaration other than the one under the caret.
	for _, m := range decl.FindAllStringIndex(text, -1) {
		if cur >= m[0] && cur <= m[1] {
			continue
		}
		loc := regexp.MustCompile(`\b` + w + `\b`).FindStringIndex(text[m[0]:m[1]])
		if loc == nil {
			continue
		}
		off := m[0] + loc[0]
		d.pushCursor(cur)
		d.St.Select(off, off)
		d.St.ScrollTo(snap.LineOf(off))
		return
	}
	// Otherwise the first other occurrence.
	re := regexp.MustCompile(`\b` + w + `\b`)
	for _, loc := range re.FindAllStringIndex(text, -1) {
		if cur >= loc[0] && cur <= loc[1] {
			continue
		}
		d.pushCursor(cur)
		d.St.Select(loc[0], loc[0])
		d.St.ScrollTo(snap.LineOf(loc[0]))
		return
	}
	a.toast("No definition found for " + word)
}

// commentActive comments the selected or current lines.
func (a *App) commentActive() {
	if d := a.active.Peek(); d != nil {
		commentLines(d)
	}
}

// uncommentActive removes line comments from the selected or current lines.
func (a *App) uncommentActive() {
	if d := a.active.Peek(); d != nil {
		uncommentLines(d)
	}
}

// case actions convert the selection or word under the caret.
func (a *App) upperActive() { a.runEditor(editor.Uppercase) }
func (a *App) lowerActive() { a.runEditor(editor.Lowercase) }
func (a *App) titleActive() { a.runEditor(editor.TitleCase) }

// trimActive strips trailing whitespace from the document or selection.
func (a *App) trimActive() {
	if d := a.active.Peek(); d != nil {
		trimTrailingLines(d, true)
	}
}

// removeEmptyActive deletes empty lines from the document or selection.
func (a *App) removeEmptyActive() {
	if d := a.active.Peek(); d != nil {
		removeEmptyLines(d, false)
	}
}

// tabsToSpacesActive converts leading tabs to spaces in the whole document
// or selection, using the configured tab size.
func (a *App) tabsToSpacesActive() {
	if d := a.active.Peek(); d != nil {
		tabsToSpaces(d, a.cfg.TabSize)
	}
}

// spacesToTabsActive converts leading spaces to tabs in the whole document
// or selection, using the configured tab size.
func (a *App) spacesToTabsActive() {
	if d := a.active.Peek(); d != nil {
		spacesToTabs(d, a.cfg.TabSize)
	}
}

// openSortDialog shows the sort options dialog.
func (a *App) openSortDialog() {
	a.sortDesc.Set(false)
	a.sortCase.Set(false)
	a.sortNumeric.Set(false)
	a.sortOpen.Set(true)
}

// applySortActive sorts the active document's selected lines (or the whole
// document when nothing is selected) with the dialog's options.
func (a *App) applySortActive() {
	d := a.active.Peek()
	if d == nil {
		a.sortOpen.Set(false)
		return
	}
	hasSel := false
	for _, s := range d.St.Selections() {
		if s.Anchor != s.Head {
			hasSel = true
			break
		}
	}
	if !hasSel {
		// Sort the whole document: select all lines for the transform.
		end := d.Buf.Len()
		d.St.Select(0, end)
	}
	sortLinesBy(d, a.sortDesc.Peek(), a.sortCase.Peek(), a.sortNumeric.Peek())
	if !hasSel {
		d.St.SetSelections(editor.Selection{Anchor: 0, Head: 0})
	}
	a.sortOpen.Set(false)
}

// gotoBrace moves to the matching bracket.
func (a *App) gotoBrace() { a.runEditor(editor.MoveToBracket) }

// foldAtCursor folds or unfolds the block at the caret.
func (a *App) foldAtCursor() { a.runEditor(editor.ToggleFold) }
func (a *App) foldAll()      { a.runEditor(editor.FoldAll) }
func (a *App) unfoldAll()    { a.runEditor(editor.UnfoldAll) }

// foldLevel folds blocks up to nesting level n (1-9), as BowPad's Fold Level
// commands do.
func (a *App) foldLevel(n int) {
	if n < 1 || n > 9 {
		return
	}
	a.runEditor(editor.FoldLevel1 + editor.Command(n-1))
}

// setFolding turns the fold margin and folding commands on or off, remembers
// the choice and refreshes every open document.
func (a *App) setFolding(on bool) {
	next := a.cfg
	next.Folding = on
	a.setSettings(next)
	if on {
		a.toast("Folding on")
	} else {
		a.toast("Folding off")
	}
}

// editSelection selects every occurrence of the selection, adding a caret
// to each, as BowPad's Edit Selection command.
func (a *App) editSelection() { a.runEditor(editor.SelectAllMatches) }

// duplicateLine duplicates the current line below the caret.
func (a *App) duplicateLine() { a.runEditor(editor.DuplicateLinesDown) }

// toggleBookmark toggles a bookmark on the caret's line.
func (a *App) toggleBookmark() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	line := d.St.CursorPos().Line
	d.toggleBookmarkAt(line)
	a.refreshGutter(d)
}

// clearBookmarks removes every bookmark from the active document.
func (a *App) clearBookmarks() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	d.Bookmarks = nil
	a.refreshGutter(d)
}

// bookmarkJump moves to the next (dir 1) or previous (dir -1) bookmark,
// wrapping around. It returns whether a bookmark was found.
func (a *App) bookmarkJump(dir int) bool {
	d := a.active.Peek()
	if d == nil || len(d.Bookmarks) == 0 {
		a.toast("No bookmarks in this document")
		return false
	}
	line := d.St.CursorPos().Line
	// Drop bookmarks past the end of a shortened buffer.
	valid := d.Bookmarks[:0]
	for _, b := range d.Bookmarks {
		if b >= 0 && b < d.Buf.LineCount() {
			valid = append(valid, b)
		}
	}
	d.Bookmarks = valid
	if len(d.Bookmarks) == 0 {
		a.refreshGutter(d)
		a.toast("No bookmarks in this document")
		return false
	}
	target := -1
	if dir >= 0 {
		for _, b := range d.Bookmarks {
			if b > line {
				target = b
				break
			}
		}
		if target < 0 {
			target = d.Bookmarks[0]
		}
	} else {
		for i := len(d.Bookmarks) - 1; i >= 0; i-- {
			if d.Bookmarks[i] < line {
				target = d.Bookmarks[i]
				break
			}
		}
		if target < 0 {
			target = d.Bookmarks[len(d.Bookmarks)-1]
		}
	}
	d.pushCursor(d.St.Cursor())
	col := min(d.St.CursorPos().Col, len(d.Buf.Line(target)))
	d.St.GoTo(editor.Pos{Line: target, Col: col})
	d.St.ScrollTo(target)
	return true
}

func (a *App) bookmarkNext() { a.bookmarkJump(1) }
func (a *App) bookmarkPrev() { a.bookmarkJump(-1) }

// cursorPrevious/Next move through the caret's jump history.
func (a *App) cursorPrevious() {
	if d := a.active.Peek(); d != nil {
		if !d.prevCursor() {
			a.toast("No previous cursor position")
		}
	}
}

func (a *App) cursorNext() {
	if d := a.active.Peek(); d != nil {
		if !d.nextCursor() {
			a.toast("No next cursor position")
		}
	}
}

// headerSource opens the companion header or source file of the active
// document.
func (a *App) headerSource() {
	d := a.active.Peek()
	if d == nil || d.Path == "" {
		a.toast("Save the file first to switch between header and source")
		return
	}
	cands := headerSourceCandidates(d.Path)
	if len(cands) == 0 {
		a.toast("No corresponding header or source file found")
		return
	}
	if _, err := a.openPath(cands[0]); err != nil {
		a.reportError("Open "+filepath.Base(cands[0]), err)
	}
}

// summaryInfo returns the lines of text shown in the Document Summary
// dialog for the active document.
func (a *App) summaryInfo() []string {
	d := a.active.Peek()
	if d == nil {
		return nil
	}
	text := d.Buf.String()
	chars := len([]rune(text))
	words := len(strings.Fields(text))
	lines := d.Buf.LineCount()
	path := d.Path
	if path == "" {
		path = "(not saved yet)"
	}
	size := formatBytes(int64(len(text)))
	if d.Path != "" {
		if info, err := statFile(d.Path); err == nil {
			size = formatBytes(info.Size())
		}
	}
	ro := "No"
	if d.ReadOnly {
		ro = "Yes"
	}
	return []string{
		"Name: " + d.displayName(),
		"Path: " + path,
		"Encoding: " + d.Encoding,
		"Line endings: " + d.EOLSig.Peek(),
		"Language: " + languageName(d.Buf.Language()),
		"Lines: " + strconv.Itoa(lines),
		"Words: " + strconv.Itoa(words),
		"Characters: " + strconv.Itoa(chars),
		"Size: " + size,
		"Bookmarks: " + strconv.Itoa(len(d.Bookmarks)),
		"Read-only: " + ro,
		"Zoom: " + strconv.Itoa(d.Zoom) + "%",
		"Modified: " + map[bool]string{true: "Yes", false: "No"}[d.isDirty()],
	}
}

// cycleTab moves to the next tab (dir 1) or previous tab (dir -1).
func (a *App) cycleTab(dir int) {
	if dir >= 0 {
		a.nextDocument()
	} else {
		a.prevDocument()
	}
}
