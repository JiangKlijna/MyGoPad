package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// Scintilla/Lexilla SCE_TCL_* style ids used by LexTCL.cxx.
const (
	tclDefault = iota
	tclComment
	tclCommentLine
	tclNumber
	tclWordInQuote
	tclInQuote
	tclOperator
	tclIdentifier
	tclSubstitution
	tclSubBrace
	tclModifier
	tclExpand
	tclWord
	tclWord2
	tclWord3
	tclWord4
	tclWord5
	tclWord6
	tclWord7
	tclWord8
	tclCommentBox
	tclBlockComment
)

// Line state bits stored between lines, matching LexTCL's tLineState.
const (
	tclLSDefault         = 0
	tclLSOpenComment     = 1
	tclLSOpenDoubleQuote = 2
	tclLSCommentBox      = 3
	tclLSMaskState       = 0xf
	tclLSCommandExpected = 16
	tclLSBraceOnly       = 32
)

// Extra per-line state carried by this port: fold-comment state (needed for
// keyword classification), subParen (not reset at LexTCL's line end), and the
// brace/comment fold level.
const (
	tclCarryCommentLevel = 1 << 6
	tclCarrySubParen     = 1 << 7
	tclCarryLevelShift   = 8
)

func tclEncodeState(lineState int, expected, subBrace, commentLevel, subParen bool, currentLevel int) uint64 {
	v := uint64(lineState & tclLSMaskState)
	if expected {
		v |= tclLSCommandExpected
	}
	if subBrace {
		v |= tclLSBraceOnly
	}
	if commentLevel {
		v |= tclCarryCommentLevel
	}
	if subParen {
		v |= tclCarrySubParen
	}
	v |= uint64(uint32(int32(currentLevel))) << tclCarryLevelShift
	return v
}

func tclDecodeState(state uint64) (lineState int, expected, subBrace, commentLevel, subParen bool, currentLevel int) {
	lineState = int(state & tclLSMaskState)
	expected = state&tclLSCommandExpected != 0
	subBrace = state&tclLSBraceOnly != 0
	commentLevel = state&tclCarryCommentLevel != 0
	subParen = state&tclCarrySubParen != 0
	currentLevel = int(int32(uint32(state >> tclCarryLevelShift)))
	return
}

func tclKindForStyle(style int) editor.TokenKind {
	switch style {
	case tclComment, tclCommentLine, tclCommentBox, tclBlockComment:
		return editor.TokenComment // COMMENT/COMMENT LINE/COMMENT BOX/BLOCK COMMENT $(COMMENT...)
	case tclNumber:
		return editor.TokenNumber // NUMBER FF8000
	case tclWordInQuote, tclInQuote, tclSubstitution, tclSubBrace:
		return editor.TokenString // WORD IN QUOTE/IN QUOTE/SUBSTITUTION/SUB BRACE 808080
	case tclOperator:
		return editor.TokenOperator // OPERATOR 000080 bold
	case tclIdentifier:
		return editor.TokenProperty // IDENTIFIER 0000FF
	case tclModifier:
		return editor.TokenMeta // MODIFIER $(MODIFIER) 804000
	case tclWord:
		return editor.TokenKeyword // WORD $(KEYWORDS) 0000FF bold
	case tclWord2:
		return editor.TokenFunction // WORD2 $(KEYWORD2) 0000B0 bold
	case tclWord3:
		return editor.TokenType // WORD3 $(KEYWORD3) 0000A0 bold
	case tclWord4, tclWord5, tclWord6, tclWord7, tclWord8:
		return editor.TokenConstant // WORD4-8 $(KEYWORD4) 000090 bold
	default:
		return editor.TokenText // DEFAULT and EXPAND $(EXPAND) 000000
	}
}

func tclIsDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func tclIsUpper(ch byte) bool { return ch >= 'A' && ch <= 'Z' }

func tclIsLower(ch byte) bool { return ch >= 'a' && ch <= 'z' }

func tclIsAlpha(ch byte) bool { return tclIsUpper(ch) || tclIsLower(ch) }

func tclIsAlnum(ch byte) bool { return tclIsAlpha(ch) || tclIsDigit(ch) }

