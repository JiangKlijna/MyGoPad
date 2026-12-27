package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// Scintilla/Lexilla SCE_KIX_* style ids used by LexKix.cxx.
const (
	kixDefault = iota
	kixComment
	kixString1
	kixString2
	kixNumber
	kixVar
	kixMacro
	kixKeyword
	kixFunctions
	kixOperator
	kixCommentStream
	kixIdentifier = 31
)

func kixKindForStyle(style int) editor.TokenKind {
	switch style {
	case kixComment, kixCommentStream:
		return editor.TokenComment // COMMENT/COMMENT STREAM $(COMMENT) 008000
	case kixString1, kixString2:
		return editor.TokenString // STRING1/STRING2 $(STRING) 808080
	case kixNumber:
		return editor.TokenNumber // NUMBER $(NUMBER) FF8000
	case kixVar:
		return editor.TokenVariable // VAR $(VARIABLE) 000050 italic
	case kixMacro:
		return editor.TokenMeta // MACRO $(PREPROCESSOR) 804000
	case kixKeyword:
		return editor.TokenKeyword // KEYWORD $(KEYWORDS) 0000FF bold
	case kixFunctions:
		return editor.TokenFunction // FUNCTIONS $(KEYWORDS) 0000FF bold
	case kixOperator:
		return editor.TokenOperator // OPERATOR $(OPERATOR) 000080 bold
	case kixIdentifier:
		return editor.TokenType // IDENTIFIER $(KEYWORD2) 0000B0 bold
	default:
		return editor.TokenText
	}
}

func kixIsDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func kixIsLower(ch byte) bool { return ch >= 'a' && ch <= 'z' }

func kixIsUpper(ch byte) bool { return ch >= 'A' && ch <= 'Z' }

func kixIsAlpha(ch byte) bool { return kixIsLower(ch) || kixIsUpper(ch) }

func kixIsAlnum(ch byte) bool { return kixIsAlpha(ch) || kixIsDigit(ch) }

// kixIsWordChar mirrors LexKix: accented bytes >= 0x80 are word chars.
func kixIsWordChar(ch byte) bool { return ch >= 0x80 || kixIsAlnum(ch) || ch == '_' }

func kixIsOperator(ch byte) bool {
	switch ch {
	case '+', '-', '*', '/', '&', '|', '<', '>', '=':
		return true
	}
	return false
}

// kixSim simulates StyleContext for LexKix over one line plus a synthetic
// line-ending character.
type kixSim struct {
	line     string
	n        int
	styles   []int
	pos      int
	segStart int
	state    int
}

func (s *kixSim) charAt(pos int) byte {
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

func (s *kixSim) ch() byte        { return s.charAt(s.pos) }
func (s *kixSim) chNext() byte    { return s.charAt(s.pos + 1) }
func (s *kixSim) chPrev() byte    { return s.charAt(s.pos - 1) }
func (s *kixSim) forward()        { s.pos++ }
func (s *kixSim) atLineEnd() bool { return s.pos >= s.n }

func (s *kixSim) commit(upTo, st int) {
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

func (s *kixSim) setState(st int) {
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *kixSim) changeState(st int) { s.state = st }

func (s *kixSim) forwardSetState(st int) {
	s.forward()
	s.commit(s.pos-1, s.state)
	s.state = st
}

// getCurrentLowered ports sc.GetCurrentLowered(s, 100): current segment up
// to currentPos, ASCII-lowercased and capped at 99 bytes.
func (s *kixSim) getCurrentLowered() string {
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

func kixWordIn(set map[string]struct{}, word string) bool {
	_, ok := set[word]
	return ok
}

func (s *kixSim) run() {
	for ; s.pos <= s.n; s.forward() {
		// Determine if the current state should terminate.
		switch s.state {
		case kixComment:
			if s.atLineEnd() {
				s.setState(kixDefault)
			}
		case kixCommentStream:
			if s.ch() == '/' && s.chPrev() == '*' {
				s.forwardSetState(kixDefault)
			}
		case kixString1:
			if s.ch() == '"' {
				s.forwardSetState(kixDefault)
			}
		case kixString2:
			if s.ch() == '\'' {
				s.forwardSetState(kixDefault)
			}
		case kixNumber:
			if !kixIsDigit(s.ch()) {
				s.setState(kixDefault)
			}
		case kixVar:
			if !kixIsWordChar(s.ch()) {
				s.setState(kixDefault)
			}
		case kixMacro:
			if !kixIsWordChar(s.ch()) && !kixIsDigit(s.ch()) {
				cur := s.getCurrentLowered()
				if len(cur) < 2 || !kixWordIn(kixWordMacros, cur[1:]) {
					s.changeState(kixDefault)
				}
				s.setState(kixDefault)
			}
		case kixOperator:
			if !kixIsOperator(s.ch()) {
				s.setState(kixDefault)
			}
		case kixIdentifier:
			if !kixIsWordChar(s.ch()) {
				cur := s.getCurrentLowered()
				if kixWordIn(kixWordKeywords, cur) {
					s.changeState(kixKeyword)
				} else if kixWordIn(kixWordFunctions, cur) {
					s.changeState(kixFunctions)
				}
				s.setState(kixDefault)
			}
		}

		// Determine if a new state should be entered.
		if s.state == kixDefault {
			ch := s.ch()
			switch {
			case ch == ';':
				s.setState(kixComment)
			case ch == '/' && s.chNext() == '*':
				s.setState(kixCommentStream)
			case ch == '"':
				s.setState(kixString1)
			case ch == '\'':
				s.setState(kixString2)
			case ch == '$':
				s.setState(kixVar)
			case ch == '@':
				s.setState(kixMacro)
			case kixIsDigit(ch) || ((ch == '.' || ch == '&') && kixIsDigit(s.chNext())):
				s.setState(kixNumber)
			case kixIsOperator(ch):
				s.setState(kixOperator)
			case kixIsWordChar(ch):
				s.setState(kixIdentifier)
			}
		}
	}
	s.commit(s.n, s.state)
}

// kixTokenizer is a direct port of Lexilla's LexKix.cxx with BowPad's
// [SCLEX_KIX]/[lang_Kix] Keywords1-3: ';' line comments, '/*' stream comments,
// double/single quoted strings, decimal/dot/& numbers, $-variables, @macros
// looked up lowercased without '@', lowercased keyword/function identifiers,
// operators, and all 12 style ids (0-10 and 31).
type kixTokenizer struct{}

func (kixTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	s := &kixSim{
		line:   line,
		n:      n,
		styles: make([]int, n),
		state:  int(state & 31),
	}
	s.run()
	final := uint64(s.state & 31)
	if n == 0 {
		return nil, final
	}
	for i := 0; i < n; i++ {
		b.add(i+1, kixKindForStyle(s.styles[i]))
	}
	return b.finish(n, editor.TokenText), final
}

func bowPadKixLanguage() *editor.Language {
	return &editor.Language{
		Name:        "Kix",
		Extensions:  []string{".kix"},
		LineComment: ";",
		Tokenizer:   kixTokenizer{},
		Brackets:    bowPadBrackets,
	}
}
