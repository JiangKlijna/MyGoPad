package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSearchFolderOptions(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "a.txt"), "Needle here\nnothing\nneedle again\n")
	writeTestFile(t, filepath.Join(dir, "sub", "b.txt"), "a needle in a haystack\nNEEDLE at start\n")
	writeTestFile(t, filepath.Join(dir, "bin.dat"), "needle\x00binary needle\n")
	writeTestFile(t, filepath.Join(dir, "chinese.txt"), "中文 needle 测试\n")

	// Case-insensitive, literal, subfolders included, binaries skipped.
	res, summary, err := searchFolder(dir, "needle", false, false, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 5 {
		t.Fatalf("found %d matches, want 5: %+v (summary %q)", len(res), res, summary)
	}
	if !strings.Contains(summary, "5 matches in 3 files") {
		t.Errorf("summary = %q", summary)
	}
	for _, r := range res {
		if filepath.Base(r.Path) == "bin.dat" {
			t.Errorf("binary file was searched: %+v", r)
		}
	}
	// Case-sensitive: "Needle", "NEEDLE" and "needles" do not match.
	res, _, _ = searchFolder(dir, "needle", true, false, false, true)
	if len(res) != 3 {
		t.Errorf("case-sensitive matches = %d, want 3: %+v", len(res), res)
	}
	// Whole word (case-insensitive): "needles" would not match; add one.
	writeTestFile(t, filepath.Join(dir, "words.txt"), "needles\nneedle\n")
	res, _, _ = searchFolder(dir, "needle", false, true, false, true)
	for _, r := range res {
		if strings.Contains(r.Text, "needles") {
			t.Errorf("whole-word search matched %q", r.Text)
		}
	}
	// Regular expression with a capture and an alternation.
	res, _, err = searchFolder(dir, `(?i)(haystack|start)`, false, false, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 {
		t.Errorf("regex matches = %d, want 2: %+v", len(res), res)
	}
	if _, _, err := searchFolder(dir, "(", false, false, true, true); err == nil {
		t.Errorf("invalid regexp should fail")
	}
	if _, _, err := searchFolder(dir, "", false, false, false, true); err == nil {
		t.Errorf("empty query should fail")
	}
	// Without subfolders, only files directly in dir are searched.
	res, _, _ = searchFolder(dir, "haystack", false, false, false, false)
	if len(res) != 0 {
		t.Errorf("subfolder search ran without Include subfolders: %+v", res)
	}
	// Results carry the zero-based line and byte column.
	res, _, _ = searchFolder(dir, "needle again", false, false, false, true)
	if len(res) != 1 || res[0].Line != 2 || res[0].Col != 0 || res[0].Text != "needle again" {
		t.Errorf("line/column result = %+v", res)
	}
}

func TestSearchDocuments(t *testing.T) {
	a := newTestApp(t)
	d1 := a.newUntitled()
	d1.Buf.Reset("first needle\nsecond\n")
	d2 := a.newUntitled()
	d2.Buf.Reset("another line\nNEEDLE here\n")
	res, summary, err := searchDocuments([]*Document{d1, d2}, "needle", false, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || !strings.Contains(summary, "2 matches in 2 open tabs") {
		t.Fatalf("res=%+v summary=%q", res, summary)
	}
	if res[0].DocID != d1.ID || res[0].Line != 0 || res[1].DocID != d2.ID || res[1].Line != 1 {
		t.Errorf("unexpected results: %+v", res)
	}
}

func TestOpenSearchResultFromDialog(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "found.txt")
	writeTestFile(t, path, "one\ntwo\nneedle here\nfour\n")
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Find in Files"); err != nil {
		t.Fatalf("open Find in Files: %v", err)
	}
	if !tt.HasText("Search a folder or the open tabs") {
		t.Fatalf("dialog did not open: %q", tt.Texts())
	}
	a.ffQuery.Set("needle")
	a.ffFolder.Set(dir)
	if err := tt.Click("Find in Folder"); err != nil {
		t.Fatalf("click Find in Folder: %v", err)
	}
	if !tt.HasText("1 matches in 1 files") {
		t.Fatalf("search summary missing: %q", tt.Texts())
	}
	label := findFilesResultLabel(searchResult{Path: path, Line: 2, Text: "needle here"})
	if err := tt.Click(label); err != nil {
		t.Fatalf("click result %q: %v", label, err)
	}
	if a.findFilesOpen.Peek() {
		t.Errorf("Find in Files dialog stayed open after opening a result")
	}
	d := a.active.Peek()
	if d == nil || d.Path != path {
		t.Fatalf("result did not open the file: %+v", d)
	}
	if got := d.St.CursorPos(); got.Line != 2 || got.Col != 0 {
		t.Errorf("cursor after opening result = %+v, want line 2 col 0", got)
	}
}

