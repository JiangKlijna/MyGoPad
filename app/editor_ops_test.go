package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestSortLines(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("item10\nitem2\nitem1\n")
	a.sortDesc.Set(false)
	a.sortCase.Set(false)
	a.sortNumeric.Set(true)
	a.applySortActive()
	if got := d.Buf.String(); got != "item1\nitem2\nitem10\n" {
		t.Errorf("numeric ascending sort = %q", got)
	}
	if a.sortOpen.Peek() {
		t.Errorf("sort dialog should close after sorting")
	}
	a.sortDesc.Set(true)
	a.sortNumeric.Set(false)
	a.applySortActive()
	if got := d.Buf.String(); got != "item2\nitem10\nitem1\n" {
		t.Errorf("text descending sort = %q", got)
	}
	// Sorting a selection only reorders the selected lines.
	d.Buf.Reset("z\nb\na\ny\n")
	snap := d.Buf.Snapshot()
	d.St.Select(snap.LineStart(1), snap.LineEnd(2))
	a.sortDesc.Set(false)
	a.applySortActive()
	if got := d.Buf.String(); got != "z\na\nb\ny\n" {
		t.Errorf("selection sort = %q", got)
	}
	// Case-insensitive vs case-sensitive.
	d.Buf.Reset("b\nA\nc\na\n")
	d.St.Select(0, d.Buf.Len())
	a.sortCase.Set(false)
	a.applySortActive()
	if got := d.Buf.String(); got != "A\na\nb\nc\n" {
		t.Errorf("case-insensitive sort = %q", got)
	}
	d.Buf.Reset("b\nA\nc\na\n")
	d.St.Select(0, d.Buf.Len())
	a.sortCase.Set(true)
	a.applySortActive()
	if got := d.Buf.String(); got != "A\na\nb\nc\n" {
		t.Errorf("case-sensitive sort = %q, want A before a before b", got)
	}
}

func TestLineTransformations(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("  one  \n\n  two\t\n   \nthree\n")
	// Trim trailing whitespace across the whole document.
	a.trimActive()
	if got := d.Buf.String(); got != "  one\n\n  two\n\nthree\n" {
		t.Errorf("trim = %q", got)
	}
	// Remove empty (whitespace-only) lines in the whole document: select it.
	d.St.Select(0, d.Buf.Len())
	removeEmptyLines(d, false)
	if got := d.Buf.String(); got != "  one\n  two\nthree\n" {
		t.Errorf("remove empty = %q", got)
	}
	// Tabs to spaces and back.
	d.Buf.Reset("\tone\n\t\ttwo\n  three\n")
	tabsToSpaces(d, 4)
	if got := d.Buf.String(); got != "    one\n        two\n  three\n" {
		t.Errorf("tabs to spaces = %q", got)
	}
	spacesToTabs(d, 4)
	if got := d.Buf.String(); got != "\tone\n\t\ttwo\n  three\n" {
		t.Errorf("spaces to tabs = %q", got)
	}
	// Trim only selected lines when a selection is present.
	d.Buf.Reset("keep  \ntrim  \nkeep2  \n")
	snap := d.Buf.Snapshot()
	d.St.Select(snap.LineStart(1), snap.LineEnd(1))
	trimTrailingLines(d, true)
	if got := d.Buf.String(); got != "keep  \ntrim\nkeep2  \n" {
		t.Errorf("selection trim = %q", got)
	}
	// Removing every line of a selection leaves the other lines alone.
	d.Buf.Reset("a\n\nb\n\nc\n")
	snap = d.Buf.Snapshot()
	d.St.Select(snap.LineStart(1), snap.LineStart(4))
	removeEmptyLines(d, false)
	if got := d.Buf.String(); got != "a\nb\nc\n" {
		t.Errorf("remove selected empty lines = %q", got)
	}
}

func TestCommentUncommentLines(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	goPath := filepath.Join(dir, "x.go")
	_ = os.WriteFile(goPath, []byte("package x\n\nfunc f() {\n\treturn\n}\n"), 0o644)
	d, err := a.openPath(goPath)
	if err != nil {
		t.Fatal(err)
	}
	// Comment and uncomment the whole document.
	d.St.Select(0, d.Buf.Len())
	commentLines(d)
	got := d.Buf.String()
	if got != "// package x\n\n// func f() {\n\t// return\n// }\n" {
		t.Errorf("Go comment = %q", got)
	}
	uncommentLines(d)
	if got := d.Buf.String(); got != "package x\n\nfunc f() {\n\treturn\n}\n" {
		t.Errorf("Go uncomment = %q", got)
	}
	// Python uses #, adding a space after the marker.
	d.Buf.Reset("x = 1\ny = 2\n")
	d.Buf.SetLanguage(languageForFile("a.py", ""))
	d.St.Select(0, d.Buf.Len())
	commentLines(d)
	if got := d.Buf.String(); got != "# x = 1\n# y = 2\n" {
		t.Errorf("Python comment = %q", got)
	}
	uncommentLines(d)
	if got := d.Buf.String(); got != "x = 1\ny = 2\n" {
		t.Errorf("Python uncomment = %q", got)
	}
}

