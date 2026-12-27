package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

// Scintilla/Lexilla SCE_REBOL_* style ids used by LexRebol.cxx.
const (
	rebolDefault = iota
	rebolCommentLine
	rebolCommentBlock
	rebolPreface
	rebolOperator
	rebolCharacter
	rebolQuotedString
	rebolBracedString
	rebolNumber
	rebolPair
	rebolTuple
	rebolBinary
	rebolMoney
	rebolIssue
	rebolTag
	rebolFile
	rebolEmail
	rebolURL
	rebolDate
	rebolTime
	rebolIdentifier
	rebolWord
	rebolWord2
	rebolWord3
	rebolWord4
	rebolWord5
	rebolWord6
	rebolWord7
	rebolWord8
)

// Rebol tokenizer state packing: style | stringLevel | blockComment flag |
// document-started flag (initial state 0 is the start of the document, where
// LexRebol begins in PREFACE).
const (
	rebolStateStarted = 1 << 14
	rebolBlockComment = 1 << 13
)

func rebolEncode(style, stringLevel int, blockComment, started bool) uint64 {
	v := uint64(style & 31)
	v |= uint64(stringLevel&0xff) << 5
	if blockComment {
		v |= rebolBlockComment
	}
	if started {
		v |= rebolStateStarted
	}
	return v
}

func rebolIsWordChar(ch byte) bool {
	return isRebolAlphaNum(ch) || ch == '?' || ch == '!' || ch == '.' || ch == '\'' ||
		ch == '+' || ch == '-' || ch == '*' || ch == '&' || ch == '|' || ch == '=' || ch == '_' || ch == '~'
}

func isRebolAlphaNum(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9'
}

func isRebolDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func isRebolWordStart(ch, ch2 byte) bool {
	return ((ch == '+' || ch == '-' || ch == '.') && !isRebolDigit(ch2)) ||
		(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
			ch == '?' || ch == '!' || ch == '\'' || ch == '*' || ch == '&' || ch == '|' ||
			ch == '=' || ch == '_' || ch == '~')
}

func isRebolSpaceOrTab(ch byte) bool { return ch == ' ' || ch == '\t' }

func isRebolOperator(ch, ch2, ch3 byte) bool {
	if isRebolSpaceOrTab(ch2) {
		switch ch {
		case '+', '-', '*', '/', '<', '>', '=', '?':
			return true
		}
		return false
	}
	if isRebolSpaceOrTab(ch3) {
		if ch == '*' && ch2 == '*' {
			return true
		}
		if ch == '/' && ch2 == '/' {
			return true
		}
		if ch == '<' && (ch2 == '=' || ch2 == '>') {
			return true
		}
		if ch == '>' && ch2 == '=' {
			return true
		}
		if ch == '=' && (ch2 == '=' || ch2 == '?') {
			return true
		}
		if ch == '?' && ch2 == '?' {
			return true
		}
	}
	return false
}

func isRebolBinaryStart(ch, ch2, ch3, ch4 byte) bool {
	return ch == '#' && ch2 == '{' ||
		isRebolDigit(ch) && ch2 == '#' && ch3 == '{' ||
		isRebolDigit(ch) && isRebolDigit(ch2) && ch3 == '#' && ch4 == '{'
}

func rebolKindForStyle(style int) editor.TokenKind {
	switch style {
	case rebolCommentLine, rebolCommentBlock:
		return editor.TokenComment
	case rebolOperator:
		return editor.TokenOperator
	case rebolCharacter, rebolQuotedString, rebolBracedString:
		return editor.TokenString
	case rebolNumber:
		return editor.TokenNumber
	case rebolPair:
		return editor.TokenVariable // PAIR 005090
	case rebolTuple:
		return editor.TokenProperty // TUPLE 005090
	case rebolBinary:
		return editor.TokenEscape // BINARY C000C0
	case rebolMoney:
		return editor.TokenRegexp // MONEY 003070
	case rebolIssue:
		return editor.TokenMeta // ISSUE 800000
	case rebolTag:
		return editor.TokenTag
	case rebolFile, rebolEmail, rebolURL, rebolIdentifier:
		return editor.TokenLink // $(URL)/$(IDENTIFIER) 0000FF
	case rebolDate, rebolTime:
		return editor.TokenStrong // DATE/TIME 00FF00
	case rebolWord:
		return editor.TokenKeyword // WORD $(KEYWORDS) 0000FF bold
	case rebolWord2:
		return editor.TokenFunction // WORD2 $(KEYWORD2) 0000B0 bold
	case rebolWord3:
		return editor.TokenType // WORD3 $(KEYWORD3) 0000A0 bold
	case rebolWord4, rebolWord5, rebolWord6, rebolWord7, rebolWord8:
		return editor.TokenConstant // WORD4..8 $(KEYWORD4) 000090 bold
	default:
		return editor.TokenText // DEFAULT and PREFACE (empty Properties style)
	}
}

