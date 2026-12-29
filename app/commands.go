package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"
)

// cmdDef describes one command offered by the command palette, the ribbon
// overflow and the tests.
type cmdDef struct {
	ID       string
	Title    string
	Group    string
	Keywords string
	Shortcut ui.KeyShortcut
	Run      func()
	Enabled  func() bool
}

func sc(mods ui.Modifiers, key ui.Key) ui.KeyShortcut {
	return ui.KeyShortcut{Mods: mods, Key: key}
}

// commandDefs returns every command of the app. Enabled callbacks read
// signals so palette items stay in step with the active document.
func (a *App) commandDefs() []cmdDef {
	hasDoc := func() bool { return a.active.Get() != nil }
	hasPath := func() bool {
		d := a.active.Get()
		return d != nil && d.Path != ""
	}
	notRO := func() bool {
		d := a.active.Get()
		return d != nil && !d.ReadOnly
	}
	canUndo := func() bool {
		d := a.active.Get()
		if d == nil {
			return false
		}
		d.St.Version()
		return d.Buf.CanUndo()
	}
	canRedo := func() bool {
		d := a.active.Get()
		if d == nil {
			return false
		}
		d.St.Version()
		return d.Buf.CanRedo()
	}
	hasSel := func() bool {
		d := a.active.Get()
		if d == nil {
			return false
		}
		d.St.Selections()
		return d.St.SelectedText() != ""
	}
	anyDirty := func() bool {
		for _, d := range a.docs.Get() {
			if d.Dirty.Get() {
				return true
			}
		}
		return false
	}
	defs := []cmdDef{
		// File.
		{ID: "file.new", Group: "File", Title: "New File", Keywords: "new tab document untitled", Shortcut: sc(ui.Cmd, ui.KeyN), Run: func() { a.newUntitled() }},
		{ID: "file.newCopy", Group: "File", Title: "New Copy", Keywords: "duplicate clone copy document untitled", Run: a.newCopyActive, Enabled: hasDoc},
		{ID: "file.newDefault", Group: "File", Title: "Set Default Encoding and Line Ending…", Keywords: "new defaults eol encoding", Run: func() { a.settingsOpen.Set(true) }},
		{ID: "file.open", Group: "File", Title: "Open File…", Keywords: "open read browse", Shortcut: sc(ui.Cmd, ui.KeyO), Run: a.openFilesDialog},
		{ID: "file.loadSession", Group: "File", Title: "Load Last Session", Keywords: "session restore reopen last files", Run: func() {
			a.restoreSession()
			a.toast("Loaded last session")
		}},
		{ID: "file.random", Group: "File", Title: "Open Random File", Keywords: "random shuffle browse next file folder", Run: a.randomFileActive, Enabled: hasPath},
		{ID: "file.save", Group: "File", Title: "Save", Keywords: "write store", Shortcut: sc(ui.Cmd, ui.KeyS), Run: a.saveActive, Enabled: func() bool {
			d := a.active.Get()
			return d != nil && (d.Dirty.Get() || d.Path == "")
		}},
		{ID: "file.saveAs", Group: "File", Title: "Save As…", Keywords: "save as copy path", Shortcut: sc(ui.Cmd|ui.Alt, ui.KeyS), Run: a.saveActiveAs, Enabled: hasDoc},
		{ID: "file.saveAll", Group: "File", Title: "Save All", Keywords: "write all files", Shortcut: sc(ui.Cmd|ui.Shift, ui.KeyS), Run: a.saveAllInteractive, Enabled: anyDirty},
		{ID: "file.saveAuto", Group: "File", Title: "Auto Save on Switch and Close", Keywords: "autosave automatic save tab switch close", Run: a.toggleAutoSave},
		{ID: "file.sessionBackup", Group: "File", Title: "Auto-save on Close (Session Backup)", Keywords: "session backup unsaved modified close restore dirty buffers", Run: a.toggleSessionBackup},
		{ID: "file.reload", Group: "File", Title: "Reload from Disk", Keywords: "refresh file revert f5", Shortcut: sc(0, ui.KeyF5), Run: a.reloadActive, Enabled: hasPath},
		{ID: "file.delete", Group: "File", Title: "Delete File", Keywords: "remove trash recycle bin delete current tab", Run: a.deleteActiveFile, Enabled: hasPath},
		{ID: "file.properties", Group: "File", Title: "Show File Properties", Keywords: "properties details attributes windows", Run: a.showActiveProperties, Enabled: func() bool {
			return hasPath() && (a.filePropsSupported == nil || a.filePropsSupported())
		}},
		{ID: "file.print", Group: "File", Title: "Print…", Keywords: "printer paper output setup dialog", Shortcut: sc(ui.Cmd, ui.KeyP), Run: a.printActive, Enabled: hasDoc},
		{ID: "file.printNow", Group: "File", Title: "Print Now", Keywords: "printer default quick without dialog", Run: a.printNow, Enabled: hasDoc},
		{ID: "file.printPreview", Group: "File", Title: "Print Preview", Keywords: "printer page layout margins line numbers", Run: a.openPrintPreview, Enabled: hasDoc},
		{ID: "file.pageSetup", Group: "File", Title: "Page Setup…", Keywords: "printer margins page setup", Run: a.openPageSetup},
		{ID: "file.close", Group: "File", Title: "Close Tab", Keywords: "close document window", Shortcut: sc(ui.Cmd, ui.KeyW), Run: func() { a.requestCloseDocument(a.active.Peek()) }, Enabled: hasDoc},
		{ID: "file.closeAll", Group: "File", Title: "Close All Tabs", Keywords: "close everything window", Run: func() { a.requestCloseAllThen(nil) }, Enabled: hasDoc},
		{ID: "file.closeOthers", Group: "File", Title: "Close Other Tabs", Keywords: "close others documents", Run: a.closeOtherDocuments, Enabled: func() bool { return len(a.docs.Get()) > 1 }},
		{ID: "file.readOnly", Group: "File", Title: "Toggle Read-only", Keywords: "write protect lock readonly", Run: a.toggleReadOnlyActive, Enabled: hasDoc},
		{ID: "file.copyPath", Group: "File", Title: "Copy Full Path", Keywords: "clipboard path", Run: func() { a.copyPath(a.active.Peek()) }, Enabled: hasPath},
		{ID: "file.copyName", Group: "File", Title: "Copy File Name", Keywords: "clipboard name", Run: func() { a.copyName(a.active.Peek()) }, Enabled: hasDoc},
		{ID: "file.copyDir", Group: "File", Title: "Copy Folder Path", Keywords: "clipboard directory", Run: func() { a.copyDir(a.active.Peek()) }, Enabled: hasPath},
		{ID: "file.reveal", Group: "File", Title: "Reveal in File Explorer", Keywords: "explorer finder folder show", Run: func() { a.revealInExplorer(a.active.Peek()) }, Enabled: hasPath},
		{ID: "file.exit", Group: "File", Title: "Exit", Keywords: "quit close application", Shortcut: sc(ui.Cmd, ui.KeyQ), Run: a.quitApp},

		// Edit.
		{ID: "edit.undo", Group: "Edit", Title: "Undo", Keywords: "revert back", Shortcut: sc(ui.Cmd, ui.KeyZ), Run: a.undo, Enabled: canUndo},
		{ID: "edit.redo", Group: "Edit", Title: "Redo", Keywords: "forward repeat", Shortcut: sc(ui.Cmd, ui.KeyY), Run: a.redo, Enabled: canRedo},
		{ID: "edit.cut", Group: "Edit", Title: "Cut", Keywords: "clipboard scissors", Shortcut: sc(ui.Cmd, ui.KeyX), Run: a.cut, Enabled: func() bool { return notRO() && hasSel() }},
		{ID: "edit.copy", Group: "Edit", Title: "Copy", Keywords: "clipboard duplicate", Shortcut: sc(ui.Cmd, ui.KeyC), Run: a.copySel, Enabled: hasSel},
		{ID: "edit.paste", Group: "Edit", Title: "Paste", Keywords: "clipboard insert", Shortcut: sc(ui.Cmd, ui.KeyV), Run: a.paste, Enabled: notRO},
		{ID: "edit.pasteHistory", Group: "Edit", Title: "Show Clipboard History", Keywords: "clipboard history paste recent entries", Run: a.openClipboardHistory, Enabled: hasDoc},
		{ID: "edit.delete", Group: "Edit", Title: "Delete", Keywords: "remove clear", Shortcut: sc(0, ui.KeyDelete), Run: a.deleteSel, Enabled: func() bool { return notRO() && hasSel() }},
		{ID: "edit.selectAll", Group: "Edit", Title: "Select All", Keywords: "everything selection", Shortcut: sc(ui.Cmd, ui.KeyA), Run: a.selectAll, Enabled: hasDoc},
		{ID: "edit.selectNext", Group: "Edit", Title: "Select Next Occurrence", Keywords: "multi cursor selection", Run: func() { a.runEditor(editor.SelectNext) }, Enabled: hasDoc},
		{ID: "edit.editSelection", Group: "Edit", Title: "Edit Selection (All Occurrences)", Keywords: "multi edit cursor occurrences", Shortcut: sc(ui.Cmd|ui.Shift, ui.KeyL), Run: a.editSelection, Enabled: hasSel},
		{ID: "edit.endOfSelectedLines", Group: "Edit", Title: "Edit at End of Selected Lines", Keywords: "multi cursor line end carets selection", Run: a.editAtEndOfSelectedLines, Enabled: hasDoc},
		{ID: "edit.find", Group: "Edit", Title: "Find…", Keywords: "search locate", Shortcut: sc(ui.Cmd, ui.KeyF), Run: func() { a.findReplace(false) }, Enabled: hasDoc},
		{ID: "edit.replace", Group: "Edit", Title: "Find and Replace…", Keywords: "search substitute", Shortcut: sc(ui.Cmd, ui.KeyH), Run: func() { a.findReplace(true) }, Enabled: hasDoc},
		{ID: "edit.findNext", Group: "Edit", Title: "Find Next", Keywords: "search next f3", Shortcut: sc(0, ui.KeyF3), Run: a.findNext, Enabled: hasDoc},
		{ID: "edit.findPrev", Group: "Edit", Title: "Find Previous", Keywords: "search previous", Shortcut: sc(ui.Shift, ui.KeyF3), Run: a.findPrevious, Enabled: hasDoc},
		{ID: "edit.findSelNext", Group: "Edit", Title: "Find Selected Next", Keywords: "search selection", Shortcut: sc(ui.Cmd, ui.KeyF3), Run: a.findSelectedNext, Enabled: hasDoc},
		{ID: "edit.findSelPrev", Group: "Edit", Title: "Find Selected Previous", Keywords: "search selection", Shortcut: sc(ui.Cmd|ui.Shift, ui.KeyF3), Run: a.findSelectedPrevious, Enabled: hasDoc},
		{ID: "edit.findInFiles", Group: "Edit", Title: "Find in Files…", Keywords: "search folder directory grep", Shortcut: sc(ui.Alt, ui.KeyO), Run: a.openFindFiles},
		{ID: "edit.findFile", Group: "Edit", Title: "Find File…", Keywords: "locate file name quick open search folder wildcard", Run: a.openFindFile},
		{ID: "edit.regexCapture", Group: "Edit", Title: "Regex Capture…", Keywords: "regular expression extract group capture", Run: a.openRegexCapture, Enabled: hasDoc},
		{ID: "edit.gotoLine", Group: "Edit", Title: "Go to Line…", Keywords: "jump line number", Shortcut: sc(ui.Cmd, ui.KeyG), Run: a.openGotoLine, Enabled: hasDoc},
		{ID: "edit.gotoSymbol", Group: "Edit", Title: "Go to Symbol…", Keywords: "function class list outline", Shortcut: sc(0, ui.KeyF2), Run: a.openSymbols, Enabled: hasDoc},
		{ID: "edit.gotoBrace", Group: "Edit", Title: "Go to Matching Brace", Keywords: "bracket bracket pair", Shortcut: sc(ui.Cmd, ui.KeyB), Run: a.gotoBrace, Enabled: hasDoc},
		{ID: "edit.cursorPrev", Group: "Edit", Title: "Previous Cursor Position", Keywords: "history back navigate", Shortcut: sc(ui.Alt, ui.KeyLeft), Run: a.cursorPrevious, Enabled: hasDoc},
		{ID: "edit.cursorNext", Group: "Edit", Title: "Next Cursor Position", Keywords: "history forward navigate", Shortcut: sc(ui.Alt, ui.KeyRight), Run: a.cursorNext, Enabled: hasDoc},
		{ID: "edit.bookmarkToggle", Group: "Edit", Title: "Toggle Bookmark", Keywords: "mark line favorite", Shortcut: sc(ui.Cmd, ui.KeyM), Run: a.toggleBookmark, Enabled: hasDoc},
		{ID: "edit.bookmarkNext", Group: "Edit", Title: "Next Bookmark", Keywords: "mark jump navigate", Shortcut: sc(ui.Cmd, ui.KeyPeriod), Run: a.bookmarkNext, Enabled: hasDoc},
		{ID: "edit.bookmarkPrev", Group: "Edit", Title: "Previous Bookmark", Keywords: "mark jump navigate", Shortcut: sc(ui.Cmd, ui.KeyComma), Run: a.bookmarkPrev, Enabled: hasDoc},
		{ID: "edit.bookmarkClear", Group: "Edit", Title: "Clear All Bookmarks", Keywords: "mark remove", Run: a.clearBookmarks, Enabled: hasDoc},
		{ID: "edit.comment", Group: "Edit", Title: "Comment Lines", Keywords: "toggle code comment", Shortcut: sc(ui.Cmd, ui.KeySlash), Run: a.commentActive, Enabled: notRO},
		{ID: "edit.uncomment", Group: "Edit", Title: "Uncomment Lines", Keywords: "code uncomment", Run: a.uncommentActive, Enabled: notRO},
		{ID: "edit.duplicate", Group: "Edit", Title: "Duplicate Line", Keywords: "copy line down", Run: a.duplicateLine, Enabled: notRO},
		{ID: "edit.deleteLine", Group: "Edit", Title: "Delete Line", Keywords: "remove line", Shortcut: sc(ui.Cmd, ui.KeyD), Run: func() { a.runEditor(editor.DeleteLine) }, Enabled: notRO},
		{ID: "edit.moveLineUp", Group: "Edit", Title: "Move Line Up", Keywords: "swap lines", Shortcut: sc(ui.Alt, ui.KeyUp), Run: func() { a.runEditor(editor.MoveLinesUp) }, Enabled: notRO},
		{ID: "edit.moveLineDown", Group: "Edit", Title: "Move Line Down", Keywords: "swap lines", Shortcut: sc(ui.Alt, ui.KeyDown), Run: func() { a.runEditor(editor.MoveLinesDown) }, Enabled: notRO},
		{ID: "edit.splitLine", Group: "Edit", Title: "Split Line", Keywords: "newline break", Run: func() { a.runEditor(editor.Newline) }, Enabled: notRO},
		{ID: "edit.joinLine", Group: "Edit", Title: "Join Lines", Keywords: "merge line", Shortcut: sc(ui.Cmd, ui.KeyJ), Run: func() { a.runEditor(editor.JoinLines) }, Enabled: notRO},
		{ID: "edit.sort", Group: "Edit", Title: "Sort Lines…", Keywords: "order ascending descending numeric", Run: a.openSortDialog, Enabled: hasDoc},
		{ID: "edit.removeEmpty", Group: "Edit", Title: "Remove Empty Lines", Keywords: "blank delete", Run: a.removeEmptyActive, Enabled: notRO},
		{ID: "edit.upper", Group: "Edit", Title: "Convert to Uppercase", Keywords: "case capital", Shortcut: sc(ui.Cmd|ui.Shift, ui.KeyU), Run: a.upperActive, Enabled: notRO},
		{ID: "edit.lower", Group: "Edit", Title: "Convert to Lowercase", Keywords: "case small", Shortcut: sc(ui.Cmd, ui.KeyU), Run: a.lowerActive, Enabled: notRO},
		{ID: "edit.title", Group: "Edit", Title: "Convert to Title Case", Keywords: "case capitalize", Run: a.titleActive, Enabled: notRO},
		{ID: "edit.trim", Group: "Edit", Title: "Trim Trailing Whitespace", Keywords: "spaces end lines clean", Run: a.trimActive, Enabled: notRO},
		{ID: "edit.tabs2spaces", Group: "Edit", Title: "Tabs to Spaces", Keywords: "indent convert", Run: a.tabsToSpacesActive, Enabled: notRO},
		{ID: "edit.spaces2tabs", Group: "Edit", Title: "Spaces to Tabs", Keywords: "indent convert", Run: a.spacesToTabsActive, Enabled: notRO},
		{ID: "edit.fold", Group: "Edit", Title: "Toggle Fold at Cursor", Keywords: "collapse expand", Run: a.foldAtCursor, Enabled: hasDoc},
		{ID: "edit.foldAll", Group: "Edit", Title: "Fold All", Keywords: "collapse", Run: a.foldAll, Enabled: hasDoc},
		{ID: "edit.foldLevel1", Group: "Edit", Title: "Fold to Level 1", Keywords: "fold level collapse depth 1", Run: func() { a.foldLevel(1) }, Enabled: hasDoc},
		{ID: "edit.foldLevel2", Group: "Edit", Title: "Fold to Level 2", Keywords: "fold level collapse depth 2", Run: func() { a.foldLevel(2) }, Enabled: hasDoc},
		{ID: "edit.foldLevel3", Group: "Edit", Title: "Fold to Level 3", Keywords: "fold level collapse depth 3", Run: func() { a.foldLevel(3) }, Enabled: hasDoc},
		{ID: "edit.foldLevel4", Group: "Edit", Title: "Fold to Level 4", Keywords: "fold level collapse depth 4", Run: func() { a.foldLevel(4) }, Enabled: hasDoc},
		{ID: "edit.foldLevel5", Group: "Edit", Title: "Fold to Level 5", Keywords: "fold level collapse depth 5", Run: func() { a.foldLevel(5) }, Enabled: hasDoc},
		{ID: "edit.foldLevel6", Group: "Edit", Title: "Fold to Level 6", Keywords: "fold level collapse depth 6", Run: func() { a.foldLevel(6) }, Enabled: hasDoc},
		{ID: "edit.foldLevel7", Group: "Edit", Title: "Fold to Level 7", Keywords: "fold level collapse depth 7", Run: func() { a.foldLevel(7) }, Enabled: hasDoc},
		{ID: "edit.foldLevel8", Group: "Edit", Title: "Fold to Level 8", Keywords: "fold level collapse depth 8", Run: func() { a.foldLevel(8) }, Enabled: hasDoc},
		{ID: "edit.foldLevel9", Group: "Edit", Title: "Fold to Level 9", Keywords: "fold level collapse depth 9", Run: func() { a.foldLevel(9) }, Enabled: hasDoc},
		{ID: "edit.unfoldAll", Group: "Edit", Title: "Unfold All", Keywords: "expand", Run: a.unfoldAll, Enabled: hasDoc},
		{ID: "edit.customMark1", Group: "Edit", Title: "Custom Mark 1 (Highlight Selection)", Keywords: "custom mark highlight selection color 1", Run: func() { a.markSelection(0) }, Enabled: hasDoc},
		{ID: "edit.customMark2", Group: "Edit", Title: "Custom Mark 2 (Highlight Selection)", Keywords: "custom mark highlight selection color 2", Run: func() { a.markSelection(1) }, Enabled: hasDoc},
		{ID: "edit.customMark3", Group: "Edit", Title: "Custom Mark 3 (Highlight Selection)", Keywords: "custom mark highlight selection color 3", Run: func() { a.markSelection(2) }, Enabled: hasDoc},
		{ID: "edit.customMark4", Group: "Edit", Title: "Custom Mark 4 (Highlight Selection)", Keywords: "custom mark highlight selection color 4", Run: func() { a.markSelection(3) }, Enabled: hasDoc},
		{ID: "edit.customMarkClear", Group: "Edit", Title: "Clear Custom Marks", Keywords: "custom mark highlight clear remove all", Run: a.clearCustomMarks},
		{ID: "edit.headerSource", Group: "Edit", Title: "Switch Header / Source", Keywords: "companion cpp h", Shortcut: sc(ui.Alt, ui.KeyI), Run: a.headerSource, Enabled: hasPath},
		{ID: "edit.nextChange", Group: "Edit", Title: "Next Change", Keywords: "diff hunk git", Run: func() { a.runEditor(editor.NextHunk) }, Enabled: hasDoc},
		{ID: "edit.prevChange", Group: "Edit", Title: "Previous Change", Keywords: "diff hunk git", Run: func() { a.runEditor(editor.PreviousHunk) }, Enabled: hasDoc},
		{ID: "edit.revertChange", Group: "Edit", Title: "Revert Change", Keywords: "diff hunk discard", Run: func() { a.runEditor(editor.RevertHunk) }, Enabled: notRO},

		// View.
		{ID: "view.wordWrap", Group: "View", Title: "Toggle Word Wrap", Keywords: "soft wrap lines", Run: a.toggleWordWrap, Enabled: hasDoc},
		{ID: "view.wrapIndent", Group: "View", Title: "Toggle Wrap Indent", Keywords: "indent wrapped lines continuation print", Run: a.toggleWrapIndent, Enabled: hasDoc},
		{ID: "view.wrapIndentDeeper", Group: "View", Title: "Toggle Deeper Wrap Indent", Keywords: "indent wrapped lines continuation print mygo deeper tab", Run: a.toggleWrapIndentDeeper, Enabled: hasDoc},
		{ID: "view.fontBold", Group: "View", Title: "Toggle Bold Font", Keywords: "font bold weight text appearance", Run: a.toggleFontBold},
		{ID: "view.fontItalic", Group: "View", Title: "Toggle Italic Font", Keywords: "font italic slant text appearance", Run: a.toggleFontItalic},
		{ID: "view.whitespace", Group: "View", Title: "Cycle Whitespace Display", Keywords: "spaces tabs show", Run: a.cycleWhitespace, Enabled: hasDoc},
		{ID: "view.lineNumbers", Group: "View", Title: "Toggle Line Numbers", Keywords: "gutter numbers", Run: a.toggleLineNumbers, Enabled: hasDoc},
		{ID: "view.foldingOn", Group: "View", Title: "Folding: On", Keywords: "folding fold margin show enable markers", Run: func() { a.setFolding(true) }},
		{ID: "view.foldingOff", Group: "View", Title: "Folding: Off", Keywords: "folding fold margin hide disable markers", Run: func() { a.setFolding(false) }},
		{ID: "view.fileTree", Group: "View", Title: "Toggle File Tree", Keywords: "sidebar explorer folder", Shortcut: sc(ui.Cmd|ui.Shift, ui.KeyF), Run: a.toggleFileTree},
		{ID: "view.tabList", Group: "View", Title: "Tab List", Keywords: "tabs switch open windows list choose", Run: a.openTabList, Enabled: hasDoc},
		{ID: "view.autoBraces", Group: "View", Title: "Auto Braces", Keywords: "auto close brackets quotes parentheses", Run: a.toggleAutoBraces},
		{ID: "view.autoComplete", Group: "View", Title: "Autocomplete", Keywords: "automatic completion snippets suggestions", Run: a.toggleAutoComplete},
		{ID: "view.restoreSession", Group: "View", Title: "Load Session on Start", Keywords: "session restore startup last files", Run: a.toggleRestoreSession},
		{ID: "view.minimap", Group: "View", Title: "Toggle Minimap", Keywords: "overview code preview", Run: a.toggleMinimap, Enabled: hasDoc},
		{ID: "view.zoomIn", Group: "View", Title: "Zoom In", Keywords: "bigger font size", Shortcut: sc(ui.Cmd, ui.KeyEqual), Run: a.zoomIn, Enabled: hasDoc},
		{ID: "view.zoomOut", Group: "View", Title: "Zoom Out", Keywords: "smaller font size", Shortcut: sc(ui.Cmd, ui.KeyMinus), Run: a.zoomOut, Enabled: hasDoc},
		{ID: "view.zoomReset", Group: "View", Title: "Reset Zoom (100%)", Keywords: "actual size font", Shortcut: sc(ui.Cmd, ui.Key0), Run: a.zoomReset, Enabled: hasDoc},
		{ID: "view.themeLight", Group: "View", Title: "Appearance: Light", Keywords: "appearance day white variant theme", Run: func() { a.setThemeVariant(themeVariantLight) }},
		{ID: "view.themeDark", Group: "View", Title: "Appearance: Dark", Keywords: "appearance night black variant theme", Run: func() { a.setThemeVariant(themeVariantDark) }},
		{ID: "view.themeSystem", Group: "View", Title: "Appearance: Follow System", Keywords: "appearance auto system variant theme", Run: func() { a.setThemeVariant(themeVariantSystem) }},
		{ID: "view.themeGallery", Group: "View", Title: "Theme Gallery…", Keywords: "appearance themes colors palette choose scheme vs code eclipse idea", Run: func() { a.themeGalleryOpen.Set(true) }},
		{ID: "view.ribbonSmall", Group: "View", Title: "Ribbon Size: Small", Keywords: "ribbon toolbar compact dense small icons", Run: func() { a.setRibbonSize(ribbonSizeSmall) }},
		{ID: "view.ribbonDefault", Group: "View", Title: "Ribbon Size: Default", Keywords: "ribbon toolbar normal medium default icons", Run: func() { a.setRibbonSize(ribbonSizeDefault) }},
		{ID: "view.ribbonLarge", Group: "View", Title: "Ribbon Size: Large", Keywords: "ribbon toolbar big large icons touch", Run: func() { a.setRibbonSize(ribbonSizeLarge) }},
		{ID: "view.toggleTheme", Group: "View", Title: "Toggle Light / Dark Theme", Keywords: "appearance switch", Shortcut: sc(ui.Cmd|ui.Alt, ui.KeyD), Run: a.toggleLightDarkTheme},
		{ID: "view.summary", Group: "View", Title: "Document Summary…", Keywords: "statistics info word count", Shortcut: sc(ui.Alt, ui.KeyW), Run: func() { a.summaryOpen.Set(true) }, Enabled: hasDoc},
		{ID: "view.fullScreen", Group: "View", Title: "Toggle Full Screen", Keywords: "maximize window f11", Shortcut: sc(0, ui.KeyF11), Run: a.toggleFullScreen},

		// Tools.
		{ID: "tools.openSelection", Group: "Tools", Title: "Open Selection as URL or File", Keywords: "link browser path", Run: a.openSelection, Enabled: hasSel},
		{ID: "tools.explorer", Group: "Tools", Title: "Open Containing Folder", Keywords: "explorer directory", Run: a.exploreActiveDir, Enabled: hasPath},
		{ID: "tools.console", Group: "Tools", Title: "Open Console Here", Keywords: "terminal cmd powershell shell", Run: a.openConsoleActive, Enabled: hasPath},
		{ID: "tools.gc", Group: "Tools", Title: "Run Garbage Collection (GC)", Keywords: "gc garbage collect memory free cleanup", Run: a.runGC},

		// Settings and help.
		{ID: "tools.spellCheck", Group: "Tools", Title: "Toggle Spell Check", Keywords: "spelling dictionary misspelled words", Run: a.toggleSpellCheck},
		{ID: "tools.spellCheckAll", Group: "Tools", Title: "Check All Words (Including Code)", Keywords: "spelling only comments strings code text", Run: a.toggleSpellCheckAll},
		{ID: "tools.spellCheckUpper", Group: "Tools", Title: "Check Words with Uppercase Letters", Keywords: "spelling uppercase caps acronyms", Run: a.toggleSpellCheckUpper},
		{ID: "tools.styleConfigurator", Group: "Tools", Title: "Style Configurator…", Keywords: "colors syntax theme token keyword comment string", Run: a.openStyleConfigurator},
		{ID: "tools.snippets", Group: "Tools", Title: "Snippet Manager…", Keywords: "completion template user snippet", Run: a.openSnippetManager},
		{ID: "tools.plugins", Group: "Tools", Title: "Plugin Manager", Keywords: "plugin plugins manager configure extensions javascript otto command", Run: a.openPluginManager},
		{ID: "tools.shortcuts", Group: "Tools", Title: "Keyboard Shortcuts…", Keywords: "key binding keybinding override hotkey", Run: a.openShortcutEditor},
		{ID: "tools.registerContextMenu", Group: "Tools", Title: "Register Explorer Context Menu", Keywords: "explorer shell context menu windows integration register open with", Run: a.registerShellMenu, Enabled: func() bool {
			return a.shellMenuSupported != nil && a.shellMenuSupported()
		}},
		{ID: "tools.unregisterContextMenu", Group: "Tools", Title: "Unregister Explorer Context Menu", Keywords: "explorer shell context menu windows integration unregister remove", Run: a.unregisterShellMenu, Enabled: func() bool {
			return a.shellMenuSupported != nil && a.shellMenuSupported()
		}},
		{ID: "tools.registerIntegration", Group: "Tools", Title: "Register MyGoPad in Windows (Associations + Context Menu)…", Keywords: "windows integration register default open with associations file types extensions explorer context menu", Run: a.openAssociationDialog, Enabled: func() bool {
			return a.shellMenuSupported != nil && a.shellMenuSupported()
		}},
		{ID: "tools.unregisterIntegration", Group: "Tools", Title: "Unregister MyGoPad in Windows", Keywords: "windows integration unregister remove default app associations file types extensions explorer context menu", Run: a.unregisterIntegration, Enabled: func() bool {
			return a.shellMenuSupported != nil && a.shellMenuSupported()
		}},
		{ID: "settings.open", Group: "Tools", Title: "Settings…", Keywords: "preferences options configure", Run: func() { a.settingsOpen.Set(true) }},
		{ID: "help.about", Group: "Help", Title: "About MyGoPad", Keywords: "version info", Run: func() { a.aboutOpen.Set(true) }},
	}

	// Theme families (BowPad, VS Code, Eclipse, IntelliJ IDEA, Solarized):
	// choosing one keeps the current Light/Dark/Follow System appearance.
	for _, fam := range themeFamilies {
		fam := fam
		defs = append(defs, cmdDef{
			ID: "view.theme." + fam.ID, Group: "View", Title: "Theme: " + fam.Label, Keywords: themeKeywords(fam),
			Run: func() { a.setThemeFamily(fam.ID) },
		})
	}

	// Encoding commands: Load as and Convert to for each supported encoding.
	for _, enc := range EncodingNames {
		e := enc
		defs = append(defs, cmdDef{
			ID: "encoding.loadAs." + e, Group: "Encoding", Title: "Load as " + e, Keywords: "reopen decode charset " + strings.ToLower(e),
			Run: func() { a.loadAsEncodingActive(e) }, Enabled: hasPath,
		})
		defs = append(defs, cmdDef{
			ID: "encoding.convertTo." + e, Group: "Encoding", Title: "Convert to " + e, Keywords: "save encode charset " + strings.ToLower(e),
			Run: func() { a.convertEncodingActive(e) }, Enabled: hasDoc,
		})
	}
	for _, e := range []struct{ id, title, keywords, ending string }{
		{"eol.windows", "Line Endings: Windows (CRLF)", "crlf windows enter", "\r\n"},
		{"eol.unix", "Line Endings: Unix (LF)", "lf unix newline", "\n"},
		{"eol.mac", "Line Endings: Mac (CR)", "cr mac classic", "\r"},
	} {
		e := e
		defs = append(defs, cmdDef{ID: e.id, Group: "Encoding", Title: e.title, Keywords: e.keywords, Run: func() { a.setEOLActive(e.ending) }, Enabled: hasDoc})
	}
	for _, name := range languageNames() {
		n := name
		defs = append(defs, cmdDef{
			ID: "language.set." + n, Group: "Language", Title: "Language: " + n, Keywords: "syntax lexer highlight " + strings.ToLower(n),
			Run: func() { a.setLanguageActive(n) }, Enabled: hasDoc,
		})
	}
	for _, p := range a.plugins {
		p := p
		defs = append(defs, cmdDef{
			ID: "plugin:" + p.ID, Group: "Plugins", Title: p.Name,
			Keywords: "plugin " + strings.ToLower(p.Name+" "+p.Description+" "+p.Icon),
			Shortcut: parseBinding(p.Shortcut),
			Run:      func() { a.runPlugin(p) },
		})
	}
	return defs
}

