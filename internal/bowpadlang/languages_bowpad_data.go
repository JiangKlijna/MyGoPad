package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// csvColumnKinds assigns BowPad's ten literal CSV column colors to token kinds
// the CSV tokenizer never emits for anything else. All are non-configurable so
// the language override applies in both default and custom-style modes.
var csvColumnKinds = [10]editor.TokenKind{
	editor.TokenVariable, // Col0 800000
	editor.TokenProperty, // Col1 008000
	editor.TokenEscape,   // Col2 B04A00
	editor.TokenRegexp,   // Col3 808000
	editor.TokenMeta,     // Col4 008080
	editor.TokenHeading,  // Col5 5A00A0
	editor.TokenEmphasis, // Col6 A000A0
	editor.TokenStrong,   // Col7 0040C0
	editor.TokenLink,     // Col8 A00040
	editor.TokenCode,     // Col9 404040
}

// csvDelimiterState maps the LexCSV delimiter byte to the tokenizer's
// document state and back. 0 means no delimiter has been chosen yet; LexCSV
// re-checks every line until one has a strict majority of ';', ',' or '\t'.
func csvDelimiterFromState(state uint64) byte {
	switch state {
	case 1:
		return ';'
	case 2:
		return ','
	case 3:
		return '\t'
	}
	return 0
}

func csvDelimiterState(delim byte) uint64 {
	switch delim {
	case ';':
		return 1
	case ',':
		return 2
	case '\t':
		return 3
	}
	return 0
}

// csvDetectDelimiter ports LexCSV's first-line delimiter choice: count ';',
// ',', and '\t' in the line and pick the one that is strictly greater than both
// other counts; no strict majority leaves the choice open for later lines.
func csvDetectDelimiter(line string) byte {
	semicolon := 0
	comma := 0
	tab := 0
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case ';':
			semicolon++
		case ',':
			comma++
		case '\t':
			tab++
		}
	}
	if semicolon > comma && semicolon > tab {
		return ';'
	}
	if comma > semicolon && comma > tab {
		return ','
	}
	if tab > semicolon && tab > comma {
		return '\t'
	}
	return 0
}

// csvKindForStyle maps LexCSV's styles (Delimiter=0, Col0..Col9=1..10) to the
// token kinds carrying Properties.ini [SCLEX_CSV] colors.
func csvKindForStyle(style int) editor.TokenKind {
	if style >= 1 && style <= len(csvColumnKinds) {
		return csvColumnKinds[style-1]
	}
	return editor.TokenText // DELIMITER $(DEFAULT)
}

// csvTokenizer is a direct port of BowPad's custom LexCSV (LexCSV.cxx):
// the delimiter (';', ',' or '\t') is decided by the first line with a strict
// majority of one of them and then fixed for the document; every occurrence of
// that character is the DELIMITER style (default color) and advances the
// column style cyclically through Col0..Col9 (wrapping after Col9). LexCSV has
// no quote handling; each line restarts at Col0. The document state holds only
// the chosen delimiter byte.
type csvTokenizer struct{}

func (csvTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	delim := csvDelimiterFromState(state)
	if delim == 0 {
		delim = csvDetectDelimiter(line)
		state = csvDelimiterState(delim)
	}
	col := 0 // csvState resets to Col0 at every line start
	fieldStart := 0
	i := 0
	for i < len(line) {
		if delim != 0 && line[i] == delim {
			if i > fieldStart {
				b.add(i, csvKindForStyle(col+1))
			}
			b.add(i+1, csvKindForStyle(0)) // Delimiter
			col = (col + 1) % len(csvColumnKinds)
			i++
			fieldStart = i
			continue
		}
		i++
	}
	if fieldStart < len(line) {
		b.add(len(line), csvKindForStyle(col+1))
	}
	return b.finish(len(line), editor.TokenText), state
}

