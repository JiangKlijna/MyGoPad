package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// findTreeNode finds a direct child of roots by name.
func findTreeNode(roots []*treeNode, name string) *treeNode {
	for _, n := range roots {
		if n.Name == name {
			return n
		}
	}
	return nil
}

func TestValidateFileName(t *testing.T) {
	for _, bad := range []string{"", "   ", ".", "..", "a/b", `a\b`, "a:b", "a*b", "a?b", `a"b`, "a<b", "a>b", "a|b", "trail.", "line\nbreak"} {
		if err := validateFileName(bad); err == nil {
			t.Errorf("validateFileName(%q) = nil, want an error", bad)
		}
	}
	for _, good := range []string{"notes.txt", "My Folder", "a-b_c.tar.gz", "中文文件.txt", ".gitignore"} {
		if err := validateFileName(good); err != nil {
			t.Errorf("validateFileName(%q) = %v, want nil", good, err)
		}
	}
}

func TestTreeNewFileFolderRenameDelete(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	// The file tree follows the active file's folder; start with a file in
	// the folder so the tree shows it.
	anchor := filepath.Join(dir, "anchor.txt")
	writeTestFile(t, anchor, "anchor\n")
	if _, err := a.openPath(anchor); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1360, 860)

	// New file through the sidebar header button and dialog.
	if err := tt.Click("New File in Tree"); err != nil {
		t.Fatalf("click new file: %v", err)
	}
	if !a.fileOpOpen.Peek() || !tt.HasText("New File") {
		t.Fatalf("New File dialog did not open: %q", tt.Texts())
	}
	tt.Type("created.txt")
	tt.Key(0, ui.KeyEnter)
	if a.fileOpOpen.Peek() {
		t.Fatalf("New File dialog stayed open; error=%q", a.fileOpError.Peek())
	}
	created := filepath.Join(dir, "created.txt")
	if !fileExists(created) {
		t.Fatalf("created.txt was not created on disk")
	}
	if a.active.Peek() == nil || a.active.Peek().Path != created {
		t.Errorf("new file was not opened in a tab: %+v", a.active.Peek())
	}
	if !tt.HasText("created.txt") {
		t.Errorf("new file not shown in tree/tabs: %q", tt.Texts())
	}

	// New folder.
	if err := tt.Click("New Folder in Tree"); err != nil {
		t.Fatalf("click new folder: %v", err)
	}
	tt.Type("docs")
	tt.Frame()
	if err := tt.Click("Create Folder"); err != nil {
		t.Fatalf("click Create Folder: %v", err)
	}
	folder := filepath.Join(dir, "docs")
	if st, err := os.Stat(folder); err != nil || !st.IsDir() {
		t.Fatalf("docs folder was not created: %v", err)
	}

	// Invalid name keeps the dialog open and shows an error.
	a.beginTreeNewFile(dir)
	tt.Frame()
	tt.Type("bad/name.txt")
	tt.Key(0, ui.KeyEnter)
	if !a.fileOpOpen.Peek() {
		t.Fatalf("dialog closed on an invalid name")
	}
	if !strings.Contains(a.fileOpError.Peek(), "cannot contain") {
		t.Errorf("error message = %q", a.fileOpError.Peek())
	}
	if !tt.HasText("cannot contain") {
		t.Errorf("error not shown in dialog: %q", tt.Texts())
	}
	tt.Click("Cancel")
	if a.fileOpOpen.Peek() {
		t.Errorf("Cancel did not close the dialog")
	}

	// Rename the new file. Its open tab follows the new path.
	a.refreshTree()
	node := findTreeNode(a.treeRoots.Peek(), "created.txt")
	if node == nil {
		t.Fatalf("created.txt not in tree: %+v", a.treeRoots.Peek())
	}
	a.beginTreeRename(node)
	tt.Frame()
	if !tt.HasText("Rename created.txt") {
		t.Fatalf("Rename dialog did not open: %q", tt.Texts())
	}
	a.fileOpName.Set("renamed.txt")
	if err := tt.Click("Rename"); err != nil {
		t.Fatalf("click Rename: %v", err)
	}
	renamed := filepath.Join(dir, "renamed.txt")
	if fileExists(created) || !fileExists(renamed) {
		t.Errorf("rename on disk failed: old=%v new=%v", fileExists(created), fileExists(renamed))
	}
	d := a.active.Peek()
	if d == nil || d.Path != renamed || d.displayName() != "renamed.txt" {
		t.Errorf("open document did not follow rename: %+v", d)
	}
	if !strings.HasPrefix(a.cfg.Recent[0], renamed) {
		t.Errorf("recent not updated after rename: %v", a.cfg.Recent)
	}
	// Renaming onto an existing name is refused.
	writeTestFile(t, filepath.Join(dir, "other.txt"), "other\n")
	a.refreshTree()
	a.beginTreeRename(findTreeNode(a.treeRoots.Peek(), "other.txt"))
	tt.Frame()
	a.fileOpName.Set("renamed.txt")
	a.applyTreeFileOp()
	if !a.fileOpOpen.Peek() || !strings.Contains(a.fileOpError.Peek(), "already exists") {
		t.Errorf("conflict rename should fail cleanly: open=%v err=%q", a.fileOpOpen.Peek(), a.fileOpError.Peek())
	}
	a.fileOpOpen.Set(false)
	tt.Frame()

	// Delete the open file: tab closes and file is removed.
	a.refreshTree()
	node = findTreeNode(a.treeRoots.Peek(), "renamed.txt")
	a.beginTreeDelete(node)
	tt.Frame()
	if !a.fileOpOpen.Peek() || !tt.HasText("cannot be undone") {
		t.Fatalf("Delete confirmation missing: %q", tt.Texts())
	}
	if err := tt.Click("Delete"); err != nil {
		t.Fatalf("click Delete: %v", err)
	}
	if fileExists(renamed) {
		t.Errorf("renamed.txt still exists after delete")
	}
	if a.findDocByPath(renamed) != nil {
		t.Errorf("tab for deleted file is still open")
	}
	// Deleting a folder removes its contents.
	a.beginTreeNewFolder(dir)
	tt.Frame()
	a.fileOpName.Set("trash")
	a.applyTreeFileOp()
	tt.Frame()
	writeTestFile(t, filepath.Join(dir, "trash", "inside.txt"), "inside\n")
	a.refreshTree()
	a.beginTreeDelete(findTreeNode(a.treeRoots.Peek(), "trash"))
	tt.Frame()
	a.applyTreeFileOp()
	if fileExists(filepath.Join(dir, "trash")) {
		t.Errorf("folder was not deleted recursively")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}