func tclIsHexDigit(ch byte) bool {
	return tclIsDigit(ch) || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

// tclIsWordChar mirrors LexTCL's IsAWordChar: all bytes >= 0x80 are accepted
// as word characters, plus ASCII alphanumerics, '_', ':' and '.'.
func tclIsWordChar(ch byte) bool {
	return ch >= 0x80 || tclIsAlnum(ch) || ch == '_' || ch == ':' || ch == '.'
}

// tclIsWordStart mirrors LexTCL's IsAWordStart.
func tclIsWordStart(ch byte) bool {
	return ch >= 0x80 || ch == ':' || tclIsAlpha(ch) || ch == '_'
}

// tclIsNumberChar mirrors LexTCL's IsANumberChar.
func tclIsNumberChar(ch byte) bool {
	return ch < 0x80 && (tclIsHexDigit(ch) || tclIsUpper(ch) && ch == 'E' || ch == '.' || ch == '-' || ch == '+')
}

func tclIsSpaceChar(ch byte) bool {
	return ch == ' ' || (ch >= 9 && ch <= 13)
}

// tclIsOperator mirrors Lexilla's isoperator(CharacterSet.h).
func tclIsOperator(ch byte) bool {
	if tclIsAlnum(ch) {
		return false
	}
	switch ch {
	case '%', '^', '&', '*', '(', ')', '-', '+', '=', '|', '{', '}', '[', ']',
		':', ';', '<', '>', ',', '/', '?', '!', '.', '~':
		return true
	}
	return false
}

func tclIsComment(style int) bool {
	return style == tclComment || style == tclCommentLine || style == tclCommentBox || style == tclBlockComment
}

// tclSim simulates StyleContext and LexTCL's per-line state machine over one
// line plus a synthetic line-ending character.
type tclSim struct {
	line         string
	n            int
	styles       []int
	pos          int
	segStart     int
	state        int
	lineState    int
	expected     bool
	subBrace     bool
	subParen     bool
	commentLevel bool
	currentLevel int
	prevSlash    bool
	visibleChars bool
	finished     bool
	carry        uint64
}

func (s *tclSim) charAt(pos int) byte {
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

func (s *tclSim) ch() byte          { return s.charAt(s.pos) }
func (s *tclSim) chNext() byte      { return s.charAt(s.pos + 1) }
func (s *tclSim) chPrev() byte      { return s.charAt(s.pos - 1) }
func (s *tclSim) forward()          { s.pos++ }
func (s *tclSim) atLineStart() bool { return s.pos == 0 }
func (s *tclSim) atLineEnd() bool   { return s.pos >= s.n }

func (s *tclSim) getRelative(off int) byte { return s.charAt(s.pos + off) }

func (s *tclSim) commit(upTo, st int) {
	end := min(upTo, s.n-1)
	for k := s.segStart; k <= end; k++ {
		if k >= 0 && k < s.n {
			s.styles[k] = st
		}
	}
	if upTo+1 > s.segStart {
		s.segStart = upTo + 1
	}
}

func (s *tclSim) setState(st int) {
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *tclSim) changeState(st int) { s.state = st }

func (s *tclSim) forwardSetState(st int) {
	s.forward()
	s.commit(s.pos-1, s.state)
	s.state = st
}

// getCurrent ports sc.GetCurrent(w, sizeof(w)): the current segment up to
// currentPos, capped to 99 bytes plus a NUL terminator in C.
func (s *tclSim) getCurrent() string {
	start := s.segStart
	if start < 0 {
		start = 0
	}
	end := s.pos
	if end > s.n {
		end = s.n
	}
	if start >= end || start >= s.n {
		return ""
	}
	if end-start > 99 {
		end = start + 99
	}
	return s.line[start:end]
}

// classifyWord ports the word-at-delimiter block of LexTCL (lines 152-185).
func (s *tclSim) classifyWord() {
	w := s.getCurrent()
	if len(w) > 0 && w[len(w)-1] == '\r' {
		w = w[:len(w)-1]
	}
	word := strings.TrimLeft(w, ":")
	quote := s.state == tclInQuote
	if s.commentLevel || s.expected {
		if _, ok := tclList1[word]; ok {
			s.changeState(map[bool]int{true: tclWordInQuote, false: tclWord}[quote])
		} else if _, ok := tclList2[word]; ok {
			s.changeState(map[bool]int{true: tclWordInQuote, false: tclWord2}[quote])
		} else if _, ok := tclList3[word]; ok {
			s.changeState(map[bool]int{true: tclWordInQuote, false: tclWord3}[quote])
		} else if _, ok := tclList4[word]; ok {
			s.changeState(map[bool]int{true: tclWordInQuote, false: tclWord4}[quote])
		} else if s.getRelative(-len(word)-1) == '{' && tclWord5Contains(word) && s.ch() == '}' {
			s.changeState(tclExpand)
		}
		if _, ok := tclList6[word]; ok {
			s.changeState(tclWord5)
		} else if _, ok := tclList7[word]; ok {
			s.changeState(tclWord6)
		} else if _, ok := tclList8[word]; ok {
			s.changeState(tclWord7)
		} else if _, ok := tclList9[word]; ok {
			s.changeState(tclWord8)
		}
	}
	s.expected = false
	if quote {
		s.setState(tclInQuote)
	} else {
		s.setState(tclDefault)
	}
}

func tclWord5Contains(word string) bool {
	_, ok := tclList5[word]
	return ok
}

func tclWord6In(word string) bool {
	_, ok := tclList6[word]
	return ok
}

func tclWord7In(word string) bool {
	_, ok := tclList7[word]
	return ok
}

func tclWord8In(word string) bool {
	_, ok := tclList8[word]
	return ok
}

func tclWord9In(word string) bool {
	_, ok := tclList9[word]
	return ok
}

// finishLine ports the atLineEnd bookkeeping of LexTCL: fold-comment level,
// line state calculation, and state reset. The synthetic line-ending char is
// not stored in styles, so the pending segment is committed through n-1.
func (s *tclSim) finishLine() {
	s.lineState = tclLSDefault
	// foldComment is true for BowPad's [SCLEX_TCL] Prop_fold.comment=1.
	if s.state != tclComment && tclIsComment(s.state) {
		if s.currentLevel == 0 {
			s.currentLevel++
			s.commentLevel = true
		}
	} else if s.visibleChars && s.commentLevel {
		s.currentLevel--
		s.commentLevel = false
	}
	if s.state == tclInQuote {
		s.lineState = tclLSOpenDoubleQuote
	} else if s.prevSlash {
		if tclIsComment(s.state) {
			s.lineState = tclLSOpenComment
		}
	} else if s.state == tclCommentBox {
		s.lineState = tclLSCommentBox
	}
	s.commit(s.n-1, s.state)
	s.carry = tclEncodeState(s.lineState, s.expected, s.subBrace, s.commentLevel, s.subParen, s.currentLevel)
	s.prevSlash = false
	s.visibleChars = false
	s.finished = true
}

// enterDefault ports LexTCL's "Determine if a new state should be entered"
// switch for SCE_TCL_DEFAULT.
func (s *tclSim) enterDefault() {
	ch := s.ch()
	if tclIsWordStart(ch) {
		s.setState(tclIdentifier)
		return
	}
	if tclIsDigit(ch) && !tclIsWordChar(s.chPrev()) {
		s.setState(tclNumber)
		return
	}
	switch ch {
	case '"':
		s.setState(tclInQuote)
	case '{':
		s.setState(tclOperator)
		s.expected = true
		s.currentLevel++
	case '}':
		s.setState(tclOperator)
		s.expected = true
		s.currentLevel--
	case '[':
		s.expected = true
		s.setState(tclOperator)
	case ']', '(', ')':
		s.setState(tclOperator)
	case ';':
		s.expected = true
	case '$':
		s.subParen = false
		if s.chNext() != '{' {
			s.setState(tclSubstitution)
		} else {
			s.setState(tclOperator) // '$'
			s.forward()             // '{'
			s.forwardSetState(tclSubBrace)
			s.subBrace = true
		}
	case '#':
		prev := s.chPrev()
		if (tclIsSpaceChar(prev) || tclIsOperator(prev)) && tclIsHexDigit(s.chNext()) {
			s.setState(tclNumber)
		}
	case '-':
		if tclIsDigit(s.chNext()) {
			s.setState(tclNumber)
		} else {
			s.setState(tclModifier)
		}
	default:
		if tclIsOperator(ch) {
			s.setState(tclOperator)
		}
	}
}

func (s *tclSim) run() {
	for ; s.pos <= s.n; s.forward() {
	next:
		if s.ch() == '\r' && s.chNext() == '\n' {
			continue
		}
		if s.lineState != tclLSDefault {
			s.setState(tclDefault)
			switch s.lineState {
			case tclLSOpenComment:
				s.setState(tclCommentLine)
			case tclLSOpenDoubleQuote:
				s.setState(tclInQuote)
			case tclLSCommentBox:
				if s.ch() == '#' || (s.ch() == ' ' && s.chNext() == '#') {
					s.setState(tclCommentBox)
				}
			}
			s.lineState = tclLSDefault
		}

		if s.subBrace {
			if s.ch() == '}' {
				s.subBrace = false
				s.setState(tclOperator)
				s.forwardSetState(tclDefault)
				goto next
			}
			s.setState(tclSubBrace)
			if !s.atLineEnd() {
				continue
			}
		} else if s.state == tclDefault || s.state == tclOperator {
			s.expected = s.expected && (tclIsSpaceChar(s.ch()) || tclIsWordStart(s.ch()) || s.ch() == '#')
		} else if s.state == tclSubstitution {
			switch s.ch() {
			case '(':
				s.subParen = true
				s.setState(tclOperator)
				s.forwardSetState(tclSubstitution)
				continue
			case ')':
				s.setState(tclOperator)
				s.subParen = false
				continue
			case '$':
				continue
			case ',':
				s.setState(tclOperator)
				if s.subParen {
					s.forwardSetState(tclSubstitution)
					goto next
				}
				continue
			default:
				if !tclIsWordChar(s.ch()) {
					s.setState(tclDefault)
					s.subParen = false
				}
			}
		} else if tclIsComment(s.state) {
			// comments run to line end
		} else if !tclIsWordChar(s.ch()) {
			if (s.state == tclIdentifier && s.expected) || s.state == tclModifier {
				s.classifyWord()
			} else if s.state == tclModifier || s.state == tclIdentifier {
				s.setState(tclDefault)
			}
		}

		if s.atLineEnd() {
			s.finishLine()
			return
		}

		if s.prevSlash {
			s.prevSlash = false
			if s.ch() == '#' && tclIsNumberChar(s.chNext()) {
				s.forwardSetState(tclNumber)
			}
			continue
		}
		s.prevSlash = s.ch() == '\\'
		if tclIsComment(s.state) {
			continue
		}
		if s.atLineStart() {
			s.visibleChars = false
			if s.state != tclInQuote && !tclIsComment(s.state) {
				s.setState(tclDefault)
				s.expected = tclIsWordStart(s.ch()) || tclIsSpaceChar(s.ch())
			}
		}

		switch s.state {
		case tclNumber:
			if !tclIsNumberChar(s.ch()) {
				s.setState(tclDefault)
			}
		case tclInQuote:
			if s.ch() == '"' {
				s.forwardSetState(tclDefault)
				s.visibleChars = true
				goto next
			} else if s.ch() == '[' || s.ch() == ']' || s.ch() == '$' {
				s.setState(tclOperator)
				s.expected = s.ch() == '['
				s.forwardSetState(tclInQuote)
				goto next
			}
			continue
		case tclOperator:
			s.setState(tclDefault)
		}

		if s.ch() == '#' {
			if s.visibleChars {
				if s.state != tclInQuote && s.expected {
					s.setState(tclComment)
				}
			} else {
				s.setState(tclCommentLine)
				if s.chNext() == '~' {
					s.setState(tclBlockComment)
				}
				if s.atLineStart() && (s.chNext() == '#' || s.chNext() == '-') {
					s.setState(tclCommentBox)
				}
			}
		}

		if !tclIsSpaceChar(s.ch()) {
			s.visibleChars = true
		}

		if s.ch() == '\\' {
			s.prevSlash = true
			continue
		}

		if s.state == tclDefault {
			s.enterDefault()
		}
	}
	if !s.finished {
		s.finishLine()
	}
}

// tclTokenizer is a direct port of Lexilla's LexTCL.cxx with BowPad's
// [SCLEX_TCL]/[lang_TCL] Keywords1-5 (Keywords6-9 are empty). It carries the
// line state flags (open comment, open double quote, comment box, command
// expected, brace-only), fold-comment level, brace level and subParen.
// All branches, gotos, forward-only steps, word classification (leading ':'
// removal, quoted words, {expand}), number/hex/modifier rules, operators,
// substitutions, backslash escapes and line-end transitions follow the C++.
type tclTokenizer struct{}

func (tclTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	lineState, expected, subBrace, commentLevel, subParen, currentLevel := tclDecodeState(state)
	s := &tclSim{
		line:         line,
		n:            n,
		styles:       make([]int, n),
		state:        tclDefault,
		lineState:    lineState,
		expected:     expected,
		subBrace:     subBrace,
		commentLevel: commentLevel,
		subParen:     subParen,
		currentLevel: currentLevel,
	}
	s.run()
	final := s.carry
	if n == 0 {
		return nil, final
	}
	for i := 0; i < n; i++ {
		b.add(i+1, tclKindForStyle(s.styles[i]))
	}
	return b.finish(n, editor.TokenText), final
}

func bowPadTclLanguage() *editor.Language {
	return &editor.Language{
		Name:        "Tcl",
		Extensions:  []string{".tcl", ".tk"},
		LineComment: "#",
		Tokenizer:   tclTokenizer{},
		Brackets:    bowPadBrackets,
	}
}
