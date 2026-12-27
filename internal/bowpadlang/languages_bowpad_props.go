package bowpadlang

import (
	"github.com/egoist/mygo/ui/editor"
)

// Scintilla/Lexilla SCE_PROPS_* style ids used by LexProps.cxx.
const (
	propsDefault = iota
	propsComment
	propsSection
	propsAssignment
	propsDefVal
	propsKey
)

func propsIsAssignChar(c byte) bool { return c == '=' || c == ':' }

func propsKindForStyle(style int) editor.TokenKind {
	switch style {
	case propsComment:
		return editor.TokenComment
	case propsSection:
		return editor.TokenHeading // SECTION $(SECTION) FF8000
	case propsAssignment:
		return editor.TokenStrong // ASSIGNEMENT $(ASSIGNEMENT) 800000 bold
	case propsDefVal:
		return editor.TokenMeta // DEFVAL $(DEFVAL) 804000
	case propsKey:
		return editor.TokenProperty // KEY $(KEYWORD4) 000090 bold
	default:
		return editor.TokenText
	}
}

// colourisePropsLine ports LexProps's ColourisePropsLine with the default
// lexer.props.allow.initial.spaces=1. Leading whitespace is skipped only to
// find the line kind, but ColourTo segments start at column 0, so leading
// spaces are coloured with a section/comment/key/@ default value style.
func colourisePropsLine(line string) []int {
	n := len(line)
	styles := make([]int, n)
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
	for i < n && ahkIsSpace(line[i]) {
		i++
	}
	if i >= n {
		colourTo(n, propsDefault)
	} else {
		switch line[i] {
		case '#', '!', ';':
			colourTo(n, propsComment)
		case '[':
			colourTo(n, propsSection)
		case '@':
			colourTo(i, propsDefVal)
			i++ // C++ isAssignChar(lineBuffer[i++]) increments even for '@'
			colourTo(n, propsDefault)
		default:
			for i < n && !propsIsAssignChar(line[i]) {
				i++
			}
			if i < n && propsIsAssignChar(line[i]) {
				colourTo(i-1, propsKey)
				colourTo(i, propsAssignment)
				colourTo(n, propsDefault)
			} else {
				colourTo(n, propsDefault)
			}
		}
	}
	return styles
}

// propsTokenizer is a direct port of Lexilla's LexProps.cxx with BowPad's
// Properties.ini [SCLEX_PROPERTIES] setup: whole-line comments starting with
// #, ! or ;, [section] lines, @ default-value lines, key before the first
// '=' or ':' in KEY colour, the assign char in ASSIGNMENT, and the value in
// DEFAULT; lines with no assignment char are entirely DEFAULT.
type propsTokenizer struct{}

func (propsTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	if line == "" {
		return nil, 0
	}
	styles := colourisePropsLine(line)
	for i := 0; i < len(line); i++ {
		b.add(i+1, propsKindForStyle(styles[i]))
	}
	return b.finish(len(line), editor.TokenText), 0
}

// bowPadIniLanguage registers BowPad's Ini (SCLEX_PROPERTIES / LexProps) with
// the exact extension list from Properties.ini [language] Ini=... . It takes
// precedence over MyGo's TOML language for these extensions.
func bowPadIniLanguage() *editor.Language {
	return &editor.Language{
		Name: "Ini",
		Extensions: []string{
			".properties", ".session", ".ini", ".inf", ".url", ".cfg", ".cnf",
			".aut", ".editorconfig", ".hsd", ".hdp", ".bplex",
		},
		LineComment: ";",
		Tokenizer:   propsTokenizer{},
		TabSize:     4,
	}
}
