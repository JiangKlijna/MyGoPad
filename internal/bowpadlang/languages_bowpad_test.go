package bowpadlang

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

type tokView struct {
	text string
	kind editor.TokenKind
}

func tokenizeLine(t *testing.T, lang *editor.Language, line string, state uint64) ([]tokView, uint64) {
	t.Helper()
	if lang == nil || lang.Tokenizer == nil {
		t.Fatalf("language %v has no tokenizer", lang)
	}
	toks, next := lang.Tokenizer.Tokenize(line, state, nil)
	var out []tokView
	prev := 0
	for _, tok := range toks {
		if tok.End <= prev || tok.End > len(line) {
			t.Fatalf("%s token end %d invalid after %d for %q", lang.Name, tok.End, prev, line)
		}
		out = append(out, tokView{text: line[prev:tok.End], kind: tok.Kind})
		prev = tok.End
	}
	if prev != len(line) && line != "" {
		t.Fatalf("%s tokens cover %d of %d bytes for %q", lang.Name, prev, len(line), line)
	}
	return out, next
}

func hasTokenKind(toks []tokView, text string, kind editor.TokenKind) bool {
	for _, tok := range toks {
		if tok.text == text && tok.kind == kind {
			return true
		}
	}
	return false
}

func tokenKindOf(toks []tokView, text string) (editor.TokenKind, bool) {
	for _, tok := range toks {
		if tok.text == text {
			return tok.kind, true
		}
	}
	return 0, false
}

func TestBowPadExtraLanguageRegistrationAndTokens(t *testing.T) {
	for _, tc := range []struct{ file, name string }{
		{"script.ahk", "AutoHotkey"},
		{"doc.adoc", "AsciiDoc"},
		{"data.csv", "CSV"},
		{"app.log", "Log"},
		{"messages.po", "PO"},
		{"notes.t2t", "Txt2Tags"},
		{"script.reb", "Rebol"},
		{"model.st", "Smalltalk"},
	} {
		lang := languageForFile(tc.file, "")
		if lang == nil || lang.Name != tc.name {
			t.Errorf("languageForFile(%q) = %v, want %q", tc.file, lang, tc.name)
		}
	}
}

