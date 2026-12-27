package app

import (
	"slices"

	"github.com/egoist/mygo/ui/editor"
)

// captureDocumentHistory captures d's undo/redo history without leaving
// traces: the document's OnEdit listener is detached while the buffer steps
// through undo/redo, then reattached and the editor's selections, folds and
// scroll position are restored.
func (a *App) captureDocumentHistory(d *Document) *SessionHistory {
	if d == nil || d.Buf == nil || d.St == nil {
		return nil
	}
	if !d.Buf.CanUndo() && !d.Buf.CanRedo() {
		return nil
	}
	if d.Buf.Len() > maxSessionHistoryBytes {
		return nil
	}
	sels := d.St.Selections()
	folded := d.St.Folded()
	scrollY, scrollX := documentScroll(d)
	off := d.offEdit
	if off != nil {
		off()
		d.offEdit = nil
	}
	hist := captureSessionHistory(d.Buf)
	a.wireDocument(d)
	a.applyEditorOptions(d)
	setDocumentFolds(d, folded)
	setDocumentSelections(d, sels)
	// SetScrollY needs laid-out line heights; an editor that is not laid out
	// keeps its scroll fields across buffer steps, so restore only when the
	// viewport has been placed.
	if d.St.ViewportHeight() > 0 {
		d.St.SetScrollY(scrollY)
		d.St.SetScrollX(scrollX)
	}
	return hist
}

// documentScroll returns the scroll position to save for d, using a still
// pending restored position for a tab whose editor has not been laid out yet.
func documentScroll(d *Document) (y float64, x float32) {
	if d == nil || d.St == nil {
		return 0, 0
	}
	if d.scrollRestorePending {
		return d.scrollRestoreY, d.scrollRestoreX
	}
	return d.St.ScrollY(), d.St.ScrollX()
}

// fillSessionEntryView records d's selections, folds and scroll position in e.
func (a *App) fillSessionEntryView(d *Document, e *SessionEntry) {
	if d == nil || d.St == nil || e == nil {
		return
	}
	for _, s := range d.St.Selections() {
		e.Selections = append(e.Selections, SessionSelection{Anchor: s.Anchor, Head: s.Head})
	}
	e.Folded = slices.Clone(d.St.Folded())
	e.ScrollY, e.ScrollX = documentScroll(d)
}

// setDocumentSelections restores e's selections clamped to the buffer length.
func setDocumentSelections(d *Document, sels []editor.Selection) {
	if d == nil || d.St == nil || len(sels) == 0 {
		return
	}
	n := d.Buf.Len()
	out := make([]editor.Selection, 0, len(sels))
	for _, s := range sels {
		anchor := max(0, min(s.Anchor, n))
		head := max(0, min(s.Head, n))
		out = append(out, editor.Selection{Anchor: anchor, Head: head})
	}
	d.St.SetSelections(out...)
}

// setDocumentFolds restores the folded header lines, replacing any folds the
// editor currently has and ignoring lines that can no longer be folded.
func setDocumentFolds(d *Document, folded []int) {
	if d == nil || d.St == nil {
		return
	}
	for _, line := range d.St.Folded() {
		d.St.Unfold(line)
	}
	n := d.Buf.LineCount()
	for _, line := range folded {
		if line >= 0 && line < n {
			d.St.Fold(line)
		}
	}
}

// applySessionViewState restores selections, folds and (after the editor is
// laid out) scroll position for a restored tab.
func (a *App) applySessionViewState(d *Document, e SessionEntry) {
	if d == nil || d.St == nil {
		return
	}
	setDocumentFolds(d, e.Folded)
	if len(e.Selections) > 0 {
		sels := make([]editor.Selection, 0, len(e.Selections))
		for _, s := range e.Selections {
			sels = append(sels, editor.Selection{Anchor: s.Anchor, Head: s.Head})
		}
		setDocumentSelections(d, sels)
	}
	if e.ScrollY != 0 || e.ScrollX != 0 {
		d.scrollRestorePending = true
		d.scrollRestoreY = e.ScrollY
		d.scrollRestoreX = e.ScrollX
	}
}

// applyPendingScroll applies a restored scroll offset once the editor view
// has been laid out (ViewportHeight becomes positive after a frame).
func (a *App) applyPendingScroll(d *Document) {
	if d == nil || d.St == nil || !d.scrollRestorePending {
		return
	}
	if d.St.ViewportHeight() <= 0 {
		return
	}
	d.scrollRestorePending = false
	d.St.SetScrollY(d.scrollRestoreY)
	d.St.SetScrollX(d.scrollRestoreX)
}
