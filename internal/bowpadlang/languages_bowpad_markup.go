package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// bowPadHeadingKind maps a heading level 1..6 to the three literal heading
// styles shared by BowPad's AsciiDoc and Txt2Tags lexers: HEADER1/2 E20700
// bold, HEADER3 A81D05 bold, HEADER4-6 871704 bold.
func bowPadHeadingKind(level int) editor.TokenKind {
	switch {
	case level <= 2:
		return editor.TokenHeading
	case level == 3:
		return editor.TokenInserted
	default:
		return editor.TokenDeleted
	}
}

// emitMarkupStart fills any plain text before start, then adds a token ending
// at end with kind.
func emitMarkupStart(b *tokenRunBuilder, start, end int, kind editor.TokenKind) {
	if b.end < start {
		b.add(start, editor.TokenText)
	}
	b.add(end, kind)
}

func allChars(s string, ch byte) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != ch {
			return false
		}
	}
	return true
}

// asciiDocTokenizer implements BowPad's literal AsciiDoc styles: headings,
// strong/emphasis spans, lists, blockquotes, listing/literal blocks, inline
// code, passthrough, links, attribute entries/references and macros. State
// bits 0-1 hold the block mode (0 none, 1 listing ----, 2 literal ....).
type asciiDocTokenizer struct{}

func (asciiDocTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	trim := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trim)
	if lead > 0 {
		b.add(lead, editor.TokenText)
	}
	blockMode := int(state & 3)
	if blockMode != 0 {
		delim := byte('-')
		bodyKind := editor.TokenCode
		if blockMode == 2 {
			delim = '.'
			bodyKind = editor.TokenString
		}
		if len(trim) >= 4 && allChars(trim, delim) {
			b.add(len(line), editor.TokenMeta)
			return b.finish(len(line), editor.TokenText), 0
		}
		if trim != "" {
			b.add(len(line), bodyKind)
		}
		return b.finish(len(line), bodyKind), uint64(blockMode)
	}
	if trim == "" {
		return b.finish(len(line), editor.TokenText), 0
	}
	if strings.HasPrefix(trim, "//") {
		b.add(len(line), editor.TokenComment)
		return b.finish(len(line), editor.TokenText), 0
	}
	// Listing (----) and literal (....) block delimiters.
	if len(trim) >= 4 && allChars(trim, '-') {
		b.add(len(line), editor.TokenMeta)
		return b.finish(len(line), editor.TokenText), 1
	}
	if len(trim) >= 4 && allChars(trim, '.') {
		b.add(len(line), editor.TokenMeta)
		return b.finish(len(line), editor.TokenText), 2
	}
	// Heading: 1..6 '=' followed by a space or end of line.
	if trim[0] == '=' {
		level := 0
		for level < len(trim) && level < 6 && trim[level] == '=' {
			level++
		}
		if level > 0 && (level == len(trim) || trim[level] == ' ') {
			b.add(len(line), bowPadHeadingKind(level))
			return b.finish(len(line), editor.TokenText), 0
		}
	}
	// Blockquote line.
	if trim[0] == '>' {
		b.add(len(line), editor.TokenProperty)
		return b.finish(len(line), editor.TokenText), 0
	}
	// Attribute entry: ":name: value".
	if trim[0] == ':' {
		if end := strings.IndexByte(trim[1:], ':'); end > 0 {
			b.add(len(line), editor.TokenAttribute)
			return b.finish(len(line), editor.TokenText), 0
		}
	}
	// Block macro, e.g. include::file[] or image::x[].
	if col := strings.Index(trim, "::"); col > 0 && !strings.HasPrefix(trim, "http://") && !strings.HasPrefix(trim, "https://") {
		b.add(len(line), editor.TokenMeta)
		return b.finish(len(line), editor.TokenText), 0
	}
	// List item markers: *, **, -, ., .., or "1." / "1)" followed by space.
	markerEnd := asciiDocListMarker(trim)
	if markerEnd > 0 {
		abs := lead + markerEnd
		b.add(abs, editor.TokenPunctuation)
		tokenizeAsciiDocInline(&b, line, abs)
		return b.finish(len(line), editor.TokenText), 0
	}
	tokenizeAsciiDocInline(&b, line, lead)
	return b.finish(len(line), editor.TokenText), 0
}

