package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// Scintilla/Lexilla SCE_DIFF_* style ids.
const (
	diffDefault = iota
	diffComment
	diffCommand
	diffHeader
	diffPosition
	diffDeleted
	diffAdded
	diffChanged
	diffPatchAdd
	diffPatchDelete
	diffRemovedPatchAdd
	diffRemovedPatchDelete
)

// diffKindFor maps SCE_DIFF_* styles to token kinds carrying BowPad's
// Properties.ini [SCLEX_DIFF] colors and font attributes. Non-configurable
// token kinds are used for the patch/changed styles so custom Style
// Configurator colors for the ten general tokens do not erase them.
func diffKindFor(style int) editor.TokenKind {
	switch style {
	case diffComment:
		return editor.TokenComment
	case diffCommand:
		return editor.TokenLink
	case diffHeader:
		return editor.TokenMeta
	case diffPosition:
		return editor.TokenKeyword
	case diffDeleted:
		return editor.TokenDeleted
	case diffAdded:
		return editor.TokenInserted
	case diffChanged:
		return editor.TokenHeading
	case diffPatchAdd:
		return editor.TokenEscape
	case diffPatchDelete:
		return editor.TokenRegexp
	case diffRemovedPatchAdd:
		return editor.TokenVariable
	case diffRemovedPatchDelete:
		return editor.TokenInvalid
	default:
		return editor.TokenText
	}
}

// diffByteAt returns s[i] or 0 when i is past the end, matching the NUL
// terminator of the C string LexDiff inspects.
func diffByteAt(s string, i int) byte {
	if i < 0 || i >= len(s) {
		return 0
	}
	return s[i]
}

// diffAtoiPrefix mirrors C atoi for the prefixes LexDiff tests: leading ASCII
// whitespace, an optional sign and decimal digits; anything non-numeric yields
// zero. LexDiff only checks whether the result is non-zero.
func diffAtoiPrefix(s string) int {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\v' || s[i] == '\f' || s[i] == '\r') {
		i++
	}
	sign := 1
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		if s[i] == '-' {
			sign = -1
		}
		i++
	}
	n := 0
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		n = n*10 + int(s[i]-'0')
		i++
		digits++
	}
	if digits == 0 {
		return 0
	}
	return sign * n
}

// diffRecogniseLine is a direct port of Lexilla's ColouriseDiffLine
// (LexDiff.cxx): one whole-line SCE_DIFF_* style per line, no state. The
// order of checks matters: command/header/position prefixes first, then the
// patch markers ("++", "+-", "-+", "--"), then added/deleted/changed markers,
// then comment for any other line not starting with a space (including the
// empty line and non-diff text before the first header).
func diffRecogniseLine(line string) int {
	switch {
	case strings.HasPrefix(line, "diff "):
		return diffCommand
	case strings.HasPrefix(line, "Index: "): // Subversion diff
		return diffCommand
	case strings.HasPrefix(line, "---") && diffByteAt(line, 3) != '-':
		// In a context diff, --- appears in both the header and position markers.
		if diffByteAt(line, 3) == ' ' && diffAtoiPrefix(line[min(4, len(line)):]) != 0 && !strings.Contains(line, "/") {
			return diffPosition
		} else if diffByteAt(line, 3) == '\r' || diffByteAt(line, 3) == '\n' {
			return diffPosition
		} else if diffByteAt(line, 3) == ' ' {
			return diffHeader
		}
		return diffDeleted
	case strings.HasPrefix(line, "+++ "):
		if diffAtoiPrefix(line[4:]) != 0 && !strings.Contains(line, "/") {
			return diffPosition
		}
		return diffHeader
	case strings.HasPrefix(line, "===="): // Perforce diff
		return diffHeader
	case strings.HasPrefix(line, "***"):
		// In a context diff, *** appears in headers and position markers;
		// ******** is treated as a position marker (no separate chunk style).
		if diffByteAt(line, 3) == ' ' && diffAtoiPrefix(line[min(4, len(line)):]) != 0 && !strings.Contains(line, "/") {
			return diffPosition
		} else if diffByteAt(line, 3) == '*' {
			return diffPosition
		}
		return diffHeader
	case strings.HasPrefix(line, "? "): // Python difflib
		return diffHeader
	case len(line) > 0 && line[0] == '@':
		return diffPosition
	case len(line) > 0 && line[0] >= '0' && line[0] <= '9':
		return diffPosition
	case strings.HasPrefix(line, "++"):
		return diffPatchAdd
	case strings.HasPrefix(line, "+-"):
		return diffPatchDelete
	case strings.HasPrefix(line, "-+"):
		return diffRemovedPatchAdd
	case strings.HasPrefix(line, "--"):
		return diffRemovedPatchDelete
	case len(line) > 0 && (line[0] == '-' || line[0] == '<'):
		return diffDeleted
	case len(line) > 0 && (line[0] == '+' || line[0] == '>'):
		return diffAdded
	case len(line) > 0 && line[0] == '!':
		return diffChanged
	case len(line) == 0 || line[0] != ' ':
		return diffComment
	default:
		return diffDefault
	}
}

// diffTokenizer implements BowPad's SCLEX_DIFF lexer (Lexilla LexDiff.cxx).
// Like LexDiff it classifies every line independently; folding is not part of
// tokenization.
type diffTokenizer struct{}

func (diffTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	tokens = tokens[:0]
	if line == "" {
		return nil, 0
	}
	return append(tokens, editor.Token{End: len(line), Kind: diffKindFor(diffRecogniseLine(line))}), 0
}

// bowPadDiffLanguage overrides MyGo's built-in Diff tokenizer (which follows a
// Git-oriented subset) with the Lexilla LexDiff port so Diff/Patch files match
// BowPad's [SCLEX_DIFF] literal styles, including CHANGED, PATCHADD,
// PATCHDELETE, REMOVEDPATCHADD and REMOVEDPATCHDELETE backgrounds.
func bowPadDiffLanguage() *editor.Language {
	return &editor.Language{
		Name:       "Diff",
		Extensions: []string{".diff", ".patch", ".rej"},
		Tokenizer:  diffTokenizer{},
		TabSize:    4,
	}
}
