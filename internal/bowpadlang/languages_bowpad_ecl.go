package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

var eclKeywordSet = map[string]struct{}{}
var eclWord2Set = map[string]struct{}{}
var eclWord3Set = map[string]struct{}{}
var eclWord4Set = map[string]struct{}{}

func init() {
	fill := func(dst map[string]struct{}, list string) {
		for _, w := range strings.Fields(strings.ToLower(list)) {
			dst[w] = struct{}{}
		}
	}
	fill(eclKeywordSet, "IMPORT EXPORT SHARED RECORD END DATASET TRANSFORM APPLY OUTPUT DEDUP SORT JOIN ROLLUP GROUP BY TABLE PROJECT DISTINCT SET MODULE FUNCTION MACRO IF THEN ELSE ENDIF CASE WHEN OTHERWISE FOR TO DO WHILE RETURN FAIL ASSERT SKIP LIMIT THRESHOLD BEST PRIORITY PARALLEL COFORWARD LOOKUP ENTH DEREFERENCE CHOOSE COUNTER ALL ANY EXISTS NOT AND OR IN UNORDERED ROW")
	fill(eclWord2Set, "INTEGER UNSIGNED STRING REAL DECIMAL BOOLEAN DATA VARSTRING UTF8 QSTRING UNICODE PATTERN TOKEN SET OF")
	fill(eclWord3Set, "TRUE FALSE NULL")
	fill(eclWord4Set, "ABS ACOS ASIN ATAN ATAN2 COS EXP LN LOG10 ROUND SIN SQRT TRUNC LENGTH TRIM UPPER LOWER SUBSTRING CONCAT REPLACE MATCH REGEX")
}

// eclTokenizer implements BowPad's SCLEX_ECL literal styles: comments, strings
// (including STRING EOL C08080), UUID literals (FF0000 italic), numbers,
// WORD0 keywords (0000FF bold), WORD2 (0000B0 bold), WORD3 (0000A0 bold),
// WORD4 (000090 bold), identifiers (0000FF), preprocessor lines (804000) and
// diff-style line prefixes ADDED/DELETED/CHANGED/MOVED with BowPad's
// backgrounds. State bit 0 carries an open /* ... */ comment.
type eclTokenizer struct{}

func eclUUIDEnd(line string, i int) (int, bool) {
	// 8-4-4-4-12 hex digits.
	if i > 0 && (isHexDigit(line[i-1]) || line[i-1] == '-') {
		return i, false
	}
	const groups = 5
	lens := [groups]int{8, 4, 4, 4, 12}
	pos := i
	for g := 0; g < groups; g++ {
		end := pos + lens[g]
		if end > len(line) {
			return i, false
		}
		for k := pos; k < end; k++ {
			if !isHexDigit(line[k]) {
				return i, false
			}
		}
		pos = end
		if g < groups-1 {
			if pos >= len(line) || line[pos] != '-' {
				return i, false
			}
			pos++
		}
	}
	if pos < len(line) && (isWordByte(line[pos]) || line[pos] == '-') {
		return i, false
	}
	return pos, true
}

