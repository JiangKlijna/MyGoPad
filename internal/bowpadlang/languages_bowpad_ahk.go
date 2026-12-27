package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// LexAHK AhkStyles ids (BowPad CustomLexers/LexAHK.cxx). The lexer has 21
// styles (Error is 20), while BowPad's Properties.ini [SCLEX_AHK] only
// defines Style0..Style19: Style18 is VariableKeyword, Style19 is Error, and
// Style20 falls back through StyleClearAll to the default style.
const (
	ahkDefault = iota
	ahkCommentLine
	ahkCommentBlock
	ahkEsc
	ahkSynOperator
	ahkExpOperator
	ahkString
	ahkNumber
	ahkIdentifier
	ahkVarRef
	ahkLabel
	ahkWordCf
	ahkWordCmd
	ahkWordFn
	ahkWordDir
	ahkWordKb
	ahkWordVar
	ahkWordSp
	ahkWordUd
	ahkVarRefKw
	ahkError
)

// ahkKindForStyle maps AhkStyles ids to token kinds carrying Properties.ini
// [SCLEX_AHK] colors. Style19 (Error colors #008080 italic in Properties.ini)
// is used by LexAHK's VarRefKw=19, while LexAHK's Error=20 has no Style20 and
// renders as the default text style.
func ahkKindForStyle(style int) editor.TokenKind {
	switch style {
	case ahkCommentLine, ahkCommentBlock:
		return editor.TokenComment
	case ahkEsc:
		return editor.TokenEscape
	case ahkSynOperator:
		return editor.TokenOperator
	case ahkExpOperator:
		return editor.TokenRegexp
	case ahkString:
		return editor.TokenString
	case ahkNumber:
		return editor.TokenNumber
	case ahkIdentifier:
		return editor.TokenVariable
	case ahkVarRef:
		return editor.TokenProperty
	case ahkLabel:
		return editor.TokenHeading
	case ahkWordCf:
		return editor.TokenKeyword
	case ahkWordCmd:
		return editor.TokenFunction
	case ahkWordFn:
		return editor.TokenType
	case ahkWordDir:
		return editor.TokenMeta
	case ahkWordKb:
		return editor.TokenInserted
	case ahkWordVar:
		return editor.TokenCode
	case ahkWordSp:
		return editor.TokenLink
	case ahkWordUd:
		return editor.TokenStrong
	case ahkVarRefKw:
		return editor.TokenInvalid
	default:
		return editor.TokenText
	}
}

// ahkWordChar is LexAHK's wordChar CharacterSet: alphanumerics plus
// "@#$_[]?".
func ahkWordChar(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
		c == '@' || c == '#' || c == '$' || c == '_' || c == '[' || c == ']' || c == '?'
}

// ahkIsSpace mirrors IsASpace (space and 0x09..0x0d, including line endings).
func ahkIsSpace(c byte) bool { return c == ' ' || (c >= 9 && c <= 13) }

// ahkIsExpOperator mirrors the expOperator CharacterSet "+-*/!~&|^=<>.()".
func ahkIsExpOperator(c byte) bool { return strings.IndexByte("+-*/!~&|^=<>.()", c) >= 0 }

func ahkIsDigit(c byte) bool { return c >= '0' && c <= '9' }

func ahkIsHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func ahkInList(m map[string]struct{}, word string) bool {
	_, ok := m[word]
	return ok
}

// ahkSim is a small StyleContext simulation over one line plus a synthetic
// line-ending character, porting LexerAhk::Lex's state machine, Forward /
// ForwardSetState / ChangeState consequences and nextState handling.
type ahkSim struct {
	line      string
	n         int
	styles    []int
	pos       int
	segStart  int
	state     int
	nextState int

	currentState int

	bContinuationSection bool
	bOnlySpaces          bool
	bIsLabel             bool
	bIsHotkey            bool
	bIsHotstring         bool
	bInExpression        bool
	bInExprString        bool
	bInHexNumber         bool
}

