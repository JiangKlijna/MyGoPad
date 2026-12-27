package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// Scintilla/Lexilla SCE_ERLANG_* style ids used by LexErlang.cxx.
const (
	erlangDefault = iota
	erlangComment
	erlangVariable
	erlangNumber
	erlangKeyword
	erlangString
	erlangOperator
	erlangAtom
	erlangFunctionName
	erlangCharacter
	erlangMacro
	erlangRecord
	erlangPreproc
	erlangNodeName
	erlangCommentFunction
	erlangCommentModule
	erlangCommentDoc
	erlangCommentDocMacro
	erlangAtomQuoted
	erlangMacroQuoted
	erlangRecordQuoted
	erlangNodeNameQuoted
	erlangBIFs
	erlangModules
	erlangModulesAtt
	erlangUnknown = 31
)

// atom_parse_state_t values from LexErlang.cxx. These are locals in the C++
// lexer and are reset for each line invocation; only sc.state crosses lines.
const (
	erlangParseNull = iota
	erlangParseComment
	erlangParseCommentFunction
	erlangParseCommentModule
	erlangParseCommentDoc
	erlangParseCommentDocMacro
	erlangParseAtomUnquoted
	erlangParseAtomQuoted
	erlangParseNodeNameUnquoted
	erlangParseNodeNameQuoted
	erlangParseMacroStart
	erlangParseMacroUnquoted
	erlangParseMacroQuoted
	erlangParseRecordStart
	erlangParseRecordUnquoted
	erlangParseRecordQuoted
	erlangParseNumeralStart
	erlangParseNumeralBaseValue
	erlangParseNumeralFloat
	erlangParseNumeralExponent
	erlangParsePreprocessor
)

func erlangKindForStyle(style int) editor.TokenKind {
	switch style {
	case erlangComment, erlangCommentFunction, erlangCommentModule,
		erlangCommentDoc, erlangCommentDocMacro:
		return editor.TokenComment // COMMENT $(COMMENT) 008000
	case erlangVariable:
		return editor.TokenVariable // VARIABLE 000050 italic
	case erlangNumber:
		return editor.TokenNumber // NUMBER FF8000
	case erlangKeyword:
		return editor.TokenKeyword // KEYWORD $(KEYWORDS) 0000FF bold
	case erlangString, erlangCharacter:
		return editor.TokenString // STRING/CHARACTER 808080
	case erlangOperator:
		return editor.TokenOperator // OPERATOR 000080 bold
	case erlangAtom, erlangAtomQuoted:
		return editor.TokenProperty // ATOM/ATOM QUOTED $(KEYWORD2) 0000B0 bold
	case erlangFunctionName, erlangModules, erlangModulesAtt:
		return editor.TokenStrong // FUNCTION NAME/MODULES/MODULES ATT $(CLASSNAME) 000000 bold
	case erlangMacro, erlangPreproc, erlangMacroQuoted:
		return editor.TokenMeta // MACRO/PREPROC/MACRO QUOTED $(PREPROCESSOR) 804000
	case erlangRecord, erlangRecordQuoted, erlangNodeNameQuoted:
		return editor.TokenType // RECORD/RECORD QUOTED/NODE NAME QUOTED $(KEYWORD3) 0000A0 bold
	case erlangNodeName:
		return editor.TokenConstant // NODE NAME $(KEYWORD4) 000090 bold
	case erlangBIFs:
		return editor.TokenFunction // BIFS 0000FF bold
	default:
		return editor.TokenText // DEFAULT and UNKNOWN $(DEFAULT)
	}
}

func erlangIsDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func erlangIsLower(ch byte) bool { return ch >= 'a' && ch <= 'z' }

func erlangIsUpper(ch byte) bool { return ch >= 'A' && ch <= 'Z' }

func erlangIsAlpha(ch byte) bool { return erlangIsLower(ch) || erlangIsUpper(ch) }

func erlangIsAlnum(ch byte) bool { return erlangIsAlpha(ch) || erlangIsDigit(ch) }

func erlangIsWordChar(ch byte) bool {
	return ch < 0x80 && ch != ' ' && (erlangIsAlnum(ch) || ch == '_')
}

func erlangIsRadix(radix int, ch byte) bool {
	if radix > 36 || radix < 2 {
		return false
	}
	var digit int
	if erlangIsDigit(ch) {
		digit = int(ch - '0')
	} else if erlangIsAlnum(ch) {
		digit = int(ch-'A') + 10
		if ch >= 'a' && ch <= 'z' {
			digit = int(ch-'a') + 10
		}
	} else {
		return false
	}
	return digit < radix
}

