package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// Scintilla/Lexilla SCE_CSOUND_* style ids used by LexCsound.cxx.
const (
	csoundDefault = iota
	csoundComment
	csoundNumber
	csoundOperator
	csoundInstr
	csoundIdentifier
	csoundOpcode
	csoundHeaderStmt
	csoundUserKeyword
	csoundCommentBlock
	csoundParam
	csoundARateVar
	csoundKRateVar
	csoundIRateVar
	csoundGlobalVar
	csoundStringEOL
)

func csoundKindForStyle(style int) editor.TokenKind {
	switch style {
	case csoundComment, csoundCommentBlock:
		return editor.TokenComment // COMMENT/COMMENT BLOCK 008000
	case csoundNumber:
		return editor.TokenNumber // NUMBER FF8000
	case csoundOperator:
		return editor.TokenOperator // OPERATOR $(OPERATOR) 000080 bold
	case csoundInstr, csoundOpcode:
		return editor.TokenKeyword // INSTR/OPCODE $(INSTRUCTION/KEYWORDS) 0000FF bold
	case csoundIdentifier:
		return editor.TokenLink // IDENTIFIER $(IDENTIFIER) 0000FF
	case csoundHeaderStmt:
		return editor.TokenMeta // HEADERSTMT CC2200
	case csoundUserKeyword:
		return editor.TokenType // USERKEYWORD $(KEYWORD3) 0000A0 bold
	case csoundParam:
		return editor.TokenEscape // PARAM $(PARAMETER) 000050
	case csoundARateVar, csoundKRateVar, csoundIRateVar:
		return editor.TokenProperty // ARATE/KRATE/IRATE VAR 660099
	case csoundGlobalVar:
		return editor.TokenStrong // GLOBAL VAR $(GLOBAL CLASS) 000000 bold
	case csoundStringEOL:
		return editor.TokenEmphasis // STRING EOL $(STRING EOL) C08080
	default:
		return editor.TokenText
	}
}

func csoundIsDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func csoundIsLower(ch byte) bool { return ch >= 'a' && ch <= 'z' }

func csoundIsUpper(ch byte) bool { return ch >= 'A' && ch <= 'Z' }

func csoundIsAlpha(ch byte) bool { return csoundIsLower(ch) || csoundIsUpper(ch) }

func csoundIsAlnum(ch byte) bool { return csoundIsAlpha(ch) || csoundIsDigit(ch) }

func csoundIsWordChar(ch byte) bool {
	return ch < 0x80 && (csoundIsAlnum(ch) || ch == '.' || ch == '_' || ch == '?')
}

func csoundIsWordStart(ch byte) bool {
	return ch < 0x80 && (csoundIsAlnum(ch) || ch == '_' || ch == '.' ||
		ch == '%' || ch == '@' || ch == '$' || ch == '?')
}

func csoundIsOperator(ch byte) bool {
	if ch < 0x80 && csoundIsAlnum(ch) {
		return false
	}
	switch ch {
	case '*', '/', '-', '+', '(', ')', '=', '^', '[', ']', '<', '&', '>', ',', '|', '~', '%', ':':
		return true
	}
	return false
}

// csoundSim simulates StyleContext for LexCsound over one line plus a
// synthetic line-ending character.
type csoundSim struct {
	line     string
	n        int
	styles   []int
	pos      int
	segStart int
	state    int
}

