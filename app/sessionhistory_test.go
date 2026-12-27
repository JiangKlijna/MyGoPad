package app

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// addNamedEdit applies one undoable edit named name on d.
func addNamedEdit(d *Document, name string, start, end int, text string) {
	d.Buf.Transact(func() {
		d.Buf.NameStep(name)
		d.Buf.EditWithLineEndings(editor.Edit{Start: start, End: end, Text: text})
	})
}

func TestSessionTextDiffLineEndings(t *testing.T) {
	cases := [][2]string{
		{"", "a"},
		{"a", ""},
		{"hello world", "hello brave world"},
		{"one\r\ntwo\nthree\r", "one\r\ntwo\nthree\r"},
		{"one\r\ntwo\nthree\r", "one\r\nTWO\nthree\r"},
		{"one\r\ntwo\nthree\r", "one\ntwo\nthree"},
		{"one\r\ntwo\nthree\r", "one\r\ntwo\nthree\r\nfour\r\n"},
		{"one\ntwo", "one\r\ntwo"},
		{"a\r\nb", "a\nbX"},
		{"a\r\nb", "a\rXb"},
		{"a\rb", "a\nb"},
		{"a\r\nb", "a\nb"},
		{"a\nb", "a\r\nb"},
		{"x\r\ny\r\n", "x\ny\ny\r\n"},
		{"日本語\r\nテスト", "日本語\nテスト!"},
		{"emoji 😀😀 end", "emoji 😀 end"},
		{"line1\nline2\nline3\nline4", "line1\nchanged2\nline3\nline4\nline5"},
	}
	for _, c := range cases {
		oldRaw, newRaw := c[0], c[1]
		edit, ok := diffRawText(oldRaw, newRaw)
		if oldRaw == newRaw {
			if ok {
				t.Errorf("diffRawText(%q, same) = %+v, want no edit", oldRaw, edit)
			}
			continue
		}
		if !ok {
			t.Errorf("diffRawText(%q, %q) returned no edit", oldRaw, newRaw)
			continue
		}
		if got, ok := applySessionEditForward(oldRaw, edit); !ok || got != newRaw {
			t.Errorf("forward %q -> %q with %+v = %q (%v), want %q", oldRaw, newRaw, edit, got, ok, newRaw)
		}
		if got, ok := applySessionEditBackward(newRaw, edit); !ok || got != oldRaw {
			t.Errorf("backward %q with %+v = %q (%v), want %q", newRaw, edit, got, ok, oldRaw)
		}
		buf := editor.NewBuffer(oldRaw)
		start := edit.Start
		end := start + len(normalizeRawText(edit.Old))
		buf.Transact(func() {
			buf.NameStep("step")
			buf.EditWithLineEndings(editor.Edit{Start: start, End: end, Text: edit.New})
		})
		if got := rawTextOfBuffer(buf); got != newRaw {
			t.Errorf("buffer replay %q -> %q with %+v = %q", oldRaw, newRaw, edit, got)
		}
		if buf.UndoName() != "step" {
			t.Errorf("undo name = %q, want step", buf.UndoName())
		}
		if !buf.Undo() || rawTextOfBuffer(buf) != oldRaw {
			t.Errorf("buffer undo %q -> %q gave %q", oldRaw, newRaw, rawTextOfBuffer(buf))
		}
		if !buf.Redo() || rawTextOfBuffer(buf) != newRaw {
			t.Errorf("buffer redo %q -> %q gave %q", oldRaw, newRaw, rawTextOfBuffer(buf))
		}
	}
}