// LexLog LogStyles ids (BowPad CustomLexers/LexLog.cxx).
const (
	logStyleDefault = iota
	logStyleBlock
	logStyleString
	logStyleNumber
	logStyleDate
	logStyleInfoDefault
	logStyleInfoBlock
	logStyleInfoString
	logStyleInfoNumber
	logStyleInfoDate
	logStyleWarnDefault
	logStyleWarnBlock
	logStyleWarnString
	logStyleWarnNumber
	logStyleWarnDate
	logStyleErrorDefault
	logStyleErrorBlock
	logStyleErrorString
	logStyleErrorNumber
	logStyleErrorDate
)

// LexLog LogStates ids.
const (
	logStateNone = iota
	logStateDebug
	logStateInfo
	logStateWarn
	logStateError
)

// Log style category indices: 0 default text, 1 block, 2 string, 3 number,
// 4 date/time. Info uses the base kinds; warning and error lines use dedicated
// non-configurable kinds carrying BowPad's #FFFFC0 / #FFC0C0 backgrounds.
const (
	logCatText = iota
	logCatBlock
	logCatString
	logCatNumber
	logCatDate
)

var (
	logInfoKinds = [5]editor.TokenKind{
		editor.TokenText,
		editor.TokenComment,
		editor.TokenString,
		editor.TokenNumber,
		editor.TokenMeta,
	}
	logWarnKinds = [5]editor.TokenKind{
		editor.TokenInserted,
		editor.TokenEmphasis,
		editor.TokenStrong,
		editor.TokenLink,
		editor.TokenCode,
	}
	logErrorKinds = [5]editor.TokenKind{
		editor.TokenVariable,
		editor.TokenProperty,
		editor.TokenEscape,
		editor.TokenRegexp,
		editor.TokenHeading,
	}
)

// logLevelWords are the tokens BowPad's Properties.ini sets through
// Prop_debugstrings/Prop_infostrings/Prop_warnstrings/Prop_errorstrings for
// bp_log. LexLog lowercases both the property value and the line before
// matching each token as a word (non-letter boundaries on each side).
var logLevelWords = struct {
	debug []string
	info  []string
	warn  []string
	err   []string
}{
	debug: []string{"debug", "dbg", "{d}"},
	info:  []string{"inf", "info", "information", "{i}"},
	warn:  []string{"warn", "warning", "{w}"},
	err:   []string{"err", "error", "{e}", "crit", "critical", "{c}", "failed", "failure"},
}

// logHasTokenAsWord ports hasTokenAsWord from LexLog.cxx, including its
// first-occurrence behaviour: only the first occurrence of token is tested for
// non-letter boundaries.
func logHasTokenAsWord(token, lowerLine string) bool {
	pos := strings.Index(lowerLine, token)
	if pos < 0 {
		return false
	}
	boundaryBefore := pos == 0 || !isASCIILetter(lowerLine[pos-1])
	end := pos + len(token)
	boundaryAfter := end == len(lowerLine) || !isASCIILetter(lowerLine[end])
	return boundaryBefore && boundaryAfter
}

// logLineState evaluates the four LexLog token lists in source order (debug,
// info, warn, error), with later matches overriding earlier ones.
func logLineState(line string) int {
	lower := make([]byte, len(line))
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		lower[i] = c
	}
	s := string(lower)
	state := logStateNone
	for _, token := range logLevelWords.debug {
		if logHasTokenAsWord(token, s) {
			state = logStateDebug
		}
	}
	for _, token := range logLevelWords.info {
		if logHasTokenAsWord(token, s) {
			state = logStateInfo
		}
	}
	for _, token := range logLevelWords.warn {
		if logHasTokenAsWord(token, s) {
			state = logStateWarn
		}
	}
	for _, token := range logLevelWords.err {
		if logHasTokenAsWord(token, s) {
			state = logStateError
		}
	}
	return state
}

// logStyleFor ports GetLogStyle: base styles Default..Date (0..4) map onto the
// Info (5..9), Warn (10..14) or Error (15..19) style blocks; None and Debug keep
// the base styles.
func logStyleFor(base, state int) int {
	if base >= 5 {
		return base
	}
	switch state {
	case logStateInfo:
		return logStyleInfoDefault + base
	case logStateWarn:
		return logStyleWarnDefault + base
	case logStateError:
		return logStyleErrorDefault + base
	default:
		return base
	}
}

