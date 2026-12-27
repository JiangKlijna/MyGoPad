package bowpadlang

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
	"github.com/jiangklijna/MyGoPad/internal/printstyle"
)

// EscSeq models BowPad's SCLEX_ESCSEQ 9 foreground categories (DEFAULT plus
// BLACK..WHITE) x 2 bold states through token kinds; backgrounds (DEFAULT plus
// BLACK..WHITE) are carried per segment as editor.TextBackground ranges and
// per-span print backgrounds, so all 9x9x2 cells are representable.
const escSeqDefault = 8

var escSeqBgRGB = [9]uint32{
	0x000000, // BLACK
	0xff0000, // RED
	0x00ff00, // GREEN
	0xffff00, // YELLOW
	0x0000ff, // BLUE
	0xff00ff, // MAGENTA
	0x00ffff, // CYAN
	0xffffff, // WHITE
	0xffffff, // DEFAULT (white paper)
}

// Foreground token kinds indexed by colour 0..7 (BLACK..WHITE), then DEFAULT
// at index 8. Normal and bold sets are disjoint (18 kinds total).
var escSeqNormalKinds = [9]editor.TokenKind{
	editor.TokenVariable,    // BLACK
	editor.TokenProperty,    // RED
	editor.TokenEscape,      // GREEN
	editor.TokenRegexp,      // YELLOW
	editor.TokenMeta,        // BLUE
	editor.TokenPunctuation, // MAGENTA
	editor.TokenCode,        // CYAN
	editor.TokenHeading,     // WHITE
	editor.TokenText,        // DEFAULT
}

var escSeqBoldKinds = [9]editor.TokenKind{
	editor.TokenFunction,  // BLACK
	editor.TokenType,      // RED
	editor.TokenConstant,  // GREEN
	editor.TokenOperator,  // YELLOW
	editor.TokenTag,       // BLUE
	editor.TokenAttribute, // MAGENTA
	editor.TokenEmphasis,  // CYAN
	editor.TokenStrong,    // WHITE
	editor.TokenKeyword,   // DEFAULT
}

func escSeqFgKind(fg int, bold bool) editor.TokenKind {
	if fg < 0 || fg > 8 {
		fg = escSeqDefault
	}
	if bold {
		return escSeqBoldKinds[fg]
	}
	return escSeqNormalKinds[fg]
}

// escSeqSegment is one run of bytes with the active SGR style. Escape marks
// the SGR escape sequence bytes themselves (Style0 default, white background).
type escSeqSegment struct {
	Start, End int
	Fg, Bg     int
	Bold       bool
	Escape     bool
}

func escSeqDecodeState(state uint64) (fg, bg int, bold bool) {
	if state == 0 {
		return escSeqDefault, escSeqDefault, false
	}
	fg = int(state>>1) & 0xf
	bg = int(state>>5) & 0xf
	bold = state&(1<<9) != 0
	return
}

func escSeqEncodeState(fg, bg int, bold bool) uint64 {
	v := uint64(1) | uint64(fg&0xf)<<1 | uint64(bg&0xf)<<5
	if bold {
		v |= 1 << 9
	}
	return v
}

func escSeqApplySGR(params string, fg, bg int, bold bool) (int, int, bool) {
	if params == "" {
		return escSeqDefault, escSeqDefault, false
	}
	for _, part := range strings.Split(params, ";") {
		if idx := strings.IndexByte(part, ':'); idx >= 0 {
			part = part[:idx]
		}
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			continue
		}
		switch {
		case n == 0:
			fg, bg, bold = escSeqDefault, escSeqDefault, false
		case n == 1:
			bold = true
		case n == 22:
			bold = false
		case n == 39:
			fg = escSeqDefault
		case n == 49:
			bg = escSeqDefault
		case n >= 30 && n <= 37:
			fg = n - 30
		case n >= 90 && n <= 97:
			fg = n - 90 // bright SGR colours use the same 8-colour BowPad grid
		case n >= 40 && n <= 47:
			bg = n - 40
		case n >= 100 && n <= 107:
			bg = n - 100
		}
	}
	return fg, bg, bold
}

