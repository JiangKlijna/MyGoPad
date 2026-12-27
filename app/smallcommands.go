package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// tabListItem is one row of the Tab List dialog: an open tab sorted by
// title, like BowPad's Tabs drop-down gallery.
type tabListItem struct {
	ID     int
	Title  string
	Path   string
	Detail string
	Active bool
}

// compactTabPath shortens a folder path to at most max runes by replacing
// the middle with an ellipsis, keeping the end (the parent folder name)
// visible.
func compactTabPath(p string, max int) string {
	if p == "" || max <= 1 {
		return p
	}
	r := []rune(p)
	if len(r) <= max {
		return p
	}
	if max < 5 {
		return "…" + string(r[len(r)-(max-1):])
	}
	head := max / 3
	tail := max - head - 1
	return string(r[:head]) + "…" + string(r[len(r)-tail:])
}

// tabListEntries builds the sorted Tab List rows. Tabs with identical titles
// get their parent folder appended so they can be told apart (BowPad does
// the same with PathCompactPathEx).
func tabListEntries(docs []*Document, active *Document) []tabListItem {
	counts := make(map[string]int, len(docs))
	items := make([]tabListItem, 0, len(docs))
	for _, d := range docs {
		title := d.displayName()
		counts[title]++
		items = append(items, tabListItem{ID: d.ID, Title: title, Path: d.Path, Active: d == active})
	}
	for i := range items {
		if counts[items[i].Title] > 1 && items[i].Path != "" {
			items[i].Detail = compactTabPath(filepath.Dir(items[i].Path), 34)
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})
	return items
}

// openTabList computes the current tab list and opens the Tab List dialog.
func (a *App) openTabList() {
	if len(a.docs.Peek()) == 0 {
		return
	}
	a.tabListItems.Set(tabListEntries(a.docs.Peek(), a.active.Peek()))
	a.tabListOpen.Set(true)
}

// chooseTabListItem closes the Tab List dialog and activates the chosen tab.
func (a *App) chooseTabListItem(id int) {
	a.tabListOpen.Set(false)
	for _, d := range a.docs.Peek() {
		if d.ID == id {
			a.activateDocument(d)
			return
		}
	}
}

// tabListDialog renders the Tab List dialog.
func (a *App) tabListDialog() {
	ui.Dialog(a.tabListOpen, func(panel ui.Element) {
		panel.Label("Tab List")
		panel.Style(s.Width(620), s.MaxHeight(600), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icList, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Tabs").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Tab List").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.tabListOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("All open tabs, sorted by title. Click a tab to switch to it.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.MaxHeight(440), s.Background(s.Palette.Background), s.Radius(6),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Padding(4), s.Width(s.Fill)).Children(func() {
					ui.For(a.tabListItems, func(it tabListItem) string {
						return strconv.Itoa(it.ID) + "|" + it.Title + "|" + it.Detail
					}, func(it tabListItem) {
						row := ui.Row().Label(it.Title).Role(ui.RoleButton).Focusable().
							Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(5, 10), s.Width(s.Fill),
								s.Radius(4), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
						if it.Active {
							row = row.Style(s.Background(s.Palette.SurfacePressed))
						}
						row.OnClick(func() { a.chooseTabListItem(it.ID) }).Children(func() {
							iconEl(icFile, 14).Style(s.TextColor(s.Palette.Accent))
							ui.Text(it.Title).Style(s.FontSize(13), s.FontWeight(s.Medium), s.Grow(1), s.NoWrap(true), s.SingleLine(true))
							if it.Detail != "" {
								ui.Text(it.Detail).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
							}
							if it.Active {
								ui.Text("active").Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
							}
						})
					})
				})
			})
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Button("Close").OnClick(func() { a.tabListOpen.Set(false) })
		})
	})
}

// editAtEndOfSelectedLines puts a caret at the end of every line touched by
// a non-empty selection, as BowPad's "Edit at end of selected lines" does.
func (a *App) editAtEndOfSelectedLines() {
	d := a.active.Peek()
	if d == nil {
		return
	}
	snap := d.Buf.Snapshot()
	n := snap.LineCount()
	if n == 0 {
		return
	}
	lo, hi := snap.Len(), -1
	for _, sel := range d.St.Selections() {
		if sel.Anchor == sel.Head {
			continue
		}
		x, y := sel.Anchor, sel.Head
		if x > y {
			x, y = y, x
		}
		if x < lo {
			lo = x
		}
		if y > hi {
			hi = y
		}
	}
	if hi < 0 {
		return
	}
	clamp := func(off int) int { return max(0, min(off, snap.Len())) }
	first := snap.LineOf(clamp(lo))
	last := snap.LineOf(clamp(hi))
	first = max(0, min(first, n-1))
	last = max(0, min(last, n-1))
	if last < first {
		last = first
	}
	carets := make([]editor.Selection, 0, last-first+1)
	for line := first; line <= last; line++ {
		end := snap.LineEnd(line)
		carets = append(carets, editor.Selection{Anchor: end, Head: end})
	}
	if len(carets) > 0 {
		d.St.SetSelections(carets...)
	}
}