// asciiDocListMarker returns the length of a list marker including trailing
// spaces in trim, or 0 when trim does not start a list item.
func asciiDocListMarker(trim string) int {
	if trim == "" {
		return 0
	}
	n := 0
	switch trim[0] {
	case '*', '-', '.':
		for n < len(trim) && trim[n] == trim[0] {
			n++
		}
		if n > 3 {
			return 0
		}
	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		for n < len(trim) && trim[n] >= '0' && trim[n] <= '9' {
			n++
		}
		if n == 0 || n >= len(trim) || (trim[n] != '.' && trim[n] != ')') {
			return 0
		}
		n++
	default:
		return 0
	}
	if n >= len(trim) || trim[n] != ' ' {
		return 0
	}
	for n < len(trim) && trim[n] == ' ' {
		n++
	}
	return n
}

func tokenizeAsciiDocInline(b *tokenRunBuilder, line string, start int) {
	i := start
	for i < len(line) {
		// Strong: **text** then *text*.
		if strings.HasPrefix(line[i:], "**") {
			if end := strings.Index(line[i+2:], "**"); end > 0 {
				emitMarkupStart(b, i, i+2+end+2, editor.TokenStrong)
				i += 2 + end + 2
				continue
			}
		}
		if line[i] == '*' && i+1 < len(line) && line[i+1] != ' ' && line[i+1] != '*' {
			if end := strings.IndexByte(line[i+1:], '*'); end > 0 {
				emitMarkupStart(b, i, i+1+end+1, editor.TokenStrong)
				i += 1 + end + 1
				continue
			}
		}
		// Emphasis: __text__ (EM2) and _text_ (EM1).
		if strings.HasPrefix(line[i:], "__") {
			if end := strings.Index(line[i+2:], "__"); end > 0 {
				emitMarkupStart(b, i, i+2+end+2, editor.TokenVariable)
				i += 2 + end + 2
				continue
			}
		}
		if line[i] == '_' && i+1 < len(line) && line[i+1] != ' ' && line[i+1] != '_' {
			if end := strings.IndexByte(line[i+1:], '_'); end > 0 {
				emitMarkupStart(b, i, i+1+end+1, editor.TokenEmphasis)
				i += 1 + end + 1
				continue
			}
		}
		// Passthrough +++...+++ or $$$...$$$ (PASSBK).
		if strings.HasPrefix(line[i:], "+++") {
			if end := strings.Index(line[i+3:], "+++"); end >= 0 {
				emitMarkupStart(b, i, i+3+end+3, editor.TokenEscape)
				i += 3 + end + 3
				continue
			}
		}
		// Inline code `...` (CODEBK).
		if line[i] == '`' {
			if end := strings.IndexByte(line[i+1:], '`'); end > 0 {
				emitMarkupStart(b, i, i+1+end+1, editor.TokenCode)
				i += 1 + end + 1
				continue
			}
		}
		// Attribute reference {name}.
		if line[i] == '{' {
			if end := strings.IndexByte(line[i+1:], '}'); end > 0 {
				emitMarkupStart(b, i, i+1+end+1, editor.TokenAttribute)
				i += 1 + end + 1
				continue
			}
		}
		// Link macros link:url[label] and bare http(s) URLs.
		if strings.HasPrefix(line[i:], "link:") {
			j := i + 5
			for j < len(line) && line[j] != '[' && line[j] != ' ' {
				j++
			}
			if j < len(line) && line[j] == '[' {
				if closeIdx := strings.IndexByte(line[j:], ']'); closeIdx >= 0 {
					j += closeIdx + 1
				}
			}
			emitMarkupStart(b, i, j, editor.TokenLink)
			i = j
			continue
		}
		if strings.HasPrefix(line[i:], "http://") || strings.HasPrefix(line[i:], "https://") {
			j := i
			for j < len(line) && line[j] != ' ' && line[j] != '\t' && line[j] != '[' && line[j] != '>' {
				j++
			}
			emitMarkupStart(b, i, j, editor.TokenLink)
			i = j
			continue
		}
		i++
	}
}

// txt2TagsTokenizer implements BowPad's Txt2Tags literal styles: headings,
// strong/emphasis/strikeout, lists, horizontal rules, links, inline and block
// code, pre/post-processing lines and comments. State bit 0 means inside a
// ``` block-code section.
type txt2TagsTokenizer struct{}

