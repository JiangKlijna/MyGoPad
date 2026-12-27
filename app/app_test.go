package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// newTestApp builds an App isolated in a temporary config directory, with
// native dialogs and shell services replaced by controllable stubs.
func newTestApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	a := newApp(dir)
	a.applyNativeTheme = func(themeSelection) {}
	a.openURL = func(string) error { return nil }
	a.revealPath = func(string) error { return nil }
	a.openPathExternal = func(string) error { return nil }
	a.launchConsole = func(string) error { return nil }
	a.printPath = func(string) error { return nil }
	a.writeClipboard = func(string) {}
	a.pickFiles = func(mygo.OpenDialogOptions) ([]string, error) { return nil, nil }
	a.pickSave = func(o mygo.SaveDialogOptions) (string, error) { return o.DefaultPath, nil }
	a.pickMessage = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 0}, nil
	}
	return a
}

func TestViewMountsAndEdits(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	for _, want := range []string{"New", "Open", "Save", "Find", "Go to Line", "Bookmark", "Untitled 1", "Ln 1, Col 1", "UTF-8"} {
		if !tt.HasText(want) {
			t.Errorf("initial view is missing %q; texts: %q", want, tt.Texts())
		}
	}
	tt.Type("hello world\nsecond line")
	if got := d.Buf.String(); got != "hello world\nsecond line" {
		t.Fatalf("buffer = %q", got)
	}
	if !d.isDirty() || !d.Dirty.Peek() {
		t.Errorf("typed text did not mark the document dirty")
	}
	if !tt.HasText("Ln 2, Col 12") {
		t.Errorf("status bar did not follow the caret: %q", tt.Texts())
	}
	if !tt.HasText("2 lines") {
		t.Errorf("status bar did not update line count: %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside a binding: %v", u)
	}
}

func TestRibbonTabsAndDialogsOpen(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	// The merged file/edit ribbon is labeled Edit: editing and formatting
	// groups appear with the file groups, alongside the View tab.
	if !tt.HasText("Format") || !tt.HasText("Editing") {
		t.Fatalf("merged Edit ribbon did not show edit groups: %q", tt.Texts())
	}
	if !tt.HasText("Edit") || !tt.HasText("View") {
		t.Fatalf("Edit and View ribbon tabs missing: %q", tt.Texts())
	}
	if err := tt.Click("View"); err != nil {
		t.Fatalf("click View ribbon tab: %v", err)
	}
	if !tt.HasText("Appearance") {
		t.Fatalf("View ribbon did not show: %q", tt.Texts())
	}
	if err := tt.Click("Edit"); err != nil {
		t.Fatalf("click Edit ribbon tab: %v", err)
	}
	if err := tt.Click("Go to Line"); err != nil {
		t.Fatalf("click Go to Line: %v", err)
	}
	if !tt.HasText("Jumps as you type; keep editing or change the number anytime.") {
		t.Fatalf("Go to Line bar did not open: %q", tt.Texts())
	}
	if err := tt.Click("Close Go to Line"); err != nil {
		t.Fatalf("close Go to Line bar: %v", err)
	}
	if err := tt.Click("Command Palette"); err != nil {
		t.Fatalf("click Command Palette: %v", err)
	}
	if !tt.HasText("New File") {
		t.Fatalf("Command palette did not list commands: %q", tt.Texts())
	}
}

func TestOpenFilesWithStubbedDialogs(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	p1 := filepath.Join(dir, "alpha.txt")
	p2 := filepath.Join(dir, "beta.go")
	if err := os.WriteFile(p1, []byte("alpha"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p2, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.pickFiles = func(mygo.OpenDialogOptions) ([]string, error) { return []string{p1, p2}, nil }
	// Headless mode applies the dialog result synchronously; with a window
	// it is posted back with Window.Update.
	a.openFilesDialog()
	if len(a.docs.Peek()) != 2 {
		t.Fatalf("opened %d documents, want 2 (last error %q)", len(a.docs.Peek()), a.lastError)
	}
	tt := ui.NewTester(a.view, 1200, 800)
	if got := a.docs.Peek()[1].displayName(); got != "beta.go" {
		t.Errorf("second tab = %q", got)
	}
	if got := languageName(a.docs.Peek()[1].Buf.Language()); got != "Go" {
		t.Errorf("beta.go language = %q", got)
	}
	if !tt.HasText("beta.go") || !tt.HasText("alpha.txt") {
		t.Errorf("tabs missing: %q", tt.Texts())
	}
	if !strings.Contains(strings.Join(tt.Texts(), "|"), "Go") {
		t.Errorf("status bar does not mention Go: %q", tt.Texts())
	}
}
