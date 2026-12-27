package bowpadlang

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// TestLoutLexLoutParity checks the direct port of Lexilla's LexLout.cxx with
// BowPad's [SCLEX_LOUT]/[lang_Lout] Keywords1-3: '#' comments, double-quoted
// strings with \" / \\ escapes and STRINGEOL, decimal/dot numbers, @/letter/_
// identifiers (Keywords1 for leading @, Keywords3 for the first visible word
// in a line), operator runs matched against Keywords2, and all 11 style ids.
func TestLoutLexLoutParity(t *testing.T) {
	lang := languageForFile("doc.lt", "")
	if lang == nil || lang.Name != "Lout" || lang.LineComment != "#" || lang.Tokenizer == nil {
		t.Fatalf("languageForFile(doc.lt) = %+v, want Lout", lang)
	}
	if _, ok := lang.Tokenizer.(loutTokenizer); !ok {
		t.Fatalf("Lout tokenizer = %T, want loutTokenizer", lang.Tokenizer)
	}

	// Comments do not leak to the next line.
	toks, st := tokenizeLine(t, lang, "# comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || st != 0 {
		t.Errorf("Lout comment tokens=%+v state=%d", toks, st)
	}

	// Strings, escapes, post-quote state entry and STRINGEOL.
	toks, _ = tokenizeLine(t, lang, `"text"`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || toks[0].text != `"text"` {
		t.Errorf("Lout string tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `"a\"b\\c"`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || toks[0].text != `"a\"b\\c"` {
		t.Errorf("Lout escaped string tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `"s"x`, 0)
	if !hasTokenKind(toks, `"s"`, editor.TokenString) || !hasTokenKind(toks, "x", editor.TokenProperty) {
		t.Errorf("Lout post-quote identifier tokens = %+v", toks)
	}
	toks, st = tokenizeLine(t, lang, `"unterminated`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenEmphasis || toks[0].text != `"unterminated` || st != 0 {
		t.Errorf("Lout unterminated string tokens=%+v state=%d", toks, st)
	}

	// @ identifiers use Keywords1 exactly; non-@ first visible words use
	// Keywords3; everything else is IDENTIFIER.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"@begin", "@begin", editor.TokenKeyword},
		{"@Begin", "@Begin", editor.TokenConstant},
		{"@unknown", "@unknown", editor.TokenConstant},
		{"@", "@", editor.TokenConstant},
		{"def", "def", editor.TokenType},
		{"  def", "def", editor.TokenType},
		{"x def", "x", editor.TokenProperty},
		{"x def", "def", editor.TokenProperty},
		{"{ def", "def", editor.TokenProperty},
		{"_foo", "_foo", editor.TokenProperty},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Lout %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}
	// Digits are not word chars: @begin2 splits into @begin (WORD) + 2 (NUMBER).
	toks, _ = tokenizeLine(t, lang, "@begin2", 0)
	if !hasTokenKind(toks, "@begin", editor.TokenKeyword) || !hasTokenKind(toks, "2", editor.TokenNumber) {
		t.Errorf("Lout @begin2 tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "Chapter2", 0)
	if !hasTokenKind(toks, "Chapter", editor.TokenProperty) || !hasTokenKind(toks, "2", editor.TokenNumber) {
		t.Errorf("Lout Chapter2 tokens = %+v", toks)
	}

	// Numbers (digits and dots) and termination into identifiers.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"123", "123", editor.TokenNumber},
		{"1.2.3", "1.2.3", editor.TokenNumber},
		{".5", ".5", editor.TokenNumber},
		{"12a", "12", editor.TokenNumber},
		{"12a", "a", editor.TokenProperty},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Lout number %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Operator runs: Keywords2 matches become WORD2, other operator runs stay
	// OPERATOR; non-other characters terminate the run.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"&& x", "&&", editor.TokenFunction},
		{"&&& x", "&&&", editor.TokenFunction},
		{"& x", "&", editor.TokenFunction},
		{"// x", "//", editor.TokenFunction},
		{"~ x", "~", editor.TokenOperator},
		{"{x}", "{", editor.TokenOperator},
		{"{x}", "x", editor.TokenProperty},
		{"{x}", "}", editor.TokenOperator},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Lout operator %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Style id mapping and BowPad print colors.
	kindCases := map[int]editor.TokenKind{
		loutDefault:    editor.TokenText,
		loutComment:    editor.TokenComment,
		loutNumber:     editor.TokenNumber,
		loutWord:       editor.TokenKeyword,
		loutWord2:      editor.TokenFunction,
		loutWord3:      editor.TokenType,
		loutWord4:      editor.TokenConstant,
		loutString:     editor.TokenString,
		loutOperator:   editor.TokenOperator,
		loutIdentifier: editor.TokenProperty,
		loutStringEOL:  editor.TokenEmphasis,
	}
	for style, want := range kindCases {
		if got := loutKindForStyle(style); got != want {
			t.Errorf("loutKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("Lout")
	for _, c := range []struct {
		kind editor.TokenKind
		col  uint32
		bold bool
	}{
		{editor.TokenText, 0x000000, false},
		{editor.TokenComment, 0x008000, false},
		{editor.TokenNumber, 0xff8000, false},
		{editor.TokenKeyword, 0x0000ff, true},
		{editor.TokenFunction, 0x0000b0, true},
		{editor.TokenType, 0x0000a0, true},
		{editor.TokenConstant, 0x000090, true},
		{editor.TokenString, 0x808080, false},
		{editor.TokenOperator, 0x000080, true},
		{editor.TokenProperty, 0x0000ff, false},
		{editor.TokenEmphasis, 0xc08080, false},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold {
			t.Errorf("Lout style %v = %+v (present %v), want color %06x bold %v", c.kind, st, ok, c.col, c.bold)
		}
	}
}
