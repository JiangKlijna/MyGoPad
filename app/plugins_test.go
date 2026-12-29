package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/jiangklijna/MyGoPad/internal/lucideicons"
	"github.com/jiangklijna/MyGoPad/internal/plugins"
)

// TestPluginSystemDefaultsRibbonAndTopBar verifies the first-run default
// plugins, their buttons at the end of the Tool ribbon, and that the top-right Settings
// button is gone.
func TestPluginSystemDefaultsRibbonAndTopBar(t *testing.T) {
	a := newTestApp(t)
	if len(a.plugins) != 3 {
		t.Fatalf("default plugins = %+v, want 3", a.plugins)
	}
	names := map[string]bool{}
	for _, p := range a.plugins {
		names[p.Name] = true
	}
	for _, want := range []string{"Format JSON", "Date", "Public IP"} {
		if !names[want] {
			t.Errorf("default plugin %q missing from %+v", want, a.plugins)
		}
	}
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	// No Settings gear in the top-right of the ribbon (Main tab).
	if _, ok := tt.Find("Settings"); ok {
		t.Error("top-right Settings button should be removed")
	}
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, want := range []string{"Plugins", "Plugin Manager", "Format JSON", "Date", "Public IP", "Tools", "Full Screen", "Settings", "About"} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("Tool ribbon missing %q: %q", want, tt.Texts())
		}
	}
	// Main and Tool are the two ribbon tabs; the old Edit/View names are gone.
	if _, ok := tt.Find("Ribbon tab: Main"); !ok {
		t.Error("Main ribbon tab missing")
	}
	if _, ok := tt.Find("Ribbon tab: Tool"); !ok {
		t.Error("Tool ribbon tab missing")
	}
	if _, ok := tt.Find("Ribbon tab: Edit"); ok {
		t.Error("old Edit ribbon tab should be renamed to Main")
	}
	if _, ok := tt.Find("Ribbon tab: View"); ok {
		t.Error("old View ribbon tab should be renamed to Tool")
	}
	toolsBox, _ := tt.Find("Tools")
	pluginsBox, _ := tt.Find("Plugins")
	if pluginsBox.X <= toolsBox.X {
		t.Errorf("Plugins group x=%.1f is not after Tools x=%.1f on the Tool ribbon", pluginsBox.X, toolsBox.X)
	}
}

func TestPluginIconCatalogIsLargeAndValid(t *testing.T) {
	if lucideicons.Count() != 2537 || len(lucideicons.Catalog()) != 2537 {
		t.Fatalf("preset icon catalog has %d icons (catalog %d), want all 2537 Lucide icons",
			lucideicons.Count(), len(lucideicons.Catalog()))
	}
	ids := map[string]bool{}
	labels := map[string]bool{}
	for _, c := range lucideicons.Catalog() {
		if c.ID == "" || c.Label == "" {
			t.Errorf("incomplete preset icon: %+v", c)
		}
		if ids[c.ID] {
			t.Errorf("duplicate preset icon id %q", c.ID)
		}
		if labels[c.Label] {
			t.Errorf("duplicate preset icon label %q", c.Label)
		}
		ids[c.ID], labels[c.Label] = true, true
		if lucideicons.Lookup(c.ID) == nil {
			t.Errorf("preset icon %q did not parse", c.ID)
		}
		if got := lucideicons.LabelForID(c.ID); got != c.Label {
			t.Errorf("LabelForID(%q) = %q, want %q", c.ID, got, c.Label)
		}
	}
	// Every key saved by older versions still resolves to a Lucide icon.
	for legacy, target := range legacyPresetAliases {
		if presetIconSVG(legacy) == nil {
			t.Errorf("legacy plugin icon %q does not resolve", legacy)
		}
		if lucideicons.Lookup(target) == nil {
			t.Errorf("legacy alias %q -> %q is missing from Lucide", legacy, target)
		}
		if pluginIconLabelFor(legacy) == "" {
			t.Errorf("legacy plugin icon %q has no label", legacy)
		}
	}
	for _, key := range []string{"code", "terminal", "globe", "braces", "rocket", "shield", "database", "cloud", "mail", "clock", "zap", "heart"} {
		if presetIconSVG(key) == nil {
			t.Errorf("plugin preset icon %q does not resolve", key)
		}
	}
}