func TestSessionHistoryRoundTripDirtyTab(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "hist.txt")
	const original = "one\r\ntwo\nthree\r\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := rawTextOfBuffer(d.Buf); got != original {
		t.Fatalf("initial raw text = %q, want %q", got, original)
	}
	// Four named undo steps, with mixed line endings and a redo branch left
	// by undoing the last step.
	addNamedEdit(d, "Append four", 14, 14, "four\n")
	addNamedEdit(d, "Replace two", 4, 7, "TWO")
	addNamedEdit(d, "Append five CRLF", 19, 19, "five\r\n")
	addNamedEdit(d, "Delete four", 14, 19, "")
	d.St.Run(editor.Undo) // undo "Delete four" -> redo branch holds it
	const currentRaw = "one\r\nTWO\nthree\r\nfour\nfive\r\n"
	const afterRedoRaw = "one\r\nTWO\nthree\r\nfive\r\n"
	if got := rawTextOfBuffer(d.Buf); got != currentRaw {
		t.Fatalf("current raw = %q, want %q", got, currentRaw)
	}
	if d.Buf.UndoName() != "Append five CRLF" || d.Buf.RedoName() != "Delete four" {
		t.Fatalf("before close undo=%q redo=%q", d.Buf.UndoName(), d.Buf.RedoName())
	}
	d.St.SetSelections(editor.Selection{Anchor: 0, Head: 3}, editor.Selection{Anchor: 9, Head: 9})
	savedSels := d.St.Selections()

	a.saveSessionOnClose()
	sess := loadSession(a.configDir)
	if len(sess.Entries) != 1 || sess.Entries[0].History == nil {
		t.Fatalf("session entries = %+v, want one with history", sess.Entries)
	}
	h := sess.Entries[0].History
	var undoNames, redoNames []string
	for _, s := range h.Undo {
		undoNames = append(undoNames, s.Name)
	}
	for _, s := range h.Redo {
		redoNames = append(redoNames, s.Name)
	}
	if len(undoNames) != 3 || undoNames[0] != "Append four" || undoNames[1] != "Replace two" || undoNames[2] != "Append five CRLF" {
		t.Fatalf("saved undo steps = %v", undoNames)
	}
	if len(redoNames) != 1 || redoNames[0] != "Delete four" {
		t.Fatalf("saved redo steps = %v", redoNames)
	}

	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 1 {
		t.Fatalf("restored docs = %d, want 1", len(docs))
	}
	rd := docs[0]
	if got := rawTextOfBuffer(rd.Buf); got != currentRaw {
		t.Fatalf("restored raw = %q, want %q", got, currentRaw)
	}
	if !rd.isDirty() || rd.Buf.Modified() == false {
		t.Errorf("restored dirty tab should be modified relative to disk")
	}
	if rd.Buf.UndoName() != "Append five CRLF" || rd.Buf.RedoName() != "Delete four" {
		t.Errorf("restored undo=%q redo=%q, want Append five CRLF / Delete four", rd.Buf.UndoName(), rd.Buf.RedoName())
	}
	gotSels := rd.St.Selections()
	if len(gotSels) != len(savedSels) || gotSels[0] != savedSels[0] || gotSels[1] != savedSels[1] {
		t.Errorf("restored selections = %+v, want %+v", gotSels, savedSels)
	}

	// Undo through the restored history to the disk baseline.
	undoRaw := []string{
		currentRaw,
		"one\r\nTWO\nthree\r\nfour\n",
		"one\r\ntwo\nthree\r\nfour\n",
		original,
	}
	undoNamesWant := []string{"Append five CRLF", "Replace two", "Append four"}
	for i := 1; i < len(undoRaw); i++ {
		if rd.Buf.UndoName() != undoNamesWant[i-1] {
			t.Errorf("undo %d name = %q, want %q", i, rd.Buf.UndoName(), undoNamesWant[i-1])
		}
		if !rd.St.Run(editor.Undo) {
			t.Fatalf("undo %d failed", i)
		}
		if got := rawTextOfBuffer(rd.Buf); got != undoRaw[i] {
			t.Errorf("after undo %d raw = %q, want %q", i, got, undoRaw[i])
		}
	}
	if rd.isDirty() {
		t.Errorf("undoing to disk baseline should leave the tab clean")
	}
	// Redo forward through the current state and the saved redo branch.
	redoRaw := []string{
		undoRaw[3],
		"one\r\ntwo\nthree\r\nfour\n",
		"one\r\nTWO\nthree\r\nfour\n",
		currentRaw,
		afterRedoRaw,
	}
	for i := 1; i < len(redoRaw); i++ {
		if !rd.St.Run(editor.Redo) {
			t.Fatalf("redo %d failed", i)
		}
		if got := rawTextOfBuffer(rd.Buf); got != redoRaw[i] {
			t.Errorf("after redo %d raw = %q, want %q", i, got, redoRaw[i])
		}
	}
	if rd.Buf.RedoName() != "" || rd.Buf.UndoName() != "Delete four" {
		t.Errorf("after redo all: undo=%q redo=%q", rd.Buf.UndoName(), rd.Buf.RedoName())
	}
}

