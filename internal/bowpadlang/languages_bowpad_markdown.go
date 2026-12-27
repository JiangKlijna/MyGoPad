package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// Scintilla/Lexilla SCE_MARKDOWN_* style ids used by LexMarkdown.cxx.
const (
	mdDefault = iota
	mdLineBegin
	mdStrong1
	mdStrong2
	mdEm1
	mdEm2
	mdHeader1
	mdHeader2
	mdHeader3
	mdHeader4
	mdHeader5
	mdHeader6
	mdPrechar
	mdUlistItem
	mdOlistItem
	mdBlockquote
	mdStrikeout
	mdHrule
	mdLink
	mdCode
	mdCode2
	mdCodeBK
	mdFrontMark
	mdFront
	mdFrontKey
)

// FrontMatter enum from LexMarkdown.cxx.
const (
	mdFrontNone = iota
	mdFrontYAML
	mdFrontTOML
	mdFrontJSON
)

// State packing: style | front matter type | document-started flag |
// isLinkNameDetecting | previous line had content | line number (capped 2).
const (
	mdStateStyleMask      = 0x1f
	mdStateFrontShift     = 5
	mdStateFrontMask      = 0x3
	mdStateStarted        = 1 << 7
	mdStateLinkDetecting  = 1 << 8
	mdStatePrevLineHasTxt = 1 << 9
	mdStateLineShift      = 10
	mdStateLineMask       = 0x3
)

func mdEncodeState(style, frontMatter int, started, linkDetecting, prevLineHasTxt bool, lineNo int) uint64 {
	v := uint64(style & mdStateStyleMask)
	v |= uint64(frontMatter&mdStateFrontMask) << mdStateFrontShift
	if started {
		v |= mdStateStarted
	}
	if linkDetecting {
		v |= mdStateLinkDetecting
	}
	if prevLineHasTxt {
		v |= mdStatePrevLineHasTxt
	}
	v |= uint64(lineNo&mdStateLineMask) << mdStateLineShift
	return v
}

func mdDecodeState(state uint64) (style, frontMatter int, started, linkDetecting, prevLineHasTxt bool, lineNo int) {
	style = int(state & mdStateStyleMask)
	frontMatter = int((state >> mdStateFrontShift) & mdStateFrontMask)
	started = state&mdStateStarted != 0
	linkDetecting = state&mdStateLinkDetecting != 0
	prevLineHasTxt = state&mdStatePrevLineHasTxt != 0
	lineNo = int((state >> mdStateLineShift) & mdStateLineMask)
	return
}

func mdKindForStyle(style int) editor.TokenKind {
	switch style {
	case mdStrong1, mdStrong2:
		return editor.TokenStrong // STRONG1/STRONG2 445675 bold
	case mdEm1:
		return editor.TokenEmphasis // EM1 653A39 italic
	case mdEm2:
		return editor.TokenVariable // EM2 386742 italic
	case mdHeader1, mdHeader2:
		return editor.TokenHeading // HEADER1/2 E20700 bold
	case mdHeader3:
		return editor.TokenFunction // HEADER3 A81D05 bold
	case mdHeader4, mdHeader5, mdHeader6, mdPrechar:
		return editor.TokenMeta // HEADER4-6/PRECHAR 871704 bold
	case mdUlistItem, mdOlistItem:
		return editor.TokenPunctuation // ULIST/OLIST ITEM E300EE
	case mdBlockquote:
		return editor.TokenProperty // BLOCKQUOTE 015F52
	case mdStrikeout:
		return editor.TokenInvalid // STRIKEOUT 644A9B underlined
	case mdHrule:
		return editor.TokenConstant // HRULE FF901E
	case mdLink:
		return editor.TokenLink // LINK $(INSTRUCTION) 0000FF bold
	case mdCode, mdCode2:
		return editor.TokenCode // CODE/CODE2 009F00
	case mdCodeBK:
		return editor.TokenTag // CODEBK 005F00
	case mdFrontMark:
		return editor.TokenAttribute // FRONT MARK black on FFF7E0
	case mdFront:
		return editor.TokenString // FRONT black on FFF3D0
	case mdFrontKey:
		return editor.TokenInserted // FRONT KEY black bold on FFF3D0
	default:
		return editor.TokenText // DEFAULT and LINE BEGIN 000000
	}
}

