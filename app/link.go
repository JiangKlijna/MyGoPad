package app

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// urlPattern finds http(s), www and mailto links in a line of text. It only
// accepts characters legal in URLs so punctuation and CJK text directly after
// a link are not swallowed into it.
var urlPattern = regexp.MustCompile(`(?i)(?:https?://|www\.|mailto:)[A-Za-z0-9\-._~:/?#@!$&*+,;=%()\[\]]+`)

// urlAtOffset returns the URL under or touching byte offset in a line of
// text. Trailing sentence punctuation is not part of the URL.
func urlAtOffset(line string, offset int) (string, bool) {
	if offset < 0 {
		return "", false
	}
	for _, loc := range urlPattern.FindAllStringIndex(line, -1) {
		start, end := loc[0], loc[1]
		for end > start {
			c := line[end-1]
			if !strings.ContainsRune(".,;:!?)]}", rune(c)) {
				break
			}
			// Keep closing brackets that match an opening bracket inside
			// the link, such as Wikipedia's Foo_(bar).
			if c == ')' || c == ']' || c == '}' {
				open := byte('(')
				if c == ']' {
					open = '['
				} else if c == '}' {
					open = '{'
				}
				if strings.Count(line[start:end], string(open)) >= strings.Count(line[start:end], string(c)) {
					break
				}
			}
			end--
		}
		if end <= start {
			continue
		}
		if offset >= start && offset < end {
			u := line[start:end]
			if strings.HasPrefix(strings.ToLower(u), "www.") {
				u = "https://" + u
			}
			return u, true
		}
	}
	return "", false
}

// urlAtDocumentOffset returns the URL at offset in the document buffer.
func (a *App) urlAtDocumentOffset(d *Document, offset int) (string, bool) {
	if d == nil || d.Buf == nil {
		return "", false
	}
	snap := d.Buf.Snapshot()
	n := snap.Len()
	offset = max(0, min(offset, n))
	pos := snap.Pos(offset)
	line := snap.Line(pos.Line)
	start := snap.LineStart(pos.Line)
	col := max(0, min(offset-start, len(line)))
	return urlAtOffset(line, col)
}

// handleURLClick intercepts Ctrl/Cmd+left-click on a URL in the editor and
// opens it in the default browser. Returning true keeps the editor from
// treating the press as a caret/definition click. Plain clicks, Shift/Alt
// combinations and non-URL text still go to the editor.
func (a *App) handleURLClick(d *Document, ev editor.InputEvent) bool {
	if d == nil || d.St == nil || ev.Kind != editor.InputPointerDown ||
		ev.Button != 0 || ev.Clicks != 1 || ev.Mods != ui.Cmd {
		return false
	}
	off, ok := d.St.OffsetAt(ui.Point{X: ev.X, Y: ev.Y})
	if !ok {
		return false
	}
	u, ok := a.urlAtDocumentOffset(d, off)
	if !ok {
		return false
	}
	a.openExternalURL(u)
	return true
}
