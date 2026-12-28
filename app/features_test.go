package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNewCopyCommand(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "note.go")
	const text = "package main\n\nfunc main() {}\n"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	src, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if !a.runCommand("file.newCopy") {
		t.Fatalf("file.newCopy command missing or disabled")
	}
	cp := a.active.Peek()
	if cp == nil || cp == src {
		t.Fatalf("active document did not switch to the new copy")
	}
	if cp.Path != "" || cp.displayName() != "Copy of note.go" {
		t.Errorf("copy path=%q title=%q, want untitled \"Copy of note.go\"", cp.Path, cp.displayName())
	}
	if got := cp.Buf.String(); got != text {
		t.Errorf("copy text = %q, want source text", got)
	}
	if got := languageName(cp.Buf.Language()); got != "Go" {
		t.Errorf("copy language = %q, want Go", got)
	}
	if !cp.isDirty() || !cp.Dirty.Peek() {
		t.Errorf("new copy is not marked dirty")
	}
	if got := len(a.docs.Peek()); got != 2 {
		t.Errorf("open documents = %d, want 2", got)
	}
	cp.Buf.Reset("changed copy\n")
	if got := src.Buf.String(); got != text {
		t.Errorf("editing the copy changed the source: %q", got)
	}

	a2 := newTestApp(t)
	if a2.runCommand("file.newCopy") {
		t.Errorf("file.newCopy should be disabled without an active document")
	}
}

func TestRandomFileCommand(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	paths := map[string]string{}
	for _, name := range []string{"a.md", "b.md", "c.md", "skip.txt"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		paths[name] = p
	}
	if _, err := a.openPath(paths["a.md"]); err != nil {
		t.Fatal(err)
	}
	a.randInt = func(n int) int { return 0 }
	// Each round skips the active file and files already shown for this
	// folder; once every file was shown a new round starts. Non-.txt files
	// are preferred over skip.txt.
	want := []string{"b.md", "a.md", "c.md", "skip.txt", "a.md"}
	for i, name := range want {
		if !a.runCommand("file.random") {
			t.Fatalf("step %d: file.random missing or disabled", i)
		}
		active := a.active.Peek()
		if active == nil || !pathsEqual(active.Path, paths[name]) {
			t.Fatalf("step %d: active = %v, want %s", i, active, name)
		}
		if got := len(a.docs.Peek()); got != 1 {
			t.Errorf("step %d: open documents = %d, want 1 (the previous tab closes)", i, got)
		}
	}

	// An untitled document has no folder to scan.
	u := a.newUntitled()
	a.randomFileActive()
	if a.active.Peek() != u {
		t.Errorf("Random File replaced an untitled document")
	}
	if got := a.toastText.Peek(); !strings.Contains(got, "Save the file first") {
		t.Errorf("untitled Random File toast = %q", got)
	}
}

