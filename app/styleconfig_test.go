package app

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestStyleColorsParsingAndValidation(t *testing.T) {
	if c, ok := parseHexColor("#FF0000"); !ok || c != s.Hex("#ff0000") {
		t.Errorf("parseHexColor(#FF0000) = %v, %v", c, ok)
	}
	if c, ok := parseHexColor("abc"); !ok || c != s.Hex("#aabbcc") {
		t.Errorf("parseHexColor(abc) = %v, %v; want #aabbcc", c, ok)
	}
	for _, bad := range []string{"", "nope", "#12345", "#gggggg", "1234567"} {
		if _, ok := parseHexColor(bad); ok {
			t.Errorf("parseHexColor(%q) accepted an invalid color", bad)
		}
	}
	bad := defaultStyleColors()
	bad.Keyword = "notacolor"
	if err := validateStyleColors(bad); err == nil || !strings.Contains(err.Error(), "Keyword") {
		t.Errorf("validateStyleColors error = %v, want one naming Keyword", err)
	}
	if err := validateStyleColors(defaultStyleColors()); err != nil {
		t.Errorf("default colors rejected: %v", err)
	}
	fixed := normalizeStyleColors(StyleColors{Keyword: "#fff", Comment: "bogus"})
	if fixed.Keyword != "#fff" {
		t.Errorf("valid color was replaced: %q", fixed.Keyword)
	}
	if fixed.Comment != defaultStyleColors().Comment || fixed.String != defaultStyleColors().String {
		t.Errorf("missing/invalid colors were not filled with defaults: %+v", fixed)
	}
	colors := defaultStyleColors()
	colors.Keyword = "#123456"
	th := customEditorTheme(colors)
	if th.Tokens[editor.TokenKeyword].Color != s.Hex("#123456") {
		t.Errorf("customEditorTheme keyword = %v, want #123456", th.Tokens[editor.TokenKeyword].Color)
	}
	if th.Background != (s.Color{}) {
		t.Errorf("customEditorTheme should leave chrome colors zero so they inherit, got %v", th.Background)
	}
}

