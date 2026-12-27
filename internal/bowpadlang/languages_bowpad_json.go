package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// Scintilla/Lexilla SCE_JSON_* style ids.
const (
	jsonDefault = iota
	jsonNumber
	jsonString
	jsonStringEOL
	jsonPropertyName
	jsonEscapeSequence
	jsonLineComment
	jsonBlockComment
	jsonOperator
	jsonURI
	jsonCompactIRI
	jsonKeyword
	jsonLDKeyword
	jsonError
)

// JSON word lists from Properties.ini [lang_JSON] Keywords1/Keywords2. Lexilla's
// WordList::InList is case-sensitive and BowPad does not set any
// lexer.json.* properties, so allowComments and escapeSequence stay false.
var (
	jsonKeywords   = map[string]struct{}{"false": {}, "true": {}, "null": {}}
	jsonLDKeywords = map[string]struct{}{
		"@id": {}, "@context": {}, "@type": {}, "@value": {}, "@language": {},
		"@container": {}, "@list": {}, "@set": {}, "@reverse": {}, "@index": {},
		"@base": {}, "@vocab": {}, "@graph": {},
	}
)

func jsonIsAlpha(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func jsonIsDigit(c byte) bool { return c >= '0' && c <= '9' }

func jsonIsAlphaNum(c byte) bool { return jsonIsAlpha(c) || jsonIsDigit(c) }

func jsonIsSpaceChar(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

func jsonIsOperatorChar(c byte) bool { return strings.IndexByte("[{}]:,", c) >= 0 }

func jsonIsKeywordChar(c byte) bool {
	return jsonIsAlpha(c) || c == '$' || c == '_'
}

func jsonIsLDKeywordChar(c byte) bool { return jsonIsAlpha(c) || c == ':' || c == '@' }

func jsonIsURLChar(c byte) bool {
	return jsonIsAlphaNum(c) || strings.IndexByte("-._~:/?#[]@!$&'()*+,),=", c) >= 0
}

func jsonIsCompactIRIChar(c byte) bool {
	return jsonIsAlpha(c) || c == '$' || c == '_' || c == '-'
}

// jsonAtPropertyName ports AtPropertyName: from the opening quote at open,
// scan at most 100 characters for the closing unescaped quote, then check
// (within 50 non-newline characters) for optional whitespace followed by ':'.
func jsonAtPropertyName(line string, open int) bool {
	n := len(line)
	escaped := false
	for i := 1; i <= 100; i++ {
		pos := open + i
		if pos >= n {
			return false
		}
		curr := line[pos]
		if escaped {
			escaped = false
			continue
		}
		escaped = curr == '\\'
		if curr == '"' {
			// IsNextNonWhitespace(styler, pos, ':')
			for j := 1; j <= 50; j++ {
				q := pos + j
				if q >= n {
					return false
				}
				c := line[q]
				if c == ':' {
					return true
				}
				if !jsonIsSpaceChar(c) {
					return false
				}
			}
			return false
		}
		if curr == 0 {
			return false
		}
	}
	return false
}

// jsonSim simulates LexJSON's StyleContext loop over one line plus a synthetic
// line-ending character.
type jsonSim struct {
	line              string
	n                 int
	styles            []int
	pos               int
	segStart          int
	state             int
	stringStyleBefore int
	compactColon      int
	compactInvalid    bool
}

func (s *jsonSim) charAt(pos int) byte {
	switch {
	case pos < 0:
		return 0
	case pos < s.n:
		return s.line[pos]
	case pos == s.n:
		return '\n'
	default:
		return 0
	}
}

func (s *jsonSim) ch() byte           { return s.charAt(s.pos) }
func (s *jsonSim) chNext() byte       { return s.charAt(s.pos + 1) }
func (s *jsonSim) chPrev() byte       { return s.charAt(s.pos - 1) }
func (s *jsonSim) atLineStart() bool  { return s.pos == 0 }
func (s *jsonSim) atLineEnd() bool    { return s.pos >= s.n }
func (s *jsonSim) matchLineEnd() bool { return s.pos == s.n }

func (s *jsonSim) matchPrefix(prefix string) bool {
	if s.pos+len(prefix) > s.n {
		return false
	}
	return s.line[s.pos:s.pos+len(prefix)] == prefix
}

func (s *jsonSim) nextWordInList(list map[string]struct{}, inSet func(byte) bool) bool {
	var b strings.Builder
	for i := 0; i < 50; i++ {
		pos := s.pos + i
		if pos >= s.n {
			break
		}
		c := s.line[pos]
		if !inSet(c) {
			break
		}
		b.WriteByte(c)
	}
	_, ok := list[b.String()]
	return ok
}

func (s *jsonSim) compactReset() {
	s.compactColon = 0
	s.compactInvalid = false
}

func (s *jsonSim) compactCheck(c byte) {
	if c == ':' {
		s.compactColon++
	} else if !jsonIsCompactIRIChar(c) {
		s.compactInvalid = true
	}
}

func (s *jsonSim) compactHighlight() bool {
	return !s.compactInvalid && s.compactColon == 1
}

func (s *jsonSim) forward() { s.pos++ }

func (s *jsonSim) commit(upTo, st int) {
	end := min(upTo, s.n-1)
	for k := s.segStart; k <= end && k < s.n; k++ {
		if k >= 0 {
			s.styles[k] = st
		}
	}
	if upTo+1 > s.segStart {
		s.segStart = upTo + 1
	}
}

func (s *jsonSim) setState(newState int) {
	s.commit(s.pos-1, s.state)
	s.state = newState
	s.segStart = s.pos
}

func (s *jsonSim) changeState(newState int) {
	s.state = newState
}

func (s *jsonSim) forwardSetState(newState int) {
	old := s.state
	s.forward()
	s.commit(s.pos-1, old)
	s.state = newState
	s.segStart = s.pos
}

func (s *jsonSim) run() {
	for s.pos <= s.n {
		switch s.state {
		case jsonBlockComment:
			// allowComments is false for BowPad, kept for completeness.
			if s.matchPrefix("*/") {
				s.forward()
				s.forwardSetState(jsonDefault)
			}
		case jsonLineComment:
			if s.matchLineEnd() {
				s.setState(jsonDefault)
			}
		case jsonStringEOL:
			if s.atLineStart() {
				s.setState(jsonDefault)
			}
		case jsonEscapeSequence:
			// escapeSequence is false for BowPad, kept for completeness.
			s.setState(s.stringStyleBefore)
		case jsonPropertyName, jsonString:
			if s.ch() == '"' {
				if s.compactHighlight() {
					s.changeState(jsonCompactIRI)
					s.forwardSetState(jsonDefault)
					s.compactReset()
				} else {
					s.forwardSetState(jsonDefault)
				}
			} else if s.atLineEnd() {
				s.changeState(jsonStringEOL)
			} else if s.ch() == '\\' {
				s.stringStyleBefore = s.state
				// escapeSequence is false: no ESCAPESEQUENCE state; Forward
				// skips the escaped character.
				s.forward()
			} else if s.matchPrefix("https://") || s.matchPrefix("http://") ||
				s.matchPrefix("ssh://") || s.matchPrefix("git://") ||
				s.matchPrefix("svn://") || s.matchPrefix("ftp://") ||
				s.matchPrefix("mailto:") {
				s.stringStyleBefore = s.state
				s.setState(jsonURI)
			} else if s.ch() == '@' {
				if s.nextWordInList(jsonLDKeywords, jsonIsLDKeywordChar) {
					s.stringStyleBefore = s.state
					s.setState(jsonLDKeyword)
				}
			} else {
				s.compactCheck(s.ch())
			}
		case jsonLDKeyword, jsonURI:
			if (!jsonIsLDKeywordChar(s.ch()) && s.state == jsonLDKeyword) || !jsonIsURLChar(s.ch()) {
				s.setState(s.stringStyleBefore)
			}
			if s.ch() == '"' {
				s.forwardSetState(jsonDefault)
			} else if s.ch() == '\\' {
				// escapeSequence is false.
				s.forward()
			} else if s.atLineEnd() {
				s.changeState(jsonStringEOL)
			}
		case jsonOperator, jsonNumber:
			s.setState(jsonDefault)
		case jsonError:
			if s.matchLineEnd() {
				s.setState(jsonDefault)
			}
		case jsonKeyword:
			if !jsonIsKeywordChar(s.ch()) {
				s.setState(jsonDefault)
			}
		}

		if s.state == jsonDefault {
			if s.ch() == '"' {
				s.compactReset()
				s.setState(jsonString)
				if jsonAtPropertyName(s.line, s.pos) {
					s.setState(jsonPropertyName)
				}
			} else if jsonIsOperatorChar(s.ch()) {
				s.setState(jsonOperator)
			} else if jsonIsKeywordChar(s.ch()) {
				if s.nextWordInList(jsonKeywords, jsonIsKeywordChar) {
					s.setState(jsonKeyword)
				}
			}
			// Number classification (runs inside the Default block after the
			// string/operator/keyword chain, as in LexJSON).
			ch := s.ch()
			chPrev := s.chPrev()
			chNext := s.chNext()
			numberStart := jsonIsDigit(ch) && (chPrev == '+' || chPrev == '-' ||
				s.atLineStart() || ahkIsSpace(chPrev) || jsonIsOperatorChar(chPrev))
			exponentPart := (ch == 'e' || ch == 'E') && jsonIsDigit(chPrev) &&
				(jsonIsDigit(chNext) || chNext == '+' || chNext == '-')
			signPart := (ch == '-' || ch == '+') &&
				(((chPrev == 'e' || chPrev == 'E') && jsonIsDigit(chNext)) ||
					((ahkIsSpace(chPrev) || jsonIsOperatorChar(chPrev)) && jsonIsDigit(chNext)))
			adjacentDigit := jsonIsDigit(ch) && jsonIsDigit(chPrev)
			afterExponent := jsonIsDigit(ch) && (chPrev == 'e' || chPrev == 'E')
			dotPart := ch == '.' && jsonIsDigit(chPrev) && jsonIsDigit(chNext)
			afterDot := jsonIsDigit(ch) && chPrev == '.'
			if numberStart || exponentPart || signPart || adjacentDigit || dotPart || afterExponent || afterDot {
				s.setState(jsonNumber)
			} else if s.state == jsonDefault && !ahkIsSpace(ch) {
				s.setState(jsonError)
			}
		}
		s.forward()
	}
	s.commit(s.n, s.state)
}

func jsonKindForStyle(style int) editor.TokenKind {
	switch style {
	case jsonNumber:
		return editor.TokenNumber
	case jsonString:
		return editor.TokenString
	case jsonStringEOL:
		return editor.TokenDeleted // white on red background
	case jsonPropertyName:
		return editor.TokenProperty
	case jsonEscapeSequence:
		return editor.TokenEscape
	case jsonLineComment, jsonBlockComment:
		return editor.TokenComment
	case jsonOperator:
		return editor.TokenOperator
	case jsonURI:
		return editor.TokenLink
	case jsonCompactIRI:
		return editor.TokenHeading
	case jsonKeyword:
		return editor.TokenKeyword
	case jsonLDKeyword:
		return editor.TokenStrong
	case jsonError:
		return editor.TokenInvalid
	default:
		return editor.TokenText
	}
}

// jsonTokenizer is a direct port of Lexilla's LexJSON with BowPad's defaults
// (allowComments=false, escapeSequence=false) and Properties.ini [lang_JSON]
// Keywords1/Keywords2 word lists. State persists only as the SCE_JSON_* style
// (an unterminated string leaves STRINGEOL, reset at the next line start).
type jsonTokenizer struct{}

func (jsonTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	style := int(state) % (jsonError + 1)
	n := len(line)
	s := &jsonSim{
		line:              line,
		n:                 n,
		styles:            make([]int, n),
		state:             style,
		stringStyleBefore: jsonString,
	}
	s.run()
	if n == 0 {
		return nil, uint64(s.state)
	}
	for i := 0; i < n; i++ {
		b.add(i+1, jsonKindForStyle(s.styles[i]))
	}
	return b.finish(len(line), editor.TokenText), uint64(s.state)
}

// bowPadJSONLanguage overrides MyGo's built-in JSON tokenizer with the LexJSON
// port so JSON/JSON-LD files match BowPad's [SCLEX_JSON] literal styles.
func bowPadJSONLanguage() *editor.Language {
	return &editor.Language{
		Name:       "JSON",
		Extensions: []string{".json", ".jsonc", ".json5", ".webmanifest"},
		Filenames:  []string{".babelrc", ".eslintrc", "tsconfig.json"},
		Tokenizer:  jsonTokenizer{},
		TabSize:    2,
	}
}
