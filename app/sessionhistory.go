package app

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
)

// Limits on the undo/redo history saved per tab. They keep session.json from
// growing without bound while preserving recent editing steps. The most
// recent steps are captured first, so a cap only drops older history.
const (
	sessionUndoMaxSteps = 200
	sessionUndoMaxBytes = 2 << 20 // total Old + New text bytes per tab
)

// rawTextOfBuffer returns the buffer's text with each line's real line
// ending, as the editor shows and saves it.
func rawTextOfBuffer(buf *editor.Buffer) string {
	if buf == nil {
		return ""
	}
	var b strings.Builder
	_, _ = buf.WriteTo(&b)
	return b.String()
}

// normalizeRawText converts CRLF and lone CR line endings to LF, like the
// text Buffer keeps internally.
func normalizeRawText(raw string) string {
	if !strings.ContainsRune(raw, '\r') {
		return raw
	}
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\r' {
			if i+1 < len(raw) && raw[i+1] == '\n' {
				i++
			}
			b.WriteByte('\n')
		} else {
			b.WriteByte(raw[i])
		}
	}
	return b.String()
}

// rawIndexAtNorm maps a byte offset in normalizeRawText(raw) to the matching
// byte offset in raw. It returns false when normOff is past the normalized
// text. Line breaks count as one normalized byte.
func rawIndexAtNorm(raw string, normOff int) (int, bool) {
	if normOff < 0 {
		return 0, false
	}
	norm := 0
	i := 0
	for i < len(raw) {
		if norm == normOff {
			return i, true
		}
		if raw[i] == '\r' {
			if i+1 < len(raw) && raw[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
		} else {
			i++
		}
		norm++
	}
	if norm == normOff {
		return len(raw), true
	}
	return 0, false
}

// applySessionEditForward applies edit to raw, returning false if the text
// at the edit's range is not edit.Old.
func applySessionEditForward(raw string, edit SessionTextEdit) (string, bool) {
	startRaw, ok := rawIndexAtNorm(raw, edit.Start)
	if !ok {
		return "", false
	}
	endRaw, ok := rawIndexAtNorm(raw, edit.Start+len(normalizeRawText(edit.Old)))
	if !ok || startRaw > endRaw || endRaw > len(raw) {
		return "", false
	}
	if raw[startRaw:endRaw] != edit.Old {
		return "", false
	}
	return raw[:startRaw] + edit.New + raw[endRaw:], true
}

// applySessionEditBackward removes edit.New at edit.Start and puts edit.Old
// back, deriving the previous state from the current one.
func applySessionEditBackward(raw string, edit SessionTextEdit) (string, bool) {
	startRaw, ok := rawIndexAtNorm(raw, edit.Start)
	if !ok {
		return "", false
	}
	endRaw, ok := rawIndexAtNorm(raw, edit.Start+len(normalizeRawText(edit.New)))
	if !ok || startRaw > endRaw || endRaw > len(raw) {
		return "", false
	}
	if raw[startRaw:endRaw] != edit.New {
		return "", false
	}
	return raw[:startRaw] + edit.Old + raw[endRaw:], true
}

// diffRawText builds one raw text edit that turns oldRaw into newRaw. The
// edit boundaries never split a UTF-8 rune or a CRLF pair, so replaying it
// through Buffer.EditWithLineEndings preserves mixed line endings.
func diffRawText(oldRaw, newRaw string) (SessionTextEdit, bool) {
	if oldRaw == newRaw {
		return SessionTextEdit{}, false
	}
	whole := SessionTextEdit{Start: 0, Old: oldRaw, New: newRaw}
	if normalizeRawText(oldRaw) == normalizeRawText(newRaw) {
		// Only line endings differed; replacing the whole text is exact and
		// such steps are rare.
		return whole, true
	}
	prefix := 0
	io, in := 0, 0
	for io < len(oldRaw) && in < len(newRaw) {
		ro, so := utf8.DecodeRuneInString(oldRaw[io:])
		rn, sn := utf8.DecodeRuneInString(newRaw[in:])
		if ro != rn || so != sn {
			break
		}
		prefix += so
		io += so
		in += sn
	}
	oldEnd, newEnd := len(oldRaw), len(newRaw)
	for oldEnd > prefix && newEnd > prefix {
		ro, so := utf8.DecodeLastRuneInString(oldRaw[:oldEnd])
		rn, sn := utf8.DecodeLastRuneInString(newRaw[:newEnd])
		if ro != rn || so != sn {
			break
		}
		oldEnd -= so
		newEnd -= sn
	}
	// Never leave a split CRLF at either boundary of the changed region.
	split := func(s string, at int) bool {
		return at > 0 && at < len(s) && s[at] == '\n' && s[at-1] == '\r'
	}
	for prefix > 0 && (split(oldRaw, prefix) || split(newRaw, prefix)) {
		prefix--
	}
	for oldEnd > prefix && newEnd > prefix &&
		(split(oldRaw, oldEnd) || split(newRaw, newEnd)) {
		// Drop the '\n' that would be separated from its '\r' from the
		// common suffix.
		oldEnd++
		newEnd++
	}
	if oldEnd < prefix || newEnd < prefix || oldEnd > len(oldRaw) || newEnd > len(newRaw) {
		return whole, true
	}
	startNorm := len(normalizeRawText(oldRaw[:prefix]))
	edit := SessionTextEdit{Start: startNorm, Old: oldRaw[prefix:oldEnd], New: newRaw[prefix:newEnd]}
	// Verify the edit turns oldRaw into newRaw; fall back to whole text if not.
	if got, ok := applySessionEditForward(oldRaw, edit); !ok || got != newRaw {
		return whole, true
	}
	return edit, true
}

// captureSessionHistory reads a buffer's undo and redo steps by stepping
// through them and stepping back, so the buffer is left exactly as it was.
// It returns nil when there is no history. Callers detach the document's
// OnEdit listener first so capturing does not refresh UI state per step.
func captureSessionHistory(buf *editor.Buffer) *SessionHistory {
	if buf == nil || (!buf.CanUndo() && !buf.CanRedo()) {
		return nil
	}
	buf.EndGroup()
	originalRaw := rawTextOfBuffer(buf)
	bytesUsed := 0

	var undoBackward []SessionUndoStep
	undone := 0
	newerRaw := originalRaw
	for len(undoBackward) < sessionUndoMaxSteps && bytesUsed < sessionUndoMaxBytes && buf.CanUndo() {
		name := buf.UndoName()
		if !buf.Undo() {
			break
		}
		undone++
		olderRaw := rawTextOfBuffer(buf)
		edit, ok := diffRawText(olderRaw, newerRaw)
		if !ok {
			break
		}
		cost := len(edit.Old) + len(edit.New)
		if bytesUsed+cost > sessionUndoMaxBytes {
			break
		}
		undoBackward = append(undoBackward, SessionUndoStep{Name: name, Edit: edit})
		bytesUsed += cost
		newerRaw = olderRaw
	}
	for i := 0; i < undone; i++ {
		if !buf.Redo() {
			break
		}
	}
	if rawTextOfBuffer(buf) != originalRaw {
		return nil
	}
	slices.Reverse(undoBackward)

	var redoSteps []SessionUndoStep
	redone := 0
	beforeRaw := originalRaw
	for len(redoSteps) < sessionUndoMaxSteps && bytesUsed < sessionUndoMaxBytes && buf.CanRedo() {
		name := buf.RedoName()
		if !buf.Redo() {
			break
		}
		redone++
		afterRaw := rawTextOfBuffer(buf)
		edit, ok := diffRawText(beforeRaw, afterRaw)
		if !ok {
			break
		}
		cost := len(edit.Old) + len(edit.New)
		if bytesUsed+cost > sessionUndoMaxBytes {
			break
		}
		redoSteps = append(redoSteps, SessionUndoStep{Name: name, Edit: edit})
		bytesUsed += cost
		beforeRaw = afterRaw
	}
	for i := 0; i < redone; i++ {
		if !buf.Undo() {
			break
		}
	}
	if rawTextOfBuffer(buf) != originalRaw {
		return nil
	}
	if len(undoBackward) == 0 && len(redoSteps) == 0 {
		return nil
	}
	return &SessionHistory{Undo: undoBackward, Redo: redoSteps}
}

// sessionHistoryBase derives the oldest undo state by reversing the
// history's undo edits from the expected current raw text.
func sessionHistoryBase(currentRaw string, h *SessionHistory) (string, bool) {
	raw := currentRaw
	if h == nil {
		return raw, true
	}
	for i := len(h.Undo) - 1; i >= 0; i-- {
		edit := h.Undo[i].Edit
		if edit.Old == edit.New {
			return "", false
		}
		next, ok := applySessionEditBackward(raw, edit)
		if !ok {
			return "", false
		}
		raw = next
	}
	return raw, true
}

// applyHistoryStep makes one undo step on buf, naming it as recorded.
func applyHistoryStep(buf *editor.Buffer, step SessionUndoStep) bool {
	edit := step.Edit
	if edit.Old == edit.New || edit.Start < 0 {
		return false
	}
	end := edit.Start + len(normalizeRawText(edit.Old))
	if end < edit.Start || end > buf.Len() {
		return false
	}
	buf.Transact(func() {
		buf.NameStep(step.Name)
		buf.EditWithLineEndings(editor.Edit{Start: edit.Start, End: end, Text: edit.New})
	})
	return true
}

// reconstructHistoryBuffer rebuilds base -> undo steps -> current -> redo
// steps, then undoes the redo steps so they sit on the redo stack. The saved
// baseline is set to savedBaselineRaw so Modified and diff state stay right.
func reconstructHistoryBuffer(buf *editor.Buffer, baseRaw, savedBaselineRaw, expectedCurrentRaw string, h *SessionHistory) bool {
	buf.Reset(baseRaw)
	for _, step := range h.Undo {
		if !applyHistoryStep(buf, step) {
			return false
		}
	}
	for _, step := range h.Redo {
		if !applyHistoryStep(buf, step) {
			return false
		}
	}
	for range h.Redo {
		if !buf.Undo() {
			return false
		}
	}
	if rawTextOfBuffer(buf) != expectedCurrentRaw {
		return false
	}
	buf.MarkSavedAt(editor.NewBuffer(savedBaselineRaw).Snapshot())
	return true
}

// applySessionHistory reconstructs h on d's buffer, validating on a
// temporary buffer first so a bad history leaves d unchanged. On success the
// document's edit listener is reattached; callers refresh metadata and
// editor options afterwards.
func (a *App) applySessionHistory(d *Document, expectedCurrentRaw, savedBaselineRaw string, h *SessionHistory) bool {
	if h == nil || (len(h.Undo) == 0 && len(h.Redo) == 0) {
		return false
	}
	base, ok := sessionHistoryBase(expectedCurrentRaw, h)
	if !ok {
		return false
	}
	// Validate on a throwaway buffer first.
	if !reconstructHistoryBuffer(editor.NewBuffer(base), base, savedBaselineRaw, expectedCurrentRaw, h) {
		return false
	}
	off := d.offEdit
	if off != nil {
		off()
		d.offEdit = nil
	}
	if !reconstructHistoryBuffer(d.Buf, base, savedBaselineRaw, expectedCurrentRaw, h) {
		d.Buf.Reset(savedBaselineRaw)
		a.wireDocument(d)
		return false
	}
	a.wireDocument(d)
	return true
}
