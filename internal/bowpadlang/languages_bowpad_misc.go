package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// LexSnippets style ids (BowPad CustomLexers/LexSnippets.cxx).
const (
	snippetsDefault = iota
	snippetsCaretStart
	snippetsCaretEnd
	snippetsMark
	snippetsMarkNumber
	snippetsMark0
)

// snippetsKindForStyle maps LexSnippets styles to token kinds carrying
// Properties.ini [SCLEX_SNIPPETS] colors.
func snippetsKindForStyle(style int) editor.TokenKind {
	switch style {
	case snippetsCaretStart, snippetsCaretEnd:
		return editor.TokenMeta // FF8000
	case snippetsMark:
		return editor.TokenLink // 000080
	case snippetsMarkNumber:
		return editor.TokenVariable // 008000
	case snippetsMark0:
		return editor.TokenProperty // 800000
	default:
		return editor.TokenText // 000000
	}
}

// snippetsStyleAfterEOL applies the state transition LexSnippets performs when
// StyleContext processes the line-ending character: Mark0/MarkNumber fall
// through to Mark and CaretEnd returns to Default; Default and Mark persist.
func snippetsStyleAfterEOL(style int) int {
	switch style {
	case snippetsMark0, snippetsMarkNumber:
		return snippetsMark
	case snippetsCaretEnd:
		return snippetsDefault
	}
	return style
}

// snippetsTokenizer is a direct port of BowPad's custom LexSnippets
// (CustomLexers/LexSnippets.cxx): in Default, '^' not preceded by '\' and
// followed by a digit enters CaretStart; the digit enters Mark0 for '0' or
// MarkNumber otherwise; the following text is Mark until an unescaped '^'
// (CaretEnd); consecutive markers can follow directly because CaretEnd checks
// for another '^'+digit. LexSnippets runs StyleContext over the whole document,
// so the state carries across lines; the document state is the style id.
type snippetsTokenizer struct{}

func (snippetsTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	style := int(state) % 6
	if line == "" {
		return nil, uint64(snippetsStyleAfterEOL(style))
	}
	prevBackslash := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		var next byte
		if i+1 < len(line) {
			next = line[i+1]
		}
		switch style {
		case snippetsDefault:
			if ch == '^' && !prevBackslash && isDigitByte(next) {
				style = snippetsCaretStart
			}
		case snippetsCaretStart:
			if ch == '0' {
				style = snippetsMark0
			} else {
				style = snippetsMarkNumber
			}
		case snippetsMark0, snippetsMarkNumber, snippetsMark:
			if ch == '^' && !prevBackslash {
				style = snippetsCaretEnd
			} else if style == snippetsMark0 || style == snippetsMarkNumber {
				style = snippetsMark
			}
		case snippetsCaretEnd:
			if ch == '^' && !prevBackslash && isDigitByte(next) {
				style = snippetsCaretStart
			} else {
				style = snippetsDefault
			}
		}
		b.add(i+1, snippetsKindForStyle(style))
		prevBackslash = ch == '\\'
	}
	return b.finish(len(line), editor.TokenText), uint64(snippetsStyleAfterEOL(style))
}

// Scintilla/Lexilla SCE_ERR_* style ids for the Errorlist lexer.
const (
	errorlistDefault = iota
	errorlistPython
	errorlistGCC
	errorlistMS
	errorlistCMD
	errorlistBorland
	errorlistPerl
	errorlistNet
	errorlistLua
	errorlistCtag
	errorlistDiffChanged
	errorlistDiffAddition
	errorlistDiffDeletion
	errorlistDiffMessage
	errorlistPHP
	errorlistELF
	errorlistIFC
	errorlistIFort
	errorlistABSF
	errorlistTidy
	errorlistJavaStack
	errorlistValue
	errorlistGCCIncludedFrom
	errorlistEscSeq
	errorlistEscSeqUnknown
	errorlistGCCExcerpt
	errorlistBash
)