// erlangIsOperator mirrors Lexilla's isoperator(CharacterSet.h): ASCII
// punctuation excluding the alphanumeric characters, quotes, '#', '$' and '@'.
func erlangIsOperator(ch byte) bool {
	if erlangIsAlnum(ch) {
		return false
	}
	switch ch {
	case '%', '^', '&', '*', '(', ')', '-', '+', '=', '|', '{', '}', '[', ']',
		':', ';', '<', '>', ',', '/', '?', '!', '.', '~':
		return true
	}
	return false
}

// erlangSim simulates StyleContext for LexErlang over one line plus a
// synthetic line-ending character.
type erlangSim struct {
	line           string
	n              int
	styles         []int
	pos            int
	segStart       int
	state          int
	parseState     int
	oldParseState  int
	toLate         bool
	oldStyle       int
	radixDigits    int
	exponentDigits int
}

func (s *erlangSim) charAt(pos int) byte {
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

func (s *erlangSim) ch() byte           { return s.charAt(s.pos) }
func (s *erlangSim) chNext() byte       { return s.charAt(s.pos + 1) }
func (s *erlangSim) chPrev() byte       { return s.charAt(s.pos - 1) }
func (s *erlangSim) forward()           { s.pos++ }
func (s *erlangSim) atLineEnd() bool    { return s.pos >= s.n }
func (s *erlangSim) matchLineEnd() bool { return s.pos == s.n }

func (s *erlangSim) commit(upTo, st int) {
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

func (s *erlangSim) setState(st int) {
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *erlangSim) changeState(st int) { s.state = st }

func (s *erlangSim) forwardSetState(st int) {
	s.forward()
	s.commit(s.pos-1, s.state)
	s.state = st
}

// getCurrent ports sc.GetCurrent(cur, sizeof(cur)): the segment from the
// current style start to the character before currentPos, capped at 99 bytes.
func (s *erlangSim) getCurrent() string {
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

func (s *erlangSim) run() {
	for s.pos <= s.n {
		if s.parseState != erlangParseNull {
			switch s.parseState {
			case erlangParseComment:
				if s.ch() != '%' {
					s.toLate = true
				} else if !s.toLate && s.ch() == '%' {
					s.changeState(erlangCommentFunction)
					s.oldStyle = erlangCommentFunction
					s.parseState = erlangParseCommentFunction
					s.forward()
				}
				fallthrough
			case erlangParseCommentFunction:
				if s.ch() != '%' {
					s.toLate = true
				} else if !s.toLate && s.ch() == '%' {
					s.changeState(erlangCommentModule)
					s.oldStyle = erlangCommentModule
					s.parseState = erlangParseCommentModule
					s.forward()
				}
				fallthrough
			case erlangParseCommentModule:
				if s.parseState != erlangParseComment {
					if s.chNext() == '@' {
						s.oldParseState = s.parseState
						if s.ch() == '{' {
							s.parseState = erlangParseCommentDocMacro
						} else {
							s.parseState = erlangParseCommentDoc
						}
						s.forwardSetState(s.state)
					}
				}
				if s.matchLineEnd() {
					s.toLate = false
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseCommentDoc, erlangParseCommentDocMacro:
				if !erlangIsAlnum(s.ch()) {
					cur := s.getCurrent()
					if s.parseState == erlangParseCommentDocMacro {
						if _, ok := erlangDocMacro[cur]; ok {
							s.changeState(erlangCommentDocMacro)
							for s.ch() != '}' && !s.atLineEnd() {
								s.forward()
							}
						} else if _, ok := erlangDoc[cur]; ok {
							s.changeState(erlangCommentDoc)
						} else {
							s.changeState(s.oldStyle)
						}
					} else if _, ok := erlangDoc[cur]; ok {
						s.changeState(erlangCommentDoc)
					} else {
						s.changeState(s.oldStyle)
					}
					s.setState(s.oldStyle)
					s.parseState = s.oldParseState
				}
				if s.matchLineEnd() {
					s.toLate = false
					s.changeState(s.oldStyle)
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseAtomUnquoted:
				if s.ch() == '@' {
					s.parseState = erlangParseNodeNameUnquoted
				} else if s.ch() == ':' {
					if s.chNext() == ' ' {
						s.changeState(erlangUnknown)
						s.parseState = erlangParseNull
					} else {
						s.forward()
						if erlangIsAlnum(s.ch()) || s.ch() == '\'' {
							_ = s.getCurrent()
							s.changeState(erlangModules)
							s.setState(erlangModules)
						}
						if s.ch() == '\'' {
							s.parseState = erlangParseAtomQuoted
						}
					}
				} else if !erlangIsWordChar(s.ch()) {
					cur := s.getCurrent()
					style := erlangDefault
					if _, ok := erlangReserved[cur]; ok {
						style = erlangKeyword
					} else if _, ok := erlangBIFWords[cur]; ok && cur != "erlang:" {
						style = erlangBIFs
					} else if s.ch() == '(' || s.ch() == '/' {
						style = erlangFunctionName
					} else {
						style = erlangAtom
					}
					s.changeState(style)
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseAtomQuoted:
				if s.ch() == '@' {
					s.parseState = erlangParseNodeNameQuoted
				} else if s.ch() == '\'' && s.chPrev() != '\\' {
					s.changeState(erlangAtomQuoted)
					s.forwardSetState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseNodeNameUnquoted:
				if s.ch() == '@' {
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				} else if !erlangIsWordChar(s.ch()) {
					s.changeState(erlangNodeName)
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseNodeNameQuoted:
				if s.ch() == '@' {
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				} else if s.ch() == '\'' && s.chPrev() != '\\' {
					s.changeState(erlangNodeNameQuoted)
					s.forwardSetState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseRecordStart:
				if s.ch() == '\'' {
					s.parseState = erlangParseRecordQuoted
				} else if erlangIsAlpha(s.ch()) && erlangIsLower(s.ch()) {
					s.parseState = erlangParseRecordUnquoted
				} else {
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseRecordUnquoted:
				if !erlangIsWordChar(s.ch()) {
					s.changeState(erlangRecord)
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseRecordQuoted:
				if s.ch() == '\'' && s.chPrev() != '\\' {
					s.changeState(erlangRecordQuoted)
					s.forwardSetState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseMacroStart:
				if s.ch() == '\'' {
					s.parseState = erlangParseMacroQuoted
				} else if erlangIsAlpha(s.ch()) {
					s.parseState = erlangParseMacroUnquoted
				} else {
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseMacroUnquoted:
				if !erlangIsWordChar(s.ch()) {
					s.changeState(erlangMacro)
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseMacroQuoted:
				if s.ch() == '\'' && s.chPrev() != '\\' {
					s.changeState(erlangMacroQuoted)
					s.forwardSetState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseNumeralStart:
				if erlangIsDigit(s.ch()) {
					s.radixDigits *= 10
					s.radixDigits += int(s.ch() - '0')
				} else if s.ch() == '#' {
					if s.radixDigits < 2 || s.radixDigits > 36 {
						s.setState(erlangDefault)
						s.parseState = erlangParseNull
					} else {
						s.parseState = erlangParseNumeralBaseValue
					}
				} else if s.ch() == '.' && erlangIsDigit(s.chNext()) {
					s.radixDigits = 0
					s.parseState = erlangParseNumeralFloat
				} else if s.ch() == 'e' || s.ch() == 'E' {
					s.exponentDigits = 0
					s.parseState = erlangParseNumeralExponent
				} else {
					s.radixDigits = 0
					s.changeState(erlangNumber)
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseNumeralBaseValue:
				if !erlangIsRadix(s.radixDigits, s.ch()) {
					s.radixDigits = 0
					if !erlangIsAlnum(s.ch()) {
						s.changeState(erlangNumber)
					}
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseNumeralFloat:
				if s.ch() == 'e' || s.ch() == 'E' {
					s.exponentDigits = 0
					s.parseState = erlangParseNumeralExponent
				} else if !erlangIsDigit(s.ch()) {
					s.changeState(erlangNumber)
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}

			case erlangParseNumeralExponent:
				if (s.ch() == '-' || s.ch() == '+') && erlangIsDigit(s.chNext()) {
					s.forward()
				} else if !erlangIsDigit(s.ch()) {
					if s.exponentDigits > 0 {
						s.changeState(erlangNumber)
					}
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				} else {
					s.exponentDigits++
				}

			case erlangParsePreprocessor:
				if !erlangIsWordChar(s.ch()) {
					cur := s.getCurrent()
					style := erlangDefault
					if _, ok := erlangPreprocWords[cur]; ok {
						style = erlangPreproc
					} else if _, ok := erlangModuleAtt[cur]; ok {
						style = erlangModulesAtt
					}
					s.changeState(style)
					s.setState(erlangDefault)
					s.parseState = erlangParseNull
				}
			}
		} else {
			switch s.state {
			case erlangVariable:
				if !erlangIsWordChar(s.ch()) {
					s.setState(erlangDefault)
				}
			case erlangString:
				if s.ch() == '"' && s.chPrev() != '\\' {
					s.forwardSetState(erlangDefault)
				}
			case erlangComment:
				if s.atLineEnd() {
					s.setState(erlangDefault)
				}
			case erlangCharacter:
				if s.chPrev() == '\\' {
					s.forwardSetState(erlangDefault)
				} else if s.ch() != '\\' {
					s.forwardSetState(erlangDefault)
				}
			case erlangOperator:
				if s.chPrev() == '.' {
					ch := s.ch()
					if ch == '*' || ch == '/' || ch == '\\' || ch == '^' || ch == '\'' {
						s.forwardSetState(erlangDefault)
					} else {
						s.setState(erlangDefault)
					}
				} else {
					s.setState(erlangDefault)
				}
			}
		}

		// Forward/ForwardSetState inside the blocks above may have moved to a
		// new character; mirror StyleContext's use of the updated sc.ch.
		if s.state == erlangDefault {
			ch := s.ch()
			noNewState := false
			switch ch {
			case '"':
				s.setState(erlangString)
			case '$':
				s.setState(erlangCharacter)
			case '%':
				s.parseState = erlangParseComment
				s.setState(erlangComment)
			case '#':
				s.parseState = erlangParseRecordStart
				s.setState(erlangUnknown)
			case '?':
				s.parseState = erlangParseMacroStart
				s.setState(erlangUnknown)
			case '\'':
				s.parseState = erlangParseAtomQuoted
				s.setState(erlangUnknown)
			case '+', '-':
				if erlangIsDigit(s.chNext()) {
					s.parseState = erlangParseNumeralStart
					s.radixDigits = 0
					s.setState(erlangUnknown)
				} else if ch != '+' {
					s.parseState = erlangParsePreprocessor
					s.setState(erlangUnknown)
				}
			default:
				noNewState = true
			}
			if noNewState {
				if erlangIsDigit(ch) {
					s.parseState = erlangParseNumeralStart
					s.radixDigits = int(ch - '0')
					s.setState(erlangUnknown)
				} else if erlangIsUpper(ch) || ch == '_' {
					s.setState(erlangVariable)
				} else if erlangIsAlpha(ch) {
					s.parseState = erlangParseAtomUnquoted
					s.setState(erlangUnknown)
				} else if erlangIsOperator(ch) || ch == '\\' {
					s.setState(erlangOperator)
				}
			}
		}
		s.forward()
	}
	s.commit(s.n, s.state)
}

// erlangTokenizer is a direct port of Lexilla's LexErlang.cxx with BowPad's
// [SCLEX_ERLANG]/[lang_Erlang] word lists (Keywords1 reserved, Keywords2 BIFs,
// Keywords3 preprocessor, Keywords4 module attributes, Keywords5 doc tags,
// Keywords6 doc macros). Every branch, including the local parse-state quirks
// (comment %/%%/%%%, doc @tag recoloring, atoms with ':'/module prefixes,
// @ node names, quoted records/macros/atoms, radix/float/exponent numerals,
// '-' preprocessor, operator handling and the single-digit signed exponent
// state) is transcribed from the C++ lexer. Only sc.state persists across
// lines; the parse_state helpers are locals in LexErlang and reset per line.
type erlangTokenizer struct{}

func (erlangTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	s := &erlangSim{
		line:     line,
		n:        n,
		styles:   make([]int, n),
		state:    int(state & 31),
		oldStyle: erlangDefault,
	}
	s.run()
	final := uint64(s.state & 31)
	if n == 0 {
		return nil, final
	}
	for i := 0; i < n; i++ {
		b.add(i+1, erlangKindForStyle(s.styles[i]))
	}
	return b.finish(n, editor.TokenText), final
}

// bowPadErlangLanguage replaces the old rule-based Erlang registration with
// the LexErlang port and BowPad's metadata.
func bowPadErlangLanguage() *editor.Language {
	return &editor.Language{
		Name:        "Erlang",
		Extensions:  []string{".erl", ".hrl"},
		LineComment: "%",
		Tokenizer:   erlangTokenizer{},
		Brackets:    bowPadBrackets,
	}
}