func TestFormatJSONPluginFromRibbonWholeDocumentAndSelection(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset(`{"a":1,"b":[2,3]}`)
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Format JSON"); err != nil {
		t.Fatalf("click Format JSON plugin: %v", err)
	}
	tt.Frame()
	want := "{\n  \"a\": 1,\n  \"b\": [\n    2,\n    3\n  ]\n}"
	if got := d.Buf.String(); got != want {
		t.Errorf("whole document after Format JSON = %q, want %q", got, want)
	}
	if !d.Dirty.Peek() || !strings.Contains(a.toastText.Peek(), "Format JSON") {
		t.Errorf("after plugin: dirty=%v toast=%q", d.Dirty.Peek(), a.toastText.Peek())
	}

	// Selection only: the text outside the selection is untouched.
	text := `before {"x":1} after`
	d.Buf.Reset(text)
	d.St.Select(strings.Index(text, "{"), strings.Index(text, "}")+1)
	tt.Frame()
	if err := tt.Click("Format JSON"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	wantSel := "{\n  \"x\": 1\n}"
	wantText := "before " + wantSel + " after"
	if got := d.Buf.String(); got != wantText {
		t.Errorf("selection formatted document = %q, want %q", got, wantText)
	}
	if sel := d.St.Selection(); sel.Anchor != 7 || sel.Head != 7+len(wantSel) {
		t.Errorf("selection after format = %+v, want 7..%d", sel, 7+len(wantSel))
	}
	// The edit is one undoable step named after the plugin.
	if got := d.Buf.UndoName(); got != "Plugin: Format JSON" {
		t.Errorf("undo name = %q, want Plugin: Format JSON", got)
	}
}

func TestPublicIPPluginFetchesAndInsertsIntoDocument(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("Current address: ")
	d.St.Select(len("Current address: "), len("Current address: "))
	tt := ui.NewTester(a.view, 1360, 860)
	var gotURL string
	a.runPluginHTTP = func(rawurl string) (plugins.HTTPResult, error) {
		gotURL = rawurl
		return plugins.HTTPResult{Status: 200, Body: "203.0.113.7\n"}, nil
	}
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Public IP"); err != nil {
		t.Fatalf("click Public IP plugin: %v", err)
	}
	tt.Frame()
	if gotURL != "https://ifconfig.me/ip" {
		t.Errorf("Public IP requested %q, want https://ifconfig.me/ip", gotURL)
	}
	want := "Current address: Public IP: 203.0.113.7\n"
	if got := d.Buf.String(); got != want {
		t.Errorf("document after Public IP = %q, want %q", got, want)
	}
	if sel := d.St.Selection(); sel.Anchor != len(want) || sel.Head != len(want) {
		t.Errorf("caret after insert = %+v, want at %d", sel, len(want))
	}
	if !strings.Contains(a.toastText.Peek(), "Public IP") {
		t.Errorf("toast after Public IP = %q", a.toastText.Peek())
	}

	// Network failure alerts and leaves the document untouched.
	before := d.Buf.String()
	a.runPluginHTTP = func(string) (plugins.HTTPResult, error) {
		return plugins.HTTPResult{}, os.ErrDeadlineExceeded
	}
	var ip plugins.Plugin
	for _, p := range a.plugins {
		if p.Name == "Public IP" {
			ip = p
		}
	}
	a.runPlugin(ip)
	if got := d.Buf.String(); got != before {
		t.Errorf("failed Public IP changed document to %q", got)
	}
	if !strings.Contains(a.toastText.Peek(), "Could not reach ifconfig.me") {
		t.Errorf("failed Public IP toast = %q", a.toastText.Peek())
	}
	// A non-200 response also alerts without changing text.
	a.runPluginHTTP = func(string) (plugins.HTTPResult, error) {
		return plugins.HTTPResult{Status: 503, Body: "busy"}, nil
	}
	a.runPlugin(ip)
	if got := d.Buf.String(); got != before || !strings.Contains(a.toastText.Peek(), "HTTP 503") {
		t.Errorf("HTTP 503: doc=%q toast=%q", got, a.toastText.Peek())
	}
}