// errorlistKindFor maps SCE_ERR_* styles to the token kinds that carry BowPad's
// Properties.ini [SCLEX_ERRORLIST] colors. GCC_EXCERPT and BASH have no Style25/
// Style26 entries in BowPad's Properties.ini, so StyleClearAll leaves them at
// the default style, matching TokenText.
func errorlistKindFor(style int) editor.TokenKind {
	switch style {
	case errorlistPython, errorlistPerl, errorlistNet, errorlistLua, errorlistPHP,
		errorlistELF, errorlistIFC, errorlistIFort, errorlistABSF, errorlistTidy, errorlistJavaStack:
		return editor.TokenProperty // FF0000
	case errorlistGCC, errorlistGCCIncludedFrom:
		return editor.TokenMeta // 800080
	case errorlistMS:
		return editor.TokenStrong // 808000
	case errorlistCMD, errorlistCtag:
		return editor.TokenLink // 0000FF (CMD) / $(TAG) 0000FF (CTAG)
	case errorlistBorland:
		return editor.TokenHeading // B06000
	case errorlistDiffChanged:
		return editor.TokenVariable // 008000
	case errorlistDiffAddition:
		return editor.TokenEscape // 000080
	case errorlistDiffDeletion:
		return editor.TokenRegexp // 008080
	case errorlistDiffMessage:
		return editor.TokenEmphasis // 800000
	case errorlistValue:
		return editor.TokenCode // $(VALUE) FF8000
	case errorlistEscSeq, errorlistEscSeqUnknown:
		return editor.TokenString // $(STRING) 808080
	default:
		return editor.TokenText // DEFAULT / unconfigured GCC_EXCERPT, BASH
	}
}

func errorlistIs0To9(ch byte) bool { return ch >= '0' && ch <= '9' }
func errorlistIs1To9(ch byte) bool { return ch >= '1' && ch <= '9' }

// errorlistContainsOrdered reports whether text contains a and then b after a.
func errorlistContainsOrdered(text, a, b string) bool {
	posA := strings.Index(text, a)
	if posA < 0 {
		return false
	}
	return strings.Index(text[posA+len(a):], b) >= 0
}

// errorlistLetterPrefix returns the leading run of ASCII letters of sv.
func errorlistLetterPrefix(sv string) string {
	i := 0
	for i < len(sv) && (sv[i] >= 'a' && sv[i] <= 'z' || sv[i] >= 'A' && sv[i] <= 'Z') {
		i++
	}
	return sv[:i]
}

func errorlistInListCaseInsensitive(word string, list ...string) bool {
	for _, item := range list {
		if strings.EqualFold(word, item) {
			return true
		}
	}
	return false
}

// errorlistIsGccExcerpt ports IsGccExcerpt from Lexilla's LexErrorList.cxx:
// GCC code excerpts and caret lines such as "   73 | code" and "      | ^~~~".
func errorlistIsGccExcerpt(sv string) bool {
	for len(sv) > 0 {
		if len(sv) >= 3 && sv[0] == ' ' && sv[1] == '|' && (sv[2] == ' ' || sv[2] == '+') {
			return true
		}
		if !(sv[0] == ' ' || sv[0] == '+' || errorlistIs0To9(sv[0])) {
			return false
		}
		sv = sv[1:]
	}
	return true
}

// errorlistIsBashDiagnostic ports IsBashDiagnostic: "<file>: line <n>:<msg>".
func errorlistIsBashDiagnostic(sv string) bool {
	const mark = ": line "
	pos := strings.Index(sv, mark)
	if pos < 0 {
		return false
	}
	rest := sv[pos+len(mark):]
	if rest == "" || !errorlistIs0To9(rest[0]) {
		return false
	}
	for rest != "" && errorlistIs0To9(rest[0]) {
		rest = rest[1:]
	}
	return rest != "" && rest[0] == ':'
}

