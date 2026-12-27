package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// troffTokenizer handles troff/groff control lines ('.' or '\” followed by a
// macro), comment lines ('.\\" / \\"), strings and inline \\" comments using
// the default BowPad palette.
type troffTokenizer struct{}

func (t troffTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	trim := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trim)
	if trim == "" {
		return b.finish(len(line), editor.TokenText), 0
	}
	if strings.HasPrefix(trim, `.\"`) || strings.HasPrefix(trim, `\"`) {
		if lead > 0 {
			b.add(lead, editor.TokenText)
		}
		b.add(len(line), editor.TokenComment)
		return b.finish(len(line), editor.TokenText), 0
	}
	if (trim[0] == '.' || trim[0] == '\'') && lead < len(line) {
		if lead > 0 {
			b.add(lead, editor.TokenText)
		}
		b.add(lead+1, editor.TokenPunctuation)
		i := lead + 1
		if i < len(line) && isASCIILetter(line[i]) {
			j := i + 1
			for j < len(line) && isASCIILetter(line[j]) {
				j++
			}
			b.add(j, editor.TokenKeyword)
			i = j
		}
		for i < len(line) {
			if strings.HasPrefix(line[i:], `\"`) {
				b.add(len(line), editor.TokenComment)
				return b.finish(len(line), editor.TokenText), 0
			}
			if line[i] == '"' {
				j := i + 1
				for j < len(line) && line[j] != '"' {
					j++
				}
				if j < len(line) {
					j++
				}
				b.add(j, editor.TokenString)
				i = j
				continue
			}
			if isDigitByte(line[i]) {
				j := i + 1
				for j < len(line) && (isDigitByte(line[j]) || line[j] == '.') {
					j++
				}
				b.add(j, editor.TokenNumber)
				i = j
				continue
			}
			b.add(i+1, editor.TokenText)
			i++
		}
		return b.finish(len(line), editor.TokenText), 0
	}
	// Text line: only split out an inline \" comment.
	if idx := strings.Index(line, `\"`); idx >= 0 {
		b.add(idx, editor.TokenText)
		b.add(len(line), editor.TokenComment)
		return b.finish(len(line), editor.TokenText), 0
	}
	return b.finish(len(line), editor.TokenText), 0
}

// nnCronTabTokenizer handles nnCron tab files: #( / )# block markers, key:
// value lines (Time:, Action:, Rule:, WatchFile:, ...), keywords, strings,
// numbers and '#' comments inside values.
type nnCronTabTokenizer struct{}

func nnCronKey(line string) int {
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == ':' {
			if i > 0 {
				return i
			}
			return -1
		}
		if !(isASCIILetter(c) || isDigitByte(c) || c == '-' || c == '_' || c == ' ') {
			return -1
		}
	}
	return -1
}

func (nnCronTabTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	trim := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trim)
	if trim == "" {
		return b.finish(len(line), editor.TokenText), 0
	}
	if lead > 0 {
		b.add(lead, editor.TokenText)
	}
	if strings.HasPrefix(trim, "#(") || strings.HasPrefix(trim, ")#") {
		b.add(len(line), editor.TokenMeta)
		return b.finish(len(line), editor.TokenText), 0
	}
	if trim[0] == '#' {
		b.add(len(line), editor.TokenComment)
		return b.finish(len(line), editor.TokenText), 0
	}
	colon := nnCronKey(trim)
	if colon > 0 {
		key := strings.TrimSpace(trim[:colon])
		if key != "" {
			b.add(lead+len(trim[:colon]), editor.TokenKeyword)
		}
	}
	start := lead
	if colon > 0 {
		start = lead + colon
	}
	for i := start; i < len(line); {
		c := line[i]
		switch {
		case c == ' ' || c == '\t' || c == ':' || c == '\r':
			b.add(i+1, editor.TokenPunctuation)
			i++
		case c == '"':
			j := i + 1
			for j < len(line) && line[j] != '"' {
				j++
			}
			if j < len(line) {
				j++
			}
			b.add(j, editor.TokenString)
			i = j
		case c == '#':
			b.add(len(line), editor.TokenComment)
			return b.finish(len(line), editor.TokenText), 0
		case isDigitByte(c):
			j := i + 1
			for j < len(line) && isDigitByte(line[j]) {
				j++
			}
			b.add(j, editor.TokenNumber)
			i = j
		case isASCIILetter(c) || c == '_' || c == '-' || c == '%' || c == '$':
			j := i + 1
			for j < len(line) && (isASCIILetter(line[j]) || isDigitByte(line[j]) || line[j] == '-' || line[j] == '_' || line[j] == '%' || line[j] == '$' || line[j] == '*') {
				j++
			}
			b.add(j, editor.TokenKeyword)
			i = j
		default:
			b.add(i+1, editor.TokenText)
			i++
		}
	}
	return b.finish(len(line), editor.TokenText), 0
}

// sinexTokenizer handles SINEX files: '*' comment lines, %=SNX header lines
// (TokenMeta), and +SECTION/-SECTION header lines (TokenKeyword).
type sinexTokenizer struct{}

func (sinexTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	trim := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trim)
	if lead > 0 {
		b.add(lead, editor.TokenText)
	}
	if trim == "" {
		return b.finish(len(line), editor.TokenText), 0
	}
	if trim[0] == '*' {
		b.add(len(line), editor.TokenComment)
		return b.finish(len(line), editor.TokenText), 0
	}
	if strings.HasPrefix(trim, "%=") {
		b.add(len(line), editor.TokenMeta)
		return b.finish(len(line), editor.TokenText), 0
	}
	if trim[0] == '+' || trim[0] == '-' {
		start := lead
		j := start + 1
		for j < len(line) && (isASCIILetter(line[j]) || isDigitByte(line[j]) || line[j] == '/' || line[j] == '_' || line[j] == '-') {
			j++
		}
		b.add(j, editor.TokenKeyword)
		if j < len(line) {
			b.add(len(line), editor.TokenText)
		}
		return b.finish(len(line), editor.TokenText), 0
	}
	b.add(len(line), editor.TokenText)
	return b.finish(len(line), editor.TokenText), 0
}
