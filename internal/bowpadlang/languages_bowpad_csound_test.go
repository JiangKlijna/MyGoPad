package bowpadlang

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// TestCsoundLexCsoundParity checks the direct port of Lexilla's LexCsound.cxx
// with BowPad's [SCLEX_CSOUND]/[lang_CSound] Keywords1-2 (Keywords3 empty):
// ';' comments with backslash-newline continuation, numbers/identifiers/
// operators, exact-case 99-byte word lookups into opcodes/header statements,
// p/a/k/i/g prefix variable styles, STRINGEOL reset, and all style mappings.
func TestCsoundLexCsoundParity(t *testing.T) {
	lang := languageForFile("music.orc", "")
	if lang == nil || lang.Name != "CSound" || lang.Tokenizer == nil {
		t.Fatalf("languageForFile(music.orc) = %+v, want CSound", lang)
	}
	if _, ok := lang.Tokenizer.(csoundTokenizer); !ok {
		t.Fatalf("CSound tokenizer = %T, want csoundTokenizer", lang.Tokenizer)
	}

	// Comments and generic backslash-newline continuation.
	toks, st := tokenizeLine(t, lang, "; comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || st != 0 {
		t.Errorf("CSound comment tokens=%+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, `; continued \`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || st != csoundComment {
		t.Errorf("CSound continued comment tokens=%+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, "still comment", st)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || toks[0].text != "still comment" || st != 0 {
		t.Errorf("CSound continued comment next line tokens=%+v state=%d", toks, st)
	}

	// STRINGEOL init style is reset to DEFAULT at the start of a line.
	toks, st = tokenizeLine(t, lang, "; comment", csoundStringEOL)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || st != 0 {
		t.Errorf("CSound STRINGEOL reset tokens=%+v state=%d", toks, st)
	}

	// Numbers and operators.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"123", "123", editor.TokenNumber},
		{".5", ".5", editor.TokenNumber},
		{"1.2.3_?", "1.2.3_?", editor.TokenNumber},
		{"1e+5", "1e", editor.TokenNumber},
		{"1e+5", "+", editor.TokenOperator},
		{"1e+5", "5", editor.TokenNumber},
		{"-3", "-", editor.TokenOperator},
		{"-3", "3", editor.TokenNumber},
		{"a+b", "a", editor.TokenKeyword}, // "a" is in the opcode list (checked before the a-rate prefix)
		{"a+b", "+", editor.TokenOperator},
		{"a+b", "b", editor.TokenLink},
		{"a+-*/b", "+-*/", editor.TokenOperator},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("CSound %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}
	// '%' is a word start and wins over the operator test; '@' and '$' also
	// start identifiers and word chars include '.', '_' and '?'.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"%foo", "%foo", editor.TokenLink},
		{"%*", "%", editor.TokenLink},
		{"%*", "*", editor.TokenOperator},
		{"@foo", "@foo", editor.TokenLink},
		{"$bar", "$bar", editor.TokenLink},
		{"_foo", "_foo", editor.TokenLink},
		{"?foo", "?foo", editor.TokenLink},
		{".foo", ".foo", editor.TokenLink},
		{"foo.bar?", "foo.bar?", editor.TokenLink},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("CSound word %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Header statements and opcodes are matched case-sensitively before the
	// p/a/k/i/g prefix rules.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"sr", "sr", editor.TokenMeta},
		{"kr", "kr", editor.TokenMeta},
		{"ar", "ar", editor.TokenMeta},
		{"ksmps", "ksmps", editor.TokenMeta},
		{"nchnls", "nchnls", editor.TokenMeta},
		{"SR", "SR", editor.TokenLink},
		{"oscil", "oscil", editor.TokenKeyword},
		{"instr", "instr", editor.TokenKeyword},
		{"endin", "endin", editor.TokenKeyword},
		{"out", "out", editor.TokenKeyword},
		{"OSCIL", "OSCIL", editor.TokenLink},
		{"p1", "p1", editor.TokenEscape},
		{"PVar", "PVar", editor.TokenLink},
		{"aVar", "aVar", editor.TokenProperty},
		{"kVar", "kVar", editor.TokenProperty},
		{"iVar", "iVar", editor.TokenProperty},
		{"gVar", "gVar", editor.TokenStrong},
		{"zVar", "zVar", editor.TokenLink},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("CSound word %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Quotes and '/' '*' have no string/block-comment states in LexCsound.
	toks, _ = tokenizeLine(t, lang, `"text"`, 0)
	for _, tok := range toks {
		if tok.kind == editor.TokenString || tok.kind == editor.TokenEmphasis {
			t.Errorf("CSound quotes must not be string styled: %+v", toks)
		}
	}

	// Style id mapping and BowPad print colors.
	kindCases := map[int]editor.TokenKind{
		csoundDefault:      editor.TokenText,
		csoundComment:      editor.TokenComment,
		csoundCommentBlock: editor.TokenComment,
		csoundNumber:       editor.TokenNumber,
		csoundOperator:     editor.TokenOperator,
		csoundInstr:        editor.TokenKeyword,
		csoundOpcode:       editor.TokenKeyword,
		csoundIdentifier:   editor.TokenLink,
		csoundHeaderStmt:   editor.TokenMeta,
		csoundUserKeyword:  editor.TokenType,
		csoundParam:        editor.TokenEscape,
		csoundARateVar:     editor.TokenProperty,
		csoundKRateVar:     editor.TokenProperty,
		csoundIRateVar:     editor.TokenProperty,
		csoundGlobalVar:    editor.TokenStrong,
		csoundStringEOL:    editor.TokenEmphasis,
	}
	for style, want := range kindCases {
		if got := csoundKindForStyle(style); got != want {
			t.Errorf("csoundKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("CSound")
	for _, c := range []struct {
		kind editor.TokenKind
		col  uint32
		bold bool
	}{
		{editor.TokenText, 0x000000, false},
		{editor.TokenComment, 0x008000, false},
		{editor.TokenNumber, 0xff8000, false},
		{editor.TokenOperator, 0x000080, true},
		{editor.TokenKeyword, 0x0000ff, true},
		{editor.TokenLink, 0x0000ff, false},
		{editor.TokenMeta, 0xcc2200, false},
		{editor.TokenType, 0x0000a0, true},
		{editor.TokenEscape, 0x000050, false},
		{editor.TokenProperty, 0x660099, false},
		{editor.TokenStrong, 0x000000, true},
		{editor.TokenEmphasis, 0xc08080, false},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold {
			t.Errorf("CSound style %v = %+v (present %v), want color %06x bold %v", c.kind, st, ok, c.col, c.bold)
		}
	}
}