// errorlistRecogniseLine is a direct port of Lexilla's
// RecogniseErrorListLine (LexErrorList.cxx) with BowPad's defaults for the
// lexer.errorlist.* options (valueSeparate=false, escapeSequences=false):
// BowPad never sets those properties for the Errorlist lexer, so ANSI escape
// sequences are not interpreted there (the EscSeq language provides the ANSI
// color grid). It returns the SCE_ERR_* style for the whole line.
func errorlistRecogniseLine(line string) int {
	if line == "" {
		return errorlistDefault
	}
	switch line[0] {
	case '>':
		// Command or return status.
		return errorlistCMD
	case '<':
		// Diff removal.
		return errorlistDiffDeletion
	case '!':
		return errorlistDiffChanged
	case '+':
		if strings.HasPrefix(line, "+++ ") {
			return errorlistDiffMessage
		}
		return errorlistDiffAddition
	case '-':
		if strings.HasPrefix(line, "--- ") {
			return errorlistDiffMessage
		}
		return errorlistDiffDeletion
	}

	switch {
	case strings.HasPrefix(line, "cf90-"):
		// Absoft Pro Fortran 90/95 v8.2 error and/or warning message.
		return errorlistABSF
	case strings.HasPrefix(line, "fortcom:"):
		// Intel Fortran Compiler v8.0 error/warning message.
		return errorlistIFort
	case strings.Contains(line, `File "`) && strings.Contains(line, ", line "):
		return errorlistPython
	case strings.Contains(line, " in ") && strings.Contains(line, " on line "):
		return errorlistPHP
	case (strings.HasPrefix(line, "Error ") || strings.HasPrefix(line, "Warning ")) &&
		errorlistContainsOrdered(line, " at (", ") : "):
		// Intel Fortran Compiler error/warning message.
		return errorlistIFC
	case strings.HasPrefix(line, "Error ") || strings.HasPrefix(line, "Warning "):
		// Borland error/warning message.
		return errorlistBorland
	case strings.Contains(line, "at line ") && strings.Contains(line, "file "):
		// Lua 4 error message.
		return errorlistLua
	case errorlistContainsOrdered(line, " at ", " line "):
		// Perl error message: <message> at <file> line <line>.
		return errorlistPerl
	case strings.HasPrefix(line, "   at ") && strings.Contains(line, ":line "):
		// A .NET traceback.
		return errorlistNet
	case strings.HasPrefix(line, "Line ") && strings.Contains(line, ", file "):
		// Essential Lahey Fortran error message.
		return errorlistELF
	case strings.HasPrefix(line, "line ") && strings.Contains(line, " column "):
		// HTML tidy style: line 42 column 1.
		return errorlistTidy
	case strings.HasPrefix(line, "\tat ") && strings.Contains(line, "(") && strings.Contains(line, ".java:"):
		// Java stack back trace.
		return errorlistJavaStack
	case strings.HasPrefix(line, "In file included from ") || strings.HasPrefix(line, "                 from "):
		// GCC showing include path to following error.
		return errorlistGCCIncludedFrom
	case strings.HasPrefix(line, "NMAKE : fatal error"):
		return errorlistMS
	case strings.Contains(line, "warning LNK") || strings.Contains(line, "error LNK"):
		return errorlistMS
	case errorlistIsBashDiagnostic(line):
		return errorlistBash
	case errorlistIsGccExcerpt(line):
		return errorlistGCCExcerpt
	}

	// Look for one of the following formats:
	// GCC: <filename>:<line>:<message>
	// Microsoft: <filename>(<line>) :<message>
	// Common: <filename>(<line>): warning|error|note|remark|catastrophic|fatal
	// Common: <filename>(<line>) warning|error|note|remark|catastrophic|fatal
	// Microsoft: <filename>(<line>,<column>)<message>
	// CTags: <identifier>\t<filename>\t<message>
	// Lua 5 traceback: \t<filename>:<line>:<message>
	// Lua 5.1: <exe>: <filename>:<line>:<message>
	initialTab := line[0] == '\t'
	initialColonPart := false
	canBeCtags := !initialTab
	const (
		stInitial = iota
		stGccStart
		stGccDigit
		stGccColumn
		stGcc
		stMsStart
		stMsDigit
		stMsBracket
		stMsVc
		stMsDigitComma
		stMsDotNet
		stCtagsStart
		stCtagsFile
		stCtagsStartString
		stCtagsStringDollar
		stCtags
		stUnrecognized
	)
	state := stInitial
	for i := 0; i < len(line); i++ {
		ch := line[i]
		chNext := byte(' ')
		if i+1 < len(line) {
			chNext = line[i+1]
		}
		switch state {
		case stInitial:
			if ch == ':' {
				// May be GCC, or might be Lua 5 (Lua traceback same but with tab prefix).
				if chNext != '\\' && chNext != '/' && chNext != ' ' {
					// This check is not completely accurate as may be on
					// GTK+ with a file name that includes ':'.
					state = stGccStart
				} else if chNext == ' ' { // indicates a Lua 5.1 error message
					initialColonPart = true
				}
			} else if ch == '(' && errorlistIs1To9(chNext) && !initialTab {
				// May be Microsoft. Check against '0' often removes phone numbers.
				state = stMsStart
			} else if ch == '\t' && canBeCtags {
				// May be CTags.
				state = stCtagsStart
			} else if ch == ' ' {
				canBeCtags = false
			}
		case stGccStart: // <filename>:
			if ch == '-' || errorlistIs0To9(ch) {
				state = stGccDigit
			} else {
				state = stUnrecognized
			}
		case stGccDigit: // <filename>:<line>
			if ch == ':' {
				state = stGccColumn // :9.*: is GCC
			} else if !errorlistIs0To9(ch) {
				state = stUnrecognized
			}
		case stGccColumn: // <filename>:<line>:<column>
			if !errorlistIs0To9(ch) {
				state = stGcc
				i = len(line) // break out of the state machine
			}
		case stMsStart: // <filename>(
			if errorlistIs0To9(ch) {
				state = stMsDigit
			} else {
				state = stUnrecognized
			}
		case stMsDigit: // <filename>(<line>
			if ch == ',' {
				state = stMsDigitComma
			} else if ch == ')' {
				state = stMsBracket
			} else if ch != ' ' && !errorlistIs0To9(ch) {
				state = stUnrecognized
			}
		case stMsBracket: // <filename>(<line>)
			if ch == ' ' && chNext == ':' {
				state = stMsVc
			} else if (ch == ':' && chNext == ' ') || ch == ' ' {
				// Possibly Microsoft or Delphi.
				// Move past above prefix: " " -> 1, ": " -> 2
				// " " is likely a Delphi diagnostic, ": " a Microsoft diagnostic.
				numstep := 1
				if ch != ' ' {
					numstep = 2
				}
				rest := ""
				if i+numstep <= len(line) {
					rest = line[i+numstep:]
				}
				word := errorlistLetterPrefix(rest)
				if errorlistInListCaseInsensitive(word, "error", "warning", "fatal", "catastrophic", "note", "remark") {
					state = stMsVc
				} else {
					state = stUnrecognized
				}
			} else {
				state = stUnrecognized
			}
		case stMsDigitComma: // <filename>(<line>,
			if ch == ')' {
				state = stMsDotNet
				i = len(line) // break
			} else if ch != ' ' && !errorlistIs0To9(ch) {
				state = stUnrecognized
			}
		case stCtagsStart:
			if ch == '\t' {
				state = stCtagsFile
			}
		case stCtagsFile:
			if i > 0 && line[i-1] == '\t' && ((ch == '/' && chNext == '^') || errorlistIs0To9(ch)) {
				state = stCtags
				i = len(line) // break
			} else if ch == '/' && chNext == '^' {
				state = stCtagsStartString
			}
		case stCtagsStartString:
			if ch == '$' && chNext == '/' {
				state = stCtagsStringDollar
				i = len(line) // break
			}
		}
	}
	switch state {
	case stGcc:
		if initialColonPart {
			return errorlistLua
		}
		return errorlistGCC
	case stMsVc, stMsDotNet:
		return errorlistMS
	case stCtagsStringDollar, stCtags:
		return errorlistCtag
	}
	if initialColonPart && strings.Contains(line, ": warning C") {
		// Microsoft warning without line number: <filename>: warning C9999.
		return errorlistMS
	}
	return errorlistDefault
}

// errorlistTokenizer ports BowPad's SCLEX_ERRORLIST lexer: each line is
// classified as a whole by Lexilla's RecogniseErrorListLine using the default
// lexer.errorlist options BowPad uses. The resulting SCE_ERR_* style maps to
// the token kind carrying Properties.ini [SCLEX_ERRORLIST] color (diff lines,
// GCC/MS/Borland/Perl/Python/.NET/Lua/PHP/ELF/IFC/IFORT/ABSF/Tidy/Java stack/
// CTags/CMD, GCC included-from).
type errorlistTokenizer struct{}

func (errorlistTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	tokens = tokens[:0]
	if line == "" {
		return nil, 0
	}
	style := errorlistRecogniseLine(line)
	return append(tokens, editor.Token{End: len(line), Kind: errorlistKindFor(style)}), 0
}