// commandItems converts the command definitions and recent files into
// palette items.
func (a *App) commandItems() []command.Item {
	defs := a.commandDefs()
	items := make([]command.Item, 0, len(defs)+len(a.cfg.Recent))
	for _, d := range defs {
		item := command.Item{
			ID: d.ID, Title: d.Title, Detail: d.Group, Keywords: d.Keywords + " " + d.Group,
			Shortcut: a.commandShortcut(d.ID, d.Shortcut),
		}
		if d.Enabled != nil {
			item.Disabled = !d.Enabled()
		}
		items = append(items, item)
	}
	for _, p := range a.recentSig.Get() {
		if p == "" {
			continue
		}
		items = append(items, command.Item{ID: "recent:" + p, Title: "Open Recent: " + baseName(p), Detail: p, Keywords: "recent file open " + p})
	}
	return items
}

// runCommand runs the command with the given ID, if it exists and is
// enabled. Unknown IDs and disabled commands are ignored.
func (a *App) runCommand(id string) bool {
	for _, d := range a.commandDefs() {
		if d.ID == id {
			if d.Enabled != nil && !d.Enabled() {
				return false
			}
			d.Run()
			return true
		}
	}
	return false
}

// closeOtherDocuments closes every tab except the active one.
func (a *App) closeOtherDocuments() {
	a.closeTabsOtherThan(a.active.Peek())
}

