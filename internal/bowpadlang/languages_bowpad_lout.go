package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// Scintilla/Lexilla SCE_LOUT_* style ids used by LexLout.cxx.
const (
	loutDefault = iota
	loutComment
	loutNumber
	loutWord
	loutWord2
	loutWord3
	loutWord4
	loutString
	loutOperator
	loutIdentifier
	loutStringEOL
)

func loutKindForStyle(style int) editor.TokenKind {
	switch style {
	case loutComment:
		return editor.TokenComment // COMMENT $(COMMENT) 008000
	case loutNumber:
		return editor.TokenNumber // NUMBER $(NUMBER) FF8000
	case loutWord:
		return editor.TokenKeyword // WORD $(KEYWORDS) 0000FF bold
	case loutWord2:
		return editor.TokenFunction // WORD2 $(KEYWORD2) 0000B0 bold
	case loutWord3:
		return editor.TokenType // WORD3 $(KEYWORD3) 0000A0 bold
	case loutWord4:
		return editor.TokenConstant // WORD4 $(KEYWORD4) 000090 bold
	case loutString:
		return editor.TokenString // STRING $(STRING) 808080
	case loutOperator:
		return editor.TokenOperator // OPERATOR $(OPERATOR) 000080 bold
	case loutIdentifier:
		return editor.TokenProperty // IDENTIFIER $(IDENTIFIER) 0000FF
	case loutStringEOL:
		return editor.TokenEmphasis // STRING EOL $(STRING EOL) C08080
	default:
		return editor.TokenText
	}
}

func loutIsDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func loutIsAlpha(ch byte) bool {
	return (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
}

// loutIsWordChar mirrors LexLout IsAWordChar: letters, '@' and '_' only
// (digits are not identifier characters).
func loutIsWordChar(ch byte) bool {
	return ch < 0x80 && (loutIsAlpha(ch) || ch == '@' || ch == '_')
}

// loutIsOther mirrors LexLout IsAnOther (all listed punctuation except '#' and '"').
func loutIsOther(ch byte) bool {
	if ch >= 0x80 {
		return false
	}
	switch ch {
	case '{', '}', '!', '$', '%', '&', '\'', '(', ')', '*', '+', ',', '-', '.', '/',
		':', ';', '<', '=', '>', '?', '[', ']', '^', '`', '|', '~':
		return true
	}
	return false
}

func loutIsSpace(ch byte) bool { return ch == ' ' || (ch >= 9 && ch <= 13) }

// loutSim simulates StyleContext for LexLout over one line plus a synthetic
// line-ending character. visibleChars/firstWordInLine/leadingAtSign are locals
// in LexLout and are reset/recomputed per line.
type loutSim struct {
	line            string
	n               int
	styles          []int
	pos             int
	segStart        int
	state           int
	visibleChars    int
	firstWordInLine bool
	leadingAtSign   bool
}

func (s *loutSim) charAt(pos int) byte {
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

func (s *loutSim) ch() byte          { return s.charAt(s.pos) }
func (s *loutSim) chNext() byte      { return s.charAt(s.pos + 1) }
func (s *loutSim) forward()          { s.pos++ }
func (s *loutSim) atLineStart() bool { return s.pos == 0 }
func (s *loutSim) atLineEnd() bool   { return s.pos >= s.n }

func (s *loutSim) commit(upTo, st int) {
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

func (s *loutSim) setState(st int) {
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *loutSim) changeState(st int) { s.state = st }

func (s *loutSim) forwardSetState(st int) {
	s.forward()
	s.commit(s.pos-1, s.state)
	s.state = st
}

// getCurrent ports sc.GetCurrent(s, 100): segment up to currentPos, capped to
// 99 bytes.
func (s *loutSim) getCurrent() string {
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

func loutWordIn(set map[string]struct{}, word string) bool {
	_, ok := set[word]
	return ok
}

func (s *loutSim) run() {
	for ; s.pos <= s.n; s.forward() {
		if s.atLineStart() && s.state == loutString {
			// Prevent SCE_LOUT_STRINGEOL from leaking back to previous line.
			s.setState(loutString)
		}

		// Determine if the current state should terminate.
		if s.state == loutComment {
			if s.atLineEnd() {
				s.setState(loutDefault)
				s.visibleChars = 0
			}
		} else if s.state == loutNumber {
			if !loutIsDigit(s.ch()) && s.ch() != '.' {
				s.setState(loutDefault)
			}
		} else if s.state == loutString {
			if s.ch() == '\\' {
				if s.chNext() == '"' || s.chNext() == '\\' {
					s.forward()
				}
			} else if s.ch() == '"' {
				s.forwardSetState(loutDefault)
			} else if s.atLineEnd() {
				s.changeState(loutStringEOL)
				s.forwardSetState(loutDefault)
				s.visibleChars = 0
			}
		} else if s.state == loutIdentifier {
			if !loutIsWordChar(s.ch()) {
				word := s.getCurrent()
				if s.leadingAtSign {
					if loutWordIn(loutWordKeywords, word) {
						s.changeState(loutWord)
					} else {
						s.changeState(loutWord4)
					}
				} else if s.firstWordInLine && loutWordIn(loutWordKeywords3, word) {
					s.changeState(loutWord3)
				}
				s.setState(loutDefault)
			}
		} else if s.state == loutOperator {
			if !loutIsOther(s.ch()) {
				word := s.getCurrent()
				if loutWordIn(loutWordKeywords2, word) {
					s.changeState(loutWord2)
				}
				s.setState(loutDefault)
			}
		}

		// Determine if a new state should be entered.
		if s.state == loutDefault {
			ch := s.ch()
			switch {
			case ch == '#':
				s.setState(loutComment)
			case ch == '"':
				s.setState(loutString)
			case loutIsDigit(ch) || (ch == '.' && loutIsDigit(s.chNext())):
				s.setState(loutNumber)
			case loutIsWordChar(ch):
				s.firstWordInLine = s.visibleChars == 0
				s.leadingAtSign = ch == '@'
				s.setState(loutIdentifier)
			case loutIsOther(ch):
				s.setState(loutOperator)
			}
		}

		if s.atLineEnd() {
			s.visibleChars = 0
		}
		if !loutIsSpace(s.ch()) {
			s.visibleChars++
		}
	}
	s.commit(s.n, s.state)
}

// loutTokenizer is a direct port of Lexilla's LexLout.cxx with BowPad's
// [SCLEX_LOUT]/[lang_Lout] Keywords1-3: '#' comments, double-quoted strings
// with \" and \\ escapes and STRINGEOL at line end, decimal/dot numbers,
// @/letter/_ identifiers classified by exact Keywords1 (leading @) or
// Keywords3 (first visible word in a line), operator runs matched against
// Keywords2, and all 11 style ids.
type loutTokenizer struct{}

func (loutTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	s := &loutSim{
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
		b.add(i+1, loutKindForStyle(s.styles[i]))
	}
	return b.finish(n, editor.TokenText), final
}

func bowPadLoutLanguage() *editor.Language {
	return &editor.Language{
		Name:        "Lout",
		Extensions:  []string{".lt"},
		LineComment: "#",
		Tokenizer:   loutTokenizer{},
		Brackets:    bowPadBrackets,
	}
}
