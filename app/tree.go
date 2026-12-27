package app

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// treeNode is one file or folder in the file tree. Children are loaded
// eagerly up to maxTreeNodes so the virtualized tree can expand any folder.
type treeNode struct {
	Path  string
	Name  string
	IsDir bool
	Kids  []*treeNode
}

const maxTreeNodes = 6000

// scanTree reads folder recursively, folders first, names sorted without
// regard to case. It skips version-control and dependency folders and stops
// after max entries, reporting whether it was cut short.
func scanTree(folder string) ([]*treeNode, bool) {
	budget := maxTreeNodes
	truncated := false
	skip := map[string]bool{".git": true, ".hg": true, ".svn": true, "node_modules": true, ".idea": true, "__pycache__": true}
	var walk func(dir string) []*treeNode
	walk = func(dir string) []*treeNode {
		if budget <= 0 {
			truncated = true
			return nil
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil
		}
		dirs := make([]*treeNode, 0, len(entries))
		files := make([]*treeNode, 0, len(entries))
		for _, e := range entries {
			if budget <= 0 {
				truncated = true
				break
			}
			name := e.Name()
			full := filepath.Join(dir, name)
			isDir := e.IsDir()
			if e.Type()&os.ModeSymlink != 0 {
				isDir = false // do not follow symlinks, which can loop
			}
			if isDir && skip[name] {
				continue
			}
			budget--
			n := &treeNode{Path: full, Name: name, IsDir: isDir}
			if isDir {
				n.Kids = walk(full)
				dirs = append(dirs, n)
			} else {
				files = append(files, n)
			}
		}
		cmp := func(a, b *treeNode) int {
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		}
		sort.SliceStable(dirs, func(i, j int) bool { return cmp(dirs[i], dirs[j]) < 0 })
		sort.SliceStable(files, func(i, j int) bool { return cmp(files[i], files[j]) < 0 })
		return append(dirs, files...)
	}
	return walk(folder), truncated
}

// treeNodeKids returns the children of node for ui.Tree.
func treeNodeKids(n *treeNode) []*treeNode {
	return n.Kids
}

// pathWithinDir reports whether path is dir itself or lies below it.
func pathWithinDir(path, dir string) bool {
	rel, err := filepath.Rel(filepath.Clean(dir), filepath.Clean(path))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// treeParentDir returns the parent of the folder shown in the tree, or "".
func (a *App) treeParentDir() string {
	root := a.rootDir.Get()
	if root == "" {
		return ""
	}
	clean := filepath.Clean(root)
	parent := filepath.Dir(clean)
	if parent == clean || parent == "." {
		return ""
	}
	return parent
}

// treeGoUp moves the file tree one folder up. The chosen folder stays pinned
// while the active document remains inside it, so browsing files in a parent
// folder does not immediately snap the tree back down.
func (a *App) treeGoUp() {
	parent := a.treeParentDir()
	if parent == "" {
		return
	}
	old := a.rootDir.Peek()
	a.treePinned = parent
	a.rootDir.Set(parent)
	a.treeExp.Clear()
	a.cfg.LastFolder = parent
	_ = saveSettings(a.configDir, a.cfg)
	a.refreshTree()
	if old != "" {
		a.treeSel.Set(old)
	}
}

// dirExists reports whether path is an existing directory.
func dirExists(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// fallbackTreeRoot returns the folder the tree shows when the active document
// has no path: the pinned/current folder, the last used folder, or the
// working directory once the window exists.
func (a *App) fallbackTreeRoot() string {
	for _, cand := range []string{a.treePinned, a.rootDir.Peek(), a.cfg.LastFolder} {
		if dirExists(cand) {
			return cand
		}
	}
	if a.win != nil {
		if wd, err := os.Getwd(); err == nil && dirExists(wd) {
			return wd
		}
	}
	a.treePinned = ""
	return ""
}

// treeEnterDir descends the file tree into path: it becomes the pinned root,
// the left file tree is shown, and the folder contents are scanned.
func (a *App) treeEnterDir(path string) {
	if !dirExists(path) {
		return
	}
	a.treePinned = filepath.Clean(path)
	a.rootDir.Set(a.treePinned)
	a.treeExp.Clear()
	a.treeSel.Set("")
	a.cfg.LastFolder = a.treePinned
	a.setFileTreeOpen(true)
	a.refreshTree()
}

// syncTreeRoot points the file tree at the folder containing the active
// document. Untitled documents keep showing the pinned/current/last folder (or
// the working directory) instead of clearing the tree. A manual folder
// navigation (parent or entered folder) stays pinned while the active file is
// inside it.
func (a *App) syncTreeRoot() {
	root, activePath := "", ""
	if d := a.active.Peek(); d != nil && d.Path != "" {
		activePath = d.Path
		if a.treePinned != "" && pathWithinDir(activePath, a.treePinned) {
			root = a.treePinned
		} else {
			a.treePinned = ""
			root = filepath.Dir(d.Path)
		}
	} else {
		root = a.fallbackTreeRoot()
	}
	old := a.rootDir.Peek()
	if old != root {
		a.rootDir.Set(root)
		a.treeExp.Clear()
		if root != "" && a.cfg.LastFolder != root {
			a.cfg.LastFolder = root
			_ = saveSettings(a.configDir, a.cfg)
		}
	}
	if root == "" {
		a.treeSel.Set("")
		a.refreshTree()
		return
	}
	a.refreshTree()
	if activePath != "" {
		a.revealTreePath(activePath)
	}
}

// refreshTree rescans the current root folder.
func (a *App) refreshTree() {
	root := a.rootDir.Peek()
	if root == "" {
		a.treeRoots.Set(nil)
		a.treeTrunc = false
		return
	}
	roots, truncated := scanTree(root)
	a.treeTrunc = truncated
	a.treeRoots.Set(roots)
}

// revealTreePath expands the ancestors of path and selects it in the tree
// when path is inside the active file's folder.
func (a *App) revealTreePath(path string) {
	root := a.rootDir.Peek()
	if path == "" || root == "" {
		return
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return
	}
	parts := strings.Split(filepath.Clean(rel), string(filepath.Separator))
	dir := root
	for _, p := range parts[:len(parts)-1] {
		dir = filepath.Join(dir, p)
		a.treeExp.Add(dir)
	}
	a.treeSel.Set(path)
}

// treeOpenSnapshot returns the set of expanded folders for tests.
func (a *App) treeOpenSnapshot() []string {
	return slices.Clone(a.treeExp.PeekKeys())
}