// deleteActiveFile asks for confirmation, closes the active file's tab
// without saving, and sends the file to the Recycle Bin (BowPad's File
// Delete command).
func (a *App) deleteActiveFile() {
	d := a.active.Peek()
	if d == nil || d.Path == "" {
		return
	}
	path := d.Path
	name := filepath.Base(path)
	a.runAsync(func() {
		res, err := a.pickMessage(mygo.MessageOptions{
			Parent:        a.win,
			Type:          mygo.MessageWarning,
			Title:         "Delete file",
			Message:       fmt.Sprintf("Are you sure you want to delete the file '%s'?", name),
			Detail:        "The file will be moved to the Recycle Bin.",
			Buttons:       []string{"Cancel", "Delete"},
			DefaultButton: 0,
			CancelButton:  0,
		})
		if err != nil || res.Button != 1 {
			return
		}
		a.uiDo(func() {
			if cur := a.findDocByPath(path); cur != nil {
				a.closeDocumentWithoutSaving(cur)
			}
			trash := a.trashFile
			if trash == nil {
				trash = platformTrashFile
			}
			if err := trash(path); err != nil {
				a.reportError("Delete File", err)
				return
			}
			a.toast("Deleted " + name)
		})
	})
}

// showActiveProperties opens the system file properties dialog for the
// active file.
func (a *App) showActiveProperties() {
	d := a.active.Peek()
	if d == nil || d.Path == "" {
		return
	}
	show := a.showProperties
	if show == nil {
		show = platformShowFileProperties
	}
	if err := show(d.Path); err != nil {
		a.reportError("Show File Properties", err)
	}
}

func onOff(v bool) string {
	if v {
		return "On"
	}
	return "Off"
}

// toggleAutoSave flips BowPad's "Auto save" option (save modified files on
// tab switch and close).
func (a *App) toggleAutoSave() {
	next := a.cfg
	next.AutoSave = !next.AutoSave
	a.setSettings(next)
	a.toast("Auto save on tab switch and close: " + onOff(next.AutoSave))
}

// toggleAutoBraces flips automatic closing of brackets and quotes.
func (a *App) toggleAutoBraces() {
	next := a.cfg
	next.AutoBraces = !next.AutoBraces
	a.setSettings(next)
	a.toast("Auto braces: " + onOff(next.AutoBraces))
}

// toggleAutoComplete flips autocompletion and snippets.
func (a *App) toggleAutoComplete() {
	next := a.cfg
	next.AutoComplete = !next.AutoComplete
	a.setSettings(next)
	a.toast("Autocomplete: " + onOff(next.AutoComplete))
}

// toggleRestoreSession flips BowPad's "Load session on start" option.
func (a *App) toggleRestoreSession() {
	next := a.cfg
	next.RestoreSession = !next.RestoreSession
	a.setSettings(next)
	a.toast("Load session on start: " + onOff(next.RestoreSession))
}

// toggleSessionBackup flips BowPad's "Auto-save on close" option: back up
// unsaved buffers when closing and restore them as modified next time.
func (a *App) toggleSessionBackup() {
	next := a.cfg
	next.SessionBackup = !next.SessionBackup
	a.setSettings(next)
	a.toast("Session backup on close: " + onOff(next.SessionBackup))
}

// toggleSpellCheckAll flips whether code languages check every word (on) or
// only comments and strings (off), as BowPad's "Only comments" toggle.
func (a *App) toggleSpellCheckAll() {
	next := a.cfg
	next.SpellCheckAll = !next.SpellCheckAll
	a.setSettings(next)
	a.toast("Check all words (including code): " + onOff(next.SpellCheckAll))
}

// toggleSpellCheckUpper flips whether words with uppercase letters are
// spell-checked, as BowPad's "Include uppercase" toggle.
func (a *App) toggleSpellCheckUpper() {
	next := a.cfg
	next.SpellCheckUppercase = !next.SpellCheckUppercase
	a.setSettings(next)
	a.toast("Check words with uppercase letters: " + onOff(next.SpellCheckUppercase))
}
