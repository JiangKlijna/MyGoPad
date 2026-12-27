package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// beginTreeNewFile opens the New File dialog for parent (the root folder when
// empty).
func (a *App) beginTreeNewFile(parent string) {
	if parent == "" {
		parent = a.rootDir.Peek()
	}
	if parent == "" {
		a.toast("Save the file first; its folder will then appear in the tree")
		return
	}
	a.fileOpKind.Set("newFile")
	a.fileOpPath.Set(parent)
	a.fileOpName.Set("")
	a.fileOpTitle.Set("New File")
	a.fileOpError.Set("")
	a.fileOpOpen.Set(true)
}

// beginTreeNewFolder opens the New Folder dialog for parent.
func (a *App) beginTreeNewFolder(parent string) {
	if parent == "" {
		parent = a.rootDir.Peek()
	}
	if parent == "" {
		a.toast("Save the file first; its folder will then appear in the tree")
		return
	}
	a.fileOpKind.Set("newFolder")
	a.fileOpPath.Set(parent)
	a.fileOpName.Set("")
	a.fileOpTitle.Set("New Folder")
	a.fileOpError.Set("")
	a.fileOpOpen.Set(true)
}

// beginTreeRename opens the Rename dialog for n.
func (a *App) beginTreeRename(n *treeNode) {
	if n == nil {
		return
	}
	a.fileOpKind.Set("rename")
	a.fileOpPath.Set(n.Path)
	a.fileOpName.Set(n.Name)
	a.fileOpTitle.Set("Rename " + n.Name)
	a.fileOpError.Set("")
	a.fileOpOpen.Set(true)
}

// beginTreeDelete asks to confirm deleting n and everything inside it.
func (a *App) beginTreeDelete(n *treeNode) {
	if n == nil || a.rootDir.Peek() == "" {
		return
	}
	// Never delete the root folder itself.
	if pathsEqual(n.Path, a.rootDir.Peek()) {
		return
	}
	a.fileOpKind.Set("delete")
	a.fileOpPath.Set(n.Path)
	a.fileOpName.Set(n.Name)
	a.fileOpTitle.Set("Delete " + n.Name)
	a.fileOpError.Set("")
	a.fileOpOpen.Set(true)
}

// validateFileName checks a single file or folder name.
func validateFileName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("enter a name")
	}
	if name == "." || name == ".." {
		return fmt.Errorf("%q is not a valid name", name)
	}
	for _, r := range name {
		if r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' || unicode.IsControl(r) {
			return fmt.Errorf("a name cannot contain / \\ : * ? \" < > | or control characters")
		}
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return fmt.Errorf("a name cannot end with a space or a period")
	}
	return nil
}

// applyTreeFileOp carries out the operation in the tree file dialog.
func (a *App) applyTreeFileOp() {
	kind, target, name := a.fileOpKind.Peek(), a.fileOpPath.Peek(), strings.TrimSpace(a.fileOpName.Peek())
	fail := func(err error) {
		a.fileOpError.Set(err.Error())
	}
	a.fileOpError.Set("")
	switch kind {
	case "newFile", "newFolder":
		if err := validateFileName(name); err != nil {
			fail(err)
			return
		}
		full := filepath.Join(target, name)
		if _, err := os.Stat(full); err == nil {
			fail(fmt.Errorf("%q already exists", name))
			return
		}
		if kind == "newFile" {
			if err := os.WriteFile(full, nil, 0o644); err != nil {
				fail(err)
				return
			}
		} else {
			if err := os.Mkdir(full, 0o755); err != nil {
				fail(err)
				return
			}
		}
		a.fileOpOpen.Set(false)
		a.refreshTree()
		a.revealTreePath(full)
		if kind == "newFile" {
			if _, err := a.openPath(full); err != nil {
				a.reportError("Open "+name, err)
			}
		}
	case "rename":
		if err := validateFileName(name); err != nil {
			fail(err)
			return
		}
		dir := filepath.Dir(target)
		full := filepath.Join(dir, name)
		if full == target {
			a.fileOpOpen.Set(false)
			return
		}
		if _, err := os.Stat(full); err == nil {
			fail(fmt.Errorf("%q already exists", name))
			return
		}
		if err := os.Rename(target, full); err != nil {
			fail(err)
			return
		}
		a.repathDocuments(target, full)
		a.fileOpOpen.Set(false)
		a.refreshTree()
		a.revealTreePath(full)
	case "delete":
		info, err := os.Stat(target)
		if err != nil {
			fail(err)
			return
		}
		// Close open tabs for the file or folder before deleting it.
		for _, d := range append([]*Document(nil), a.docs.Peek()...) {
			if pathWithin(d.Path, target) {
				a.forceCloseDocument(d)
			}
		}
		if info.IsDir() {
			err = os.RemoveAll(target)
		} else {
			err = os.Remove(target)
		}
		if err != nil {
			fail(err)
			return
		}
		a.cfg.Recent = removeRecentPrefix(a.cfg.Recent, target)
		a.recentSig.Set(a.cfg.Recent)
		_ = saveSettings(a.configDir, a.cfg)
		a.fileOpOpen.Set(false)
		a.refreshTree()
	}
}

