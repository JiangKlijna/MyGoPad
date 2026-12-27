package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// bowPadWrappedLanguage clones a MyGo built-in language and wraps its
// tokenizer so BowPad literal styles that need whole-line or line-start
// recognition can be applied without sacrificing MyGo's existing lexer.
func bowPadWrappedLanguage(base *editor.Language, wrap func(editor.Tokenizer) editor.Tokenizer) *editor.Language {
	if base == nil || base.Tokenizer == nil {
		return nil
	}
	c := *base
	c.Extensions = append([]string(nil), base.Extensions...)
	c.Filenames = append([]string(nil), base.Filenames...)
	c.Tokenizer = wrap(base.Tokenizer)
	return &c
}

// modulaBadStringTokenizer remaps an unterminated string literal (a
// TokenString token that does not end with its opening quote) to TokenInvalid
// so the Modula language override paints BowPad's BADSTR style (808080
// italic).
type modulaBadStringTokenizer struct {
	base editor.Tokenizer
}

func (t modulaBadStringTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	tokens, state = t.base.Tokenize(line, state, tokens)
	start := 0
	for i := range tokens {
		end := min(max(tokens[i].End, start), len(line))
		if tokens[i].Kind == editor.TokenString {
			text := line[start:end]
			if len(text) > 0 && (text[0] == '"' || text[0] == '\'') && (len(text) < 2 || text[len(text)-1] != text[0]) {
				tokens[i].Kind = editor.TokenInvalid
			}
		}
		start = end
	}
	return tokens, state
}

// camlLiteralTokenizer adds BowPad's SCLEX_CAML literal styles on top of the
// OCaml rules: line-number directives ("# 42 \"file.ml\"") become TokenHeading
// (LINENUM C0C0C0), and trailing whitespace becomes TokenStrong (WHITE black
// on E0E0E0).
type camlLiteralTokenizer struct {
	base editor.Tokenizer
}

func (t camlLiteralTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	baseToks, state := t.base.Tokenize(line, state, tokens)
	trim := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trim)
	if trim == "" {
		return baseToks, state
	}
	isLineNumber := false
	if trim[0] == '#' {
		j := 1
		for j < len(trim) && (trim[j] == ' ' || trim[j] == '\t') {
			j++
		}
		isLineNumber = j < len(trim) && isDigitByte(trim[j]) || strings.HasPrefix(strings.ToLower(trim), "line ")
	}
	if isLineNumber {
		var b tokenRunBuilder
		b.reset(make([]editor.Token, 0, len(baseToks)+2))
		if lead > 0 {
			b.add(lead, editor.TokenText)
		}
		b.add(len(line), editor.TokenHeading) // LINENUM C0C0C0
		return b.finish(len(line), editor.TokenText), state
	}
	trailStart := len(line)
	for trailStart > 0 && (line[trailStart-1] == ' ' || line[trailStart-1] == '\t' || line[trailStart-1] == '\r') {
		trailStart--
	}
	if trailStart == len(line) {
		return baseToks, state
	}
	var b tokenRunBuilder
	b.reset(make([]editor.Token, 0, len(baseToks)+2))
	start := 0
	for _, tok := range baseToks {
		end := min(max(tok.End, start), len(line))
		if start < trailStart {
			if end > trailStart {
				b.add(trailStart, tok.Kind)
				b.add(end, editor.TokenStrong) // WHITE 000000 on E0E0E0
			} else {
				b.add(end, tok.Kind)
			}
		} else {
			b.add(end, editor.TokenStrong)
		}
		start = end
	}
	return b.finish(len(line), editor.TokenStrong), state
}

// SQL*Plus commands recognized at the start of a line in SQL files.
var sqlPlusCommandWords = map[string]struct{}{
	"ACCEPT": {}, "APPEND": {}, "BREAK": {}, "BTITLE": {}, "CHANGE": {}, "CLEAR": {},
	"COL": {}, "COLUMN": {}, "COMPUTE": {}, "CONNECT": {}, "DEFINE": {}, "DEL": {},
	"DESC": {}, "DESCRIBE": {}, "DISCONNECT": {}, "EDIT": {}, "EXEC": {}, "EXECUTE": {},
	"EXIT": {}, "GET": {}, "HOST": {}, "INPUT": {}, "LIST": {}, "LOAD": {}, "PAUSE": {},
	"PRINT": {}, "PROMPT": {}, "QUIT": {}, "REM": {}, "REMARK": {}, "REPFOOTER": {},
	"REPHEADER": {}, "RUN": {}, "SAVE": {}, "SET": {}, "SHOW": {}, "SPOOL": {},
	"START": {}, "STORE": {}, "TIMING": {}, "TTITLE": {}, "UNDEFINE": {}, "VAR": {},
	"VARIABLE": {}, "WHENEVER": {},
}

// sqlPlusTokenizer recognizes SQL*Plus commands at the start of a line and
// remaps the whole command line to dedicated token kinds:
//   - REM/REMARK -> TokenComment (#008000)
//   - PROMPT or @/@@ script lines -> TokenLink (#008000)
//   - other SQL*Plus commands -> TokenMeta (#804000)
//
// All other SQL lines keep MyGo's built-in SQL tokenization.
type sqlPlusTokenizer struct {
	base editor.Tokenizer
}

func (t sqlPlusTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	baseToks, nextState := t.base.Tokenize(line, state, tokens)
	trim := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trim)
	if trim == "" {
		return baseToks, nextState
	}
	wordEnd := 0
	for wordEnd < len(trim) && isWordByte(trim[wordEnd]) {
		wordEnd++
	}
	word := strings.ToUpper(trim[:wordEnd])
	kind := editor.TokenKind(0)
	switch {
	case trim[0] == '@':
		kind = editor.TokenLink
	case word == "REM" || word == "REMARK":
		if rest := trim[wordEnd:]; rest == "" || rest[0] == ' ' || rest[0] == '\t' {
			kind = editor.TokenComment
		}
	case word == "PROMPT":
		if rest := trim[wordEnd:]; rest == "" || rest[0] == ' ' || rest[0] == '\t' {
			kind = editor.TokenLink
		}
	default:
		if _, ok := sqlPlusCommandWords[word]; ok {
			if rest := trim[wordEnd:]; rest == "" || rest[0] == ' ' || rest[0] == '\t' {
				kind = editor.TokenMeta
			}
		}
	}
	if kind == 0 {
		return baseToks, nextState
	}
	var b tokenRunBuilder
	b.reset(make([]editor.Token, 0, len(baseToks)+1))
	if lead > 0 {
		// Preserve the base lexer's segmentation of leading whitespace.
		prev := 0
		for _, tok := range baseToks {
			if prev >= lead {
				break
			}
			end := min(tok.End, lead)
			if end > b.end {
				b.add(end, tok.Kind)
			}
			prev = tok.End
		}
		if b.end < lead {
			b.add(lead, editor.TokenText)
		}
	}
	b.add(len(line), kind)
	return b.finish(len(line), editor.TokenText), nextState
}
