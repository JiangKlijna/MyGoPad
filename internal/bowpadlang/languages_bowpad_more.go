package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// lotTokenizer implements BowPad's SCLEX_LOT (MPT Log) literal line styles:
// HEADER FF8000, BREAK black on FFFF00, SET white on 0000FF bold, PASS green,
// FAIL/ABORT teal italic.
type lotTokenizer struct{}

func (lotTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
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
	kind := editor.TokenText
	if trim[0] == '[' || trim[0] == '#' {
		kind = editor.TokenMeta // HEADER $(SECTION) FF8000
	} else {
		wordEnd := 0
		for wordEnd < len(trim) && (isASCIILetter(trim[wordEnd]) || isDigitByte(trim[wordEnd]) || trim[wordEnd] == '_') {
			wordEnd++
		}
		word := strings.ToUpper(trim[:wordEnd])
		if wordEnd == len(trim) || trim[wordEnd] == ' ' || trim[wordEnd] == '\t' || trim[wordEnd] == ':' {
			switch word {
			case "HEADER":
				kind = editor.TokenMeta
			case "BREAK":
				kind = editor.TokenInserted
			case "SET":
				kind = editor.TokenCode
			case "PASS":
				kind = editor.TokenLink
			case "FAIL", "ABORT":
				kind = editor.TokenInvalid
			}
		}
	}
	b.add(len(line), kind)
	return b.finish(len(line), editor.TokenText), 0
}

func hasKey(m map[string]struct{}, k string) bool {
	_, ok := m[k]
	return ok
}