// pathWithin reports whether path is target or inside target.
func pathWithin(path, target string) bool {
	if path == "" || target == "" {
		return false
	}
	rel, err := filepath.Rel(target, path)
	if err != nil {
		return false
	}
	rel = filepath.Clean(rel)
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// removeRecentPrefix removes target and anything inside it from recent.
func removeRecentPrefix(recent []string, target string) []string {
	out := make([]string, 0, len(recent))
	for _, p := range recent {
		if !pathWithin(p, target) {
			out = append(out, p)
		}
	}
	return out
}

// repathDocuments updates open documents after oldPath was renamed to newPath.
func (a *App) repathDocuments(oldPath, newPath string) {
	for _, d := range a.docs.Peek() {
		if !pathWithin(d.Path, oldPath) {
			continue
		}
		rel, err := filepath.Rel(oldPath, d.Path)
		if err != nil {
			continue
		}
		wasRecent := d.Path
		if rel == "." {
			d.Path = newPath
		} else {
			d.Path = filepath.Join(newPath, rel)
		}
		d.Title.Set(filepath.Base(d.Path))
		d.Untitled = false
		if d.AutoLang {
			lang := languageForBuffer(d.Path, d.Buf)
			d.Buf.SetLanguage(lang)
			d.setSavedLanguage(lang)
			d.refreshMeta()
		}
		a.cfg.Recent = addRecent(recentReplace(a.cfg.Recent, wasRecent, d.Path), d.Path)
	}
	a.recentSig.Set(a.cfg.Recent)
	_ = saveSettings(a.configDir, a.cfg)
	a.saveSessionIfEnabled()
}

// recentReplace replaces old with new in the recent list.
func recentReplace(recent []string, old, new string) []string {
	out := make([]string, len(recent))
	for i, p := range recent {
		if pathsEqual(p, old) {
			out[i] = new
		} else {
			out[i] = p
		}
	}
	return out
}

// fileOpDialog shows the New File / New Folder / Rename / Delete dialog for
// the file tree.
func (a *App) fileOpDialog() {
	ui.Dialog(a.fileOpOpen, func(panel ui.Element) {
		kind, title, path := a.fileOpKind.Peek(), a.fileOpTitle.Peek(), a.fileOpPath.Peek()
		panel.Label(title)
		panel.Style(s.Width(440), s.Padding(18), s.Gap(12))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ic := icEditPencil
			if kind == "newFile" {
				ic = icFilePlus
			} else if kind == "newFolder" {
				ic = icFolder
			} else if kind == "delete" {
				ic = icTrash
			}
			iconEl(ic, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
		})
		switch kind {
		case "delete":
			info, _ := os.Stat(path)
			what := "file"
			if info != nil && info.IsDir() {
				what = "folder and everything inside it"
			}
			ui.Text(fmt.Sprintf("Permanently delete the %s %q?", what, baseName(path))).
				Style(s.FontSize(13), s.LineHeight(1.4))
			ui.Text("This cannot be undone. Open tabs for it are closed.").
				Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.Show(func() bool { return a.fileOpError.Get() != "" }, func() {
				ui.Text(a.fileOpError).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Button("Cancel").OnClick(func() { a.fileOpOpen.Set(false) })
				ui.Button("Delete").Style(s.TextColor(s.Palette.Danger)).OnClick(a.applyTreeFileOp)
			})
		case "newFile", "newFolder":
			ui.Text("In "+path).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			ui.TextInput(a.fileOpName).Placeholder("Name").OnSubmit(a.applyTreeFileOp).
				Label("Name").AutoFocus().Style(s.Width(s.Fill))
			ui.Show(func() bool { return a.fileOpError.Get() != "" }, func() {
				ui.Text(a.fileOpError).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			})
			confirm := "Create"
			if kind == "newFolder" {
				confirm = "Create Folder"
			}
			ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Button("Cancel").OnClick(func() { a.fileOpOpen.Set(false) })
				ui.PrimaryButton(confirm).OnClick(a.applyTreeFileOp)
			})
		default: // rename
			ui.Text("In "+filepath.Dir(path)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			ui.TextInput(a.fileOpName).Placeholder("New name").OnSubmit(a.applyTreeFileOp).
				Label("New name").AutoFocus().Style(s.Width(s.Fill))
			ui.Show(func() bool { return a.fileOpError.Get() != "" }, func() {
				ui.Text(a.fileOpError).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Button("Cancel").OnClick(func() { a.fileOpOpen.Set(false) })
				ui.PrimaryButton("Rename").OnClick(a.applyTreeFileOp)
			})
		}
	})
}
