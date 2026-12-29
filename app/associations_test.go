package app

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWindowsRegisterDialogAndRibbonButtons(t *testing.T) {
	a := newTestApp(t)
	a.shellMenuSupported = func() bool { return true }
	var gotExe string
	var gotExts []string
	menuReg, menuUnreg, assocReg, assocUnreg := 0, 0, 0, 0
	a.shellMenuRegister = func(exe string) error { menuReg++; gotExe = exe; return nil }
	a.shellMenuUnregister = func() error { menuUnreg++; return nil }
	a.shellAssocRegister = func(exe string, exts []string) error {
		assocReg++
		gotExe = exe
		gotExts = slices.Clone(exts)
		return nil
	}
	a.shellAssocUnregister = func(exts []string) error {
		assocUnreg++
		gotExts = slices.Clone(exts)
		return nil
	}

	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Windows"); !ok {
		t.Errorf("Tool ribbon missing separate Windows integration group: %q", tt.Texts())
	}
	toolsGroup, _ := tt.Find("Tools")
	windowsGroup, _ := tt.Find("Windows")
	for _, label := range []string{"Register", "Unregister"} {
		box, ok := tt.Find(label)
		if !ok {
			t.Fatalf("Windows Tool ribbon missing %s button: %q", label, tt.Texts())
		}
		if box.X+box.W > 1360 || box.Y+box.H > 190 {
			t.Errorf("%s button box %+v is outside the compact ribbon", label, box)
		}
		if box.X <= toolsGroup.X || windowsGroup.X <= toolsGroup.X {
			t.Errorf("%s should be in a separate Windows group after Tools: button=%+v tools=%+v windows=%+v", label, box, toolsGroup, windowsGroup)
		}
	}

	if err := tt.Click("Register"); err != nil {
		t.Fatalf("click Register: %v", err)
	}
	tt.Frame()
	if !a.assocOpen.Peek() {
		t.Fatal("Register dialog did not open")
	}
	if !tt.HasText("Register MyGoPad") || !tt.HasText("Select All") {
		t.Errorf("Register dialog content missing: %q", tt.Texts())
	}
	// Every offered extension starts checked; Clear Selection then pick only .go.
	for _, opt := range assocExtensionOptions {
		if sig := a.assocChecks[opt.Ext]; sig == nil || !sig.Peek() {
			t.Errorf("extension .%s should be pre-checked on first open", opt.Ext)
		}
	}
	if err := tt.Click("Clear Selection"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.assocChecks["go"].Set(true)
	tt.Frame()
	if err := tt.Click("Register"); err != nil {
		t.Fatalf("confirm Register: %v", err)
	}
	tt.Frame()
	if menuReg != 1 || assocReg != 1 {
		t.Fatalf("register calls menu=%d assoc=%d, want 1/1", menuReg, assocReg)
	}
	if gotExe == "" || !slices.Equal(gotExts, []string{"go"}) {
		t.Errorf("registered exe=%q exts=%v, want absolute exe and [go]", gotExe, gotExts)
	}
	if !slices.Equal(a.cfg.FileAssociations, []string{"go"}) {
		t.Errorf("saved associations = %v, want [go]", a.cfg.FileAssociations)
	}
	if a.assocOpen.Peek() {
		t.Error("Register dialog should close after registering")
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Registered") {
		t.Errorf("register toast = %q", got)
	}

	if err := tt.Click("Unregister"); err != nil {
		t.Fatalf("click Unregister: %v", err)
	}
	tt.Frame()
	if menuUnreg != 1 || assocUnreg != 1 {
		t.Errorf("unregister calls menu=%d assoc=%d, want 1/1", menuUnreg, assocUnreg)
	}
	if !slices.Equal(gotExts, []string{"go"}) {
		t.Errorf("unregister exts = %v, want [go]", gotExts)
	}
	if len(a.cfg.FileAssociations) != 0 {
		t.Errorf("associations after unregister = %v, want empty", a.cfg.FileAssociations)
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Removed") {
		t.Errorf("unregister toast = %q", got)
	}
}

func TestWindowsIntegrationButtonsHiddenOutsideWindows(t *testing.T) {
	a := newTestApp(t)
	a.shellMenuSupported = func() bool { return false }
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Register"); ok {
		t.Error("Register button should be hidden when Windows integration is unsupported")
	}
	if _, ok := tt.Find("Unregister"); ok {
		t.Error("Unregister button should be hidden when Windows integration is unsupported")
	}
	if a.runCommand("tools.registerIntegration") {
		t.Error("registerIntegration command should be disabled on unsupported platforms")
	}
	if a.runCommand("tools.unregisterIntegration") {
		t.Error("unregisterIntegration command should be disabled on unsupported platforms")
	}
}

func TestWindowsFirstRunPromptShowsOnce(t *testing.T) {
	a := newTestApp(t)
	a.shellMenuSupported = func() bool { return true }
	if a.cfg.FileAssocPrompted {
		t.Fatal("fresh settings should not be marked as prompted")
	}
	a.maybeFirstRunRegistration()
	if !a.cfg.FileAssocPrompted || !a.assocOpen.Peek() {
		t.Fatalf("first-run prompt: prompted=%v open=%v", a.cfg.FileAssocPrompted, a.assocOpen.Peek())
	}
	if !loadSettings(a.configDir).FileAssocPrompted {
		t.Error("first-run prompt flag was not saved")
	}
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()
	if !tt.HasText("Register MyGoPad") || !tt.HasText("Select All") {
		t.Errorf("first-run Register dialog did not render: %q", tt.Texts())
	}
	a.assocOpen.Set(false)
	a.maybeFirstRunRegistration()
	if a.assocOpen.Peek() {
		t.Error("first-run prompt should not show a second time")
	}
}

func TestWindowsRegisterIntegrationReportsErrors(t *testing.T) {
	a := newTestApp(t)
	a.shellMenuSupported = func() bool { return true }
	a.shellMenuRegister = func(string) error { return nil }
	a.shellAssocRegister = func(string, []string) error { return errors.New("access denied") }
	a.shellMenuUnregister = func() error { return nil }
	a.shellAssocUnregister = func([]string) error { return nil }
	a.registerIntegration()
	if !strings.Contains(a.lastError, "access denied") {
		t.Errorf("lastError = %q, want access denied", a.lastError)
	}
	// Unregister errors are reported too.
	a.shellMenuUnregister = func() error { return errors.New("remove failed") }
	a.unregisterIntegration()
	if !strings.Contains(a.lastError, "remove failed") {
		t.Errorf("unregister lastError = %q, want remove failed", a.lastError)
	}
}
