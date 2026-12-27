package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// Scintilla/Lexilla SCE_ASN1_* style ids used by LexAsn1.cxx.
const (
	asn1Default = iota
	asn1Comment
	asn1Identifier
	asn1String
	asn1OID
	asn1Scalar
	asn1Keyword
	asn1Attribute
	asn1Descriptor
	asn1Type
	asn1Operator
)

func asn1KindForStyle(style int) editor.TokenKind {
	switch style {
	case asn1Comment:
		return editor.TokenComment // COMMENT $(COMMENT) 008000
	case asn1Identifier:
		return editor.TokenProperty // IDENTIFIER $(IDENTIFIER) 0000FF
	case asn1String:
		return editor.TokenString // STRING $(STRING) 808080
	case asn1OID:
		return editor.TokenConstant // OID $(CONSTANT) FF0000
	case asn1Scalar:
		return editor.TokenNumber // SCALAR $(SCALAR) FF8000
	case asn1Keyword:
		return editor.TokenKeyword // KEYWORD $(KEYWORDS) 0000FF bold
	case asn1Attribute:
		return editor.TokenAttribute // ATTRIBUTE $(ATTRIBUTE) FF0000
	case asn1Descriptor, asn1Type:
		return editor.TokenType // DESCRIPTOR/TYPE $(TYPE WORD) 8000FF
	case asn1Operator:
		return editor.TokenOperator // OPERATOR $(OPERATOR) 000080 bold
	default:
		return editor.TokenText
	}
}

func asn1IsDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func asn1IsLetter(ch byte) bool {
	return (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
}

func asn1IsChar(ch byte) bool {
	return ch == '-' || asn1IsDigit(ch) || asn1IsLetter(ch)
}

// asn1Sim simulates StyleContext for LexAsn1 over one line plus a synthetic
// line-ending character.
type asn1Sim struct {
	line     string
	n        int
	styles   []int
	pos      int
	segStart int
	state    int
}

func (s *asn1Sim) charAt(pos int) byte {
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

func (s *asn1Sim) ch() byte     { return s.charAt(s.pos) }
func (s *asn1Sim) chNext() byte { return s.charAt(s.pos + 1) }
func (s *asn1Sim) chPrev() byte { return s.charAt(s.pos - 1) }
func (s *asn1Sim) forward()     { s.pos++ }

func (s *asn1Sim) commit(upTo, st int) {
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

func (s *asn1Sim) setState(st int) {
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *asn1Sim) changeState(st int) { s.state = st }

func (s *asn1Sim) forwardSetState(st int) {
	s.forward()
	s.commit(s.pos-1, s.state)
	s.state = st
}

// getCurrent ports sc.GetCurrent(s, sizeof(s)): the current segment up to
// currentPos, capped at 99 bytes.
func (s *asn1Sim) getCurrent() string {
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

func asn1WordIn(set map[string]struct{}, word string) bool {
	_, ok := set[word]
	return ok
}

// defaultEnter ports the asn1_default label of LexAsn1.cxx.
func (s *asn1Sim) defaultEnter() {
	ch := s.ch()
	switch {
	case ch == '-' && s.chNext() == '-':
		s.setState(asn1Comment)
	case ch == '"':
		s.setState(asn1String)
	case asn1IsDigit(ch):
		s.setState(asn1Scalar)
	case asn1IsChar(ch):
		s.setState(asn1Identifier)
	case ch == ':':
		s.setState(asn1Operator)
	}
}

func (s *asn1Sim) run() {
	for ; s.pos <= s.n; s.forward() {
		switch s.state {
		case asn1Default:
			s.defaultEnter()
		case asn1Comment:
			if s.ch() == '\r' || s.ch() == '\n' {
				s.setState(asn1Default)
			}
		case asn1Identifier:
			if !asn1IsChar(s.ch()) {
				cur := s.getCurrent()
				if asn1WordIn(asn1WordKeywords, cur) {
					s.changeState(asn1Keyword)
				} else if asn1WordIn(asn1WordAttributes, cur) {
					s.changeState(asn1Attribute)
				} else if asn1WordIn(asn1WordDescriptors, cur) {
					s.changeState(asn1Descriptor)
				} else if asn1WordIn(asn1WordTypes, cur) {
					s.changeState(asn1Type)
				}
				s.setState(asn1Default)
			}
		case asn1String:
			if s.ch() == '"' {
				s.forwardSetState(asn1Default)
				// goto asn1_default: handle the character after the closing quote.
				s.defaultEnter()
			}
		case asn1Scalar:
			if !asn1IsDigit(s.ch()) {
				s.setState(asn1Default)
			}
		case asn1Operator:
			if s.ch() == '{' {
				// OID definition sub-loop (includes the opening '{').
				for ; s.pos <= s.n; s.forward() {
					if asn1IsDigit(s.ch()) && (!asn1IsChar(s.chPrev()) || asn1IsDigit(s.chPrev())) {
						s.setState(asn1OID)
					} else if asn1IsChar(s.ch()) {
						s.setState(asn1Identifier)
					} else {
						s.setState(asn1Default)
					}
					if s.ch() == '}' {
						break
					}
				}
			} else if asn1IsDigit(s.ch()) {
				// Trap number sub-loop.
				for ; s.pos <= s.n; s.forward() {
					if asn1IsDigit(s.ch()) {
						s.setState(asn1OID)
					} else {
						s.setState(asn1Default)
						break
					}
				}
			} else if s.ch() != ':' && s.ch() != '=' && s.ch() != ' ' {
				// goto asn1_default: operator does not start an OID/trap.
				s.defaultEnter()
			}
		}
	}
	s.commit(s.n, s.state)
}

// asn1Tokenizer is a direct port of Lexilla's LexAsn1.cxx with BowPad's
// [SCLEX_ASN1]/[lang_ASN1] Keywords1-4 (keywords, attributes, descriptors,
// types): '--' comments, double-quoted strings across lines, digit scalars,
// identifiers matched exact-case, ':' operators (including the trailing space
// run and line carry), OID '{...}' sub-loop, and trap-number sub-loop.
type asn1Tokenizer struct{}

func (asn1Tokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	s := &asn1Sim{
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
		b.add(i+1, asn1KindForStyle(s.styles[i]))
	}
	return b.finish(n, editor.TokenText), final
}

func bowPadASN1Language() *editor.Language {
	return &editor.Language{
		Name:        "ASN.1",
		Extensions:  []string{".asn1", ".mib"},
		LineComment: "--",
		Tokenizer:   asn1Tokenizer{},
		Brackets:    bowPadBrackets,
	}
}
