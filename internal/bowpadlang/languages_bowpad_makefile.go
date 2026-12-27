package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// Scintilla/Lexilla SCE_MAKE_* style ids used by LexMake.cxx.
const (
	makeDefault = iota
	makeComment
	makePreprocessor
	makeIdentifier
	makeOperator
	makeTarget
	_
	_
	_
	makeIDEOL
)

// Properties.ini [lang_Makefile] has "# no keywords", so LexMake's directives
// word list is empty in BowPad and only '!' lines use the PREPROCESSOR style.
var makeDirectives = map[string]struct{}{}

func makeKindForStyle(style int) editor.TokenKind {
	switch style {
	case makeComment:
		return editor.TokenComment
	case makePreprocessor:
		return editor.TokenMeta // $(PREPROCESSOR) 804000
	case makeIdentifier:
		return editor.TokenKeyword // $(KEYWORDS) 0000FF bold
	case makeOperator:
		return editor.TokenOperator // $(OPERATOR) 000080 bold
	case makeTarget:
		return editor.TokenProperty // TARGET FF0000
	case makeIDEOL:
		return editor.TokenRegexp // IDEOL 000000 on FFF0F0
	default:
		return editor.TokenText // $(DEFAULT) 000000
	}
}

// colouriseMakeLine ports LexerMakeFile::ColouriseMakeLine. It builds the
// per-byte SCE_MAKE_* styles using the same ColourTo segment progression as
// LexAccessor: each call colours from the current segment start through the
// given inclusive position and moves the segment start to position+1.
func colouriseMakeLine(line string) []int {
	n := len(line)
	styles := make([]int, n)
	for i := range styles {
		styles[i] = makeDefault
	}
	segStart := 0
	colourTo := func(pos, style int) {
		end := min(pos, n-1)
		for k := segStart; k <= end && k < n; k++ {
			if k >= 0 {
				styles[k] = style
			}
		}
		if pos+1 > segStart {
			segStart = pos + 1
		}
	}

	i := 0
	lastNonSpace := -1
	state := makeDefault
	bSpecial := false
	// A tab in column 0 marks a command line.
	bCommand := strings.HasPrefix(line, "\t")

	// Skip initial spaces.
	for i < n && ahkIsSpace(line[i]) {
		i++
	}
	if i < n {
		if line[i] == '#' {
			colourTo(n, makeComment)
			return styles
		}
		if line[i] == '!' {
			colourTo(n, makePreprocessor)
			return styles
		}
		if isASCIILetter(line[i]) && !strings.ContainsAny(line, ":=") {
			endWord := i
			for endWord < n && isASCIILetter(line[endWord]) {
				endWord++
			}
			if _, ok := makeDirectives[line[i:endWord]]; ok {
				colourTo(i+endWord-1, makePreprocessor)
				i = endWord
			}
		}
	}

	varCount := 0
	var previous byte
	for i < n {
		if line[i] == '#' && !bCommand && varCount == 0 && previous != '\\' {
			colourTo(i-1, state)
			colourTo(n, makeComment)
			return styles
		} else if strings.HasPrefix(line[i:], "$(") {
			colourTo(i-1, state)
			state = makeIdentifier
			varCount++
		} else if state == makeIdentifier && line[i] == ')' {
			varCount--
			if varCount == 0 {
				colourTo(i, state)
				state = makeDefault
			}
		}

		// Skip identifier and target styling on command lines; only the first
		// ':' or '=' of a line is treated as the target/assignment operator.
		if !bSpecial && !bCommand && (line[i] == ':' || line[i] == '=') {
			colon := line[i] == ':'
			immediate := colon && i+1 < n && line[i+1] == '='
			lengthOperator := 0
			if immediate {
				lengthOperator = 1
			}
			if lastNonSpace >= 0 {
				attribute := makeIdentifier
				if colon && !immediate {
					attribute = makeTarget
				}
				colourTo(lastNonSpace, attribute)
			}
			colourTo(i-1, makeDefault)
			colourTo(i+lengthOperator, makeOperator)
			bSpecial = true
			state = makeDefault
		}
		if !ahkIsSpace(line[i]) {
			lastNonSpace = i
		}
		previous = line[i]
		i++
	}
	if state == makeIdentifier {
		colourTo(n, makeIDEOL)
	} else {
		colourTo(n, makeDefault)
	}
	return styles
}

// makefileTokenizer is a direct port of Lexilla's LexMake.cxx with BowPad's
// Properties.ini [lang_Makefile]/[SCLEX_MAKEFILE] setup: whole-line comments,
// '!' preprocessor lines, '#' inline comments (except command lines, inside
// $(...) or after a backslash), $(...) identifier references with nesting,
// targets before ':', '=' / ':=' operators, and IDEOL for an unclosed $(...
// reference at line end.
type makefileTokenizer struct{}

func (makefileTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	if line == "" {
		return nil, 0
	}
	styles := colouriseMakeLine(line)
	for i := 0; i < len(line); i++ {
		b.add(i+1, makeKindForStyle(styles[i]))
	}
	return b.finish(len(line), editor.TokenText), 0
}

// bowPadMakefileLanguage clones MyGo's built-in Makefile metadata (extensions,
// file names, interpreter) but replaces its tokenizer with the LexMake port.
func bowPadMakefileLanguage() *editor.Language {
	base := editor.LanguageNamed("Makefile")
	if base == nil {
		return nil
	}
	c := *base
	c.Extensions = append([]string(nil), base.Extensions...)
	c.Filenames = append([]string(nil), base.Filenames...)
	c.Tokenizer = makefileTokenizer{}
	return &c
}