// rebolSim simulates StyleContext for LexRebol over one line plus a synthetic
// line-ending character.
type rebolSim struct {
	line         string
	n            int
	styles       []int
	pos          int
	segStart     int
	state        int
	stringLevel  int
	blockComment bool
	dotCount     int
}

func (s *rebolSim) charAt(pos int) byte {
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

func (s *rebolSim) ch() byte           { return s.charAt(s.pos) }
func (s *rebolSim) chNext() byte       { return s.charAt(s.pos + 1) }
func (s *rebolSim) match(ch byte) bool { return s.charAt(s.pos) == ch }
func (s *rebolSim) atLineEnd() bool    { return s.pos >= s.n }
func (s *rebolSim) matchIgnoreCase(str string) bool {
	if s.pos+len(str) > s.n {
		return false
	}
	return strings.EqualFold(s.line[s.pos:s.pos+len(str)], str)
}
func (s *rebolSim) getRelative(off int) byte { return s.charAt(s.pos + off) }

func (s *rebolSim) forward() { s.pos++ }

func (s *rebolSim) commit(upTo, st int) {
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

func (s *rebolSim) setState(newState int) {
	s.commit(s.pos-1, s.state)
	s.state = newState
	s.segStart = s.pos
}

func (s *rebolSim) changeState(newState int) { s.state = newState }

func (s *rebolSim) forwardSetState(newState int) {
	old := s.state
	s.forward()
	s.commit(s.pos-1, old)
	s.state = newState
	s.segStart = s.pos
}

// currentLower ports GetCurrentLowered(s, 100): bytes from the segment start to
// the current position (exclusive), ASCII-lowercased and truncated to 99 bytes.
func (s *rebolSim) currentLower() string {
	start := s.segStart
	end := min(s.pos, s.n)
	if start < 0 {
		start = 0
	}
	if start >= end || start >= s.n {
		return ""
	}
	if end-start > 99 {
		end = start + 99
	}
	b := make([]byte, end-start)
	for i := start; i < end; i++ {
		c := s.line[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i-start] = c
	}
	return string(b)
}

func rebolResetOnWhitespace(state int) bool {
	switch state {
	case rebolOperator, rebolCharacter, rebolNumber, rebolPair, rebolTuple, rebolFile,
		rebolDate, rebolTime, rebolMoney, rebolIssue, rebolURL, rebolEmail:
		return true
	}
	return false
}

func rebolParenResets(state int) bool {
	switch state {
	case rebolNumber, rebolPair, rebolTuple, rebolMoney, rebolIssue, rebolEmail, rebolURL, rebolDate, rebolTime:
		return true
	}
	return false
}

func (s *rebolSim) run() {
	for s.pos <= s.n {
		ch := s.ch()
		//--- What to do at line end?
		if s.atLineEnd() {
			if s.state != rebolBracedString && s.state != rebolCommentBlock &&
				s.state != rebolBinary && s.state != rebolPreface {
				s.setState(rebolDefault)
			}
			s.forward() // continue -> for-loop increment
			continue
		}
		//--- What to do on white-space?
		if isRebolSpaceOrTab(ch) && rebolResetOnWhitespace(s.state) {
			s.setState(rebolDefault)
		}
		//--- Specialize state? URL, Email, Money look like identifiers.
		if s.state == rebolIdentifier {
			if ch == ':' && !ahkIsSpace(s.chNext()) {
				s.changeState(rebolURL)
			} else if ch == '@' {
				s.changeState(rebolEmail)
			} else if ch == '$' {
				s.changeState(rebolMoney)
			}
		}
		// Words look like identifiers.
		if s.state == rebolIdentifier || (s.state >= rebolWord && s.state <= rebolWord8) {
			if !rebolIsWordChar(ch) || s.match('/') {
				word := s.currentLower()
				s.blockComment = word == "comment"
				if _, ok := rebolDatatypes[word]; ok { // Keywords3
					s.changeState(rebolWord3)
				} else if _, ok := rebolFunctions[word]; ok { // Keywords2
					s.changeState(rebolWord2)
				} else if _, ok := rebolKeywords[word]; ok { // Keywords1
					s.changeState(rebolWord)
				}
				// Keep same style if there are refinements.
				if !s.match('/') {
					s.setState(rebolDefault)
				}
			}
		} else if s.state == rebolNumber {
			switch ch {
			case 'x':
				s.changeState(rebolPair)
			case ':':
				s.changeState(rebolTime)
			case '-', '/':
				s.changeState(rebolDate)
			case '.':
				s.dotCount++
				if s.dotCount >= 2 {
					s.changeState(rebolTuple)
				}
			}
		}
		//--- Determine if the current state should terminate.
		switch {
		case s.state == rebolQuotedString || s.state == rebolCharacter:
			if ch == '^' && s.chNext() == '"' {
				s.forward()
			} else if ch == '"' {
				s.forwardSetState(rebolDefault)
			}
		case s.state == rebolBracedString || s.state == rebolCommentBlock:
			if ch == '}' {
				s.stringLevel--
				if s.stringLevel == 0 {
					s.forwardSetState(rebolDefault)
				}
			} else if ch == '{' {
				s.stringLevel++
			}
		case s.state == rebolBinary:
			if ch == '}' {
				s.forwardSetState(rebolDefault)
			}
		case s.state == rebolTag:
			if ch == '>' {
				s.forwardSetState(rebolDefault)
			}
		case s.state == rebolPreface:
			if s.matchIgnoreCase("rebol") {
				i := 5
				for isRebolSpaceOrTab(s.getRelative(i)) {
					i++
				}
				if s.getRelative(i) == '[' {
					s.setState(rebolDefault)
				}
			}
		}
		// ForwardSetState inside the termination switch may have advanced the
		// position; refresh the current character for the blocks below.
		ch = s.ch()
		//--- Parens and brackets change to default style when current is a number-like state.
		if rebolParenResets(s.state) {
			if ch == '(' || ch == '[' || ch == ')' || ch == ']' {
				s.setState(rebolDefault)
			}
		}
		//--- Determine if a new state should be entered.
		if s.state == rebolDefault {
			next1 := s.chNext()
			next2 := s.getRelative(2)
			next3 := s.getRelative(3)
			switch {
			case isRebolOperator(ch, next1, next2):
				s.setState(rebolOperator)
			case isRebolBinaryStart(ch, next1, next2, next3):
				s.setState(rebolBinary)
			case isRebolWordStart(ch, next1):
				s.setState(rebolIdentifier)
			case isRebolDigit(ch) || ch == '+' || ch == '-' || ch == '.' || ch == ',':
				s.dotCount = 0
				s.setState(rebolNumber)
			case ch == '"':
				s.setState(rebolQuotedString)
			case ch == '{':
				if s.blockComment {
					s.setState(rebolCommentBlock)
				} else {
					s.setState(rebolBracedString)
				}
				s.stringLevel++
			case ch == ';':
				s.setState(rebolCommentLine)
			case ch == '$':
				s.setState(rebolMoney)
			case ch == '%':
				s.setState(rebolFile)
			case ch == '<':
				s.setState(rebolTag)
			case ch == '#' && next1 == '"':
				s.setState(rebolCharacter)
				s.forward()
			case ch == '#' && next1 != '"' && next1 != '{':
				s.setState(rebolIssue)
			}
		}
		s.forward()
	}
	s.commit(s.n, s.state)
}

// rebolTokenizer is a direct port of Lexilla's LexRebol.cxx with BowPad's
// [SCLEX_REBOL]/[lang_Rebol] setup (Keywords1-3 only; Keywords4-8 empty):
// PREFACE until a case-insensitive "rebol" followed by optional spaces/tabs
// and '[', comments/strings/nested braced strings and comment blocks, binary
// #{...}/N#{...}/NN#{...}, money/issue/tag/file/email/URL/date/time/pair/tuple
// states from numbers/identifiers/sigils, operators with space lookahead,
// word lists matched lowercased, refinements, and brace/bracket number resets.
type rebolTokenizer struct{}

func (rebolTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	style := int(state & 31)
	stringLevel := int((state >> 5) & 0xff)
	blockComment := state&rebolBlockComment != 0
	started := state&rebolStateStarted != 0
	n := len(line)
	s := &rebolSim{
		line:         line,
		n:            n,
		styles:       make([]int, n),
		state:        style,
		stringLevel:  stringLevel,
		blockComment: blockComment,
	}
	if !started {
		// LexRebol sets PREFACE at document start (startPos == 0).
		s.state = rebolPreface
		s.segStart = 0
		started = true
	}
	s.run()
	if n == 0 {
		return nil, rebolEncode(s.state, s.stringLevel, s.blockComment, started)
	}
	for i := 0; i < n; i++ {
		b.add(i+1, rebolKindForStyle(s.styles[i]))
	}
	return b.finish(len(line), editor.TokenText), rebolEncode(s.state, s.stringLevel, s.blockComment, started)
}
