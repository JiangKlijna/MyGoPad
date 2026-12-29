package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/jiangklijna/MyGoPad/internal/fileicons"
	"github.com/jiangklijna/MyGoPad/internal/plugins"
)

func TestPluginVSCodeIconAndCustomSVG(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Plugin Manager"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	// VS Code-style icon tab: visual grid of file icons, not text only.
	if err := tt.Click("VS Code Icons"); err != nil {
		t.Fatalf("click VS Code Icons: %v", err)
	}
	tt.Frame()
	for _, label := range []string{"Plugin vscode icon Go", "Plugin vscode icon JavaScript", "Plugin vscode icon README", "Plugin vscode icon Docker"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("VS Code icon grid missing %q: %q", label, tt.Texts())
		}
	}
	if got := fileicons.Count(); got != 1860 {
		t.Errorf("embedded VS Code icon count = %d, want all 1860", got)
	}
	if !tt.HasText("All 1860 icons") {
		t.Errorf("VS Code icon count missing: %q", tt.Texts())
	}
	// VS Code icons use their own colors, so the preset-only color
	// controls are hidden.
	if _, ok := tt.Find("Plugin color Red"); ok {
		t.Error("VS Code icon mode should hide the preset color swatches")
	}
	if !tt.HasText("Uses the icon's own colors") {
		t.Errorf("VS Code icon mode should explain its own colors: %q", tt.Texts())
	}
	// Search filters the full VS Code grid by name/id.
	if err := tt.Click("Search VS Code icons"); err != nil {
		t.Fatalf("focus VS Code icon search: %v", err)
	}
	tt.Type("docker")
	tt.Frame()
	if tt.HasText("All 1860 icons") {
		t.Errorf("VS Code icon search did not narrow results: %q", tt.Texts())
	}
	if _, ok := tt.Find("Plugin vscode icon Docker"); !ok {
		t.Error("VS Code icon search did not keep Docker")
	}
	if _, ok := tt.Find("Plugin vscode icon Go"); ok {
		t.Error("VS Code icon search did not filter out Go")
	}
	a.pluginVSCodeQuery.Set("")
	tt.Frame()
	// The grid contains the full vscode-icons set; click the first icon,
	// which is visible at the top of the scrollable grid.
	first := fileicons.Catalog()[0]
	if err := tt.Click("Plugin vscode icon " + first.Label); err != nil {
		t.Fatalf("choose VS Code %s icon: %v", first.Label, err)
	}
	tt.Frame()
	if got, want := a.pluginIcon.Peek(), "vscode:"+first.ID; got != want {
		t.Errorf("plugin icon = %q, want %q", got, want)
	}
	if err := tt.Click("Plugin name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Go Icon Plugin")
	if err := tt.Click("Plugin script"); err != nil {
		t.Fatal(err)
	}
	tt.Type("function Execute() { return true; }")
	if err := tt.Click("Save Plugin"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	saved, ok := a.pluginByID("go-icon-plugin")
	if !ok {
		t.Fatalf("saved VS Code icon plugin missing: %+v", a.plugins)
	}
	if saved.Icon != "vscode:"+first.ID || saved.SVG != "" {
		t.Errorf("saved plugin icon fields = icon=%q svg=%q, want vscode:%s", saved.Icon, saved.SVG, first.ID)
	}

	// Custom SVG tab: the markup is edited, validated and saved.
	if err := tt.Click("New Plugin"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Custom SVG"); err != nil {
		t.Fatalf("click Custom SVG: %v", err)
	}
	tt.Frame()
	if a.pluginIcon.Peek() != "custom" {
		t.Errorf("custom mode icon = %q", a.pluginIcon.Peek())
	}
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="6" fill="#16a34a"/><path d="M8 16l5 5 11-11" fill="none" stroke="#fff" stroke-width="3"/></svg>`
	a.pluginName.Set("Custom Badge")
	a.pluginSvg.Set(svg)
	a.pluginScript.Set("function Execute() { return true; }")
	if !a.savePlugin() {
		t.Fatalf("save custom SVG plugin: %s", a.pluginMsg.Peek())
	}
	custom, ok := a.pluginByID("custom-badge")
	if !ok {
		t.Fatalf("saved custom SVG plugin missing")
	}
	if custom.Icon != "custom" || custom.SVG != svg {
		t.Errorf("saved custom plugin = icon=%q svg=%q", custom.Icon, custom.SVG)
	}
	meta, err := os.ReadFile(filepath.Join(plugins.Dir(a.configDir), "custom-badge", "plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(meta), `"svg"`) {
		t.Errorf("plugin.json does not save custom SVG: %s", meta)
	}
	// Reload from disk preserves the custom SVG.
	reloaded, err := plugins.Load(a.configDir, "custom-badge")
	if err != nil || reloaded.Icon != "custom" || reloaded.SVG != svg {
		t.Errorf("reloaded custom plugin = %+v err=%v", reloaded, err)
	}

	// Invalid/empty SVG is rejected by Save Plugin.
	a.pluginEditID = ""
	a.pluginName.Set("Broken SVG")
	a.pluginIcon.Set("custom")
	a.pluginSvg.Set("<svg><not-closed")
	a.pluginScript.Set("function Execute() { return true; }")
	if a.savePlugin() || !strings.Contains(a.pluginMsg.Peek(), "Invalid SVG") {
		t.Errorf("invalid SVG accepted or message = %q", a.pluginMsg.Peek())
	}
	a.pluginSvg.Set("")
	if a.savePlugin() || !strings.Contains(a.pluginMsg.Peek(), "SVG") {
		t.Errorf("empty SVG accepted or message = %q", a.pluginMsg.Peek())
	}
}

func TestTabBarUsesFileIconInsteadOfColorBar(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	writeTestFile(t, path, "package main\n")
	if _, err := a.openPath(path); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()
	if _, ok := tt.Find("Tab file icon main.go"); !ok {
		t.Fatalf("tab bar did not show the file icon for main.go: %q", tt.Texts())
	}
	if _, ok := tt.Find("File icon main.go"); !ok {
		t.Errorf("file tree did not show the VS Code-style icon for main.go")
	}
}