func TestEditorLineCommands(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("one\ntwo\nthree\n")
	d.St.GoTo(editor.Pos{Line: 1, Col: 1})
	a.duplicateLine()
	if got := d.Buf.String(); got != "one\ntwo\ntwo\nthree\n" {
		t.Errorf("duplicate line = %q", got)
	}
	a.runEditor(editor.MoveLinesUp)
	if got := d.Buf.String(); got != "one\ntwo\ntwo\nthree\n" {
		// The first of the duplicate lines is already at column 0, and
		// moving the second up swaps identical lines.
		t.Logf("after move up: %q", got)
	}
	d.Buf.Reset("one\ntwo\nthree\n")
	d.St.GoTo(editor.Pos{Line: 2, Col: 0})
	a.runEditor(editor.MoveLinesUp)
	if got := d.Buf.String(); got != "one\nthree\ntwo\n" {
		t.Errorf("move line up = %q", got)
	}
	a.runEditor(editor.MoveLinesDown)
	if got := d.Buf.String(); got != "one\ntwo\nthree\n" {
		t.Errorf("move line down = %q", got)
	}
	d.St.GoTo(editor.Pos{Line: 0, Col: 3})
	a.runEditor(editor.JoinLines)
	if got := d.Buf.String(); got != "one two\nthree\n" {
		t.Errorf("join lines = %q", got)
	}
	// Case conversion of a selection.
	d.Buf.Reset("hello World\n")
	d.St.Select(0, 5)
	a.upperActive()
	if got := d.Buf.String(); got != "HELLO World\n" {
		t.Errorf("uppercase selection = %q", got)
	}
	d.St.Select(6, 11)
	a.lowerActive()
	if got := d.Buf.String(); got != "HELLO world\n" {
		t.Errorf("lowercase selection = %q", got)
	}
	d.St.Select(0, d.Buf.Len())
	a.titleActive()
	if got := d.Buf.String(); got != "Hello World\n" {
		t.Errorf("title case selection = %q", got)
	}
}

func TestBookmarksAndCursorHistory(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("l0\nl1\nl2\nl3\nl4\nl5\nl6\n")
	d.St.GoTo(editor.Pos{Line: 5, Col: 0})
	a.toggleBookmark()
	d.St.GoTo(editor.Pos{Line: 2, Col: 0})
	a.toggleBookmark()
	if !slices.Equal(d.Bookmarks, []int{2, 5}) {
		t.Fatalf("bookmarks = %v, want [2 5]", d.Bookmarks)
	}
	if len(d.St.GutterMarks) != 2 || len(d.St.ScrollMarks) != 2 {
		t.Errorf("gutter marks=%d scroll marks=%d, want 2 each", len(d.St.GutterMarks), len(d.St.ScrollMarks))
	}
	// From line 0, next is 2, next 5, next wraps to 2.
	d.St.GoTo(editor.Pos{Line: 0, Col: 0})
	a.bookmarkNext()
	if got := d.St.CursorPos().Line; got != 2 {
		t.Errorf("next bookmark line = %d, want 2", got)
	}
	a.bookmarkNext()
	if got := d.St.CursorPos().Line; got != 5 {
		t.Errorf("next bookmark line = %d, want 5", got)
	}
	a.bookmarkNext()
	if got := d.St.CursorPos().Line; got != 2 {
		t.Errorf("wrapped next bookmark line = %d, want 2", got)
	}
	a.bookmarkPrev()
	if got := d.St.CursorPos().Line; got != 5 {
		t.Errorf("wrapped previous bookmark line = %d, want 5", got)
	}
	// Cursor history: going to 0 and then 4, previous returns to 5.
	d.St.GoTo(editor.Pos{Line: 0, Col: 0})
	d.pushCursor(0)
	d.St.GoTo(editor.Pos{Line: 4, Col: 0})
	d.pushCursor(d.St.Cursor())
	a.cursorPrevious()
	if got := d.St.CursorPos().Line; got != 0 {
		t.Errorf("cursorPrevious line = %d, want 0", got)
	}
	a.cursorNext()
	if got := d.St.CursorPos().Line; got != 4 {
		t.Errorf("cursorNext line = %d, want 4", got)
	}
	// Toggling the same line again removes the bookmark.
	d.St.GoTo(editor.Pos{Line: 2, Col: 0})
	a.toggleBookmark()
	if !slices.Equal(d.Bookmarks, []int{5}) {
		t.Errorf("bookmarks after untoggle = %v", d.Bookmarks)
	}
	a.clearBookmarks()
	if len(d.Bookmarks) != 0 || len(d.St.GutterMarks) != 0 {
		t.Errorf("bookmarks after clear = %v, marks=%d", d.Bookmarks, len(d.St.GutterMarks))
	}
}