func TestSessionHistoryRoundTripCleanTab(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "clean.txt")
	if err := os.WriteFile(path, []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	addNamedEdit(d, "Append one", 5, 5, "one\n")
	addNamedEdit(d, "Append two", 9, 9, "two\n")
	if err := a.saveDocument(d, ""); err != nil {
		t.Fatal(err)
	}
	if d.isDirty() {
		t.Fatalf("document should be clean after save")
	}
	a.saveSessionOnClose()
	sess := loadSession(a.configDir)
	if len(sess.Entries) != 1 || sess.Entries[0].Backup != "" || sess.Entries[0].History == nil {
		t.Fatalf("clean entry = %+v, want no backup and history present", sess.Entries)
	}
	if len(sess.Entries[0].History.Undo) != 2 {
		t.Errorf("clean history undo steps = %d, want 2", len(sess.Entries[0].History.Undo))
	}

	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 1 {
		t.Fatalf("restored docs = %d, want 1", len(docs))
	}
	rd := docs[0]
	if got := rawTextOfBuffer(rd.Buf); got != "base\none\ntwo\n" {
		t.Fatalf("restored clean raw = %q", got)
	}
	if rd.isDirty() {
		t.Errorf("restored clean tab should not be dirty")
	}
	if rd.Buf.UndoName() != "Append two" {
		t.Errorf("restored undo name = %q, want Append two", rd.Buf.UndoName())
	}
	if !rd.St.Run(editor.Undo) || rawTextOfBuffer(rd.Buf) != "base\none\n" {
		t.Fatalf("first undo gave %q", rawTextOfBuffer(rd.Buf))
	}
	if !rd.isDirty() {
		t.Errorf("undo past the saved text should make the tab dirty")
	}
	if !rd.St.Run(editor.Undo) || rawTextOfBuffer(rd.Buf) != "base\n" {
		t.Fatalf("second undo gave %q", rawTextOfBuffer(rd.Buf))
	}
	if !rd.St.Run(editor.Redo) || !rd.St.Run(editor.Redo) {
		t.Fatalf("redo failed")
	}
	if got := rawTextOfBuffer(rd.Buf); got != "base\none\ntwo\n" {
		t.Errorf("redo back = %q", got)
	}
	if rd.isDirty() {
		t.Errorf("redo back to saved text should leave the tab clean")
	}

	// If the file changes on disk while the app is closed, the stale history
	// is skipped and the newer disk content opens cleanly.
	a2 := newTestApp(t)
	d2, err := a2.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	addNamedEdit(d2, "Append three", 13, 13, "three\n")
	if err := a2.saveDocument(d2, ""); err != nil {
		t.Fatal(err)
	}
	a2.saveSessionOnClose()
	if err := os.WriteFile(path, []byte("external change\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := newTestAppAt(t, a2.configDir)
	c.initDocs(nil)
	cdocs := c.docs.Peek()
	if len(cdocs) != 1 {
		t.Fatalf("restored docs after external edit = %d, want 1", len(cdocs))
	}
	if got := rawTextOfBuffer(cdocs[0].Buf); got != "external change\n" {
		t.Errorf("external edit content = %q", got)
	}
	if cdocs[0].isDirty() || cdocs[0].Buf.CanUndo() {
		t.Errorf("stale history should be skipped: dirty=%v canUndo=%v", cdocs[0].isDirty(), cdocs[0].Buf.CanUndo())
	}
}

func TestSessionHistoryLineEndingOnlyStep(t *testing.T) {
	a := newTestApp(t)
	p := filepath.Join(t.TempDir(), "eol.txt")
	if err := os.WriteFile(p, []byte("a\r\nb\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(p)
	if err != nil {
		t.Fatal(err)
	}
	// Replace CRLF with LF via a transaction so it is an undoable step.
	addNamedEdit(d, "Convert EOL", 0, d.Buf.Len(), "a\nb\n")
	if got := rawTextOfBuffer(d.Buf); got != "a\nb\n" {
		t.Fatalf("after EOL step = %q", got)
	}
	a.saveSessionOnClose()
	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 1 || rawTextOfBuffer(docs[0].Buf) != "a\nb\n" {
		t.Fatalf("restored EOL doc = %+v", docs)
	}
	if !docs[0].St.Run(editor.Undo) || rawTextOfBuffer(docs[0].Buf) != "a\r\nb\r\n" {
		t.Errorf("undo EOL step gave %q, want CRLF", rawTextOfBuffer(docs[0].Buf))
	}
	if !docs[0].St.Run(editor.Redo) || rawTextOfBuffer(docs[0].Buf) != "a\nb\n" {
		t.Errorf("redo EOL step gave %q, want LF", rawTextOfBuffer(docs[0].Buf))
	}
}

func viewSessionSource(tag string) string {
	lines := []string{
		"func first() {",
		"    line1",
		"    line2",
		"    line3",
		"}",
		"",
		"func second() {",
		"    a",
		"    b",
		"    c",
		"}",
		"",
	}
	for i := 1; i <= 80; i++ {
		if i == 10 {
			lines = append(lines, fmt.Sprintf("// %s %03d %s", tag, i, strings.Repeat("x", 240)))
		} else {
			lines = append(lines, fmt.Sprintf("// %s line %03d", tag, i))
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func approx(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestSessionViewStateRoundTrip(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path1 := filepath.Join(dir, "view.go")
	path2 := filepath.Join(dir, "other.go")
	if err := os.WriteFile(path1, []byte(viewSessionSource("view")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path2, []byte(viewSessionSource("other")), 0o644); err != nil {
		t.Fatal(err)
	}
	d1, err := a.openPath(path1)
	if err != nil {
		t.Fatal(err)
	}
	// Give the first, later inactive tab undo history as well, so capturing
	// its history must not disturb its saved scroll position.
	addNamedEdit(d1, "Append note", d1.Buf.Len(), d1.Buf.Len(), "// note\n")
	if err := a.saveDocument(d1, ""); err != nil {
		t.Fatal(err)
	}
	d1.St.Fold(0)
	d1.St.Fold(6)
	if got := d1.St.Folded(); len(got) != 2 || got[0] != 0 || got[1] != 6 {
		t.Fatalf("doc1 folds = %v, want [0 6]", got)
	}
	snap1 := d1.Buf.Snapshot()
	sels1 := []editor.Selection{
		{Anchor: snap1.Offset(editor.Pos{Line: 13, Col: 4}), Head: snap1.Offset(editor.Pos{Line: 13, Col: 6})},
		{Anchor: snap1.Offset(editor.Pos{Line: 14, Col: 4}), Head: snap1.Offset(editor.Pos{Line: 14, Col: 4})},
	}
	d1.St.SetSelections(sels1...)

	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()
	tt.Frame()
	d1.St.SetScrollX(60)
	tt.Frame()
	d1.St.SetScrollY(260)
	tt.Frame()
	y1, x1 := d1.St.ScrollY(), d1.St.ScrollX()
	if y1 <= 0 {
		t.Fatalf("doc1 scroll Y = %v, want > 0 (viewport %v)", y1, d1.St.ViewportHeight())
	}

	d2, err := a.openPath(path2)
	if err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	d2.St.Fold(0)
	snap2 := d2.Buf.Snapshot()
	sels2 := []editor.Selection{
		{Anchor: snap2.Offset(editor.Pos{Line: 8, Col: 4}), Head: snap2.Offset(editor.Pos{Line: 8, Col: 5})},
	}
	d2.St.SetSelections(sels2...)
	d2.St.SetScrollX(30)
	tt.Frame()
	d2.St.SetScrollY(140)
	tt.Frame()
	y2, x2 := d2.St.ScrollY(), d2.St.ScrollX()
	savedSels1 := d1.St.Selections()
	savedSels2 := d2.St.Selections()

	a.saveSessionOnClose()
	sess := loadSession(a.configDir)
	if len(sess.Entries) != 2 {
		t.Fatalf("session entries = %d, want 2", len(sess.Entries))
	}
	e1, e2 := sess.Entries[0], sess.Entries[1]
	if len(e1.Folded) != 2 || e1.Folded[0] != 0 || e1.Folded[1] != 6 {
		t.Errorf("saved doc1 folded = %v", e1.Folded)
	}
	if len(e2.Folded) != 1 || e2.Folded[0] != 0 {
		t.Errorf("saved doc2 folded = %v", e2.Folded)
	}
	if !approx(e1.ScrollY, y1, 0.01) || !approx(float64(e1.ScrollX), float64(x1), 0.01) {
		t.Errorf("saved doc1 scroll = (%v,%v), want (%v,%v)", e1.ScrollY, e1.ScrollX, y1, x1)
	}
	if !approx(e2.ScrollY, y2, 0.01) || !approx(float64(e2.ScrollX), float64(x2), 0.01) {
		t.Errorf("saved doc2 scroll = (%v,%v), want (%v,%v)", e2.ScrollY, e2.ScrollX, y2, x2)
	}
	if len(e1.Selections) != 2 || len(e2.Selections) != 1 {
		t.Errorf("saved selections counts = %d, %d, want 2, 1", len(e1.Selections), len(e2.Selections))
	}

	b := newTestAppAt(t, a.configDir)
	b.initDocs(nil)
	docs := b.docs.Peek()
	if len(docs) != 2 {
		t.Fatalf("restored docs = %d, want 2", len(docs))
	}
	rd1, rd2 := docs[0], docs[1]
	if b.active.Peek() != rd2 {
		t.Errorf("restored active = %v, want other.go", b.active.Peek())
	}
	if got := rd1.St.Folded(); len(got) != 2 || got[0] != 0 || got[1] != 6 {
		t.Errorf("restored doc1 folds = %v", got)
	}
	if got := rd2.St.Folded(); len(got) != 1 || got[0] != 0 {
		t.Errorf("restored doc2 folds = %v", got)
	}
	gotSels1 := rd1.St.Selections()
	if len(gotSels1) != len(savedSels1) || gotSels1[0] != savedSels1[0] || gotSels1[1] != savedSels1[1] {
		t.Errorf("restored doc1 selections = %+v, want %+v", gotSels1, savedSels1)
	}
	gotSels2 := rd2.St.Selections()
	if len(gotSels2) != 1 || gotSels2[0] != savedSels2[0] {
		t.Errorf("restored doc2 selections = %+v, want %+v", gotSels2, savedSels2)
	}

	tt2 := ui.NewTester(b.view, 1360, 860)
	for i := 0; i < 3; i++ {
		tt2.Frame()
	}
	gy2, gx2 := rd2.St.ScrollY(), rd2.St.ScrollX()
	if expectedY := e2.ScrollY; !approx(gy2, expectedY, 1.5) {
		t.Errorf("restored active doc scroll Y = %v, want ~%v", gy2, expectedY)
	}
	if expectedX := float64(e2.ScrollX); !approx(float64(gx2), expectedX, 1.5) {
		t.Errorf("restored active doc scroll X = %v, want ~%v", gx2, expectedX)
	}

	// The inactive tab keeps its own pending scroll and applies it when shown.
	b.activateDocument(rd1)
	for i := 0; i < 3; i++ {
		tt2.Frame()
	}
	gy1, gx1 := rd1.St.ScrollY(), rd1.St.ScrollX()
	if expectedY := e1.ScrollY; !approx(gy1, expectedY, 1.5) {
		t.Errorf("restored inactive doc scroll Y = %v, want ~%v", gy1, expectedY)
	}
	if expectedX := float64(e1.ScrollX); !approx(float64(gx1), expectedX, 1.5) {
		t.Errorf("restored inactive doc scroll X = %v, want ~%v", gx1, expectedX)
	}
	if got := rd1.St.Folded(); len(got) != 2 || got[0] != 0 || got[1] != 6 {
		t.Errorf("doc1 folds after activating = %v", got)
	}
}