func TestFindFilesByName(t *testing.T) {
	dir := t.TempDir()
	write := func(rel string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(rel), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("alpha.go")
	write("beta_alpha.txt")
	write(filepath.Join("sub", "gamma_alpha.md"))
	write(filepath.Join("sub", "other.txt"))
	write(filepath.Join(".hidden", "alpha_hidden.go"))

	got := findFilesByName(dir, "alpha", true, 100)
	want := []string{
		filepath.Join(dir, "alpha.go"),
		filepath.Join(dir, "beta_alpha.txt"),
		filepath.Join(dir, "sub", "gamma_alpha.md"),
	}
	if !slices.Equal(got, want) {
		t.Errorf("findFilesByName(alpha, recursive) = %v, want %v", got, want)
	}
	top := findFilesByName(dir, "ALPHA", false, 100)
	wantTop := []string{filepath.Join(dir, "alpha.go"), filepath.Join(dir, "beta_alpha.txt")}
	if !slices.Equal(top, wantTop) {
		t.Errorf("findFilesByName(ALPHA, top level) = %v, want %v", top, wantTop)
	}
	if got := findFilesByName(dir, "*.md", true, 100); len(got) != 1 || filepath.Base(got[0]) != "gamma_alpha.md" {
		t.Errorf("wildcard search = %v, want only gamma_alpha.md", got)
	}
	if got := findFilesByName(dir, "gamma", true, 100); len(got) != 1 || !pathsEqual(got[0], filepath.Join(dir, "sub", "gamma_alpha.md")) {
		t.Errorf("gamma search = %v", got)
	}
	if got := findFilesByName(dir, "alpha", true, 1); len(got) != 1 || !pathsEqual(got[0], want[0]) {
		t.Errorf("limited search = %v, want the best match only", got)
	}
	if got := findFilesByName(dir, "", true, 10); len(got) != 0 {
		t.Errorf("empty query returned %v, want none", got)
	}
}

func TestFindFileDialog(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	write := func(rel, body string) string {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	anchor := write("anchor.txt", "anchor\n")
	write("alpha.go", "package main\n")
	write("beta_alpha.txt", "beta\n")
	write(filepath.Join("sub", "gamma_alpha.md"), "# gamma\n")
	if _, err := a.openPath(anchor); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1360, 860)
	a.openFindFile()
	tt.Frame()
	if !a.findFileOpen.Peek() || !tt.HasText("Find File") || !tt.HasText("Type a file name and press Enter") {
		t.Fatalf("Find File dialog did not open: %q", tt.Texts())
	}
	// The file name field has focus: typing and Enter opens a single match.
	tt.Type("gamma")
	tt.Key(0, ui.KeyEnter)
	if a.findFileOpen.Peek() {
		t.Errorf("Find File dialog stayed open after opening its single match")
	}
	if active := a.active.Peek(); active == nil || active.displayName() != "gamma_alpha.md" {
		t.Fatalf("single Find File match did not open: %v", a.active.Peek())
	}

	// Several matches are listed with a count, and clicking one opens it.
	a.openFindFile()
	tt.Frame()
	// The dialog starts in the active file's folder (sub); point it back at
	// the test root to find all three matches.
	a.findFileFolder.Set(dir)
	a.findFileQuery.Set("alpha")
	a.startFindFile()
	tt.Frame()
	if got := len(a.findFileResults.Peek()); got != 3 {
		t.Fatalf("Find File results = %d, want 3", got)
	}
	if !tt.HasText("3 files found") {
		t.Errorf("summary missing file count: %q", tt.Texts())
	}
	rel := filepath.Join("sub", "gamma_alpha.md")
	if !tt.HasText(rel) {
		t.Errorf("result list missing %q: %q", rel, tt.Texts())
	}
	if err := tt.Click(rel); err != nil {
		t.Fatalf("click Find File result %q: %v", rel, err)
	}
	if a.findFileOpen.Peek() || a.active.Peek() == nil || a.active.Peek().displayName() != "gamma_alpha.md" {
		t.Errorf("clicking a Find File result did not open it")
	}
}

func TestCustomMarksHighlightAndClear(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("alpha beta alpha\ngamma alpha\n")
	d.St.Select(0, 5) // "alpha"
	if !a.runCommand("edit.customMark1") {
		t.Fatalf("edit.customMark1 missing or disabled")
	}
	if got := a.customMarks.Peek()[0]; got != "alpha" {
		t.Fatalf("custom mark 1 = %q, want alpha", got)
	}
	if got := len(d.St.TextBackgrounds); got != 3 {
		t.Fatalf("highlighted ranges = %d, want 3 occurrences of alpha", got)
	}
	for _, bg := range d.St.TextBackgrounds {
		if bg.End-bg.Start != 5 {
			t.Errorf("highlight range [%d,%d) is not one alpha", bg.Start, bg.End)
		}
	}
	if got := len(d.St.ScrollMarks); got != 2 {
		t.Fatalf("scroll marks = %d, want 2 lines containing alpha", got)
	}

	// A second mark highlights beta on line 0 as well.
	d.St.Select(6, 10) // "beta"
	if !a.runCommand("edit.customMark2") {
		t.Fatalf("edit.customMark2 missing or disabled")
	}
	if got := a.customMarks.Peek()[1]; got != "beta" {
		t.Errorf("custom mark 2 = %q, want beta", got)
	}
	if got := len(d.St.TextBackgrounds); got != 4 {
		t.Errorf("highlighted ranges = %d, want 4 after adding beta", got)
	}
	if got := len(d.St.ScrollMarks); got != 3 {
		t.Errorf("scroll marks = %d, want 3 (alpha and beta on line 0, alpha on line 1)", got)
	}

	// Editing the text recomputes the highlights.
	d.Buf.Reset("alpha only\n")
	if got := len(d.St.TextBackgrounds); got != 1 {
		t.Errorf("highlighted ranges after edit = %d, want 1", got)
	}
	if got := len(d.St.ScrollMarks); got != 1 {
		t.Errorf("scroll marks after edit = %d, want 1", got)
	}

	// Clearing removes every mark and highlight.
	if !a.runCommand("edit.customMarkClear") {
		t.Fatalf("edit.customMarkClear missing")
	}
	if a.customMarks.Peek() != ([4]string{}) {
		t.Errorf("custom marks after clear = %v", a.customMarks.Peek())
	}
	if len(d.St.TextBackgrounds) != 0 || len(d.St.ScrollMarks) != 0 {
		t.Errorf("highlights remain after clear: %d backgrounds, %d scroll marks", len(d.St.TextBackgrounds), len(d.St.ScrollMarks))
	}

	// Running a mark command without a selection clears that slot.
	d.Buf.Reset("zzz\n")
	d.St.Select(0, 3)
	a.runCommand("edit.customMark3")
	if got := a.customMarks.Peek()[2]; got != "zzz" {
		t.Fatalf("custom mark 3 = %q, want zzz", got)
	}
	d.St.Select(0, 0)
	a.runCommand("edit.customMark3")
	if got := a.customMarks.Peek()[2]; got != "" {
		t.Errorf("custom mark 3 with no selection = %q, want cleared", got)
	}
	if len(d.St.TextBackgrounds) != 0 {
		t.Errorf("highlights remain after clearing mark 3: %d", len(d.St.TextBackgrounds))
	}
}

func TestFoldingToggleAndLevels(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("package main\n\nfunc outer() {\n\tif true {\n\t\tprintln(1)\n\t}\n}\n")
	a.setLanguageActive("Go")
	if !a.cfg.Folding || d.St.NoFolding {
		t.Fatalf("folding should default to on: cfg=%v noFolding=%v", a.cfg.Folding, d.St.NoFolding)
	}
	if !a.runCommand("edit.foldAll") {
		t.Fatalf("edit.foldAll missing")
	}
	if len(d.St.Folded()) == 0 {
		t.Fatalf("Fold All folded nothing")
	}
	a.unfoldAll()
	if len(d.St.Folded()) != 0 {
		t.Fatalf("Unfold All left %v folded", d.St.Folded())
	}

	if !a.runCommand("edit.foldLevel1") {
		t.Fatalf("edit.foldLevel1 missing")
	}
	lvl1 := d.St.Folded()
	if len(lvl1) == 0 {
		t.Fatalf("Fold to Level 1 folded nothing")
	}
	a.unfoldAll()
	if !a.runCommand("edit.foldLevel2") {
		t.Fatalf("edit.foldLevel2 missing")
	}
	lvl2 := d.St.Folded()
	if len(lvl2) == 0 {
		t.Fatalf("Fold to Level 2 folded nothing")
	}
	if slices.Equal(lvl1, lvl2) {
		t.Errorf("Fold to Level 1 and Level 2 folded the same lines: %v", lvl1)
	}

	// Folding off hides markers and stops folding commands.
	if !a.runCommand("view.foldingOff") {
		t.Fatalf("view.foldingOff missing")
	}
	if a.cfg.Folding || !d.St.NoFolding {
		t.Fatalf("folding off: cfg=%v noFolding=%v", a.cfg.Folding, d.St.NoFolding)
	}
	a.unfoldAll()
	a.runCommand("edit.foldAll")
	if len(d.St.Folded()) != 0 {
		t.Errorf("Fold All folded lines while folding is off: %v", d.St.Folded())
	}
	if loaded := loadSettings(a.configDir); loaded.Folding {
		t.Errorf("Folding off not persisted")
	}
	if !a.runCommand("view.foldingOn") {
		t.Fatalf("view.foldingOn missing")
	}
	if !a.cfg.Folding || d.St.NoFolding {
		t.Fatalf("folding on: cfg=%v noFolding=%v", a.cfg.Folding, d.St.NoFolding)
	}
	if loaded := loadSettings(a.configDir); !loaded.Folding {
		t.Errorf("Folding on not persisted")
	}

	// The Settings dialog (on the Tool tab) exposes the same toggle.
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Folding margin"); err != nil {
		t.Fatalf("toggle Folding margin: %v", err)
	}
	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	if a.cfg.Folding || !d.St.NoFolding {
		t.Errorf("Settings Folding margin toggle did not turn folding off")
	}
}

