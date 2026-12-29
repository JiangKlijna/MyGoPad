package app

import (
	"math"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// altDragState tracks an Alt + left-button gesture on a document. Holding Alt
// alone is the BowPad/Notepad++-style column selection gesture: Alt+drag
// selects a rectangle across lines, while Alt+click adds or removes a caret.
type altDragState struct {
	active   bool
	moved    bool
	startOff int
	curOff   int
	startX   float32
	startY   float32
	origSels []editor.Selection
}

// editorOnInput returns the State.OnInput hook for d. It implements Ctrl+wheel
// zoom (Cmd+wheel on macOS), Ctrl/Cmd+click on URL links and Alt-drag column
// selection.
func (a *App) editorOnInput(d *Document) func(editor.InputEvent) bool {
	return func(ev editor.InputEvent) bool {
		if ev.Kind == editor.InputScroll {
			if ev.Mods&ui.Cmd == 0 || ev.DY == 0 {
				return false
			}
			a.zoomByWheel(d, ev.DY)
			return true
		}
		if a.handleURLClick(d, ev) {
			return true
		}
		return a.handleAltDrag(d, ev)
	}
}

// handleAltDrag implements Alt+drag column selection and Alt+click
// multi-cursor without needing the Shift modifier. The editor's own Alt+click
// handling is bypassed so the whole gesture stays consistent: a drag selects
// columns, a plain click toggles a caret.
func (a *App) handleAltDrag(d *Document, ev editor.InputEvent) bool {
	if d == nil || d.St == nil {
		return false
	}
	st := d.St
	switch ev.Kind {
	case editor.InputPointerDown:
		// Only plain Alt+left-click is ours; Alt+Shift column drag and other
		// buttons stay with the editor.
		if ev.Button != 0 || ev.Clicks != 1 || ev.Mods&ui.Alt == 0 || ev.Mods&(ui.Shift|ui.Cmd) != 0 {
			d.altDrag = altDragState{}
			return false
		}
		off, ok := st.OffsetAt(ui.Point{X: ev.X, Y: ev.Y})
		if !ok {
			return false
		}
		d.altDrag = altDragState{
			active: true, startOff: off, curOff: off,
			startX: ev.X, startY: ev.Y, origSels: st.Selections(),
		}
		return true

	case editor.InputPointerMove:
		if !d.altDrag.active {
			return false
		}
		if ev.Button != 0 && ev.Button != -1 {
			return true
		}
		if !d.altDrag.moved {
			dx := float64(ev.X - d.altDrag.startX)
			dy := float64(ev.Y - d.altDrag.startY)
			if math.Abs(dx) <= 3 && math.Abs(dy) <= 3 {
				return true
			}
			d.altDrag.moved = true
		}
		off, ok := st.OffsetAt(ui.Point{X: ev.X, Y: ev.Y})
		if !ok {
			return true
		}
		d.altDrag.curOff = off
		a.applyAltColumnSelection(d, d.altDrag.startOff, off)
		return true

	case editor.InputPointerUp:
		if !d.altDrag.active {
			return false
		}
		drag := d.altDrag
		d.altDrag = altDragState{}
		if ev.Canceled {
			if len(drag.origSels) > 0 {
				st.SetSelections(drag.origSels...)
			}
			return true
		}
		if drag.moved {
			off := drag.curOff
			if o, ok := st.OffsetAt(ui.Point{X: ev.X, Y: ev.Y}); ok {
				off = o
			}
			a.applyAltColumnSelection(d, drag.startOff, off)
			return true
		}
		// A click without dragging toggles a caret at the clicked offset,
		// keeping the existing selections.
		off := drag.startOff
		sels := st.Selections()
		if len(sels) > 1 {
			for i, s := range sels {
				if s.Anchor == s.Head && s.Head == off {
					next := append(append([]editor.Selection{}, sels[:i]...), sels[i+1:]...)
					st.SetSelections(next...)
					return true
				}
			}
		}
		st.SetSelections(append(sels, editor.Selection{Anchor: off, Head: off})...)
		return true
	}
	return false
}

// applyAltColumnSelection selects the columns between startOff and curOff on
// every line between them, like a column/rectangular selection. Lines too
// short to reach the starting column are skipped, except the starting line.
func (a *App) applyAltColumnSelection(d *Document, startOff, curOff int) {
	snap := d.Buf.Snapshot()
	n := snap.Len()
	p0 := snap.Pos(max(0, min(startOff, n)))
	p1 := snap.Pos(max(0, min(curOff, n)))
	l0, l1 := p0.Line, p1.Line
	step := 1
	if l1 < l0 {
		step = -1
	}
	minCol := min(p0.Col, p1.Col)
	var sels []editor.Selection
	for line := l0; ; line += step {
		text := snap.Line(line)
		if line == l0 || len(text) >= minCol {
			base := snap.LineStart(line)
			anch := base + clampByteCol(text, p0.Col)
			head := base + clampByteCol(text, p1.Col)
			sels = append(sels, editor.Selection{Anchor: anch, Head: head})
		}
		if line == l1 {
			break
		}
	}
	if len(sels) > 0 {
		d.St.SetSelections(sels...)
	}
}

// clampByteCol clamps col to line's length and moves it back to a UTF-8 rune
// boundary so a column selection never splits a multi-byte character.
func clampByteCol(line string, col int) int {
	if col <= 0 {
		return 0
	}
	if col >= len(line) {
		return len(line)
	}
	for col > 0 && !utf8.RuneStart(line[col]) {
		col--
	}
	return col
}
