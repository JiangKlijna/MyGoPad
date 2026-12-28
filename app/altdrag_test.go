package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// TestAltDragColumnSelectionAndAltClickCaret verifies that the Alt key alone
// works for multi-line editing: Alt+drag selects a column across lines (no
// Shift needed) and Alt+click adds or removes a caret.
func TestAltDragColumnSelectionAndAltClickCaret(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("alpha\nbeta\ngamma\n")
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()

	box, ok := tt.Find("Editor")
	if !ok {
		t.Fatal("editor box not found")
	}
	pointAt := func(off int) ui.Point {
		r, ok := d.St.Rect(off)
		if !ok {
			t.Fatalf("Rect(%d) not visible", off)
		}
		return ui.Point{X: box.X + r.X + 1, Y: box.Y + r.Y + r.H/2}
	}

	// Alt + click adds a caret on another line.
	d.St.Select(0, 0)
	tt.Frame()
	tt.HoldModifiers(ui.Alt)
	tt.ClickAt(pointAt(6))
	tt.HoldModifiers(0)
	tt.Frame()
	if sels := d.St.Selections(); len(sels) != 2 || sels[0].Head != 0 || sels[1].Head != 6 {
		t.Fatalf("Alt+click selections = %+v, want carets at 0 and 6", sels)
	}

	// Alt + click on an existing caret removes it again.
	tt.HoldModifiers(ui.Alt)
	tt.ClickAt(pointAt(6))
	tt.HoldModifiers(0)
	tt.Frame()
	if sels := d.St.Selections(); len(sels) != 1 || sels[0].Head != 0 {
		t.Fatalf("second Alt+click selections = %+v, want only caret at 0", sels)
	}

	// Alt + drag selects columns 1..2 on lines 0..2 without Shift.
	tt.HoldModifiers(ui.Alt)
	tt.Drag(pointAt(1), pointAt(13))
	tt.HoldModifiers(0)
	tt.Frame()
	want := []editor.Selection{{Anchor: 1, Head: 2}, {Anchor: 7, Head: 8}, {Anchor: 12, Head: 13}}
	if sels := d.St.Selections(); len(sels) != 3 || sels[0] != want[0] || sels[1] != want[1] || sels[2] != want[2] {
		t.Fatalf("Alt+drag selections = %+v, want %+v", sels, want)
	}
}

// TestAltDragOnUTF8TextDoesNotSplitRunes checks that column dragging on
// multi-byte text keeps selection offsets on rune boundaries.
func TestAltDragOnUTF8TextDoesNotSplitRunes(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("中文\n测试\n")
	// Both offsets deliberately point into the middle of 3-byte runes
	// (byte 1 of 中 on line 0, byte 11 of 试 on line 1).
	a.applyAltColumnSelection(d, 1, 11)
	sels := d.St.Selections()
	if len(sels) != 2 {
		t.Fatalf("selections = %+v, want 2", sels)
	}
	want := []editor.Selection{{Anchor: 0, Head: 3}, {Anchor: 7, Head: 10}}
	if sels[0] != want[0] || sels[1] != want[1] {
		t.Errorf("rune-clamped selections = %+v, want %+v", sels, want)
	}
}
