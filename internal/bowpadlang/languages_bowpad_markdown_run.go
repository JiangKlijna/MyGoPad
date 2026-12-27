package bowpadlang

// run executes the LexMarkdown lexer for one line plus a synthetic newline
// at position n. The loop mirrors LexerMarkdown::Lex: manual Forward at the
// bottom unless freezeCursor is set, and a leading backslash consumes the next
// character by advancing and continuing without the bottom Forward.
func (s *mdSim) run() {
	for s.pos <= s.n {
		// Skip past escaped characters.
		if s.ch() == '\\' {
			s.forward()
			continue
		}
		// A blockquote resets the line semantics.
		if s.state == mdBlockquote {
			s.setState(mdLineBegin)
		}
		s.runConditional()
		s.runPrechar()
		s.runLink()
		s.runDefaultNewState()
		if !s.freezeCursor {
			s.forward()
		}
		s.freezeCursor = false
	}
	s.commit(s.n, s.state)
}

// runConditional ports the state-based switch and the LINE_BEGIN block.
func (s *mdSim) runConditional() {
	switch s.state {
	case mdCode2:
		if s.matchStr("``") {
			closingSpan := 2
			if s.getRelative(2) == '`' {
				closingSpan = 3
			}
			s.forwardN(closingSpan)
			s.setState(mdDefault)
		}
	case mdCode:
		if s.ch() == '`' && s.chPrev() != ' ' {
			s.forwardSetState(mdDefault)
		}
	case mdFrontMark:
		if s.atLineStart() && s.lineNo > 0 {
			if s.lineNo > 1 {
				s.setState(mdDefault)
			} else if s.ch() == '{' {
				s.setState(mdFront)
			} else {
				s.setState(mdFrontKey)
			}
		}
	case mdFront:
		if s.atLineStart() {
			frontMatterMark := s.frontMatterAtLineStart()
			if frontMatterMark == s.frontMatter {
				s.setState(mdFrontMark)
			} else if mdAnyOf(s.ch(), '{', '}') {
				s.setState(mdFront)
			} else {
				s.setState(mdFrontKey)
			}
		}
	case mdFrontKey:
		if s.atLineEnd() {
			s.setState(mdFront)
		} else {
			switch s.frontMatter {
			case mdFrontYAML:
				if mdAnyOf(s.ch(), ':', ' ') {
					s.setState(mdFront)
				}
			case mdFrontTOML:
				if mdAnyOf(s.ch(), '=', ' ') {
					s.setState(mdFront)
				}
			case mdFrontJSON:
				if mdAnyOf(s.ch(), ':', '{') {
					s.setState(mdFront)
				}
			}
		}
	case mdStrong1:
		if (s.matchStr("**") && s.chPrev() != ' ') || mdIsNewline(s.getRelative(2)) {
			s.forwardN(2)
			s.setState(mdDefault)
		}
	case mdStrong2:
		if (s.matchStr("__") && s.chPrev() != ' ') || mdIsNewline(s.getRelative(2)) {
			s.forwardN(2)
			s.setState(mdDefault)
		}
	case mdEm1:
		if (s.ch() == '*' && s.chPrev() != ' ') || mdIsNewline(s.chNext()) {
			s.forwardSetState(mdDefault)
		}
	case mdEm2:
		if (s.ch() == '_' && s.chPrev() != ' ') || mdIsNewline(s.chNext()) {
			s.forwardSetState(mdDefault)
		}
	case mdCodeBK:
		if s.atLineStart() && s.matchStr("~~~") {
			i := 1
			for !mdIsNewline(s.getRelative(i)) && s.pos+i < s.endPos {
				i++
			}
			s.forwardN(i)
			s.setState(mdDefault)
		}
	case mdStrikeout:
		if (s.matchStr("~~") && s.chPrev() != ' ') || mdIsNewline(s.getRelative(2)) {
			s.forwardN(2)
			s.setState(mdDefault)
		}
	case mdLineBegin:
		s.runLineBegin()
	}
}

// runLineBegin ports the SCE_MARKDOWN_LINE_BEGIN case (headerEOLFill=false).
func (s *mdSim) runLineBegin() {
	switch {
	case s.matchStr("######"):
		s.setStateAndZoom(mdHeader6, len("######"), '#')
	case s.matchStr("#####"):
		s.setStateAndZoom(mdHeader5, len("#####"), '#')
	case s.matchStr("####"):
		s.setStateAndZoom(mdHeader4, 4, '#')
	case s.matchStr("###"):
		s.setStateAndZoom(mdHeader3, 3, '#')
	case s.matchStr("##"):
		s.setStateAndZoom(mdHeader2, 2, '#')
	case s.matchStr("#"):
		if s.chNext() == '.' && mdIsSpaceOrTab(s.getRelative(2)) {
			s.precharCount = 0
			s.setState(mdPrechar)
		} else {
			s.setStateAndZoom(mdHeader1, 1, '#')
		}
	case s.matchStr("~~~"):
		if !s.prevLineHadContent {
			s.setState(mdCodeBK)
		} else {
			s.setState(mdDefault)
		}
	case s.ch() == '=':
		if s.prevLineHadContent && s.followToLineEnd('=', mdHeader1) {
			s.setState(mdLineBegin)
		} else {
			s.setState(mdDefault)
		}
	case s.ch() == '-':
		if s.prevLineHadContent && s.followToLineEnd('-', mdHeader2) {
			s.setState(mdLineBegin)
		} else {
			s.precharCount = 0
			s.setState(mdPrechar)
		}
	case mdIsNewline(s.ch()):
		s.setState(mdLineBegin)
	default:
		s.precharCount = 0
		s.setState(mdPrechar)
	}
}

