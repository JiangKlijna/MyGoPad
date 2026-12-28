package app

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSettingsDialogAppliesAndPersists(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Tool"); err != nil {
		t.Fatalf("click Tool tab: %v", err)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("open Settings: %v", err)
	}
	if !tt.HasText("Editor") || !tt.HasText("Apply") {
		t.Fatalf("Settings dialog did not open: %q", tt.Texts())
	}
	// Controls that live outside Settings are not duplicated inside it:
	// theme/appearance (View -> Appearance), word wrap/line numbers/whitespace/
	// Auto Braces/Autocomplete/Load Session (View -> Show), spell-check on/off
	// (View -> Tools), and file-tree width (draggable divider).
	for _, gone := range []string{
		"Theme", "Word wrap", "Line numbers", "Auto-close brackets and quotes",
		"Auto-completion and snippets", "Check spelling", "Show whitespace",
		"Restore files from last session", "Sidebar width",
	} {
		if _, ok := tt.Find(gone); ok {
			t.Errorf("Settings still duplicates external control %q", gone)
		}
	}
	// Font size shows its numeric value, and the minus/plus buttons update
	// the visible number.
	if _, ok := tt.Find("Font size value"); !ok {
		t.Fatal("font size numeric value is not displayed")
	}
	if !tt.HasText("13") {
		t.Errorf("default font size 13 is not visible: %q", tt.Texts())
	}
	if err := tt.Click("Font size increase"); err != nil {
		t.Fatalf("font size increase: %v", err)
	}
	tt.Frame()
	if !tt.HasText("14") {
		t.Errorf("font size value did not update to 14: %q", tt.Texts())
	}
	if err := tt.Click("Font size decrease"); err != nil {
		t.Fatalf("font size decrease: %v", err)
	}
	tt.Frame()
	if !tt.HasText("13") {
		t.Errorf("font size value did not return to 13: %q", tt.Texts())
	}
	if err := tt.Click("Font size increase"); err != nil {
		t.Fatalf("font size increase again: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("Tab size value"); !ok {
		t.Error("tab size numeric value is not displayed")
	}
	// Remaining non-duplicated settings still apply and persist.
	for _, label := range []string{"Show minimap", "Bold font", "Italic font"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("toggle %q: %v", label, err)
		}
	}
	if err := tt.Click("Apply"); err != nil {
		t.Fatalf("Apply settings: %v", err)
	}
	if a.cfg.FontSize != 14 {
		t.Errorf("font size = %v, want 14", a.cfg.FontSize)
	}
	if a.cfg.Theme != "bowpad" || a.cfg.ThemeVariant != "system" {
		t.Errorf("Settings changed theme to %q/%q, want bowpad/system untouched", a.cfg.Theme, a.cfg.ThemeVariant)
	}
	if !a.minimapOn.Peek() || !a.cfg.Minimap || !a.cfg.FontBold || !a.cfg.FontItalic || d.St.Font.Weight != 700 || !d.St.Font.Italic {
		t.Errorf("font/minimap settings not applied: cfg minimap=%v bold=%v italic=%v weight=%d italic=%v", a.cfg.Minimap, a.cfg.FontBold, a.cfg.FontItalic, d.St.Font.Weight, d.St.Font.Italic)
	}
	if d.St.Font.Size != 14 {
		t.Errorf("editor font size = %v, want 14", d.St.Font.Size)
	}
	// The removed duplicates keep their external defaults unchanged.
	if a.cfg.WordWrap || !a.cfg.LineNumbers || !a.cfg.AutoBraces || !a.cfg.AutoComplete || a.cfg.SpellCheck || a.cfg.ShowWhitespace != "selection" || !a.cfg.RestoreSession || a.cfg.FileTreeWidth != 260 {
		t.Errorf("Settings changed external-only options: %+v", a.cfg)
	}
	if a.settingsOpen.Peek() {
		t.Errorf("Settings dialog stayed open")
	}
	// The settings were written to disk.
	loaded := loadSettings(a.configDir)
	if loaded.FontSize != 14 || loaded.Theme != "bowpad" || loaded.ThemeVariant != "system" || !loaded.Minimap || !loaded.FontBold || !loaded.FontItalic || loaded.WordWrap || loaded.AutoBraces != true {
		t.Errorf("saved settings = %+v", loaded)
	}
	if !tt.HasText("Settings saved") && a.toastSeq.Peek() == 0 {
		t.Logf("toast not yet visible; texts: %q", tt.Texts())
	}
}

