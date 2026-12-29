package app

import (
	"os"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiangklijna/MyGoPad/internal/fileicons"
)

var (
	treePaneStyle = s.Of(s.Direction(s.Vertical), s.Height(s.Fill), s.MinWidth(0),
		s.Background(s.Palette.Surface))
	treeHeaderStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.Width(s.Fill), s.Height(34),
		s.Padding(0, 8), s.NoShrink(true))
	treeRowStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Width(s.Fill), s.Height(24),
		s.Padding(0, 4), s.Radius(4), s.BorderWidth(0))
	treeRowActiveStyle = s.Of(s.Background(s.Palette.Selection))
	treeEmptyStyle     = s.Of(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(16))
)

// fileTreePane renders the folder explorer beside the editor.
func (a *App) fileTreePane() {
	ui.Column().Style(treePaneStyle).Children(func() {
		ui.Row().Style(treeHeaderStyle).Children(func() {
			tintedIconEl(icFolderOp, 15)
			// Show the folder's own name instead of a fixed "EXPLORER"
			// heading; long names truncate with the full path in the tooltip.
			ui.Text(func() string {
				r := a.rootDir.Get()
				if r == "" {
					return "Files"
				}
				return baseName(r)
			}).Label("Current folder").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
				s.SingleLine(true), s.NoWrap(true), s.Grow(1), s.MinWidth(0)).
				Tooltip(func() string {
					if r := a.rootDir.Get(); r != "" {
						return r
					}
					return "No folder shown"
				})
			a.ribQAT("Parent Folder", icUp, a.treeGoUp).Tooltip("Go to parent folder").
				Disabled(func() bool { return a.treeParentDir() == "" })
			a.ribQAT("New File in Tree", icFilePlus, func() { a.beginTreeNewFile(a.treeTargetDir()) }).Tooltip("New file in this folder").Disabled(a.noPath)
			a.ribQAT("New Folder in Tree", icFolder, func() { a.beginTreeNewFolder(a.treeTargetDir()) }).Tooltip("New folder in this folder").Disabled(a.noPath)
			a.ribQAT("Refresh Tree", icReload, a.refreshTree).Tooltip("Refresh folder").Disabled(a.noPath)
			a.ribQAT("Close File Tree", icClose, func() { a.setFileTreeOpen(false) }).Tooltip("Close file tree")
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		ui.Show(func() bool { return a.rootDir.Get() != "" }, a.treeBody, a.treeEmpty)
	})
}

// treeBody renders the files beside the active document.
func (a *App) treeBody() {
	tree := ui.Tree(a.treeRoots,
		func(n *treeNode) string { return n.Path },
		func(n *treeNode) []*treeNode { return n.Kids },
		func(n *treeNode, r ui.TreeRow) {
			// Let the list's chosen-row colors show through (accent background
			// with readable text); only add the active-file highlight when the
			// row is not the chosen one, so white-on-white cannot happen.
			row := ui.Row().Style(treeRowStyle, s.When(func() bool {
				if r.Selected() {
					return false
				}
				d := a.active.Get()
				return d != nil && pathsEqual(d.Path, n.Path)
			}, treeRowActiveStyle))
			row.ContextMenu(func(m *ui.Menu) {
				if n.IsDir {
					m.Item("Enter Folder").OnClick(func() { a.treeEnterDir(n.Path) })
					m.Item("New File…").OnClick(func() { a.beginTreeNewFile(n.Path) })
					m.Item("New Folder…").OnClick(func() { a.beginTreeNewFolder(n.Path) })
				} else {
					m.Item("Open").OnClick(func() { a.openTreeFile(n.Path) })
				}
				m.Separator()
				m.Item("Reveal in File Explorer").OnClick(func() { a.revealTreePathInExplorer(n.Path) })
				m.Item("Copy Path").OnClick(func() { a.copyText(n.Path) })
				if !n.IsDir {
					m.Item("Copy File Name").OnClick(func() { a.copyText(n.Name) })
				}
				m.Separator()
				m.Item("Rename…").OnClick(func() { a.beginTreeRename(n) })
				m.Item("Delete…").Danger().OnClick(func() { a.beginTreeDelete(n) })
				m.Separator()
				m.Item("Refresh Folder").OnClick(func() {
					a.refreshTree()
					if n.IsDir {
						a.treeExp.Toggle(n.Path)
						a.treeExp.Toggle(n.Path)
					}
				})
			})
			row.Children(func() {
				if n.IsDir {
					ui.Show(func() bool { return r.Expanded() }, func() {
						coloredIconEl(fileicons.Folder(true), 15).Label("Folder icon " + n.Name)
					}, func() {
						coloredIconEl(fileicons.Folder(false), 15).Label("Folder icon " + n.Name)
					})
				} else {
					coloredIconEl(fileicons.ForPath(n.Path), 15).Label("File icon " + n.Name)
				}
				ui.Text(n.Name).Style(s.FontSize(12), s.SingleLine(true), s.MaxLines(1), s.NoWrap(true), s.Grow(1), s.MinWidth(0))
			})
		},
	).Select(a.treeSel).Expanded(a.treeExp).
		RowLabel(func(n *treeNode) string { return n.Name }).
		OnActivate(func(n *treeNode) {
			if n.IsDir {
				a.treeExp.Toggle(n.Path)
				return
			}
			a.openTreeFile(n.Path)
		}).
		Label("File tree").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(s.Palette.Surface))
	tree.Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	// Double-clicking the blank area below the rows creates a new tab.
	tree.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease && ev.Button == 0 && ev.Clicks == 2 {
			a.newUntitled()
		}
	})
}

// treeTargetDir returns the folder new items in the tree should be created
// in: the selected folder, or the selected file's folder, or the root.
func (a *App) treeTargetDir() string {
	sel := a.treeSel.Peek()
	if sel != "" {
		if info, err := os.Stat(sel); err == nil {
			if info.IsDir() {
				return sel
			}
			return filepath.Dir(sel)
		}
	}
	return a.rootDir.Peek()
}

// openTreeFile opens a file chosen in the file tree.
func (a *App) openTreeFile(path string) {
	if _, err := a.openPath(path); err != nil {
		a.reportError("Open "+filepath.Base(path), err)
	}
}

// revealTreePathInExplorer reveals a tree item in the system file manager.
func (a *App) revealTreePathInExplorer(path string) {
	if err := a.revealPath(path); err != nil {
		a.reportError("Reveal", err)
	}
}

// treeEmpty is shown while the active document has no folder on disk (an
// untitled document, or no document open).
func (a *App) treeEmpty() {
	ui.Column().Style(treeEmptyStyle).OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease && ev.Button == 0 && ev.Clicks == 2 {
			a.newUntitled()
		}
	}).Children(func() {
		iconEl(icFolderOp, 34).Style(s.TextColor(s.Palette.TextMuted))
		ui.Text("No folder to show").Style(s.FontSize(13), s.FontWeight(s.Medium))
		ui.Text("The tree follows the file you are editing. Save this file, or open an existing file, and its folder appears here.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.LineHeight(1.4))
		ui.Button("Open File…").OnClick(a.openFilesDialog)
	})
}