func mdIsNewline(ch byte) bool { return ch == '\n' || ch == '\r' || ch == 0 }

func mdIsSpaceOrTab(ch byte) bool { return ch == ' ' || ch == '\t' }

func mdIsSpaceChar(ch byte) bool { return ch == ' ' || (ch >= 9 && ch <= 13) }

func mdIsDigit(ch byte) bool { return ch >= '0' && ch <= '9' }

func mdAnyOf(ch byte, set ...byte) bool {
	for _, c := range set {
		if ch == c {
			return true
		}
	}
	return false
}

func mdFrontMatterFromString(v string) int {
	switch v {
	case "---":
		return mdFrontYAML
	case "+++":
		return mdFrontTOML
	case ";;;":
		return mdFrontJSON
	}
	return mdFrontNone
}

// mdSim simulates StyleContext for LexMarkdown over one line plus a synthetic
// line-ending character (at n). Extra local state needed across lines
// (front matter type, link-name detector, previous-line-content and line
// number for FRONT_MARK) is carried in the uint64 tokenizer state.
type mdSim struct {
	line                string
	n                   int
	endPos              int
	styles              []int
	pos                 int
	segStart            int
	state               int
	frontMatter         int
	isLinkNameDetecting bool
	lineNo              int
	prevLineHadContent  bool
	precharCount        int
	freezeCursor        bool
	carry               uint64
}

func (s *mdSim) charAt(pos int) byte {
	switch {
	case pos < 0:
		return 0
	case pos < s.n:
		return s.line[pos]
	case pos == s.n:
		return '\n'
	default:
		return 0
	}
}

func (s *mdSim) ch() byte                 { return s.charAt(s.pos) }
func (s *mdSim) chNext() byte             { return s.charAt(s.pos + 1) }
func (s *mdSim) chPrev() byte             { return s.charAt(s.pos - 1) }
func (s *mdSim) getRelative(off int) byte { return s.charAt(s.pos + off) }
func (s *mdSim) forward()                 { s.pos++ }
func (s *mdSim) forwardN(n int)           { s.pos += n }
func (s *mdSim) atLineStart() bool        { return s.pos == 0 }
func (s *mdSim) atLineEnd() bool          { return s.pos >= s.n }

func (s *mdSim) matchStr(str string) bool {
	for i := 0; i < len(str); i++ {
		if s.charAt(s.pos+i) != str[i] {
			return false
		}
	}
	return true
}

func (s *mdSim) commit(upTo, st int) {
	end := min(upTo, s.n-1)
	for k := s.segStart; k <= end; k++ {
		if k >= 0 && k < s.n {
			s.styles[k] = st
		}
	}
	if upTo+1 > s.segStart {
		s.segStart = upTo + 1
	}
}

func (s *mdSim) setState(st int) {
	s.commit(s.pos-1, s.state)
	s.state = st
}

func (s *mdSim) forwardSetState(st int) {
	s.forward()
	s.commit(s.pos-1, s.state)
	s.state = st
}

// followToLineEnd ports FollowToLineEnd: require only the given character
// (repeated) and optional trailing spaces/tabs before the line end.
func (s *mdSim) followToLineEnd(ch byte, st int) bool {
	i := 1
	for s.charAt(s.pos+i) == ch {
		i++
	}
	for mdIsSpaceOrTab(s.charAt(s.pos+i)) && s.pos+i < s.endPos {
		i++
	}
	if mdIsNewline(s.charAt(s.pos+i)) || s.pos+i == s.endPos {
		s.setState(st)
		s.forwardN(i)
		return true
	}
	return false
}