// TestCtrlWheelZoomsEditor verifies that Ctrl + mouse wheel (Cmd + wheel on
// macOS) zooms the active editor font in 10% steps without scrolling, while a
// plain wheel still scrolls and leaves the zoom unchanged.
func TestCtrlWheelZoomsEditor(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset(strings.Repeat("line of text\n", 200))
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()

	box, ok := tt.Find("Editor")
	if !ok {
		t.Fatal("editor box not found")
	}
	pt := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}

	// Plain wheel scrolls the editor and does not zoom.
	beforeScroll, _ := documentScroll(d)
	tt.Scroll(pt, 0, 80)
	tt.Frame()
	afterScroll, _ := documentScroll(d)
	if afterScroll <= beforeScroll {
		t.Errorf("plain wheel did not scroll editor: %.1f -> %.1f", beforeScroll, afterScroll)
	}
	if d.Zoom != 100 {
		t.Fatalf("plain wheel changed zoom to %d, want 100", d.Zoom)
	}

	// Ctrl + wheel up zooms in to 110% without scrolling the document.
	scrollBeforeZoom, _ := documentScroll(d)
	tt.HoldModifiers(ui.Cmd)
	tt.Scroll(pt, 0, -40)
	tt.HoldModifiers(0)
	tt.Frame()
	if d.Zoom != 110 {
		t.Fatalf("Ctrl+wheel up zoom = %d, want 110", d.Zoom)
	}
	if got := d.St.Font.Size; got != float32(a.cfg.FontSize)*1.1 {
		t.Errorf("editor font size after zoom in = %v, want %v", got, float32(a.cfg.FontSize)*1.1)
	}
	if !tt.HasText("110%") {
		t.Errorf("status bar zoom does not show 110%%: %q", tt.Texts())
	}
	// The wheel event is consumed by zooming (a font-size reflow may adjust
	// the scroll position slightly, but the -40 wheel delta is not applied).
	if scrollAfterZoom, _ := documentScroll(d); scrollAfterZoom < scrollBeforeZoom-10 {
		t.Errorf("Ctrl+wheel zoom scrolled the editor by the wheel delta: %.1f -> %.1f", scrollBeforeZoom, scrollAfterZoom)
	}

	// Ctrl + wheel down zooms back out to 100%.
	tt.HoldModifiers(ui.Cmd)
	tt.Scroll(pt, 0, 40)
	tt.HoldModifiers(0)
	tt.Frame()
	if d.Zoom != 100 {
		t.Errorf("Ctrl+wheel down zoom = %d, want 100", d.Zoom)
	}

	// A two-notch event zooms two steps, and zoom stays clamped to 50..300.
	tt.HoldModifiers(ui.Cmd)
	tt.Scroll(pt, 0, -80)
	tt.HoldModifiers(0)
	tt.Frame()
	if d.Zoom != 120 {
		t.Errorf("two-notch Ctrl+wheel zoom = %d, want 120", d.Zoom)
	}
	tt.HoldModifiers(ui.Cmd)
	tt.Scroll(pt, 0, 4000)
	tt.HoldModifiers(0)
	tt.Frame()
	if d.Zoom != 50 {
		t.Errorf("minimum zoom = %d, want 50", d.Zoom)
	}
	tt.HoldModifiers(ui.Cmd)
	tt.Scroll(pt, 0, -4000)
	tt.HoldModifiers(0)
	tt.Frame()
	if d.Zoom != 300 {
		t.Errorf("maximum zoom = %d, want 300", d.Zoom)
	}
}