func (s *csoundSim) charAt(pos int) byte {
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

func (s *csoundSim) ch() byte        { return s.charAt(s.pos) }
func (s *csoundSim) chNext() byte    { return s.charAt(s.pos + 1) }
func (s *csoundSim) forward()        { s.pos++ }
func (s *csoundSim) atLineEnd() bool { return s.pos >= s.n }

func (s *csoundSim) commit(upTo, st int) {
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

func (s *csoundSim) setState(st int) {
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *csoundSim) changeState(st int) { s.state = st }

// getCurrent ports sc.GetCurrent(s, sizeof(s)): the current segment up to
// currentPos, capped at 99 bytes.
func (s *csoundSim) getCurrent() string {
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

func csoundWordIn(set map[string]struct{}, word string) bool {
	_, ok := set[word]
	return ok
}

func (s *csoundSim) run() {
	for ; s.pos <= s.n; s.forward() {
		// Handle line continuation generically.
		if s.ch() == '\\' {
			if s.chNext() == '\n' || s.chNext() == '\r' {
				s.forward()
				if s.ch() == '\r' && s.chNext() == '\n' {
					s.forward()
				}
				continue
			}
		}

		// Determine if the current state should terminate.
		if s.state == csoundOperator {
			if !csoundIsOperator(s.ch()) {
				s.setState(csoundDefault)
			}
		} else if s.state == csoundNumber {
			if !csoundIsWordChar(s.ch()) {
				s.setState(csoundDefault)
			}
		} else if s.state == csoundIdentifier {
			if !csoundIsWordChar(s.ch()) {
				word := s.getCurrent()
				if csoundWordIn(csoundWordOpcodes, word) {
					s.changeState(csoundOpcode)
				} else if csoundWordIn(csoundWordHeaderStmt, word) {
					s.changeState(csoundHeaderStmt)
				} else if csoundWordIn(csoundWordOther, word) {
					s.changeState(csoundUserKeyword)
				} else if len(word) > 0 {
					switch word[0] {
					case 'p':
						s.changeState(csoundParam)
					case 'a':
						s.changeState(csoundARateVar)
					case 'k':
						s.changeState(csoundKRateVar)
					case 'i':
						s.changeState(csoundIRateVar)
					case 'g':
						s.changeState(csoundGlobalVar)
					}
				}
				s.setState(csoundDefault)
			}
		} else if s.state == csoundComment {
			if s.atLineEnd() {
				s.setState(csoundDefault)
			}
		} else if s.state == csoundARateVar || s.state == csoundKRateVar || s.state == csoundIRateVar {
			if !csoundIsWordChar(s.ch()) {
				s.setState(csoundDefault)
			}
		}

		// Determine if a new state should be entered.
		if s.state == csoundDefault {
			ch := s.ch()
			switch {
			case ch == ';':
				s.setState(csoundComment)
			case csoundIsDigit(ch) || (ch == '.' && csoundIsDigit(s.chNext())):
				s.setState(csoundNumber)
			case csoundIsWordStart(ch):
				s.setState(csoundIdentifier)
			case csoundIsOperator(ch):
				s.setState(csoundOperator)
			case ch == 'p':
				s.setState(csoundParam)
			case ch == 'a':
				s.setState(csoundARateVar)
			case ch == 'k':
				s.setState(csoundKRateVar)
			case ch == 'i':
				s.setState(csoundIRateVar)
			case ch == 'g':
				s.setState(csoundGlobalVar)
			}
		}
	}
	s.commit(s.n, s.state)
}

// csoundTokenizer is a direct port of Lexilla's LexCsound.cxx with BowPad's
// [SCLEX_CSOUND]/[lang_CSound] Keywords1-2 (Keywords3 is undefined/empty):
// ';' line comments, word/number/operator states, exact-case identifier
// classification into opcode/header-statement/user-keyword and p/a/k/i/g
// prefix variables, generic backslash-newline continuation that carries the
// state across lines, and STRINGEOL reset to DEFAULT at line start.
type csoundTokenizer struct{}

func (csoundTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	initStyle := int(state & 0x0f)
	if initStyle == csoundStringEOL {
		initStyle = csoundDefault
	}
	s := &csoundSim{
		line:   line,
		n:      n,
		styles: make([]int, n),
		state:  initStyle,
	}
	s.run()
	final := uint64(s.state & 0x0f)
	if n == 0 {
		return nil, final
	}
	for i := 0; i < n; i++ {
		b.add(i+1, csoundKindForStyle(s.styles[i]))
	}
	return b.finish(n, editor.TokenText), final
}
