package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// Scintilla/Lexilla SCE_FORTH_* style ids used by LexForth.cxx.
const (
	forthDefault = iota
	forthComment
	forthCommentML
	forthIdentifier
	forthControl
	forthKeyword
	forthDefword
	forthPreword1
	forthPreword2
	forthNumber
	forthString
	forthLocale
)

func forthKindForStyle(style int) editor.TokenKind {
	switch style {
	case forthComment, forthCommentML:
		return editor.TokenComment // COMMENT/COMMENT ML $(COMMENT) 008000
	case forthIdentifier, forthKeyword:
		return editor.TokenKeyword // IDENTIFIER/KEYWORD $(KEYWORDS) 0000FF bold (both share kind/color)
	case forthControl:
		return editor.TokenMeta // CONTROL $(SPECIAL) 800000
	case forthDefword:
		return editor.TokenFunction // DEFWORD $(KEYWORD2) 0000B0 bold
	case forthPreword1:
		return editor.TokenType // PREWORD1 $(KEYWORD3) 0000A0 bold
	case forthPreword2:
		return editor.TokenVariable // PREWORD2 $(KEYWORD4) 000090 bold
	case forthNumber:
		return editor.TokenNumber // NUMBER $(NUMBER) FF8000
	case forthString:
		return editor.TokenString // STRING $(STRING) 808080
	case forthLocale:
		return editor.TokenEscape // LOCALE 0000CC
	default:
		return editor.TokenText
	}
}

func forthIsDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func forthIsUpper(ch byte) bool { return ch >= 'A' && ch <= 'Z' }

func forthIsLower(ch byte) bool { return ch >= 'a' && ch <= 'z' }

func forthIsAlpha(ch byte) bool { return forthIsUpper(ch) || forthIsLower(ch) }

func forthIsAlnum(ch byte) bool { return forthIsAlpha(ch) || forthIsDigit(ch) }