func (a *App) toggleFullScreen() {
	if a.win != nil {
		a.win.ToggleFullScreen()
		a.fullScreenOn.Set(a.win.IsFullScreen())
		return
	}
	a.fullScreenOn.Set(!a.fullScreenOn.Peek())
}

// toggleWordWrap flips word wrap and remembers the setting.
func (a *App) toggleWordWrap() {
	a.cfg.WordWrap = !a.cfg.WordWrap
	a.wordWrapOn.Set(a.cfg.WordWrap)
	a.applyAllOptions()
	_ = saveSettings(a.configDir, a.cfg)
}

// toggleWrapIndent flips continuation-row indentation (BowPad's "indent
// wrapped lines") and remembers the setting.
func (a *App) toggleWrapIndent() {
	a.cfg.WrapIndent = !a.cfg.WrapIndent
	a.applyAllOptions()
	_ = saveSettings(a.configDir, a.cfg)
}

// toggleWrapIndentDeeper switches between MyGo's WrapIndentSame and
// WrapIndentDeeper modes (the supported alternative to BowPad's half-tab base
// indent within the MyGo editor API). Enabling it also enables wrap indent.
func (a *App) toggleWrapIndentDeeper() {
	a.cfg.WrapIndentDeeper = !a.cfg.WrapIndentDeeper
	if a.cfg.WrapIndentDeeper {
		a.cfg.WrapIndent = true
	}
	a.applyAllOptions()
	_ = saveSettings(a.configDir, a.cfg)
}