func (eclTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	i := 0
	if state&1 != 0 {
		end := strings.Index(line, "*/")
		if end < 0 {
			b.add(len(line), editor.TokenComment)
			return b.finish(len(line), editor.TokenText), 1
		}
		b.add(end+2, editor.TokenComment)
		i = end + 2
	}
	trim := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trim)
	if i == 0 && trim != "" {
		diffKind := editor.TokenKind(0)
		switch trim[0] {
		case '+':
			diffKind = editor.TokenInserted // ADDED black on 80FF80
		case '-':
			diffKind = editor.TokenDeleted // DELETED black on FF8080
		case '~':
			diffKind = editor.TokenHeading // CHANGED black on 808080
		case '>':
			diffKind = editor.TokenProperty // MOVED black on 808080
		}
		if diffKind != 0 {
			if lead > 0 {
				b.add(lead, editor.TokenText)
			}
			b.add(len(line), diffKind)
			return b.finish(len(line), editor.TokenText), 0
		}
	}
	if i == 0 && trim != "" && trim[0] == '#' {
		if lead > 0 {
			b.add(lead, editor.TokenText)
		}
		b.add(len(line), editor.TokenMeta) // PREPROCESSOR 804000
		return b.finish(len(line), editor.TokenText), 0
	}
	for i < len(line) {
		c := line[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r':
			j := i + 1
			for j < len(line) && (line[j] == ' ' || line[j] == '\t' || line[j] == '\r') {
				j++
			}
			b.add(j, editor.TokenText)
			i = j
		case strings.HasPrefix(line[i:], "//"):
			b.add(len(line), editor.TokenComment)
			return b.finish(len(line), editor.TokenText), 0
		case strings.HasPrefix(line[i:], "/*"):
			end := strings.Index(line[i+2:], "*/")
			if end < 0 {
				b.add(len(line), editor.TokenComment)
				return b.finish(len(line), editor.TokenText), 1
			}
			j := i + 2 + end + 2
			b.add(j, editor.TokenComment)
			i = j
		case c == '\'' || c == '"':
			j := i + 1
			closed := false
			for j < len(line) {
				if line[j] == '\\' && j+1 < len(line) {
					j += 2
					continue
				}
				if line[j] == c {
					j++
					closed = true
					break
				}
				j++
			}
			if !closed {
				b.add(len(line), editor.TokenEmphasis) // STRING EOL C08080
				return b.finish(len(line), editor.TokenText), 0
			}
			b.add(j, editor.TokenString)
			i = j
		case isHexDigit(c):
			if end, ok := eclUUIDEnd(line, i); ok {
				b.add(end, editor.TokenRegexp) // UUID FF0000 italic
				i = end
				continue
			}
			if !isDigitByte(c) {
				b.add(i+1, editor.TokenLink)
				i++
				continue
			}
			j := i
			for j < len(line) && (isDigitByte(line[j]) || line[j] == '.' || line[j] == 'e' || line[j] == 'E' || line[j] == '-' || line[j] == '+') {
				if (line[j] == '-' || line[j] == '+') && j > i && line[j-1] != 'e' && line[j-1] != 'E' {
					break
				}
				j++
			}
			b.add(j, editor.TokenNumber)
			i = max(j, i+1)
		case isASCIILetter(c) || c == '_':
			j := i + 1
			for j < len(line) && (isASCIILetter(line[j]) || isDigitByte(line[j]) || line[j] == '_') {
				j++
			}
			word := line[i:j]
			lower := strings.ToLower(word)
			kind := editor.TokenLink // IDENTIFIER $(IDENTIFIER) 0000FF
			switch {
			case hasKey(eclKeywordSet, lower):
				kind = editor.TokenKeyword // WORD0 $(KEYWORDS) 0000FF bold
			case hasKey(eclWord2Set, lower):
				kind = editor.TokenFunction // WORD2 $(KEYWORD2) 0000B0 bold
			case hasKey(eclWord3Set, lower):
				kind = editor.TokenType // WORD3 $(KEYWORD3) 0000A0 bold
			case hasKey(eclWord4Set, lower):
				kind = editor.TokenConstant // WORD4 $(KEYWORD4) 000090 bold
			}
			b.add(j, kind)
			i = j
		case strings.ContainsRune("+-*/%=<>!&|^~?:", rune(c)):
			j := i + 1
			for j < len(line) && strings.ContainsRune("+-*/%=<>!&|^~?:", rune(line[j])) {
				j++
			}
			b.add(j, editor.TokenOperator)
			i = j
		case strings.ContainsRune("()[]{},;.", rune(c)):
			b.add(i+1, editor.TokenPunctuation)
			i++
		default:
			b.add(i+1, editor.TokenText)
			i++
		}
	}
	return b.finish(len(line), editor.TokenText), 0
}
