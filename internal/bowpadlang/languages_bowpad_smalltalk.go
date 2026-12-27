package bowpadlang

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
)

// Scintilla/Lexilla SCE_ST_* style ids used by LexSmalltalk.cxx.
const (
	stDefault = iota
	stString
	stNumber
	stComment
	stSymbol
	stBinary
	stBool
	stSelf
	stSuper
	stNil
	stGlobal
	stReturn
	stSpecial
	stKWSend
	stAssign
	stCharacter
	stSpecSel
	// stSymbolStringCont is the tokenizer-internal state for an unterminated
	// #'...' symbol literal whose closing quote is on a later line.
	stSymbolStringCont
)

// Properties.ini [lang_Smalltalk] Keywords1: Lexilla WordList is case-sensitive.
var stSpecialSelectors = map[string]struct{}{
	"ifTrue:": {}, "ifFalse:": {}, "whileTrue:": {}, "whileFalse:": {},
	"ifNil:": {}, "ifNotNil:": {}, "whileTrue": {}, "whileFalse": {},
	"repeat": {}, "isNil": {}, "notNil": {},
}

func isSTDigit(c byte) bool { return c >= '0' && c <= '9' }

func isSTLetter(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isSTUpper(c byte) bool { return c >= 'A' && c <= 'Z' }

func isSTAlphaNum(c byte) bool { return isSTDigit(c) || isSTLetter(c) }

// isSTSpecial is CharacterSet #Special: "()[]{};.^:".
func isSTSpecial(c byte) bool {
	switch c {
	case '(', ')', '[', ']', '{', '}', ';', '.', '^', ':':
		return true
	}
	return false
}

// isSTBinSel is CharacterSet #BinSel: "~@%&*-+=|\/,< >?!".
func isSTBinSel(c byte) bool {
	switch c {
	case '~', '@', '%', '&', '*', '-', '+', '=', '|', '\\', '/', ',', '<', '>', '?', '!':
		return true
	}
	return false
}

// isSTDigitOfRadix ports isDigitOfRadix: decimal digits below radix or
// uppercase A.. for radix > 10.
func isSTDigitOfRadix(c byte, radix int) bool {
	if isSTDigit(c) {
		return int(c-'0') < radix
	}
	if !isSTUpper(c) {
		return false
	}
	return int(c-'A')+10 < radix
}

func stAtoi(b []byte) int {
	i := 0
	for i < len(b) && (b[i] == ' ' || b[i] == '\t' || b[i] == '\n' || b[i] == '\r' || b[i] == '\v' || b[i] == '\f') {
		i++
	}
	sign := 1
	if i < len(b) && (b[i] == '+' || b[i] == '-') {
		if b[i] == '-' {
			sign = -1
		}
		i++
	}
	n := 0
	for i < len(b) && isSTDigit(b[i]) {
		n = n*10 + int(b[i]-'0')
		i++
	}
	return sign * n
}

func stKindForStyle(style int) editor.TokenKind {
	switch style {
	case stString:
		return editor.TokenString
	case stNumber:
		return editor.TokenNumber
	case stComment:
		return editor.TokenComment
	case stSymbol:
		return editor.TokenKeyword // SYMBOL $(KEYWORDS) 0000FF bold
	case stBinary:
		return editor.TokenOperator // BINARY $(OPERATOR) 000080 bold
	case stBool:
		return editor.TokenFunction // BOOL $(KEYWORD2) 0000B0 bold
	case stSelf:
		return editor.TokenType // SELF $(KEYWORD3) 0000A0 bold
	case stSuper, stNil:
		return editor.TokenConstant // SUPER/NIL $(KEYWORD4) 000090 bold
	case stGlobal:
		return editor.TokenVariable // GLOBAL $(GLOBAL CLASS) 000000 bold
	case stReturn, stAssign:
		return editor.TokenStrong // RETURN/ASSIGN 000000 bold
	case stSpecial:
		return editor.TokenCode // SPECIAL $(SPECIAL) 800000
	case stKWSend:
		return editor.TokenLink // KWSEND 008000
	case stCharacter:
		return editor.TokenEscape // CHARACTER $(CHARACTER) 808080
	case stSpecSel:
		return editor.TokenProperty // SPEC SEL $(TAG) 0000FF
	default:
		return editor.TokenText
	}
}

// stFindQuote scans for the closing single quote of a Smalltalk string
// literal, treating a doubled quote as an embedded quote. start is the first
// content byte to inspect.
func stFindQuote(line string, start int) int {
	for q := start; q < len(line); q++ {
		if line[q] != '\'' {
			continue
		}
		if q+1 < len(line) && line[q+1] == '\'' {
			q++
			continue
		}
		return q
	}
	return -1
}

// stScanNumber ports handleNumeric: integer digits, radix "16rFF" (with
// optional sign in the radix prefix and after r), fractional part only when
// followed by a valid radix digit, scaled decimal "s" digits, and e/d/q
// exponents with optional sign and radix digits. Returns the last byte index
// belonging to the number.
func stScanNumber(line string, start int) int {
	n := len(line)
	at := func(i int) byte {
		if i >= 0 && i < n {
			return line[i]
		}
		return 0
	}
	p := start
	num := []byte{line[start]}
	for isSTDigit(at(p+1)) && len(num) < 255 {
		num = append(num, at(p+1))
		p++
	}
	radix := 10
	if at(p+1) == 'r' {
		if len(num) > 0 && num[0] == '-' {
			radix = stAtoi(num[1:])
		} else {
			radix = stAtoi(num)
		}
		p++ // skip r
		if at(p+1) == '-' {
			p++
		}
		for isSTDigitOfRadix(at(p+1), radix) {
			p++
		}
	}
	if at(p+1) == '.' {
		if !isSTDigitOfRadix(at(p+2), radix) {
			return p
		}
		p++ // skip '.'
		for isSTDigitOfRadix(at(p+1), radix) {
			p++
		}
	}
	if at(p+1) == 's' {
		p++
		for isSTDigit(at(p + 1)) {
			p++
		}
		return p
	}
	exp := at(p + 1)
	if exp != 'e' && exp != 'd' && exp != 'q' {
		return p
	}
	p++
	if at(p+1) == '+' || at(p+1) == '-' {
		p++
	}
	for isSTDigitOfRadix(at(p+1), radix) {
		p++
	}
	return p
}

// stScanLetter ports handleLetter: alphanumerics, plus a single following ':'
// captured into the word. Special selectors from Keywords1 win, then any
// identifier captured with ':' is KWSEND, then uppercase initials are GLOBAL,
// then exact lowercase self/super/nil/true/false, else DEFAULT.
func stScanLetter(line string, start int) (int, int) {
	n := len(line)
	p := start
	ident := []byte{line[start]}
	for p+1 < n && isSTAlphaNum(line[p+1]) && len(ident) < 255 {
		ident = append(ident, line[p+1])
		p++
	}
	doubleColon := false
	if p+1 < n && line[p+1] == ':' && len(ident) < 255 {
		doubleColon = true
		ident = append(ident, ':')
		p++
	}
	word := string(ident)
	if _, ok := stSpecialSelectors[word]; ok {
		return p, stSpecSel
	}
	if doubleColon {
		return p, stKWSend
	}
	if isSTUpper(ident[0]) {
		return p, stGlobal
	}
	switch word {
	case "self":
		return p, stSelf
	case "super":
		return p, stSuper
	case "nil":
		return p, stNil
	case "true", "false":
		return p, stBool
	}
	return p, stDefault
}

// smalltalkTokenizer is a direct port of Lexilla's LexSmalltalk.cxx with
// BowPad's Properties.ini [SCLEX_SMALLTALK]/[lang_Smalltalk] setup:
// double-quoted comments and single-quoted strings (with ” escapes) span
// lines, characters are '$'+one rune, # handles special/symbol/word/binary
// forms (including #'...' symbol strings), ':' '=' is ASSIGN, '^' is RETURN,
// numbers support radix/fraction/scaled-decimal/exponent forms, letters are
// special selectors / keyword sends / GLOBAL / self/super/nil/true/false /
// default, and binary selector runs are BINARY.
type smalltalkTokenizer struct{}

func (smalltalkTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	if n == 0 {
		st := int(state % 18)
		if st == stComment || st == stString || st == stSymbolStringCont {
			return nil, uint64(st)
		}
		return nil, 0
	}
	styles := make([]int, n)
	fill := func(from, to, style int) {
		if from < 0 {
			from = 0
		}
		if to >= n {
			to = n - 1
		}
		for k := from; k <= to; k++ {
			styles[k] = style
		}
	}

	pos := 0
	st := int(state % 18)
	if st == stComment || st == stString || st == stSymbolStringCont {
		style := st
		if st == stSymbolStringCont {
			style = stSymbol
		}
		close := -1
		if style == stComment {
			if idx := strings.IndexByte(line, '"'); idx >= 0 {
				close = idx
			}
		} else {
			close = stFindQuote(line, 0)
		}
		if close < 0 {
			fill(0, n-1, style)
			for i := 0; i < n; i++ {
				b.add(i+1, stKindForStyle(styles[i]))
			}
			return b.finish(len(line), editor.TokenText), uint64(st)
		}
		fill(0, close, style)
		pos = close + 1
	}

	for pos < n {
		ch := line[pos]
		switch {
		case ch == '"':
			if idx := strings.IndexByte(line[pos+1:], '"'); idx >= 0 {
				close := pos + 1 + idx
				fill(pos, close, stComment)
				pos = close + 1
			} else {
				fill(pos, n-1, stComment)
				pos = n
				for i := 0; i < n; i++ {
					b.add(i+1, stKindForStyle(styles[i]))
				}
				return b.finish(len(line), editor.TokenText), uint64(stComment)
			}
		case ch == '\'':
			close := stFindQuote(line, pos+1)
			if close < 0 {
				fill(pos, n-1, stString)
				for i := 0; i < n; i++ {
					b.add(i+1, stKindForStyle(styles[i]))
				}
				return b.finish(len(line), editor.TokenText), uint64(stString)
			}
			fill(pos, close, stString)
			pos = close + 1
		case ch == '#':
			if pos+1 < n && isSTSpecial(line[pos+1]) {
				fill(pos, pos, stSpecial)
				pos++
				continue
			}
			start := pos
			p := pos + 1
			if p < n && line[p] == '\'' {
				close := stFindQuote(line, p+1)
				if close < 0 {
					fill(start, n-1, stSymbol)
					for i := 0; i < n; i++ {
						b.add(i+1, stKindForStyle(styles[i]))
					}
					return b.finish(len(line), editor.TokenText), uint64(stSymbolStringCont)
				}
				fill(start, close, stSymbol)
				pos = close + 1
			} else if p < n && isSTLetter(line[p]) {
				for p+1 < n && (isSTAlphaNum(line[p+1]) || line[p+1] == ':') {
					p++
				}
				fill(start, p, stSymbol)
				pos = p + 1
			} else if p < n && isSTBinSel(line[p]) {
				for p+1 < n && isSTBinSel(line[p+1]) {
					p++
				}
				fill(start, p, stSymbol)
				pos = p + 1
			} else {
				fill(start, start, stSymbol)
				pos = start + 1
			}
		case ch == '$':
			end := pos
			if pos+1 < n {
				_, size := utf8.DecodeRuneInString(line[pos+1:])
				if size < 1 {
					size = 1
				}
				end = min(n-1, pos+size)
			}
			fill(pos, end, stCharacter)
			pos = end + 1
		case isSTSpecial(ch):
			if ch == ':' && pos+1 < n && line[pos+1] == '=' {
				fill(pos, pos+1, stAssign)
				pos += 2
			} else if ch == '^' {
				fill(pos, pos, stReturn)
				pos++
			} else {
				fill(pos, pos, stSpecial)
				pos++
			}
		case isSTDigit(ch):
			end := stScanNumber(line, pos)
			fill(pos, end, stNumber)
			pos = end + 1
		case isSTLetter(ch):
			end, style := stScanLetter(line, pos)
			fill(pos, end, style)
			pos = end + 1
		case isSTBinSel(ch):
			if ch == '-' && pos+1 < n && isSTDigit(line[pos+1]) {
				end := stScanNumber(line, pos)
				fill(pos, end, stNumber)
				pos = end + 1
			} else {
				end := pos
				for end+1 < n && isSTBinSel(line[end+1]) {
					end++
				}
				fill(pos, end, stBinary)
				pos = end + 1
			}
		default:
			fill(pos, pos, stDefault)
			pos++
		}
	}
	for i := 0; i < n; i++ {
		b.add(i+1, stKindForStyle(styles[i]))
	}
	return b.finish(len(line), editor.TokenText), 0
}
