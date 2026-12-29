package app

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func validSVGXML(t *testing.T, name string, data []byte) {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				return
			}
			t.Fatalf("%s is not well-formed XML: %v", name, err)
		}
	}
}

// TestLogoSVGs checks the embedded logo set: a black-backed Go gopher writing
// in a notebook, plus the horizontal wordmark asset.
func TestLogoSVGs(t *testing.T) {
	if icLogo == nil {
		t.Fatal("primary logo was not parsed")
	}
	primary := string(logoPrimarySVG)
	for _, want := range []string{`<svg`, `#0B0F14`, `#00ADD8`, `#2563EB`, `#FFFFFF`} {
		if !strings.Contains(primary, want) {
			t.Errorf("primary logo missing %q", want)
		}
	}
	validSVGXML(t, "logo.svg", logoPrimarySVG)
	validSVGXML(t, "logo-wordmark.svg", logoWordmarkSVG)
	wordmark := string(logoWordmarkSVG)
	for _, want := range []string{"MyGoPad", "#0B0F14", "00ADD8"} {
		if !strings.Contains(wordmark, want) {
			t.Errorf("wordmark logo missing %q", want)
		}
	}
	if _, err := os.Stat(filepath.Join("..", "internal", "branding", "assets", "logo.svg")); err != nil {
		t.Errorf("asset logo.svg missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join("..", "internal", "branding", "assets", "logo-wordmark.svg")); err != nil {
		t.Errorf("asset logo-wordmark.svg missing: %v", err)
	}
}

// TestRibbonIconsAreColorful verifies ribbon/toolbar icons use a varied
// BowPad-style color palette instead of one monochrome foreground.
func TestRibbonIconsAreColorful(t *testing.T) {
	if len(iconTints) < 50 {
		t.Fatalf("iconTints has %d entries, want at least 50", len(iconTints))
	}
	seen := map[any]struct{}{}
	for _, c := range iconTints {
		seen[c] = struct{}{}
	}
	if len(seen) < 8 {
		t.Errorf("iconTints uses only %d distinct colors, want a varied palette", len(seen))
	}
	for _, ic := range []*ui.SVG{icNew, icSave, icFind, icPrint, icSettings, icCode, icPalette, icSpell} {
		if _, ok := iconTints[ic]; !ok {
			t.Errorf("icon %p has no ribbon tint", ic)
		}
	}
}

// TestRibbonToggleCheckedStates verifies that toggle buttons expose a real
// checked state in the merged Main/Tool ribbon.
func TestRibbonToggleCheckedStates(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	// File tree defaults to open and is checked.
	if !tt.Checked("File Tree") {
		t.Fatal("File Tree should be checked while the tree is open")
	}
	if err := tt.Click("File Tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.treeOpen.Peek() || tt.Checked("File Tree") {
		t.Errorf("File Tree should be unchecked after closing: open=%v checked=%v", a.treeOpen.Peek(), tt.Checked("File Tree"))
	}
	if err := tt.Click("File Tree"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.treeOpen.Peek() || !tt.Checked("File Tree") {
		t.Errorf("File Tree should be checked after reopening: open=%v checked=%v", a.treeOpen.Peek(), tt.Checked("File Tree"))
	}

	// Word Wrap and Line Numbers follow their settings.
	beforeWrap := tt.Checked("Word Wrap")
	if err := tt.Click("Word Wrap"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.Checked("Word Wrap") == beforeWrap || a.cfg.WordWrap != !beforeWrap {
		t.Errorf("Word Wrap checked=%v config=%v, want flipped from %v", tt.Checked("Word Wrap"), a.cfg.WordWrap, beforeWrap)
	}
	beforeLines := tt.Checked("Line Numbers")
	if err := tt.Click("Line Numbers"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.Checked("Line Numbers") == beforeLines || a.cfg.LineNumbers != !beforeLines {
		t.Errorf("Line Numbers checked=%v config=%v, want flipped from %v", tt.Checked("Line Numbers"), a.cfg.LineNumbers, beforeLines)
	}

	// Read-only reflects the active document's read-only signal.
	if err := tt.Click("Read-only"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.active.Peek().ReadOnly || !tt.Checked("Read-only") {
		t.Errorf("Read-only should be checked: doc=%v checked=%v", a.active.Peek().ReadOnly, tt.Checked("Read-only"))
	}
	if err := tt.Click("Read-only"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.active.Peek().ReadOnly || tt.Checked("Read-only") {
		t.Errorf("Read-only should be unchecked again: doc=%v checked=%v", a.active.Peek().ReadOnly, tt.Checked("Read-only"))
	}

	// Spell checking lives in Tool → Tools, is off by default and its toggle
	// reflects the state.
	if tt.Checked("Spelling") {
		t.Error("Spelling should be unchecked by default")
	}
	if err := tt.Click("Spelling"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.spellOn.Peek() || !tt.Checked("Spelling") {
		t.Errorf("Spelling should be checked after enabling: signal=%v checked=%v", a.spellOn.Peek(), tt.Checked("Spelling"))
	}
	if err := tt.Click("Spelling"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.spellOn.Peek() || tt.Checked("Spelling") {
		t.Errorf("Spelling should be unchecked after disabling: signal=%v checked=%v", a.spellOn.Peek(), tt.Checked("Spelling"))
	}

	// Appearance exposes the base Light/Dark variant toggles and one Themes
	// button; theme families (BowPad, VS Code, Eclipse, IntelliJ IDEA,
	// Solarized) are not individual toolbar buttons.
	for _, needed := range []string{"Light", "Dark", "Themes"} {
		if _, ok := tt.Find(needed); !ok {
			t.Fatalf("View Appearance group missing %q", needed)
		}
	}
	for _, gone := range []string{"System", "All Themes", "VS Code Dark+", "Eclipse", "Eclipse Light", "Eclipse Dark", "IDEA Light", "Darcula"} {
		if _, ok := tt.Find(gone); ok {
			t.Errorf("Tool ribbon should not show the theme button %q", gone)
		}
	}
	if err := tt.Click("Dark"); err != nil {
		t.Fatalf("click Dark in Appearance: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "bowpad" || a.cfg.ThemeVariant != "dark" || !tt.Checked("Dark") || tt.Checked("Light") {
		t.Errorf("Dark quick toggle: cfg=%q/%q dark=%v light=%v", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Dark"), tt.Checked("Light"))
	}
	if err := tt.Click("Light"); err != nil {
		t.Fatalf("click Light in Appearance: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "bowpad" || a.cfg.ThemeVariant != "light" || !tt.Checked("Light") || tt.Checked("Dark") {
		t.Errorf("Light quick toggle: cfg=%q/%q light=%v dark=%v", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Light"), tt.Checked("Dark"))
	}
	if err := tt.Click("Themes"); err != nil {
		t.Fatalf("open Theme Gallery from Tool ribbon: %v", err)
	}
	tt.Frame()
	if !a.themeGalleryOpen.Peek() || !tt.HasText("Theme Gallery") {
		t.Fatalf("Themes button did not open the gallery: open=%v", a.themeGalleryOpen.Peek())
	}
	// Follow System is chosen from the gallery's Appearance strip, not a
	// ribbon button, and keeps the current theme family.
	if err := tt.Click("Appearance: Follow System"); err != nil {
		t.Fatalf("choose Follow System appearance in gallery: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "bowpad" || a.cfg.ThemeVariant != "system" || !tt.Checked("Appearance: Follow System") || tt.Checked("Appearance: Dark") {
		t.Errorf("gallery checks after Follow System: cfg=%q/%q dark=%v system=%v", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Appearance: Dark"), tt.Checked("Appearance: Follow System"))
	}
	// Choosing a variant card selects the family + variant, highlights the
	// matching appearance option, and leaves the ribbon Dark toggle checked.
	if err := tt.Click("Theme: BowPad Dark"); err != nil {
		t.Fatalf("choose BowPad Dark in gallery: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "bowpad" || a.cfg.ThemeVariant != "dark" || !tt.Checked("Theme: BowPad Dark") || tt.Checked("Theme: BowPad Light") || !tt.Checked("Appearance: Dark") || tt.Checked("Appearance: Follow System") {
		t.Errorf("gallery checks: cfg=%q/%q cardDark=%v cardLight=%v appDark=%v appSystem=%v", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Theme: BowPad Dark"), tt.Checked("Theme: BowPad Light"), tt.Checked("Appearance: Dark"), tt.Checked("Appearance: Follow System"))
	}
	if err := tt.Click("Close Themes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.themeGalleryOpen.Peek() {
		t.Error("Close Themes did not close the gallery")
	}
	if !tt.Checked("Dark") || tt.Checked("Light") {
		t.Errorf("ribbon quick toggles after gallery BowPad Dark: dark=%v light=%v", tt.Checked("Dark"), tt.Checked("Light"))
	}
}

// TestCompactRibbonFitsWidth checks that the compact icon-and-label ribbon
// keeps all Main and View commands on screen at the default 1360px window
// width.
func TestCompactRibbonFitsWidth(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)
	checkVisible := func(tab string, labels ...string) {
		for _, label := range labels {
			box, ok := tt.Find(label)
			if !ok {
				t.Errorf("%s: %q not found", tab, label)
				continue
			}
			if box.X+box.W > 1360 || box.Y+box.H > 190 {
				t.Errorf("%s: %q box %+v is outside the compact ribbon", tab, label, box)
			}
		}
	}
	checkVisible("Main", "File", "Editing", "Search", "Go To & Bookmarks", "Format", "Code & Encoding",
		"Line Endings", "Convert to", "History", "No Empty Lines", "Brace Match", "Syntax")
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	checkVisible("Tool", "Show", "Zoom", "Print", "Appearance", "Ribbon", "Tools", "Plugins",
		"Print Preview", "Light", "Dark", "Themes", "Small", "Default", "Large", "Plugin Manager", "Format JSON", "Date", "Public IP",
		"Full Screen", "Console", "Explorer", "Spelling", "Snippets", "Style Colors", "Shortcuts", "GC", "Settings", "About")
	if _, ok := tt.Find("Regex Capture"); ok {
		t.Error("Tool ribbon still duplicates Regex Capture from Edit→Search")
	}
}

// TestRibbonSizesDefaultSmallLarge checks the three ribbon toolbar sizes:
// Default (the new default, roomier than the original compact ribbon), Small
// (the original compact size) and Large. Switching size rebuilds the top bar,
// tabs and command buttons with the selected metrics, persists ribbonSize, is
// available from the Tool ribbon and commands, and every size still fits the
// default 1360px window.
func TestRibbonSizesDefaultSmallLarge(t *testing.T) {
	a := newTestApp(t)
	if a.cfg.RibbonSize != ribbonSizeDefault {
		t.Fatalf("default ribbon size = %q, want %q", a.cfg.RibbonSize, ribbonSizeDefault)
	}
	if normalizeRibbonSize("huge") != ribbonSizeDefault {
		t.Errorf("normalizeRibbonSize(huge) = %q, want default", normalizeRibbonSize("huge"))
	}
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()

	tabBox := func() ui.Rect {
		t.Helper()
		b, ok := tt.Find("Ribbon tab: Main")
		if !ok {
			t.Fatal("Main ribbon tab not found")
		}
		return b
	}
	chipBox := func(name string) ui.Rect {
		t.Helper()
		b, ok := tt.Find(name)
		if !ok {
			t.Fatalf("ribbon chip %q not found", name)
		}
		return b
	}

	// The new default is bigger than the original compact ribbon.
	def := ribbonMetricsFor(ribbonSizeDefault)
	if got := tabBox().H; got != def.tabHeight {
		t.Errorf("default ribbon tab height = %v, want %v", got, def.tabHeight)
	}
	if got := chipBox("Save").H; got != def.chipHeight {
		t.Errorf("default ribbon chip height = %v, want %v", got, def.chipHeight)
	}
	if !(def.chipHeight > ribbonMetricsFor(ribbonSizeSmall).chipHeight && def.chipHeight < ribbonMetricsFor(ribbonSizeLarge).chipHeight) {
		t.Errorf("chip heights are not small < default < large: %v < %v < %v", ribbonMetricsFor(ribbonSizeSmall).chipHeight, def.chipHeight, ribbonMetricsFor(ribbonSizeLarge).chipHeight)
	}

	// Tool → Ribbon exposes Small / Default / Large with the current size checked.
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, label := range []string{"Ribbon", "Small", "Default", "Large"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("Tool ribbon missing %q", label)
		}
	}
	if !tt.Checked("Default") || tt.Checked("Small") || tt.Checked("Large") {
		t.Errorf("initial ribbon size checks: small=%v default=%v large=%v", tt.Checked("Small"), tt.Checked("Default"), tt.Checked("Large"))
	}

	// Small restores the original compact metrics and persists.
	if err := tt.Click("Small"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.cfg.RibbonSize != ribbonSizeSmall || loadSettings(a.configDir).RibbonSize != ribbonSizeSmall {
		t.Errorf("after Small: cfg=%q saved=%q", a.cfg.RibbonSize, loadSettings(a.configDir).RibbonSize)
	}
	if !tt.Checked("Small") || tt.Checked("Default") || tt.Checked("Large") {
		t.Errorf("Small size checks: small=%v default=%v large=%v", tt.Checked("Small"), tt.Checked("Default"), tt.Checked("Large"))
	}
	if got := tabBox().H; got != ribbonMetricsFor(ribbonSizeSmall).tabHeight {
		t.Errorf("small ribbon tab height = %v, want %v", got, ribbonMetricsFor(ribbonSizeSmall).tabHeight)
	}
	if got := chipBox("Zoom In").H; got != ribbonMetricsFor(ribbonSizeSmall).chipHeight {
		t.Errorf("small ribbon chip height = %v, want %v", got, ribbonMetricsFor(ribbonSizeSmall).chipHeight)
	}

	// Large enlarges tabs and chips further and persists; the still-active
	// Tool tab stays selected across the rebuild.
	if err := tt.Click("Large"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.cfg.RibbonSize != ribbonSizeLarge || loadSettings(a.configDir).RibbonSize != ribbonSizeLarge {
		t.Errorf("after Large: cfg=%q saved=%q", a.cfg.RibbonSize, loadSettings(a.configDir).RibbonSize)
	}
	if !tt.Checked("Large") || tt.Checked("Small") || tt.Checked("Default") {
		t.Errorf("Large size checks: small=%v default=%v large=%v", tt.Checked("Small"), tt.Checked("Default"), tt.Checked("Large"))
	}
	if got := tabBox().H; got != ribbonMetricsFor(ribbonSizeLarge).tabHeight {
		t.Errorf("large ribbon tab height = %v, want %v", got, ribbonMetricsFor(ribbonSizeLarge).tabHeight)
	}
	if got := chipBox("Zoom In").H; got != ribbonMetricsFor(ribbonSizeLarge).chipHeight {
		t.Errorf("large ribbon chip height = %v, want %v", got, ribbonMetricsFor(ribbonSizeLarge).chipHeight)
	}
	if !tt.HasText("Appearance") {
		t.Error("Tool ribbon collapsed after switching to Large")
	}

	// Every size fits the default 1360px window on the widest (Edit) tab.
	for _, size := range ribbonSizeOptions() {
		if !a.runCommand("view.ribbon" + map[string]string{ribbonSizeSmall: "Small", ribbonSizeDefault: "Default", ribbonSizeLarge: "Large"}[size]) {
			t.Fatalf("command for ribbon size %q missing", size)
		}
		tt.Frame()
		tt.Frame()
		if a.cfg.RibbonSize != size || loadSettings(a.configDir).RibbonSize != size {
			t.Errorf("command %s: cfg=%q saved=%q", size, a.cfg.RibbonSize, loadSettings(a.configDir).RibbonSize)
		}
		// Make sure we are on the Main tab, expanded.
		if a.ribbonTab.Peek() != 0 || a.ribbonCollapsed.Peek() {
			a.ribbonTab.Set(0)
			a.ribbonCollapsed.Set(false)
			tt.Frame()
		}
		syntax := chipBox("Syntax")
		if syntax.X+syntax.W > 1360 {
			t.Errorf("Main ribbon overflows 1360px at size %s: Syntax right=%.1f", size, syntax.X+syntax.W)
		}
	}
	if a.cfg.RibbonSize != ribbonSizeLarge {
		t.Errorf("final ribbon size after commands = %q, want large", a.cfg.RibbonSize)
	}
}

// TestEditRibbonLayoutAdjustments checks the revised Main ribbon: File 2×3
// without Close, Editing without Properties with History at the last column's
// bottom, paired Search rows, Summary moved to the status bar, symmetric
// Format pairs, and group titles aligned to the ribbon's bottom edge.
func TestEditRibbonLayoutAdjustments(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	box := func(name string) (left, top, right, bottom float64) {
		t.Helper()
		b, ok := tt.Find(name)
		if !ok {
			t.Fatalf("%q not found", name)
		}
		return float64(b.X), float64(b.Y), float64(b.X + b.W), float64(b.Y + b.H)
	}
	near := func(a, b float64) bool {
		d := a - b
		return d > -0.75 && d < 0.75
	}

	// 1. Edit→File: no Close; six buttons, two per row, three rows.
	if _, ok := tt.Find("Close"); ok {
		t.Error("Edit→File still contains the Close button")
	}
	fileButtons := []string{"New", "Open", "Save", "Save As", "Save All", "Reload"}
	fileBox := map[string][4]float64{}
	for _, name := range fileButtons {
		l, tp, r, bt := box(name)
		fileBox[name] = [4]float64{l, tp, r, bt}
	}
	for _, pair := range [][2]string{{"New", "Open"}, {"Save", "Save As"}, {"Save All", "Reload"}} {
		if !near(fileBox[pair[0]][1], fileBox[pair[1]][1]) {
			t.Errorf("File row %v not aligned: y=%.1f and %.1f", pair, fileBox[pair[0]][1], fileBox[pair[1]][1])
		}
	}
	if !(fileBox["New"][1] < fileBox["Save"][1] && fileBox["Save"][1] < fileBox["Save All"][1]) {
		t.Errorf("File rows not stacked: y = %.1f, %.1f, %.1f", fileBox["New"][1], fileBox["Save"][1], fileBox["Save All"][1])
	}
	if !near(fileBox["New"][0], fileBox["Save"][0]) || !near(fileBox["Save"][0], fileBox["Save All"][0]) ||
		!near(fileBox["Open"][0], fileBox["Save As"][0]) || !near(fileBox["Save As"][0], fileBox["Reload"][0]) {
		t.Error("File columns are not aligned")
	}

	// 2. Edit→Editing: no Properties; History at the last column's bottom.
	if _, ok := tt.Find("Properties"); ok {
		t.Error("Edit→Editing still shows Properties")
	}
	histL, histY, _, _ := box("History")
	undoL, _, _, _ := box("Undo")
	delL, delY, _, _ := box("Delete File")
	endL, _, _, _ := box("Edit at End")
	if histL <= endL || !near(histL, undoL) || !near(histL, delL) {
		t.Errorf("History left=%.1f is not in the last Editing column (Undo x=%.1f, Edit at End x=%.1f)", histL, undoL, endL)
	}
	if !(histY > delY) {
		t.Errorf("History y=%.1f is not below Delete File y=%.1f", histY, delY)
	}

	// 3. Edit→Search paired rows: Find/Replace, Find Previous/Find Next,
	// Find in Files/Find File, Regex Capture.
	findL, findY, _, _ := box("Find")
	repL, repY, _, _ := box("Replace")
	prevL, prevY, _, _ := box("Find Previous")
	nextL, nextY, _, _ := box("Find Next")
	fifL, fifY, _, _ := box("Find in Files")
	ffL, ffY, _, _ := box("Find File")
	rxL, rxY, _, _ := box("Regex Capture")
	if !near(findY, repY) || !near(prevY, nextY) || !near(fifY, ffY) {
		t.Errorf("Search pairs not aligned: Find/Replace y=%.1f/%.1f, Prev/Next=%.1f/%.1f, Files/File=%.1f/%.1f",
			findY, repY, prevY, nextY, fifY, ffY)
	}
	if !near(findL, prevL) || !near(prevL, fifL) || !near(fifL, rxL) {
		t.Errorf("Search first column not aligned: x=%.1f, %.1f, %.1f, %.1f", findL, prevL, fifL, rxL)
	}
	if !near(repL, nextL) || !near(nextL, ffL) {
		t.Errorf("Search second column not aligned: x=%.1f, %.1f, %.1f", repL, nextL, ffL)
	}
	if !(findY < prevY && prevY < fifY && fifY < rxY) {
		t.Errorf("Search rows not in order: y=%.1f, %.1f, %.1f, %.1f", findY, prevY, fifY, rxY)
	}

	// 4. Summary is no longer in the ribbon; it is at the far left of the
	// status bar and opens the document summary dialog.
	sumL, sumY, _, _ := box("Summary")
	posL, posY, _, _ := box("Ln 1, Col 1")
	if sumL >= posL || sumY < 800 || sumY > posY {
		t.Errorf("Summary box left=%.1f y=%.1f is not at the left of the status bar (Ln box left=%.1f y=%.1f)", sumL, sumY, posL, posY)
	}
	if err := tt.Click("Summary"); err != nil {
		t.Fatalf("click status-bar Summary: %v", err)
	}
	tt.Frame()
	if !a.summaryOpen.Peek() {
		t.Error("status-bar Summary did not open the summary dialog")
	}
	a.summaryOpen.Set(false)
	tt.Frame()

	// 5. Format pairs share rows symmetrically.
	upL, upY, _, _ := box("UPPER")
	loL, loY, _, _ := box("lower")
	tiL, tiY, _, _ := box("Title")
	tabL, tabY, _, _ := box("Tabs↔Spaces")
	spL, spY, _, _ := box("Spaces↔Tabs")
	trL, trY, _, _ := box("Trim")
	mvUL, mvUY, _, _ := box("Move Up")
	mvDL, mvDY, _, _ := box("Move Down")
	soL, soY, _, _ := box("Sort Lines")
	jnL, jnY, _, _ := box("Join Lines")
	neL, neY, _, _ := box("No Empty Lines")
	for _, row := range []struct {
		name string
		y    []float64
	}{
		{"UPPER/lower/Title", []float64{upY, loY, tiY}},
		{"Tabs↔Spaces/Spaces↔Tabs/Trim", []float64{tabY, spY, trY}},
		{"Move Up/Move Down/Sort Lines", []float64{mvUY, mvDY, soY}},
		{"Join Lines/No Empty Lines", []float64{jnY, neY}},
	} {
		for _, y := range row.y[1:] {
			if !near(y, row.y[0]) {
				t.Errorf("Format row %s not aligned: y=%.1f vs %.1f", row.name, row.y[0], y)
			}
		}
	}
	if !(upY < tabY && tabY < mvUY && mvUY < jnY) {
		t.Errorf("Format rows not stacked: y=%.1f, %.1f, %.1f, %.1f", upY, tabY, mvUY, jnY)
	}
	if !(upL < loL && loL < tiL) || !(tabL < spL && spL < trL) || !(mvUL < mvDL && mvDL < soL) || !(jnL < neL) {
		t.Error("Format paired columns are not left-to-right symmetric")
	}

	// Code & Encoding is two columns of four after moving Line Endings to
	// Format and Syntax in from View Tools.
	if _, ok := tt.Find("Header / Source"); ok {
		t.Error("Code & Encoding still shows Header / Source")
	}
	if _, ok := tt.Find("Language"); ok {
		t.Error("Code & Encoding still shows Language")
	}
	// Line Endings moved from Code & Encoding to Format's last row.
	leL, leY, _, _ := box("Line Endings")
	sortL, sortY, _, _ := box("Sort Lines")
	if !near(leL, sortL) || leY <= sortY {
		t.Errorf("Line Endings box x=%.1f y=%.1f is not below Sort Lines in Format (x=%.1f y=%.1f)", leL, leY, sortL, sortY)
	}
	leftCode := []string{"Comment", "Uncomment", "Fold", "Unfold All"}
	rightCode := []string{"Brace Match", "Load as", "Convert to", "Syntax"}
	colX := func(names []string) []float64 {
		t.Helper()
		out := make([]float64, len(names))
		for i, n := range names {
			out[i], _, _, _ = box(n)
		}
		return out
	}
	lx, rx := colX(leftCode), colX(rightCode)
	// Syntax sits in the last Code & Encoding row, right column.
	synL, synY, _, _ := box("Syntax")
	_, bottomLeftY, _, _ := box("Unfold All")
	if !near(synL, rx[0]) || !near(synY, bottomLeftY) {
		t.Errorf("Syntax box x=%.1f y=%.1f is not at Code & Encoding bottom-right (x=%.1f bottom row y=%.1f)", synL, synY, rx[0], bottomLeftY)
	}
	for i := range leftCode {
		if !near(lx[i], lx[0]) || !near(rx[i], rx[0]) || rx[i] <= lx[i] {
			t.Errorf("Code & Encoding columns misaligned: left=%v right=%v", lx, rx)
			break
		}
		_, yL, _, _ := box(leftCode[i])
		_, yR, _, _ := box(rightCode[i])
		if !near(yL, yR) {
			t.Errorf("Code & Encoding row %d misaligned: %.1f vs %.1f", i, yL, yR)
		}
		if i > 0 {
			_, prevY, _, _ := box(leftCode[i-1])
			if !(yL > prevY) {
				t.Errorf("Code & Encoding rows not stacked at %q", leftCode[i])
			}
		}
	}

	// 6. Group titles are pinned to the bottom of the ribbon for both tabs,
	// including short groups.
	labelTops := func(labels ...string) []float64 {
		t.Helper()
		out := make([]float64, len(labels))
		for i, name := range labels {
			_, out[i], _, _ = box(name)
		}
		return out
	}
	checkBottom := func(tab string, labels ...string) {
		t.Helper()
		ys := labelTops(labels...)
		for i := 1; i < len(ys); i++ {
			if !near(ys[i], ys[0]) {
				t.Errorf("%s group labels not aligned at bottom: %v (y=%.1f)", tab, labels, ys)
				return
			}
		}
		if ys[0] < 120 {
			t.Errorf("%s group labels too high (y=%.1f), want pinned to ribbon bottom", tab, ys[0])
		}
	}
	checkBottom("Main", "Editing", "Search", "Go To & Bookmarks", "Format", "Code & Encoding")
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// ("Print" is skipped because the Print button has the same name as its group title.)
	checkBottom("Tool", "Show", "Zoom", "Appearance", "Ribbon", "Tools", "Plugins")
}

// TestViewRibbonCleanupAndTabListButton verifies the revised Tool tab and the
// Tab List button moved to the left edge of the file tab bar.
func TestViewRibbonCleanupAndTabListButton(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	tabListBox, ok := tt.Find("Tab List")
	if !ok {
		t.Fatal("Tab List button missing from the tab bar")
	}
	tabBox, ok := tt.Find("Tab: Untitled 1")
	if !ok {
		t.Fatal("first file tab missing")
	}
	if tabListBox.X >= tabBox.X {
		t.Errorf("Tab List button x=%.1f is not left of the first tab x=%.1f", tabListBox.X, tabBox.X)
	}
	if err := tt.Click("Tab List"); err != nil {
		t.Fatalf("click Tab List in the tab bar: %v", err)
	}
	tt.Frame()
	if !a.tabListOpen.Peek() {
		t.Fatal("Tab List button in the tab bar did not open the dialog")
	}
	if err := tt.Click("Close Tab List"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, gone := range []string{"Tail", "Page Setup", "Load as", "Convert to", "Find File", "Find in Files", "Close All", "Reload", "Line Endings", "Syntax", "Encoding & Syntax", "Regex Capture"} {
		if tt.HasExactText(gone) {
			t.Errorf("Tool ribbon still shows %q: %q", gone, tt.Texts())
		}
	}
	// Tab List now lives only in the tab bar, not in the Tool ribbon.
	if _, ok := tt.Find("Tab List"); !ok {
		t.Error("Tab List button disappeared from the tab bar on the Tool tab")
	}
	// Zoom and Print are separate groups; Print contains Print Preview.
	for _, label := range []string{"Zoom", "Print"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("Tool ribbon missing %q group", label)
		}
	}
	zoomIn, _ := tt.Find("Zoom In")
	zoomOut, _ := tt.Find("Zoom Out")
	zoom100, _ := tt.Find("Zoom 100%")
	zoomLabel, _ := tt.Find("Zoom")
	if zoomIn.X != zoomOut.X || zoomIn.X != zoom100.X || !(zoomIn.Y < zoomOut.Y && zoomOut.Y < zoom100.Y) {
		t.Errorf("Zoom group layout unexpected: label=%+v in=%+v out=%+v 100=%+v", zoomLabel, zoomIn, zoomOut, zoom100)
	}
	if zoomLabel.Y <= zoom100.Y {
		t.Errorf("Zoom group label y=%.1f is not below its buttons", zoomLabel.Y)
	}
	p1, ok1 := tt.Find("Print")
	p2, ok2 := tt.Find("Print Now")
	p3, ok3 := tt.Find("Print Preview")
	if !ok1 || !ok2 || !ok3 || p1.X != p2.X || p1.X != p3.X || !(p1.Y < p2.Y && p2.Y < p3.Y) {
		t.Errorf("Print group layout unexpected: print=%v now=%v preview=%v", p1, p2, p3)
	}
	// Tools (Full Screen, GC, Settings, About…) live on the Tool ribbon after Zoom.
	full, okFull := tt.Find("Full Screen")
	zoomGroup, _ := tt.Find("Zoom")
	if !okFull || full.X <= zoomGroup.X {
		t.Errorf("Full Screen box %+v is not in the Tools area", full)
	}
	// Default-on Show toggles are sorted above default-off toggles.
	onBoxes := []string{"File Tree", "Line Numbers", "Whitespace", "Auto Braces", "Autocomplete", "Load Session"}
	offBoxes := []string{"Word Wrap", "Read-only"}
	maxOnY, minOffY := float32(0), float32(100000)
	for _, n := range onBoxes {
		if !tt.Checked(n) {
			t.Errorf("%q should be checked by default", n)
		}
		b, _ := tt.Find(n)
		if b.Y > maxOnY {
			maxOnY = b.Y
		}
	}
	for _, n := range offBoxes {
		if tt.Checked(n) {
			t.Errorf("%q should be unchecked by default", n)
		}
		b, _ := tt.Find(n)
		if b.Y < minOffY {
			minOffY = b.Y
		}
	}
	if maxOnY >= minOffY {
		t.Errorf("default-on Show toggles y=%.1f are not all above default-off toggles y=%.1f", maxOnY, minOffY)
	}
	// Tools and Plugins are on the Tool ribbon, with Plugins last.
	if _, ok := tt.Find("Settings"); !ok {
		t.Error("Tool ribbon missing Settings")
	}
	for _, want := range []string{"Format JSON", "Date", "Public IP"} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("Tool ribbon missing default plugin %q", want)
		}
	}
	toolsLabel, okTools := tt.Find("Tools")
	pluginsLabel, okPlug := tt.Find("Plugins")
	if !okTools || !okPlug || pluginsLabel.X <= toolsLabel.X {
		t.Errorf("Plugins group %+v is not after Tools group %+v", pluginsLabel, toolsLabel)
	}
	if full.X >= pluginsLabel.X {
		t.Errorf("Full Screen box %+v is not before the Plugins group %+v", full, pluginsLabel)
	}
	// About is the last Tools button in the last column, below GC; Settings is
	// between them.
	about, okA := tt.Find("About")
	gc, okG := tt.Find("GC")
	if !okA || !okG {
		t.Fatalf("Tools missing About/GC: %v %v", okA, okG)
	}
	if gc.X != about.X || about.Y <= gc.Y+35 {
		t.Errorf("About is not the last Tools button below GC (with Settings in between): GC=%+v About=%+v", gc, about)
	}
}

// TestLanguageDialogSelectsLanguage verifies the searchable language dialog
// replaces the long language menu.
func TestLanguageDialogSelectsLanguage(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Syntax"); err != nil {
		t.Fatalf("open Language dialog from Main ribbon: %v", err)
	}
	tt.Frame()
	if !a.langOpen.Peek() || !tt.HasText("Select Language") {
		t.Fatalf("language dialog did not open: %v %q", a.langOpen.Peek(), tt.Texts())
	}
	tt.Type("pyth")
	tt.Frame()
	if !tt.HasText("Python") {
		t.Fatalf("filtered language list missing Python: %q", tt.Texts())
	}
	if err := tt.Click("Python"); err != nil {
		t.Fatalf("choose Python: %v", err)
	}
	tt.Frame()
	if a.langOpen.Peek() {
		t.Error("language dialog stayed open after choosing Python")
	}
	if got := languageName(d.Buf.Language()); got != "Python" {
		t.Errorf("language after choosing Python = %q", got)
	}

	// The status-bar language button opens the same dialog, and Close dismisses it.
	if err := tt.Click("Syntax language"); err != nil {
		t.Fatalf("open Language dialog from status bar: %v", err)
	}
	tt.Frame()
	if !a.langOpen.Peek() {
		t.Fatal("status-bar language button did not open the language dialog")
	}
	if err := tt.Click("Close Language"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.langOpen.Peek() {
		t.Error("Close Language did not close the dialog")
	}
}

// TestGCToolAndCloseTriggersGC verifies the GC button in View→Tools and that
// closing any tab runs a garbage collection pass.
func TestGCToolAndCloseTriggersGC(t *testing.T) {
	a := newTestApp(t)
	calls := 0
	a.gc = func() { calls++ }
	a.newUntitled()
	d2 := a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("GC"); err != nil {
		t.Fatalf("click GC in View Tools: %v", err)
	}
	tt.Frame()
	if calls != 1 {
		t.Errorf("GC button ran %d collections, want 1", calls)
	}
	if !strings.Contains(a.toastText.Peek(), "Garbage collection") {
		t.Errorf("GC button toast = %q", a.toastText.Peek())
	}

	if err := tt.Click("Close " + d2.Title.Peek()); err != nil {
		t.Fatalf("close second tab: %v", err)
	}
	tt.Frame()
	if calls != 2 {
		t.Errorf("closing a tab ran %d collections total, want 2", calls)
	}
	if a.docIndex(d2) >= 0 {
		t.Error("closed tab is still open")
	}
}

// TestTabCloseButtonPromptsForDirtyDocument checks that closing a modified
// tab from the tab strip asks Save / Don't Save / Cancel: Cancel keeps the
// tab open, and Don't Save closes it without creating a closed/ backup.
func TestTabCloseButtonPromptsForDirtyDocument(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.St.Insert("draft")
	tt := ui.NewTester(a.view, 1360, 860)

	answer := 2 // Cancel
	var asked []mygo.MessageOptions
	a.pickMessage = func(o mygo.MessageOptions) (mygo.MessageResult, error) {
		asked = append(asked, o)
		return mygo.MessageResult{Button: answer}, nil
	}
	closeLabel := "Close " + d.Title.Peek()
	if err := tt.Click(closeLabel); err != nil {
		t.Fatalf("click %q: %v", closeLabel, err)
	}
	tt.Frame()
	if len(asked) != 1 {
		t.Fatalf("closing a dirty tab prompted %d times, want 1", len(asked))
	}
	if a.docIndex(d) < 0 || a.active.Peek() != d || !d.isDirty() {
		t.Fatalf("Cancel closed or changed the dirty tab: open=%v active=%v dirty=%v", a.docIndex(d) >= 0, a.active.Peek() == d, d.isDirty())
	}
	if got := strings.Join(asked[0].Buttons, "|"); got != "Save|Don't Save|Cancel" {
		t.Errorf("prompt buttons = %q", got)
	}

	answer = 1 // Don't Save
	if err := tt.Click(closeLabel); err != nil {
		t.Fatalf("click %q after Cancel: %v", closeLabel, err)
	}
	tt.Frame()
	if len(asked) != 2 {
		t.Fatalf("second close prompted %d times total, want 2", len(asked))
	}
	if a.docIndex(d) >= 0 || len(a.docs.Peek()) != 0 || a.active.Peek() != nil {
		t.Errorf("Don't Save did not close the tab: open=%v docs=%d", a.docIndex(d) >= 0, len(a.docs.Peek()))
	}
	if _, err := os.Stat(a.closedBackupDir()); !os.IsNotExist(err) {
		t.Errorf("Don't Save created a closed backup directory: %v", err)
	}
}

// TestRibbonTabClickCollapsesAndTopBarIsMinimal checks the new top bar: the
// duplicate quick-access buttons and theme shortcut are gone, the first tab
// is Edit, and clicking the active Edit/Tool tab hides or shows the ribbon
// body.
func TestRibbonTabClickCollapsesAndTopBarIsMinimal(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	if _, ok := tt.Find("Toggle Theme"); ok {
		t.Error("top bar still has the Toggle Theme button")
	}
	if _, ok := tt.Find("File menu"); ok {
		t.Error("top-left File menu button should be removed")
	}
	// The duplicate quick-access controls used to sit above the ribbon body;
	// now each of these commands appears only once, inside the ribbon.
	for _, label := range []string{"New", "Open", "Save", "Undo", "Redo"} {
		box, ok := tt.Find(label)
		if !ok {
			t.Errorf("%q not found in the Main ribbon", label)
			continue
		}
		if box.Y < 40 {
			t.Errorf("%q is still in the top bar at y=%.1f", label, box.Y)
		}
	}
	if !tt.Checked("Ribbon tab: Main") {
		t.Fatal("Main tab should start selected")
	}

	// Clicking the active Main tab collapses the ribbon; the tab stays
	// selected and clicking it again brings the ribbon back.
	if err := tt.Click("Main"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.ribbonCollapsed.Peek() {
		t.Fatal("clicking active Main tab did not collapse the ribbon")
	}
	if tt.HasText("Format") {
		t.Errorf("ribbon body still visible after collapse: %q", tt.Texts())
	}
	if tt.Checked("Ribbon tab: Main") {
		t.Error("Main tab should not look selected while the ribbon is hidden")
	}
	if err := tt.Click("Main"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.ribbonCollapsed.Peek() || !tt.HasText("Format") {
		t.Errorf("clicking Edit again did not expand ribbon: collapsed=%v", a.ribbonCollapsed.Peek())
	}

	// Switching to View while expanded shows View; clicking it again hides it;
	// clicking Edit while hidden switches to Edit and expands it.
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.ribbonCollapsed.Peek() || !tt.HasText("Appearance") {
		t.Fatal("Tool tab did not expand the Tool ribbon")
	}
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.ribbonCollapsed.Peek() || tt.HasText("Appearance") {
		t.Error("clicking active Tool tab did not collapse the ribbon")
	}
	if tt.Checked("Ribbon tab: Tool") || tt.Checked("Ribbon tab: Main") {
		t.Error("no ribbon tab should look selected while the ribbon is hidden")
	}
	if err := tt.Click("Main"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.ribbonCollapsed.Peek() || !tt.HasText("Format") || !tt.Checked("Ribbon tab: Main") {
		t.Errorf("clicking Edit while collapsed did not switch and expand: collapsed=%v", a.ribbonCollapsed.Peek())
	}
}

// TestTabBarContextMenuClosesTabs verifies the tab right-click menu: open in
// File Explorer, close the clicked tab, close tabs to its left or right, close
// others, and close all.
func TestTabBarContextMenuClosesTabs(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	a.newUntitled()
	d3 := a.newUntitled()
	d4 := a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	sameDocs := func(want ...*Document) bool {
		got := a.docs.Peek()
		if len(got) != len(want) {
			return false
		}
		for i := range want {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}
	openTabMenu := func(d *Document, choose string) {
		t.Helper()
		if err := tt.RightClick("Tab: " + d.Title.Peek()); err != nil {
			t.Fatalf("right-click tab %q: %v", d.Title.Peek(), err)
		}
		tt.Frame()
		got := tt.Menu()
		want := []string{"Open in File Explorer", "Copy Full Path", "Copy File Name", "-", "Close", "Close Others", "Close Tabs to the Left", "Close Tabs to the Right", "-", "Close All"}
		if !slices.Equal(got, want) {
			t.Fatalf("tab context menu = %q, want %q", got, want)
		}
		if err := tt.ChooseMenuItem(choose); err != nil {
			t.Fatalf("choose %q: %v", choose, err)
		}
		tt.Frame()
	}

	openTabMenu(d3, "Close Tabs to the Left")
	if !sameDocs(d3, d4) {
		t.Fatalf("after Close Tabs to the Left: %d tabs, want [Untitled 3, Untitled 4]", len(a.docs.Peek()))
	}

	openTabMenu(d3, "Close Tabs to the Right")
	if !sameDocs(d3) {
		t.Fatalf("after Close Tabs to the Right: %d tabs, want only Untitled 3", len(a.docs.Peek()))
	}

	d5 := a.newUntitled()
	_ = a.newUntitled()
	tt.Frame()
	openTabMenu(d5, "Close Others")
	if !sameDocs(d5) {
		t.Fatalf("after Close Others: %d tabs, want only the clicked tab", len(a.docs.Peek()))
	}

	d7 := a.newUntitled()
	tt.Frame()
	openTabMenu(d7, "Close")
	if !sameDocs(d5) {
		t.Fatalf("after Close: %d tabs, want only Untitled 5", len(a.docs.Peek()))
	}
}

// TestTabBarBlankDoubleClickCreatesTab verifies that double-clicking the
// empty part of the tab bar (to the right of the open tabs) creates a new
// untitled tab, while double-clicking a tab itself does not.
func TestTabBarBlankDoubleClickCreatesTab(t *testing.T) {
	a := newTestApp(t)
	d1 := a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	tabBox, ok := tt.Find("Tab: " + d1.Title.Peek())
	if !ok {
		t.Fatal("first tab not found")
	}
	newTabBox, ok := tt.Find("New Tab")
	if !ok {
		t.Fatal("New Tab button not found")
	}
	// Double-clicking the tab itself must not create a tab.
	tabPoint := ui.Point{X: tabBox.X + tabBox.W/2, Y: tabBox.Y + tabBox.H/2}
	tt.ClickCount(tabPoint, 1)
	tt.ClickCount(tabPoint, 2)
	tt.Frame()
	if got := len(a.docs.Peek()); got != 1 {
		t.Fatalf("double-clicking a tab created a tab: docs=%d, want 1", got)
	}

	// Double-clicking blank space between the last tab and New Tab creates one.
	if newTabBox.X <= tabBox.X+tabBox.W+20 {
		t.Fatalf("no blank tab-bar space between tab end %.1f and New Tab %.1f", tabBox.X+tabBox.W, newTabBox.X)
	}
	blank := ui.Point{X: (tabBox.X + tabBox.W + newTabBox.X) / 2, Y: tabBox.Y + tabBox.H/2}
	tt.ClickCount(blank, 1)
	tt.ClickCount(blank, 2)
	tt.Frame()
	docs := a.docs.Peek()
	if len(docs) != 2 {
		t.Fatalf("double-clicking blank tab bar created %d tabs, want 2 total", len(docs))
	}
	if docs[0] != d1 || docs[1].Path != "" || docs[1].Untitled != true || a.active.Peek() != docs[1] {
		t.Errorf("blank double-click should append and activate a new untitled tab: docs=%d active new=%v", len(docs), a.active.Peek() == docs[1])
	}
	if !tt.HasText("Untitled 2") {
		t.Errorf("new tab title missing after blank double-click: %q", tt.Texts())
	}
}

// TestTabContextMenuRevealInExplorer verifies the tab right-click "Open in
// File Explorer" action selects the saved tab's file in the file manager and
// is present (disabled for untitled tabs) on every tab menu.
func TestTabContextMenuRevealInExplorer(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	writeTestFile(t, path, "sample\n")
	if _, err := a.openPath(path); err != nil {
		t.Fatal(err)
	}
	var revealed []string
	a.revealPath = func(p string) error {
		revealed = append(revealed, p)
		return nil
	}
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.RightClick("Tab: sample.txt"); err != nil {
		t.Fatalf("right-click file tab: %v", err)
	}
	tt.Frame()
	menu := tt.Menu()
	if len(menu) == 0 || menu[0] != "Open in File Explorer" {
		t.Fatalf("tab context menu = %q, want Open in File Explorer first", menu)
	}
	if err := tt.ChooseMenuItem("Open in File Explorer"); err != nil {
		t.Fatalf("choose Open in File Explorer: %v", err)
	}
	tt.Frame()
	if len(revealed) != 1 || revealed[0] != path {
		t.Errorf("revealed paths = %v, want [%s]", revealed, path)
	}

	// Untitled tabs keep the menu entry (disabled) and invoking it does
	// nothing because there is no path on disk.
	u := a.newUntitled()
	tt.Frame()
	if err := tt.RightClick("Tab: " + u.Title.Peek()); err != nil {
		t.Fatalf("right-click untitled tab: %v", err)
	}
	tt.Frame()
	if menu := tt.Menu(); len(menu) == 0 || menu[0] != "Open in File Explorer" {
		t.Fatalf("untitled tab context menu = %q, want Open in File Explorer entry", menu)
	}
	_ = tt.ChooseMenuItem("Open in File Explorer")
	tt.Frame()
	if len(revealed) != 1 {
		t.Errorf("Open in File Explorer on an untitled tab revealed %v, want no new call", revealed)
	}
}

// TestTreeSplitterDragAndBlankDoubleClick verifies the draggable file-tree
// divider (persisted width) and that double-clicking empty tree space opens a
// new tab like the New Tab button.
func TestTreeSplitterDragAndBlankDoubleClick(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	sample := filepath.Join(dir, "sample.txt")
	writeTestFile(t, sample, "sample\n")
	writeTestFile(t, filepath.Join(sub, "inside.txt"), "inside\n")
	if _, err := a.openPath(sample); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()

	start := a.treeSplitWidth.Peek()
	div, ok := tt.Find("File tree width")
	if !ok {
		t.Fatal("file tree splitter divider not found")
	}
	from := ui.Point{X: div.X + div.W/2, Y: div.Y + div.H/2}
	tt.Drag(from, ui.Point{X: from.X + 70, Y: from.Y})
	tt.Frame()
	if a.treeSplitWidth.Peek() <= start+40 {
		t.Fatalf("dragging divider did not widen tree: %.0f -> %.0f", start, a.treeSplitWidth.Peek())
	}
	if a.cfg.FileTreeWidth <= float64(start)+40 {
		t.Errorf("dragged tree width not stored in settings: cfg=%.0f start=%.0f", a.cfg.FileTreeWidth, start)
	}
	if loaded := loadSettings(a.configDir); loaded.FileTreeWidth != a.cfg.FileTreeWidth {
		t.Errorf("dragged tree width not persisted: loaded=%.0f cfg=%.0f", loaded.FileTreeWidth, a.cfg.FileTreeWidth)
	}

	// Selecting a folder row should not produce white-on-white; its text
	// remains visible (chosen row uses the accent palette).
	if err := tt.Click("sub"); err != nil {
		t.Fatalf("select folder row: %v", err)
	}
	tt.Frame()
	if a.treeSel.Peek() != sub {
		t.Errorf("selected tree row = %q, want %q", a.treeSel.Peek(), sub)
	}

	before := len(a.docs.Peek())
	treeBox, ok := tt.Find("File tree")
	if !ok {
		t.Fatal("file tree list not found")
	}
	blank := ui.Point{X: treeBox.X + 24, Y: treeBox.Y + treeBox.H - 24}
	tt.ClickCount(blank, 1)
	tt.ClickCount(blank, 2)
	tt.Frame()
	if len(a.docs.Peek()) != before+1 {
		t.Errorf("double-clicking blank tree area created %d tabs, want 1 new tab", len(a.docs.Peek())-before)
	}
}

// TestTreeEnterFolderContextMenu verifies descending into a folder from its
// right-click menu, reopening the left tree if needed.
func TestTreeEnterFolderContextMenu(t *testing.T) {
	a := newTestApp(t)
	parent := t.TempDir()
	child := filepath.Join(parent, "child")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	rootFile := filepath.Join(parent, "root.txt")
	inner := filepath.Join(child, "inner.txt")
	writeTestFile(t, rootFile, "root\n")
	writeTestFile(t, inner, "inner\n")
	if _, err := a.openPath(rootFile); err != nil {
		t.Fatal(err)
	}
	// Entering a folder reopens the left file tree when it was hidden.
	a.setFileTreeOpen(false)
	a.treeEnterDir(child)
	if !a.treeOpen.Peek() {
		t.Fatal("entering a folder did not open the left file tree")
	}
	if a.rootDir.Peek() != child {
		t.Fatalf("tree root after treeEnterDir = %q, want %q", a.rootDir.Peek(), child)
	}
	if findTreeNode(a.treeRoots.Peek(), "inner.txt") == nil {
		t.Fatalf("entered folder contents missing: %+v", a.treeRoots.Peek())
	}

	// Sync back to the active file's parent folder, then use the child
	// folder's right-click menu to enter it.
	a.syncTreeRoot()
	if a.rootDir.Peek() != parent {
		t.Fatalf("tree root = %q, want parent %q", a.rootDir.Peek(), parent)
	}
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()
	if err := tt.RightClick("child"); err != nil {
		t.Fatalf("right-click folder child: %v", err)
	}
	tt.Frame()
	menu := tt.Menu()
	hasEnter := false
	for _, item := range menu {
		if item == "Enter Folder" {
			hasEnter = true
		}
	}
	if !hasEnter {
		t.Fatalf("folder context menu = %q, want Enter Folder", menu)
	}
	if err := tt.ChooseMenuItem("Enter Folder"); err != nil {
		t.Fatalf("choose Enter Folder: %v", err)
	}
	tt.Frame()
	if a.rootDir.Peek() != child {
		t.Fatalf("tree root after Enter Folder = %q, want %q", a.rootDir.Peek(), child)
	}
	if findTreeNode(a.treeRoots.Peek(), "inner.txt") == nil {
		t.Errorf("entered folder contents missing: %+v", a.treeRoots.Peek())
	}
}

// TestTreeGoUpAndPinnedRoot verifies the file tree's parent-folder button and
// that the manual parent folder stays pinned while opening files inside it.
func TestTreeGoUpAndPinnedRoot(t *testing.T) {
	a := newTestApp(t)
	parent := t.TempDir()
	child := filepath.Join(parent, "child")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(child, "inner.txt")
	rootFile := filepath.Join(parent, "root.txt")
	writeTestFile(t, inner, "inner\n")
	writeTestFile(t, rootFile, "root\n")
	outsideDir := t.TempDir()
	outside := filepath.Join(outsideDir, "outside.txt")
	writeTestFile(t, outside, "outside\n")

	if _, err := a.openPath(inner); err != nil {
		t.Fatal(err)
	}
	if a.rootDir.Peek() != child {
		t.Fatalf("tree root = %q, want child %q", a.rootDir.Peek(), child)
	}
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Parent Folder"); err != nil {
		t.Fatalf("click Parent Folder: %v", err)
	}
	tt.Frame()
	if a.rootDir.Peek() != parent {
		t.Fatalf("tree root after up = %q, want parent %q", a.rootDir.Peek(), parent)
	}
	if findTreeNode(a.treeRoots.Peek(), "root.txt") == nil || findTreeNode(a.treeRoots.Peek(), "child") == nil {
		t.Errorf("parent tree contents missing: %+v", a.treeRoots.Peek())
	}
	// Opening a file inside the pinned folder keeps the parent root.
	if _, err := a.openPath(rootFile); err != nil {
		t.Fatal(err)
	}
	if a.rootDir.Peek() != parent {
		t.Errorf("pinned tree root changed to %q after opening a file inside it", a.rootDir.Peek())
	}
	// Opening a file outside the pinned tree releases the pin and follows it.
	if _, err := a.openPath(outside); err != nil {
		t.Fatal(err)
	}
	if a.rootDir.Peek() != outsideDir {
		t.Errorf("tree root after opening outside file = %q, want %q", a.rootDir.Peek(), outsideDir)
	}
}