func TestDatePluginRunsCommandAndInsertsOutput(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("today: "), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	d.St.Select(len("today: "), len("today: "))
	var gotCmd, gotInput, gotDir string
	a.runPluginCommand = func(command, input, dir string) (plugins.CommandResult, error) {
		gotCmd, gotInput, gotDir = command, input, dir
		return plugins.CommandResult{Code: 0, Stdout: "2026-12-28\n"}, nil
	}
	var p plugins.Plugin
	for _, x := range a.plugins {
		if x.Name == "Date" {
			p = x
		}
	}
	if p.Name == "" {
		t.Fatal("Date default plugin missing")
	}
	a.runPlugin(p)
	if runtime.GOOS == "windows" {
		if !strings.HasPrefix(gotCmd, "powershell ") || !strings.Contains(gotCmd, "InvariantCulture") {
			t.Errorf("date ran %q, want PowerShell invariant-culture format", gotCmd)
		}
	} else if !strings.HasPrefix(gotCmd, "LC_ALL=C date ") {
		t.Errorf("date ran %q, want LC_ALL=C date", gotCmd)
	}
	if gotInput != "" || gotDir != dir {
		t.Errorf("date ran with (%q, %q), want empty input in %q", gotInput, gotDir, dir)
	}
	if got := d.Buf.String(); got != "today: 2026-12-28\n" {
		t.Errorf("document after Date = %q", got)
	}
	// A failing command alerts and leaves the document untouched.
	before := d.Buf.String()
	a.runPluginCommand = func(command, input, dir string) (plugins.CommandResult, error) {
		return plugins.CommandResult{Code: 1, Stderr: "date failed"}, nil
	}
	a.runPlugin(p)
	if got := d.Buf.String(); got != before {
		t.Errorf("failed Date changed document to %q", got)
	}
	if !strings.Contains(a.toastText.Peek(), "date failed") {
		t.Errorf("failed Date toast = %q", a.toastText.Peek())
	}
}