// TestTokenStyleAttributesNormalizationValidation checks the per-token
// bold/italic/underline/font/size-scale settings: defaults (BowPad-style bold
// keywords/operators), normalization of whitespace and range, validation
// errors, and application to the editor theme.
func TestTokenStyleAttributesNormalizationValidation(t *testing.T) {
	def := defaultStyleColors()
	kw, op, cm := def.Attributes["keyword"], def.Attributes["operator"], def.Attributes["comment"]
	if !kw.Bold || !op.Bold || cm.Bold || kw.Italic || kw.Underline {
		t.Errorf("default attributes: keyword=%+v operator=%+v comment=%+v, want bold keywords/operators only", kw, op, cm)
	}
	for _, d := range styleTokenDefs {
		if got := def.Attributes[d.Key].SizeScale; got != 1 {
			t.Errorf("default %s size scale = %v, want 1", d.Key, got)
		}
	}
	if err := validateStyleColors(def); err != nil {
		t.Errorf("default style attributes rejected: %v", err)
	}

	c := StyleColors{
		Keyword: "#fff",
		Attributes: map[string]TokenStyleSettings{
			"keyword": {Bold: true, Italic: true, Underline: true, Font: "  Cascadia Mono  ", SizeScale: 0.8},
			"comment": {Font: "bad\nfont", SizeScale: 9},
			"unknown": {Bold: true},
		},
	}
	n := normalizeStyleColors(c)
	nkw := n.Attributes["keyword"]
	if nkw.Font != "Cascadia Mono" || nkw.SizeScale != 0.8 || !nkw.Bold || !nkw.Italic || !nkw.Underline {
		t.Errorf("normalized keyword attributes = %+v, want trimmed font, 0.8 scale, flags preserved", nkw)
	}
	ncm := n.Attributes["comment"]
	if ncm.Font != "" || ncm.SizeScale != 1 || ncm.Bold {
		t.Errorf("invalid comment attributes normalized to %+v, want empty font, scale 1, normal", ncm)
	}
	if _, ok := n.Attributes["unknown"]; ok {
		t.Errorf("unknown token key survived normalization")
	}
	if got := n.Attributes["operator"]; !got.Bold || got.SizeScale != 1 {
		t.Errorf("missing operator attributes = %+v, want default bold/scale 1", got)
	}

	badFont := defaultStyleColors()
	a := badFont.Attributes["keyword"]
	a.Font = strings.Repeat("x", 65)
	badFont.Attributes["keyword"] = a
	if err := validateStyleColors(badFont); err == nil || !strings.Contains(err.Error(), "Keyword") || !strings.Contains(err.Error(), "font") {
		t.Errorf("invalid font validation error = %v, want keyword font error", err)
	}
	badFont.Attributes["keyword"] = TokenStyleSettings{Bold: true, Font: "bad\x01font", SizeScale: 1}
	if err := validateStyleColors(badFont); err == nil {
		t.Errorf("control character font accepted")
	}

	badSize := defaultStyleColors()
	a = badSize.Attributes["keyword"]
	a.SizeScale = 0.1
	badSize.Attributes["keyword"] = a
	if err := validateStyleColors(badSize); err == nil || !strings.Contains(err.Error(), "Keyword") || !strings.Contains(err.Error(), "size scale") {
		t.Errorf("invalid size validation error = %v, want keyword size scale error", err)
	}
	a.SizeScale = math.NaN()
	badSize.Attributes["keyword"] = a
	if err := validateStyleColors(badSize); err == nil {
		t.Errorf("NaN size scale accepted")
	}
	a.SizeScale = 0 // zero means default scale 1
	badSize.Attributes["keyword"] = a
	if err := validateStyleColors(badSize); err != nil {
		t.Errorf("zero size scale should be accepted as default: %v", err)
	}
	if got := normalizeStyleColors(badSize).Attributes["keyword"].SizeScale; got != 1 {
		t.Errorf("zero size scale normalized to %v, want 1", got)
	}

	colors := defaultStyleColors()
	colors.Keyword = "#123456"
	ka := colors.Attributes["keyword"]
	ka.Bold = false
	ka.Italic = true
	ka.Underline = true
	ka.Font = "Cascadia Mono"
	ka.SizeScale = 1.5
	colors.Attributes["keyword"] = ka
	th := customEditorTheme(colors)
	ts := th.Tokens[editor.TokenKeyword]
	if ts.Color != s.Hex("#123456") || ts.Bold || !ts.Italic || !ts.Underline || ts.Font != "Cascadia Mono" || ts.SizeScale != 1.5 {
		t.Errorf("customEditorTheme keyword = %+v, want #123456 italic underlined Cascadia Mono 1.5x not bold", ts)
	}
	if op := th.Tokens[editor.TokenOperator]; !op.Bold || op.Italic || op.SizeScale != 1 {
		t.Errorf("customEditorTheme operator = %+v, want default bold normal scale", op)
	}
	if !th.Tokens[editor.TokenHeading].Bold || !th.Tokens[editor.TokenStrong].Bold || !th.Tokens[editor.TokenEmphasis].Italic {
		t.Errorf("custom theme lost non-configurable heading/strong/emphasis emphasis")
	}
}

