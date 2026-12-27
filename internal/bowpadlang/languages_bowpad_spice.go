package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// Scintilla/Lexilla SCE_SPICE_* style ids used by LexSpice.cxx.
const (
	spiceDefault = iota
	spiceIdentifier
	spiceKeyword
	spiceKeyword2
	spiceKeyword3
	spiceNumber
	spiceDelimiter
	spiceValue
	spiceCommentLine
)

func spiceKindForStyle(style int) editor.TokenKind {
	switch style {
	case spiceIdentifier:
		return editor.TokenProperty // IDENTIFIER $(IDENTIFIER) 0000FF
	case spiceKeyword:
		return editor.TokenKeyword // KEYWORD $(KEYWORDS) 0000FF bold
	case spiceKeyword2:
		return editor.TokenFunction // KEYWORD2 $(KEYWORD2) 0000B0 bold
	case spiceKeyword3:
		return editor.TokenType // KEYWORD3 $(KEYWORD3) 0000A0 bold
	case spiceNumber:
		return editor.TokenNumber // NUMBER $(NUMBER) FF8000
	case spiceDelimiter:
		return editor.TokenOperator // DELIMITER $(DELIMITER) 000080 bold
	case spiceValue:
		return editor.TokenConstant // VALUE $(VALUE) FF8000 (declared, unused by LexSpice)
	case spiceCommentLine:
		return editor.TokenComment // COMMENT LINE $(COMMENT LINE) 008000
	default:
		return editor.TokenText
	}
}

func spiceIsDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func spiceIsLower(ch byte) bool { return ch >= 'a' && ch <= 'z' }

func spiceIsUpper(ch byte) bool { return ch >= 'A' && ch <= 'Z' }

func spiceIsAlpha(ch byte) bool { return spiceIsLower(ch) || spiceIsUpper(ch) }

// spiceIsSpace mirrors Lexilla IsASpace: space or TAB..CR.
func spiceIsSpace(ch byte) bool { return ch == ' ' || (ch >= 9 && ch <= 13) }

func spiceIsDelimiter(ch byte) bool {
	switch ch {
	case '&', '\'', '(', ')', '*', '+', ',', '-', '.', '/', ':', ';', '<', '=', '>', '|':
		return true
	}
	return false
}

func spiceIsSeparatorOrDelimiter(ch byte) bool {
	return spiceIsSpace(ch) || spiceIsDelimiter(ch)
}

// spiceSim simulates StyleContext for LexSpice over one line plus a synthetic
// line-ending character. LexSpice's loop has no automatic Forward: each
// branch helper consumes characters until it sets state back to DEFAULT.
type spiceSim struct {
	line                      string
	n                         int
	styles                    []int
	pos                       int
	segStart                  int
	state                     int
	apostropheStartsAttribute bool
}

func (s *spiceSim) charAt(pos int) byte {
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

func (s *spiceSim) ch() byte          { return s.charAt(s.pos) }
func (s *spiceSim) chNext() byte      { return s.charAt(s.pos + 1) }
func (s *spiceSim) chPrev() byte      { return s.charAt(s.pos - 1) }
func (s *spiceSim) forward()          { s.pos++ }
func (s *spiceSim) atLineStart() bool { return s.pos == 0 }
func (s *spiceSim) atLineEnd() bool   { return s.pos >= s.n }

func (s *spiceSim) commit(upTo, st int) {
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

func (s *spiceSim) setState(st int) {
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *spiceSim) changeState(st int) { s.state = st }

func (s *spiceSim) forwardSetState(st int) {
	s.forward()
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *spiceSim) colouriseComment() {
	s.setState(spiceCommentLine)
	for !s.atLineEnd() {
		s.forward()
	}
}

func (s *spiceSim) colouriseDelimiter() {
	s.apostropheStartsAttribute = s.ch() == '\''
	s.setState(spiceDelimiter)
	s.forwardSetState(spiceDefault)
}

func (s *spiceSim) colouriseWhiteSpace() {
	s.setState(spiceDefault)
	s.forwardSetState(spiceDefault)
}

func (s *spiceSim) colouriseNumber() {
	s.apostropheStartsAttribute = true
	s.setState(spiceNumber)
	for !spiceIsSeparatorOrDelimiter(s.ch()) || (s.ch() == '.' && s.chNext() != '.') {
		s.forward()
	}
	// Special case: exponent with sign.
	if (s.chPrev() == 'e' || s.chPrev() == 'E') && (s.ch() == '+' || s.ch() == '-') {
		s.forward()
		for !spiceIsSeparatorOrDelimiter(s.ch()) {
			s.forward()
		}
	}
	s.setState(spiceDefault)
}

func (s *spiceSim) colouriseWord() {
	s.apostropheStartsAttribute = true
	s.setState(spiceIdentifier)
	var word []byte
	for !s.atLineEnd() && !spiceIsSeparatorOrDelimiter(s.ch()) {
		c := s.ch()
		if spiceIsUpper(c) {
			c += 'a' - 'A'
		}
		word = append(word, c)
		s.forward()
	}
	w := string(word)
	if _, ok := spiceWords[w]; ok {
		s.changeState(spiceKeyword)
		if w != "all" {
			s.apostropheStartsAttribute = false
		}
	} else if _, ok := spiceWords2[w]; ok {
		s.changeState(spiceKeyword2)
		if w != "all" {
			s.apostropheStartsAttribute = false
		}
	} else if _, ok := spiceWords3[w]; ok {
		s.changeState(spiceKeyword3)
		if w != "all" {
			s.apostropheStartsAttribute = false
		}
	}
	s.setState(spiceDefault)
}

func (s *spiceSim) run() {
	for s.pos <= s.n {
		if s.atLineEnd() {
			// LexSpice forwards to the next line and continues classifying
			// there; in this per-line model the next line begins in a new call.
			s.forward()
			s.setState(spiceDefault)
			s.commit(s.n, s.state)
			return
		}
		ch := s.ch()
		switch {
		case (ch == '*' && s.atLineStart()) || (ch == '*' && s.chNext() == '~'):
			s.colouriseComment()
		case spiceIsSpace(ch):
			s.colouriseWhiteSpace()
		case spiceIsDelimiter(ch):
			s.colouriseDelimiter()
		case spiceIsDigit(ch) || ch == '#':
			s.colouriseNumber()
		default:
			s.colouriseWord()
		}
	}
	s.commit(s.n, s.state)
}

// spiceTokenizer is a direct port of Lexilla's LexSpice.cxx with BowPad's
// [SCLEX_SPICE]/[lang_Spice] Keywords1-3: '*' at line start or '*~' anywhere
// starts a line comment; whitespace, delimiters, numbers (including '#'
// numbers, dotted values, double-dot ranges and signed exponents) and words
// looked up lowercased in the three lists; the apostropheStartsAttribute line
// state is tracked (though unused for styling by LexSpice itself).
type spiceTokenizer struct{}

func (spiceTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	s := &spiceSim{
		line:                      line,
		n:                         n,
		styles:                    make([]int, n),
		state:                     int(state & 0x0f),
		apostropheStartsAttribute: state&0x10 != 0,
	}
	s.run()
	final := uint64(s.state&0x0f) | (uint64(boolToBit(s.apostropheStartsAttribute)) << 4)
	if n == 0 {
		return nil, final
	}
	for i := 0; i < n; i++ {
		b.add(i+1, spiceKindForStyle(s.styles[i]))
	}
	return b.finish(n, editor.TokenText), final
}

func boolToBit(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}