// setStateAndZoom ports SetStateAndZoom: style the leading header marker,
// then scan the rest of the line applying the header style only to runs of
// the closing token, finishing in LINE_BEGIN at the line end.
func (s *mdSim) setStateAndZoom(st, length int, token byte) {
	s.setState(st)
	s.forwardN(length)
	s.setState(mdDefault)
	s.forward()
	started := false
	for s.pos < s.endPos && !mdIsNewline(s.ch()) {
		if s.ch() == token && !started {
			s.setState(st)
			started = true
		} else if s.ch() != token {
			s.setState(mdDefault)
			started = false
		}
		s.forward()
	}
	s.setState(mdLineBegin)
}

func mdAtTermStart(pos int, chPrev byte) bool {
	return pos == 0 || chPrev == 0 || mdIsSpaceChar(chPrev)
}

// isCompleteStyleRegion ports IsCompleteStyleRegion: the opening token must
// be at a term start and a closing delimiter must occur before the newline.
func (s *mdSim) isCompleteStyleRegion(token string) bool {
	found := false
	start := len(token)
	i := start
	for !mdIsNewline(s.charAt(s.pos + i)) {
		if s.charAt(s.pos+i) == token[0] && s.charAt(s.pos+i-1) != token[0] {
			if start > 1 {
				found = s.charAt(s.pos+i+1) == token[1]
			} else {
				found = true
			}
			break
		}
		i++
	}
	return mdAtTermStart(s.pos, s.chPrev()) && found
}

// isValidHrule ports IsValidHrule.
func (s *mdSim) isValidHrule() bool {
	count := 1
	i := 0
	for {
		i++
		c := s.getRelative(i)
		if c == s.ch() {
			count++
		} else if !mdIsSpaceOrTab(c) || s.pos+i == s.endPos {
			if (mdIsNewline(c) || s.pos+i == s.endPos) && count >= 3 && !s.prevLineHadContent {
				s.setState(mdHrule)
				s.forwardN(i)
				s.setState(mdLineBegin)
				return true
			}
			s.setState(mdDefault)
			return false
		}
	}
}

func (s *mdSim) frontMatterAtLineStart() int {
	if len(s.line) < 3 {
		return mdFrontNone
	}
	return mdFrontMatterFromString(s.line[:3])
}

func mdLineHasContent(line string) bool {
	for i := 0; i < len(line); i++ {
		if line[i] != '\r' && line[i] != ' ' && line[i] != '\t' {
			return true
		}
	}
	return false
}

// mdTokenizer is a direct port of Lexilla's LexMarkdown.cxx with BowPad's
// [SCLEX_MARKDOWN] defaults (headerEOLFill=false; no Prop_lexer.markdown.
// header.eolfill override). The implementation is split across this file and
// languages_bowpad_markdown_run.go.
type mdTokenizer struct{}

func (mdTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	n := len(line)
	style, frontMatter, started, linkDetecting, prevLineHasTxt, lineNo := mdDecodeState(state)
	s := &mdSim{
		line:                line,
		n:                   n,
		endPos:              n + 1,
		styles:              make([]int, n),
		state:               style,
		frontMatter:         frontMatter,
		isLinkNameDetecting: linkDetecting,
		lineNo:              lineNo,
		prevLineHadContent:  prevLineHasTxt,
	}
	if !started {
		s.frontMatter = mdFrontNone
		if len(line) >= 3 {
			s.frontMatter = mdFrontMatterFromString(line[:3])
		}
		s.state = mdDefault
		if s.frontMatter != mdFrontNone {
			s.setState(mdFrontMark)
		}
	}
	s.run()
	nextLineNo := s.lineNo + 1
	if nextLineNo > 2 {
		nextLineNo = 2
	}
	nextPrevHasTxt := mdLineHasContent(line)
	s.carry = mdEncodeState(s.state, s.frontMatter, true, s.isLinkNameDetecting, nextPrevHasTxt, nextLineNo)
	final := s.carry
	if n == 0 {
		return nil, final
	}
	for i := 0; i < n; i++ {
		b.add(i+1, mdKindForStyle(s.styles[i]))
	}
	return b.finish(n, editor.TokenText), final
}

func bowPadMarkdownLanguage() *editor.Language {
	lang := editor.LanguageNamed("Markdown")
	if lang == nil {
		return nil
	}
	clone := *lang
	clone.LineComment = ""
	clone.Tokenizer = mdTokenizer{}
	return &clone
}
