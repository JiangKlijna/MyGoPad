package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

var metapostKeywords = map[string]struct{}{}

func init() {
	for _, w := range strings.Fields("and beginfig endfig end enddef def vardef save numeric pair path pen color transform string boolean picture newinternal let if else elseif fi for endfor step until while exitif forever return true false nullpen nullpicture up down left right origin cycle draw fill filldraw unfill undraw pickup label dotlabel dotlabels labels withcolor withpen dashed dotted evenly scaled shifted rotated reflected xscaled yscaled slanted transformed zscaled intersectionpoint intersectiontimes length direction point subpath xpart ypart ulcorner llcorner urcorner lrcorner center of along cutbefore cutafter macro input output message show showvariable showtoken special btex etex verbatimtex") {
		metapostKeywords[strings.ToLower(w)] = struct{}{}
	}
}

// metapostTokenizer implements BowPad's SCLEX_METAPOST literal styles:
// COMMAND keywords (0000FF bold), SYMBOL math ($...$, 000080 bold), GROUP
// {...} (800000), SPECIAL backslash/special characters (008080), TEXT string
// literals (808080), EXTRA verbatimtex...etex blocks (008000 italic),
// comments, numbers and operators. State bit 0 carries an open verbatimtex
// block.
type metapostTokenizer struct{}

func (metapostTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	i := 0
	inVerbatim := state&1 != 0
	for i < len(line) || inVerbatim {
		if inVerbatim {
			j := i
			found := -1
			for j < len(line) {
				if isASCIILetter(line[j]) {
					k := j + 1
					for k < len(line) && (isASCIILetter(line[k]) || isDigitByte(line[k]) || line[k] == '_') {
						k++
					}
					if strings.EqualFold(line[j:k], "etex") {
						found = k
						break
					}
					j = k
				} else {
					j++
				}
			}
			if found < 0 {
				b.add(len(line), editor.TokenEmphasis)
				return b.finish(len(line), editor.TokenText), 1
			}
			b.add(found, editor.TokenEmphasis)
			i = found
			inVerbatim = false
			continue
		}
		if i >= len(line) {
			break
		}
		c := line[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r':
			j := i + 1
			for j < len(line) && (line[j] == ' ' || line[j] == '\t' || line[j] == '\r') {
				j++
			}
			b.add(j, editor.TokenText)
			i = j
		case c == '%':
			b.add(len(line), editor.TokenComment)
			return b.finish(len(line), editor.TokenText), 0
		case c == '"':
			j := i + 1
			for j < len(line) {
				if line[j] == '\\' && j+1 < len(line) {
					j += 2
					continue
				}
				if line[j] == '"' {
					j++
					break
				}
				j++
			}
			if j > len(line) {
				j = len(line)
			}
			b.add(j, editor.TokenString)
			i = max(j, i+1)
		case c == '$':
			j := i + 1
			for j < len(line) {
				if line[j] == '\\' && j+1 < len(line) {
					j += 2
					continue
				}
				if line[j] == '$' {
					j++
					break
				}
				j++
			}
			if j > len(line) {
				j = len(line)
			}
			b.add(j, editor.TokenVariable) // SYMBOL $(SYMBOLS) 000080 bold
			i = max(j, i+1)
		case c == '{':
			j := i + 1
			depth := 1
			for j < len(line) && depth > 0 {
				if line[j] == '{' {
					depth++
				} else if line[j] == '}' {
					depth--
				}
				j++
			}
			b.add(j, editor.TokenProperty) // GROUP 800000
			i = j
		case c == '\\':
			j := i + 1
			for j < len(line) && (isASCIILetter(line[j]) || line[j] == '_') {
				j++
			}
			b.add(j, editor.TokenMeta) // SPECIAL 008080
			i = j
		case strings.ContainsRune("#&~^_@", rune(c)):
			b.add(i+1, editor.TokenMeta) // SPECIAL 008080
			i++
		case isDigitByte(c) || c == '.' && i+1 < len(line) && isDigitByte(line[i+1]):
			j := i
			for j < len(line) && (isDigitByte(line[j]) || line[j] == '.' || line[j] == 'e' || line[j] == 'E' || line[j] == '-' || line[j] == '+') {
				if (line[j] == '-' || line[j] == '+') && j > i && line[j-1] != 'e' && line[j-1] != 'E' {
					break
				}
				j++
			}
			b.add(j, editor.TokenNumber)
			i = max(j, i+1)
		case isASCIILetter(c):
			j := i + 1
			for j < len(line) && (isASCIILetter(line[j]) || isDigitByte(line[j]) || line[j] == '_') {
				j++
			}
			word := line[i:j]
			lower := strings.ToLower(word)
			if lower == "verbatimtex" {
				b.add(len(line), editor.TokenEmphasis) // EXTRA 008000 italic
				return b.finish(len(line), editor.TokenText), 1
			}
			kind := editor.TokenText
			if hasKey(metapostKeywords, lower) {
				kind = editor.TokenKeyword // COMMAND $(KEYWORDS) 0000FF bold
			}
			b.add(j, kind)
			i = j
		case strings.ContainsRune("+-*/=<>:=()[],;", rune(c)):
			b.add(i+1, editor.TokenOperator)
			i++
		default:
			b.add(i+1, editor.TokenText)
			i++
		}
	}
	return b.finish(len(line), editor.TokenText), 0
}