// logKindForStyle maps a LexLog style id to the token kind carrying the
// matching Properties.ini [SCLEX_LOG] color and background.
func logKindForStyle(style int) editor.TokenKind {
	group := style / 5
	cat := style % 5
	switch group {
	case 2:
		return logWarnKinds[cat]
	case 3:
		return logErrorKinds[cat]
	default:
		return logInfoKinds[cat]
	}
}

func logLower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func logIsAlphaNumeric(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func logIsDigit(c byte) bool { return c >= '0' && c <= '9' }

func logIsHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// logTokenizer is a direct port of BowPad's custom LexLog (LexLog.cxx).
// Each line's log level is chosen from the Properties.ini token lists; the
// first character starts as Date when it is a digit (otherwise Default), then
// the StyleContext state machine colours date prefixes, numbers (including hex
// and exponent rules with retroactive recoloring on invalid suffixes), quoted
// strings, bracketed blocks and plain text in the level's style group. A line
// ending inside a string recolors that pending string to the default style;
// a line ending inside a block keeps the block style. LexLog resets every
// state at line boundaries, so the tokenizer is stateless between lines.
type logTokenizer struct{}

func (logTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	if line == "" {
		return nil, 0
	}
	n := len(line)
	// styles records the StyleContext style finally assigned to each byte of
	// the line content (the synthetic '\n' at index n is not emitted).
	styles := make([]int, n)
	for i := range styles {
		styles[i] = logStyleDefault
	}
	charAt := func(pos int) byte {
		switch {
		case pos < 0:
			return 0
		case pos < n:
			return line[pos]
		case pos == n:
			return '\n'
		default:
			return 0
		}
	}
	segStart := 0
	commit := func(upTo, st int) {
		end := min(upTo, n-1)
		for k := segStart; k <= end && k < n; k++ {
			if k >= 0 {
				styles[k] = st
			}
		}
		if upTo+1 > segStart {
			segStart = upTo + 1
		}
	}
	logState := logStateNone
	curStyle := logStyleDefault
	numberIsHex := false
	bracketStart := byte(0)

	for pos := 0; pos <= n; pos++ {
		ch := charAt(pos)
		chNext := charAt(pos + 1)
		chPrev := charAt(pos - 1)
		atLineStart := pos == 0
		atLineEnd := pos == n

		if atLineStart {
			logState = logLineState(line)
			base := logStyleDefault
			if logIsDigit(ch) {
				base = logStyleDate
			}
			commit(pos-1, curStyle)
			curStyle = logStyleFor(base, logState)
			segStart = pos
		}

		// Determine if the current state should terminate (LexLog switch).
		switch {
		case curStyle == logStyleNumber || curStyle == logStyleInfoNumber || curStyle == logStyleWarnNumber || curStyle == logStyleErrorNumber:
			if !logIsAlphaNumeric(ch) {
				// SetState(GetLogStyle(Default, logState))
				commit(pos-1, curStyle)
				curStyle = logStyleFor(logStyleDefault, logState)
				segStart = pos
				numberIsHex = false
			} else if (numberIsHex && !(logLower(ch) == 'x' || logLower(ch) == 'e' || logIsHexDigit(ch) || ch == '.' || ch == '-' || ch == '+')) ||
				(!numberIsHex && !((logLower(ch) == 'e' && (chNext == '-' || logIsDigit(chNext))) || logIsDigit(ch) || ch == '.' || ch == '-' || ch == '+')) {
				// Invalid alphanumeric suffix: recolor the pending number as
				// the default style and make the current char default too.
				numberIsHex = false
				curStyle = logStyleFor(logStyleDefault, logState)
				commit(pos-1, curStyle)
				segStart = pos
			}
		case curStyle == logStyleString || curStyle == logStyleInfoString || curStyle == logStyleWarnString || curStyle == logStyleErrorString:
			if (ch == '\'' || ch == '"') && chPrev != '\\' {
				// ForwardSetState(Default): current quote stays String.
				commit(pos, curStyle)
				pos++
				curStyle = logStyleFor(logStyleDefault, logState)
				segStart = pos
			} else if atLineEnd {
				// ChangeState(Default); ForwardSetState(Default): an unclosed
				// string is recolored to the default style through line end.
				curStyle = logStyleFor(logStyleDefault, logState)
				commit(pos, curStyle)
				pos++
				curStyle = logStyleFor(logStyleDefault, logState)
				segStart = pos
			}
		case curStyle == logStyleBlock || curStyle == logStyleInfoBlock || curStyle == logStyleWarnBlock || curStyle == logStyleErrorBlock:
			matched := (bracketStart == '{' && ch == '}') || (bracketStart == '[' && ch == ']') || (bracketStart == '(' && ch == ')')
			if matched {
				// ForwardSetState(Default): closing bracket stays Block.
				commit(pos, curStyle)
				pos++
				curStyle = logStyleFor(logStyleDefault, logState)
				segStart = pos
			}
			if atLineEnd {
				// ChangeState(Block); ForwardSetState(Default): an unclosed
				// block keeps the block style through line end.
				curStyle = logStyleFor(logStyleBlock, logState)
				commit(pos, curStyle)
				pos++
				curStyle = logStyleFor(logStyleDefault, logState)
				segStart = pos
			}
		case curStyle == logStyleDate || curStyle == logStyleInfoDate || curStyle == logStyleWarnDate || curStyle == logStyleErrorDate:
			if !logIsDigit(chNext) && chNext != '/' && chNext != '.' && chNext != ' ' && chNext != ':' && chNext != '-' {
				// ForwardSetState(Default): current char stays Date.
				commit(pos, curStyle)
				pos++
				curStyle = logStyleFor(logStyleDefault, logState)
				segStart = pos
			}
		}

		// After any ForwardSetState above, the rest of the loop body runs on
		// the advanced position with the freshly updated characters.
		ch = charAt(pos)
		chNext = charAt(pos + 1)
		chPrev = charAt(pos - 1)
		atLineEnd = pos >= n

		// Determine if a new state should be entered (Default states only).
		if curStyle == logStyleDefault || curStyle == logStyleInfoDefault || curStyle == logStyleWarnDefault || curStyle == logStyleErrorDefault {
			if !logIsAlphaNumeric(chPrev) &&
				(logIsDigit(ch) ||
					(ch == '.' && logIsDigit(chNext)) ||
					((ch == '-' || ch == '+') && (logIsDigit(chNext) || chNext == '.')) ||
					(logLower(ch) == 'e' && (logIsDigit(chNext) || chNext == '+' || chNext == '-'))) {
				if (ch == '0' && logLower(chNext) == 'x') ||
					((ch == '-' || ch == '+') && chNext == '0' && logLower(charAt(pos+2)) == 'x') {
					numberIsHex = true
				}
				commit(pos-1, curStyle)
				curStyle = logStyleFor(logStyleNumber, logState)
				segStart = pos
			} else if ch == '\'' || ch == '"' {
				commit(pos-1, curStyle)
				curStyle = logStyleFor(logStyleString, logState)
				segStart = pos
			} else if ch == '{' || ch == '[' || ch == '(' {
				commit(pos-1, curStyle)
				curStyle = logStyleFor(logStyleBlock, logState)
				segStart = pos
				bracketStart = ch
			}
		}

		if atLineEnd {
			numberIsHex = false
		}
	}
	// StyleContext::Complete colours the remaining segment through the line.
	commit(n, curStyle)

	for i := 0; i < n; i++ {
		b.add(i+1, logKindForStyle(styles[i]))
	}
	return b.finish(len(line), editor.TokenText), 0
}

func isASCIILetter(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func isHexDigit(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F'
}

func isDigitByte(b byte) bool {
	return b >= '0' && b <= '9'
}