func (s *ahkSim) charAt(pos int) byte {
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

func (s *ahkSim) ch() byte          { return s.charAt(s.pos) }
func (s *ahkSim) chNext() byte      { return s.charAt(s.pos + 1) }
func (s *ahkSim) chPrev() byte      { return s.charAt(s.pos - 1) }
func (s *ahkSim) atLineStart() bool { return s.pos == 0 }
func (s *ahkSim) atLineEnd() bool   { return s.pos >= s.n }
func (s *ahkSim) match(a, b byte) bool {
	return s.charAt(s.pos) == a && s.charAt(s.pos+1) == b
}

func (s *ahkSim) forward() { s.pos++ }

// commit colours content bytes segStart..upTo with style st, mirroring
// StyleContext::ColourTo.
func (s *ahkSim) commit(upTo, st int) {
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

func (s *ahkSim) setState(newState int) {
	s.commit(s.pos-1, s.state)
	s.state = newState
	s.segStart = s.pos
}

func (s *ahkSim) changeState(newState int) {
	s.state = newState
}

func (s *ahkSim) forwardSetState(newState int) {
	old := s.state
	s.forward()
	s.commit(s.pos-1, old)
	s.state = newState
	s.segStart = s.pos
}

// currentWord mirrors sc.GetCurrent(currentWord, 256): bytes from the segment
// start to the current position (exclusive).
func (s *ahkSim) currentWord() string {
	start := s.segStart
	end := min(s.pos, s.n)
	if start < 0 {
		start = 0
	}
	if start >= end || start >= s.n {
		return ""
	}
	word := s.line[start:end]
	if len(word) > 255 {
		word = word[:255]
	}
	return word
}

func (s *ahkSim) highlightKeyword(word string) {
	switch {
	case ahkInList(ahkControlFlow, word):
		s.changeState(ahkWordCf)
	case ahkInList(ahkCommands, word):
		s.changeState(ahkWordCmd)
	case ahkInList(ahkBuiltinFunctions, word):
		s.changeState(ahkWordFn)
	case len(word) > 0 && word[0] == '#' && ahkInList(ahkDirectives, word[1:]):
		s.changeState(ahkWordDir)
	case ahkInList(ahkKeysButtons, word):
		s.changeState(ahkWordKb)
	case ahkInList(ahkBuiltinVars, word):
		s.changeState(ahkWordVar)
	case ahkInList(ahkSpecialParams, word):
		s.changeState(ahkWordSp)
	default:
		s.changeState(ahkDefault)
	}
}

// runIteration executes one StyleContext loop body. Each C++ continue is
// modelled by calling forward() (the for-loop increment) and returning, since
// the outer driver also calls forward() after the body.
func (s *ahkSim) runIteration() {
	if s.nextState >= 0 {
		s.setState(s.nextState)
		s.nextState = -1
	}
	if s.state == ahkSynOperator {
		// Syntax operators last one character unless a branch below extends them.
		s.setState(ahkDefault)
	}
	if s.atLineEnd() && (s.bIsHotkey || s.bIsHotstring) {
		// Make hotkeys/hotstrings more visible by styling the line end Label.
		s.bIsHotkey = false
		s.bIsHotstring = false
		s.setState(ahkLabel)
	}
	if s.atLineStart() {
		if s.state != ahkCommentBlock && !s.bContinuationSection {
			// Prevent styles leaking back to the previous line.
			s.setState(ahkDefault)
		}
		s.bOnlySpaces = true
		s.bIsLabel = false
		s.bInExpression = false
		s.bInHexNumber = false
	}

	// Cases occurring in (almost) all states (not in comments).
	if s.state != ahkCommentLine && s.state != ahkCommentBlock && !ahkIsSpace(s.ch()) {
		if s.ch() == '`' {
			// Backtick escape sequence: style the escaped character and restore
			// the previous state after it.
			s.currentState = s.state
			s.setState(ahkEsc)
			s.forward()
			s.nextState = s.currentState
			s.forward() // continue
			return
		}
		if s.ch() == '%' && !s.bIsHotstring && !s.bInExprString &&
			s.state != ahkVarRef && s.state != ahkVarRefKw && s.state != ahkError {
			if ahkIsSpace(s.chNext()) {
				if s.state == ahkString {
					// Illegal unquoted character.
					s.setState(ahkError)
				} else {
					// '%' followed by a space is expression start.
					s.bInExpression = true
				}
			} else {
				// Variable reference.
				s.currentState = s.state
				s.setState(ahkSynOperator)
				s.nextState = ahkVarRef
				s.forward() // continue
				return
			}
		}
		if s.state != ahkString && !s.bInExpression {
			// Labels, hotkeys, hotstrings and remapping.
			if s.bOnlySpaces &&
				s.ch() != ',' && s.ch() != ';' && s.ch() != ':' &&
				s.ch() != '%' && s.ch() != '`' {
				s.bIsLabel = true
			}
			if s.bIsLabel && s.ch() == ':' && (ahkIsSpace(s.chNext()) || s.atLineEnd()) {
				s.changeState(ahkLabel)
				s.setState(ahkSynOperator)
				s.nextState = ahkDefault
				s.forward() // continue
				return
			} else if s.match(':', ':') {
				if s.bOnlySpaces {
					// Hotstring ::aa::Foo
					s.bIsHotstring = true
					s.setState(ahkSynOperator)
					s.forward()
					s.nextState = ahkLabel
					s.forward() // continue
					return
				}
				// Hotkey F2:: or remapping a::b
				s.bIsHotkey = true
				word := s.currentWord()
				if ahkInList(ahkKeysButtons, word) {
					s.changeState(ahkWordKb)
				}
				s.setState(ahkSynOperator)
				s.forward()
				if s.bIsHotstring {
					s.nextState = ahkString
				}
				s.forward() // continue
				return
			}
		}
	}
	// Check if the current string is still a label candidate.
	if s.bIsLabel && (s.ch() == ',' || s.ch() == '%' || s.ch() == '`' || ahkIsSpace(s.ch())) {
		s.bIsLabel = false
	}

	// Determine if the current state should terminate.
	switch s.state {
	case ahkCommentLine:
		if s.atLineEnd() {
			s.setState(ahkDefault)
		}
	case ahkCommentBlock:
		if s.bOnlySpaces && s.match('*', '/') {
			// End of a block comment at start of line (skipping whitespace).
			s.forward()
			s.forwardSetState(ahkDefault)
		}
	case ahkExpOperator:
		if !ahkIsExpOperator(s.ch()) {
			s.setState(ahkDefault)
		}
	case ahkString:
		if s.bContinuationSection {
			if s.bOnlySpaces && s.ch() == ')' {
				// End of continuation section.
				s.bContinuationSection = false
				s.setState(ahkSynOperator)
			}
		} else if s.bInExprString {
			if s.ch() == '"' {
				if s.chNext() == '"' {
					// In expression strings double quotes are doubled.
					s.forward() // Skip it
				} else {
					s.bInExprString = false
					s.forwardSetState(ahkDefault)
				}
			} else if s.atLineEnd() {
				s.changeState(ahkError)
			}
		} else {
			if s.ch() == ';' && ahkIsSpace(s.chPrev()) {
				// Line comments after code must be preceded by a space.
				s.setState(ahkCommentLine)
			}
		}
	case ahkNumber:
		if s.bInHexNumber {
			if !ahkIsHexDigit(s.ch()) {
				s.bInHexNumber = false
				s.setState(ahkDefault)
			}
		} else if !(ahkIsDigit(s.ch()) || s.ch() == '.') {
			s.setState(ahkDefault)
		}
	case ahkIdentifier:
		if !ahkWordChar(s.ch()) {
			word := s.currentWord()
			s.highlightKeyword(word)
			if word == "if" {
				s.bInExpression = true
			}
			s.setState(ahkDefault)
		}
	case ahkVarRef:
		if s.ch() == '%' {
			// End of variable reference.
			word := s.currentWord()
			if ahkInList(ahkBuiltinVars, word) {
				s.changeState(ahkVarRefKw)
			}
			s.setState(ahkSynOperator)
			s.nextState = s.currentState
			s.forward() // continue
			return
		} else if !ahkWordChar(s.ch()) {
			// Probably no terminating '%'.
			s.changeState(ahkError)
		}
	case ahkLabel:
		// Hotstring modifier or trigger string :*:aa::Foo or ::aa::Foo.
		if s.ch() == ':' {
			s.setState(ahkSynOperator)
			if s.chNext() == ':' {
				s.forward()
			}
			s.nextState = ahkLabel
			s.forward() // continue
			return
		}
	}

	// Determine if a new state should be entered.
	if s.state == ahkDefault {
		switch {
		case s.ch() == ';' && (s.bOnlySpaces || ahkIsSpace(s.chPrev())):
			// Line comments alone on the line or preceded by a space.
			s.setState(ahkCommentLine)
		case s.bOnlySpaces && s.match('/', '*'):
			// Comment at start of line (skipping whitespace).
			s.setState(ahkCommentBlock)
			s.forward()
		case s.ch() == '{' || s.ch() == '}':
			// Code block or special key {Enter}.
			s.setState(ahkSynOperator)
		case s.bOnlySpaces && s.ch() == '(':
			// Continuation section.
			s.bContinuationSection = true
			s.setState(ahkSynOperator)
			s.nextState = ahkString
		case s.match(':', '=') || s.match('+', '=') || s.match('-', '=') || s.match('/', '=') || s.match('*', '='):
			// Expression assignment.
			s.bInExpression = true
			s.setState(ahkSynOperator)
			s.forward()
			s.nextState = ahkDefault
		case ahkIsExpOperator(s.ch()):
			s.setState(ahkExpOperator)
		case s.ch() == '"':
			s.bInExprString = true
			s.setState(ahkString)
		case s.ch() == '0' && (s.chNext() == 'x' || s.chNext() == 'X'):
			// Hex number: skip "0x" and only accept A-F afterwards.
			s.bInHexNumber = true
			s.setState(ahkNumber)
			s.forward()
			s.forward()
		case ahkIsDigit(s.ch()) || (s.ch() == '.' && ahkIsDigit(s.chNext())):
			s.setState(ahkNumber)
		case ahkWordChar(s.ch()):
			s.setState(ahkIdentifier)
		case s.ch() == ',':
			s.setState(ahkSynOperator)
			s.nextState = ahkDefault
		case s.ch() == ':':
			if s.bOnlySpaces {
				// Start of hotstring :*:foo::Stuff or ::btw::Stuff.
				s.bIsHotstring = true
				s.setState(ahkSynOperator)
				if s.chNext() == ':' {
					s.forward()
				}
				s.nextState = ahkLabel
			}
		case ahkWordChar(s.ch()):
			s.setState(ahkIdentifier)
		}
	}
	if !ahkIsSpace(s.ch()) {
		s.bOnlySpaces = false
	}
	s.forward() // for-loop increment
}

// ahkTokenizer is a direct port of BowPad's custom LexAHK (CustomLexers/
// LexAHK.cxx, itself based on Notepad3's AHK lexer): comment/escape/operator/
// number/identifier/varref/label/keyword/hotkey/hotstring/continuation-section
// rules with exact-case Keywords word lists and LineStyle state carried across
// lines for block comments and continuation sections.
type ahkTokenizer struct{}

func (ahkTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	if line == "" && state == 0 {
		return nil, 0
	}
	n := len(line)
	s := &ahkSim{
		line:                 line,
		n:                    n,
		styles:               make([]int, n),
		state:                int(state & 31),
		bContinuationSection: state&(1<<5) != 0,
		bInExprString:        state&(1<<6) != 0,
		nextState:            int((state>>7)&31) - 1,
	}
	bOnlySpacesInit := !s.bContinuationSection
	s.bOnlySpaces = bOnlySpacesInit
	for s.pos <= s.n {
		s.runIteration()
	}
	// Complete the pending segment as the next line's line-start SetState
	// (or StyleContext::Complete at EOF) would.
	s.commit(s.n, s.state)

	next := uint64(s.state & 31)
	if s.bContinuationSection {
		next |= 1 << 5
	}
	if s.bInExprString {
		next |= 1 << 6
	}
	if s.nextState >= 0 {
		next |= uint64(s.nextState+1) << 7
	}
	if n == 0 {
		return nil, next
	}
	for i := 0; i < n; i++ {
		b.add(i+1, ahkKindForStyle(s.styles[i]))
	}
	return b.finish(len(line), editor.TokenText), next
}
