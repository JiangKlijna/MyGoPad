package bowpadlang

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// TestForthLexForthParity checks the direct port of Lexilla's LexForth.cxx
// with BowPad's [SCLEX_FORTH]/[lang_Forth] Keywords1-6: backslash and
// parenthesized comments (including multiline), numbers (hex/binary/float and
// number-looking keywords), identifier/string/locale/defword states, prewords,
// string-definition words, case-insensitive lowered word-list matching, and
// all style mappings.
func TestForthLexForthParity(t *testing.T) {
	lang := languageForFile("words.forth", "")
	if lang == nil || lang.Name != "Forth" || lang.Tokenizer == nil {
		t.Fatalf("languageForFile(words.forth) = %+v, want Forth", lang)
	}
	if _, ok := lang.Tokenizer.(forthTokenizer); !ok {
		t.Fatalf("Forth tokenizer = %T, want forthTokenizer", lang.Tokenizer)
	}

	// Comments require a delimiter after the opening token.
	toks, st := tokenizeLine(t, lang, `\ line comment`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || st != forthDefault {
		t.Errorf("Forth backslash comment tokens=%+v state=%d", toks, st)
	}
	toks, _ = tokenizeLine(t, lang, `\x`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenKeyword || toks[0].text != `\x` {
		t.Errorf("Forth non-comment backslash tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `( note ) 1`, 0)
	if !hasTokenKind(toks, "( note )", editor.TokenComment) || !hasTokenKind(toks, "1", editor.TokenNumber) {
		t.Errorf("Forth paren comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `(x)`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenKeyword || toks[0].text != "(x)" {
		t.Errorf("Forth non-comment paren tokens = %+v", toks)
	}
	toks, st = tokenizeLine(t, lang, `( open`, 0)
	if !hasTokenKind(toks, "( open", editor.TokenComment) || st != forthCommentML {
		t.Errorf("Forth multiline comment open tokens=%+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, `close ) x`, st)
	if !hasTokenKind(toks, "close )", editor.TokenComment) || !hasTokenKind(toks, "x", editor.TokenKeyword) || st != forthDefault {
		t.Errorf("Forth multiline comment close tokens=%+v state=%d", toks, st)
	}

	// Word lists are matched after lowercasing, and number-like words (2DUP)
	// are reclassified as keywords at the delimiter.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"if x then", "if", editor.TokenMeta},
		{"IF x THEN", "IF", editor.TokenMeta},
		{"dup swap", "dup", editor.TokenKeyword},
		{"2DUP", "2DUP", editor.TokenKeyword},
		{"create", "create", editor.TokenFunction},
		{"postpone", "postpone", editor.TokenType},
		{"require", "require", editor.TokenVariable},
		{"winapi:", "winapi:", editor.TokenVariable},
		{"variable", "variable", editor.TokenFunction},
		{"immediate", "immediate", editor.TokenKeyword},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Forth %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Numbers: hex/binary/float/negative and all-hex-letter identifiers stay
	// NUMBER; '#' and '+' are word starts instead.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"$FF", "$FF", editor.TokenNumber},
		{"%101", "%101", editor.TokenNumber},
		{"1.5", "1.5", editor.TokenNumber},
		{"-3", "-3", editor.TokenNumber},
		{"dead", "dead", editor.TokenNumber},
		{"12abc", "12abc", editor.TokenNumber},
		{"#10", "#10", editor.TokenKeyword},
		{"+3", "+3", editor.TokenKeyword},
		{"$GG", "$", editor.TokenText},
		{"$GG", "GG", editor.TokenKeyword},
		{"dup", "dup", editor.TokenKeyword}, // d is hex, then 'u' switches to IDENTIFIER
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Forth numeral/word %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Definitions and semicolon rules.
	toks, _ = tokenizeLine(t, lang, `: square dup * ;`, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{": square", editor.TokenFunction},
		{"dup", editor.TokenKeyword},
		{"*", editor.TokenKeyword},
		{";", editor.TokenFunction},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Forth definition token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, `;x`, 0)
	for _, tok := range toks {
		if tok.kind == editor.TokenFunction {
			t.Errorf("Forth ';x' must not enter DEFWORD: %+v", toks)
		}
	}

	// String-definition keywords enter STRING through the following space and
	// close at a double quote; strings persist across lines.
	for _, line := range []string{`s" hello"`, `." text"`, `z" hi"`} {
		toks, _ := tokenizeLine(t, lang, line, 0)
		if len(toks) != 1 || toks[0].kind != editor.TokenString || toks[0].text != line {
			t.Errorf("Forth string %q tokens = %+v", line, toks)
		}
	}
	toks, st = tokenizeLine(t, lang, `s" open`, 0)
	if !hasTokenKind(toks, "s\" open", editor.TokenString) || st != forthString {
		t.Errorf("Forth open string tokens=%+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, `close" x`, st)
	if !hasTokenKind(toks, `close"`, editor.TokenString) || !hasTokenKind(toks, "x", editor.TokenKeyword) || st != forthDefault {
		t.Errorf("Forth closed string tokens=%+v state=%d", toks, st)
	}

	// Locale braces persist across lines until '}'.
	toks, _ = tokenizeLine(t, lang, `{ 1 2 }`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenEscape || toks[0].text != "{ 1 2 }" {
		t.Errorf("Forth locale tokens = %+v", toks)
	}
	toks, st = tokenizeLine(t, lang, `{ 1`, 0)
	if !hasTokenKind(toks, "{ 1", editor.TokenEscape) || st != forthLocale {
		t.Errorf("Forth open locale tokens=%+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, `2 } x`, st)
	if !hasTokenKind(toks, "2 }", editor.TokenEscape) || !hasTokenKind(toks, "x", editor.TokenKeyword) || st != forthDefault {
		t.Errorf("Forth closed locale tokens=%+v state=%d", toks, st)
	}

	// Style mapping and BowPad print colors.
	kindCases := map[int]editor.TokenKind{
		forthDefault:    editor.TokenText,
		forthComment:    editor.TokenComment,
		forthCommentML:  editor.TokenComment,
		forthIdentifier: editor.TokenKeyword,
		forthControl:    editor.TokenMeta,
		forthKeyword:    editor.TokenKeyword,
		forthDefword:    editor.TokenFunction,
		forthPreword1:   editor.TokenType,
		forthPreword2:   editor.TokenVariable,
		forthNumber:     editor.TokenNumber,
		forthString:     editor.TokenString,
		forthLocale:     editor.TokenEscape,
	}
	for style, want := range kindCases {
		if got := forthKindForStyle(style); got != want {
			t.Errorf("forthKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("Forth")
	for _, c := range []struct {
		kind editor.TokenKind
		col  uint32
		bold bool
	}{
		{editor.TokenText, 0x000000, false},
		{editor.TokenComment, 0x008000, false},
		{editor.TokenKeyword, 0x0000ff, true},
		{editor.TokenMeta, 0x800000, false},
		{editor.TokenFunction, 0x0000b0, true},
		{editor.TokenType, 0x0000a0, true},
		{editor.TokenVariable, 0x000090, true},
		{editor.TokenNumber, 0xff8000, false},
		{editor.TokenString, 0x808080, false},
		{editor.TokenEscape, 0x0000cc, false},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold {
			t.Errorf("Forth style %v = %+v (present %v), want color %06x bold %v", c.kind, st, ok, c.col, c.bold)
		}
	}
}
