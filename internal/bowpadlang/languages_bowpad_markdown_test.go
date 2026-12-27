package bowpadlang

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func mdLineBeginState(t *testing.T, lang *editor.Language) uint64 {
	t.Helper()
	_, st := tokenizeLine(t, lang, "", 0)
	return st
}

// TestMarkdownLexMarkdownParity checks the direct port of Lexilla's
// LexMarkdown.cxx with BowPad's [SCLEX_MARKDOWN] styles and default
// headerEOLFill=false: ATX/setext headers, emphasis/strong/strikeout, inline
// code and fenced code blocks, links/images, lists, blockquotes, hrules,
// front matter YAML/TOML/JSON and all style mappings.
func TestMarkdownLexMarkdownParity(t *testing.T) {
	lang := languageForFile("README.md", "")
	if lang == nil || lang.Name != "Markdown" || lang.Tokenizer == nil {
		t.Fatalf("languageForFile(README.md) = %+v, want Markdown LexMarkdown port", lang)
	}
	if _, ok := lang.Tokenizer.(mdTokenizer); !ok {
		t.Fatalf("Markdown tokenizer = %T, want mdTokenizer", lang.Tokenizer)
	}

	// ATX headers: HEADER1/2 -> Heading, HEADER3 -> Function, HEADER4-6 -> Meta.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"# One", "#", editor.TokenHeading},
		{"## Two", "##", editor.TokenHeading},
		{"### Three", "###", editor.TokenFunction},
		{"#### Four", "####", editor.TokenMeta},
		{"##### Five", "#####", editor.TokenMeta},
		{"###### Six", "######", editor.TokenMeta},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Markdown header %q tokens = %+v, want %q %v", tc.line, toks, tc.text, tc.kind)
		}
	}
	// SetStateAndZoom keeps trailing # runs in the header style and spaces/text default.
	toks, _ := tokenizeLine(t, lang, "# Title #", 0)
	if !hasTokenKind(toks, "#", editor.TokenHeading) || !hasTokenKind(toks, " Title ", editor.TokenText) || len(toks) != 3 {
		t.Errorf("Markdown zoom header tokens = %+v", toks)
	}

	// Front matter: marker line 0 is FRONT_MARK; key before ':' is FRONT_KEY,
	// ':' and value are FRONT; closing marker returns to FRONT_MARK; following
	// line is DEFAULT because lineNo>1.
	toks, state := tokenizeLine(t, lang, "---", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenAttribute || toks[0].text != "---" {
		t.Errorf("Markdown YAML front mark tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, lang, "title: Hello", state)
	if !hasTokenKind(toks, "title", editor.TokenInserted) || !hasTokenKind(toks, ": Hello", editor.TokenString) {
		t.Errorf("Markdown YAML front key/value tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, lang, "---", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenAttribute {
		t.Errorf("Markdown YAML closing front mark tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "# Body", state)
	if !hasTokenKind(toks, "#", editor.TokenHeading) {
		t.Errorf("Markdown body after front matter tokens = %+v", toks)
	}

	// TOML front matter uses '=' or space to end FRONT_KEY.
	_, st := tokenizeLine(t, lang, "+++", 0)
	toks, st = tokenizeLine(t, lang, "key = 1", st)
	if !hasTokenKind(toks, "key", editor.TokenInserted) || !hasTokenKind(toks, " = 1", editor.TokenString) {
		t.Errorf("Markdown TOML front key tokens = %+v state=%d", toks, st)
	}
	// JSON front matter: a line starting with '{' goes straight to FRONT.
	_, st = tokenizeLine(t, lang, ";;;", 0)
	toks, st = tokenizeLine(t, lang, "{", st)
	if len(toks) != 1 || toks[0].kind != editor.TokenString {
		t.Errorf("Markdown JSON front brace tokens = %+v state=%d", toks, st)
	}
	_, st = tokenizeLine(t, lang, ";;;", 0)
	toks, _ = tokenizeLine(t, lang, `"k": 1`, st)
	if !hasTokenKind(toks, `"k"`, editor.TokenInserted) || !hasTokenKind(toks, ": 1", editor.TokenString) {
		t.Errorf("Markdown JSON front key tokens = %+v", toks)
	}

	// Block constructs require LINE_BEGIN at the line start; obtain it from an
	// empty first line.
	lb := mdLineBeginState(t, lang)
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"---", "---", editor.TokenConstant},       // HRULE
		{"* * *", "* * *", editor.TokenConstant},   // HRULE with spaces
		{"_ _ _", "_ _ _", editor.TokenConstant},   // HRULE underscores
		{"- item", "-", editor.TokenPunctuation},   // ULIST_ITEM
		{"+ item", "+", editor.TokenPunctuation},   // ULIST_ITEM
		{"* item", "*", editor.TokenPunctuation},   // ULIST_ITEM
		{"1. item", "1.", editor.TokenPunctuation}, // OLIST_ITEM
		{"#. item", "#.", editor.TokenPunctuation}, // alternate OLIST_ITEM
		{"> quote", ">", editor.TokenProperty},     // BLOCKQUOTE
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, lb)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Markdown block %q tokens = %+v, want %q %v", tc.line, toks, tc.text, tc.kind)
		}
	}
	toks, _ = tokenizeLine(t, lang, "1. item", lb)
	if !hasTokenKind(toks, " item", editor.TokenText) {
		t.Errorf("Markdown ordered list rest tokens = %+v", toks)
	}
	// A line whose previous line has content uses '=' / '-' as setext headers.
	toks, st = tokenizeLine(t, lang, "Title", 0)
	if !hasTokenKind(toks, "Title", editor.TokenText) {
		t.Errorf("Markdown setext title tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "===", st)
	if len(toks) != 1 || toks[0].kind != editor.TokenHeading || toks[0].text != "===" {
		t.Errorf("Markdown setext H1 tokens = %+v", toks)
	}
	_, st = tokenizeLine(t, lang, "Title", 0)
	toks, _ = tokenizeLine(t, lang, "---", st)
	if len(toks) != 1 || toks[0].kind != editor.TokenHeading || toks[0].text != "---" {
		t.Errorf("Markdown setext H2 tokens = %+v", toks)
	}
	// Delimited code blocks: opening fence requires no previous-line content;
	// lines inside and the closing fence are CODEBK; following line resumes.
	toks, codeState := tokenizeLine(t, lang, "~~~", lb)
	if len(toks) != 1 || toks[0].kind != editor.TokenTag || toks[0].text != "~~~" {
		t.Errorf("Markdown opening fence tokens = %+v", toks)
	}
	toks, codeState = tokenizeLine(t, lang, "code `x` **y**", codeState)
	if len(toks) != 1 || toks[0].kind != editor.TokenTag {
		t.Errorf("Markdown code block body tokens = %+v", toks)
	}
	toks, codeState = tokenizeLine(t, lang, "~~~", codeState)
	if len(toks) != 1 || toks[0].kind != editor.TokenTag || toks[0].text != "~~~" {
		t.Errorf("Markdown closing fence tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "# After", codeState)
	if !hasTokenKind(toks, "#", editor.TokenHeading) {
		t.Errorf("Markdown line after code block tokens = %+v", toks)
	}
	_, st = tokenizeLine(t, lang, "para", 0)
	toks, _ = tokenizeLine(t, lang, "~~~", st)
	if len(toks) != 1 || toks[0].kind != editor.TokenText {
		t.Errorf("Markdown fence after content tokens = %+v, want DEFAULT", toks)
	}

	// Inline emphasis, strong, strikeout and code spans.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"**bold**", "**bold**", editor.TokenStrong},
		{"__bold__", "__bold__", editor.TokenStrong},
		{"*em*", "*em*", editor.TokenEmphasis},
		{"_em_", "_em_", editor.TokenVariable},
		{"~~strike~~", "~~strike~~", editor.TokenInvalid},
		{"`code`", "`code`", editor.TokenCode},
		{"``code``", "``code``", editor.TokenCode},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if len(toks) != 1 || toks[0].kind != tc.kind || toks[0].text != tc.text {
			t.Errorf("Markdown inline %q tokens = %+v, want single %q %v", tc.line, toks, tc.text, tc.kind)
		}
	}
	// Without a closing token the delimiters stay plain; escaped delimiters at
	// non-term-start are plain too.
	for _, line := range []string{"**open", "`open", "_open"} {
		toks, _ := tokenizeLine(t, lang, line, 0)
		if len(toks) != 1 || toks[0].kind != editor.TokenText {
			t.Errorf("Markdown unclosed %q tokens = %+v, want DEFAULT", line, toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, `\*plain\*`, 0)
	for _, tok := range toks {
		if tok.kind == editor.TokenEmphasis {
			t.Errorf("Markdown escaped emphasis tokens = %+v", toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, `\[text](url)`, 0)
	for _, tok := range toks {
		if tok.kind == editor.TokenLink {
			t.Errorf("Markdown escaped link tokens = %+v", toks)
		}
	}

	// Links, images, reference definitions and link state across lines.
	for _, tc := range []struct {
		line string
		text string
	}{
		{"[text](url)", "[text](url)"},
		{"![alt](src)", "![alt](src)"},
		{"[text]", "[text]"},
		{"[name]: url", "[name]:"},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, editor.TokenLink) {
			t.Errorf("Markdown link %q tokens = %+v, want %q LINK", tc.line, toks, tc.text)
		}
	}
	toks, linkState := tokenizeLine(t, lang, "[text](", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenLink || toks[0].text != "[text](" {
		t.Errorf("Markdown open link tokens = %+v state=%d", toks, linkState)
	}
	toks, _ = tokenizeLine(t, lang, "url)", linkState)
	if len(toks) != 1 || toks[0].kind != editor.TokenLink || toks[0].text != "url)" {
		t.Errorf("Markdown continued link tokens = %+v", toks)
	}

	// Style id mapping for all 25 SCLEX_MARKDOWN styles.
	kindCases := map[int]editor.TokenKind{
		mdDefault:    editor.TokenText,
		mdLineBegin:  editor.TokenText,
		mdStrong1:    editor.TokenStrong,
		mdStrong2:    editor.TokenStrong,
		mdEm1:        editor.TokenEmphasis,
		mdEm2:        editor.TokenVariable,
		mdHeader1:    editor.TokenHeading,
		mdHeader2:    editor.TokenHeading,
		mdHeader3:    editor.TokenFunction,
		mdHeader4:    editor.TokenMeta,
		mdHeader5:    editor.TokenMeta,
		mdHeader6:    editor.TokenMeta,
		mdPrechar:    editor.TokenMeta,
		mdUlistItem:  editor.TokenPunctuation,
		mdOlistItem:  editor.TokenPunctuation,
		mdBlockquote: editor.TokenProperty,
		mdStrikeout:  editor.TokenInvalid,
		mdHrule:      editor.TokenConstant,
		mdLink:       editor.TokenLink,
		mdCode:       editor.TokenCode,
		mdCode2:      editor.TokenCode,
		mdCodeBK:     editor.TokenTag,
		mdFrontMark:  editor.TokenAttribute,
		mdFront:      editor.TokenString,
		mdFrontKey:   editor.TokenInserted,
	}
	for style, want := range kindCases {
		if got := mdKindForStyle(style); got != want {
			t.Errorf("mdKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("Markdown")
	for _, c := range []struct {
		kind      editor.TokenKind
		col       uint32
		bg        uint32
		hasBG     bool
		bold      bool
		italic    bool
		underline bool
	}{
		{editor.TokenText, 0x000000, 0, false, false, false, false},
		{editor.TokenStrong, 0x445675, 0, false, true, false, false},
		{editor.TokenEmphasis, 0x653a39, 0, false, false, true, false},
		{editor.TokenVariable, 0x386742, 0, false, false, true, false},
		{editor.TokenHeading, 0xe20700, 0, false, true, false, false},
		{editor.TokenFunction, 0xa81d05, 0, false, true, false, false},
		{editor.TokenMeta, 0x871704, 0, false, true, false, false},
		{editor.TokenPunctuation, 0xe300ee, 0, false, false, false, false},
		{editor.TokenProperty, 0x015f52, 0, false, false, false, false},
		{editor.TokenInvalid, 0x644a9b, 0, false, false, false, true},
		{editor.TokenConstant, 0xff901e, 0, false, false, false, false},
		{editor.TokenLink, 0x0000ff, 0, false, true, false, false},
		{editor.TokenCode, 0x009f00, 0, false, false, false, false},
		{editor.TokenTag, 0x005f00, 0, false, false, false, false},
		{editor.TokenAttribute, 0x000000, 0xfff7e0, true, false, false, false},
		{editor.TokenString, 0x000000, 0xfff3d0, true, false, false, false},
		{editor.TokenInserted, 0x000000, 0xfff3d0, true, true, false, false},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Background != c.bg || st.HasBackground != c.hasBG ||
			st.Bold != c.bold || st.Italic != c.italic || st.Underline != c.underline {
			t.Errorf("Markdown style %v = %+v (present %v), want color %06x bg %06x/%v bold %v italic %v underline %v",
				c.kind, st, ok, c.col, c.bg, c.hasBG, c.bold, c.italic, c.underline)
		}
	}
}
