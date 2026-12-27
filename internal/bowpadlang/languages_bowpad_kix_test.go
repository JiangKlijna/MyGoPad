package bowpadlang

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

// TestKixLexKixParity checks the direct port of Lexilla's LexKix.cxx with
// BowPad's [SCLEX_KIX]/[lang_Kix] Keywords1-3: ';' comments, '/* ... */'
// stream comments, double/single quoted strings across lines, decimal/dot/&
// numbers, $-variables, @macros (lowercased name without '@'), lowercased
// keyword/function identifiers, operators, and all 12 style ids.
func TestKixLexKixParity(t *testing.T) {
	lang := languageForFile("script.kix", "")
	if lang == nil || lang.Name != "Kix" || lang.LineComment != ";" || lang.Tokenizer == nil {
		t.Fatalf("languageForFile(script.kix) = %+v, want Kix", lang)
	}
	if _, ok := lang.Tokenizer.(kixTokenizer); !ok {
		t.Fatalf("Kix tokenizer = %T, want kixTokenizer", lang.Tokenizer)
	}

	// Comments.
	toks, st := tokenizeLine(t, lang, "; comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || st != 0 {
		t.Errorf("Kix line comment tokens=%+v state=%d", toks, st)
	}
	toks, _ = tokenizeLine(t, lang, "x ; note", 0)
	if !hasTokenKind(toks, "x", editor.TokenType) || !hasTokenKind(toks, "; note", editor.TokenComment) {
		t.Errorf("Kix inline comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "/* stream */ x", 0)
	if !hasTokenKind(toks, "/* stream */", editor.TokenComment) || !hasTokenKind(toks, "x", editor.TokenType) {
		t.Errorf("Kix stream comment tokens = %+v", toks)
	}
	// Nested '/*' does not nest: the first '*/' closes the comment.
	toks, _ = tokenizeLine(t, lang, "/* a /* b */ c", 0)
	if !hasTokenKind(toks, "/* a /* b */", editor.TokenComment) || !hasTokenKind(toks, "c", editor.TokenType) {
		t.Errorf("Kix nested stream comment tokens = %+v", toks)
	}
	toks, st = tokenizeLine(t, lang, "/* open", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || st != kixCommentStream {
		t.Errorf("Kix open stream tokens=%+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, "still */ x", st)
	if !hasTokenKind(toks, "still */", editor.TokenComment) || !hasTokenKind(toks, "x", editor.TokenType) || st != 0 {
		t.Errorf("Kix closed stream tokens=%+v state=%d", toks, st)
	}

	// Strings persist across lines and have no backslash escape.
	toks, _ = tokenizeLine(t, lang, `"hello" 'world'`, 0)
	if !hasTokenKind(toks, `"hello"`, editor.TokenString) || !hasTokenKind(toks, `'world'`, editor.TokenString) {
		t.Errorf("Kix string tokens = %+v", toks)
	}
	toks, st = tokenizeLine(t, lang, `"open`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || st != kixString1 {
		t.Errorf("Kix open string tokens=%+v state=%d", toks, st)
	}
	toks, st = tokenizeLine(t, lang, `close" x`, st)
	if !hasTokenKind(toks, `close"`, editor.TokenString) || !hasTokenKind(toks, "x", editor.TokenType) || st != 0 {
		t.Errorf("Kix closed string tokens=%+v state=%d", toks, st)
	}
	toks, _ = tokenizeLine(t, lang, `'open`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString {
		t.Errorf("Kix open single string tokens = %+v", toks)
	}

	// Numbers and variables/macros.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"123", "123", editor.TokenNumber},
		{"12.3", "12.3", editor.TokenNumber},
		{".5", ".5", editor.TokenNumber},
		{"&123", "&123", editor.TokenNumber},
		{"1a", "1", editor.TokenNumber},
		{"1a", "a", editor.TokenType},
		{"$x", "$x", editor.TokenVariable},
		{"$a_b", "$a_b", editor.TokenVariable},
		{"$ ", "$", editor.TokenVariable},
		{"@error", "@error", editor.TokenMeta},
		{"@ERROR", "@ERROR", editor.TokenMeta},
		{"@scriptname", "@scriptname", editor.TokenMeta},
		{"@foo", "@foo", editor.TokenText},
		{"@", "@", editor.TokenText},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Kix %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Identifiers: Keywords1 -> KEYWORD, Keywords2 -> FUNCTIONS, otherwise
	// IDENTIFIER ($(KEYWORD2)); matching lowercases the word.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"IF x", "IF", editor.TokenKeyword},
		{"Function Foo", "Function", editor.TokenKeyword},
		{"MessageBox", "MessageBox", editor.TokenFunction},
		{"Abs", "Abs", editor.TokenFunction},
		{"Address", "Address", editor.TokenType},
		{"_foo", "_foo", editor.TokenType},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Kix identifier %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Operators and non-operator punctuation.
	toks, _ = tokenizeLine(t, lang, "x+-*/&|<>=y", 0)
	if !hasTokenKind(toks, "+-*/&|<>= ", editor.TokenOperator) && !hasTokenKind(toks, "+-*/&|<>=", editor.TokenOperator) {
		t.Errorf("Kix operator tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "a!b", 0)
	if !hasTokenKind(toks, "!", editor.TokenText) {
		t.Errorf("Kix '!' should be DEFAULT: %+v", toks)
	}

	// Style id mapping and BowPad print colors.
	kindCases := map[int]editor.TokenKind{
		kixDefault:       editor.TokenText,
		kixComment:       editor.TokenComment,
		kixCommentStream: editor.TokenComment,
		kixString1:       editor.TokenString,
		kixString2:       editor.TokenString,
		kixNumber:        editor.TokenNumber,
		kixVar:           editor.TokenVariable,
		kixMacro:         editor.TokenMeta,
		kixKeyword:       editor.TokenKeyword,
		kixFunctions:     editor.TokenFunction,
		kixOperator:      editor.TokenOperator,
		kixIdentifier:    editor.TokenType,
	}
	for style, want := range kindCases {
		if got := kixKindForStyle(style); got != want {
			t.Errorf("kixKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("Kix")
	for _, c := range []struct {
		kind   editor.TokenKind
		col    uint32
		bold   bool
		italic bool
	}{
		{editor.TokenText, 0x000000, false, false},
		{editor.TokenComment, 0x008000, false, false},
		{editor.TokenString, 0x808080, false, false},
		{editor.TokenNumber, 0xff8000, false, false},
		{editor.TokenVariable, 0x000050, false, true},
		{editor.TokenMeta, 0x804000, false, false},
		{editor.TokenKeyword, 0x0000ff, true, false},
		{editor.TokenFunction, 0x0000ff, true, false},
		{editor.TokenOperator, 0x000080, true, false},
		{editor.TokenType, 0x0000b0, true, false},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold || st.Italic != c.italic {
			t.Errorf("Kix style %v = %+v (present %v), want color %06x bold %v italic %v", c.kind, st, ok, c.col, c.bold, c.italic)
		}
	}
}