func TestPluginManagerDialogCreateEditDeleteShortcutAndRun(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("hello world\n")
	d.St.Select(6, 11)
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Plugin Manager"); err != nil {
		t.Fatalf("open Plugins manager: %v", err)
	}
	tt.Frame()
	if !a.pluginOpen.Peek() || !tt.HasText("Save Plugin") || !tt.HasText("YOUR PLUGINS") {
		t.Fatalf("Plugins dialog did not open: open=%v texts=%q", a.pluginOpen.Peek(), tt.Texts())
	}
	for _, want := range []string{"Plugin: Format JSON", "Plugin: Date", "Plugin: Public IP"} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("plugin list missing %q", want)
		}
	}
	// Left/right layout: the plugin list is a left sidebar, while the form
	// fields and the visual icon grid are on the right.
	listItem, _ := tt.Find("Plugin: Format JSON")
	nameField, ok := tt.Find("Plugin name")
	if !ok || nameField.X <= listItem.X {
		t.Errorf("plugin editor is not laid out to the right of the list: list=%+v field=%+v", listItem, nameField)
	}
	if _, ok := tt.Find("Plugin icon"); ok {
		t.Error("icon picker should be a visual grid, not the old text-only dropdown")
	}
	for _, iconLabel := range []string{"Plugin icon Lightning", "Plugin icon Rocket", "Plugin icon Database", "Plugin icon Clock"} {
		if _, ok := tt.Find(iconLabel); !ok {
			t.Errorf("visual icon grid missing %q", iconLabel)
		}
	}
	if _, ok := tt.Find("Search preset icons"); !ok {
		t.Error("preset icon picker missing search field")
	}
	if !tt.HasText("All 2537 icons") {
		t.Errorf("preset icon count missing: %q", tt.Texts())
	}
	nameBox, _ := tt.Find("Plugin name")
	descBox, _ := tt.Find("Plugin description")
	if descBox.W <= nameBox.W {
		t.Errorf("plugin name field (%.1f) should be shorter than description field (%.1f)", nameBox.W, descBox.W)
	}

	// There is no declarative command-line field; plugins are JavaScript and
	// run commands through MyGoPad.runCommand.
	if _, ok := tt.Find("Plugin command line"); ok {
		t.Error("plugin manager should not show a command line field")
	}
	if scriptBox, ok := tt.Find("Plugin script"); !ok || scriptBox.H < 100 {
		t.Errorf("plugin script editor should be a large area: box=%+v ok=%v", scriptBox, ok)
	}

	// Create a JavaScript plugin via the dialog fields.
	if err := tt.Click("Plugin name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Echo Selection")
	if err := tt.Click("Search preset icons"); err != nil {
		t.Fatalf("focus preset icon search: %v", err)
	}
	tt.Type("lightning")
	tt.Frame()
	if tt.HasText("All 2537 icons") {
		t.Errorf("preset icon search did not narrow results: %q", tt.Texts())
	}
	if _, ok := tt.Find("Plugin icon Rocket"); ok {
		t.Error("preset icon search should filter out non-matching icons")
	}
	if err := tt.Click("Plugin icon Lightning"); err != nil {
		t.Fatalf("choose icon Lightning after search: %v", err)
	}
	if err := tt.Click("Plugin color Red"); err != nil {
		t.Fatalf("choose red swatch: %v", err)
	}
	if err := tt.Click("Plugin script"); err != nil {
		t.Fatal(err)
	}
	tt.Type(`function Execute() { var res = MyGoPad.runCommand("echo " + MyGoPad.getSelectedText()); return res.code === 0; }`)
	chord := ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyE}
	a.pluginShortcut.Set(chord)
	tt.Frame()
	if err := tt.Click("Save Plugin"); err != nil {
		t.Fatalf("Save Plugin: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Added plugin Echo Selection") {
		t.Errorf("save confirmation missing: %q", tt.Texts())
	}
	saved, ok := a.pluginByID("echo-selection")
	if !ok {
		t.Fatalf("saved plugin not found in %+v", a.plugins)
	}
	if saved.Icon != "lucide:zap" || saved.Color != "#dc2626" || saved.Shortcut != chord.Accelerator() ||
		!strings.Contains(saved.Script, "getSelectedText") || !strings.Contains(saved.Script, "runCommand") {
		t.Errorf("saved plugin = %+v", saved)
	}
	if got := loadSettings(a.configDir); len(got.CustomCommands) != 0 {
		t.Errorf("plugins should not be written to settings customCommands: %+v", got.CustomCommands)
	}
	if _, err := os.Stat(filepath.Join(plugins.Dir(a.configDir), "echo-selection", "plugin.json")); err != nil {
		t.Errorf("plugin.json missing: %v", err)
	}

	// The palette lists the plugin command.
	item, ok := findCommandItem(a.commandItems(), "plugin:echo-selection")
	if !ok || item.Title != "Echo Selection" || item.Shortcut != chord || item.Disabled {
		t.Errorf("plugin palette item = %+v, ok=%v", item, ok)
	}

	// Run from the dialog after saving: the command expands {sel}.
	runs := []string{}
	a.runPluginCommand = func(command, input, dir string) (plugins.CommandResult, error) {
		runs = append(runs, command)
		return plugins.CommandResult{Code: 0}, nil
	}
	if err := tt.Click("Run"); err != nil {
		t.Fatalf("Run plugin: %v", err)
	}
	tt.Frame()
	if len(runs) != 1 || runs[0] != "echo world" {
		t.Errorf("Run executed %v, want [echo world]", runs)
	}

	// Close the dialog: the new plugin button appears at the end of the Tool ribbon and
	// its shortcut runs it.
	a.pluginOpen.Set(false)
	tt.Frame()
	if _, ok := tt.Find("Echo Selection"); !ok {
		t.Errorf("new plugin button missing from Tool ribbon: %q", tt.Texts())
	}
	runs = runs[:0]
	tt.Key(ui.Cmd|ui.Shift, ui.KeyE)
	tt.Frame()
	if len(runs) != 1 || runs[0] != "echo world" {
		t.Errorf("plugin shortcut executed %v, want [echo world]", runs)
	}

	// Editing a plugin loads its fields and Delete removes it.
	if err := tt.Click("Plugin Manager"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Plugin: Echo Selection"); err != nil {
		t.Fatalf("select saved plugin: %v", err)
	}
	tt.Frame()
	if a.pluginName.Peek() != "Echo Selection" || !strings.Contains(a.pluginScript.Peek(), "getSelectedText") || a.pluginIcon.Peek() != "lucide:zap" {
		t.Errorf("edit fields = name=%q script=%q icon=%q", a.pluginName.Peek(), a.pluginScript.Peek(), a.pluginIcon.Peek())
	}
	if err := tt.Click("Delete Plugin"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := a.pluginByID("echo-selection"); ok {
		t.Error("deleted plugin still configured")
	}
	if !tt.HasText("Deleted plugin Echo Selection") {
		t.Errorf("delete confirmation missing: %q", tt.Texts())
	}
	if _, ok := findCommandItem(a.commandItems(), "plugin:echo-selection"); ok {
		t.Error("deleted plugin still in command palette")
	}

	// Validation: duplicate name fails.
	if err := tt.Click("Plugin name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Format JSON")
	if err := tt.Click("Plugin script"); err != nil {
		t.Fatal(err)
	}
	tt.Type("function Execute() { return true; }")
	if err := tt.Click("Save Plugin"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !strings.Contains(a.pluginMsg.Peek(), "already exists") {
		t.Errorf("duplicate name message = %q", a.pluginMsg.Peek())
	}
}

func TestPluginManagerRunsJavaScriptPlugin(t *testing.T) {
	a := newTestApp(t)
	a.openPluginManager()
	d := a.newUntitled()
	d.Buf.Reset("hi there")
	a.pluginName.Set("Upper")
	a.pluginScript.Set("function Execute() { MyGoPad.setText(MyGoPad.getText().toUpperCase()); return true; }")
	if !a.savePlugin() {
		t.Fatalf("savePlugin: %s", a.pluginMsg.Peek())
	}
	p, ok := a.pluginByID("upper")
	if !ok {
		t.Fatalf("Upper plugin missing in %+v", a.plugins)
	}
	a.runPlugin(p)
	if got := d.Buf.String(); got != "HI THERE" {
		t.Errorf("script plugin result = %q, want HI THERE", got)
	}

	// Validation errors: bad color and missing script.
	a.pluginEditID = ""
	a.pluginName.Set("Bad Color")
	a.pluginScript.Set("function Execute() { return true; }")
	a.pluginColor.Set("red")
	if a.savePlugin() || !strings.Contains(a.pluginMsg.Peek(), "hex") {
		t.Errorf("bad color accepted or message = %q", a.pluginMsg.Peek())
	}
	a.pluginColor.Set("")
	a.pluginScript.Set("")
	if a.savePlugin() || !strings.Contains(a.pluginMsg.Peek(), "script") {
		t.Errorf("empty plugin accepted or message = %q", a.pluginMsg.Peek())
	}
}

func TestCustomCommandsMigrateToPlugins(t *testing.T) {
	dir := t.TempDir()
	seed := defaultSettings()
	seed.CustomCommands = []CustomCommand{{Name: "Echo Old", Command: "echo old {sel}", Shortcut: "Ctrl+Shift+E"}}
	if err := saveSettings(dir, seed); err != nil {
		t.Fatal(err)
	}
	a := newApp(dir)
	var ran string
	a.runPluginCommand = func(command, input, dir string) (plugins.CommandResult, error) {
		ran = command
		return plugins.CommandResult{Code: 0}, nil
	}
	found := false
	var migrated plugins.Plugin
	for _, p := range a.plugins {
		if p.Name == "Echo Old" {
			found = true
			migrated = p
			if !strings.Contains(p.Script, "echo old {sel}") || !strings.Contains(p.Script, "runCommand") || p.Shortcut == "" {
				t.Errorf("migrated plugin = %+v", p)
			}
		}
	}
	if !found {
		t.Fatalf("legacy custom command was not migrated: %+v", a.plugins)
	}
	// The migrated plugin is a JavaScript script that expands {sel} and runs
	// the command.
	d := a.newUntitled()
	d.Buf.Reset("hello world")
	d.St.Select(6, 11)
	a.runPlugin(migrated)
	if ran != "echo old world" {
		t.Errorf("migrated plugin ran %q, want %q", ran, "echo old world")
	}
	cfg := loadSettings(dir)
	if len(cfg.CustomCommands) != 0 {
		t.Errorf("legacy custom commands not cleared after migration: %+v", cfg.CustomCommands)
	}
	// Defaults are present alongside the migrated plugin, and a second start
	// does not duplicate it.
	b := newApp(dir)
	count := 0
	for _, p := range b.plugins {
		if p.Name == "Echo Old" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("migrated plugin count after reload = %d, want 1", count)
	}
}