// TestCustomTokenBackgrounds checks the Style Configurator's optional token
// background color: normalization/validation, application to print styles and
// editor TextBackground ranges for both LF and CRLF documents, and that
// custom backgrounds override language overrides for configurable tokens while
// non-configurable Diff backgrounds remain.
func TestCustomTokenBackgrounds(t *testing.T) {
	colors := defaultStyleColors()
	ka := colors.Attributes["keyword"]
	ka.Background = "  #abc  "
	colors.Attributes["keyword"] = ka
	if got := normalizeStyleColors(colors).Attributes["keyword"].Background; got != "#abc" {
		t.Errorf("normalized keyword background = %q, want #abc", got)
	}
	colors.Attributes["keyword"] = TokenStyleSettings{SizeScale: 1, Background: "not-a-color"}
	if got := normalizeStyleColors(colors).Attributes["keyword"].Background; got != "" {
		t.Errorf("invalid keyword background normalized to %q, want empty", got)
	}

	bad := defaultStyleColors()
	ka = bad.Attributes["keyword"]
	ka.Background = "bogus"
	bad.Attributes["keyword"] = ka
	if err := validateStyleColors(bad); err == nil || !strings.Contains(err.Error(), "Keyword") || !strings.Contains(err.Error(), "background") {
		t.Errorf("invalid background validation error = %v, want Keyword background error", err)
	}
	for _, valid := range []string{"", "#fff", "#123456", "  #ABCDEF  "} {
		ok := defaultStyleColors()
		ka = ok.Attributes["comment"]
		ka.Background = valid
		ok.Attributes["comment"] = ka
		if err := validateStyleColors(ok); err != nil {
			t.Errorf("valid background %q rejected: %v", valid, err)
		}
	}

	cfg := defaultSettings()
	cfg.CustomStyle = true
	cfg.StyleColors = defaultStyleColors()
	ka = cfg.StyleColors.Attributes["keyword"]
	ka.Background = "#112233"
	cfg.StyleColors.Attributes["keyword"] = ka
	if st := printStylesForSettings(cfg).StyleFor(editor.TokenKeyword); st.Background != 0x112233 {
		t.Errorf("custom keyword print background = %#x, want 0x112233", st.Background)
	}
	if st := printStylesForSettings(cfg).StyleFor(editor.TokenComment); st.Background != 0 {
		t.Errorf("untouched comment print background = %#x, want 0 (default paper)", st.Background)
	}

	goLang := editor.LanguageFor("x.go")
	if goLang == nil {
		t.Fatal("Go language unavailable")
	}
	ranges := tokenBackgroundRanges("package main\n", goLang, cfg)
	foundPackage := false
	for _, r := range ranges {
		if r.Color != rgbStyleColor(0x112233) {
			t.Errorf("custom Go token background color = %v, want #112233", r.Color)
		}
		if r.Start == 0 && r.End >= 7 {
			foundPackage = true
		}
	}
	if !foundPackage || len(ranges) == 0 {
		t.Errorf("custom Go token backgrounds = %+v, want package keyword range with #112233", ranges)
	}

	// A custom black background ("#000000") is still a real fill: HasBackground
	// distinguishes it from the zero-value "no background".
	ka.Background = "#000000"
	cfg.StyleColors.Attributes["keyword"] = ka
	if st := printStylesForSettings(cfg).StyleFor(editor.TokenKeyword); st.Background != 0 || !st.HasBackground {
		t.Errorf("custom black print background = %+v, want black with HasBackground", st)
	}
	blackRanges := tokenBackgroundRanges("package main\n", goLang, cfg)
	hasBlack := false
	for _, r := range blackRanges {
		if r.Color == rgbStyleColor(0x000000) && r.Start == 0 && r.End >= 7 {
			hasBlack = true
		}
	}
	if !hasBlack {
		t.Errorf("custom black editor backgrounds = %+v, want package range with black background", blackRanges)
	}

	// Clearing the custom background removes the editor range for a document
	// with no language-specific backgrounds.
	ka.Background = ""
	cfg.StyleColors.Attributes["keyword"] = ka
	if got := tokenBackgroundRanges("package main\n", goLang, cfg); got != nil {
		t.Errorf("cleared custom background ranges = %+v, want nil", got)
	}

	// A CRLF Diff document maps token backgrounds to the exact buffer bytes
	// (line endings are preserved, not normalized away).
	diffLang := editor.LanguageFor("x.diff")
	if diffLang == nil || diffLang.Name != "Diff" {
		t.Fatalf("Diff language lookup = %v", diffLang)
	}
	crlf := "+added\r\n-removed\r\n+++ b/file\r\n"
	got := tokenBackgroundRanges(crlf, diffLang, defaultSettings())
	want := []struct {
		start, end int
		color      uint32
	}{
		{0, 6, 0x80ff80},
		{8, 16, 0xff8080},
		{18, 28, 0xffff80},
	}
	if len(got) != len(want) {
		t.Fatalf("CRLF diff token backgrounds = %+v, want %d ranges", got, len(want))
	}
	for i, w := range want {
		r := got[i]
		if r.Start != w.start || r.End != w.end || r.Color != rgbStyleColor(w.color) {
			t.Errorf("CRLF range %d = {%d..%d %v}, want {%d..%d %v}", i, r.Start, r.End, r.Color, w.start, w.end, rgbStyleColor(w.color))
		}
		if text := strings.TrimRight(crlf[r.Start:r.End], "\r\n"); strings.ContainsAny(text, "\r\n") {
			t.Errorf("CRLF range %d spans a line ending: %q", i, crlf[r.Start:r.End])
		}
	}

	// Custom backgrounds override language overrides only for configurable
	// kinds: the custom keyword background applies to Diff's configurable
	// TokenKeyword (POSITION) in the print table, while ADDED/DELETED keep
	// their non-configurable BowPad backgrounds in both print and editor.
	ka.Background = "#334455"
	cfg.StyleColors.Attributes["keyword"] = ka
	merged := applyPrintLanguageStyles(printStylesForSettings(cfg), diffLang, true)
	if st := merged.StyleFor(editor.TokenKeyword); st.Background != 0x334455 {
		t.Errorf("Diff custom keyword background = %#x, want 0x334455", st.Background)
	}
	if st := merged.StyleFor(editor.TokenInserted); st.Background != 0x80ff80 {
		t.Errorf("Diff non-configurable ADDED background = %#x, want 0x80ff80", st.Background)
	}
	added := tokenBackgroundRanges("+added\r\n", diffLang, cfg)
	if len(added) != 1 || added[0].Start != 0 || added[0].End != 6 || added[0].Color != rgbStyleColor(0x80ff80) {
		t.Errorf("Diff ADDED editor ranges with custom keyword background = %+v, want only 0..6 #80ff80", added)
	}
}

