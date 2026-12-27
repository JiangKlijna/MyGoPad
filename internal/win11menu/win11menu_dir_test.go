//go:build windows

package win11menu

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveWin11MenuPackageDir(t *testing.T) {
	// Removing the package directory also removes its now-empty MyGoPad
	// parent, but keeps the parent when it holds unrelated files.
	parent := filepath.Join(t.TempDir(), "MyGoPad")
	dir := filepath.Join(parent, "Win11Menu")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "AppxManifest.xml"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := removeWin11MenuPackageDir(dir); err != nil {
		t.Fatalf("removeWin11MenuPackageDir: %v", err)
	}
	if _, err := os.Stat(parent); !os.IsNotExist(err) {
		t.Errorf("empty MyGoPad parent still exists after package removal: %v", err)
	}
	parent2 := filepath.Join(t.TempDir(), "MyGoPad")
	dir2 := filepath.Join(parent2, "Win11Menu")
	if err := os.MkdirAll(dir2, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent2, "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := removeWin11MenuPackageDir(dir2); err != nil {
		t.Fatalf("removeWin11MenuPackageDir with sibling: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent2, "keep.txt")); err != nil {
		t.Errorf("unrelated file in MyGoPad parent was removed: %v", err)
	}
}
