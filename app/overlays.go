package app

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// overlays mounts every dialog of the window and the command palette, and
// declares the command palette's items and callback.
func (a *App) overlays() {
	a.settingsDialog()
	a.themeGalleryDialog()
	a.summaryDialog()
	a.aboutDialog()
	a.symbolsDialog()
	a.languageDialog()
	a.tabListDialog()
	a.clipboardHistoryDialog()
	a.sortDialog()
	a.findFilesDialog()
	a.findFileDialog()
	a.fileOpDialog()
	a.regexCaptureDialog()
	a.snippetManagerDialog()
	a.styleConfigDialog()
	a.printPreviewDialog()
	a.pluginManagerDialog()
	a.shortcutEditorDialog()
	a.associationDialog()

	items := ui.NewMemoFunc(func() []command.Item {
		return a.commandItems()
	}, nil)
	command.Palette(a.palette, items, func(id string) {
		if path, ok := strings.CutPrefix(id, "recent:"); ok {
			if _, err := a.openPath(path); err != nil {
				a.reportError("Open "+baseName(path), err)
			}
			return
		}
		a.runCommand(id)
	})
}