// TestBowPadEditorTheme checks the default editor theme uses BowPad's
// Properties.ini palette and weights with darktheme.ini substitutions, and
// leaves chrome colors to the current UI theme.
func TestBowPadEditorTheme(t *testing.T) {
	th := bowPadEditorTheme()
	if th.Background != (s.Color{}) {
		t.Errorf("BowPad editor theme should leave chrome colors zero, got background %v", th.Background)
	}
	if got, want := th.Tokens[editor.TokenKeyword].Color, s.LightDark(s.Hex("#0000ff"), s.Hex("#7070ff")); got != want {
		t.Errorf("keyword adaptive color = %v, want %v (#0000ff / #7070ff)", got, want)
	}
	if got, want := th.Tokens[editor.TokenText].Color, s.LightDark(s.Hex("#000000"), s.Hex("#bbbbbb")); got != want {
		t.Errorf("text adaptive color = %v, want %v (#000000 / #bbbbbb)", got, want)
	}
	if got := th.Tokens[editor.TokenComment].Color; got != s.Hex("#008000") {
		t.Errorf("comment color = %v, want unchanged #008000 in both themes", got)
	}
	if got := th.Tokens[editor.TokenType].Color; got != s.Hex("#8000ff") {
		t.Errorf("type color = %v, want #8000ff", got)
	}
	kw := th.Tokens[editor.TokenKeyword]
	op := th.Tokens[editor.TokenOperator]
	heading := th.Tokens[editor.TokenHeading]
	strong := th.Tokens[editor.TokenStrong]
	em := th.Tokens[editor.TokenEmphasis]
	if !kw.Bold || !op.Bold || kw.Italic || op.Italic {
		t.Errorf("keyword/operator weights = %+v / %+v, want bold only", kw, op)
	}
	if !heading.Bold || !strong.Bold || !em.Italic {
		t.Errorf("heading/strong/emphasis weights = %+v / %+v / %+v, want bold/bold/italic", heading, strong, em)
	}
	// Print table and editor theme share the same default token colors.
	printStyles := bowPadDefaultPrintStyles()
	for _, kind := range printTokenKinds {
		ps := printStyles.StyleFor(kind)
		if want, got := bowPadAdaptiveColor(ps.Color), th.Tokens[kind].Color; got != want {
			t.Errorf("editor/print color mismatch for token kind %d: editor %v, print adaptive %v", kind, got, want)
		}
	}
}