func TestSpellCheckUppercaseAndCheckAllOptions(t *testing.T) {
	a := newTestApp(t)
	next := a.cfg
	next.SpellCheck = true
	next.SpellLanguage = "builtin"
	next.SpellCheckUppercase = false
	next.SpellCheckAll = true
	a.setSettings(next)

	d := a.newUntitled()
	d.Buf.Reset("QwErT ZZQX wrold\n")
	diags := d.St.Diagnostics()
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "wrold") {
		t.Fatalf("uppercase off diagnostics = %+v, want only wrold", diags)
	}

	next = a.cfg
	next.SpellCheckUppercase = true
	a.setSettings(next)
	diags = d.St.Diagnostics()
	var msgs []string
	for _, diag := range diags {
		msgs = append(msgs, diag.Message)
	}
	all := strings.Join(msgs, " | ")
	if len(diags) != 3 {
		t.Fatalf("uppercase on diagnostics = %+v, want QwErT, ZZQX and wrold", diags)
	}
	for _, want := range []string{"QwErT", "ZZQX", "wrold"} {
		if !strings.Contains(all, want) {
			t.Errorf("uppercase on diagnostics missing %q: %s", want, all)
		}
	}

	// "Check all words" off: for code languages only comments and string
	// literals are checked.
	a.setLanguageActive("Go")
	d.Buf.Reset("package main\n\nfunc main() {\n\tzzqx := \"qqzj\" // wrold\n}\n")
	diags = d.St.Diagnostics()
	if len(diags) != 3 {
		t.Fatalf("check all diagnostics = %+v, want zzqx, qqzj and wrold", diags)
	}
	next = a.cfg
	next.SpellCheckAll = false
	a.setSettings(next)
	diags = d.St.Diagnostics()
	all = ""
	for _, diag := range diags {
		all += diag.Message + " | "
	}
	if len(diags) != 2 || !strings.Contains(all, "qqzj") || !strings.Contains(all, "wrold") || strings.Contains(all, "zzqx") {
		t.Fatalf("comments/strings diagnostics = %+v, want qqzj and wrold only", diags)
	}
	loaded := loadSettings(a.configDir)
	if loaded.SpellCheckAll || !loaded.SpellCheckUppercase {
		t.Errorf("spell options not persisted: all=%v upper=%v", loaded.SpellCheckAll, loaded.SpellCheckUppercase)
	}

	// Settings (on the Tool tab) exposes checkboxes for both options.
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Check words with uppercase letters"); err != nil {
		t.Fatalf("toggle uppercase option: %v", err)
	}
	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	if a.cfg.SpellCheckUppercase {
		t.Errorf("Settings toggle did not turn uppercase checking off")
	}
}