// runPrechar ports the SCE_MARKDOWN_PRECHAR block (blockquote, hrule,
// unordered/ordered lists and leading-space handling).
func (s *mdSim) runPrechar() {
	if s.state != mdPrechar {
		return
	}
	ch := s.ch()
	switch {
	case ch == '>' && s.precharCount <= 4:
		s.setState(mdBlockquote)
	case (ch == '-' || ch == '*' || ch == '_') && s.isValidHrule():
		// isValidHrule already styled the horizontal rule.
	case (ch == '-' || ch == '*' || ch == '+') && mdIsSpaceOrTab(s.chNext()):
		s.setState(mdUlistItem)
		s.forwardSetState(mdDefault)
	case mdIsDigit(ch):
		digitCount := 0
		for {
			digitCount++
			if !mdIsDigit(s.getRelative(digitCount)) {
				break
			}
		}
		if s.getRelative(digitCount) == '.' && mdIsSpaceOrTab(s.getRelative(digitCount+1)) {
			s.setState(mdOlistItem)
			s.forwardN(digitCount + 1)
			s.setState(mdDefault)
		} else {
			// a textual number at the margin should be plain text
			s.setState(mdDefault)
		}
	case ch == '#' && s.chNext() == '.' && mdIsSpaceOrTab(s.getRelative(2)):
		s.setState(mdOlistItem)
		s.forwardN(2)
		s.setState(mdDefault)
	case ch != ' ' || s.precharCount > 2:
		s.setState(mdDefault)
	default:
		s.precharCount++
	}
}

// runLink ports the SCE_MARKDOWN_LINK block.
func (s *mdSim) runLink() {
	if s.state != mdLink {
		return
	}
	prev := s.getRelative(-1)
	switch {
	case s.matchStr("](") && prev != '\\':
		s.forwardN(2)
		s.isLinkNameDetecting = true
	case s.matchStr("]:") && prev != '\\':
		s.forwardN(2)
		s.setState(mdDefault)
	case !s.isLinkNameDetecting && s.ch() == ']' && prev != '\\':
		s.forward()
		s.setState(mdDefault)
	case s.isLinkNameDetecting && s.ch() == ')' && prev != '\\':
		s.forward()
		s.setState(mdDefault)
		s.isLinkNameDetecting = false
	}
}

// runDefaultNewState ports the "New state anywhere in doc" block when the
// current state is SCE_MARKDOWN_DEFAULT.
func (s *mdSim) runDefaultNewState() {
	if s.state != mdDefault {
		return
	}
	if s.atLineStart() && s.ch() == '#' {
		s.setState(mdLineBegin)
		s.freezeCursor = true
	}
	// Links and Images
	switch {
	case s.matchStr("!["):
		s.setState(mdLink)
		s.forward()
	case s.ch() == '[' && s.getRelative(-1) != '\\':
		s.setState(mdLink)
	// Code - also a special case for alternate inside spacing
	case s.matchStr("``") && s.getRelative(3) != ' ' && mdAtTermStart(s.pos, s.chPrev()):
		openingSpan := 1
		if s.getRelative(2) == '`' {
			openingSpan = 2
		}
		s.setState(mdCode2)
		s.forwardN(openingSpan)
	case s.ch() == '`' && s.chNext() != ' ' && s.isCompleteStyleRegion("`"):
		s.setState(mdCode)
	// Strong
	case s.matchStr("**") && s.getRelative(2) != ' ' && s.isCompleteStyleRegion("**"):
		s.setState(mdStrong1)
		s.forward()
	case s.matchStr("__") && s.getRelative(2) != ' ' && s.isCompleteStyleRegion("__"):
		s.setState(mdStrong2)
		s.forward()
	// Emphasis
	case s.ch() == '*' && s.chNext() != ' ' && s.isCompleteStyleRegion("*"):
		s.setState(mdEm1)
	case s.ch() == '_' && s.chNext() != ' ' && s.isCompleteStyleRegion("_"):
		s.setState(mdEm2)
	// Strikeout
	case s.matchStr("~~") && !mdAnyOf(s.getRelative(2), '~', ' ') && s.isCompleteStyleRegion("~~"):
		s.setState(mdStrikeout)
		s.forward()
	// Beginning of line
	case mdIsNewline(s.ch()):
		s.setState(mdLineBegin)
	}
}
