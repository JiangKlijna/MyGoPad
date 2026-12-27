package bowpadlang

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// TestAsn1LexAsn1Parity checks the direct port of Lexilla's LexAsn1.cxx with
// BowPad's [SCLEX_ASN1]/[lang_ASN1] Keywords1-4: '--' comments, double-quoted
// strings across lines and the post-quote goto-default behaviour, scalar
// numbers, exact-case identifier lookup, ':' operator handling (including
// trailing spaces and line carry), the OID '{...}' sub-loop, trap-number
// sub-loops, and all style mappings.
func TestAsn1LexAsn1Parity(t *testing.T) {
	lang := languageForFile("spec.asn1", "")
	if lang == nil || lang.Name != "ASN.1" || lang.LineComment != "--" || lang.Tokenizer == nil {
		t.Fatalf("languageForFile(spec.asn1) = %+v, want ASN.1", lang)
	}
	if _, ok := lang.Tokenizer.(asn1Tokenizer); !ok {
		t.Fatalf("ASN.1 tokenizer = %T, want asn1Tokenizer", lang.Tokenizer)
	}

	// Comments reset at line end.
	toks, st := tokenizeLine(t, lang, "-- comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || st != 0 {
		t.Errorf("ASN.1 comment tokens=%+v state=%d", toks, st)
	}

	// Strings and the goto asn1_default re-handling of the char after a quote.
	toks, _ = tokenizeLine(t, lang, `"hello"`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || toks[0].text != `"hello"` {
		t.Errorf("ASN.1 string tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `"s"x`, 0)
	if !hasTokenKind(toks, `"s"`, editor.TokenString) || !hasTokenKind(toks, "x", editor.TokenProperty) {
		t.Errorf("ASN.1 post-quote identifier tokens = %+v", toks)
	}
	toks, st = tokenizeLine(t, lang, `"open`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || st != asn1String {
		t.Errorf("ASN.1 open string tokens=%+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, `close" x`, st)
	if !hasTokenKind(toks, `close"`, editor.TokenString) || !hasTokenKind(toks, "x", editor.TokenProperty) || st != 0 {
		t.Errorf("ASN.1 closed string tokens=%+v state=%d", toks, st)
	}

	// Scalars and identifier lookup (exact case, Keywords1 -> Keywords4 order).
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"123", "123", editor.TokenNumber},
		{"123abc", "123", editor.TokenNumber},
		{"123abc", "a", editor.TokenText},      // first char after a scalar is skipped and stays default
		{"123abc", "bc", editor.TokenProperty}, // remaining chars form the identifier
		{"DEFINITIONS", "DEFINITIONS", editor.TokenKeyword},
		{"definitions", "definitions", editor.TokenProperty},
		{"OBJECT-TYPE", "OBJECT-TYPE", editor.TokenKeyword},
		{"MODULE-IDENTITY", "MODULE-IDENTITY", editor.TokenProperty},
		{"accessible", "accessible", editor.TokenAttribute},
		{"read-only", "read-only", editor.TokenAttribute},
		{"ANY", "ANY", editor.TokenType},       // Keywords3 descriptor
		{"ABSENT", "ABSENT", editor.TokenType}, // Keywords3 descriptor
		{"INTEGER", "INTEGER", editor.TokenType},
		{"Counter32", "Counter32", editor.TokenType},
		{"integer", "integer", editor.TokenProperty},
		{"OBJECT", "OBJECT", editor.TokenType},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("ASN.1 %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Operator handling, trailing-space run, post-quote goto and line carry.
	toks, _ = tokenizeLine(t, lang, "DEFINITIONS ::= BEGIN", 0)
	if !hasTokenKind(toks, "DEFINITIONS", editor.TokenKeyword) || !hasTokenKind(toks, "::= ", editor.TokenOperator) ||
		!hasTokenKind(toks, "BEGIN", editor.TokenKeyword) {
		t.Errorf("ASN.1 ::= tokens = %+v", toks)
	}
	toks, st = tokenizeLine(t, lang, `"s"::=x`, 0)
	if !hasTokenKind(toks, `"s"`, editor.TokenString) || !hasTokenKind(toks, "::=", editor.TokenOperator) ||
		!hasTokenKind(toks, "x", editor.TokenProperty) {
		t.Errorf("ASN.1 post-quote operator tokens = %+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, "x ::=", 0)
	if !hasTokenKind(toks, "x", editor.TokenProperty) || !hasTokenKind(toks, "::= ", editor.TokenOperator) && !hasTokenKind(toks, "::=", editor.TokenOperator) || st != asn1Operator {
		t.Errorf("ASN.1 line-end operator tokens=%+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, " y", st)
	if !hasTokenKind(toks, " ", editor.TokenOperator) && !hasTokenKind(toks, " ", editor.TokenText) ||
		!hasTokenKind(toks, "y", editor.TokenProperty) {
		t.Errorf("ASN.1 operator continuation tokens=%+v state=%d", toks, st)
	}

	// OID sub-loop: numbers become OID, letters identifier, digits following a
	// letter stay identifier; '}' ends the sub-loop.
	toks, _ = tokenizeLine(t, lang, "::= { org 6 }", 0)
	if !hasTokenKind(toks, "org", editor.TokenProperty) || !hasTokenKind(toks, "6", editor.TokenConstant) {
		t.Errorf("ASN.1 OID tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "::= { org6 7 }", 0)
	if !hasTokenKind(toks, "org6", editor.TokenProperty) || !hasTokenKind(toks, "7", editor.TokenConstant) {
		t.Errorf("ASN.1 OID mixed tokens = %+v", toks)
	}

	// Trap-number sub-loop and the character skipped when the number ends.
	toks, _ = tokenizeLine(t, lang, "::= 12 trap", 0)
	if !hasTokenKind(toks, "::= ", editor.TokenOperator) || !hasTokenKind(toks, "12", editor.TokenConstant) ||
		!hasTokenKind(toks, "trap", editor.TokenProperty) {
		t.Errorf("ASN.1 trap tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "::= 12trap", 0)
	if !hasTokenKind(toks, "12", editor.TokenConstant) || !hasTokenKind(toks, "t", editor.TokenText) ||
		!hasTokenKind(toks, "rap", editor.TokenProperty) {
		t.Errorf("ASN.1 trap-skip tokens = %+v", toks)
	}

	// Style id mapping and BowPad print colors.
	kindCases := map[int]editor.TokenKind{
		asn1Default:    editor.TokenText,
		asn1Comment:    editor.TokenComment,
		asn1Identifier: editor.TokenProperty,
		asn1String:     editor.TokenString,
		asn1OID:        editor.TokenConstant,
		asn1Scalar:     editor.TokenNumber,
		asn1Keyword:    editor.TokenKeyword,
		asn1Attribute:  editor.TokenAttribute,
		asn1Descriptor: editor.TokenType,
		asn1Type:       editor.TokenType,
		asn1Operator:   editor.TokenOperator,
	}
	for style, want := range kindCases {
		if got := asn1KindForStyle(style); got != want {
			t.Errorf("asn1KindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("ASN.1")
	for _, c := range []struct {
		kind editor.TokenKind
		col  uint32
		bold bool
	}{
		{editor.TokenText, 0x000000, false},
		{editor.TokenComment, 0x008000, false},
		{editor.TokenProperty, 0x0000ff, false},
		{editor.TokenString, 0x808080, false},
		{editor.TokenConstant, 0xff0000, false},
		{editor.TokenNumber, 0xff8000, false},
		{editor.TokenKeyword, 0x0000ff, true},
		{editor.TokenAttribute, 0xff0000, false},
		{editor.TokenType, 0x8000ff, false},
		{editor.TokenOperator, 0x000080, true},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold {
			t.Errorf("ASN.1 style %v = %+v (present %v), want color %06x bold %v", c.kind, st, ok, c.col, c.bold)
		}
	}
}
