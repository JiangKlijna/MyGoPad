package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestClipboardHistoryCaptureOrderAndLabels(t *testing.T) {
	a := newTestApp(t)
	a.captureClipboard("first")
	a.captureClipboard(" \n\t ")
	a.captureClipboard("second\r\nline")
	a.captureClipboard("first")
	want := []string{"first", "second\r\nline"}
	if !slices.Equal(a.clipboardHistory, want) {
		t.Fatalf("history = %q, want %q", a.clipboardHistory, want)
	}
	if got := a.clipboardHistorySig.Peek(); !slices.Equal(got, want) {
		t.Errorf("history signal = %q, want %q", got, want)
	}

	// The list holds at most 20 entries, newest first.
	for i := 0; i < 25; i++ {
		a.captureClipboard(fmt.Sprintf("item-%02d", i))
	}
	if len(a.clipboardHistory) != clipboardHistoryMax {
		t.Fatalf("history length = %d, want %d", len(a.clipboardHistory), clipboardHistoryMax)
	}
	if a.clipboardHistory[0] != "item-24" || a.clipboardHistory[len(a.clipboardHistory)-1] != "item-05" {
		t.Errorf("history endpoints = %q .. %q", a.clipboardHistory[0], a.clipboardHistory[len(a.clipboardHistory)-1])
	}
	// Re-capturing an existing entry moves it to the front without duplicating.
	a.captureClipboard("item-10")
	if len(a.clipboardHistory) != clipboardHistoryMax || a.clipboardHistory[0] != "item-10" {
		t.Errorf("after re-capture: len=%d first=%q", len(a.clipboardHistory), a.clipboardHistory[0])
	}
	item10Count := 0
	for _, s := range a.clipboardHistory {
		if s == "item-10" {
			item10Count++
		}
	}
	if a.clipboardHistory[0] != "item-10" || item10Count != 1 {
		t.Errorf("item-10 duplicated in history: %q", a.clipboardHistory)
	}
	if a.clipboardHistory[len(a.clipboardHistory)-1] != "item-05" {
		t.Errorf("oldest after re-capture = %q, want item-05", a.clipboardHistory[len(a.clipboardHistory)-1])
	}

	a.clearClipboardHistory()
	if len(a.clipboardHistory) != 0 || len(a.clipboardHistorySig.Peek()) != 0 {
		t.Errorf("clear did not empty history")
	}

	if got := clipboardHistoryLabel("  a\tb\r\nc   d  "); got != "a b c d" {
		t.Errorf("clipboardHistoryLabel = %q, want %q", got, "a b c d")
	}
	long := strings.Repeat("x", 55)
	if got := clipboardHistoryLabel(long); len(got) != clipboardHistoryLabelMax {
		t.Errorf("long label length = %d, want %d", len(got), clipboardHistoryLabelMax)
	}
	wide := strings.Repeat("é", 55)
	if got := clipboardHistoryLabel(wide); len([]rune(got)) != clipboardHistoryLabelMax {
		t.Errorf("wide label rune length = %d, want %d", len([]rune(got)), clipboardHistoryLabelMax)
	}
}

func TestClipboardHistoryDialogAndPaste(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.St.Insert("hello world")
	d.St.SetSelections(editor.Selection{Anchor: 11, Head: 11})
	var written []string
	a.writeClipboard = func(s string) { written = append(written, s) }
	a.captureClipboard("first entry")
	a.captureClipboard("second\nline")
	a.captureClipboard("  padded  ")

	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()
	if !a.runCommand("edit.pasteHistory") {
		t.Fatalf("edit.pasteHistory missing or disabled")
	}
	tt.Frame()
	if !a.clipboardHistoryOpen.Peek() {
		t.Fatalf("Clipboard History dialog did not open")
	}
	for _, want := range []string{
		"Recent clipboard entries, newest first. Click an entry to paste it at the cursor.",
		"second line",
		"padded",
		"first entry",
	} {
		if !tt.HasText(want) {
			t.Errorf("Clipboard History dialog missing %q; texts: %q", want, tt.Texts())
		}
	}
	if err := tt.Click("second line"); err != nil {
		t.Fatalf("click clipboard history entry: %v", err)
	}
	tt.Frame()
	if a.clipboardHistoryOpen.Peek() {
		t.Errorf("Clipboard History dialog stayed open after choosing an entry")
	}
	if got := d.Buf.String(); got != "hello worldsecond\nline" {
		t.Errorf("pasted text = %q, want %q", got, "hello worldsecond\nline")
	}
	if len(written) != 1 || written[0] != "second\nline" {
		t.Errorf("clipboard writes = %q, want [second\\nline]", written)
	}
	if len(a.clipboardHistory) == 0 || a.clipboardHistory[0] != "second\nline" {
		t.Errorf("chosen entry did not move to front: %q", a.clipboardHistory)
	}

	// Selecting text and choosing another entry replaces the selection.
	d.St.SetSelections(editor.Selection{Anchor: 0, Head: 5})
	a.openClipboardHistory()
	tt.Frame()
	if err := tt.Click("first entry"); err != nil {
		t.Fatalf("click second history entry: %v", err)
	}
	if got := d.Buf.String(); got != "first entry worldsecond\nline" {
		t.Errorf("replaced paste text = %q, want %q", got, "first entry worldsecond\nline")
	}

	// An empty history shows its hint.
	a.clearClipboardHistory()
	a.openClipboardHistory()
	tt.Frame()
	if !tt.HasText("No clipboard history yet") {
		t.Errorf("empty Clipboard History dialog missing hint: %q", tt.Texts())
	}
	a.clipboardHistoryOpen.Set(false)
	tt.Frame()

	// Read-only documents receive the clipboard write but no text edit.
	d.St.SetSelections(editor.Selection{Anchor: 0, Head: 0})
	d.ReadOnly = true
	d.St.ReadOnly = true
	before := d.Buf.String()
	written = nil
	a.captureClipboard("readonly entry")
	a.pasteClipboardHistoryItem("readonly entry")
	if d.Buf.String() != before {
		t.Errorf("read-only document changed to %q", d.Buf.String())
	}
	if len(written) != 1 || written[0] != "readonly entry" {
		t.Errorf("read-only paste clipboard writes = %q", written)
	}

	// The command is disabled without an active document.
	b := newTestApp(t)
	if b.runCommand("edit.pasteHistory") {
		t.Errorf("edit.pasteHistory enabled without a document")
	}
}

func TestClipboardHistoryCapturesEditorCopyAndCut(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.St.Insert("one two")
	d.St.SetSelections(editor.Selection{Anchor: 0, Head: 3})
	a.readClipboard = func() string { return "one" }
	a.copySel()
	if len(a.clipboardHistory) == 0 || a.clipboardHistory[0] != "one" {
		t.Fatalf("copy did not record clipboard: %q", a.clipboardHistory)
	}

	d.St.SetSelections(editor.Selection{Anchor: 4, Head: 7})
	a.readClipboard = func() string { return "two" }
	a.cut()
	if got := d.Buf.String(); got != "one " {
		t.Errorf("after cut buffer = %q, want %q", got, "one ")
	}
	if len(a.clipboardHistory) < 2 || a.clipboardHistory[0] != "two" || a.clipboardHistory[1] != "one" {
		t.Errorf("history after cut = %q, want [two, one]", a.clipboardHistory)
	}

	// App-level clipboard copies (Copy Path, Regex Capture, etc.) also record.
	a.copyText("C:\\dir\\file.txt")
	if a.clipboardHistory[0] != "C:\\dir\\file.txt" {
		t.Errorf("copyText did not record history: %q", a.clipboardHistory)
	}
}