func TestBowPadCSVLogPOLanguages(t *testing.T) {
	// CSV: direct port of BowPad's custom LexCSV. The first line with a strict
	// majority of ';', ',' or '\t' picks the document delimiter; delimiters are
	// Delimiter (default text), columns cycle Col0..Col9, quotes have no special
	// meaning, and each line restarts at Col0.
	csv := languageForFile("data.csv", "")
	toks, next := tokenizeLine(t, csv, `a,"b,c",d`, 0)
	if next != 2 {
		t.Errorf("CSV state = %d, want 2 (',' chosen)", next)
	}
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"a", editor.TokenVariable},  // Col0
		{",", editor.TokenText},      // Delimiter
		{`"b`, editor.TokenProperty}, // Col1: quote is ordinary text
		{`c"`, editor.TokenEscape},   // Col2
		{"d", editor.TokenRegexp},    // Col3
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("CSV token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, next = tokenizeLine(t, csv, `a;b;c`, 0)
	if next != 1 {
		t.Errorf("CSV semicolon state = %d, want 1", next)
	}
	if !hasTokenKind(toks, "a", editor.TokenVariable) || !hasTokenKind(toks, "b", editor.TokenProperty) || !hasTokenKind(toks, "c", editor.TokenEscape) {
		t.Errorf("CSV semicolon tokens = %+v", toks)
	}
	toks, next = tokenizeLine(t, csv, "a\tb", 0)
	if next != 3 || !hasTokenKind(toks, "a", editor.TokenVariable) || !hasTokenKind(toks, "b", editor.TokenProperty) {
		t.Errorf("CSV tab tokens = %+v state = %d, want state 3", toks, next)
	}
	// No strict majority leaves the delimiter open and the whole line Col0.
	toks, next = tokenizeLine(t, csv, `a,b;c`, 0)
	if next != 0 || len(toks) != 1 || toks[0].kind != editor.TokenVariable {
		t.Errorf("CSV ambiguous line tokens = %+v state = %d, want single Col0 token and state 0", toks, next)
	}
	toks, next = tokenizeLine(t, csv, `x,y`, next)
	if next != 2 || !hasTokenKind(toks, "y", editor.TokenProperty) {
		t.Errorf("CSV delimiter chosen on later line = %+v state = %d, want comma chosen", toks, next)
	}
	// A chosen delimiter never changes; other separators are ordinary field text.
	toks, next = tokenizeLine(t, csv, `a;b`, next)
	if next != 2 || len(toks) != 1 || toks[0].kind != editor.TokenVariable {
		t.Errorf("CSV chosen delimiter not sticky: %+v state = %d", toks, next)
	}
	// Leading and repeated delimiters advance columns even for empty fields.
	toks, _ = tokenizeLine(t, csv, `,a,,b`, 2)
	if len(toks) == 0 || toks[0].kind != editor.TokenText {
		t.Errorf("CSV leading delimiter tokens = %+v, want first token Delimiter", toks)
	}
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"a", editor.TokenProperty}, // Col1
		{"b", editor.TokenRegexp},   // Col3
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("CSV empty-field token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, next = tokenizeLine(t, csv, `0,1,2,3,4,5,6,7,8,9,10`, 0)
	if next != 2 || !hasTokenKind(toks, "10", editor.TokenVariable) {
		t.Errorf("CSV column 10 did not wrap to Col0: %+v state = %d", toks, next)
	}
	toks, next = tokenizeLine(t, csv, `"open`, 2)
	if next != 2 || len(toks) != 1 || toks[0].kind != editor.TokenVariable {
		t.Errorf("CSV quote line tokens = %+v state = %d, want Col0 and preserved state", toks, next)
	}
	toks, next = tokenizeLine(t, csv, ``, next)
	if next != 2 || len(toks) != 0 {
		t.Errorf("CSV empty line tokens = %+v state = %d, want no tokens and preserved state", toks, next)
	}
	csvStyles := bowPadLanguageOverrides("CSV")
	if st := csvStyles[editor.TokenVariable]; st.Color != 0x800000 {
		t.Errorf("CSV Col0 style = %+v, want #800000", st)
	}
	if st := csvStyles[editor.TokenCode]; st.Color != 0x404040 {
		t.Errorf("CSV Col9 style = %+v, want #404040", st)
	}

	// Log: date/time, block, string and number categories; WARN/ERROR lines
	// use background-carrying kinds matching BowPad's #FFFFC0 / #FFC0C0.
	lg := languageForFile("app.log", "")
	toks, _ = tokenizeLine(t, lg, `2024-01-02 12:30:45 [main] value=42 "ok"`, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"2024-01-02 12:30:45 ", editor.TokenMeta}, // Date includes the trailing space
		{"[main]", editor.TokenComment},
		{"42", editor.TokenNumber},
		{`"ok"`, editor.TokenString},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Log token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, lg, `WARN 12:00:00 [x] bad 7 "s"`, 0)
	if !hasTokenKind(toks, "[x]", editor.TokenEmphasis) || !hasTokenKind(toks, "7", editor.TokenLink) || !hasTokenKind(toks, `"s"`, editor.TokenStrong) {
		t.Errorf("WARN log tokens = %+v, want warn-level kinds", toks)
	}
	toks, _ = tokenizeLine(t, lg, `ERROR 01/02/2024 failed`, 0)
	if !hasTokenKind(toks, "ERROR ", editor.TokenVariable) || !hasTokenKind(toks, "01", editor.TokenRegexp) || !hasTokenKind(toks, "2024", editor.TokenRegexp) {
		t.Errorf("ERROR log tokens = %+v, want error-level kinds", toks)
	}
	logStyles := bowPadLanguageOverrides("Log")
	if st := logStyles[editor.TokenInserted]; st.Color != 0x000000 || st.Background != 0xffffc0 {
		t.Errorf("WARN default style = %+v, want black on #ffffc0", st)
	}
	if st := logStyles[editor.TokenVariable]; st.Color != 0x000000 || st.Background != 0xffc0c0 {
		t.Errorf("ERROR default style = %+v, want black on #ffc0c0", st)
	}
	ranges := tokenBackgroundRanges("WARN bad\nERROR bad\n", lg, defaultSettings())
	if len(ranges) == 0 {
		t.Fatalf("Log editor token backgrounds is empty")
	}
	hasWarn, hasErr := false, false
	for _, r := range ranges {
		if r.Color == rgbStyleColor(0xffffc0) {
			hasWarn = true
		}
		if r.Color == rgbStyleColor(0xffc0c0) {
			hasErr = true
		}
	}
	if !hasWarn || !hasErr {
		t.Errorf("Log editor token backgrounds = %+v, want warn #ffffc0 and error #ffc0c0", ranges)
	}

	// PO: directives, continuation text, fuzzy flag and comments.
	po := languageForFile("messages.po", "")
	toks, _ = tokenizeLine(t, po, `# translator`, 0)
	if !hasTokenKind(toks, "# translator", editor.TokenComment) {
		t.Errorf("PO comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, po, `#, fuzzy`, 0)
	if !hasTokenKind(toks, "#, fuzzy", editor.TokenStrong) {
		t.Errorf("PO fuzzy tokens = %+v", toks)
	}
	toks, state := tokenizeLine(t, po, `msgid "Hello"`, 0)
	if !hasTokenKind(toks, "msgid", editor.TokenKeyword) || !hasTokenKind(toks, `"Hello"`, editor.TokenVariable) || state != poMsgIDText {
		t.Errorf("PO msgid tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, po, `" world"`, state)
	if !hasTokenKind(toks, `" world"`, editor.TokenVariable) || state != poMsgIDText {
		t.Errorf("PO msgid continuation tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, po, `msgstr[0] "x"`, 0)
	if !hasTokenKind(toks, "msgstr[0]", editor.TokenFunction) || !hasTokenKind(toks, `"x"`, editor.TokenEscape) || state != poMsgStrText {
		t.Errorf("PO msgstr tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, po, `msgctxt "menu"`, 0)
	if !hasTokenKind(toks, "msgctxt", editor.TokenType) || !hasTokenKind(toks, `"menu"`, editor.TokenProperty) || state != poMsgCtxtText {
		t.Errorf("PO msgctxt tokens = %+v state = %d", toks, state)
	}
	poStyles := bowPadLanguageOverrides("PO")
	if st := poStyles[editor.TokenKeyword]; st.Color != 0x000080 || !st.Bold {
		t.Errorf("PO msgid style = %+v, want #000080 bold", st)
	}
	if st := poStyles[editor.TokenFunction]; st.Color != 0x000040 || !st.Bold {
		t.Errorf("PO msgstr style = %+v, want #000040 bold", st)
	}
	if st := poStyles[editor.TokenType]; st.Color != 0x800000 || !st.Bold {
		t.Errorf("PO msgctxt style = %+v, want #800000 bold", st)
	}
}

func TestBowPadAsciiDocAndTxt2Tags(t *testing.T) {
	adoc := languageForFile("doc.adoc", "")
	for _, tc := range []struct {
		line string
		kind editor.TokenKind
	}{
		{"= Title", editor.TokenHeading},
		{"=== Sub", editor.TokenInserted},
		{"==== Deep", editor.TokenDeleted},
		{"> quote", editor.TokenProperty},
		{":name: value", editor.TokenAttribute},
		{"include::file[]", editor.TokenMeta},
		{"// comment", editor.TokenComment},
	} {
		toks, _ := tokenizeLine(t, adoc, tc.line, 0)
		if len(toks) != 1 || toks[0].kind != tc.kind || toks[0].text != tc.line {
			t.Errorf("AsciiDoc %q tokens = %+v, want single %v", tc.line, toks, tc.kind)
		}
	}
	toks, _ := tokenizeLine(t, adoc, "* item **bold** _em_ `code` https://x", 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"* ", editor.TokenPunctuation},
		{"**bold**", editor.TokenStrong},
		{"_em_", editor.TokenEmphasis},
		{"`code`", editor.TokenCode},
		{"https://x", editor.TokenLink},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("AsciiDoc inline token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, state := tokenizeLine(t, adoc, "----", 0)
	if state != 1 || len(toks) != 1 || toks[0].kind != editor.TokenMeta {
		t.Errorf("AsciiDoc listing open tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, adoc, "code line", state)
	if state != 1 || len(toks) != 1 || toks[0].kind != editor.TokenCode {
		t.Errorf("AsciiDoc listing body tokens = %+v state = %d", toks, state)
	}
	_, state = tokenizeLine(t, adoc, "----", state)
	if state != 0 {
		t.Errorf("AsciiDoc listing close state = %d, want 0", state)
	}
	_, state = tokenizeLine(t, adoc, "....", 0)
	if state != 2 {
		t.Errorf("AsciiDoc literal open state = %d, want 2", state)
	}
	toks, state = tokenizeLine(t, adoc, "literal", state)
	if state != 2 || len(toks) != 1 || toks[0].kind != editor.TokenString {
		t.Errorf("AsciiDoc literal body tokens = %+v state = %d", toks, state)
	}
	adocStyles := bowPadLanguageOverrides("AsciiDoc")
	if st := adocStyles[editor.TokenHeading]; st.Color != 0xe20700 || !st.Bold {
		t.Errorf("AsciiDoc heading style = %+v, want #e20700 bold", st)
	}
	if st := adocStyles[editor.TokenPunctuation]; st.Color != 0xe300ee {
		t.Errorf("AsciiDoc list style = %+v, want #e300ee", st)
	}
	if st := adocStyles[editor.TokenCode]; st.Color != 0x005f00 {
		t.Errorf("AsciiDoc code block style = %+v, want #005f00", st)
	}

	t2t := languageForFile("notes.t2t", "")
	for _, tc := range []struct {
		line string
		kind editor.TokenKind
	}{
		{"= Title", editor.TokenHeading},
		{"=== Sub", editor.TokenInserted},
		{"==== Deep", editor.TokenDeleted},
		{"--------------------", editor.TokenProperty},
		{"% comment", editor.TokenComment},
		{"%!options", editor.TokenMeta},
		{"%!postproc: x", editor.TokenEscape},
	} {
		toks, _ := tokenizeLine(t, t2t, tc.line, 0)
		if len(toks) != 1 || toks[0].kind != tc.kind || toks[0].text != tc.line {
			t.Errorf("Txt2Tags %q tokens = %+v, want single %v", tc.line, toks, tc.kind)
		}
	}
	toks, _ = tokenizeLine(t, t2t, "**bold** //em// --strike-- ``code`` [label https://x]", 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"**bold**", editor.TokenStrong},
		{"//em//", editor.TokenEmphasis},
		{"--strike--", editor.TokenVariable},
		{"``code``", editor.TokenCode},
		{"[label https://x]", editor.TokenLink},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Txt2Tags inline token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, t2t, "- item", 0)
	if !hasTokenKind(toks, "- ", editor.TokenPunctuation) {
		t.Errorf("Txt2Tags list tokens = %+v, want punctuation marker", toks)
	}
	toks, state = tokenizeLine(t, t2t, "```", 0)
	if state != 1 || len(toks) != 1 || toks[0].kind != editor.TokenMeta {
		t.Errorf("Txt2Tags code block open tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, t2t, "block code", state)
	if state != 1 || len(toks) != 1 || toks[0].kind != editor.TokenRegexp {
		t.Errorf("Txt2Tags code block body tokens = %+v state = %d", toks, state)
	}
	_, state = tokenizeLine(t, t2t, "```", state)
	if state != 0 {
		t.Errorf("Txt2Tags code block close state = %d, want 0", state)
	}
	t2tStyles := bowPadLanguageOverrides("Txt2Tags")
	if st := t2tStyles[editor.TokenProperty]; st.Color != 0xff901e {
		t.Errorf("Txt2Tags hrule style = %+v, want #ff901e", st)
	}
	if st := t2tStyles[editor.TokenEscape]; st.Color != 0xc05600 {
		t.Errorf("Txt2Tags postproc style = %+v, want #c05600", st)
	}
}

func TestBowPadRebolSmalltalkAutoHotkey(t *testing.T) {
	// Rebol literal styles. LexRebol starts in PREFACE until a REBOL []
	// header, so obtain the started/default state first.
	reb := languageForFile("script.reb", "")
	_, rebState := tokenizeLine(t, reb, "REBOL []", 0)
	toks, _ := tokenizeLine(t, reb, "; comment", rebState)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("Rebol comment tokens = %+v", toks)
	}
	line := `if action? string! foo: 1 1.2 1.2.3 1x2 #{FF} $1.00 #issue <tag> %file http://x 1-Jan-2020 "str" {braced}`
	toks, _ = tokenizeLine(t, reb, line, rebState)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"if", editor.TokenKeyword},
		{"action?", editor.TokenFunction},
		{"string!", editor.TokenType},
		{"foo", editor.TokenLink},
		{"1", editor.TokenNumber},
		{"1.2", editor.TokenNumber},
		{"1.2.3", editor.TokenProperty},
		{"1x2", editor.TokenVariable},
		{"#{FF}", editor.TokenEscape},
		{"$1.00", editor.TokenRegexp},
		{"#issue", editor.TokenMeta},
		{"<tag>", editor.TokenTag},
		{"%file", editor.TokenLink},
		{"http://x", editor.TokenLink},
		{"1-Jan-2020", editor.TokenStrong},
		{`"str"`, editor.TokenString},
		{"{braced}", editor.TokenString},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Rebol token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, state := tokenizeLine(t, reb, "{open", rebState)
	if state&31 != rebolBracedString || (state>>5)&0xff == 0 || len(toks) != 1 || toks[0].kind != editor.TokenString {
		t.Errorf("Rebol open braced string tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, reb, "close}", state)
	if state&31 != rebolDefault || len(toks) != 1 || toks[0].kind != editor.TokenString {
		t.Errorf("Rebol closed braced string tokens = %+v state = %d", toks, state)
	}
	rebStyles := bowPadLanguageOverrides("Rebol")
	if st := rebStyles[editor.TokenVariable]; st.Color != 0x005090 {
		t.Errorf("Rebol pair style = %+v, want #005090", st)
	}
	if st := rebStyles[editor.TokenEscape]; st.Color != 0xc000c0 {
		t.Errorf("Rebol binary style = %+v, want #c000c0", st)
	}
	if st := rebStyles[editor.TokenRegexp]; st.Color != 0x003070 {
		t.Errorf("Rebol money style = %+v, want #003070", st)
	}
	if st := rebStyles[editor.TokenKeyword]; st.Color != 0x0000ff || !st.Bold {
		t.Errorf("Rebol word style = %+v, want #0000ff bold", st)
	}

	// Smalltalk literal styles, keyword sends, assignment and multi-line
	// comments.
	st := languageForFile("model.st", "")
	line = `"comment" 'str' $a #symbol 42 := true false self super nil Foo at:put: +`
	toks, _ = tokenizeLine(t, st, line, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{`"comment"`, editor.TokenComment},
		{`'str'`, editor.TokenString},
		{"$a", editor.TokenEscape},
		{"#symbol", editor.TokenKeyword},
		{"42", editor.TokenNumber},
		{":=", editor.TokenStrong},
		{"true", editor.TokenFunction},
		{"false", editor.TokenFunction},
		{"self", editor.TokenType},
		{"super", editor.TokenConstant},
		{"nil", editor.TokenConstant},
		{"Foo", editor.TokenVariable},
		{"at:put:", editor.TokenLink},
		{"+", editor.TokenOperator},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Smalltalk token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, st, "// line comment", 0)
	if !hasTokenKind(toks, "//", editor.TokenOperator) || !hasTokenKind(toks, " line comment", editor.TokenText) {
		t.Errorf("Smalltalk // is a binary selector, not a comment: %+v", toks)
	}
	toks, state = tokenizeLine(t, st, `"open`, 0)
	if state&31 != stComment || len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("Smalltalk open comment tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, st, `close"`, state)
	if state != 0 || len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("Smalltalk closed comment tokens = %+v state = %d", toks, state)
	}
	stStyles := bowPadLanguageOverrides("Smalltalk")
	if st := stStyles[editor.TokenLink]; st.Color != 0x008000 {
		t.Errorf("Smalltalk keyword-send style = %+v, want #008000", st)
	}
	if st := stStyles[editor.TokenStrong]; st.Color != 0x000000 || !st.Bold {
		t.Errorf("Smalltalk assignment style = %+v, want #000000 bold", st)
	}
	if st := stStyles[editor.TokenVariable]; st.Color != 0x000000 || !st.Bold {
		t.Errorf("Smalltalk global style = %+v, want #000000 bold", st)
	}

	// AutoHotkey literal styles, keyword categories, labels, escapes and
	// block comments.
	ahk := languageForFile("script.ahk", "")
	toks, _ = tokenizeLine(t, ahk, "; comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("AHK line comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "#NoEnv", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenMeta {
		t.Errorf("AHK directive tokens = %+v, want TokenMeta", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "MyLabel:", 0)
	if len(toks) != 2 || !hasTokenKind(toks, "MyLabel", editor.TokenHeading) || !hasTokenKind(toks, ":", editor.TokenOperator) {
		t.Errorf("AHK label tokens = %+v, want MyLabel TokenHeading and ':' TokenOperator", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "Sleep, 1000", 0)
	if !hasTokenKind(toks, "Sleep", editor.TokenKeyword) || !hasTokenKind(toks, "1000", editor.TokenNumber) {
		t.Errorf("AHK control-flow tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "SendInput, abc", 0)
	if !hasTokenKind(toks, "SendInput", editor.TokenFunction) {
		t.Errorf("AHK command tokens = %+v, want SendInput as TokenFunction", toks)
	}
	toks, _ = tokenizeLine(t, ahk, `StrLen("x")`, 0)
	if !hasTokenKind(toks, "StrLen", editor.TokenType) {
		t.Errorf("AHK builtin function tokens = %+v, want StrLen as TokenType", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "A_ScriptName", 0)
	if !hasTokenKind(toks, "A_ScriptName", editor.TokenCode) {
		t.Errorf("AHK builtin variable tokens = %+v, want TokenCode", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "LButton", 0)
	if !hasTokenKind(toks, "LButton", editor.TokenInserted) {
		t.Errorf("AHK key token = %+v, want TokenInserted", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "ByRef", 0)
	if !hasTokenKind(toks, "ByRef", editor.TokenLink) {
		t.Errorf("AHK special parameter tokens = %+v, want TokenLink", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "x := 4 + 5", 0)
	if !hasTokenKind(toks, ":=", editor.TokenOperator) || !hasTokenKind(toks, "+", editor.TokenRegexp) || !hasTokenKind(toks, "x ", editor.TokenText) {
		t.Errorf("AHK expression tokens = %+v, want := SyntaxOperator, + ExpressionOperator, plain x default", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "x = 4 + 5", 0)
	if !hasTokenKind(toks, "=", editor.TokenRegexp) || !hasTokenKind(toks, "+", editor.TokenRegexp) {
		t.Errorf("AHK command-mode operator tokens = %+v, want ExpressionOperator kinds", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "%value%", 0)
	if !hasTokenKind(toks, "%", editor.TokenOperator) || !hasTokenKind(toks, "value", editor.TokenProperty) {
		t.Errorf("AHK dereference tokens = %+v, want %% SynOperator and value VarRef", toks)
	}
	toks, _ = tokenizeLine(t, ahk, "\"hello `n world\"", 0)
	if !hasTokenKind(toks, "`n", editor.TokenEscape) || !hasTokenKind(toks, " world\"", editor.TokenString) {
		t.Errorf("AHK string escape tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, ahk, "/* open", 0)
	if state&31 != ahkCommentBlock || len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("AHK block comment open tokens = %+v state = %d", toks, state)
	}
	// LexAHK only closes a block comment with "*/" at the start of a line
	// (after optional whitespace), so a later "*/" keeps the whole line comment.
	toks, state = tokenizeLine(t, ahk, "still */ x", state)
	if state&31 != ahkCommentBlock || len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("AHK block comment mid-line close tokens = %+v state = %d, want still comment block", toks, state)
	}
	toks, state = tokenizeLine(t, ahk, "  */ x", state)
	if state&31 != ahkDefault || !hasTokenKind(toks, "  */", editor.TokenComment) || !hasTokenKind(toks, " x", editor.TokenText) {
		t.Errorf("AHK block comment close tokens = %+v state = %d", toks, state)
	}
	ahkStyles := bowPadLanguageOverrides("AutoHotkey")
	if st := ahkStyles[editor.TokenProperty]; st.Background != 0xe4ffe4 || st.Color != 0xcf2f0f {
		t.Errorf("AHK dereference style = %+v, want #cf2f0f on #e4ffe4", st)
	}
	if st := ahkStyles[editor.TokenHeading]; st.Background != 0xffffa1 || st.Color != 0x000000 {
		t.Errorf("AHK label style = %+v, want black on #ffffa1", st)
	}
	if st := ahkStyles[editor.TokenCode]; st.Background != 0xf9f9ff || st.Color != 0xcf00cf || !st.Italic {
		t.Errorf("AHK builtin variable style = %+v, want #cf00cf italic on #f9f9ff", st)
	}
	if st := ahkStyles[editor.TokenKeyword]; st.Color != 0x880088 || !st.Bold {
		t.Errorf("AHK flow style = %+v, want #880088 bold", st)
	}
	if st := ahkStyles[editor.TokenType]; st.Color != 0x0f707f || !st.Italic {
		t.Errorf("AHK function style = %+v, want #0f707f italic", st)
	}
	ranges := tokenBackgroundRanges("MyLabel:\r\n", ahk, defaultSettings())
	foundLabelBG := false
	for _, r := range ranges {
		if r.Start == 0 && r.End == 7 && r.Color == rgbStyleColor(0xffffa1) {
			foundLabelBG = true
		}
	}
	if !foundLabelBG {
		t.Errorf("AHK editor label background ranges = %+v, want 0..7 #ffffa1 (colon is SynOperator)", ranges)
	}
}

func TestBowPadMakefileIdeolAndSQLPlus(t *testing.T) {
	// Makefile: direct port of Lexilla LexMake.cxx. IDEOL (black on #FFF0F0)
	// is only for an unclosed $(... reference at line end, not generic values.
	mkFile := languageForFile("Makefile", "")
	if mkFile == nil || mkFile.Name != "Makefile" {
		t.Fatalf("Makefile lookup = %v", mkFile)
	}
	if mkTok := languageByToken("makefile"); mkTok == nil || mkTok.Tokenizer == nil {
		t.Fatalf("languageByToken(makefile) = %v", mkTok)
	}
	toks, _ := tokenizeLine(t, mkFile, "VAR = value", 0)
	if !hasTokenKind(toks, "VAR", editor.TokenKeyword) || !hasTokenKind(toks, "=", editor.TokenOperator) ||
		!hasTokenKind(toks, " value", editor.TokenText) {
		t.Errorf("Makefile assignment tokens = %+v", toks)
	}
	if hasTokenKind(toks, "value", editor.TokenRegexp) {
		t.Errorf("Makefile assignment wrongly marks value IDEOL: %+v", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "all:", 0)
	if !hasTokenKind(toks, "all", editor.TokenProperty) || !hasTokenKind(toks, ":", editor.TokenOperator) {
		t.Errorf("Makefile target tokens = %+v, want all as TokenProperty and ':' Operator", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "VAR = value   ", 0)
	if !hasTokenKind(toks, " value   ", editor.TokenText) || hasTokenKind(toks, "value", editor.TokenRegexp) {
		t.Errorf("Makefile trailing-space tokens = %+v, want plain trailing value", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "VAR = $(value", 0)
	if !hasTokenKind(toks, "$(value", editor.TokenRegexp) || !hasTokenKind(toks, "VAR", editor.TokenKeyword) {
		t.Errorf("Makefile unclosed variable tokens = %+v, want $(value as IDEOL", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "VAR = $(value)   ", 0)
	if !hasTokenKind(toks, "$(value)", editor.TokenKeyword) || !hasTokenKind(toks, "   ", editor.TokenText) {
		t.Errorf("Makefile closed variable tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "VAR := value", 0)
	if !hasTokenKind(toks, "VAR", editor.TokenKeyword) || !hasTokenKind(toks, ":=", editor.TokenOperator) {
		t.Errorf("Makefile immediate assignment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "all: dep # note", 0)
	if !hasTokenKind(toks, "all", editor.TokenProperty) || !hasTokenKind(toks, "# note", editor.TokenComment) {
		t.Errorf("Makefile inline comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "!include foo", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenMeta {
		t.Errorf("Makefile ! preprocessor tokens = %+v, want entire line TokenMeta", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "\techo hi # not comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText {
		t.Errorf("Makefile command line tokens = %+v, want no inline comment/target styling", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "\t# comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("Makefile tab then # tokens = %+v, want initial comment branch", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, "X = $(foo $(bar)) tail", 0)
	if !hasTokenKind(toks, "$(foo $(bar))", editor.TokenKeyword) || !hasTokenKind(toks, " tail", editor.TokenText) {
		t.Errorf("Makefile nested variable tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, mkFile, `X = foo \# bar`, 0)
	if hasTokenKind(toks, `# bar`, editor.TokenComment) {
		t.Errorf("Makefile backslash-escaped # wrongly started comment: %+v", toks)
	}
	mkStyles := bowPadLanguageOverrides("Makefile")
	if st := mkStyles[editor.TokenRegexp]; st.Color != 0x000000 || st.Background != 0xfff0f0 {
		t.Errorf("Makefile IDEOL style = %+v, want #000000 on #fff0f0", st)
	}
	if st := mkStyles[editor.TokenProperty]; st.Color != 0xff0000 {
		t.Errorf("Makefile target style = %+v, want #ff0000", st)
	}
	ranges := tokenBackgroundRanges("VAR = $(value\n", mkFile, defaultSettings())
	foundIDEOL := false
	for _, r := range ranges {
		if r.Color == rgbStyleColor(0xfff0f0) && r.Start == 6 && r.End == 13 {
			foundIDEOL = true
		}
	}
	if !foundIDEOL {
		t.Errorf("Makefile IDEOL editor backgrounds = %+v, want 6..13 #fff0f0", ranges)
	}

	// SQL wrapper: SQL*Plus command lines get dedicated kinds/colors while
	// ordinary SQL keeps the built-in lexer.
	sql := languageForFile("query.sql", "")
	if sql == nil || sql.Name != "SQL" || sql.Tokenizer == nil {
		t.Fatalf("SQL lookup = %v", sql)
	}
	if sqlTok := languageByToken("sql"); sqlTok == nil || sqlTok.Tokenizer == nil {
		t.Fatalf("languageByToken(sql) = %v", sqlTok)
	}
	toks, _ = tokenizeLine(t, sql, "SELECT 1 FROM dual", 0)
	if !hasTokenKind(toks, "SELECT", editor.TokenKeyword) {
		t.Errorf("SQL select tokens = %+v, want SELECT as Keyword", toks)
	}
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"PROMPT hello", "PROMPT hello", editor.TokenLink},
		{"REM a comment", "REM a comment", editor.TokenComment},
		{"SET SERVEROUTPUT ON", "SET SERVEROUTPUT ON", editor.TokenMeta},
		{"@@script.sql", "@@script.sql", editor.TokenLink},
		{"  PROMPT indented", "PROMPT indented", editor.TokenLink},
	} {
		toks, _ = tokenizeLine(t, sql, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("SQL*Plus %q tokens = %+v, want %q as %v", tc.line, toks, tc.text, tc.kind)
		}
	}
	toks, _ = tokenizeLine(t, sql, "SETTING = 1", 0)
	if len(toks) == 1 && toks[0].kind == editor.TokenMeta {
		t.Errorf("SQL*Plus misclassified SETTING prefix as command: %+v", toks)
	}
	sqlStyles := bowPadLanguageOverrides("SQL")
	if st := sqlStyles[editor.TokenMeta]; st.Color != 0x804000 {
		t.Errorf("SQL*Plus command style = %+v, want #804000", st)
	}
	if st := sqlStyles[editor.TokenLink]; st.Color != 0x008000 {
		t.Errorf("SQL*Plus prompt style = %+v, want #008000", st)
	}
	toks, _ = tokenizeLine(t, sql, "PROMPT hi", 0)
	ranges = tokenBackgroundRanges("PROMPT hi\n", sql, defaultSettings())
	if len(toks) == 0 || len(ranges) != 0 {
		t.Errorf("SQL*Plus plain prompt should have no background ranges, got %+v", ranges)
	}
}

func TestBowPadMoreLanguageTokens(t *testing.T) {
	for _, tc := range []struct{ file, name string }{
		{"run.lot", "MPT Log"},
		{"words.forth", "Forth"},
		{"music.orc", "CSound"},
		{"script.avs", "AviSynth"},
		{"firmware.hex", "HEX Intel"},
		{"firmware.srec", "HEX S-Record"},
		{"pic.mp", "MetaPost"},
		{"query.ecl", "ECL"},
		{"module.mod", "Modula"},
		{"firmware.tek", "HEX Tektronix"},
		{"snip.snippets", "Snippets"},
		{"build.err", "Errorlist"},
		{"program.sml", "OCaml"},
	} {
		lang := languageForFile(tc.file, "")
		if lang == nil || lang.Name != tc.name {
			t.Errorf("languageForFile(%q) = %v, want %q", tc.file, lang, tc.name)
		}
	}

	// MPT Log line styles.
	lot := languageForFile("run.lot", "")
	for _, tc := range []struct {
		line string
		kind editor.TokenKind
	}{
		{"[header]", editor.TokenMeta},
		{"BREAK something", editor.TokenInserted},
		{"SET x=1", editor.TokenCode},
		{"PASS ok", editor.TokenLink},
		{"FAIL bad", editor.TokenInvalid},
		{"ABORT bad", editor.TokenInvalid},
		{"plain line", editor.TokenText},
	} {
		toks, _ := tokenizeLine(t, lot, tc.line, 0)
		if len(toks) != 1 || toks[0].kind != tc.kind || toks[0].text != tc.line {
			t.Errorf("MPT Log %q tokens = %+v, want single %v", tc.line, toks, tc.kind)
		}
	}
	lotStyles := bowPadLanguageOverrides("MPT Log")
	if st := lotStyles[editor.TokenCode]; st.Color != 0xffffff || st.Background != 0x0000ff || !st.Bold {
		t.Errorf("MPT Log SET style = %+v, want white on #0000ff bold", st)
	}
	if st := lotStyles[editor.TokenInserted]; st.Background != 0xffff00 || st.Color != 0x000000 {
		t.Errorf("MPT Log BREAK style = %+v, want black on #ffff00", st)
	}
	ranges := tokenBackgroundRanges("SET x=1\r\n", lot, defaultSettings())
	if len(ranges) == 0 || ranges[0].Color != rgbStyleColor(0x0000ff) {
		t.Errorf("MPT Log SET editor background ranges = %+v, want #0000ff", ranges)
	}

	// Forth comments, definitions, control/pre-words, numbers, strings, chars.
	forth := languageForFile("words.forth", "")
	toks, _ := tokenizeLine(t, forth, `\ line comment`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("Forth backslash comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, forth, `( block ) 1`, 0)
	if !hasTokenKind(toks, "( block )", editor.TokenComment) || !hasTokenKind(toks, "1", editor.TokenNumber) {
		t.Errorf("Forth paren comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, forth, `: square dup * ;`, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{": square", editor.TokenFunction}, // LexForth styles ':' and the defined word as one DEFWORD
		{"dup", editor.TokenKeyword},
		{"*", editor.TokenKeyword},
		{";", editor.TokenFunction},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Forth definition token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, forth, `if 10 0 do loop then`, 0)
	for _, w := range []string{"if", "do", "loop", "then"} {
		if !hasTokenKind(toks, w, editor.TokenMeta) {
			t.Errorf("Forth control word %q missing/incorrect in %+v", w, toks)
		}
	}
	if !hasTokenKind(toks, "10", editor.TokenNumber) {
		t.Errorf("Forth number missing in %+v", toks)
	}
	toks, _ = tokenizeLine(t, forth, `variable counter $FF #10 %101 1.5 -3 'A' s" hello" { 1.0 }`, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"variable", editor.TokenFunction}, // Keywords3 -> DEFWORD
		{"counter", editor.TokenKeyword},   // IDENTIFIER $(KEYWORDS)
		{"$FF", editor.TokenNumber},
		{"#10", editor.TokenKeyword}, // '#' is a Forth word-start, not a prefix here
		{"%101", editor.TokenNumber},
		{"1.5", editor.TokenNumber},
		{"-3", editor.TokenNumber},
		{"'A'", editor.TokenKeyword},
		{`s" hello"`, editor.TokenString},
		{"{ 1.0 }", editor.TokenEscape}, // LOCALE
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Forth token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	forthStyles := bowPadLanguageOverrides("Forth")
	if st := forthStyles[editor.TokenEscape]; st.Color != 0x0000cc {
		t.Errorf("Forth locale style = %+v, want #0000cc", st)
	}
	if st := forthStyles[editor.TokenFunction]; st.Color != 0x0000b0 || !st.Bold {
		t.Errorf("Forth defword style = %+v, want #0000b0 bold", st)
	}

	// CSound comments, header/opcode words, rate/global/parameter variables and
	// unterminated strings.
	cs := languageForFile("music.orc", "")
	toks, _ = tokenizeLine(t, cs, "; comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("CSound comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, cs, "sr = 44100", 0)
	if !hasTokenKind(toks, "sr", editor.TokenMeta) || !hasTokenKind(toks, "=", editor.TokenOperator) || !hasTokenKind(toks, "44100", editor.TokenNumber) {
		t.Errorf("CSound header tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, cs, "kamp oscil 0.5, 440, 1", 0)
	if !hasTokenKind(toks, "kamp", editor.TokenProperty) || !hasTokenKind(toks, "oscil", editor.TokenKeyword) {
		t.Errorf("CSound opcode tokens = %+v, want kamp rate var and oscil opcode", toks)
	}
	toks, _ = tokenizeLine(t, cs, "p1 giGlobal outs", 0)
	if !hasTokenKind(toks, "p1", editor.TokenEscape) || !hasTokenKind(toks, "giGlobal", editor.TokenStrong) || !hasTokenKind(toks, "outs", editor.TokenKeyword) {
		t.Errorf("CSound parameter/global tokens = %+v", toks)
	}
	// LexCsound has no string or block-comment states: quotes and '/' '*' are
	// plain default/operator characters and identifiers are still classified.
	toks, state := tokenizeLine(t, cs, `"unterminated`, 0)
	if !hasTokenKind(toks, `"`, editor.TokenText) || !hasTokenKind(toks, "unterminated", editor.TokenLink) || state != 0 {
		t.Errorf("CSound quote tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, cs, "/* open", 0)
	if state != 0 || !hasTokenKind(toks, "/*", editor.TokenOperator) || !hasTokenKind(toks, "open", editor.TokenLink) {
		t.Errorf("CSound /* tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, cs, "close */ out", state)
	if state != 0 || !hasTokenKind(toks, "close", editor.TokenLink) || !hasTokenKind(toks, "*/", editor.TokenOperator) ||
		!hasTokenKind(toks, "out", editor.TokenKeyword) {
		t.Errorf("CSound */ tokens = %+v state = %d", toks, state)
	}
	csStyles := bowPadLanguageOverrides("CSound")
	if st := csStyles[editor.TokenProperty]; st.Color != 0x660099 {
		t.Errorf("CSound rate var style = %+v, want #660099", st)
	}
	if st := csStyles[editor.TokenMeta]; st.Color != 0xcc2200 {
		t.Errorf("CSound header style = %+v, want #cc2200", st)
	}

	// Intel HEX: record start, byte count, address, record type, data, checksum.
	ih := languageForFile("firmware.hex", "")
	hexLine := ":10010000214601360121470136007EFE09D2190140"
	toks, _ = tokenizeLine(t, ih, hexLine, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{":", editor.TokenText},
		{"10", editor.TokenProperty},
		{"0100", editor.TokenLink},
		{"00", editor.TokenMeta},
		{"214601360121470136007EFE09D21901", editor.TokenStrong},
		{"40", editor.TokenCode},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("IHEX token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, ih, ":00000001FF", 0)
	if !hasTokenKind(toks, "0000", editor.TokenEscape) || !hasTokenKind(toks, "FF", editor.TokenCode) {
		t.Errorf("IHEX EOF tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, ih, ":00000006FA", 0)
	if !hasTokenKind(toks, "06", editor.TokenRegexp) {
		t.Errorf("IHEX unknown record type tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, ih, "garbage", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenEmphasis {
		t.Errorf("IHEX garbage tokens = %+v", toks)
	}
	ihStyles := bowPadLanguageOverrides("HEX Intel")
	if st := ihStyles[editor.TokenProperty]; st.Color != 0x808000 {
		t.Errorf("IHEX byte-count style = %+v, want #808000", st)
	}
	if st := ihStyles[editor.TokenStrong]; st.Color != 0x000000 || !st.Bold {
		t.Errorf("IHEX data style = %+v, want #000000 bold", st)
	}

	// Motorola S-Record: record start/type, byte count, address (length by
	// type), data and checksum.
	srec := languageForFile("firmware.srec", "")
	sLine := "S1130000285F245F2212226A000424290008237C2A"
	toks, _ = tokenizeLine(t, srec, sLine, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"S", editor.TokenText},
		{"1", editor.TokenMeta},
		{"13", editor.TokenProperty},
		{"0000", editor.TokenLink},
		{"285F245F2212226A000424290008237C", editor.TokenStrong},
		{"2A", editor.TokenCode},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("S-Record token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, srec, "S5030002FA", 0)
	if !hasTokenKind(toks, "5", editor.TokenMeta) || !hasTokenKind(toks, "0002", editor.TokenEscape) {
		t.Errorf("S-Record record-count tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, srec, "S4130000ABCD", 0)
	if !hasTokenKind(toks, "4", editor.TokenRegexp) {
		t.Errorf("S-Record unknown type tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, srec, "nope", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenEmphasis {
		t.Errorf("S-Record garbage tokens = %+v", toks)
	}
	srecStyles := bowPadLanguageOverrides("HEX S-Record")
	if st := srecStyles[editor.TokenCode]; st.Color != 0x00c000 {
		t.Errorf("S-Record checksum style = %+v, want #00c000", st)
	}

	// AviSynth comments, triple strings, filters, plugins, functions, clip
	// properties, keywords and user functions.
	avs := languageForFile("script.avs", "")
	toks, _ = tokenizeLine(t, avs, "# comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("AVS comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, avs, `function Foo(clip c) { LoadPlugin("x.dll") return c.width }`, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"function", editor.TokenKeyword},
		{"Foo", editor.TokenStrong},
		{"clip", editor.TokenKeyword},
		{"LoadPlugin", editor.TokenType},
		{`"x.dll"`, editor.TokenString},
		{"return", editor.TokenKeyword},
		{"c", editor.TokenVariable},
		{".width", editor.TokenProperty},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("AVS token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, avs, `AviSource("clip.avi").BicubicResize(640, 480)`, 0)
	if !hasTokenKind(toks, "AviSource", editor.TokenFunction) || !hasTokenKind(toks, "BicubicResize", editor.TokenFunction) {
		t.Errorf("AVS filter tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, avs, `"""triple`, 0)
	if state&2 == 0 || len(toks) != 1 || toks[0].kind != editor.TokenString {
		t.Errorf("AVS triple string open tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, avs, `next"""`, state)
	if state != 0 || len(toks) != 1 || toks[0].kind != editor.TokenString {
		t.Errorf("AVS triple string close tokens = %+v state = %d", toks, state)
	}
	toks, _ = tokenizeLine(t, avs, `x = Pow(2, 3)`, 0)
	if !hasTokenKind(toks, "Pow", editor.TokenInserted) || !hasTokenKind(toks, "=", editor.TokenOperator) || !hasTokenKind(toks, "2", editor.TokenNumber) {
		t.Errorf("AVS function/operator tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, avs, "/* open", 0)
	if state&1 == 0 || len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("AVS block comment open tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, avs, "close */ x", state)
	if state != 0 || !hasTokenKind(toks, "close */", editor.TokenComment) || !hasTokenKind(toks, "x", editor.TokenVariable) {
		t.Errorf("AVS block comment close tokens = %+v state = %d", toks, state)
	}
	avsStyles := bowPadLanguageOverrides("AviSynth")
	if st := avsStyles[editor.TokenFunction]; st.Color != 0x000080 || !st.Bold {
		t.Errorf("AVS filter style = %+v, want #000080 bold", st)
	}
	if st := avsStyles[editor.TokenType]; st.Color != 0x0080c0 || !st.Bold {
		t.Errorf("AVS plugin style = %+v, want #0080c0 bold", st)
	}
	if st := avsStyles[editor.TokenProperty]; st.Color != 0x000080 || st.Bold {
		t.Errorf("AVS clip property style = %+v, want #000080 not bold", st)
	}

	// MetaPost comments, keywords, strings, math symbols, groups, specials and
	// verbatimtex blocks.
	mp := languageForFile("pic.mp", "")
	toks, _ = tokenizeLine(t, mp, "% comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("MetaPost comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, mp, `draw fullcircle scaled 10 withcolor red`, 0)
	if !hasTokenKind(toks, "draw", editor.TokenKeyword) || !hasTokenKind(toks, "scaled", editor.TokenKeyword) || !hasTokenKind(toks, "10", editor.TokenNumber) {
		t.Errorf("MetaPost command tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, mp, `x := $a+b$; {group} "text" \macro`, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{":=", editor.TokenOperator},
		{"$a+b$", editor.TokenVariable},
		{"{group}", editor.TokenProperty},
		{`"text"`, editor.TokenString},
		{`\macro`, editor.TokenMeta},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("MetaPost token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, state = tokenizeLine(t, mp, "verbatimtex", 0)
	if state&1 == 0 || len(toks) != 1 || toks[0].kind != editor.TokenEmphasis {
		t.Errorf("MetaPost verbatimtex open tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, mp, "raw stuff", state)
	if state&1 == 0 || len(toks) != 1 || toks[0].kind != editor.TokenEmphasis {
		t.Errorf("MetaPost verbatimtex body tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, mp, "etex draw", state)
	if state != 0 || !hasTokenKind(toks, "etex", editor.TokenEmphasis) || !hasTokenKind(toks, "draw", editor.TokenKeyword) {
		t.Errorf("MetaPost verbatimtex close tokens = %+v state = %d", toks, state)
	}
	mpStyles := bowPadLanguageOverrides("MetaPost")
	if st := mpStyles[editor.TokenKeyword]; st.Color != 0x0000ff || !st.Bold {
		t.Errorf("MetaPost command style = %+v, want #0000ff bold", st)
	}
	if st := mpStyles[editor.TokenEmphasis]; st.Color != 0x008000 || !st.Italic {
		t.Errorf("MetaPost extra style = %+v, want #008000 italic", st)
	}

	// ECL keywords/types, identifiers, UUIDs, preprocessor, string EOL and
	// diff line backgrounds.
	ecl := languageForFile("query.ecl", "")
	toks, _ = tokenizeLine(t, ecl, "IMPORT Std;", 0)
	if !hasTokenKind(toks, "IMPORT", editor.TokenKeyword) || !hasTokenKind(toks, "Std", editor.TokenLink) {
		t.Errorf("ECL import tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, ecl, "INTEGER x := 1; TRUE;", 0)
	if !hasTokenKind(toks, "INTEGER", editor.TokenFunction) || !hasTokenKind(toks, "x", editor.TokenLink) ||
		!hasTokenKind(toks, ":=", editor.TokenOperator) || !hasTokenKind(toks, "1", editor.TokenNumber) || !hasTokenKind(toks, "TRUE", editor.TokenType) {
		t.Errorf("ECL word tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, ecl, "// comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("ECL line comment tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, ecl, "/* open", 0)
	if state&1 == 0 || len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("ECL block comment open tokens = %+v state = %d", toks, state)
	}
	toks, state = tokenizeLine(t, ecl, "close */ x", state)
	if state != 0 || !hasTokenKind(toks, "close */", editor.TokenComment) || !hasTokenKind(toks, "x", editor.TokenLink) {
		t.Errorf("ECL block comment close tokens = %+v state = %d", toks, state)
	}
	toks, _ = tokenizeLine(t, ecl, "#IF (x)", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenMeta {
		t.Errorf("ECL preprocessor tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, ecl, "550e8400-e29b-41d4-a716-446655440000", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenRegexp {
		t.Errorf("ECL UUID tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, ecl, `'ok' 'bad`, 0)
	if !hasTokenKind(toks, "'ok'", editor.TokenString) || !hasTokenKind(toks, "'bad", editor.TokenEmphasis) {
		t.Errorf("ECL string tokens = %+v", toks)
	}
	for _, tc := range []struct {
		line string
		kind editor.TokenKind
	}{
		{"+ added", editor.TokenInserted},
		{"- removed", editor.TokenDeleted},
		{"~ changed", editor.TokenHeading},
		{"> moved", editor.TokenProperty},
	} {
		toks, _ = tokenizeLine(t, ecl, tc.line, 0)
		if len(toks) != 1 || toks[0].kind != tc.kind {
			t.Errorf("ECL diff line %q tokens = %+v, want %v", tc.line, toks, tc.kind)
		}
	}
	ranges = tokenBackgroundRanges("+ added\n- removed\n", ecl, defaultSettings())
	hasAdded, hasDeleted := false, false
	for _, r := range ranges {
		if r.Color == rgbStyleColor(0x80ff80) {
			hasAdded = true
		}
		if r.Color == rgbStyleColor(0xff8080) {
			hasDeleted = true
		}
	}
	if !hasAdded || !hasDeleted {
		t.Errorf("ECL diff editor backgrounds = %+v, want added #80ff80 and deleted #ff8080", ranges)
	}
	eclStyles := bowPadLanguageOverrides("ECL")
	if st := eclStyles[editor.TokenRegexp]; st.Color != 0xff0000 || !st.Italic {
		t.Errorf("ECL UUID style = %+v, want #ff0000 italic", st)
	}
	if st := eclStyles[editor.TokenEmphasis]; st.Color != 0xc08080 {
		t.Errorf("ECL string EOL style = %+v, want #c08080", st)
	}

	// Modula keywords, block comments, strings and BADSTR.
	mod := languageForFile("module.mod", "")
	toks, _ = tokenizeLine(t, mod, "MODULE Foo; VAR x: INTEGER; BEGIN x := 1 END Foo.", 0)
	for _, word := range []string{"MODULE", "VAR", "INTEGER", "BEGIN", "END"} {
		if !hasTokenKind(toks, word, editor.TokenKeyword) {
			t.Errorf("Modula keyword %q missing/wrong in %+v", word, toks)
		}
	}
	if !hasTokenKind(toks, ":=", editor.TokenOperator) || !hasTokenKind(toks, "1", editor.TokenNumber) {
		t.Errorf("Modula operator/number tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, mod, "(* block comment *)", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("Modula block comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, mod, `"ok" "unterminated`, 0)
	if !hasTokenKind(toks, `"ok"`, editor.TokenString) || !hasTokenKind(toks, `"unterminated`, editor.TokenInvalid) {
		t.Errorf("Modula string/BADSTR tokens = %+v", toks)
	}
	modStyles := bowPadLanguageOverrides("Modula")
	if st := modStyles[editor.TokenInvalid]; st.Color != 0x808080 || !st.Italic {
		t.Errorf("Modula BADSTR style = %+v, want #808080 italic", st)
	}

	// Tektronix HEX records and terminator.
	tek := languageForFile("firmware.tek", "")
	tekLine := "%04000000DEADBEEF12."
	toks, _ = tokenizeLine(t, tek, tekLine, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"%", editor.TokenText},
		{"04", editor.TokenProperty},
		{"0000", editor.TokenLink},
		{"00", editor.TokenMeta},
		{"DEADBEEF", editor.TokenStrong},
		{"12", editor.TokenCode},
		{".", editor.TokenText},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("TEHex token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, tek, "%00000008FF.", 0)
	if !hasTokenKind(toks, "0000", editor.TokenEscape) || !hasTokenKind(toks, "08", editor.TokenMeta) {
		t.Errorf("TEHex termination tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, tek, "garbage", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenEmphasis {
		t.Errorf("TEHex garbage tokens = %+v", toks)
	}
	tekStyles := bowPadLanguageOverrides("HEX Tektronix")
	if st := tekStyles[editor.TokenCode]; st.Color != 0x00c000 {
		t.Errorf("TEHex checksum style = %+v, want #00c000", st)
	}

	// CAML/OCaml LINENUM directives and WHITE trailing whitespace.
	sml := languageForFile("program.sml", "")
	toks, _ = tokenizeLine(t, sml, `# 42 "file.ml"`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenHeading || toks[0].text != `# 42 "file.ml"` {
		t.Errorf("OCaml LINENUM tokens = %+v, want single TokenHeading", toks)
	}
	toks, _ = tokenizeLine(t, sml, "let x = 1   ", 0)
	if !hasTokenKind(toks, "   ", editor.TokenStrong) || !hasTokenKind(toks, "let", editor.TokenKeyword) {
		t.Errorf("OCaml WHITE tokens = %+v, want trailing spaces as TokenStrong", toks)
	}
	toks, _ = tokenizeLine(t, sml, "   ", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText {
		t.Errorf("OCaml blank whitespace tokens = %+v, want plain TokenText", toks)
	}
	camlStyles := bowPadLanguageOverrides("OCaml")
	if st := camlStyles[editor.TokenHeading]; st.Color != 0xc0c0c0 {
		t.Errorf("CAML LINENUM style = %+v, want #c0c0c0", st)
	}
	if st := camlStyles[editor.TokenStrong]; st.Color != 0x000000 || st.Background != 0xe0e0e0 {
		t.Errorf("CAML WHITE style = %+v, want black on #e0e0e0", st)
	}
	ranges = tokenBackgroundRanges("let x = 1   \n", sml, defaultSettings())
	hasWhite := false
	for _, r := range ranges {
		if r.Color == rgbStyleColor(0xe0e0e0) && r.Start == 9 && r.End == 12 {
			hasWhite = true
		}
	}
	if !hasWhite {
		t.Errorf("CAML WHITE editor backgrounds = %+v, want 9..12 #e0e0e0", ranges)
	}

	// BowPad snippets caret and mark styles.
	sn := languageForFile("snip.snippets", "")
	toks, _ = tokenizeLine(t, sn, "for ^1item^ in ^0list^", 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"for ", editor.TokenText},
		{"^", editor.TokenMeta},
		{"1", editor.TokenVariable},
		{"item", editor.TokenLink},
		{"0", editor.TokenProperty},
		{"list", editor.TokenLink},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Snippets token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, sn, `\^1escaped`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText {
		t.Errorf("Snippets escaped caret tokens = %+v, want plain text", toks)
	}
	toks, _ = tokenizeLine(t, sn, "^1open", 0)
	if !hasTokenKind(toks, "^", editor.TokenMeta) || !hasTokenKind(toks, "open", editor.TokenLink) {
		t.Errorf("Snippets unterminated marker tokens = %+v", toks)
	}
	snipStyles := bowPadLanguageOverrides("Snippets")
	if st := snipStyles[editor.TokenMeta]; st.Color != 0xff8000 {
		t.Errorf("Snippets caret style = %+v, want #ff8000", st)
	}
	if st := snipStyles[editor.TokenProperty]; st.Color != 0x800000 {
		t.Errorf("Snippets MARK0 style = %+v, want #800000", st)
	}

	// Errorlist: direct port of Lexilla's RecogniseErrorListLine with BowPad's
	// default lexer.errorlist options (valueSeparate=false,
	// escapeSequences=false).
	el := languageForFile("build.err", "")
	for _, tc := range []struct {
		line string
		kind editor.TokenKind
	}{
		// Diff markers.
		{"> command", editor.TokenLink},      // CMD
		{"< removed", editor.TokenRegexp},    // DIFF DELETION
		{"! changed", editor.TokenVariable},  // DIFF CHANGED
		{"+++ b/file", editor.TokenEmphasis}, // DIFF MESSAGE (+++ )
		{"++notspace", editor.TokenEscape},   // DIFF ADDITION
		{"+ added", editor.TokenEscape},      // DIFF ADDITION
		{"--- a/file", editor.TokenEmphasis}, // DIFF MESSAGE (--- )
		{"---x", editor.TokenRegexp},         // DIFF DELETION
		{"- removed", editor.TokenRegexp},    // DIFF DELETION
		{"@@ -1 +1 @@", editor.TokenText},    // not special in LexErrorList
		{"diff --git a b", editor.TokenText}, // not special in LexErrorList
		{"C:\\work>", editor.TokenText},      // only lines starting with '>' are CMD
		// Explicit tool formats.
		{"cf90-something", editor.TokenProperty},                // ABSF
		{"fortcom: error", editor.TokenProperty},                // IFORT
		{`File "x.py", line 1`, editor.TokenProperty},           // PYTHON
		{"x.php in foo on line 3", editor.TokenProperty},        // PHP
		{"Error foo at (1) : bar", editor.TokenProperty},        // IFC (FF0000)
		{"Error E2010: Cannot convert", editor.TokenHeading},    // BORLAND
		{"Warning W123: unused", editor.TokenHeading},           // BORLAND
		{"at line 5 of file x.lua", editor.TokenProperty},       // LUA
		{"at foo.pl line 12.", editor.TokenText},                // PERL needs " at "
		{"error at foo.pl line 12.", editor.TokenProperty},      // PERL
		{"   at foo:line 12", editor.TokenProperty},             // NET
		{"Line 5, file x.f90", editor.TokenProperty},            // ELF
		{"line 42 column 1 - Warning: x", editor.TokenProperty}, // TIDY
		{"\tat Foo.bar(Foo.java:12)", editor.TokenProperty},     // JAVA STACK
		{"In file included from a.h:1:", editor.TokenMeta},      // GCC INCLUDED FROM
		{"                 from b.h:2:", editor.TokenMeta},      // GCC INCLUDED FROM
		{"NMAKE : fatal error U1077", editor.TokenStrong},       // MS
		{"foo.obj : error LNK2019: x", editor.TokenStrong},      // MS
		{"foo.obj : warning LNK4098: x", editor.TokenStrong},    // MS
		{"x.sh: line 3: bad", editor.TokenText},                 // BASH (no BowPad style)
		{"   73 | code", editor.TokenText},                      // GCC EXCERPT (default)
		{"      | ^~~~", editor.TokenText},                      // GCC EXCERPT (default)
		// State machine formats.
		{"main.c:12:5: error: expected ';'", editor.TokenMeta},              // GCC
		{"main.c:12: error", editor.TokenMeta},                              // GCC
		{"main.c:12-15: error", editor.TokenText},                           // '-' ends the GCC line number
		{"foo.lua:3: bad", editor.TokenMeta},                                // GCC, not LUA
		{"main.c(12): error C2065: x", editor.TokenStrong},                  // MS
		{"main.c(12) : error C2065", editor.TokenStrong},                    // MS
		{"main.c(12): warning C4996", editor.TokenStrong},                   // MS
		{"main.c(12): note C123", editor.TokenStrong},                       // MS
		{"main.cpp(10,2): Error E2010: Cannot convert", editor.TokenStrong}, // MSVC column form, not Borland
		{"Program.cs(10,5): error CS1002: ; expected", editor.TokenStrong},  // MSVC column form
		{"main.c(12): unknown message", editor.TokenText},                   // not a diagnostic keyword
		{"main.c: warning C4996", editor.TokenStrong},                       // MS without line number
		{"foo\tfile.c\t/^int main$/;\"", editor.TokenLink},                  // CTAG with $/
		{"foo\tfile.c\t12:msg", editor.TokenLink},                           // CTAG line number
		{"ctags: warning", editor.TokenText},                                // not a CTAG/CMD format
		{"cmd: bad", editor.TokenText},                                      // not a CMD format
		{"Traceback (most recent call last):", editor.TokenText},            // Python header is default
		{"error CS1002: ; expected", editor.TokenText},                      // only paths trigger MS state
		{"LINK : fatal error LNK1104: x", editor.TokenStrong},               // MS LNK
		{"value: 42", editor.TokenText},                                     // VALUE needs valueSeparate
	} {
		toks, _ = tokenizeLine(t, el, tc.line, 0)
		if len(toks) != 1 || toks[0].kind != tc.kind {
			t.Errorf("Errorlist %q tokens = %+v, want single %v", tc.line, toks, tc.kind)
		}
	}
	// BowPad leaves lexer.errorlist.escape.sequences off, so ANSI SGR stays
	// plain text in Errorlist (the EscSeq language colours ANSI).
	toks, state = tokenizeLine(t, el, "\x1b[31merror\x1b[0m", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText || state != 0 {
		t.Errorf("Errorlist ANSI tokens = %+v state = %d, want single default token and state 0", toks, state)
	}
	toks, state = tokenizeLine(t, el, "main.c(12): error C2065", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenStrong || state != 0 {
		t.Errorf("Errorlist stateless tokens = %+v state = %d, want MS style and state 0", toks, state)
	}
	elStyles := bowPadLanguageOverrides("Errorlist")
	if st := elStyles[editor.TokenStrong]; st.Color != 0x808000 {
		t.Errorf("Errorlist MS style = %+v, want #808000", st)
	}
	if st := elStyles[editor.TokenHeading]; st.Color != 0xb06000 {
		t.Errorf("Errorlist Borland style = %+v, want #b06000", st)
	}
	if st := elStyles[editor.TokenString]; st.Color != 0x808080 {
		t.Errorf("Errorlist ESCSEQ style = %+v, want #808080", st)
	}
}

func TestBowPadEscSeqAndNicheLanguages(t *testing.T) {
	// EscSeq approximation: SGR foreground colours on default/white and black
	// backgrounds, state carried across lines, and editor background ranges.
	esc := languageForFile("colors.esc", "")
	if esc == nil || esc.Name != "EscSeq" {
		t.Fatalf("EscSeq lookup = %v", esc)
	}
	toks, state := tokenizeLine(t, esc, "\x1b[31mred\x1b[0m", 0)
	if !hasTokenKind(toks, "red", editor.TokenProperty) {
		t.Errorf("EscSeq red tokens = %+v, want red as TokenProperty", toks)
	}
	if state == 0 {
		t.Errorf("EscSeq state = 0, want active/reset state preserved")
	}
	toks, state = tokenizeLine(t, esc, "\x1b[40;32mgreen", 0)
	if !hasTokenKind(toks, "green", editor.TokenEscape) {
		t.Errorf("EscSeq black-bg green tokens = %+v, want green as TokenEscape", toks)
	}
	toks, state = tokenizeLine(t, esc, "\x1b[31m", 0)
	if len(toks) != 1 || state == 0 {
		t.Errorf("EscSeq SGR-only tokens = %+v state = %d", toks, state)
	}
	toks, _ = tokenizeLine(t, esc, "red", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenProperty {
		t.Errorf("EscSeq continued colour tokens = %+v, want TokenProperty", toks)
	}
	toks, _ = tokenizeLine(t, esc, "\x1b[0mplain", 0)
	if len(toks) == 0 || toks[len(toks)-1].kind != editor.TokenText || !strings.HasSuffix(toks[len(toks)-1].text, "plain") {
		t.Errorf("EscSeq reset tokens = %+v, want trailing plain TokenText", toks)
	}
	escStyles := bowPadLanguageOverrides("EscSeq")
	if st := escStyles[editor.TokenProperty]; st.Color != 0xff0000 {
		t.Errorf("EscSeq red style = %+v, want #ff0000", st)
	}
	if st := escStyles[editor.TokenEscape]; st.Color != 0x00ff00 {
		t.Errorf("EscSeq green style = %+v, want #00ff00", st)
	}
	if st := escStyles[editor.TokenOperator]; st.Color != 0xffff00 || !st.Bold {
		t.Errorf("EscSeq bold yellow style = %+v, want #ffff00 bold", st)
	}
	ranges := tokenBackgroundRanges("\x1b[40;32mgreen\n", esc, defaultSettings())
	hasWhiteBG, hasBlackBG := false, false
	for _, r := range ranges {
		if r.Color == rgbStyleColor(0xffffff) {
			hasWhiteBG = true
		}
		if r.Color == rgbStyleColor(0x000000) {
			hasBlackBG = true
		}
	}
	if !hasWhiteBG || !hasBlackBG {
		t.Errorf("EscSeq editor backgrounds = %+v, want default white and black background ranges", ranges)
	}
	// Full grid: bold yellow on blue, with editor background and print span
	// background override.
	boldLine := "\x1b[44;33;1mbold"
	toks, _ = tokenizeLine(t, esc, boldLine, 0)
	if !hasTokenKind(toks, "bold", editor.TokenOperator) {
		t.Errorf("EscSeq bold yellow tokens = %+v, want TokenOperator", toks)
	}
	ranges = tokenBackgroundRanges(boldLine+"\n", esc, defaultSettings())
	hasBlueBG := false
	for _, r := range ranges {
		if r.Color == rgbStyleColor(0x0000ff) && r.Start == len("\x1b[44;33;1m") && r.End == len(boldLine) {
			hasBlueBG = true
		}
	}
	if !hasBlueBG {
		t.Errorf("EscSeq blue editor backgrounds = %+v, want blue range for bold text", ranges)
	}

	// Niche BowPad/Scintilla languages using the shared [variables] palette.
	for _, tc := range []struct {
		file string
		name string
		line string
		want map[string]editor.TokenKind
	}{
		{"spec.asn1", "ASN.1", "DEFINITIONS ::= BEGIN", map[string]editor.TokenKind{
			"DEFINITIONS": editor.TokenKeyword, "BEGIN": editor.TokenKeyword,
		}},
		{"shape.e", "Eiffel", "class FOO feature do end", map[string]editor.TokenKind{
			"class": editor.TokenKeyword, "feature": editor.TokenKeyword, "do": editor.TokenKeyword, "end": editor.TokenKeyword,
		}},
		{"scene.pov", "POV-Ray", "camera { location <0,0,-5> }", map[string]editor.TokenKind{
			"camera": editor.TokenKeyword, "location": editor.TokenKeyword,
		}},
		{"data.stata", "Stata", "use data.dta, clear", map[string]editor.TokenKind{
			"use": editor.TokenKeyword, "clear": editor.TokenKeyword,
		}},
		{"job.tacl", "TACL", "#IF x THEN", map[string]editor.TokenKind{
			"#IF": editor.TokenMeta, "THEN": editor.TokenKeyword,
		}},
		{"script.kix", "Kix", "IF $x = 1", map[string]editor.TokenKind{
			"IF": editor.TokenKeyword, "$x": editor.TokenVariable,
		}},
		{"game.bb", "BlitzBasic", "If x = 1 Then Print x", map[string]editor.TokenKind{
			"If": editor.TokenKeyword, "Then": editor.TokenKeyword, "Print": editor.TokenKeyword,
		}},
		{"app.pb", "PureBasic", "Procedure Foo()", map[string]editor.TokenKind{
			"Procedure": editor.TokenKeyword,
		}},
		{"model.inp", "Abaqus", "*NODE, NSET=ALL", map[string]editor.TokenKind{
			"NODE": editor.TokenKeyword, "NSET": editor.TokenKeyword,
		}},
		{"sample.bc", "Baan", "function select from table", map[string]editor.TokenKind{
			"function": editor.TokenKeyword, "select": editor.TokenKeyword, "from": editor.TokenKeyword, "table": editor.TokenKeyword,
		}},
		{"view.vw", "DataFlex", "Object oView End_Object", map[string]editor.TokenKind{
			"Object": editor.TokenKeyword, "End_Object": editor.TokenKeyword,
		}},
		{"part.nom", "DMIS", "DMISMN/ 'program'", map[string]editor.TokenKind{
			"DMISMN": editor.TokenKeyword,
		}},
		{"msg.edi", "EDIFact", "UNB+UNOC:3+SENDER'", map[string]editor.TokenKind{
			"UNB": editor.TokenKeyword,
		}},
		{"app.prg", "Flagship", "FUNCTION Main() IF x RETURN", map[string]editor.TokenKind{
			"FUNCTION": editor.TokenKeyword, "IF": editor.TokenKeyword, "RETURN": editor.TokenKeyword,
		}},
		{"group.g", "GAP", "InstallGlobalFunction(\"Foo\", function(x) return x; end);", map[string]editor.TokenKind{
			"InstallGlobalFunction": editor.TokenKeyword, "function": editor.TokenKeyword, "return": editor.TokenKeyword, "end": editor.TokenKeyword,
		}},
		{"app.hws", "Hollywood", "Function Main() If x Print(x) EndFunction", map[string]editor.TokenKind{
			"Function": editor.TokenKeyword, "If": editor.TokenKeyword, "Print": editor.TokenKeyword, "EndFunction": editor.TokenKeyword,
		}},
		{"app.osx", "OScript", "function main() return true", map[string]editor.TokenKind{
			"function": editor.TokenKeyword, "return": editor.TokenKeyword, "true": editor.TokenKeyword,
		}},
		{"job.sas", "SAS", "data work.out; set in; run;", map[string]editor.TokenKind{
			"data": editor.TokenKeyword, "set": editor.TokenKeyword, "run": editor.TokenKeyword,
		}},
		{"net.cir", "Spice", ".tran 1 10", map[string]editor.TokenKind{
			".": editor.TokenOperator, "tran": editor.TokenKeyword, "1": editor.TokenNumber,
		}},
		{"doc.man", "Troff", ".TH TEST 1", map[string]editor.TokenKind{
			"TH": editor.TokenKeyword,
		}},
		{"job.tab", "NNCronTab", "Time: * * * * *", map[string]editor.TokenKind{
			"Time": editor.TokenKeyword,
		}},
		{"data.sinex", "Sinex", "+SITE/ID", map[string]editor.TokenKind{
			"+SITE/ID": editor.TokenKeyword,
		}},
		{"calc.wxm", "Maxima", "if x then return 1", map[string]editor.TokenKind{
			"if": editor.TokenKeyword, "then": editor.TokenKeyword, "return": editor.TokenKeyword,
		}},
		{"script.m", "MATLAB", "function y = f(x)", map[string]editor.TokenKind{
			"function": editor.TokenKeyword,
		}},
		{"app.gui", "Gui4Cli", "window main", map[string]editor.TokenKind{
			"window": editor.TokenKeyword, "main": editor.TokenKeyword,
		}},
		{"doc.lt", "Lout", "@Chapter { Title }", map[string]editor.TokenKind{
			"@Chapter": editor.TokenConstant, // not in Keywords1 -> WORD4 $(KEYWORD4)
		}},
		{"prog.mms", "MMix", "LOC #100", map[string]editor.TokenKind{
			"LOC": editor.TokenKeyword,
		}},
		{"app.powerpro", "PowerPro", "local x = 1", map[string]editor.TokenKind{
			"local": editor.TokenKeyword,
		}},
		{"app.scriptol", "Scriptol", "function main()", map[string]editor.TokenKind{
			"function": editor.TokenKeyword,
		}},
		{"app.em", "EScript", "function main() return", map[string]editor.TokenKind{
			"function": editor.TokenKeyword, "return": editor.TokenKeyword,
		}},
		{"mod.impl", "Opal", "FUNCTION main", map[string]editor.TokenKind{
			"FUNCTION": editor.TokenKeyword,
		}},
		{"app.ins", "Sorcus", "function main", map[string]editor.TokenKind{
			"function": editor.TokenKeyword,
		}},
		{"eunit.specman", "Specman", "extend sys unit", map[string]editor.TokenKind{
			"extend": editor.TokenKeyword, "unit": editor.TokenKeyword,
		}},
		{"claim.x12", "X12", "ISA*00*          *00*", map[string]editor.TokenKind{
			"ISA": editor.TokenKeyword,
		}},
	} {
		lang := languageForFile(tc.file, "")
		if lang == nil || lang.Name != tc.name {
			t.Errorf("languageForFile(%q) = %v, want %q", tc.file, lang, tc.name)
			continue
		}
		toks, _ := tokenizeLine(t, lang, tc.line, 0)
		for text, kind := range tc.want {
			if !hasTokenKind(toks, text, kind) {
				t.Errorf("%s token %q kind %v missing from %+v", tc.name, text, kind, toks)
			}
		}
	}
}

// TestErrorlistLexillaParity checks the helpers ported from Lexilla's
// LexErrorList.cxx against the C++ logic: RecogniseErrorListLine precedence
// (single-character diff/CMD prefixes before tool formats before the
// GCC/Microsoft/CTags state machine), the SCE_ERR style -> BowPad token kind
// mapping, and option defaults BowPad leaves disabled.
func TestErrorlistLexillaParity(t *testing.T) {
	// Single-character diff/CMD prefixes take precedence over everything else.
	styleCases := []struct {
		line  string
		style int
	}{
		{"", errorlistDefault},
		{">anything", errorlistCMD},
		{"<anything", errorlistDiffDeletion},
		{"!anything", errorlistDiffChanged},
		{"+++ b/file", errorlistDiffMessage},
		{"+++", errorlistDiffAddition},
		{"+", errorlistDiffAddition},
		{"--- a/file", errorlistDiffMessage},
		{"--- ", errorlistDiffMessage},
		{"---", errorlistDiffDeletion},
		{"-", errorlistDiffDeletion},
		{"cf90-any", errorlistABSF},
		{"fortcom:any", errorlistIFort},
		{`a File "x" b, line 2 c`, errorlistPython},
		{"a in b on line 2 c", errorlistPHP},
		{"Error x at (1) : y", errorlistIFC},
		{"Warning x at (1) : y", errorlistIFC},
		{"Error x at (1)", errorlistBorland},
		{"Warning x", errorlistBorland},
		{"error x", errorlistDefault}, // case-sensitive prefix
		{"x at line 1 file y", errorlistLua},
		{"x at f line 1", errorlistPerl},
		{"   at x:line 1", errorlistNet},
		{"Line 1, file x", errorlistELF},
		{"line 1 column 2", errorlistTidy},
		{"\tat A.b(A.java:1)", errorlistJavaStack},
		{"\tat A.b(C.cs:1)", errorlistDefault},
		{"In file included from x", errorlistGCCIncludedFrom},
		{"                 from x", errorlistGCCIncludedFrom},
		{"NMAKE : fatal error U1077", errorlistMS},
		{"x error LNK1104", errorlistMS},
		{"x warning LNK4098", errorlistMS},
		{"x.sh: line 12: bad", errorlistBash},
		{"x.sh: line x: bad", errorlistDefault},
		{"   73 | code", errorlistGCCExcerpt},
		{"      | ^~~~", errorlistGCCExcerpt},
		{"+ 1 | code", errorlistDiffAddition}, // '+' diff prefix wins before excerpt
		{"---not excerpt", errorlistDiffDeletion},
		{"a:12:5: m", errorlistGCC},
		{"a:12: m", errorlistGCC},
		{"a:12-15: m", errorlistDefault}, // '-' not allowed inside the line number
		{"a:-12: m", errorlistGCC},
		{"a:12:5", errorlistDefault},
		{"a:12:x", errorlistGCC}, // non-digit column ends the machine
		{"a:b: m", errorlistDefault},
		{"a.c(12): error C1", errorlistMS},
		{"a.c(12) : warning C1", errorlistMS},
		{"a.c(12) fatal C1", errorlistMS},
		{"a.c(12,5): error C1", errorlistMS},
		{"a.c(12): unknown", errorlistDefault},
		{"a.c(0): error C1", errorlistDefault},
		{"a.c(12):: error C1", errorlistDefault},
		{"a.c: warning C1", errorlistMS},
		{"a.c: note C1", errorlistDefault},
		{"foo\tfile.c\t/^x$/;\"", errorlistCtag},
		{"foo\tfile.c\t12:x", errorlistCtag},
		{"foo bar\tfile.c\t/^x$/", errorlistDefault}, // ctags identifier cannot contain spaces
		{"\tfile.c:12: m", errorlistGCC},             // no colon-space before the GCC prefix
		{"lua5: file.c:12: m", errorlistLua},         // Lua 5.1: colon-space sets initialColonPart
		{"\tfile.c:12:5: m", errorlistGCC},           // GCC column form
	}
	for _, tc := range styleCases {
		if got := errorlistRecogniseLine(tc.line); got != tc.style {
			t.Errorf("errorlistRecogniseLine(%q) = %d, want %d", tc.line, got, tc.style)
		}
	}

	// errorlistIsGccExcerpt / IsBashDiagnostic helper edge cases.
	for _, s := range []string{"", "   ", "+", "123", "  123 | x", "    |+x"} {
		if !errorlistIsGccExcerpt(s) {
			t.Errorf("errorlistIsGccExcerpt(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"abc", " |x", "x73 | y"} {
		if errorlistIsGccExcerpt(s) {
			t.Errorf("errorlistIsGccExcerpt(%q) = true, want false", s)
		}
	}
	for _, s := range []string{"f: line 1:x", "f: line 123:"} {
		if !errorlistIsBashDiagnostic(s) {
			t.Errorf("errorlistIsBashDiagnostic(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"f: line :x", "f: line 12", "f:line 1:x"} {
		if errorlistIsBashDiagnostic(s) {
			t.Errorf("errorlistIsBashDiagnostic(%q) = true, want false", s)
		}
	}
	if !errorlistContainsOrdered("a at ( b ) : c", " at (", ") : ") || errorlistContainsOrdered("a ) : b at ( c", " at (", ") : ") {
		t.Errorf("errorlistContainsOrdered ordering is wrong")
	}
	if got := errorlistLetterPrefix("Warning123"); got != "Warning" {
		t.Errorf("errorlistLetterPrefix = %q, want Warning", got)
	}
	if !errorlistInListCaseInsensitive("error", "warning", "fatal", "error") || errorlistInListCaseInsensitive("err", "error") {
		t.Errorf("errorlistInListCaseInsensitive is wrong")
	}

	// Style -> token kind mapping for every SCE_ERR style.
	kindCases := map[int]editor.TokenKind{
		errorlistDefault:         editor.TokenText,
		errorlistPython:          editor.TokenProperty,
		errorlistGCC:             editor.TokenMeta,
		errorlistMS:              editor.TokenStrong,
		errorlistCMD:             editor.TokenLink,
		errorlistBorland:         editor.TokenHeading,
		errorlistPerl:            editor.TokenProperty,
		errorlistNet:             editor.TokenProperty,
		errorlistLua:             editor.TokenProperty,
		errorlistCtag:            editor.TokenLink,
		errorlistDiffChanged:     editor.TokenVariable,
		errorlistDiffAddition:    editor.TokenEscape,
		errorlistDiffDeletion:    editor.TokenRegexp,
		errorlistDiffMessage:     editor.TokenEmphasis,
		errorlistPHP:             editor.TokenProperty,
		errorlistELF:             editor.TokenProperty,
		errorlistIFC:             editor.TokenProperty,
		errorlistIFort:           editor.TokenProperty,
		errorlistABSF:            editor.TokenProperty,
		errorlistTidy:            editor.TokenProperty,
		errorlistJavaStack:       editor.TokenProperty,
		errorlistValue:           editor.TokenCode,
		errorlistGCCIncludedFrom: editor.TokenMeta,
		errorlistEscSeq:          editor.TokenString,
		errorlistEscSeqUnknown:   editor.TokenString,
		errorlistGCCExcerpt:      editor.TokenText,
		errorlistBash:            editor.TokenText,
	}
	for style, want := range kindCases {
		if got := errorlistKindFor(style); got != want {
			t.Errorf("errorlistKindFor(%d) = %v, want %v", style, got, want)
		}
	}

	// BowPad's default options: whole-line, stateless tokens, ANSI untouched.
	el := languageForFile("x.err", "")
	if el == nil || el.Name != "Errorlist" {
		t.Fatalf("languageForFile(x.err) = %v, want Errorlist", el)
	}
	toks, state := tokenizeLine(t, el, "main.c(12): error C2065", 99)
	if len(toks) != 1 || toks[0].kind != editor.TokenStrong || state != 0 {
		t.Errorf("Errorlist token = %+v state=%d, want single TokenStrong and state 0", toks, state)
	}
	toks, state = tokenizeLine(t, el, "\x1b[31merror\x1b[0m", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText || state != 0 {
		t.Errorf("Errorlist ANSI token = %+v state=%d, want single TokenText and state 0", toks, state)
	}
}

// TestMakefileLexMakeParity checks the direct port of Lexilla's LexMake.cxx:
// initial-space skipping, whole-line '#' comments and '!' preprocessor lines,
// command lines (leading tab) with no inline comments/targets, target ':' vs
// '=' / ':=' operators, only the first operator being special, $(...) nesting
// and comments suppressed inside references, backslash-escaped '#', and IDEOL
// only for an unclosed $(... reference (including trailing spaces).
func TestMakefileLexMakeParity(t *testing.T) {
	for _, file := range []string{"Makefile", "makefile", "GNUmakefile", "x.mk", "x.mak"} {
		lang := languageForFile(file, "")
		if lang == nil || lang.Name != "Makefile" || lang.Tokenizer == nil {
			t.Fatalf("languageForFile(%q) = %v, want Makefile", file, lang)
		}
	}
	lang := languageForFile("Makefile", "")
	if languageByToken("makefile") == nil || languageByToken("makefile").Name != "Makefile" {
		t.Fatalf("languageByToken(makefile) = %v", languageByToken("makefile"))
	}

	toks, state := tokenizeLine(t, lang, "  # comment", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || state != 0 {
		t.Errorf("leading-space comment = %+v state=%d, want whole line Comment", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, "  all: dep", 0)
	if !hasTokenKind(toks, "  all", editor.TokenProperty) || !hasTokenKind(toks, ":", editor.TokenOperator) ||
		!hasTokenKind(toks, " dep", editor.TokenText) {
		t.Errorf("indented target = %+v, want leading spaces included in Target colour", toks)
	}
	toks, _ = tokenizeLine(t, lang, "!include foo", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenMeta {
		t.Errorf("'!' line = %+v, want whole line Preprocessor", toks)
	}
	toks, _ = tokenizeLine(t, lang, "\techo $(VAR) # not comment", 0)
	if !hasTokenKind(toks, "$(VAR)", editor.TokenKeyword) || hasTokenKind(toks, "# not comment", editor.TokenComment) {
		t.Errorf("command line with variable = %+v, want variable styled and no inline comment", toks)
	}
	toks, _ = tokenizeLine(t, lang, "X = $(a#b) # c", 0)
	if !hasTokenKind(toks, "$(a#b)", editor.TokenKeyword) || !hasTokenKind(toks, "# c", editor.TokenComment) {
		t.Errorf("# inside/after variable = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `X = a\#b`, 0)
	if hasTokenKind(toks, "#b", editor.TokenComment) {
		t.Errorf("escaped # = %+v, want no comment", toks)
	}
	toks, _ = tokenizeLine(t, lang, "a: b: c", 0)
	if !hasTokenKind(toks, "a", editor.TokenProperty) || !hasTokenKind(toks, " b: c", editor.TokenText) {
		t.Errorf("second colon = %+v, want only first operator special", toks)
	}
	toks, _ = tokenizeLine(t, lang, "a = b : c", 0)
	if !hasTokenKind(toks, "=", editor.TokenOperator) || !hasTokenKind(toks, " b : c", editor.TokenText) {
		t.Errorf("second = follow-up = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "X = $(a   ", 0)
	if !hasTokenKind(toks, "$(a   ", editor.TokenRegexp) {
		t.Errorf("unclosed variable with trailing spaces = %+v, want IDEOL including trailing spaces", toks)
	}
	toks, _ = tokenizeLine(t, lang, "", 0)
	if len(toks) != 0 {
		t.Errorf("empty Makefile line = %+v, want no tokens", toks)
	}

	kindCases := map[int]editor.TokenKind{
		makeDefault:      editor.TokenText,
		makeComment:      editor.TokenComment,
		makePreprocessor: editor.TokenMeta,
		makeIdentifier:   editor.TokenKeyword,
		makeOperator:     editor.TokenOperator,
		makeTarget:       editor.TokenProperty,
		makeIDEOL:        editor.TokenRegexp,
	}
	for style, want := range kindCases {
		if got := makeKindForStyle(style); got != want {
			t.Errorf("makeKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("Makefile")
	if st := styles[editor.TokenProperty]; st.Color != 0xff0000 {
		t.Errorf("Makefile TARGET style = %+v, want #ff0000", st)
	}
	if st := styles[editor.TokenRegexp]; st.Color != 0x000000 || st.Background != 0xfff0f0 {
		t.Errorf("Makefile IDEOL style = %+v, want black on #fff0f0", st)
	}
}

// TestRebolLexRebolParity checks the direct port of Lexilla's LexRebol.cxx
// with BowPad's [SCLEX_REBOL]/[lang_Rebol] lists: PREFACE until a REBOL []
// header, whitespace-delimited operators, lowercased keyword lists, URL/money
// identifier specializations, refinements, quoted/braced/character strings,
// nested comment blocks, binary/issue/tag/file/money/number-derived states,
// word-at-EOL classification quirks, and style mappings.
func TestRebolLexRebolParity(t *testing.T) {
	lang := languageForFile("x.reb", "")
	if lang == nil || lang.Name != "Rebol" {
		t.Fatalf("languageForFile(x.reb) = %v, want Rebol", lang)
	}
	// Without REBOL [] everything is PREFACE (rendered default).
	toks, preState := tokenizeLine(t, lang, "if action? 1", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText || preState&rebolStateStarted == 0 {
		t.Errorf("Rebol without header = %+v state=%d, want PREFACE text", toks, preState)
	}
	_, state := tokenizeLine(t, lang, "REBOL []", 0)
	if state&31 != rebolDefault || state&rebolStateStarted == 0 {
		t.Fatalf("Rebol header state = %d, want started/default", state)
	}
	_, lowerState := tokenizeLine(t, lang, "rebol []", 0)
	if lowerState&31 != rebolDefault {
		t.Errorf("case-insensitive rebol header state = %d, want default", lowerState)
	}

	// Operators need a trailing space/tab (or 2-char form + space/tab).
	toks, _ = tokenizeLine(t, lang, "a + b", state)
	if !hasTokenKind(toks, "+", editor.TokenOperator) {
		t.Errorf("Rebol operator tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "a+b", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenLink || toks[0].text != "a+b" {
		t.Errorf("Rebol inline + without spaces = %+v, want Identifier a+b", toks)
	}
	toks, _ = tokenizeLine(t, lang, "a <= b", state)
	if !hasTokenKind(toks, "<=", editor.TokenOperator) {
		t.Errorf("Rebol two-char operator tokens = %+v", toks)
	}

	// Word lists are lowercased before lookup; refinements keep the style.
	toks, _ = tokenizeLine(t, lang, "IF action? STRING! ", state)
	if !hasTokenKind(toks, "IF", editor.TokenKeyword) || !hasTokenKind(toks, "action?", editor.TokenFunction) ||
		!hasTokenKind(toks, "STRING!", editor.TokenType) {
		t.Errorf("Rebol case-insensitive keywords = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "foo/bar", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenLink || toks[0].text != "foo/bar" {
		t.Errorf("Rebol refinement tokens = %+v, want Identifier foo/bar", toks)
	}
	toks, _ = tokenizeLine(t, lang, "if/else", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenKeyword || toks[0].text != "if/else" {
		t.Errorf("Rebol keyword refinement tokens = %+v, want keyword-styled if/else", toks)
	}
	// A word ending exactly at EOL is not classified (atLineEnd resets first).
	toks, _ = tokenizeLine(t, lang, "print", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenLink {
		t.Errorf("Rebol word at EOL = %+v, want Identifier (skipped classification)", toks)
	}

	// Identifier specialization: URL/email/money inherit the whole identifier.
	toks, _ = tokenizeLine(t, lang, "http://example.com", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenLink {
		t.Errorf("Rebol URL tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "foo: bar", state)
	if !hasTokenKind(toks, "foo", editor.TokenLink) || !hasTokenKind(toks, ": ", editor.TokenText) {
		t.Errorf("Rebol set-word split tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "foo:bar", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenLink || toks[0].text != "foo:bar" {
		t.Errorf("Rebol URL-like word tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "USD$1.00", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenRegexp || toks[0].text != "USD$1.00" {
		t.Errorf("Rebol identifier money tokens = %+v", toks)
	}

	// Strings, characters, nested braced strings, nested comment block.
	toks, _ = tokenizeLine(t, lang, `"a^"b"`, state)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || toks[0].text != `"a^"b"` {
		t.Errorf("Rebol escaped quote tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `#"a"`, state)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || toks[0].text != `#"a"` {
		t.Errorf("Rebol character tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "{a {b} c}", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || toks[0].text != "{a {b} c}" {
		t.Errorf("Rebol nested braced string tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, lang, "{a {b", state)
	if state&31 != rebolBracedString || (state>>5)&0xff != 2 || len(toks) != 1 || toks[0].kind != editor.TokenString {
		t.Errorf("Rebol multi-line nested braced string = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "} c} d", state)
	if state&31 != rebolDefault || !hasTokenKind(toks, "} c}", editor.TokenString) || !hasTokenKind(toks, "d", editor.TokenLink) {
		t.Errorf("Rebol nested braced close = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "comment {block", state)
	if state&31 != rebolCommentBlock || (state>>5)&0xff != 1 || !hasTokenKind(toks, "{block", editor.TokenComment) {
		t.Errorf("Rebol comment block open = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "more} code", state)
	if state&31 != rebolDefault || !hasTokenKind(toks, "more}", editor.TokenComment) || !hasTokenKind(toks, "code", editor.TokenLink) {
		t.Errorf("Rebol comment block close = %+v state=%d", toks, state)
	}
	// After a comment block, blockComment remains true until the next word
	// ends; another { starts a comment block, so reset it with a word first.
	toks, _ = tokenizeLine(t, lang, "plain {text} after", state)
	if !hasTokenKind(toks, "plain", editor.TokenLink) {
		t.Errorf("Rebol word after comment = %+v", toks)
	}

	// Binary, issue, tag, file, number-derived date/time/pair/tuple.
	for _, tc := range []struct {
		line string
		kind editor.TokenKind
		text string
	}{
		{"#{FF}", editor.TokenEscape, "#{FF}"},
		{"2#{AB}", editor.TokenEscape, "2#{AB}"},
		{"#issue", editor.TokenMeta, "#issue"},
		{"<tag>", editor.TokenTag, "<tag>"},
		{"%file", editor.TokenLink, "%file"},
		{"$1.00", editor.TokenRegexp, "$1.00"},
		{"1x2", editor.TokenVariable, "1x2"},
		{"1.2", editor.TokenNumber, "1.2"},
		{"1.2.3", editor.TokenProperty, "1.2.3"},
		{"12:30", editor.TokenStrong, "12:30"},
		{"1-Jan-2020", editor.TokenStrong, "1-Jan-2020"},
		{"1/2/2020", editor.TokenStrong, "1/2/2020"},
	} {
		toks, _ = tokenizeLine(t, lang, tc.line, state)
		if len(toks) != 1 || toks[0].kind != tc.kind || toks[0].text != tc.text {
			t.Errorf("Rebol %q tokens = %+v, want single %q %v", tc.line, toks, tc.text, tc.kind)
		}
	}

	// Style table: existing literal colors plus WORD4..8 $(KEYWORD4).
	styles := bowPadLanguageOverrides("Rebol")
	for _, c := range []struct {
		kind editor.TokenKind
		col  uint32
		bold bool
	}{
		{editor.TokenComment, 0x008000, false},
		{editor.TokenOperator, 0x000080, true},
		{editor.TokenString, 0x808080, false},
		{editor.TokenNumber, 0xff8000, false},
		{editor.TokenVariable, 0x005090, false},
		{editor.TokenProperty, 0x005090, false},
		{editor.TokenEscape, 0xc000c0, false},
		{editor.TokenRegexp, 0x003070, false},
		{editor.TokenMeta, 0x800000, false},
		{editor.TokenTag, 0x0000ff, false},
		{editor.TokenLink, 0x0000ff, false},
		{editor.TokenStrong, 0x00ff00, false},
		{editor.TokenKeyword, 0x0000ff, true},
		{editor.TokenFunction, 0x0000b0, true},
		{editor.TokenType, 0x0000a0, true},
		{editor.TokenConstant, 0x000090, true},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold {
			t.Errorf("Rebol style %v = %+v (present %v), want color %06x bold %v", c.kind, st, ok, c.col, c.bold)
		}
	}
}

// TestSmalltalkLexSmalltalkParity checks the direct port of Lexilla's
// LexSmalltalk.cxx with BowPad's [SCLEX_SMALLTALK]/[lang_Smalltalk] setup:
// special selectors/Keyword sends/globals/literals, special characters and
// assignments, '$' characters, # symbol forms (special/symbol/word/binary
// selector/#'string'), radix/fraction/scaled-decimal/exponent numbers,
// binary selectors including -number, comment/string containment across lines,
// and the literal style mappings.
func TestSmalltalkLexSmalltalkParity(t *testing.T) {
	lang := languageForFile("x.st", "")
	if lang == nil || lang.Name != "Smalltalk" {
		t.Fatalf("languageForFile(x.st) = %v, want Smalltalk", lang)
	}
	single := func(line string, want editor.TokenKind) {
		t.Helper()
		toks, state := tokenizeLine(t, lang, line, 0)
		if state != 0 {
			t.Errorf("Smalltalk %q state = %d, want 0", line, state)
		}
		if len(toks) != 1 || toks[0].kind != want {
			t.Errorf("Smalltalk %q tokens = %+v, want single %v", line, toks, want)
		}
	}

	// Special selectors win over KWSEND; only identifiers with a captured ':'
	// are KWSEND; uppercase initials are GLOBAL; literals are exact lowercase.
	toks, _ := tokenizeLine(t, lang, "ifTrue:", 0)
	if !hasTokenKind(toks, "ifTrue:", editor.TokenProperty) {
		t.Errorf("Smalltalk special selector tokens = %+v, want TokenProperty", toks)
	}
	toks, _ = tokenizeLine(t, lang, "whileTrue", 0)
	if !hasTokenKind(toks, "whileTrue", editor.TokenProperty) {
		t.Errorf("Smalltalk no-colon special selector tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "at:put:", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenLink || toks[0].text != "at:put:" {
		t.Errorf("Smalltalk multi-part keyword send tokens = %+v, want merged KWSEND token", toks)
	}
	toks, _ = tokenizeLine(t, lang, "foo:", 0)
	if !hasTokenKind(toks, "foo:", editor.TokenLink) {
		t.Errorf("Smalltalk keyword send tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "Foo", 0)
	if !hasTokenKind(toks, "Foo", editor.TokenVariable) {
		t.Errorf("Smalltalk global tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "True", 0)
	if !hasTokenKind(toks, "True", editor.TokenVariable) {
		t.Errorf("Smalltalk True should be GLOBAL (case-sensitive literal), tokens = %+v", toks)
	}
	single("foo", editor.TokenText)
	single("true", editor.TokenFunction)
	single("self", editor.TokenType)
	single("super", editor.TokenConstant)
	single("nil", editor.TokenConstant)

	// Special characters: ':=' ASSIGN, '^' RETURN, others SPECIAL.
	toks, _ = tokenizeLine(t, lang, "x := y", 0)
	if !hasTokenKind(toks, ":=", editor.TokenStrong) {
		t.Errorf("Smalltalk assignment tokens = %+v", toks)
	}
	single("^", editor.TokenStrong)
	single("(", editor.TokenCode)
	single(":", editor.TokenCode)
	single(";", editor.TokenCode)
	single(".", editor.TokenCode)

	// Characters: '$' plus one rune -> CHARACTER style.
	single("$a", editor.TokenEscape)
	toks, _ = tokenizeLine(t, lang, "$é", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenEscape || toks[0].text != "$é" {
		t.Errorf("Smalltalk UTF-8 character tokens = %+v, want $é CHARACTER", toks)
	}

	// Comments and strings span lines; '' inside strings is an embedded quote.
	toks, _ = tokenizeLine(t, lang, `"comment"`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("Smalltalk comment tokens = %+v", toks)
	}
	toks, state := tokenizeLine(t, lang, `"open`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment || state != stComment {
		t.Errorf("Smalltalk open comment = %+v state=%d, want Comment state", toks, state)
	}
	toks, state = tokenizeLine(t, lang, `close" 42`, state)
	if !hasTokenKind(toks, `close"`, editor.TokenComment) || !hasTokenKind(toks, "42", editor.TokenNumber) || state != 0 {
		t.Errorf("Smalltalk comment continuation = %+v state=%d", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, `'a''b'`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || toks[0].text != `'a''b'` {
		t.Errorf("Smalltalk doubled-quote string tokens = %+v", toks)
	}
	toks, state = tokenizeLine(t, lang, `'open`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || state != stString {
		t.Errorf("Smalltalk open string = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, `close' 1`, state)
	if !hasTokenKind(toks, `close'`, editor.TokenString) || !hasTokenKind(toks, "1", editor.TokenNumber) || state != 0 {
		t.Errorf("Smalltalk string continuation = %+v state=%d", toks, state)
	}

	// Hash forms.
	single("#symbol", editor.TokenKeyword)
	toks, _ = tokenizeLine(t, lang, "#foo:bar:", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenKeyword || toks[0].text != "#foo:bar:" {
		t.Errorf("Smalltalk #word with colons tokens = %+v, want whole Symbol", toks)
	}
	toks, _ = tokenizeLine(t, lang, "#+", 0)
	if !hasTokenKind(toks, "#+", editor.TokenKeyword) {
		t.Errorf("Smalltalk # binary selector tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "#(", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenCode || toks[0].text != "#(" {
		t.Errorf("Smalltalk # special tokens = %+v, want #( SPECIAL", toks)
	}
	single(`#'a b'`, editor.TokenKeyword)
	single(`#'a''b'`, editor.TokenKeyword)
	toks, state = tokenizeLine(t, lang, `#'open`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenKeyword || state != stSymbolStringCont {
		t.Errorf("Smalltalk open symbol string = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, `close' 2`, state)
	if !hasTokenKind(toks, `close'`, editor.TokenKeyword) || !hasTokenKind(toks, "2", editor.TokenNumber) || state != 0 {
		t.Errorf("Smalltalk symbol string continuation = %+v state=%d", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, "#1", 0)
	if !hasTokenKind(toks, "#", editor.TokenKeyword) || !hasTokenKind(toks, "1", editor.TokenNumber) {
		t.Errorf("Smalltalk # then digit tokens = %+v", toks)
	}

	// Numbers: radix, fraction, scaled decimal, exponents, negative sign.
	for _, line := range []string{"16rFF", "-16rFF", "2r101.1", "1.5", "1.5e-3", "1d4", "1q+2", "1.5s2", "1s2"} {
		toks, _ = tokenizeLine(t, lang, line, 0)
		if len(toks) != 1 || toks[0].kind != editor.TokenNumber || toks[0].text != line {
			t.Errorf("Smalltalk number %q tokens = %+v, want single Number", line, toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, "1.", 0)
	if !hasTokenKind(toks, "1", editor.TokenNumber) || !hasTokenKind(toks, ".", editor.TokenCode) {
		t.Errorf("Smalltalk 1. tokens = %+v, want Number 1 and Special '.'", toks)
	}

	// Binary selector runs and -number vs '-' binary run.
	single("+", editor.TokenOperator)
	single("<=", editor.TokenOperator)
	single("--", editor.TokenOperator)
	single("-1", editor.TokenNumber)
	toks, _ = tokenizeLine(t, lang, "+1", 0)
	if !hasTokenKind(toks, "+", editor.TokenOperator) || !hasTokenKind(toks, "1", editor.TokenNumber) {
		t.Errorf("Smalltalk +1 tokens = %+v, want Binary '+' then Number", toks)
	}

	// Style table mappings, including the new SPECIAL/CHARACTER/SPEC SEL rows.
	styles := bowPadLanguageOverrides("Smalltalk")
	for _, c := range []struct {
		kind   editor.TokenKind
		col    uint32
		bold   bool
		italic bool
	}{
		{editor.TokenString, 0x808080, false, false},
		{editor.TokenNumber, 0xff8000, false, false},
		{editor.TokenComment, 0x008000, false, false},
		{editor.TokenKeyword, 0x0000ff, true, false},
		{editor.TokenOperator, 0x000080, true, false},
		{editor.TokenFunction, 0x0000b0, true, false},
		{editor.TokenType, 0x0000a0, true, false},
		{editor.TokenConstant, 0x000090, true, false},
		{editor.TokenVariable, 0x000000, true, false},
		{editor.TokenLink, 0x008000, false, false},
		{editor.TokenStrong, 0x000000, true, false},
		{editor.TokenCode, 0x800000, false, false},
		{editor.TokenEscape, 0x808080, false, false},
		{editor.TokenProperty, 0x0000ff, false, false},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold || st.Italic != c.italic {
			t.Errorf("Smalltalk style %v = %+v (present %v), want color %06x bold %v italic %v", c.kind, st, ok, c.col, c.bold, c.italic)
		}
	}
}

// TestIniLexPropsParity checks the direct port of Lexilla's LexProps.cxx with
// BowPad's [SCLEX_PROPERTIES]/[language] Ini setup: comment/section lines,
// leading-space handling (spaces coloured with the key/section/comment/@
// style), @ default-value lines, key/assignment/value segmentation, values
// with no assignment char staying default, and all six style mappings.
func TestIniLexPropsParity(t *testing.T) {
	for _, ext := range []string{".properties", ".session", ".ini", ".inf", ".url", ".cfg", ".cnf", ".aut", ".editorconfig", ".hsd", ".hdp", ".bplex"} {
		lang := languageForFile("file"+ext, "")
		if lang == nil || lang.Name != "Ini" || lang.Tokenizer == nil {
			t.Fatalf("languageForFile(file%s) = %v, want Ini", ext, lang)
		}
	}
	lang := languageForFile("settings.ini", "")

	for _, line := range []string{"# comment", "! comment", "; comment", "  # indented comment", "  !x", "  ;x"} {
		toks, _ := tokenizeLine(t, lang, line, 0)
		if len(toks) != 1 || toks[0].kind != editor.TokenComment || toks[0].text != line {
			t.Errorf("Ini comment %q tokens = %+v, want whole line Comment", line, toks)
		}
	}
	for _, line := range []string{"[section]", "  [section]"} {
		toks, _ := tokenizeLine(t, lang, line, 0)
		if len(toks) != 1 || toks[0].kind != editor.TokenHeading || toks[0].text != line {
			t.Errorf("Ini section %q tokens = %+v, want whole line Section", line, toks)
		}
	}
	toks, state := tokenizeLine(t, lang, "key = value", 0)
	if state != 0 || !hasTokenKind(toks, "key ", editor.TokenProperty) ||
		!hasTokenKind(toks, "=", editor.TokenStrong) || !hasTokenKind(toks, " value", editor.TokenText) {
		t.Errorf("Ini assignment tokens = %+v state=%d", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, "key: value", 0)
	if !hasTokenKind(toks, "key", editor.TokenProperty) || !hasTokenKind(toks, ":", editor.TokenStrong) ||
		!hasTokenKind(toks, " value", editor.TokenText) {
		t.Errorf("Ini colon assignment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "  key = value", 0)
	if !hasTokenKind(toks, "  key ", editor.TokenProperty) || !hasTokenKind(toks, "=", editor.TokenStrong) {
		t.Errorf("Ini indented key tokens = %+v, want leading spaces in Key style", toks)
	}
	toks, _ = tokenizeLine(t, lang, "=value", 0)
	if !hasTokenKind(toks, "=", editor.TokenStrong) || !hasTokenKind(toks, "value", editor.TokenText) {
		t.Errorf("Ini empty-key tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "no assignment here", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText {
		t.Errorf("Ini line without assignment = %+v, want whole line default", toks)
	}
	toks, _ = tokenizeLine(t, lang, "  @default = value", 0)
	if !hasTokenKind(toks, "  @", editor.TokenMeta) || !hasTokenKind(toks, "default = value", editor.TokenText) {
		t.Errorf("Ini @ default-value tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "key = value # not comment", 0)
	if !hasTokenKind(toks, " value # not comment", editor.TokenText) || hasTokenKind(toks, "# not comment", editor.TokenComment) {
		t.Errorf("Ini inline # in value = %+v, want value all default", toks)
	}
	toks, _ = tokenizeLine(t, lang, "   ", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText {
		t.Errorf("Ini whitespace-only tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "", 0)
	if len(toks) != 0 {
		t.Errorf("Ini empty line tokens = %+v", toks)
	}

	kindCases := map[int]editor.TokenKind{
		propsDefault:    editor.TokenText,
		propsComment:    editor.TokenComment,
		propsSection:    editor.TokenHeading,
		propsAssignment: editor.TokenStrong,
		propsDefVal:     editor.TokenMeta,
		propsKey:        editor.TokenProperty,
	}
	for style, want := range kindCases {
		if got := propsKindForStyle(style); got != want {
			t.Errorf("propsKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("Ini")
	for _, c := range []struct {
		kind editor.TokenKind
		col  uint32
		bold bool
	}{
		{editor.TokenText, 0x000000, false},
		{editor.TokenComment, 0x008000, false},
		{editor.TokenHeading, 0xff8000, false},
		{editor.TokenStrong, 0x800000, true},
		{editor.TokenMeta, 0x804000, false},
		{editor.TokenProperty, 0x000090, true},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold {
			t.Errorf("Ini style %v = %+v (present %v), want color %06x bold %v", c.kind, st, ok, c.col, c.bold)
		}
	}
}

// TestPoLexPOParity checks the direct port of Lexilla's LexPO.cxx: comment
// variants (#, #., #:, #,), FLAGS→FUZZY recolor, leading whitespace
// handling, msgid/msgstr/msgctxt and plural/index prefixes, continuation
// text chosen from the carried line state, escaped quotes, EOL text states,
// ERROR for unexpected text/orphaned strings, and all 16 style mappings.
func TestPoLexPOParity(t *testing.T) {
	po := languageForFile("x.po", "")
	if po == nil || po.Name != "PO" {
		t.Fatalf("languageForFile(x.po) = %v, want PO", po)
	}
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"# translator", "# translator", editor.TokenComment},
		{"#. programmer", "#. programmer", editor.TokenComment},
		{"#: src/a.c:1", "#: src/a.c:1", editor.TokenString},
		{"#, c-format", "#, c-format", editor.TokenMeta},
		{"#, fuzzy", "#, fuzzy", editor.TokenStrong},
		{"#, c-format, fuzzy", "#, c-format, fuzzy", editor.TokenStrong},
	} {
		toks, _ := tokenizeLine(t, po, tc.line, 0)
		if len(toks) != 1 || toks[0].kind != tc.kind || toks[0].text != tc.text {
			t.Errorf("PO comment %q tokens = %+v, want single %q %v", tc.line, toks, tc.text, tc.kind)
		}
	}
	// Leading whitespace is skipped for classification and stays Default while
	// the rest of the line gets its style.
	toks, state := tokenizeLine(t, po, `  msgid "Hello"`, 0)
	if !hasTokenKind(toks, "  ", editor.TokenText) || !hasTokenKind(toks, "msgid", editor.TokenKeyword) ||
		!hasTokenKind(toks, `"Hello"`, editor.TokenVariable) || state != poMsgIDText {
		t.Errorf("PO indented msgid tokens = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, po, `msgid_plural "items"`, 0)
	if !hasTokenKind(toks, "msgid_plural", editor.TokenKeyword) || !hasTokenKind(toks, `"items"`, editor.TokenVariable) || state != poMsgIDText {
		t.Errorf("PO msgid_plural tokens = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, po, `msgstr[1] "y"`, 0)
	if !hasTokenKind(toks, "msgstr[1]", editor.TokenFunction) || !hasTokenKind(toks, `"y"`, editor.TokenEscape) || state != poMsgStrText {
		t.Errorf("PO msgstr index tokens = %+v state=%d", toks, state)
	}
	// Blank lines keep the carried state unless it was COMMENT; a comment line
	// resets the line state so a following quoted line becomes ERROR.
	toks, state = tokenizeLine(t, po, ``, state)
	if len(toks) != 0 || state != poMsgStrText {
		t.Errorf("PO blank line = %+v state=%d, want preserved MsgStrText", toks, state)
	}
	toks, state = tokenizeLine(t, po, `" more"`, state)
	if !hasTokenKind(toks, `" more"`, editor.TokenEscape) || state != poMsgStrText {
		t.Errorf("PO msgstr continuation = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, po, `# comment`, 0)
	if !hasTokenKind(toks, "# comment", editor.TokenComment) || state != poComment {
		t.Errorf("PO comment state = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, po, `"orphan"`, state)
	if len(toks) != 1 || toks[0].kind != editor.TokenInvalid || state != poError {
		t.Errorf("PO orphaned string after comment = %+v state=%d, want Error", toks, state)
	}
	// Flags line leaves line state FLAGS (FUZZY recolor does not change line
	// state), so a following quoted line is also ERROR.
	_, state = tokenizeLine(t, po, `#, fuzzy`, 0)
	if state != poFlags {
		t.Errorf("PO fuzzy line state = %d, want FLAGS (%d)", state, poFlags)
	}
	toks, state = tokenizeLine(t, po, `"quoted"`, state)
	if len(toks) != 1 || toks[0].kind != editor.TokenInvalid || state != poError {
		t.Errorf("PO quoted after flags = %+v state=%d, want Error", toks, state)
	}
	// Escaped quote stays inside text; unclosed msgstr text gets the EOL style.
	toks, state = tokenizeLine(t, po, `msgid "a \" b"`, 0)
	if !hasTokenKind(toks, `"a \" b"`, editor.TokenVariable) || state != poMsgIDText {
		t.Errorf("PO escaped quote tokens = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, po, `msgstr "unterminated`, 0)
	if !hasTokenKind(toks, `"unterminated`, editor.TokenDeleted) || state != poMsgStrText {
		t.Errorf("PO unterminated msgstr text = %+v state=%d, want EOL style", toks, state)
	}
	// Unexpected bare text and inline '#' become ERROR.
	toks, state = tokenizeLine(t, po, `bogus`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenInvalid || state != poError {
		t.Errorf("PO bogus line = %+v state=%d, want Error", toks, state)
	}
	toks, _ = tokenizeLine(t, po, `msgid "x" # tail`, 0)
	if !hasTokenKind(toks, "# tail", editor.TokenInvalid) {
		t.Errorf("PO inline # tokens = %+v, want Error for non-line-start #", toks)
	}

	kindCases := map[int]editor.TokenKind{
		poDefault:           editor.TokenText,
		poComment:           editor.TokenComment,
		poProgrammerComment: editor.TokenComment,
		poMsgID:             editor.TokenKeyword,
		poMsgIDText:         editor.TokenVariable,
		poMsgIDTextEOL:      editor.TokenVariable,
		poMsgStr:            editor.TokenFunction,
		poMsgStrText:        editor.TokenEscape,
		poMsgStrTextEOL:     editor.TokenDeleted,
		poMsgCtxt:           editor.TokenType,
		poMsgCtxtText:       editor.TokenProperty,
		poMsgCtxtTextEOL:    editor.TokenProperty,
		poFuzzy:             editor.TokenStrong,
		poReference:         editor.TokenString,
		poFlags:             editor.TokenMeta,
		poError:             editor.TokenInvalid,
	}
	for style, want := range kindCases {
		if got := poKindForStyle(style); got != want {
			t.Errorf("poKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("PO")
	for _, c := range []struct {
		kind   editor.TokenKind
		col    uint32
		bold   bool
		italic bool
	}{
		{editor.TokenText, 0x000000, false, false},
		{editor.TokenComment, 0x008000, false, false},
		{editor.TokenKeyword, 0x000080, true, false},
		{editor.TokenVariable, 0x000080, false, false},
		{editor.TokenFunction, 0x000040, true, false},
		{editor.TokenEscape, 0x000040, false, false},
		{editor.TokenType, 0x800000, true, false},
		{editor.TokenProperty, 0x800000, false, false},
		{editor.TokenStrong, 0x008000, true, false},
		{editor.TokenString, 0x808080, false, false},
		{editor.TokenMeta, 0x804000, false, false},
		{editor.TokenDeleted, 0x808000, false, false},
		{editor.TokenInvalid, 0x008080, false, true},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold || st.Italic != c.italic {
			t.Errorf("PO style %v = %+v (present %v), want color %06x bold %v italic %v", c.kind, st, ok, c.col, c.bold, c.italic)
		}
	}
}

// erlangTestStyles runs the LexErlang simulator directly so tests can inspect
// style ids that share one editor token kind (the five comment levels and
// UNKNOWN/default).
func erlangTestStyles(line string, init uint64) ([]int, uint64) {
	s := &erlangSim{
		line:     line,
		n:        len(line),
		styles:   make([]int, len(line)),
		state:    int(init & 31),
		oldStyle: erlangDefault,
	}
	s.run()
	return s.styles, uint64(s.state & 31)
}

// TestErlangLexErlangParity checks the direct port of Lexilla's LexErlang.cxx
// with BowPad's [SCLEX_ERLANG]/[lang_Erlang] word lists: comments (%/%%/%%%
// plus @doc/@macro documentation comments), reserved words, BIFs, function
// names, atoms and
// quoted atoms, node names, records/macros (quoted and unquoted), characters,
// strings across lines, radix/float/exponent numerals (including the signed
// single-digit exponent UNKNOWN quirk), '-' preprocessor/module attributes,
// module ':' prefixes, UNKNOWN state persistence, and all style mappings.
func TestErlangLexErlangParity(t *testing.T) {
	lang := languageForFile("x.erl", "")
	if lang == nil || lang.Name != "Erlang" || lang.LineComment != "%" || lang.Tokenizer == nil {
		t.Fatalf("languageForFile(x.erl) = %+v, want Erlang LexErlang port", lang)
	}
	if hrl := languageForFile("x.hrl", ""); hrl == nil || hrl.Name != "Erlang" {
		t.Errorf("languageForFile(x.hrl) = %v, want Erlang", hrl)
	}

	// Comment levels and documentation tags are visible in style ids.
	for _, tc := range []struct {
		line   string
		styles []int
	}{
		{"% comment", []int{erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment}},
		{"%% function", []int{erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction}},
		{"%%% module", []int{erlangCommentModule, erlangCommentModule, erlangCommentModule, erlangCommentModule, erlangCommentModule, erlangCommentModule, erlangCommentModule, erlangCommentModule, erlangCommentModule, erlangCommentModule}},
		{"%% @doc text", []int{erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentDoc, erlangCommentDoc, erlangCommentDoc, erlangCommentDoc, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction}},
		{"%%{@link foo} bar", []int{erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentDocMacro, erlangCommentDocMacro, erlangCommentDocMacro, erlangCommentDocMacro, erlangCommentDocMacro, erlangCommentDocMacro, erlangCommentDocMacro, erlangCommentDocMacro, erlangCommentDocMacro, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction, erlangCommentFunction}},
		{"% @doc text", []int{erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment, erlangComment}},
	} {
		styles, _ := erlangTestStyles(tc.line, 0)
		if len(styles) != len(tc.styles) {
			t.Fatalf("Erlang styles(%q) len = %d, want %d", tc.line, len(styles), len(tc.styles))
		}
		for i := range tc.styles {
			if styles[i] != tc.styles[i] {
				t.Errorf("Erlang styles(%q)[%d] = %d, want %d (all %v)", tc.line, i, styles[i], tc.styles[i], styles)
				break
			}
		}
	}

	// Plain comments are one comment token and do not leak state.
	for _, line := range []string{"% comment", "%% function", "%%% module", "%% @doc text"} {
		toks, st := tokenizeLine(t, lang, line, 0)
		if len(toks) != 1 || toks[0].kind != editor.TokenComment || st != erlangDefault {
			t.Errorf("Erlang comment %q tokens=%+v state=%d", line, toks, st)
		}
	}

	// Basic words, atoms, BIFs, function names, variables and operators.
	toks, state := tokenizeLine(t, lang, "case Foo of foo() -> ok end.", 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"case", editor.TokenKeyword},
		{"Foo", editor.TokenVariable},
		{"of", editor.TokenKeyword},
		{"foo", editor.TokenStrong}, // function name $(CLASSNAME)
		{"()", editor.TokenOperator},
		{"ok", editor.TokenProperty}, // atom $(KEYWORD2)
		{"end", editor.TokenKeyword},
		{".", editor.TokenOperator},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Erlang token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	if state != erlangDefault {
		t.Errorf("Erlang basic line state = %d, want default", state)
	}
	toks, _ = tokenizeLine(t, lang, "abs(X)", 0)
	if !hasTokenKind(toks, "abs", editor.TokenFunction) || !hasTokenKind(toks, "X", editor.TokenVariable) {
		t.Errorf("Erlang BIF tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "foo:bar", 0)
	if !hasTokenKind(toks, "foo:", editor.TokenStrong) || !hasTokenKind(toks, "bar", editor.TokenProperty) {
		t.Errorf("Erlang module prefix tokens = %+v", toks)
	}
	// '-' followed by non-digit starts PREPROCESSOR; '->' therefore yields
	// DEFAULT '-' and OPERATOR '>', while '+' alone stays DEFAULT.
	toks, _ = tokenizeLine(t, lang, "a -> b + c", 0)
	if !hasTokenKind(toks, ">", editor.TokenOperator) {
		t.Errorf("Erlang default operators tokens = %+v", toks)
	}
	for _, tok := range toks {
		if tok.kind == editor.TokenOperator && strings.Contains(tok.text, "+") {
			t.Errorf("Erlang '+' should stay DEFAULT, got operator token %+v", toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, "a = b * c", 0)
	if !hasTokenKind(toks, "=", editor.TokenOperator) || !hasTokenKind(toks, "*", editor.TokenOperator) {
		t.Errorf("Erlang operator tokens = %+v", toks)
	}

	// Quoted atoms, node names, records, macros and characters.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"'quoted atom'", "'quoted atom'", editor.TokenProperty},
		{"foo@bar", "foo@bar", editor.TokenConstant},
		{"'foo@bar'", "'foo@bar'", editor.TokenType},
		{"#record{}", "#record", editor.TokenType},
		{"#'quoted record'", "#'quoted record'", editor.TokenType},
		{"?MACRO", "?MACRO", editor.TokenMeta},
		{"?'quoted macro'", "?'quoted macro'", editor.TokenMeta},
		{"$a", "$a", editor.TokenString},
		{"$\\n", "$\\n", editor.TokenString},
	} {
		toks, st := tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Erlang %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
		if st != erlangDefault && tc.line[0] != '#' && tc.line[0] != '?' && tc.line[0] != '\'' {
			t.Errorf("Erlang %q state = %d, want default", tc.line, st)
		}
	}

	// Strings can span lines; closing quote resets to DEFAULT and the rest of
	// the line is classified normally.
	toks, state = tokenizeLine(t, lang, `"unterminated`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || state != erlangString {
		t.Errorf("Erlang open string tokens=%+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, `rest" case`, state)
	if !hasTokenKind(toks, `rest"`, editor.TokenString) || !hasTokenKind(toks, "case", editor.TokenKeyword) || state != erlangDefault {
		t.Errorf("Erlang closed string tokens=%+v state=%d", toks, state)
	}

	// Numerals: decimal, radix, floats, unsigned exponents, signs, invalid
	// radix digits, and the signed single-digit exponent UNKNOWN quirk.
	for _, tc := range []struct {
		line string
		text string
		kind editor.TokenKind
	}{
		{"123", "123", editor.TokenNumber},
		{"16#FF", "16#FF", editor.TokenNumber},
		{"2#101", "2#101", editor.TokenNumber},
		{"1.25", "1.25", editor.TokenNumber},
		{"1e10", "1e10", editor.TokenNumber},
		{"-42", "-42", editor.TokenNumber},
		{"+42", "+42", editor.TokenNumber},
		{"1e-55", "1e-55", editor.TokenNumber},
		{"1e-5", "1e-5", editor.TokenText}, // LexErlang skips the only digit after a signed exponent
		{"2#2", "2#", editor.TokenText},    // invalid base digit leaves prefix UNKNOWN
		{"2#2", "2", editor.TokenNumber},
	} {
		toks, _ = tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, tc.kind) {
			t.Errorf("Erlang numeral %q token %q kind %v missing from %+v", tc.line, tc.text, tc.kind, toks)
		}
	}

	// Preprocessor directives and module attributes use exact Keywords3/4.
	toks, state = tokenizeLine(t, lang, "-module(foo).", 0)
	if !hasTokenKind(toks, "-module", editor.TokenStrong) || !hasTokenKind(toks, "foo", editor.TokenProperty) || state != erlangDefault {
		t.Errorf("Erlang -module tokens=%+v state=%d", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, "-define(X, 1).", 0)
	if !hasTokenKind(toks, "-define", editor.TokenMeta) || !hasTokenKind(toks, "X", editor.TokenVariable) {
		t.Errorf("Erlang -define tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "-behaviour(gen_server).", 0)
	if !hasTokenKind(toks, "-behaviour", editor.TokenStrong) || !hasTokenKind(toks, "gen_server", editor.TokenProperty) {
		t.Errorf("Erlang -behaviour tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "-unknown(1).", 0)
	if !hasTokenKind(toks, "-unknown", editor.TokenText) {
		t.Errorf("Erlang -unknown tokens = %+v", toks)
	}

	// 'foo: bar' sets UNKNOWN without resetting; LexErlang never leaves
	// UNKNOWN in later lines because sc.state is the only carried state.
	toks, state = tokenizeLine(t, lang, "foo: bar", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText || toks[0].text != "foo: bar" || state != erlangUnknown {
		t.Errorf("Erlang colon-space tokens=%+v state=%d, want UNKNOWN", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "case x.", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenText || toks[0].text != "case x." || state != erlangUnknown {
		t.Errorf("Erlang line after UNKNOWN tokens=%+v state=%d, want still UNKNOWN", toks, state)
	}

	// An unclosed quoted atom leaves sc.state UNKNOWN too.
	toks, state = tokenizeLine(t, lang, "'unterminated", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText || state != erlangUnknown {
		t.Errorf("Erlang unclosed quoted atom tokens=%+v state=%d, want UNKNOWN", toks, state)
	}

	// Style id to token kind mapping and print colors/attributes.
	kindCases := map[int]editor.TokenKind{
		erlangDefault:         editor.TokenText,
		erlangUnknown:         editor.TokenText,
		erlangComment:         editor.TokenComment,
		erlangCommentFunction: editor.TokenComment,
		erlangCommentModule:   editor.TokenComment,
		erlangCommentDoc:      editor.TokenComment,
		erlangCommentDocMacro: editor.TokenComment,
		erlangVariable:        editor.TokenVariable,
		erlangNumber:          editor.TokenNumber,
		erlangKeyword:         editor.TokenKeyword,
		erlangString:          editor.TokenString,
		erlangCharacter:       editor.TokenString,
		erlangOperator:        editor.TokenOperator,
		erlangAtom:            editor.TokenProperty,
		erlangAtomQuoted:      editor.TokenProperty,
		erlangFunctionName:    editor.TokenStrong,
		erlangModules:         editor.TokenStrong,
		erlangModulesAtt:      editor.TokenStrong,
		erlangMacro:           editor.TokenMeta,
		erlangPreproc:         editor.TokenMeta,
		erlangMacroQuoted:     editor.TokenMeta,
		erlangRecord:          editor.TokenType,
		erlangRecordQuoted:    editor.TokenType,
		erlangNodeNameQuoted:  editor.TokenType,
		erlangNodeName:        editor.TokenConstant,
		erlangBIFs:            editor.TokenFunction,
	}
	for style, want := range kindCases {
		if got := erlangKindForStyle(style); got != want {
			t.Errorf("erlangKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	styles := bowPadLanguageOverrides("Erlang")
	for _, c := range []struct {
		kind   editor.TokenKind
		col    uint32
		bold   bool
		italic bool
	}{
		{editor.TokenText, 0x000000, false, false},
		{editor.TokenComment, 0x008000, false, false},
		{editor.TokenVariable, 0x000050, false, true},
		{editor.TokenNumber, 0xff8000, false, false},
		{editor.TokenKeyword, 0x0000ff, true, false},
		{editor.TokenString, 0x808080, false, false},
		{editor.TokenOperator, 0x000080, true, false},
		{editor.TokenProperty, 0x0000b0, true, false},
		{editor.TokenStrong, 0x000000, true, false},
		{editor.TokenMeta, 0x804000, false, false},
		{editor.TokenType, 0x0000a0, true, false},
		{editor.TokenConstant, 0x000090, true, false},
		{editor.TokenFunction, 0x0000ff, true, false},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Bold != c.bold || st.Italic != c.italic {
			t.Errorf("Erlang style %v = %+v (present %v), want color %06x bold %v italic %v", c.kind, st, ok, c.col, c.bold, c.italic)
		}
	}
}

// TestJSONLexJSONParity checks the direct port of Lexilla's LexJSON with
// BowPad's defaults (allowComments=false, escapeSequence=false) and
// Properties.ini [lang_JSON] word lists: property-name lookahead, operators,
// strings/escapes, StringEOL line-end state and reset, URI/LD-keyword/compact
// IRI detection, keywords (case-sensitive), per-character number state with
// Error for invalid tokens, and all [SCLEX_JSON] style mappings.
func TestJSONLexJSONParity(t *testing.T) {
	lang := languageForFile("x.json", "")
	if lang == nil || lang.Name != "JSON" {
		t.Fatalf("languageForFile(x.json) = %v, want JSON", lang)
	}
	singleKind := func(line string, want editor.TokenKind) {
		t.Helper()
		toks, state := tokenizeLine(t, lang, line, 0)
		if state != 0 {
			t.Errorf("JSON %q state = %d, want 0", line, state)
		}
		if len(toks) != 1 || toks[0].kind != want {
			t.Errorf("JSON %q tokens = %+v, want single %v", line, toks, want)
		}
	}

	toks, state := tokenizeLine(t, lang, `{"key": "value", "n": 123}`, 0)
	if state != 0 {
		t.Errorf("object state = %d, want 0", state)
	}
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"{", editor.TokenOperator},
		{`"key"`, editor.TokenProperty},
		{":", editor.TokenOperator},
		{`"value"`, editor.TokenString},
		{",", editor.TokenOperator},
		{`"n"`, editor.TokenProperty},
		{"123", editor.TokenNumber},
		{"}", editor.TokenOperator},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("JSON object token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}

	// Keywords are exact case and must match the whole word; invalid words
	// enter Error until line end.
	singleKind("true", editor.TokenKeyword)
	singleKind("false", editor.TokenKeyword)
	singleKind("null", editor.TokenKeyword)
	singleKind("TRUE", editor.TokenInvalid)
	singleKind("True", editor.TokenInvalid)
	singleKind("truex", editor.TokenInvalid)
	singleKind("x", editor.TokenInvalid)
	singleKind("// comment", editor.TokenInvalid) // allowComments=false
	singleKind("/* comment */", editor.TokenInvalid)

	// Numbers: Value context permits leading sign; digits after a number
	// character are Number, invalid alphanumeric suffix becomes Error.
	toks, _ = tokenizeLine(t, lang, `{"n": -1.5e+2}`, 0)
	if !hasTokenKind(toks, "-1.5e+2", editor.TokenNumber) {
		t.Errorf("JSON signed/exponent number tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `{1}`, 0)
	if !hasTokenKind(toks, "1", editor.TokenNumber) {
		t.Errorf("JSON number after operator tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "1e", 0)
	if !hasTokenKind(toks, "1", editor.TokenNumber) || !hasTokenKind(toks, "e", editor.TokenInvalid) {
		t.Errorf("JSON invalid exponent tokens = %+v, want Number 1 then Error e", toks)
	}
	toks, _ = tokenizeLine(t, lang, "1a", 0)
	if !hasTokenKind(toks, "1", editor.TokenNumber) || !hasTokenKind(toks, "a", editor.TokenInvalid) {
		t.Errorf("JSON invalid suffix tokens = %+v, want Number 1 then Error a", toks)
	}

	// Strings: escapeSequence is false, so backslash escapes stay inside the
	// String token (the escaped char is skipped, not styled separately).
	singleKind(`"a\nb"`, editor.TokenString)
	singleKind(`"a\"b"`, editor.TokenString)
	toks, _ = tokenizeLine(t, lang, `{"url": "https://example.com/a?b=c"}`, 0)
	if !hasTokenKind(toks, "https://example.com/a?b=c", editor.TokenLink) || !hasTokenKind(toks, `"url"`, editor.TokenProperty) {
		t.Errorf("JSON URI tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `"@context": 1`, 0)
	if !hasTokenKind(toks, "@context", editor.TokenStrong) || !hasTokenKind(toks, `"`, editor.TokenProperty) || !hasTokenKind(toks, "1", editor.TokenNumber) {
		t.Errorf("JSON-LD keyword tokens = %+v, want Property quote, @context LDKeyword, quote Property", toks)
	}
	// Compact IRI: one colon, only alpha/$/_/- otherwise; whole string including
	// quotes is CompactIRI. Two colons, space or digit disable it.
	singleKind(`"ex:term"`, editor.TokenHeading)
	singleKind(`"a:b:c"`, editor.TokenString)
	singleKind(`"a b:c"`, editor.TokenString)
	singleKind(`"a1:b"`, editor.TokenString)

	// Property name lookahead: only strings followed by optional spaces and a
	// colon within the limits are PropertyName.
	toks, _ = tokenizeLine(t, lang, `"key" : 1`, 0)
	if !hasTokenKind(toks, `"key"`, editor.TokenProperty) {
		t.Errorf("JSON property with space before colon tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `"key" x`, 0)
	if !hasTokenKind(toks, `"key"`, editor.TokenString) {
		t.Errorf("JSON string not followed by colon tokens = %+v, want String", toks)
	}
	// Long property names (>100 chars) are not detected.
	longKey := `"` + strings.Repeat("a", 101) + `": 1`
	toks, _ = tokenizeLine(t, lang, longKey, 0)
	if !hasTokenKind(toks, `"`+strings.Repeat("a", 101)+`"`, editor.TokenString) {
		t.Errorf("JSON long property name should stay String: %+v", toks)
	}

	// Unterminated strings become STRINGEOL (white on red) and reset at the
	// start of the next line (or on an empty line).
	toks, state = tokenizeLine(t, lang, `"unterminated`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenDeleted || state != jsonStringEOL {
		t.Errorf("JSON unterminated string = %+v state=%d, want StringEOL token and state", toks, state)
	}
	toks, state = tokenizeLine(t, lang, ``, state)
	if len(toks) != 0 || state != jsonDefault {
		t.Errorf("JSON empty line after StringEOL = %+v state=%d, want reset Default", toks, state)
	}
	toks, state = tokenizeLine(t, lang, `"unterminated`, 0)
	toks, state = tokenizeLine(t, lang, `"ok"`, state)
	if !hasTokenKind(toks, `"ok"`, editor.TokenString) || state != jsonDefault {
		t.Errorf("JSON recovery after StringEOL = %+v state=%d, want String ok", toks, state)
	}

	// Backslash at end of line skips the line ending, so String continues on
	// the next line rather than becoming StringEOL.
	toks, state = tokenizeLine(t, lang, `"abc\`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || state != jsonString {
		t.Errorf("JSON trailing backslash = %+v state=%d, want String state carried across line", toks, state)
	}
	toks, state = tokenizeLine(t, lang, `def"`, state)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || state != jsonDefault {
		t.Errorf("JSON continued string = %+v state=%d, want String then Default", toks, state)
	}

	// Print/editor style table for all 14 [SCLEX_JSON] entries.
	styles := bowPadLanguageOverrides("JSON")
	checks := []struct {
		kind   editor.TokenKind
		col    uint32
		bg     uint32
		bold   bool
		italic bool
	}{
		{editor.TokenText, 0x000000, 0, false, false},
		{editor.TokenNumber, 0xff8000, 0, false, false},
		{editor.TokenString, 0x800000, 0, false, false},
		{editor.TokenDeleted, 0xffffff, 0xff0000, false, false}, // STRINGEOL
		{editor.TokenProperty, 0x880ae8, 0, false, false},
		{editor.TokenEscape, 0x0b982e, 0, false, false},
		{editor.TokenComment, 0x008000, 0, false, false},
		{editor.TokenOperator, 0x18644a, 0, false, false},
		{editor.TokenLink, 0x0000ff, 0, false, false},    // URI
		{editor.TokenHeading, 0xd137c1, 0, false, false}, // COMPACTIRI
		{editor.TokenKeyword, 0x0000ff, 0, true, false},  // KEYWORD
		{editor.TokenStrong, 0x0000b0, 0, true, false},   // LDKEYWORD
		{editor.TokenInvalid, 0x008080, 0, false, true},  // ERROR
	}
	for _, c := range checks {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Background != c.bg || st.Bold != c.bold || st.Italic != c.italic {
			t.Errorf("JSON style %v = %+v (present %v), want color %06x bg %06x bold %v italic %v", c.kind, st, ok, c.col, c.bg, c.bold, c.italic)
		}
	}
}

// TestAutoHotkeyLexAHKParity checks the direct port of BowPad's custom LexAHK:
// exact-case Properties.ini word lists, default-coloured plain identifiers,
// labels/hotkeys/hotstrings, comments, escapes/strings, continuation sections,
// variable references (including Style19 Error colours for VarRefKw and the
// default Style20 Error fallback), and expression/hex-number handling.
func TestAutoHotkeyLexAHKParity(t *testing.T) {
	lang := languageForFile("x.ahk", "")
	if lang == nil || lang.Name != "AutoHotkey" {
		t.Fatalf("languageForFile(x.ahk) = %v, want AutoHotkey", lang)
	}
	singleKind := func(line string, want editor.TokenKind) {
		t.Helper()
		toks, state := tokenizeLine(t, lang, line, 0)
		if state != 0 {
			t.Errorf("AHK %q state = %d, want 0", line, state)
		}
		if len(toks) != 1 || toks[0].kind != want {
			t.Errorf("AHK %q tokens = %+v, want single %v", line, toks, want)
		}
	}
	// WordList::InList is case-sensitive and LexAHK never lowercases currentWord.
	singleKind("plainVar", editor.TokenText)
	singleKind("sleep", editor.TokenText)
	singleKind("Sleep", editor.TokenKeyword)
	singleKind("SendInput", editor.TokenFunction)
	singleKind("StrLen", editor.TokenType)
	singleKind("#NoEnv", editor.TokenMeta)
	singleKind("#noenv", editor.TokenText)
	singleKind("A_ScriptName", editor.TokenCode)
	singleKind("LButton", editor.TokenInserted)
	singleKind("ByRef", editor.TokenLink)
	singleKind("; alone", editor.TokenComment)
	singleKind("x;nospace", editor.TokenText)

	toks, state := tokenizeLine(t, lang, "MyLabel:", 0)
	if len(toks) != 2 || !hasTokenKind(toks, "MyLabel", editor.TokenHeading) ||
		!hasTokenKind(toks, ":", editor.TokenOperator) || state != 0 {
		t.Errorf("AHK label tokens = %+v state=%d, want MyLabel Heading + ':' Operator", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, "  MyLabel: ; c", 0)
	if !hasTokenKind(toks, "MyLabel", editor.TokenHeading) || !hasTokenKind(toks, ": ", editor.TokenOperator) && !hasTokenKind(toks, ":", editor.TokenOperator) ||
		!hasTokenKind(toks, "; c", editor.TokenComment) {
		t.Errorf("AHK indented label/comment tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "x ; after space", 0)
	if !hasTokenKind(toks, "; after space", editor.TokenComment) {
		t.Errorf("AHK inline comment tokens = %+v, want comment after space", toks)
	}

	// Hotkey: known key recoloured from Identifier to KeysButtons; :: is a
	// two-character SyntaxOperator.
	toks, _ = tokenizeLine(t, lang, "F2::SendInput, x", 0)
	if !hasTokenKind(toks, "F2", editor.TokenInserted) || !hasTokenKind(toks, "::", editor.TokenOperator) ||
		!hasTokenKind(toks, "SendInput", editor.TokenFunction) {
		t.Errorf("AHK hotkey tokens = %+v", toks)
	}
	// Hotstring: ::btw:: leaves the trigger and replacement in Label style.
	toks, state = tokenizeLine(t, lang, "::btw::By the way", 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"::", editor.TokenOperator},
		{"btw", editor.TokenHeading},
		{"By the way", editor.TokenString}, // second :: sets bIsHotkey, nextState String
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("AHK hotstring token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	if state&31 != ahkLabel {
		t.Errorf("AHK hotstring end state = %d, want Label for the line-end hotstring branch", state&31)
	}
	toks, _ = tokenizeLine(t, lang, "plain", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenText {
		t.Errorf("AHK line after hotstring = %+v, want state reset to default", toks)
	}

	// Block comments only start/end at line start (after optional spaces).
	toks, state = tokenizeLine(t, lang, "/* open", 0)
	if state&31 != ahkCommentBlock || len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("AHK block comment open = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "still */ x", state)
	if state&31 != ahkCommentBlock || len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("AHK block comment mid-line close = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "  */ x", state)
	if state&31 != ahkDefault || !hasTokenKind(toks, "  */", editor.TokenComment) || !hasTokenKind(toks, " x", editor.TokenText) {
		t.Errorf("AHK block comment line-start close = %+v state=%d", toks, state)
	}
	toks, _ = tokenizeLine(t, lang, "x /* not comment", 0)
	if !hasTokenKind(toks, "/*", editor.TokenRegexp) {
		t.Errorf("AHK mid-line /* tokens = %+v, want ExpressionOperator", toks)
	}

	// Escapes and expression strings (doubled quote escapes).
	toks, _ = tokenizeLine(t, lang, "\"hello `n world\"", 0)
	if !hasTokenKind(toks, "`n", editor.TokenEscape) || !hasTokenKind(toks, ` world"`, editor.TokenString) {
		t.Errorf("AHK escape tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, `x := "a ""b"""`, 0)
	if !hasTokenKind(toks, `"a ""b"""`, editor.TokenString) {
		t.Errorf("AHK doubled-quote string tokens = %+v", toks)
	}

	// Continuation section: '(' at line start enters String across lines until
	// a line with only spaces then ')'.
	toks, state = tokenizeLine(t, lang, "(", 0)
	if !hasTokenKind(toks, "(", editor.TokenOperator) || state&(1<<5) == 0 || state&31 != ahkString {
		t.Errorf("AHK continuation open tokens = %+v state=%d", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "body line", state)
	if len(toks) != 1 || toks[0].kind != editor.TokenString || state&(1<<5) == 0 {
		t.Errorf("AHK continuation body tokens = %+v state=%d, want String and continuation bit", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "  ) after", state)
	if state&(1<<5) != 0 || state&31 != ahkDefault ||
		!hasTokenKind(toks, "  ", editor.TokenString) || !hasTokenKind(toks, ")", editor.TokenOperator) ||
		!hasTokenKind(toks, " after", editor.TokenText) {
		t.Errorf("AHK continuation close tokens = %+v state=%d", toks, state)
	}

	// Variable references: % SynOperator, inside VarRef; built-in variable names
	// become VarRefKw, mapped through Properties.ini Style19 (Error colours).
	toks, _ = tokenizeLine(t, lang, "%value%", 0)
	if !hasTokenKind(toks, "value", editor.TokenProperty) || len(toks) != 3 {
		t.Errorf("AHK varref tokens = %+v, want %%, value, %%", toks)
	}
	toks, _ = tokenizeLine(t, lang, "%A_ScriptName%", 0)
	if !hasTokenKind(toks, "A_ScriptName", editor.TokenInvalid) || !hasTokenKind(toks, "%", editor.TokenOperator) {
		t.Errorf("AHK VarRefKw tokens = %+v, want TokenInvalid per Properties Style19", toks)
	}

	// Expression operators and hex numbers.
	toks, _ = tokenizeLine(t, lang, "x := 4 + 5", 0)
	if !hasTokenKind(toks, ":=", editor.TokenOperator) || !hasTokenKind(toks, "+", editor.TokenRegexp) ||
		!hasTokenKind(toks, "4", editor.TokenNumber) || !hasTokenKind(toks, "x ", editor.TokenText) {
		t.Errorf("AHK expression tokens = %+v", toks)
	}
	toks, _ = tokenizeLine(t, lang, "x 0x1f", 0)
	if !hasTokenKind(toks, "0x1f", editor.TokenNumber) {
		t.Errorf("AHK hex number tokens = %+v", toks)
	}

	// Style mapping: 21 lexer styles but only Style0..Style19 in Properties.ini.
	if got := ahkKindForStyle(ahkVarRefKw); got != editor.TokenInvalid {
		t.Errorf("ahkKindForStyle(VarRefKw) = %v, want TokenInvalid (Style19 Error colours)", got)
	}
	if got := ahkKindForStyle(ahkError); got != editor.TokenText {
		t.Errorf("ahkKindForStyle(Error) = %v, want TokenText (no Style20)", got)
	}
	if got := ahkKindForStyle(ahkWordUd); got != editor.TokenStrong {
		t.Errorf("ahkKindForStyle(WordUd) = %v, want TokenStrong (Style18 VariableKeyword)", got)
	}
}

// TestSnippetsLexSnippetsParity checks the direct port of BowPad's custom
// LexSnippets lexer: marker opening/closing rules, escaped carets, consecutive
// markers, Mark0 vs MarkNumber, end-of-line state transitions and state carried
// across lines.
func TestSnippetsLexSnippetsParity(t *testing.T) {
	lang := languageForFile("x.snippets", "")
	if lang == nil || lang.Name != "Snippets" {
		t.Fatalf("languageForFile(x.snippets) = %v, want Snippets", lang)
	}
	kindChecks := map[int]editor.TokenKind{
		snippetsDefault:    editor.TokenText,
		snippetsCaretStart: editor.TokenMeta,
		snippetsCaretEnd:   editor.TokenMeta,
		snippetsMark:       editor.TokenLink,
		snippetsMarkNumber: editor.TokenVariable,
		snippetsMark0:      editor.TokenProperty,
	}
	for style, want := range kindChecks {
		if got := snippetsKindForStyle(style); got != want {
			t.Errorf("snippetsKindForStyle(%d) = %v, want %v", style, got, want)
		}
	}
	for style, want := range map[int]int{
		snippetsDefault:    snippetsDefault,
		snippetsCaretStart: snippetsCaretStart, // unreachable at EOL in practice
		snippetsCaretEnd:   snippetsDefault,
		snippetsMark:       snippetsMark,
		snippetsMarkNumber: snippetsMark,
		snippetsMark0:      snippetsMark,
	} {
		if got := snippetsStyleAfterEOL(style); got != want {
			t.Errorf("snippetsStyleAfterEOL(%d) = %d, want %d", style, got, want)
		}
	}

	toks, state := tokenizeLine(t, lang, "for ^1item^ in ^0list^", 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"for ", editor.TokenText},
		{"^", editor.TokenMeta},
		{"1", editor.TokenVariable},
		{"item", editor.TokenLink},
		{" in ", editor.TokenText},
		{"^", editor.TokenMeta},
		{"0", editor.TokenProperty},
		{"list", editor.TokenLink},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("Snippets token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	if state != 0 {
		t.Errorf("Snippets complete marker line state = %d, want 0", state)
	}

	toks, state = tokenizeLine(t, lang, `\^1escaped`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText || state != 0 {
		t.Errorf("Snippets escaped opening = %+v state=%d, want all default and state 0", toks, state)
	}

	// Unterminated marker carries Mark across lines; closing '^' is CaretEnd
	// and the line-ending char returns the state to Default.
	toks, state = tokenizeLine(t, lang, "^1open", 0)
	if !hasTokenKind(toks, "^", editor.TokenMeta) || !hasTokenKind(toks, "1", editor.TokenVariable) || !hasTokenKind(toks, "open", editor.TokenLink) {
		t.Errorf("Snippets unterminated marker tokens = %+v", toks)
	}
	if state != snippetsMark {
		t.Fatalf("Snippets unterminated state = %d, want %d", state, snippetsMark)
	}
	toks, state = tokenizeLine(t, lang, "", state)
	if state != snippetsMark || len(toks) != 0 {
		t.Errorf("Snippets empty continued line tokens = %+v state = %d, want state Mark", toks, state)
	}
	toks, state = tokenizeLine(t, lang, `st\^ill^`, state)
	if !hasTokenKind(toks, `st\^ill`, editor.TokenLink) || !hasTokenKind(toks, "^", editor.TokenMeta) {
		t.Errorf("Snippets continued marker tokens = %+v", toks)
	}
	if state != snippetsDefault {
		t.Errorf("Snippets closed marker EOL state = %d, want Default", state)
	}

	// Consecutive markers: closing CaretEnd followed by '^'+digit becomes
	// CaretStart in the same character position.
	toks, state = tokenizeLine(t, lang, "^1a^^2b^", 0)
	if !hasTokenKind(toks, "a", editor.TokenLink) || !hasTokenKind(toks, "b", editor.TokenLink) || state != snippetsDefault {
		t.Errorf("Snippets consecutive markers tokens = %+v state=%d", toks, state)
	}
	if !hasTokenKind(toks, "^^", editor.TokenMeta) || !hasTokenKind(toks, "2", editor.TokenVariable) {
		t.Errorf("Snippets consecutive markers tokens = %+v, want merged ^^ CaretEnd/CaretStart token and next marker", toks)
	}

	// CaretEnd followed by non-marker returns to Default for that character.
	toks, _ = tokenizeLine(t, lang, "^1a^x", 0)
	if !hasTokenKind(toks, "x", editor.TokenText) {
		t.Errorf("Snippets text after CaretEnd tokens = %+v, want trailing x default", toks)
	}

	// End of line after the digit: MarkNumber/Mark0 become Mark, while the
	// digit itself keeps its MarkNumber/Mark0 style.
	toks, state = tokenizeLine(t, lang, "^1", 0)
	if !hasTokenKind(toks, "1", editor.TokenVariable) || state != snippetsMark {
		t.Errorf("Snippets ^1 at EOL tokens = %+v state = %d, want MarkNumber token and state Mark", toks, state)
	}
	toks, state = tokenizeLine(t, lang, "^0", 0)
	if !hasTokenKind(toks, "0", editor.TokenProperty) || state != snippetsMark {
		t.Errorf("Snippets ^0 at EOL tokens = %+v state = %d, want Mark0 token and state Mark", toks, state)
	}
}

// TestLogLexLogParity checks the direct port of BowPad's custom LexLog:
// Properties.ini level token lists and word boundaries, first-occurrence
// behavior, later-list precedence, line-start Date state, trailing space in
// Date, number/hex/exponent validation and retroactive default recoloring,
// string/block closure rules, unclosed string/block line-end handling, and
// level-specific token kinds/backgrounds.
func TestLogLexLogParity(t *testing.T) {
	lang := languageForFile("x.log", "")
	if lang == nil || lang.Name != "Log" {
		t.Fatalf("languageForFile(x.log) = %v, want Log", lang)
	}

	// Level detection from the four Properties.ini token lists.
	singleKind := func(line string, want editor.TokenKind) {
		t.Helper()
		toks, state := tokenizeLine(t, lang, line, 123)
		if state != 0 {
			t.Errorf("Log %q state = %d, want 0", line, state)
		}
		if len(toks) != 1 || toks[0].kind != want {
			t.Errorf("Log %q tokens = %+v, want single %v", line, toks, want)
		}
	}
	var toks []tokView
	singleKind("plain message", editor.TokenText)
	singleKind("debug msg", editor.TokenText)
	singleKind("dbg msg", editor.TokenText)
	singleKind("debug warning msg", editor.TokenInserted) // warn overrides debug
	singleKind("warn error msg", editor.TokenVariable)    // error overrides warn
	singleKind("information msg", editor.TokenText)
	singleKind("err msg", editor.TokenVariable)
	singleKind("crit msg", editor.TokenVariable)
	singleKind("critical msg", editor.TokenVariable)
	singleKind("failed msg", editor.TokenVariable)
	singleKind("failure msg", editor.TokenVariable)
	singleKind("xdebug msg", editor.TokenText)   // first 'debug' occurrence fails boundary
	singleKind("debugger msg", editor.TokenText) // boundary after fails
	singleKind("warn warning msg", editor.TokenInserted)

	// Braces/brackets are also block tokens in LexLog, so check those level
	// list tokens as block plus default segments.
	toks, _ = tokenizeLine(t, lang, "{d} msg", 0)
	if !hasTokenKind(toks, "{d}", editor.TokenComment) || !hasTokenKind(toks, " msg", editor.TokenText) {
		t.Errorf("{d} log tokens = %+v, want base Block + Text", toks)
	}
	toks, _ = tokenizeLine(t, lang, "{e} msg", 0)
	if !hasTokenKind(toks, "{e}", editor.TokenProperty) || !hasTokenKind(toks, " msg", editor.TokenVariable) {
		t.Errorf("{e} log tokens = %+v, want ErrorBlock + ErrorDefault", toks)
	}
	toks, _ = tokenizeLine(t, lang, "xwarn {w} msg", 0)
	if !hasTokenKind(toks, "{w}", editor.TokenEmphasis) || !hasTokenKind(toks, " msg", editor.TokenInserted) {
		t.Errorf("xwarn {w} log tokens = %+v, want WarnBlock from {{w}} after xwarn", toks)
	}
	toks, _ = tokenizeLine(t, lang, "inf warning [x]", 0)
	if !hasTokenKind(toks, "[x]", editor.TokenEmphasis) || !hasTokenKind(toks, "inf warning ", editor.TokenInserted) {
		t.Errorf("inf warning [x] log tokens = %+v, want WarnBlock and WarnDefault", toks)
	}
	toks, _ = tokenizeLine(t, lang, `"error" msg`, 0)
	if !hasTokenKind(toks, `"error"`, editor.TokenEscape) || !hasTokenKind(toks, " msg", editor.TokenVariable) {
		t.Errorf("quoted error log tokens = %+v, want ErrorString + ErrorDefault", toks)
	}

	// Info/Warn/Error style groups for block/string/number/default.
	toks, _ = tokenizeLine(t, lang, `WARN 12:00:00 [x] bad 7 "s"`, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"WARN ", editor.TokenInserted}, // WarnDefault
		{"12", editor.TokenLink},        // WarnNumber (colon ends number)
		{"[x]", editor.TokenEmphasis},   // WarnBlock
		{"7", editor.TokenLink},
		{`"s"`, editor.TokenStrong}, // WarnString
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("WARN log token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, `ERROR (x) 0x1f "s"`, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"ERROR ", editor.TokenVariable},
		{"(x)", editor.TokenProperty}, // ErrorBlock
		{"0x1f", editor.TokenRegexp},  // ErrorNumber
		{`"s"`, editor.TokenEscape},   // ErrorString
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("ERROR log token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}

	// Line-start digit always starts Date, including trailing allowed chars,
	// and Date includes the trailing space when the next char is a block.
	toks, _ = tokenizeLine(t, lang, `2024-01-02 12:30:45 [main] value=42 "ok"`, 0)
	for _, w := range []struct {
		text string
		kind editor.TokenKind
	}{
		{"2024-01-02 12:30:45 ", editor.TokenMeta},
		{"[main]", editor.TokenComment},
		{"42", editor.TokenNumber},
		{`"ok"`, editor.TokenString},
	} {
		if !hasTokenKind(toks, w.text, w.kind) {
			t.Errorf("date log token %q kind %v missing from %+v", w.text, w.kind, toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, "2024-01-02", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenMeta || toks[0].text != "2024-01-02" {
		t.Errorf("date-only line = %+v, want single Date token", toks)
	}
	toks, _ = tokenizeLine(t, lang, "42abc", 0)
	if !hasTokenKind(toks, "42", editor.TokenMeta) || !hasTokenKind(toks, "abc", editor.TokenText) {
		t.Errorf("leading digits then letters = %+v, want Date 42 and default abc", toks)
	}
	toks, _ = tokenizeLine(t, lang, "1 x", 0)
	if !hasTokenKind(toks, "1 ", editor.TokenMeta) || !hasTokenKind(toks, "x", editor.TokenText) {
		t.Errorf("leading digit+space = %+v, want Date including trailing space", toks)
	}
	toks, _ = tokenizeLine(t, lang, "[main]", 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenComment {
		t.Errorf("leading block = %+v, want single Block token", toks)
	}

	// Numbers: valid forms stay Number, invalid alphanumeric suffixes recolor
	// the entire number to the default style.
	for _, line := range []string{`x 42 y`, `x 0x1f y`, `x -0x1f y`, `x -.5 y`, `x 1e-5 y`, `x 1.2.3 y`} {
		toks, _ = tokenizeLine(t, lang, line, 0)
		if len(toks) < 2 || toks[1].kind != editor.TokenNumber {
			t.Errorf("number line %q tokens = %+v, want second token Number", line, toks)
		}
	}
	toks, _ = tokenizeLine(t, lang, `x +3 y`, 0)
	if !hasTokenKind(toks, "+3", editor.TokenNumber) {
		t.Errorf("plus number tokens = %+v, want +3 Number", toks)
	}
	for _, line := range []string{`x 42abc y`, `x 0x1g y`, `x 1e y`} {
		toks, _ = tokenizeLine(t, lang, line, 0)
		if len(toks) != 1 || toks[0].kind != editor.TokenText || toks[0].text != line {
			t.Errorf("invalid number line %q tokens = %+v, want whole line default", line, toks)
		}
	}
	// 'e' with '+' is invalid, recolors "1e" default, then the digit after '+'
	// starts a fresh Number because the previous char '+' is non-alphanumeric.
	toks, _ = tokenizeLine(t, lang, `x 1e+5 y`, 0)
	if !hasTokenKind(toks, "x 1e+", editor.TokenText) || !hasTokenKind(toks, "5", editor.TokenNumber) {
		t.Errorf("1e+5 tokens = %+v, want default 1e+ then Number 5", toks)
	}

	// Strings: either quote closes, escaped quote stays, unclosed at EOL
	// recolors the whole pending string to default.
	toks, _ = tokenizeLine(t, lang, `msg "a b" c`, 0)
	if !hasTokenKind(toks, `"a b"`, editor.TokenString) {
		t.Errorf("string tokens = %+v, want quoted String", toks)
	}
	toks, _ = tokenizeLine(t, lang, `msg "a \" b" c`, 0)
	if !hasTokenKind(toks, `"a \" b"`, editor.TokenString) {
		t.Errorf("escaped quote tokens = %+v, want escaped quote inside String", toks)
	}
	toks, _ = tokenizeLine(t, lang, `msg "a'b" c`, 0)
	if !hasTokenKind(toks, `"a'`, editor.TokenString) || !hasTokenKind(toks, `b" c`, editor.TokenText) {
		t.Errorf("mixed quotes tokens = %+v, want String closed by the inner single quote", toks)
	}
	toks, _ = tokenizeLine(t, lang, `msg "open`, 0)
	if len(toks) != 1 || toks[0].kind != editor.TokenText || toks[0].text != `msg "open` {
		t.Errorf("unclosed string tokens = %+v, want whole line default", toks)
	}
	toks, _ = tokenizeLine(t, lang, `"a"5`, 0)
	if !hasTokenKind(toks, `"a"`, editor.TokenString) || !hasTokenKind(toks, "5", editor.TokenNumber) {
		t.Errorf("string then number tokens = %+v, want String then Number", toks)
	}

	// Blocks: matching closer closes, mismatched closer does not; unclosed
	// block keeps Block style through line end.
	for _, tc := range []struct {
		line string
		text string
	}{
		{`msg [a] b`, `[a]`},
		{`msg {a} b`, `{a}`},
		{`msg (a) b`, `(a)`},
		{`msg [a) b] c`, `[a) b]`},
		{`msg [a{b] c`, `[a{b]`},
		{`msg [open`, `[open`},
	} {
		toks, _ = tokenizeLine(t, lang, tc.line, 0)
		if !hasTokenKind(toks, tc.text, editor.TokenComment) {
			t.Errorf("block line %q tokens = %+v, want %q Block", tc.line, toks, tc.text)
		}
	}

	// Print/editor style checks for each level group's backgrounds.
	styles := bowPadLanguageOverrides("Log")
	for _, c := range []struct {
		kind editor.TokenKind
		col  uint32
		bg   uint32
	}{
		{editor.TokenText, 0x000000, 0},
		{editor.TokenComment, 0x808080, 0},
		{editor.TokenString, 0xff8000, 0},
		{editor.TokenNumber, 0x000080, 0},
		{editor.TokenMeta, 0x008030, 0},
		{editor.TokenInserted, 0x000000, 0xffffc0},
		{editor.TokenEmphasis, 0x808080, 0xffffc0},
		{editor.TokenStrong, 0xff8000, 0xffffc0},
		{editor.TokenLink, 0x000080, 0xffffc0},
		{editor.TokenCode, 0x008030, 0xffffc0},
		{editor.TokenVariable, 0x000000, 0xffc0c0},
		{editor.TokenProperty, 0x808080, 0xffc0c0},
		{editor.TokenEscape, 0xff8000, 0xffc0c0},
		{editor.TokenRegexp, 0x000080, 0xffc0c0},
		{editor.TokenHeading, 0x008030, 0xffc0c0},
	} {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.col || st.Background != c.bg {
			t.Errorf("Log style %v = %+v (present %v), want color %06x bg %06x", c.kind, st, ok, c.col, c.bg)
		}
	}
}

// TestDiffLexillaParity checks the direct port of Lexilla's LexDiff
// ColouriseDiffLine: command/header/position prefixes, patch markers, context
// diff headers, Python difflib, added/deleted/changed/comment/default lines,
// and the Properties.ini [SCLEX_DIFF] token kind, background, italic and bold
// mappings (including CHANGED, PATCHADD, PATCHDELETE, REMOVEDPATCHADD and
// REMOVEDPATCHDELETE).
func TestDiffLexillaParity(t *testing.T) {
	styleCases := []struct {
		line  string
		style int
	}{
		{"", diffComment}, // empty lineBuffer[0] == NUL != ' '
		{"diff --git a b", diffCommand},
		{"diff ", diffCommand},
		{"Index: foo", diffCommand},
		{"Index:foo", diffComment},
		{"--- a/file", diffHeader},
		{"--- 12", diffPosition},
		{"--- 0", diffHeader},
		{"--- 12/file", diffHeader},
		{"--- 12 abc", diffPosition},
		{"--- ", diffHeader},
		{"---", diffDeleted},
		{"---x", diffDeleted},
		{"----", diffRemovedPatchDelete},
		{"+++ b/file", diffHeader},
		{"+++ 12", diffPosition},
		{"+++ 0", diffHeader},
		{"+++ 12/file", diffHeader},
		{"+++x", diffPatchAdd},
		{"++++", diffPatchAdd},
		{"++", diffPatchAdd},
		{"====", diffHeader},
		{"===== x", diffHeader},
		{"===", diffComment},
		{"*** 12", diffPosition},
		{"*** 0", diffHeader},
		{"*** 12/file", diffHeader},
		{"****", diffPosition},
		{"********", diffPosition},
		{"***", diffHeader},
		{"***x", diffHeader},
		{"? x", diffHeader},
		{"?x", diffComment},
		{"@", diffPosition},
		{"@@ -1 +1 @@", diffPosition},
		{"0", diffPosition},
		{"9lives", diffPosition},
		{"+- x", diffPatchDelete},
		{"+-", diffPatchDelete},
		{"-+ x", diffRemovedPatchAdd},
		{"-- x", diffRemovedPatchDelete},
		{"- x", diffDeleted},
		{"< x", diffDeleted},
		{"+ x", diffAdded},
		{"> x", diffAdded},
		{"! x", diffChanged},
		{`\ No newline at end of file`, diffComment},
		{"Only in a: b", diffComment},
		{"Binary files differ", diffComment},
		{" context", diffDefault},
		{" ", diffDefault},
		{"  indented", diffDefault},
	}
	for _, tc := range styleCases {
		if got := diffRecogniseLine(tc.line); got != tc.style {
			t.Errorf("diffRecogniseLine(%q) = %d, want %d", tc.line, got, tc.style)
		}
	}

	// atoi prefix behaviour LexDiff relies on for position markers.
	for s, want := range map[string]int{
		"": 0, "  0": 0, "12": 12, "  -7x": -7, "+3": 3, "abc": 0, "0abc": 0, "12abc": 12,
	} {
		if got := diffAtoiPrefix(s); got != want {
			t.Errorf("diffAtoiPrefix(%q) = %d, want %d", s, got, want)
		}
	}

	// Language selection uses the custom LexDiff port.
	for _, file := range []string{"x.diff", "x.patch", "x.rej", "x.DIFF"} {
		lang := languageForFile(file, "")
		if lang == nil || lang.Name != "Diff" {
			t.Fatalf("languageForFile(%q) = %v, want Diff", file, lang)
		}
		if lang.Tokenizer == nil {
			t.Fatalf("Diff language has no tokenizer")
		}
	}
	lang := languageForFile("a.patch", "")
	if languageByToken("diff") != lang && languageByToken("diff").Name != "Diff" {
		t.Errorf("languageByToken(diff) = %v", languageByToken("diff"))
	}

	// Token kinds for each SCE_DIFF_* style.
	kindCases := []struct {
		line string
		kind editor.TokenKind
	}{
		{" context", editor.TokenText},
		{"? header", editor.TokenMeta},
		{"diff --git a b", editor.TokenLink},
		{"Index: foo", editor.TokenLink},
		{"--- a/file", editor.TokenMeta},
		{"***", editor.TokenMeta},
		{"@@ -1 +1 @@", editor.TokenKeyword},
		{"123", editor.TokenKeyword},
		{"- gone", editor.TokenDeleted},
		{"< gone", editor.TokenDeleted},
		{"+ added", editor.TokenInserted},
		{"> added", editor.TokenInserted},
		{"! changed", editor.TokenHeading},
		{"++ patch add", editor.TokenEscape},
		{"+- patch delete", editor.TokenRegexp},
		{"-+ removed patch add", editor.TokenVariable},
		{"-- removed patch delete", editor.TokenInvalid},
		{`\ No newline`, editor.TokenComment},
	}
	for _, tc := range kindCases {
		toks, state := tokenizeLine(t, lang, tc.line, 123)
		if len(toks) != 1 || toks[0].kind != tc.kind || state != 0 {
			t.Errorf("Diff %q tokens = %+v state=%d, want single %v and state 0", tc.line, toks, state, tc.kind)
		}
	}

	// Print/preview style table for every [SCLEX_DIFF] entry.
	styles := bowPadLanguageOverrides("Diff")
	checks := []struct {
		kind   editor.TokenKind
		color  uint32
		bg     uint32
		bold   bool
		italic bool
	}{
		{editor.TokenText, 0x000000, 0, false, false},
		{editor.TokenComment, 0x008000, 0, false, false},
		{editor.TokenLink, 0x0000ff, 0, true, false}, // COMMAND bold
		{editor.TokenMeta, 0x000080, 0xffff80, false, false},
		{editor.TokenKeyword, 0xff0000, 0, false, false},
		{editor.TokenDeleted, 0x000000, 0xff8080, false, false},
		{editor.TokenInserted, 0x000000, 0x80ff80, false, false},
		{editor.TokenHeading, 0x000000, 0x808080, false, false},
		{editor.TokenEscape, 0x000000, 0x80ff80, false, true},   // PATCHADD
		{editor.TokenRegexp, 0x000000, 0xff8080, false, true},   // PATCHDELETE
		{editor.TokenVariable, 0x000000, 0x60ff60, false, true}, // REMOVEDPATCHADD
		{editor.TokenInvalid, 0x000000, 0xff6060, false, true},  // REMOVEDPATCHDELETE
	}
	for _, c := range checks {
		st, ok := styles[c.kind]
		if !ok || st.Color != c.color || st.Background != c.bg || st.Bold != c.bold || st.Italic != c.italic {
			t.Errorf("Diff style %v = %+v (present %v), want color %06x bg %06x bold %v italic %v", c.kind, st, ok, c.color, c.bg, c.bold, c.italic)
		}
	}

	// New background kinds flow into editor TextBackground ranges unchanged.
	text := "! changed\n++ patch add\n+- patch delete\n-+ removed add\n-- removed delete\n"
	ranges := tokenBackgroundRanges(text, lang, defaultSettings())
	wantBG := []uint32{0x808080, 0x80ff80, 0xff8080, 0x60ff60, 0xff6060}
	if len(ranges) != len(wantBG) {
		t.Fatalf("Diff token background ranges = %+v, want %d ranges", ranges, len(wantBG))
	}
	lineStart := 0
	for i, bg := range wantBG {
		line := strings.SplitAfter(text, "\n")[i]
		end := lineStart + len(strings.TrimRight(line, "\n"))
		r := ranges[i]
		if r.Start != lineStart || r.End != end || r.Color != rgbStyleColor(bg) {
			t.Errorf("Diff range %d = {%d..%d %v}, want {%d..%d %v}", i, r.Start, r.End, r.Color, lineStart, end, rgbStyleColor(bg))
		}
		lineStart += len(line)
	}
}