// TestEditorLanguageThemeOverrides checks editor themes apply BowPad's
// per-language literal lexer overrides just like print/preview: Diff colors,
// Markdown heading/strong/emphasis/link/code, and custom styles keeping
// configurable kinds while non-configurable language styles still apply.
func TestEditorLanguageThemeOverrides(t *testing.T) {
	cfg := defaultSettings()
	diff := bowPadEditorThemeFor(cfg, &editor.Language{Name: "Diff"})
	if got, want := diff.Tokens[editor.TokenInserted].Color, bowPadAdaptiveColor(0x000000); got != want {
		t.Errorf("Diff inserted color = %v, want %v (black)", got, want)
	}
	if got, want := diff.Tokens[editor.TokenMeta].Color, bowPadAdaptiveColor(0x000080); got != want {
		t.Errorf("Diff header color = %v, want %v (#000080)", got, want)
	}
	if kw := diff.Tokens[editor.TokenKeyword]; kw.Color != bowPadAdaptiveColor(0xff0000) || kw.Bold {
		t.Errorf("Diff keyword = %+v, want #ff0000 not bold", kw)
	}

	md := bowPadEditorThemeFor(cfg, &editor.Language{Name: "Markdown"})
	if ts := md.Tokens[editor.TokenHeading]; ts.Color != bowPadAdaptiveColor(0xe20700) || !ts.Bold {
		t.Errorf("Markdown heading = %+v, want #e20700 bold", ts)
	}
	if ts := md.Tokens[editor.TokenStrong]; ts.Color != bowPadAdaptiveColor(0x445675) || !ts.Bold {
		t.Errorf("Markdown strong = %+v, want #445675 bold", ts)
	}
	if ts := md.Tokens[editor.TokenEmphasis]; ts.Color != bowPadAdaptiveColor(0x653a39) || !ts.Italic {
		t.Errorf("Markdown emphasis = %+v, want #653a39 italic", ts)
	}
	if ts := md.Tokens[editor.TokenLink]; ts.Color != bowPadAdaptiveColor(0x0000ff) || !ts.Bold {
		t.Errorf("Markdown link = %+v, want #0000ff bold", ts)
	}
	if ts := md.Tokens[editor.TokenCode]; ts.Color != bowPadAdaptiveColor(0x009f00) {
		t.Errorf("Markdown code = %+v, want #009f00", ts)
	}

	// Custom styles: configurable Keyword keeps the user's color, while
	// non-configurable Markdown heading overrides still apply.
	cfg.CustomStyle = true
	cfg.StyleColors.Keyword = "#123456"
	customMD := bowPadEditorThemeFor(cfg, &editor.Language{Name: "Markdown"})
	if ts := customMD.Tokens[editor.TokenKeyword]; ts.Color != s.Hex("#123456") {
		t.Errorf("custom Markdown keyword color = %v, want #123456", ts.Color)
	}
	if ts := customMD.Tokens[editor.TokenHeading]; ts.Color != bowPadAdaptiveColor(0xe20700) || !ts.Bold {
		t.Errorf("custom Markdown heading = %+v, want language override #e20700 bold", ts)
	}

	// Verilog direction keywords receive the literal BowPad colors/weight in
	// the editor theme as well (non-configurable kinds survive custom styles).
	vl := languageForFile("top.sv", "")
	if vl == nil || vl.Name != "Verilog" {
		t.Fatalf("Verilog language lookup = %v", vl)
	}
	vlTheme := bowPadEditorThemeFor(cfg, vl)
	if ts := vlTheme.Tokens[editor.TokenLink]; ts.Color != bowPadAdaptiveColor(0x005000) || !ts.Bold {
		t.Errorf("Verilog input editor style = %+v, want #005000 bold", ts)
	}
	if ts := vlTheme.Tokens[editor.TokenCode]; ts.Color != bowPadAdaptiveColor(0x000050) || !ts.Bold {
		t.Errorf("Verilog output editor style = %+v, want #000050 bold", ts)
	}
	if ts := vlTheme.Tokens[editor.TokenInserted]; ts.Color != bowPadAdaptiveColor(0x005050) || !ts.Bold {
		t.Errorf("Verilog inout editor style = %+v, want #005050 bold", ts)
	}
}

