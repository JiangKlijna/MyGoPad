package bowpadlang

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func tclTestLineState(state uint64) int { return int(state & tclLSMaskState) }

// TestTclLexTCLParity checks the direct port of Lexilla's LexTCL.cxx with
// BowPad's [SCLEX_TCL]/[lang_TCL] Keywords1-5: command-position keyword lists,
// identifiers, numbers/modifiers/operators, quoted strings across lines,
// backslash escapes, substitutions ($name, ${name}, $foo(...)), comment kinds
// and line-state continuation, fold-comment carry, and all style mappings.
func TestTclLexTCLParity(t *testing.T) {
	lang := languageForFile("x.tcl", "")
	if lang == nil || lang.Name != "Tcl" || lang.LineComment != "#" || lang.Tokenizer == nil {
		t.Fatalf("languageForFile(x.tcl) = %+v, want Tcl LexTCL port", lang)
	}
	if tk := languageForFile("x.tk", ""); tk == nil || tk.Name != "Tcl" {
		t.Errorf("languageForFile(x.tk) = %v, want Tcl", tk)
	}

	// Command-position keyword lists 1-4 and plain identifiers.
	toks, state := tokenizeLine(t, lang, "set x 10", 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"set", editor.TokenKeyword},
		{"x", editor.TokenProperty},
		{"10", editor.TokenNumber},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Tcl token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	if tclTestLineState(state) != tclLSDefault {
		t.Errorf("Tcl basic line state = %d, want default line state", state)
	}
	toks, _ = tokenizeLine(t, lang, "proc foo", 0)
	if !hasTokenKind(toks, "proc", editor.TokenKeyword) || !hasTokenKind(toks, "foo", editor.TokenProperty) {
		t.Errorf("Tcl proc line tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "::set y 1", 0)
	if !hasTokenKind(toks, "::set", editor.TokenKeyword) || !hasTokenKind(toks, "y", editor.TokenProperty) {
		t.Errorf("Tcl leading-colon keyword tokens = %+v", toks)
	}
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"button .b", "button", editor.TokenFunction},          // Keywords2 -> WORD2
		{"body foo", "body", editor.TokenType},                 // Keywords3 -> WORD3
		{"tk_textcopy x", "tk_textcopy", editor.TokenConstant}, // Keywords4 -> WORD4..8 (case-sensitive)
		{"tk_textCopy x", "tk_textCopy", editor.TokenProperty}, // case mismatch stays IDENTIFIER
		{"f {expand}", "expand", editor.TokenText},             // Keywords5 {expand} -> EXPAND
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Tcl keyword list %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Substitutions and quoted strings.
	toks, _ = tokenizeLine(t, lang, "set x $y", 0)
	if !hasTokenKind(toks, "set", editor.TokenKeyword) || !hasTokenKind(toks, "$y", editor.TokenString) {
		t.Errorf("Tcl $name substitution tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "puts ${name}", 0)
	if !hasTokenKind(toks, "${", editor.TokenOperator) || !hasTokenKind(toks, "name", editor.TokenString) ||
		!hasTokenKind(toks, "}", editor.TokenOperator) {
		t.Errorf("Tcl ${name} substitution tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "puts $foo(a,b)", 0)
	if !hasTokenKind(toks, "$foo", editor.TokenString) || !hasTokenKind(toks, "(", editor.TokenOperator) ||
		!hasTokenKind(toks, ",", editor.TokenOperator) || !hasTokenKind(toks, ")", editor.TokenOperator) {
		t.Errorf("Tcl subParen substitution tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, lang, `set s "hello world"`, 0)
	if !hasTokenKind(toks, `"hello world"`, editor.TokenString) || state != 0 {
		t.Errorf("Tcl quoted string tokens = %+v state=%d", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, `set s "a\"b"`, 0)
	if !hasTokenKind(toks, `"a\"b"`, editor.TokenString) {
		t.Errorf("Tcl escaped quote tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `set s "a$b"`, 0)
	if !hasTokenKind(toks, `"a`, editor.TokenString) || !hasTokenKind(toks, "$", editor.TokenOperator) ||
		!hasTokenKind(toks, `b"`, editor.TokenString) {
		t.Errorf("Tcl $ inside quote tokens = %+v", toks)
	}
	// An unclosed quote carries LS_OPEN_DOUBLE_QUOTE to the next line.
	toks, state = tokenizeLine(t, lang, `set s "hello`, 0)
	if !hasTokenKind(toks, `"hello`, editor.TokenString) || tclTestLineState(state) != tclLSOpenDoubleQuote {
		t.Errorf("Tcl open quote tokens=%+v state=%d, want OPEN_DOUBLE_QUOTE", toks, state)
	}
	toks, state = tokenizeLine(t, lang, `world" x`, state)
	if !hasTokenKind(toks, `world"`, editor.TokenString) || !hasTokenKind(toks, "x", editor.TokenProperty) ||
		tclTestLineState(state) != tclLSDefault {
		t.Errorf("Tcl continued quote tokens=%+v state=%d", toks, state)
	}

	// Comments: # line, #~ block, ##/- comment box, trailing-backslash
	// continuation, and inline comments only when a command is expected.
	toks, state = tokenizeLine(t, lang, "# comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || toks[0].text != "# comment" ||
		tclTestLineState(state) != tclLSDefault {
		t.Errorf("Tcl line comment tokens=%+v state=%d", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, "#~ block comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || toks[0].text != "#~ block comment" {
		t.Errorf("Tcl block comment tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, lang, "## box comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || tclTestLineState(state) != tclLSCommentBox {
		t.Errorf("Tcl comment box tokens=%+v state=%d, want COMMENT_BOX", toks, state)
	}
	// Box continuation accepts '#' or ' #' at the start of the next line.
	toks, state = tokenizeLine(t, lang, " # continued", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || tclTestLineState(state) != tclLSCommentBox {
		t.Errorf("Tcl continued comment box tokens=%+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "## still", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || tclTestLineState(state) != tclLSCommentBox {
		t.Errorf("Tcl continued ## box tokens=%+v state=%d", toks, state)
	}
	// A non-box line clears the COMMENT_BOX carry.
	toks, state = tokenizeLine(t, lang, "set x 1", state)
	if !hasTokenKind(toks, "set", editor.TokenKeyword) || tclTestLineState(state) != tclLSDefault {
		t.Errorf("Tcl line after comment box tokens=%+v state=%d", toks, state)
	}
	// Trailing backslash keeps a comment line open across lines.
	toks, state = tokenizeLine(t, lang, `# comment \`, 0)
	if !hasTokenKind(toks, `# comment \`, editor.TokenComment) || tclTestLineState(state) != tclLSOpenComment {
		t.Errorf("Tcl open comment tokens=%+v state=%d, want OPEN_COMMENT", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "still comment", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || toks[0].text != "still comment" ||
		tclTestLineState(state) != tclLSDefault {
		t.Errorf("Tcl continued comment tokens=%+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "set x ; # note", 0)
	if !hasTokenKind(toks, "# note", editor.TokenComment) {
		t.Errorf("Tcl inline comment after semicolon tokens=%+v state=%d", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, "set x # note", 0)
	for _, tok := range toks {
		if tok.kind == editor.TokenComment {
			t.Errorf("Tcl # after command arguments must not be comment: %+v", toks)
		}
	}

	// Numbers, modifiers, operators and word characters.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"set x -42", "-42", editor.TokenNumber},
		{"set x +12", "+", editor.TokenOperator}, // only '-' enters NUMBER/MODIFIER in LexTCL
		{"set x +12", "12", editor.TokenNumber},
		{"set x 1e+5", "1e+5", editor.TokenNumber},
		{"set x 0x10", "0", editor.TokenNumber},
		{"set x 0x10", "x10", editor.TokenProperty},
		{"set x -foo", "-foo", editor.TokenMeta}, // MODIFIER
		{"set x a+b", "+", editor.TokenOperator},
		{"set x = 1", "=", editor.TokenOperator},
		{"set x #ff", "#ff", editor.TokenNumber}, // '#' + hex digit after space/operator
		{"set x a.b", "a.b", editor.TokenProperty},
		{"set x a::b", "a::b", editor.TokenProperty},
	} {
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Tcl %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, "set x ;", 0)
	for _, tok := range toks {
		if strings.Contains(tok.text, ";") && tok.kind == editor.TokenOperator {
			t.Errorf("Tcl ';' sets command-expected but stays DEFAULT: %+v", toks)
		}
	}

	// Fold-comment level: a comment line at brace level 0 raises commentLevel
	// and currentLevel; the next non-comment line with visible chars clears it.
	_, st := tokenizeLine(t, lang, "# c", 0)
	_, _, _, commentLevel, _, level := tclDecodeState(st)
	if !commentLevel || level != 1 {
		t.Errorf("Tcl state after comment line: commentLevel=%v level=%d, want true/1", commentLevel, level)
	}
	_, st = tokenizeLine(t, lang, "set x 1", st)
	_, _, _, commentLevel, _, level = tclDecodeState(st)
	if commentLevel || level != 0 {
		t.Errorf("Tcl state after code line: commentLevel=%v level=%d, want false/0", commentLevel, level)
	}

	// Style id mapping and BowPad print colors.
	kindCases := map[int]editor.TokenKind{
		tclDefault:      editor.TokenText,
		tclExpand:       editor.TokenText,
		tclComment:      editor.TokenComment,
		tclCommentLine:  editor.TokenComment,
		tclCommentBox:   editor.TokenComment,
		tclBlockComment: editor.TokenComment,
		tclNumber:       editor.TokenNumber,
		tclWordInQuote:  editor.TokenString,
		tclInQuote:      editor.TokenString,
		tclSubstitution: editor.TokenString,
		tclSubBrace:     editor.TokenString,
		tclOperator:     editor.TokenOperator,
		tclIdentifier:   editor.TokenProperty,
		tclModifier:     editor.TokenMeta,
		tclWord:         editor.TokenKeyword,
		tclWord2:        editor.TokenFunction,
		tclWord3:        editor.TokenType,
		tclWord4:        editor.TokenConstant,
		tclWord5:        editor.TokenConstant,
		tclWord6:        editor.TokenConstant,
		tclWord7:        editor.TokenConstant,
		tclWord8:        editor.TokenConstant,
	}
	for style, want := range kindCases {
		if got := tclKindForStyle(style); got != want {
			t.Errorf("tclKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("Tcl")
	for _, c := range []struct {
		kind editor.TokenKind
		col  uint32
		bold bool
	}{
		{editor.TokenText, 0x000000, false},
		{editor.TokenComment, 0x008000, false},
		{editor.TokenNumber, 0xff8000, false},
		{editor.TokenString, 0x808080, false},
		{editor.TokenOperator, 0x000080, true},
		{editor.TokenProperty, 0x0000ff, false},
		{editor.TokenMeta, 0x804000, false},
		{editor.TokenKeyword, 0x0000ff, true},
		{editor.TokenFunction, 0x0000b0, true},
		{editor.TokenType, 0x0000a0, true},
		{editor.TokenConstant, 0x000090, true},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold {
			t.Errorf("Tcl style %v = %+v (present %v), want color %06x bold %v", c.kind, st, ok, c.col, c.bold)
		}
	}
}
