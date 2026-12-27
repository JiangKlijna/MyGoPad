package app

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	clipboardHistoryMax      = 20 // BowPad clipboard.maxhistory default
	clipboardHistoryLabelMax = 40 // BowPad clipboard.maxuilength default
)

// clipboardHistoryLabel formats an entry for the history list the way
// BowPad's Paste History menu does: tabs and line breaks become spaces,
// surrounding whitespace is trimmed, repeated spaces are collapsed and the
// result is limited to clipboardHistoryLabelMax characters.
func clipboardHistoryLabel(text string) string {
	repl := strings.NewReplacer("\t", " ", "\n", " ", "\r", " ")
	s := strings.TrimSpace(repl.Replace(text))
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	if r := []rune(s); len(r) > clipboardHistoryLabelMax {
		s = string(r[:clipboardHistoryLabelMax])
	}
	return s
}

// captureClipboard records text in the in-memory clipboard history. Empty or
// whitespace-only text is ignored; an existing identical entry is moved to
// the front and the list is capped at clipboardHistoryMax entries.
func (a *App) captureClipboard(text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	out := make([]string, 0, min(len(a.clipboardHistory)+1, clipboardHistoryMax))
	out = append(out, text)
	for _, old := range a.clipboardHistory {
		if old != text {
			out = append(out, old)
		}
	}
	if len(out) > clipboardHistoryMax {
		out = out[:clipboardHistoryMax]
	}
	a.clipboardHistory = out
	if a.clipboardHistorySig != nil {
		a.clipboardHistorySig.Set(slices.Clone(out))
	}
}

// readClipboardText reads the current clipboard text through the injected
// platform service (mygo.Clipboard.ReadText in the running app).
func (a *App) readClipboardText() string {
	if a.readClipboard == nil {
		return ""
	}
	return a.readClipboard()
}

// setClipboard writes text to the system clipboard and records it in the
// clipboard history. The native clipboard watcher may record the same text
// again; captureClipboard deduplicates and moves it to the front.
func (a *App) setClipboard(text string) {
	if a.writeClipboard != nil {
		a.writeClipboard(text)
	}
	a.captureClipboard(text)
}

// openClipboardHistory shows the clipboard history dialog.
func (a *App) openClipboardHistory() {
	if a.clipboardHistorySig != nil {
		a.clipboardHistorySig.Set(slices.Clone(a.clipboardHistory))
	}
	if a.clipboardHistoryOpen != nil {
		a.clipboardHistoryOpen.Set(true)
	}
}

// clearClipboardHistory empties the clipboard history.
func (a *App) clearClipboardHistory() {
	a.clipboardHistory = nil
	if a.clipboardHistorySig != nil {
		a.clipboardHistorySig.Set(nil)
	}
}

// pasteClipboardHistoryItem writes the chosen history entry back to the
// clipboard and inserts it at the active editor's selections (BowPad's Paste
// History writes the item to the clipboard and then pastes it).
func (a *App) pasteClipboardHistoryItem(text string) {
	if a.clipboardHistoryOpen != nil {
		a.clipboardHistoryOpen.Set(false)
	}
	a.setClipboard(text)
	d := a.active.Peek()
	if d == nil || d.ReadOnly {
		return
	}
	d.St.Insert(text)
}

// clipboardHistoryDialog renders the Show Clipboard History list.
func (a *App) clipboardHistoryDialog() {
	ui.Dialog(a.clipboardHistoryOpen, func(panel ui.Element) {
		panel.Label("Clipboard History")
		panel.Style(s.Width(620), s.MaxHeight(560), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icPaste, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Clipboard History").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Clipboard History").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.clipboardHistoryOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("Recent clipboard entries, newest first. Click an entry to paste it at the cursor.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.MaxHeight(390), s.Background(s.Palette.Background), s.Radius(6),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			ui.Show(func() bool { return len(a.clipboardHistorySig.Get()) == 0 }, func() {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Padding(20)).Children(func() {
					ui.Text("No clipboard history yet").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
					ui.Text("Copy text in MyGoPad or another app to fill the list.").
						Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Padding(4), s.Width(s.Fill)).Children(func() {
					ui.For(a.clipboardHistorySig, func(item string) string { return item }, func(item string) {
						label := clipboardHistoryLabel(item)
						ui.Row().Label(label).Role(ui.RoleButton).Focusable().
							Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(5, 10), s.Width(s.Fill),
								s.Radius(4), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
							OnClick(func() { a.pasteClipboardHistoryItem(item) }).Children(func() {
							iconEl(icPaste, 13).Style(s.TextColor(s.Palette.Accent))
							ui.Text(label).Style(s.FontSize(12), s.Grow(1), s.SingleLine(true), s.NoWrap(true))
						})
					})
				})
			})
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Button("Clear History").OnClick(func() { a.clearClipboardHistory() })
			ui.Box().Style(s.Grow(1))
			ui.Button("Close").OnClick(func() { a.clipboardHistoryOpen.Set(false) })
		})
	})
}
