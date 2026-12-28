package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// writeWithNewModTime rewrites path and makes sure its modification time
// differs from the old one, even on filesystems with coarse timestamps.
func writeWithNewModTime(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Second)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
}

func TestHandleDiskChangeReloadsCleanDocument(t *testing.T) {
	a := newTestApp(t)
	path := filepath.Join(t.TempDir(), "watched.txt")
	writeTestFile(t, path, "first\n")
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	writeWithNewModTime(t, path, "changed outside\nsecond\n")
	a.handleDiskChange(d)
	if got := d.Buf.String(); got != "changed outside\nsecond\n" {
		t.Errorf("clean document not reloaded: %q", got)
	}
	if d.isDirty() {
		t.Errorf("reloaded document should be clean")
	}
	if !strings.Contains(a.toastText.Peek(), "Reloaded watched.txt") {
		t.Errorf("toast = %q", a.toastText.Peek())
	}
	// A second notification with no further change is ignored.
	a.toastText.Set("")
	a.handleDiskChange(d)
	if a.toastText.Peek() != "" {
		t.Errorf("unchanged file produced a toast: %q", a.toastText.Peek())
	}
}

func TestHandleDiskChangeLeavesDirtyDocument(t *testing.T) {
	a := newTestApp(t)
	path := filepath.Join(t.TempDir(), "dirty.txt")
	writeTestFile(t, path, "original\n")
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	d.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "mine "})
	writeWithNewModTime(t, path, "outside edit\n")
	a.handleDiskChange(d)
	if got := d.Buf.String(); got != "mine original\n" {
		t.Errorf("dirty document was overwritten: %q", got)
	}
	if !strings.Contains(a.toastText.Peek(), "changed on disk") {
		t.Errorf("expected an external-change hint, got %q", a.toastText.Peek())
	}
	// The warning is shown only once until Reload or Save clears it.
	a.toastText.Set("")
	writeWithNewModTime(t, path, "outside edit 2\n")
	a.handleDiskChange(d)
	if a.toastText.Peek() != "" {
		t.Errorf("external change warned twice: %q", a.toastText.Peek())
	}
	// Saving the document clears the warned flag and writes our text.
	if err := a.saveDocument(d, ""); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "mine original\n" {
		t.Errorf("saved text = %q", data)
	}
	if d.externWarned {
		t.Errorf("save did not clear the external-change warning flag")
	}
}

func TestTailModeRemoved(t *testing.T) {
	a := newTestApp(t)
	path := filepath.Join(t.TempDir(), "app.log")
	writeTestFile(t, path, "line 1\n")
	if _, err := a.openPath(path); err != nil {
		t.Fatal(err)
	}
	if a.runCommand("view.tail") {
		t.Fatal("view.tail command should be removed")
	}
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasExactText("Tail") {
		t.Errorf("Tool ribbon still shows Tail: %q", tt.Texts())
	}
}
