package app

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
)

// customMarkPalette holds the four custom highlight colors, matching
// BowPad's customMarkColors.
var customMarkPalette = [4]struct{ r, g, b uint8 }{
	{180, 128, 128},
	{128, 180, 128},
	{128, 128, 180},
	{180, 180, 128},
}

// customMarkBackground returns the text highlight color of mark slot.
func customMarkBackground(slot int) s.Color {
	c := customMarkPalette[slot&3]
	return s.RGBA(c.r, c.g, c.b, 0.45)
}

// customMarkScrollColor returns the scrollbar mark color of mark slot.
func customMarkScrollColor(slot int) s.Color {
	c := customMarkPalette[slot&3]
	return s.RGB(c.r, c.g, c.b)
}

// customMarkHighlights finds every exact occurrence of the active custom
// marks in d's text. It returns the text backgrounds that color them and
// scroll bar marks for the lines that contain them.
func (a *App) customMarkHighlights(d *Document) ([]editor.TextBackground, []editor.ScrollMark) {
	if d == nil || d.St == nil || a.customMarks == nil {
		return nil, nil
	}
	terms := a.customMarks.Peek()
	active := false
	for _, term := range terms {
		if term != "" {
			active = true
			break
		}
	}
	if !active {
		return nil, nil
	}
	// Searching and highlighting every occurrence needs a linear scan and
	// line lookups; skip that on huge files so editing a large log stays
	// responsive and never copies the text out on each edit.
	if d.Buf.Len() > maxDiffBaseBytes {
		return nil, nil
	}
	text := d.Buf.String()
	const maxCustomMarkRanges = 5000
	var bgs []editor.TextBackground
	var scroll []editor.ScrollMark
	type lineKey struct{ line, slot int }
	seen := map[lineKey]bool{}
	for slot, term := range terms {
		if term == "" {
			continue
		}
		for from := 0; from < len(text) && len(bgs) < maxCustomMarkRanges; {
			idx := strings.Index(text[from:], term)
			if idx < 0 {
				break
			}
			start := from + idx
			end := start + len(term)
			bgs = append(bgs, editor.TextBackground{Start: start, End: end, Color: customMarkBackground(slot)})
			line := d.Buf.Pos(start).Line
			key := lineKey{line, slot}
			if !seen[key] {
				seen[key] = true
				scroll = append(scroll, editor.ScrollMark{Start: line, End: line + 1, Color: customMarkScrollColor(slot)})
			}
			from = end
		}
	}
	slices.SortStableFunc(scroll, func(x, y editor.ScrollMark) int {
		if x.Start != y.Start {
			return x.Start - y.Start
		}
		return x.End - y.End
	})
	return bgs, scroll
}

// refreshAllCustomMarks recomputes the custom mark highlights and scroll
// marks of every open document.
func (a *App) refreshAllCustomMarks() {
	for _, d := range a.docs.Peek() {
		a.refreshGutter(d)
	}
}

// setCustomMark sets (or clears, when text is empty) custom mark slot (0-3)
// and refreshes every open document.
func (a *App) setCustomMark(slot int, text string) {
	if slot < 0 || slot >= 4 {
		return
	}
	marks := a.customMarks.Peek()
	marks[slot] = text
	a.customMarks.Set(marks)
	a.refreshAllCustomMarks()
	if text == "" {
		a.toast(fmt.Sprintf("Custom mark %d cleared", slot+1))
	} else {
		a.toast(fmt.Sprintf("Custom mark %d set", slot+1))
	}
}

// markSelection sets custom mark slot (0-3) to the active document's
// selected text, clearing it when nothing is selected, as BowPad's Custom
// Mark 1-4 commands do.
func (a *App) markSelection(slot int) {
	d := a.activeDoc()
	if d == nil {
		return
	}
	a.setCustomMark(slot, d.St.SelectedText())
}

// clearCustomMarks clears all four custom marks.
func (a *App) clearCustomMarks() {
	a.customMarks.Set([4]string{})
	a.refreshAllCustomMarks()
	a.toast("Cleared custom marks")
}
