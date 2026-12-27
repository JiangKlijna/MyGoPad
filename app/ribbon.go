package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// ribbon renders the top bar: the merged Edit (file/edit) and View tabs, a
// command-palette button and settings shortcut, with the selected tab's ribbon
// below. Clicking the active tab again hides or shows the ribbon body.
func (a *App) ribbon() {
	// The ribbon is rebuilt when the ribbon size changes, so every control and
	// icon is recreated with the selected size's metrics.
	ui.DynamicOn(a.ribbonSizeSig.Get, func(_ string) {
		m := a.ribbonMetrics()
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
			ui.Row().Style(a.ribbonTopStyle()).Children(func() {
				a.ribbonTabButton(0, "Edit")
				a.ribbonTabButton(1, "View")
				ui.Box().Style(s.Grow(1))

				ui.Button("").Label("Command Palette").Tooltip("Search every command (Ctrl+Shift+P)").Style(a.ribbonPaletteButtonStyle()).
					OnClick(func() { a.palOpen.Set(true) }).Children(func() {
					tintedIconEl(icFind, m.topIcon)
					ui.Text("Commands").Style(s.FontSize(m.paletteFont))
					ui.Text("Ctrl+Shift+P").Style(s.FontSize(max(7, m.paletteFont-1)), s.TextColor(s.Palette.TextMuted))
				})
				a.ribQAT("Settings", icSettings, func() { a.settingsOpen.Set(true) })
			})
			ui.Show(func() bool { return !a.ribbonCollapsed.Get() }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				ui.Box().Style(s.Width(s.Fill), s.Background(s.Palette.Surface)).Children(func() {
					ui.Show(func() bool { return a.ribbonTab.Get() == 0 }, a.ribbonEdit)
					ui.Show(func() bool { return a.ribbonTab.Get() == 1 }, a.ribbonView)
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
			})
		})
	})
}