func TestGotoLineDialog(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("zero\none\ntwo\nthree\nfour\n")
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Go to Line"); err != nil {
		t.Fatal(err)
	}
	if !a.gotoLineOpen.Peek() || !tt.HasText("Jumps as you type; keep editing or change the number anytime.") {
		t.Fatalf("Go to Line bar did not open: %v %q", a.gotoLineOpen.Peek(), tt.Texts())
	}
	// Typing a line:column jumps immediately without Enter and keeps the bar
	// open so the document can be edited at the same time.
	tt.Type("3:2")
	tt.Frame()
	if got := d.St.CursorPos(); got.Line != 2 || got.Col != 1 {
		t.Fatalf("cursor after typing 3:2 = %+v, want line 2 col 1", got)
	}
	if !a.gotoLineOpen.Peek() {
		t.Fatal("Go to Line bar closed after jumping")
	}
	// The editor stays usable while the bar is open.
	before := d.Buf.Len()
	if err := tt.Click("Editor"); err != nil {
		t.Fatalf("click editor while Go to Line bar is open: %v", err)
	}
	tt.Type("X")
	tt.Frame()
	if d.Buf.Len() != before+1 {
		t.Fatalf("editing with Go to Line bar open did not change the buffer: len %d -> %d", before, d.Buf.Len())
	}
	if !a.gotoLineOpen.Peek() {
		t.Fatal("Go to Line bar closed while editing the document")
	}
	// Refocus the line input, replace its number, and jump again without Enter.
	if err := tt.Click("Line number"); err != nil {
		t.Fatalf("refocus line number input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("1")
	tt.Frame()
	if got := d.St.CursorPos(); got.Line != 0 || got.Col != 0 {
		t.Errorf("cursor after changing number to 1 = %+v, want line 0 col 0", got)
	}
	if !a.gotoLineOpen.Peek() {
		t.Errorf("Go to Line bar closed after changing the number")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("5")
	tt.Frame()
	if got := d.St.CursorPos(); got.Line != 4 || got.Col != 0 {
		t.Errorf("cursor after changing number to 5 = %+v, want line 4 col 0", got)
	}
	// Close button dismisses the bar.
	if err := tt.Click("Close Go to Line"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.gotoLineOpen.Peek() {
		t.Error("Close Go to Line did not close the bar")
	}
}

func TestCommandPaletteRunsCommands(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("hello\n")
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Command Palette"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("New File") {
		t.Fatalf("palette items missing: %q", tt.Texts())
	}
	tt.Type("word wrap")
	if !tt.HasText("Toggle Word Wrap") {
		t.Fatalf("filtered palette missing Toggle Word Wrap: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if !a.cfg.WordWrap || !d.St.SoftWrap {
		t.Errorf("palette command did not toggle word wrap: cfg=%v editor=%v", a.cfg.WordWrap, d.St.SoftWrap)
	}
	if a.palOpen.Peek() {
		t.Errorf("palette stayed open after command")
	}
	// Run a command by ID through the registry.
	if !a.runCommand("edit.duplicate") {
		t.Errorf("duplicate command not found or disabled")
	}
	if got := d.Buf.String(); got != "hello\nhello\n" {
		t.Errorf("duplicate command result = %q", got)
	}
	// Disabled commands are not run.
	a.forceCloseDocument(d)
	if a.runCommand("file.close") {
		t.Errorf("file.close ran with no active document")
	}
}

func TestAboutSummaryAndSortDialogs(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("b\na\nc\n")
	tt := ui.NewTester(a.view, 1360, 860)

	a.aboutOpen.Set(true)
	tt.Frame()
	if !tt.HasText("Version 1.0.0") || !tt.HasText("Inno") && !tt.HasText("MyGoPad") {
		t.Fatalf("About dialog missing text: %q", tt.Texts())
	}
	tt.Click("Close")
	if a.aboutOpen.Peek() {
		t.Errorf("About dialog stayed open")
	}

	a.summaryOpen.Set(true)
	tt.Frame()
	if !tt.HasText("Document Summary") || !tt.HasText("Lines") || !tt.HasText("Words") {
		t.Fatalf("Summary dialog missing fields: %q", tt.Texts())
	}
	tt.Click("Close")
	if a.summaryOpen.Peek() {
		t.Errorf("Summary dialog stayed open")
	}

	if !a.runCommand("edit.sort") {
		t.Fatalf("sort command not runnable")
	}
	tt.Frame()
	if !a.sortOpen.Peek() || !tt.HasText("Descending order") {
		t.Fatalf("Sort dialog did not open: %q", tt.Texts())
	}
	tt.Click("Descending order")
	tt.Click("Sort")
	if a.sortOpen.Peek() {
		t.Errorf("Sort dialog stayed open")
	}
	if got := d.Buf.String(); got != "c\nb\na\n" {
		t.Errorf("descending sort = %q", got)
	}
}

func TestTabBarSwitchingReorderingAndClosing(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	p1 := filepath.Join(dir, "alpha.txt")
	p2 := filepath.Join(dir, "beta.txt")
	writeTestFile(t, p1, "alpha\n")
	writeTestFile(t, p2, "beta\n")
	d1, _ := a.openPath(p1)
	d2, _ := a.openPath(p2)
	tt := ui.NewTester(a.view, 1360, 860)
	if !tt.HasText("alpha.txt") || !tt.HasText("beta.txt") {
		t.Fatalf("tabs missing: %q", tt.Texts())
	}
	// Clicking the first tab activates its document. The tab is named
	// "Tab: alpha.txt" to tell it apart from the file tree row of the same
	// name.
	if err := tt.Click("Tab: alpha.txt"); err != nil {
		t.Fatalf("click alpha tab: %v", err)
	}
	if a.active.Peek() != d1 {
		t.Errorf("clicking tab did not activate alpha.txt")
	}
	// Closing a tab with its x button (clean document needs no prompt).
	if err := tt.Click("Close alpha.txt"); err != nil {
		t.Fatalf("click close button: %v", err)
	}
	if len(a.docs.Peek()) != 1 || a.docs.Peek()[0] != d2 {
		t.Errorf("after closing alpha: docs=%d", len(a.docs.Peek()))
	}
	if a.active.Peek() != d2 {
		t.Errorf("active after close = %v, want beta", a.active.Peek())
	}
	// Reordering the tab list moves the document and keeps the active one.
	d3 := a.newUntitled()
	tt.Frame()
	a.moveDocument(1, 0)
	if a.docs.Peek()[0] != d3 || a.docs.Peek()[1] != d2 {
		t.Errorf("reorder failed: %v", []string{a.docs.Peek()[0].displayName(), a.docs.Peek()[1].displayName()})
	}
	if a.active.Peek() != d3 {
		t.Errorf("active after reorder = %v, want d3", a.active.Peek())
	}
	// The New Tab button adds a document.
	n := len(a.docs.Peek())
	if err := tt.Click("New Tab"); err != nil {
		t.Fatalf("click New Tab: %v", err)
	}
	if len(a.docs.Peek()) != n+1 {
		t.Errorf("New Tab added %d docs, want 1", len(a.docs.Peek())-n)
	}
}

func TestRibbonButtonsDriveTheEditor(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("hello\n")
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Duplicate"); err != nil {
		t.Fatalf("click Duplicate: %v", err)
	}
	if got := d.Buf.String(); got != "hello\nhello\n" {
		t.Errorf("Duplicate ribbon button produced %q", got)
	}
	if err := tt.Click("Select All"); err != nil {
		t.Fatalf("click Select All: %v", err)
	}
	if got := d.St.SelectedText(); got != "hello\nhello\n" {
		t.Errorf("Select All ribbon button selected %q", got)
	}
	// Comment and Uncomment run the same commands the ribbon buttons run.
	a.runCommand("edit.comment")
	if got := d.Buf.String(); got != "// hello\n// hello\n" {
		t.Errorf("Comment command produced %q", got)
	}
	a.runCommand("edit.uncomment")
	if got := d.Buf.String(); got != "hello\nhello\n" {
		t.Fatalf("Uncomment command produced %q, want the original text", got)
	}
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Word Wrap"); err != nil {
		t.Fatalf("click Word Wrap: %v", err)
	}
	if !d.St.SoftWrap {
		t.Errorf("Word Wrap ribbon button did not reach the editor")
	}
	a.runCommand("view.zoomIn")
	tt.Frame()
	if d.Zoom != 110 {
		t.Errorf("zoom = %d, want 110", d.Zoom)
	}
	if !tt.HasText("110%") {
		t.Errorf("status bar zoom missing 110%%: %q", tt.Texts())
	}
	if err := tt.Click("Themes"); err != nil {
		t.Fatalf("open Theme Gallery: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Theme: BowPad Dark"); err != nil {
		t.Fatalf("choose BowPad Dark in gallery: %v", err)
	}
	if a.cfg.Theme != "bowpad" || a.cfg.ThemeVariant != "dark" {
		t.Errorf("theme = %q/%q, want bowpad/dark", a.cfg.Theme, a.cfg.ThemeVariant)
	}
	tt.Click("Close Themes")
	tt.Frame()
}

func TestKeyboardShortcuts(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("one\ntwo\n")
	tt := ui.NewTester(a.view, 1360, 860)

	// Ctrl+N creates a new tab.
	tt.Key(ui.Cmd, ui.KeyN)
	if len(a.docs.Peek()) != 2 {
		t.Fatalf("Ctrl+N created no tab: docs=%d", len(a.docs.Peek()))
	}
	// Ctrl+Shift+P opens the command palette.
	tt.Key(ui.Cmd|ui.Shift, ui.KeyP)
	if !a.palOpen.Peek() {
		t.Errorf("Ctrl+Shift+P did not open the palette")
	}
	tt.Key(0, ui.KeyEscape)
	// Switch back to the first document with Ctrl+1.
	tt.Key(ui.Cmd, ui.Key1)
	if a.active.Peek() != d {
		t.Fatalf("Ctrl+1 did not select the first tab")
	}
	// Ctrl+D deletes the current line by default.
	tt.Key(ui.Cmd, ui.KeyD)
	if got := d.Buf.String(); got != "two\n" {
		t.Errorf("Ctrl+D produced %q, want the current line deleted", got)
	}
	// Ctrl+T creates another new tab.
	n := len(a.docs.Peek())
	tt.Key(ui.Cmd, ui.KeyT)
	if len(a.docs.Peek()) != n+1 {
		t.Errorf("Ctrl+T created no tab")
	}
	// Ctrl+W closes the (clean) new tab without prompting.
	if err := tt.Click("Untitled 2"); err != nil {
		t.Fatalf("activate Untitled 2: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyW)
	if len(a.docs.Peek()) != n {
		t.Errorf("Ctrl+W did not close the tab: docs=%d want %d", len(a.docs.Peek()), n)
	}
}

func TestFileTreeFollowsActiveFile(t *testing.T) {
	a := newTestApp(t)
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	writeTestFile(t, filepath.Join(dir1, "sample.txt"), "sample text\n")
	writeTestFile(t, filepath.Join(dir1, "sub", "nested.txt"), "nested\n")
	writeTestFile(t, filepath.Join(dir2, "only2.txt"), "second folder\n")
	first := filepath.Join(dir1, "anchor.txt")
	second := filepath.Join(dir2, "anchor2.txt")
	writeTestFile(t, first, "anchor\n")
	writeTestFile(t, second, "anchor2\n")

	// Opening a file is the only way the tree gets its folder.
	if _, err := a.openPath(first); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1360, 860)
	if !a.treeOpen.Peek() || tt.HasText("EXPLORER") || !tt.HasText(filepath.Base(dir1)) {
		t.Fatalf("file tree header should show the folder name, not EXPLORER: %q", tt.Texts())
	}
	if a.rootDir.Peek() != dir1 {
		t.Fatalf("tree root = %q, want the active file's folder %q", a.rootDir.Peek(), dir1)
	}
	if !tt.HasText("sample.txt") || !tt.HasText("sub") || !tt.HasText("anchor.txt") {
		t.Fatalf("tree items missing: %q", tt.Texts())
	}
	// There is no "open folder" operation in the UI or the command palette.
	if tt.HasText("Open Folder…") || tt.HasText("Open Folder") {
		t.Errorf("UI still offers Open Folder: %q", tt.Texts())
	}
	if a.runCommand("file.openFolder") {
		t.Errorf("file.openFolder command still exists")
	}
	if _, err := a.openPath(dir1); err == nil {
		t.Errorf("openPath accepted a folder; only files should be openable")
	}

	// Double-clicking a sibling file opens it; the tree stays in the folder.
	box, ok := tt.Find("sample.txt")
	if !ok {
		t.Fatalf("find sample.txt: not found")
	}
	tt.ClickCount(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, 2)
	if a.active.Peek() == nil || a.active.Peek().displayName() != "sample.txt" {
		t.Fatalf("double-clicking a tree file did not open it: %v", a.active.Peek())
	}
	if a.rootDir.Peek() != dir1 {
		t.Errorf("tree root changed after opening a sibling file: %q", a.rootDir.Peek())
	}

	// Activating a tab in another folder moves the tree to that folder.
	if _, err := a.openPath(second); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.rootDir.Peek() != dir2 {
		t.Errorf("tree root after switching folders = %q, want %q", a.rootDir.Peek(), dir2)
	}
	if findTreeNode(a.treeRoots.Peek(), "only2.txt") == nil {
		t.Errorf("tree does not list the new active file's folder: %+v", a.treeRoots.Peek())
	}
	if findTreeNode(a.treeRoots.Peek(), "sample.txt") != nil {
		t.Errorf("tree still lists the previous folder's files")
	}
	if !tt.HasText("only2.txt") {
		t.Errorf("new folder's file not shown: %q", tt.Texts())
	}

	// Switching back to the first folder's tab moves the tree back.
	if err := tt.Click("Tab: sample.txt"); err != nil {
		t.Fatalf("click sample.txt tab: %v", err)
	}
	if a.rootDir.Peek() != dir1 {
		t.Errorf("tree root after switching back = %q, want %q", a.rootDir.Peek(), dir1)
	}
	if findTreeNode(a.treeRoots.Peek(), "sample.txt") == nil {
		t.Errorf("tree did not return to the first folder")
	}

	// An untitled active document keeps showing the last folder in the tree
	// (the left file folder stays open by default).
	a.newUntitled()
	tt.Frame()
	if a.rootDir.Peek() != dir1 {
		t.Errorf("untitled document tree root = %q, want last folder %q", a.rootDir.Peek(), dir1)
	}
	if findTreeNode(a.treeRoots.Peek(), "sample.txt") == nil {
		t.Errorf("tree lost the last folder's files for an untitled document: %+v", a.treeRoots.Peek())
	}
	if tt.HasText("No folder to show") {
		t.Errorf("tree unexpectedly empty for an untitled document: %q", tt.Texts())
	}

	// The folder that was shown last is remembered as the dialog starting
	// folder, and the tree's visibility is persisted.
	if loaded := loadSettings(a.configDir); loaded.LastFolder != dir1 || !loaded.FileTreeOpen {
		t.Errorf("tree state not saved: lastFolder=%q treeOpen=%v", loaded.LastFolder, loaded.FileTreeOpen)
	}
	// Closing the tree hides it.
	if err := tt.Click("Close File Tree"); err != nil {
		t.Fatalf("close file tree: %v", err)
	}
	if a.treeOpen.Peek() {
		t.Errorf("file tree still open")
	}
}