// escSeqScanLine parses SGR escape sequences on one line and returns style
// segments covering every byte of the line plus the next cross-line state.
func escSeqScanLine(line string, state uint64) ([]escSeqSegment, uint64) {
	fg, bg, bold := escSeqDecodeState(state)
	segs := make([]escSeqSegment, 0, 4)
	bodyStart := 0
	i := 0
	flushBody := func(end int) {
		if end > bodyStart {
			segs = append(segs, escSeqSegment{Start: bodyStart, End: end, Fg: fg, Bg: bg, Bold: bold})
		}
	}
	for i < len(line) {
		if line[i] == 0x1b && i+1 < len(line) && line[i+1] == '[' {
			flushBody(i)
			j := i + 2
			for j < len(line) && line[j] >= 0x30 && line[j] <= 0x3f {
				j++
			}
			for j < len(line) && line[j] >= 0x20 && line[j] <= 0x2f {
				j++
			}
			if j < len(line) && line[j] >= 0x40 && line[j] <= 0x7e {
				if line[j] == 'm' {
					fg, bg, bold = escSeqApplySGR(line[i+2:j], fg, bg, bold)
				}
				j++
			} else {
				j = min(len(line), i+2)
			}
			segs = append(segs, escSeqSegment{Start: i, End: j, Fg: escSeqDefault, Bg: escSeqDefault, Escape: true})
			bodyStart = j
			i = j
			continue
		}
		i++
	}
	flushBody(len(line))
	return segs, escSeqEncodeState(fg, bg, bold)
}

// escSeqTokenizer emits foreground/bold token kinds for each SGR segment;
// backgrounds are resolved separately as editor.TextBackground ranges and
// per-span print backgrounds.
type escSeqTokenizer struct{}

func (escSeqTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	segs, next := escSeqScanLine(line, state)
	var b tokenRunBuilder
	b.reset(tokens)
	for _, seg := range segs {
		kind := editor.TokenText
		if !seg.Escape {
			kind = escSeqFgKind(seg.Fg, seg.Bold)
		}
		b.add(seg.End, kind)
	}
	return b.finish(len(line), editor.TokenText), next
}

// escSeqEditorBackgroundRanges builds editor.TextBackground ranges with the
// exact ANSI background colour of every EscSeq segment, following the
// buffer's real LF/CRLF/CR line endings.
func escSeqEditorBackgroundRanges(text string) []editor.TextBackground {
	const maxRanges = 20000
	var out []editor.TextBackground
	var state uint64
	for pos := 0; pos < len(text); {
		lineStart := pos
		end := pos
		for end < len(text) && text[end] != '\n' && text[end] != '\r' {
			end++
		}
		line := text[lineStart:end]
		next := end
		if next < len(text) {
			if text[next] == '\r' && next+1 < len(text) && text[next+1] == '\n' {
				next += 2
			} else {
				next++
			}
		}
		segs, ns := escSeqScanLine(line, state)
		state = ns
		for _, seg := range segs {
			if seg.End <= seg.Start {
				continue
			}
			out = append(out, editor.TextBackground{
				Start: lineStart + seg.Start,
				End:   lineStart + seg.End,
				Color: printstyle.RGBStyleColor(escSeqBgRGB[seg.Bg]),
			})
			if len(out) >= maxRanges {
				return out
			}
		}
		pos = next
	}
	return out
}

// escSeqBackgroundsForRunes returns the ANSI background colour for each rune
// of line, for print layout span backgrounds.
func escSeqBackgroundsForRunes(line string, runes []rune, state uint64) ([]uint32, uint64) {
	segs, next := escSeqScanLine(line, state)
	if len(runes) == 0 {
		return nil, next
	}
	offs := make([]int, len(runes)+1)
	for i, r := range runes {
		offs[i+1] = offs[i] + utf8.RuneLen(r)
	}
	bgs := make([]uint32, len(runes))
	segIdx := 0
	for ri := range runes {
		off := offs[ri]
		for segIdx < len(segs) && off >= segs[segIdx].End {
			segIdx++
		}
		bg := uint32(0xffffff)
		if segIdx < len(segs) && off >= segs[segIdx].Start && off < segs[segIdx].End {
			bg = escSeqBgRGB[segs[segIdx].Bg]
		}
		bgs[ri] = bg
	}
	return bgs, next
}

func init() {
	printstyle.EscSeqBackgroundRanges = escSeqEditorBackgroundRanges
}

// EscSeqBackgroundsForRunes exposes ANSI rune background computation to print
// layout while keeping the EscSeq tokenizer in this package.
func EscSeqBackgroundsForRunes(line string, runes []rune, state uint64) ([]uint32, uint64) {
	return escSeqBackgroundsForRunes(line, runes, state)
}