// toggleFontBold flips the editor's base font weight (BowPad's View/FontBold
// ribbon font control) and remembers the setting. It applies to every tab,
// plain text and syntax styles alike; printing uses the same base weight.
func (a *App) toggleFontBold() {
	a.cfg.FontBold = !a.cfg.FontBold
	a.applyAllOptions()
	_ = saveSettings(a.configDir, a.cfg)
}

// toggleFontItalic flips the editor's base italic face (BowPad's
// View/FontItalic) and remembers the setting.
func (a *App) toggleFontItalic() {
	a.cfg.FontItalic = !a.cfg.FontItalic
	a.applyAllOptions()
	_ = saveSettings(a.configDir, a.cfg)
}

// toggleLineNumbers flips line numbers and remembers the setting.
func (a *App) toggleLineNumbers() {
	a.cfg.LineNumbers = !a.cfg.LineNumbers
	a.lineNumbersOn.Set(a.cfg.LineNumbers)
	a.applyAllOptions()
	_ = saveSettings(a.configDir, a.cfg)
}

// toggleMinimap shows or hides the editor minimap and remembers the choice.
func (a *App) toggleMinimap() {
	a.cfg.Minimap = !a.cfg.Minimap
	a.minimapOn.Set(a.cfg.Minimap)
	_ = saveSettings(a.configDir, a.cfg)
}

// cycleWhitespace moves the whitespace display through selection, all,
// trailing and none.
func (a *App) cycleWhitespace() {
	order := []string{"selection", "all", "trailing", "none"}
	next := order[0]
	for i, v := range order {
		if v == a.cfg.ShowWhitespace {
			next = order[(i+1)%len(order)]
			break
		}
	}
	a.cfg.ShowWhitespace = next
	a.whitespaceMode.Set(next)
	a.applyAllOptions()
	_ = saveSettings(a.configDir, a.cfg)
}

// baseName returns the last path element of p, accepting either slash.
func baseName(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[i+1:]
	}
	return p
}
