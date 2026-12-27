package bowpadlang

import (
	"github.com/egoist/mygo/ui/editor"
)

// Scintilla/Lexilla SCE_PO_* style ids used by LexPO.cxx.
const (
	poDefault = iota
	poComment
	poMsgID
	poMsgIDText
	poMsgStr
	poMsgStrText
	poMsgCtxt
	poMsgCtxtText
	poFuzzy
	poProgrammerComment
	poReference
	poFlags
	poMsgIDTextEOL
	poMsgStrTextEOL
	poMsgCtxtTextEOL
	poError
)

func poKindForStyle(style int) editor.TokenKind {
	switch style {
	case poComment, poProgrammerComment:
		return editor.TokenComment // COMMENT $(COMMENT) 008000
	case poMsgID:
		return editor.TokenKeyword // MSGID 000080 bold
	case poMsgIDText, poMsgIDTextEOL:
		return editor.TokenVariable // MSGID TEXT 000080
	case poMsgStr:
		return editor.TokenFunction // MSGSTR 000040 bold
	case poMsgStrText:
		return editor.TokenEscape // MSGSTR TEXT 000040
	case poMsgStrTextEOL:
		return editor.TokenDeleted // MSGSTR TEXT EOL 808000
	case poMsgCtxt:
		return editor.TokenType // MSGCTXT 800000 bold
	case poMsgCtxtText, poMsgCtxtTextEOL:
		return editor.TokenProperty // MSGCTXT TEXT 800000
	case poFuzzy:
		return editor.TokenStrong // FUZZY 008000 bold
	case poReference:
		return editor.TokenString // REFERENCE $(STRING) 808080
	case poFlags:
		return editor.TokenMeta // FLAGS $(PREPROCESSOR) 804000
	case poError:
		return editor.TokenInvalid // ERROR 008080 italic
	default:
		return editor.TokenText
	}
}

type poSim struct {
	line         string
	n            int
	styles       []int
	pos          int
	segStart     int
	state        int
	curLineState int
	escaped      bool
}

func (s *poSim) charAt(pos int) byte {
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

func (s *poSim) ch() byte        { return s.charAt(s.pos) }
func (s *poSim) atLineEnd() bool { return s.pos >= s.n }
func (s *poSim) matchStr(str string) bool {
	if s.pos+len(str) > s.n {
		return false
	}
	return s.line[s.pos:s.pos+len(str)] == str
}

func (s *poSim) forward() { s.pos++ }

func (s *poSim) commit(upTo, st int) {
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

func (s *poSim) setState(newState int) {
	s.commit(s.pos-1, s.state)
	s.state = newState
	s.segStart = s.pos
}

func (s *poSim) changeState(newState int) { s.state = newState }

func (s *poSim) forwardSetState(newState int) {
	old := s.state
	s.forward()
	s.commit(s.pos-1, old)
	s.state = newState
	s.segStart = s.pos
}

func (s *poSim) run() {
	for s.pos <= s.n {
		// Whether we should leave a state.
		switch s.state {
		case poComment, poProgrammerComment, poReference, poFlags, poFuzzy:
			if s.atLineEnd() {
				s.setState(poDefault)
			} else if s.state == poFlags && s.matchStr("fuzzy") {
				s.changeState(poFuzzy)
			}
		case poMsgCtxt, poMsgID, poMsgStr:
			if ahkIsSpace(s.ch()) {
				s.setState(poDefault)
			}
		case poError:
			if s.atLineEnd() {
				s.setState(poDefault)
			}
		case poMsgCtxtText, poMsgIDText, poMsgStrText:
			if s.atLineEnd() {
				if s.state == poMsgCtxtText {
					s.changeState(poMsgCtxtTextEOL)
				} else if s.state == poMsgIDText {
					s.changeState(poMsgIDTextEOL)
				} else if s.state == poMsgStrText {
					s.changeState(poMsgStrTextEOL)
				}
				s.setState(poDefault)
				s.escaped = false
			} else {
				if s.escaped {
					s.escaped = false
				} else if s.ch() == '\\' {
					s.escaped = true
				} else if s.ch() == '"' {
					s.forwardSetState(poDefault)
				}
			}
		}

		// Whether we should enter a new state.
		if s.state == poDefault {
			atLineStart := s.pos == 0
			if atLineStart {
				if s.curLineState == poComment {
					s.curLineState = poDefault
				}
				for s.pos < s.n && !s.atLineEnd() && ahkIsSpace(s.ch()) {
					s.forward()
				}
			}
			ch := s.ch()
			if atLineStart && ch == '#' {
				next := s.charAt(s.pos + 1)
				if next == '.' {
					s.setState(poProgrammerComment)
				} else if next == ':' {
					s.setState(poReference)
				} else if next == ',' {
					s.setState(poFlags)
				} else {
					s.setState(poComment)
				}
			} else if atLineStart && s.matchStr("msgid") {
				s.setState(poMsgID)
			} else if atLineStart && s.matchStr("msgstr") {
				s.setState(poMsgStr)
			} else if atLineStart && s.matchStr("msgctxt") {
				s.setState(poMsgCtxt)
			} else if ch == '"' {
				if s.curLineState == poMsgCtxt || s.curLineState == poMsgCtxtText {
					s.setState(poMsgCtxtText)
				} else if s.curLineState == poMsgID || s.curLineState == poMsgIDText {
					s.setState(poMsgIDText)
				} else if s.curLineState == poMsgStr || s.curLineState == poMsgStrText {
					s.setState(poMsgStrText)
				} else {
					s.setState(poError)
				}
			} else if !ahkIsSpace(ch) {
				s.setState(poError)
			}
			if s.state != poDefault {
				s.curLineState = s.state
			}
		}
		s.forward()
	}
	s.commit(s.n, s.state)
}

// poTokenizer is a direct port of Lexilla's LexPO.cxx: line-leading (after
// whitespace) comments #/##/#./#:/#, flags and fuzzy change, msgid/msgstr/
// msgctxt directive states, quoted continuation text states chosen from the
// previous non-default line state, backslash-escaped quotes, EOL error/text
// states, and ERROR for unexpected non-space characters. State stores the
// current line state (last non-default style seen), as LexPO's line state does.
type poTokenizer struct{}

func (poTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	curLineState := int(state & 15)
	n := len(line)
	s := &poSim{
		line:         line,
		n:            n,
		styles:       make([]int, n),
		state:        poDefault,
		curLineState: curLineState,
	}
	s.run()
	if n == 0 {
		return nil, uint64(s.curLineState)
	}
	for i := 0; i < n; i++ {
		b.add(i+1, poKindForStyle(s.styles[i]))
	}
	return b.finish(len(line), editor.TokenText), uint64(s.curLineState)
}
