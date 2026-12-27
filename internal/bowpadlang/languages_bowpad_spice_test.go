package bowpadlang

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// TestSpiceLexSpiceParity checks the direct port of Lexilla's LexSpice.cxx
// with BowPad's [SCLEX_SPICE]/[lang_Spice] Keywords1-3: line-start '*' and
// inline '*~' comments, whitespace/delimiters, numbers (dotted, double-dot
// ranges, '#', signed exponents, letters consumed as part of a number), word
// lookup lowercased with Keywords1 checked first, apostrophe line-state
// tracking, and all style mappings.
func TestSpiceLexSpiceParity(t *testing.T) {
	lang := languageForFile("net.cir", "")
	if lang == nil || lang.Name != "Spice" || lang.Tokenizer == nil {
		t.Fatalf("languageForFile(net.cir) = %+v, want Spice", lang)
	}
	if _, ok := lang.Tokenizer.(spiceTokenizer); !ok {
		t.Fatalf("Spice tokenizer = %T, want spiceTokenizer", lang.Tokenizer)
	}

	// Comments: '*' only at line start (or '*~' anywhere).
	toks, st := tokenizeLine(t, lang, "* full comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || toks[0].text != "* full comment" || st != 0 {
		t.Errorf("Spice line comment tokens=%+v state=%d", toks, st)
	}
	toks, _ = tokenizeLine(t, lang, "1 *~ note", 0)
	if !hasTokenKind(toks, "1", editor.TokenNumber) || !hasTokenKind(toks, "*~ note", editor.TokenComment) {
		t.Errorf("Spice inline *~ comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "  * not comment", 0)
	if !hasTokenKind(toks, "*", editor.TokenOperator) {
		t.Errorf("Spice indented * should be DELIMITER, tokens = %+v", toks)
	}
	for _, tok := range toks {
		if tok.kind == editor.TokenComment {
			t.Errorf("Spice indented * must not be comment: %+v", toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, "1;comment", 0)
	if !hasTokenKind(toks, ";", editor.TokenOperator) {
		t.Errorf("Spice ';' should be DELIMITER, tokens = %+v", toks)
	}
	for _, tok := range toks {
		if tok.kind == editor.TokenComment {
			t.Errorf("Spice ';' must not start a comment: %+v", toks)
		}
	}

	// Delimiters and identifiers.
	toks, _ = tokenizeLine(t, lang, "a&b", 0)
	if !hasTokenKind(toks, "a", editor.TokenProperty) || !hasTokenKind(toks, "&", editor.TokenOperator) ||
		!hasTokenKind(toks, "b", editor.TokenProperty) {
		t.Errorf("Spice delimiter tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "a'b", 0)
	if !hasTokenKind(toks, "'", editor.TokenOperator) {
		t.Errorf("Spice apostrophe delimiter tokens = %+v", toks)
	}
	for _, d := range "&'()*+,-./:;<=>|" {
		toks, _ = tokenizeLine(t, lang, "a"+string(d)+"b", 0)
		if !hasTokenKind(toks, string(d), editor.TokenOperator) {
			t.Errorf("Spice delimiter %q tokens = %+v", string(d), toks)
		}
	}

	// Numbers: dot handling, '#' start, signed exponent and unrestricted chars.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"123", "123", editor.TokenNumber},
		{"1.5", "1.5", editor.TokenNumber},
		{"1..2", "1", editor.TokenNumber},
		{"1..2", "..", editor.TokenOperator},
		{"1..2", "2", editor.TokenNumber},
		{"#10", "#10", editor.TokenNumber},
		{"1e+5", "1e+5", editor.TokenNumber},
		{"2.5E-3", "2.5E-3", editor.TokenNumber},
		{"1e- 2", "1e-", editor.TokenNumber},
		{"1e- 2", "2", editor.TokenNumber},
		{"1x", "1x", editor.TokenNumber},
		{"12abc+", "12abc", editor.TokenNumber},
		{"12abc+", "+", editor.TokenOperator},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Spice number %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Words are lowercased before lookup; Keywords1 is checked first and
	// contains every Keywords2/Keywords3 word in BowPad's file, so those
	// matches become KEYWORD (all three lists are still mapped for style ids).
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"tran", "tran", editor.TokenKeyword},
		{"TRAN", "TRAN", editor.TokenKeyword},
		{"abs", "abs", editor.TokenKeyword},
		{"options", "options", editor.TokenKeyword},
		{"foobar", "foobar", editor.TokenProperty},
		{"trans", "trans", editor.TokenProperty},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Spice word %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Whitespace-only/empty lines and apostropheStartsAttribute line-state bit.
	toks, st = tokenizeLine(t, lang, "   \t", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText || toks[0].text != "   \t" || st != 0 {
		t.Errorf("Spice blank tokens=%+v state=%d", toks, st)
	}
	_, st = tokenizeLine(t, lang, "tran", 0)
	if st != 0 {
		t.Errorf("Spice keyword state = %d, want apostrophe flag cleared", st)
	}
	_, st = tokenizeLine(t, lang, "all", 0)
	if st&0x10 == 0 {
		t.Errorf("Spice state for 'all' = %d, want apostrophe flag set", st)
	}

	// Style id mapping and BowPad print colors.
	kindCases := map[int]editor.TokenKind{
		spiceDefault:     editor.TokenText,
		spiceIdentifier:  editor.TokenProperty,
		spiceKeyword:     editor.TokenKeyword,
		spiceKeyword2:    editor.TokenFunction,
		spiceKeyword3:    editor.TokenType,
		spiceNumber:      editor.TokenNumber,
		spiceDelimiter:   editor.TokenOperator,
		spiceValue:       editor.TokenConstant,
		spiceCommentLine: editor.TokenComment,
	}
	for style, want := range kindCases {
		if got := spiceKindForStyle(style); got != want {
			t.Errorf("spiceKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("Spice")
	for _, c := range []struct {
		kind editor.TokenKind
		col  uint32
		bold bool
	}{
		{editor.TokenText, 0x000000, false},
		{editor.TokenProperty, 0x0000ff, false},
		{editor.TokenKeyword, 0x0000ff, true},
		{editor.TokenFunction, 0x0000b0, true},
		{editor.TokenType, 0x0000a0, true},
		{editor.TokenNumber, 0xff8000, false},
		{editor.TokenOperator, 0x000080, true},
		{editor.TokenConstant, 0xff8000, false},
		{editor.TokenComment, 0x008000, false},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold {
			t.Errorf("Spice style %v = %+v (present %v), want color %06x bold %v", c.kind, st, ok, c.col, c.bold)
		}
	}
}