func TestStyleConfiguratorAppliesAndPersists(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("package main\n\n// a comment\nfunc main() {}\n")
	a.setLanguageActive("Go")
	if d.St.Theme == nil || d.St.Theme.Tokens[editor.TokenKeyword].Color != bowPadAdaptiveColor(0x0000ff) || !d.St.Theme.Tokens[editor.TokenKeyword].Bold {
		t.Fatalf("default editor theme should use BowPad's bold blue keyword style: %+v", d.St.Theme)
	}
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("View"); err != nil {
		t.Fatalf("click View tab: %v", err)
	}
	if err := tt.Click("Style Colors"); err != nil {
		t.Fatalf("open Style Configurator: %v", err)
	}
	if !tt.HasText("Style Configurator") || !tt.HasText("Use custom syntax colors") || !tt.HasText("Apply") {
		t.Fatalf("Style Configurator dialog did not open: %q", tt.Texts())
	}
	if err := tt.Click("Use custom syntax colors"); err != nil {
		t.Fatalf("enable custom colors: %v", err)
	}
	if !tt.HasText("B / I / U") || !tt.HasText("Background") || !tt.HasText("Font family") || !tt.HasText("Size") {
		t.Fatalf("Style Configurator missing token attribute columns: %q", tt.Texts())
	}
	// Toggle per-token attributes: keyword italic + underline, comment bold,
	// keyword font family override and a size scale step.
	for _, label := range []string{"Keyword italic", "Keyword underline", "Comment bold"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("toggle %s: %v", label, err)
		}
	}
	if err := tt.Click("Keyword font"); err != nil {
		t.Fatalf("focus Keyword font: %v", err)
	}
	tt.Command("selectAll")
	tt.Type("Cascadia Mono")
	if err := tt.Focus("Keyword size scale"); err != nil {
		t.Fatalf("focus Keyword size scale: %v", err)
	}
	tt.Key(0, ui.KeyUp)
	if err := tt.Click("Keyword color"); err != nil {
		t.Fatalf("focus Keyword color: %v", err)
	}
	tt.Command("selectAll")
	tt.Type("#0000ff")
	if err := tt.Click("Keyword background"); err != nil {
		t.Fatalf("focus Keyword background: %v", err)
	}
	tt.Command("selectAll")
	tt.Type("#ffffcc")
	if err := tt.Click("Apply"); err != nil {
		t.Fatalf("Apply style colors: %v", err)
	}
	if a.styleOpen.Peek() {
		t.Errorf("Style Configurator stayed open after Apply")
	}
	if !a.cfg.CustomStyle || a.cfg.StyleColors.Keyword != "#0000ff" {
		t.Fatalf("custom style not applied: enabled=%v colors=%+v", a.cfg.CustomStyle, a.cfg.StyleColors)
	}
	if got := a.cfg.StyleColors.Comment; got != defaultStyleColors().Comment {
		t.Errorf("untouched colors changed: Comment=%q", got)
	}
	kwAttr := a.cfg.StyleColors.Attributes["keyword"]
	if !kwAttr.Bold || !kwAttr.Italic || !kwAttr.Underline || kwAttr.Font != "Cascadia Mono" || math.Abs(kwAttr.SizeScale-1.1) > 1e-9 || kwAttr.Background != "#ffffcc" {
		t.Errorf("keyword attributes = %+v, want bold+italic+underline Cascadia Mono scale 1.1 background #ffffcc", kwAttr)
	}
	if cm := a.cfg.StyleColors.Attributes["comment"]; !cm.Bold || cm.Italic || cm.Underline || cm.Font != "" || cm.SizeScale != 1 || cm.Background != "" {
		t.Errorf("comment attributes = %+v, want bold only at default font/scale/background", cm)
	}
	if op := a.cfg.StyleColors.Attributes["operator"]; !op.Bold || op.SizeScale != 1 {
		t.Errorf("operator attributes = %+v, want untouched default bold/scale 1", op)
	}
	if d.St.Theme == nil {
		t.Fatalf("editor theme was not applied to the open document")
	}
	ts := d.St.Theme.Tokens[editor.TokenKeyword]
	if ts.Color != s.Hex("#0000ff") || !ts.Bold || !ts.Italic || !ts.Underline || ts.Font != "Cascadia Mono" || math.Abs(float64(ts.SizeScale)-1.1) > 1e-6 {
		t.Errorf("editor keyword style = %+v, want custom color + bold/italic/underline Cascadia Mono 1.1x", ts)
	}
	if cm := d.St.Theme.Tokens[editor.TokenComment]; !cm.Bold {
		t.Errorf("editor comment style lost bold attribute: %+v", cm)
	}
	hasKeywordBackground := false
	for _, bg := range d.St.TextBackgrounds {
		if bg.Start == 0 && bg.End >= 7 && bg.Color == rgbStyleColor(0xffffcc) {
			hasKeywordBackground = true
		}
	}
	if !hasKeywordBackground {
		t.Errorf("editor token backgrounds = %+v, want package keyword background #ffffcc at 0..7", d.St.TextBackgrounds)
	}
	loaded := loadSettings(a.configDir)
	if !loaded.CustomStyle || loaded.StyleColors.Keyword != "#0000ff" {
		t.Errorf("saved settings lost custom style: %+v", loaded)
	}
	lkw := loaded.StyleColors.Attributes["keyword"]
	if !lkw.Bold || !lkw.Italic || !lkw.Underline || lkw.Font != "Cascadia Mono" || math.Abs(lkw.SizeScale-1.1) > 1e-9 || lkw.Background != "#ffffcc" {
		t.Errorf("saved settings lost keyword attributes: %+v", lkw)
	}
	if !loaded.StyleColors.Attributes["comment"].Bold {
		t.Errorf("saved settings lost comment bold attribute: %+v", loaded.StyleColors.Attributes["comment"])
	}

	// A fresh document picks up the persisted custom colors and attributes too.
	d2 := a.newUntitled()
	if d2.St.Theme == nil || d2.St.Theme.Tokens[editor.TokenKeyword].Color != s.Hex("#0000ff") {
		t.Errorf("new document did not inherit custom style: %+v", d2.St.Theme)
	}
	if ts2 := d2.St.Theme.Tokens[editor.TokenKeyword]; ts2.Font != "Cascadia Mono" || !ts2.Italic || math.Abs(float64(ts2.SizeScale)-1.1) > 1e-6 {
		t.Errorf("new document did not inherit token attributes: %+v", ts2)
	}
	d2.Buf.Reset("package other\n")
	d2.Buf.SetLanguage(editor.LanguageFor("x.go"))
	a.refreshGutter(d2)
	hasNewKeywordBackground := false
	for _, bg := range d2.St.TextBackgrounds {
		if bg.Start == 0 && bg.End >= 7 && bg.Color == rgbStyleColor(0xffffcc) {
			hasNewKeywordBackground = true
		}
	}
	if !hasNewKeywordBackground {
		t.Errorf("new document token backgrounds = %+v, want inherited keyword background #ffffcc", d2.St.TextBackgrounds)
	}

	// Invalid colors are rejected without changing the active settings.
	bad := a.cfg.StyleColors
	bad.String = "not-a-color"
	if err := a.setCustomStyle(true, bad); err == nil {
		t.Errorf("invalid color accepted")
	}
	if a.cfg.StyleColors.String == "not-a-color" {
		t.Errorf("invalid color was stored")
	}

	// Invalid per-token attributes are rejected without changing or storing
	// them; modify a copy of the attributes map so the active config is not
	// touched by the test itself.
	badAttr := a.cfg.StyleColors
	badAttr.Attributes = make(map[string]TokenStyleSettings, len(a.cfg.StyleColors.Attributes))
	for k, v := range a.cfg.StyleColors.Attributes {
		badAttr.Attributes[k] = v
	}
	st := badAttr.Attributes["string"]
	st.SizeScale = 9
	badAttr.Attributes["string"] = st
	if err := a.setCustomStyle(true, badAttr); err == nil {
		t.Errorf("invalid size scale accepted")
	}
	if got := a.cfg.StyleColors.Attributes["string"].SizeScale; got != 1 {
		t.Errorf("invalid size scale was stored: %v", got)
	}
	st = badAttr.Attributes["string"]
	st.SizeScale = 1
	st.Font = strings.Repeat("x", 65)
	badAttr.Attributes["string"] = st
	if err := a.setCustomStyle(true, badAttr); err == nil {
		t.Errorf("invalid font family accepted")
	}
	if got := a.cfg.StyleColors.Attributes["string"].Font; got != "" {
		t.Errorf("invalid font family was stored: %q", got)
	}

	// Turning custom colors off returns editors to the default BowPad theme
	// (no longer a nil theme inheriting MyGo's GitHub token palette).
	if err := a.setCustomStyle(false, a.cfg.StyleColors); err != nil {
		t.Fatalf("disable custom style: %v", err)
	}
	for _, doc := range []*Document{d, d2} {
		if doc.St.Theme == nil || doc.St.Theme.Tokens[editor.TokenKeyword].Color != bowPadAdaptiveColor(0x0000ff) || !doc.St.Theme.Tokens[editor.TokenKeyword].Bold {
			t.Errorf("editor did not return to the BowPad default theme after disabling custom style: %+v", doc.St.Theme)
		}
	}
	if loaded := loadSettings(a.configDir); loaded.CustomStyle {
		t.Errorf("disabled custom style not persisted")
	}
}