func forthIsXDigit(ch byte) bool {
	return forthIsDigit(ch) || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

// forthIsSpace mirrors C isspace for ASCII bytes.
func forthIsSpace(ch byte) bool {
	return ch == ' ' || (ch >= 9 && ch <= 13)
}

func forthIsSpaceChar(ch byte) bool { return ch < 0x80 && forthIsSpace(ch) }

// forthIsWordStart mirrors LexForth's IsAWordStart including symbolic Forth
// words: ! # ' ( * + , - . / < = > ? @ [ \ ] _
func forthIsWordStart(ch byte) bool {
	if ch >= 0x80 {
		return false
	}
	if forthIsAlnum(ch) {
		return true
	}
	switch ch {
	case '!', '#', '\'', '(', '*', '+', ',', '-', '.', '/', '<', '=', '>', '?', '@', '[', '\\', ']', '_':
		return true
	}
	return false
}

func forthIsNumChar(ch byte) bool {
	return ch < 0x80 && (forthIsXDigit(ch) || ch == '.' || ch == 'e' || ch == 'E')
}

// forthSim simulates StyleContext for LexForth over one line plus a synthetic
// line-ending character.
type forthSim struct {
	line     string
	n        int
	styles   []int
	pos      int
	segStart int
	state    int
}

func (s *forthSim) charAt(pos int) byte {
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

func (s *forthSim) ch() byte           { return s.charAt(s.pos) }
func (s *forthSim) chNext() byte       { return s.charAt(s.pos + 1) }
func (s *forthSim) chPrev() byte       { return s.charAt(s.pos - 1) }
func (s *forthSim) forward()           { s.pos++ }
func (s *forthSim) atLineStart() bool  { return s.pos == 0 }
func (s *forthSim) matchLineEnd() bool { return s.pos == s.n }

func (s *forthSim) commit(upTo, st int) {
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

func (s *forthSim) setState(st int) {
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *forthSim) changeState(st int) { s.state = st }

func (s *forthSim) forwardSetState(st int) {
	s.forward()
	s.commit(s.pos-1, s.state)
	s.state = st
}

// getCurrentLowered ports sc.GetCurrentLowered(s, 100): the current segment
// up to currentPos, ASCII-lowercased and capped to 99 bytes.
func (s *forthSim) getCurrentLowered() string {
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

func forthWordIn(set map[string]struct{}, word string) bool {
	_, ok := set[word]
	return ok
}

func (s *forthSim) classifyAtSpace() {
	if !forthIsSpaceChar(s.ch()) {
		return
	}
	word := s.getCurrentLowered()
	newState := forthDefault
	if s.state == forthNumber {
		newState = forthNumber
	}
	if forthWordIn(forthWordControl, word) {
		s.changeState(forthControl)
	} else if forthWordIn(forthWordKeyword, word) {
		s.changeState(forthKeyword)
	} else if forthWordIn(forthWordDefword, word) {
		s.changeState(forthDefword)
	} else if forthWordIn(forthWordPre1, word) {
		s.changeState(forthPreword1)
	} else if forthWordIn(forthWordPre2, word) {
		s.changeState(forthPreword2)
	} else if forthWordIn(forthWordString, word) {
		s.changeState(forthString)
		newState = forthString
	}
	s.setState(newState)
}

func (s *forthSim) run() {
	for s.pos <= s.n {
		// Determine if the current state should terminate.
		switch s.state {
		case forthComment:
			if s.matchLineEnd() {
				s.setState(forthDefault)
			}
		case forthCommentML:
			if s.ch() == ')' {
				s.forwardSetState(forthDefault)
			}
		case forthIdentifier, forthNumber:
			if forthIsSpaceChar(s.ch()) {
				s.classifyAtSpace()
			}
			if s.state == forthNumber {
				if forthIsSpaceChar(s.ch()) {
					s.setState(forthDefault)
				} else if !forthIsNumChar(s.ch()) {
					s.changeState(forthIdentifier)
				}
			}
		case forthString:
			if s.ch() == '"' {
				s.forwardSetState(forthDefault)
			}
		case forthLocale:
			if s.ch() == '}' {
				s.forwardSetState(forthDefault)
			}
		case forthDefword:
			if forthIsSpaceChar(s.ch()) {
				s.setState(forthDefault)
			}
		}

		// Determine if a new state should be entered.
		if s.state == forthDefault {
			ch := s.ch()
			next := s.chNext()
			prev := s.chPrev()
			switch {
			case ch == '\\' && (s.atLineStart() || forthIsSpaceChar(prev)) && forthIsSpaceChar(next):
				s.setState(forthComment)
			case ch == '(' && (s.atLineStart() || forthIsSpaceChar(prev)) &&
				(s.matchLineEnd() || forthIsSpaceChar(next)):
				s.setState(forthCommentML)
			case ch == '$' && next < 0x80 && forthIsXDigit(next):
				s.setState(forthNumber)
				for s.pos <= s.n && s.chNext() < 0x80 && forthIsXDigit(s.chNext()) {
					s.forward()
				}
			case ch == '%' && next < 0x80 && (next == '0' || next == '1'):
				s.setState(forthNumber)
				for s.pos <= s.n && s.chNext() < 0x80 && (s.chNext() == '0' || s.chNext() == '1') {
					s.forward()
				}
			case ch < 0x80 && (forthIsXDigit(ch) || ((ch == '.' || ch == '-') && next < 0x80 && forthIsXDigit(next))):
				s.setState(forthNumber)
			case forthIsWordStart(ch):
				s.setState(forthIdentifier)
			case ch == '{':
				s.setState(forthLocale)
			case ch == ':' && next < 0x80 && forthIsSpace(next):
				s.setState(forthDefword)
				for s.pos <= s.n && s.chNext() < 0x80 && forthIsSpace(s.chNext()) {
					s.forward()
				}
			case ch == ';' && (s.atLineStart() || forthIsSpaceChar(prev)) &&
				(s.matchLineEnd() || forthIsSpaceChar(next)):
				s.setState(forthDefword)
				s.forwardSetState(forthDefault)
			}
		}
		s.forward()
	}
	s.commit(s.n, s.state)
}

// forthTokenizer is a direct port of Lexilla's LexForth.cxx with BowPad's
// [SCLEX_FORTH]/[lang_Forth] Keywords1-6: control, keyword, defword,
// preword1, preword2 and string-definition lists (lowercased current word).
type forthTokenizer struct{}

func (forthTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	s := &forthSim{
		line:   line,
		n:      n,
		styles: make([]int, n),
		state:  int(state & 15),
	}
	s.run()
	final := uint64(s.state & 15)
	if n == 0 {
		return nil, final
	}
	for i := 0; i < n; i++ {
		b.add(i+1, forthKindForStyle(s.styles[i]))
	}
	return b.finish(n, editor.TokenText), final
}