// ribbonEdit renders the merged Edit tab in a compact grid of icon-and-label
// buttons: file, editing, search, navigation, formatting, code and encoding
// commands arranged in short columns so the bar fits without a long horizontal
// strip.
func (a *App) ribbonEdit() {
	ui.Row().Style(a.ribbonBodyStyle()).Label("Edit ribbon").Children(func() {
		a.ribbonGroupColumn("File", func() {
			// Six buttons, two per row and three rows: New/Open, Save/Save As,
			// Save All/Reload.
			a.ribbonChipCol(func() {
				a.ribbonChip("New", icNew, func() { a.newUntitled() })
				a.ribbonChip("Save", icSave, a.saveActive).Disabled(a.noDoc)
				a.ribbonChip("Save All", icSaveAll, a.saveAllInteractive).Disabled(a.noDoc)
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("Open", icOpen, a.openFilesDialog)
				a.ribbonChip("Save As", icSaveAs, a.saveActiveAs).Disabled(a.noDoc)
				a.ribbonChip("Reload", icReload, a.reloadActive).Disabled(a.noPath)
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Editing", func() {
			a.ribbonChipCol(func() {
				a.ribbonChip("Paste", icPaste, a.paste).Disabled(a.activeReadOnly)
				a.ribbonChip("Cut", icCut, a.cut).Disabled(a.activeReadOnly)
				a.ribbonChip("Copy", icCopy, a.copySel).Disabled(a.noDoc)
				a.ribbonChip("Select All", icSelection, a.selectAll).Disabled(a.noDoc)
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("Duplicate", icCopy, a.duplicateLine).Disabled(a.activeReadOnly)
				a.ribbonChip("Delete Line", icDelete, func() { a.runEditor(editor.DeleteLine) }).Disabled(a.activeReadOnly)
				a.ribbonChip("Edit Selection", icEditPencil, a.editSelection).Disabled(a.noDoc)
				a.ribbonChip("Edit at End", icEditPencil, a.editAtEndOfSelectedLines).Disabled(a.noDoc)
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("Undo", icUndo, a.undo).Disabled(a.cannotUndo)
				a.ribbonChip("Redo", icRedo, a.redo).Disabled(a.cannotRedo)
				a.ribbonChip("Delete File", icDelete, a.deleteActiveFile).Disabled(a.noPath)
				a.ribbonChip("History", icList, a.openClipboardHistory).Disabled(a.noDoc)
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Search", func() {
			// Paired rows: Find/Replace, Find Previous/Find Next,
			// Find in Files/Find File, then Regex Capture.
			a.ribbonChipCol(func() {
				a.ribbonChip("Find", icFind, func() { a.findReplace(false) }).Disabled(a.noDoc)
				a.ribbonChip("Find Previous", icFindPrev, a.findPrevious).Disabled(a.noDoc)
				a.ribbonChip("Find in Files", icFindSel, a.openFindFiles)
				a.ribbonChip("Regex Capture", icRegex, a.openRegexCapture).Disabled(a.noDoc)
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("Replace", icReplace, func() { a.findReplace(true) }).Disabled(a.noDoc)
				a.ribbonChip("Find Next", icFindNext, a.findNext).Disabled(a.noDoc)
				a.ribbonChip("Find File", icFolderOp, a.openFindFile)
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Go To & Bookmarks", func() {
			a.ribbonChipCol(func() {
				a.ribbonChip("Go to Line", icGoto, a.openGotoLine).Disabled(a.noDoc)
				a.ribbonChip("Go to Symbol", icCode, a.openSymbols).Disabled(a.noDoc)
				a.ribbonChip("Bookmark", icBookmark, a.toggleBookmark).Disabled(a.noDoc)
				a.ribbonChip("Clear Marks", icBookmarkX, a.clearBookmarks).Disabled(a.noDoc)
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("Previous", icFindPrev, a.cursorPrevious).Disabled(a.noDoc)
				a.ribbonChip("Next", icFindNext, a.cursorNext).Disabled(a.noDoc)
				a.ribbonChip("Prev Mark", icFindPrev, a.bookmarkPrev).Disabled(a.noBookmarks)
				a.ribbonChip("Next Mark", icFindNext, a.bookmarkNext).Disabled(a.noBookmarks)
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Format", func() {
			// Paired operations share a row: UPPER/lower, Tabs↔Spaces/
			// Spaces↔Tabs, Move Up/Move Down, Join Lines/No Empty Lines.
			a.ribbonChipCol(func() {
				a.ribbonChip("UPPER", icCase, a.upperActive).Disabled(a.activeReadOnly)
				a.ribbonChip("Tabs↔Spaces", icSpaces, a.tabsToSpacesActive).Disabled(a.activeReadOnly)
				a.ribbonChip("Move Up", icUp, func() { a.runEditor(editor.MoveLinesUp) }).Disabled(a.activeReadOnly)
				a.ribbonChip("Join Lines", icWrap, func() { a.runEditor(editor.JoinLines) }).Disabled(a.activeReadOnly)
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("lower", icCase, a.lowerActive).Disabled(a.activeReadOnly)
				a.ribbonChip("Spaces↔Tabs", icTabs, a.spacesToTabsActive).Disabled(a.activeReadOnly)
				a.ribbonChip("Move Down", icDown, func() { a.runEditor(editor.MoveLinesDown) }).Disabled(a.activeReadOnly)
				a.ribbonChip("No Empty Lines", icTrash, a.removeEmptyActive).Disabled(a.activeReadOnly)
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("Title", icCase, a.titleActive).Disabled(a.activeReadOnly)
				a.ribbonChip("Trim", icTrim, a.trimActive).Disabled(a.activeReadOnly)
				a.ribbonChip("Sort Lines", icSort, a.openSortDialog).Disabled(a.noDoc)
				a.ribbonChipMenu("Line Endings", icEOL, a.buildEOLMenu).Disabled(a.noDoc)
			})
		})
		a.ribDivider()
		a.ribbonGroupColumn("Code & Encoding", func() {
			// Two columns of four: code folding/comment commands and brace
			// matching, then encoding commands. Language lives in View→Syntax.
			a.ribbonChipCol(func() {
				a.ribbonChip("Comment", icComment, a.commentActive).Disabled(a.activeReadOnly)
				a.ribbonChip("Uncomment", icUncomment, a.uncommentActive).Disabled(a.activeReadOnly)
				a.ribbonChip("Fold", icChevronD, a.foldAtCursor).Disabled(a.noDoc)
				a.ribbonChip("Unfold All", icChevronR, a.unfoldAll).Disabled(a.noDoc)
			})
			a.ribbonChipCol(func() {
				a.ribbonChip("Brace Match", icCode, a.gotoBrace).Disabled(a.noDoc)
				a.ribbonChipMenu("Load as", icReload, func(m *ui.Menu) { a.buildEncodingMenu(m, true) }).Disabled(a.noPath)
				a.ribbonChipMenu("Convert to", icSaveAs, func(m *ui.Menu) { a.buildEncodingMenu(m, false) }).Disabled(a.noDoc)
				a.ribbonChip("Syntax", icCode, a.openLanguageDialog).Disabled(a.noDoc)
			})
		})
	})
}

// buildEncodingMenu fills a Load as / Convert to menu.
func (a *App) buildEncodingMenu(m *ui.Menu, load bool) {
	for _, enc := range EncodingNames {
		e := enc
		if load {
			m.Item(e).OnClick(func() { a.loadAsEncodingActive(e) })
		} else {
			m.Item(e).OnClick(func() { a.convertEncodingActive(e) })
		}
	}
}

// buildEOLMenu fills the line endings menu.
func (a *App) buildEOLMenu(m *ui.Menu) {
	cur := ""
	if d := a.active.Peek(); d != nil {
		cur = d.EOLSig.Peek()
	}
	m.Item("Windows (CRLF)").Checked(cur == "CRLF").OnClick(func() { a.setEOLActive("\r\n") })
	m.Item("Unix (LF)").Checked(cur == "LF").OnClick(func() { a.setEOLActive("\n") })
	m.Item("Mac (CR)").Checked(cur == "CR").OnClick(func() { a.setEOLActive("\r") })
}