func (txt2TagsTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	trim := strings.TrimLeft(line, " \t")
	lead := len(line) - len(trim)
	if lead > 0 {
		b.add(lead, editor.TokenText)
	}
	if state&1 != 0 {
		if strings.HasPrefix(trim, "```") {
			b.add(len(line), editor.TokenMeta)
			return b.finish(len(line), editor.TokenText), 0
		}
		if trim != "" {
			b.add(len(line), editor.TokenRegexp) // CODEBK 005f00
		}
		return b.finish(len(line), editor.TokenRegexp), state
	}
	if trim == "" {
		return b.finish(len(line), editor.TokenText), 0
	}
	if trim[0] == '%' {
		if strings.HasPrefix(trim, "%!") {
			kind := editor.TokenMeta // PREPROC 804000
			if strings.Contains(strings.ToLower(trim), "postproc") {
				kind = editor.TokenEscape // POSTPROC C05600
			}
			b.add(len(line), kind)
			return b.finish(len(line), editor.TokenText), 0
		}
		b.add(len(line), editor.TokenComment)
		return b.finish(len(line), editor.TokenText), 0
	}
	if strings.HasPrefix(trim, "```") {
		// A single-line ```code``` span, otherwise open a block until the next
		// line starting with ```.
		if end := strings.Index(trim[3:], "```"); end > 0 {
			b.add(lead+3+end+3, editor.TokenRegexp)
			return b.finish(len(line), editor.TokenText), 0
		}
		b.add(len(line), editor.TokenMeta)
		return b.finish(len(line), editor.TokenText), 1
	}
	// Horizontal rule: 20+ dashes.
	if len(trim) >= 20 && allChars(trim, '-') {
		b.add(len(line), editor.TokenProperty) // HRULE ff901e
		return b.finish(len(line), editor.TokenText), 0
	}
	// Heading: 1..5 '=' at line start followed by space or text.
	if trim[0] == '=' {
		level := 0
		for level < len(trim) && level < 5 && trim[level] == '=' {
			level++
		}
		if level > 0 && (level == len(trim) || trim[level] == ' ' || trim[level] == '=') {
			b.add(len(line), bowPadHeadingKind(level))
			return b.finish(len(line), editor.TokenText), 0
		}
	}
	// List items: "- item" (ULIST) and "+ item" (QLIST).
	if (trim[0] == '-' || trim[0] == '+') && len(trim) > 1 && trim[1] == ' ' {
		end := lead + 2
		for end < len(line) && line[end] == ' ' {
			end++
		}
		b.add(end, editor.TokenPunctuation)
		tokenizeTxt2TagsInline(&b, line, end)
		return b.finish(len(line), editor.TokenText), 0
	}
	tokenizeTxt2TagsInline(&b, line, lead)
	return b.finish(len(line), editor.TokenText), 0
}

func tokenizeTxt2TagsInline(b *tokenRunBuilder, line string, start int) {
	i := start
	for i < len(line) {
		// Strong **...**.
		if strings.HasPrefix(line[i:], "**") {
			if end := strings.Index(line[i+2:], "**"); end > 0 {
				emitMarkupStart(b, i, i+2+end+2, editor.TokenStrong)
				i += 2 + end + 2
				continue
			}
		}
		// Emphasis //...//.
		if strings.HasPrefix(line[i:], "//") {
			if end := strings.Index(line[i+2:], "//"); end > 0 {
				emitMarkupStart(b, i, i+2+end+2, editor.TokenEmphasis)
				i += 2 + end + 2
				continue
			}
		}
		// Strikeout --...--.
		if strings.HasPrefix(line[i:], "--") {
			if end := strings.Index(line[i+2:], "--"); end > 0 {
				emitMarkupStart(b, i, i+2+end+2, editor.TokenVariable)
				i += 2 + end + 2
				continue
			}
		}
		// Inline code ``...``.
		if strings.HasPrefix(line[i:], "``") {
			if end := strings.Index(line[i+2:], "``"); end > 0 {
				emitMarkupStart(b, i, i+2+end+2, editor.TokenCode)
				i += 2 + end + 2
				continue
			}
		}
		// Link [label url].
		if line[i] == '[' {
			if end := strings.IndexByte(line[i+1:], ']'); end > 0 && strings.ContainsAny(line[i+1:i+1+end], " \t") {
				emitMarkupStart(b, i, i+1+end+1, editor.TokenLink)
				i += 1 + end + 1
				continue
			}
		}
		i++
	}
}