func TestReplaceInFolder(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "a.txt"), "foo Foo foo\nbar\n")
	writeTestFile(t, filepath.Join(dir, "sub", "b.txt"), "foo in sub\n")
	// A UTF-16 LE file with CRLF endings keeps its encoding and endings.
	utf16Path := filepath.Join(dir, "wide.txt")
	raw, _ := encodeWithEncoding("foo wide\r\nsecond\r\n", EncUTF16LE)
	if err := os.WriteFile(utf16Path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	files, n, err := replaceFolder(dir, "foo", "baz", false, false, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if files != 3 || n != 5 {
		t.Errorf("literal replace: files=%d count=%d, want 3 and 5", files, n)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "a.txt"))
	if string(got) != "baz baz baz\nbar\n" {
		t.Errorf("a.txt = %q", got)
	}
	got, _ = os.ReadFile(filepath.Join(dir, "sub", "b.txt"))
	if string(got) != "baz in sub\n" {
		t.Errorf("b.txt = %q", got)
	}
	wide, _ := os.ReadFile(utf16Path)
	if !strings.HasPrefix(string(wide[:2]), "\xff\xfe") {
		t.Errorf("UTF-16 BOM lost")
	}
	text, _ := decodeWithEncoding(wide, EncUTF16LE)
	if text != "baz wide\r\nsecond\r\n" {
		t.Errorf("UTF-16 file = %q", text)
	}
	// Case-sensitive and subfolder toggle.
	writeTestFile(t, filepath.Join(dir, "case.txt"), "Baz baz BAZ\n")
	files, n, err = replaceFolder(dir, "baz", "qux", true, false, false, false)
	if err != nil {
		t.Fatal(err)
	}
	// The earlier replacement left lowercase "baz" in a.txt, b.txt and
	// wide.txt; without subfolders b.txt is skipped.
	if files != 3 || n != 5 {
		t.Errorf("case-sensitive replace: files=%d count=%d, want 3 and 5", files, n)
	}
	got, _ = os.ReadFile(filepath.Join(dir, "case.txt"))
	if string(got) != "Baz qux BAZ\n" {
		t.Errorf("case.txt = %q", got)
	}
	// Regular expressions can reorder text with capture groups.
	writeTestFile(t, filepath.Join(dir, "names.txt"), "Doe, John\nSmith, Jane\n")
	files, n, err = replaceFolder(dir, `(\w+), (\w+)`, "$2 $1", false, false, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if files != 1 || n != 2 {
		t.Errorf("regex replace: files=%d count=%d, want 1 and 2", files, n)
	}
	got, _ = os.ReadFile(filepath.Join(dir, "names.txt"))
	if string(got) != "John Doe\nJane Smith\n" {
		t.Errorf("names.txt = %q", got)
	}
	// Replacing with a literal string does not expand $1. Use a fresh folder
	// so other files with an "x" in them do not take part.
	litDir := t.TempDir()
	writeTestFile(t, filepath.Join(litDir, "literal.txt"), "x\n")
	files, n, err = replaceFolder(litDir, "x", "$1", false, false, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if files != 1 || n != 1 {
		t.Fatalf("literal replace: files=%d count=%d, want 1 and 1", files, n)
	}
	got, _ = os.ReadFile(filepath.Join(litDir, "literal.txt"))
	if string(got) != "$1\n" {
		t.Errorf("literal replacement expanded $1: %q", got)
	}
	// Nothing to replace.
	if _, _, err := replaceFolder(dir, "zzz-not-there", "y", false, false, false, true); err != nil {
		t.Errorf("no-match replace returned error: %v", err)
	}
	if _, _, err := replaceFolder(dir, "(", "y", false, false, true, true); err == nil {
		t.Errorf("invalid regexp should fail")
	}
}

func TestReplaceInOpenTabsAndUndo(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("foo one foo\ntwo\n")
	ro := a.newUntitled()
	ro.Buf.Reset("foo read-only\n")
	a.setReadOnly(ro, true)
	files, n, err := replaceDocuments([]*Document{d, ro}, "foo", "bar", false, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if files != 1 || n != 2 {
		t.Errorf("replace docs: files=%d count=%d, want 1 and 2", files, n)
	}
	if got := d.Buf.String(); got != "bar one bar\ntwo\n" {
		t.Errorf("document = %q", got)
	}
	if got := ro.Buf.String(); got != "foo read-only\n" {
		t.Errorf("read-only document was changed: %q", got)
	}
	if !d.isDirty() {
		t.Errorf("replace did not mark the document dirty")
	}
	// The replacement is one undo step.
	if !d.Buf.Undo() {
		t.Fatalf("undo after replace failed")
	}
	if got := d.Buf.String(); got != "foo one foo\ntwo\n" {
		t.Errorf("after undo = %q", got)
	}
	// Regex replacement with captures through replaceDocuments.
	d.Buf.Reset("a=1, b=2\n")
	files, n, _ = replaceDocuments([]*Document{d}, `(\w)=(\d)`, "$2:$1", false, false, true)
	if files != 1 || n != 2 {
		t.Errorf("regex replace docs: files=%d count=%d", files, n)
	}
	if got := d.Buf.String(); got != "1:a, 2:b\n" {
		t.Errorf("regex replaced = %q", got)
	}
}

func TestReplaceInOpenTabsFromDialog(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("cat dog cat\n")
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Find in Files"); err != nil {
		t.Fatal(err)
	}
	a.ffQuery.Set("cat")
	a.ffReplace.Set("bird")
	if err := tt.Click("Replace in Open Tabs"); err != nil {
		t.Fatalf("click Replace in Open Tabs: %v", err)
	}
	if got := d.Buf.String(); got != "bird dog bird\n" {
		t.Errorf("document after replace = %q", got)
	}
	if !tt.HasText("Replaced 2 occurrences in 1 open tabs") {
		t.Errorf("replace summary missing: %q", tt.Texts())
	}
}

func TestFindInOpenTabsFromDialog(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("alpha\nbeta target\ngamma\n")
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Find in Files"); err != nil {
		t.Fatal(err)
	}
	a.ffQuery.Set("target")
	if err := tt.Click("Search Open Tabs"); err != nil {
		t.Fatalf("click Search Open Tabs: %v", err)
	}
	if !tt.HasText("1 matches in 1 open tabs") {
		t.Fatalf("open-tab summary missing: %q", tt.Texts())
	}
	// Open another document so the search result must switch back to d.
	a.newUntitled()
	tt.Frame()
	label := findFilesResultLabel(searchResult{DocID: d.ID, Line: 1, Text: "beta target"})
	if err := tt.Click(label); err != nil {
		t.Fatalf("click open-tab result %q: %v", label, err)
	}
	if a.active.Peek() != d {
		t.Errorf("result did not activate the source document")
	}
	if got := d.St.CursorPos().Line; got != 1 {
		t.Errorf("cursor line = %d, want 1", got)
	}
	// Search options are honored: a whole-word query does not match a
	// substring.
	a.openFindFiles()
	a.ffQuery.Set("targ")
	a.ffWord.Set(true)
	a.startFindInOpenTabs()
	if got := a.ffSummary.Peek(); !strings.Contains(got, "No matches") {
		t.Errorf("whole-word search summary = %q, want no matches", got)
	}
}