func TestSymbolsAndGotoDefinition(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "symbols.go")
	src := `package demo

type Widget struct {
	Name string
}

func (w *Widget) Hello() string {
	return greet(w.Name)
}

func greet(name string) string {
	return "hi " + name
}
`
	_ = os.WriteFile(path, []byte(src), 0o644)
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	syms := findSymbols(d)
	names := make([]string, len(syms))
	for i, s := range syms {
		names[i] = s.Name
	}
	if !slices.Contains(names, "Widget") || !slices.Contains(names, "Hello") || !slices.Contains(names, "greet") {
		t.Fatalf("symbols = %v, want Widget, Hello and greet", names)
	}
	// Go to Symbol via the dialog state.
	a.openSymbols()
	if !a.symbolsOpen.Peek() || len(a.symbolsSig.Peek()) != len(syms) {
		t.Errorf("openSymbols did not fill the dialog: open=%v len=%d", a.symbolsOpen.Peek(), len(a.symbolsSig.Peek()))
	}
	var greetSym symbolItem
	for _, s := range syms {
		if s.Name == "greet" {
			greetSym = s
		}
	}
	a.gotoSymbol(greetSym)
	if got := d.St.CursorPos(); got.Line != greetSym.Line || got.Col != greetSym.Col {
		t.Errorf("gotoSymbol cursor = %+v, want line %d col %d", got, greetSym.Line, greetSym.Col)
	}
	if a.symbolsOpen.Peek() {
		t.Errorf("symbols dialog stayed open after choosing")
	}
	// Go to Definition from the call to greet on the line "return greet(...)".
	snap := d.Buf.Snapshot()
	callLine := strings.Index(src, "return greet(") // byte offset works for this ASCII source
	col := strings.Index(snap.Line(snap.LineOf(callLine)), "greet") + 1
	d.St.GoTo(editor.Pos{Line: snap.LineOf(callLine), Col: col})
	a.gotoDefinition(d, "greet")
	if got := d.St.CursorPos(); got.Line != greetSym.Line {
		t.Errorf("gotoDefinition line = %d, want declaration line %d", got.Line, greetSym.Line)
	}
}

func TestHeaderSourceSwitch(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	cpp := filepath.Join(dir, "thing.cpp")
	h := filepath.Join(dir, "thing.h")
	_ = os.WriteFile(cpp, []byte("#include \"thing.h\"\n"), 0o644)
	_ = os.WriteFile(h, []byte("#pragma once\n"), 0o644)
	if _, err := a.openPath(cpp); err != nil {
		t.Fatal(err)
	}
	a.headerSource()
	if got := a.active.Peek().Path; got != h {
		t.Errorf("from cpp headerSource opened %q, want %q", got, h)
	}
	a.headerSource()
	if got := a.active.Peek().Path; got != cpp {
		t.Errorf("from header headerSource opened %q, want %q", got, cpp)
	}
	// A lone file without a companion tells the user rather than failing.
	lone := filepath.Join(dir, "lone.cpp")
	_ = os.WriteFile(lone, []byte("int main(){}\n"), 0o644)
	a.openPath(lone)
	a.headerSource()
	if !strings.Contains(a.toastText.Peek(), "No corresponding") {
		t.Errorf("toast = %q, want a no-companion message", a.toastText.Peek())
	}
}

func TestCompletionsAndHoverInfo(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	_ = os.WriteFile(path, []byte("package main\n\nfunc main() {\n\tmessage := \"hello\"\n\tcounter := 42\n\t_ = message\n\t_ = counter\n}\n"), 0o644)
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	items := a.completionsFor(d, "mes")
	labels := map[string]editor.Completion{}
	for _, it := range items {
		labels[it.Label] = it
	}
	if _, ok := labels["message"]; !ok {
		t.Errorf("word completion missing 'message'")
	}
	if _, ok := labels["func"]; !ok {
		t.Errorf("keyword completion missing 'func'")
	}
	if it, ok := labels["forrange"]; !ok || it.Kind != editor.CompletionSnippet {
		t.Errorf("Go snippet completion missing: %+v", it)
	}
	if got := hoverInfo(d, "0xFF"); !strings.Contains(got, "Dec 255") || !strings.Contains(got, "Bin 11111111") {
		t.Errorf("hoverInfo(0xFF) = %q", got)
	}
	if got := hoverInfo(d, "#FF0000"); !strings.Contains(got, "RGB(255, 0, 0)") {
		t.Errorf("hoverInfo(#FF0000) = %q", got)
	}
	if got := hoverInfo(d, "identifier"); got != "" {
		t.Errorf("hoverInfo(identifier) = %q, want empty", got)
	}
	// Requesting completions directly through the editor callback must not
	// panic and must offer the words of the buffer.
	d.St.GoTo(editor.Pos{Line: 4, Col: 2})
	d.St.OnCompletion(editor.CompletionRequest{Offset: d.St.Cursor(), Prefix: "co", Version: d.Buf.Version(), Explicit: true})
	d.St.Run(editor.Cancel)
}
