package app

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
	"github.com/jiangklijna/MyGoPad/internal/bowpadlang"
)

// BowPad prints through Scintilla's SCI_FORMATRANGEFULL. These constants and
// the layout functions below mirror the relevant parts of Scintilla and
// BowPad's CmdPrint.cpp:
//
//   - the default Page Setup margin is one inch on every side (BowPad stores
//     1000 in US units / 2540 in metric units and prints with Max(physical
//     margin, setup margin) per side);
//   - the print area is the printer's printable rectangle inset by those
//     margins, and the HDC origin starts at the printable area (not the
//     physical paper corner);
//   - Scintilla's print wrap mode defaults to word wrapping (BowPad never
//     changes it), even when the editor itself does not wrap lines;
//   - BowPad sets WrapVisualFlag::End while printing, which reserves one
//     average character width at the right edge before wrapping;
//   - a document line that does not fit the page is continued at the exact
//     wrapped segment where the previous page ended;
//   - line numbers are printed when the editor's line-number margin is
//     visible, using a 5-digit column plus three spaces ("99999   ") and a
//     gray foreground, once per document line on its first display row.
//
// The layout engine is independent of the platform so pagination can be
// tested on every platform; print_windows.go supplies real GDI font metrics,
// and the text fallback uses deterministic synthetic metrics.

const (
	printDefaultMarginMils  = 1000
	printLineNumberTemplate = "99999   "
	printLineNumberColor    = 109 // BowPad's color_linenr_inactive (gray)
	printMinWrapWidth       = 20
)

// pageMargins are physical printer margins in thousandths of an inch, as
// the Windows PageSetupDlg reports them. All zero means "use only the
// printer's unprintable margins", matching BowPad's print code.
type pageMargins struct {
	Left, Top, Right, Bottom int
}

// printerPaper describes the default printer's physical paper in thousandths
// of an inch, together with its unprintable margins in the same units.
type printerPaper struct {
	Name          string
	Width, Height int
	Unprintable   pageMargins
}

// printPageGeometry is the page layout in device pixels at a printer's (or
// preview's) resolution. Left/Top/Right/Bottom form the body rectangle
// relative to the printable area origin, as Scintilla's FormatRangeFull
// receives it. PrintableWidth/Height are the printer's HORZRES/VERTRES (the
// rcPage equivalent); the paper's physical unprintable margins are OffX and
// OffY.
type printPageGeometry struct {
	DPIx, DPIy       int
	PhysicalW        int
	PhysicalH        int
	OffX, OffY       int
	PrintableWidth   int
	PrintableHeight  int
	Left, Top        int
	Right, Bottom    int
	UnprintableLeft  int
	UnprintableTop   int
	UnprintableRight int
	UnprintableBot   int
}

// computePrintGeometry converts a printer's capabilities and Page Setup
// margins (thousandths of an inch) into the body rectangle used by
// Scintilla's FormatRangeFull. It is a direct port of the margin arithmetic in
// BowPad's CCmdPrint::Print.
func computePrintGeometry(dpiX, dpiY, physW, physH, offX, offY, horz, vert int, margins pageMargins) printPageGeometry {
	if dpiX <= 0 {
		dpiX = 96
	}
	if dpiY <= 0 {
		dpiY = 96
	}
	if horz <= 0 {
		horz = max(1, physW-offX)
	}
	if vert <= 0 {
		vert = max(1, physH-offY)
	}
	physLeft := max(0, offX)
	physTop := max(0, offY)
	physRight := max(0, physW-horz-physLeft)
	physBottom := max(0, physH-vert-physTop)

	hasSetup := margins != (pageMargins{})
	setup := func(mils, dpi int) int {
		if mils <= 0 {
			return 0
		}
		return mulDivRound(mils, dpi, 1000)
	}
	left := physLeft
	top := physTop
	right := physRight
	bottom := physBottom
	if hasSetup {
		// BowPad: Don't reduce margins below the minimum printable area.
		left = max(left, setup(margins.Left, dpiX))
		top = max(top, setup(margins.Top, dpiY))
		right = max(right, setup(margins.Right, dpiX))
		bottom = max(bottom, setup(margins.Bottom, dpiY))
	}
	g := printPageGeometry{
		DPIx: dpiX, DPIy: dpiY,
		PhysicalW: physW, PhysicalH: physH,
		OffX: physLeft, OffY: physTop,
		PrintableWidth: horz, PrintableHeight: vert,
		UnprintableLeft: physLeft, UnprintableTop: physTop,
		UnprintableRight: physRight, UnprintableBot: physBottom,
	}
	// rc.left = rectMargins.left - rectPhysMargins.left, etc. (BowPad
	// CmdPrint.cpp), with the origin at the printable area.
	g.Left = max(0, left-physLeft)
	g.Top = max(0, top-physTop)
	g.Right = min(horz, physW-right-physLeft)
	g.Bottom = min(vert, physH-bottom-physTop)
	return g
}

func mulDivRound(number, numerator, denominator int) int {
	if denominator == 0 {
		return 0
	}
	n := int64(number) * int64(numerator)
	d := int64(denominator)
	if n >= 0 {
		return int((n + d/2) / d)
	}
	return int((n - d/2) / d)
}

// printMetrics are the font measurements Scintilla uses for printing. A nil
// Measure/RuneMeasure falls back to fixed-width cells (synthetic metrics).
// Styles holds the measurements of token kinds whose font differs from the
// base font (bold, italic, another family or a scaled size); missing kinds use
// the base measurements.
type printMetrics struct {
	Family       string
	PointSize    float64
	AveCharWidth int
	SpaceWidth   int
	LineHeight   int
	Ascent       int
	// Measure returns the width of text without tabs. RuneMeasure returns the
	// advance width of one non-tab rune.
	Measure     func(text string) int
	RuneMeasure func(r rune) int
	Styles      map[editor.TokenKind]printStyleMetrics
}

// printStyleMetrics are one token style's realized font measurements.
type printStyleMetrics struct {
	AveCharWidth int
	Ascent       int
	LineHeight   int
	Measure      func(text string) int
	RuneMeasure  func(r rune) int
}

func (s printStyleMetrics) runeWidth(r rune) int {
	if s.RuneMeasure != nil {
		return max(0, s.RuneMeasure(r))
	}
	return max(1, s.AveCharWidth)
}

func (s printStyleMetrics) textWidth(str string) int {
	if s.Measure != nil {
		return max(0, s.Measure(str))
	}
	w := 0
	for _, r := range str {
		w += s.runeWidth(r)
	}
	return w
}

func (m printMetrics) runeWidth(r rune) int {
	if m.RuneMeasure != nil {
		return max(0, m.RuneMeasure(r))
	}
	return max(1, m.AveCharWidth)
}

func (m printMetrics) styleRuneWidth(kind editor.TokenKind, r rune) int {
	if st, ok := m.Styles[kind]; ok {
		return st.runeWidth(r)
	}
	return m.runeWidth(r)
}

func (m printMetrics) textWidth(s string) int {
	if m.Measure != nil {
		return max(0, m.Measure(s))
	}
	w := 0
	for _, r := range s {
		w += m.runeWidth(r)
	}
	return w
}

// globalLineMetrics returns the row height and baseline ascent across the base
// font and every realized style font, as Scintilla's ViewStyle::Refresh does
// with maxAscent/maxDescent.
func (m printMetrics) globalLineMetrics() (lineHeight, ascent int) {
	lineHeight, ascent = m.LineHeight, m.Ascent
	for _, st := range m.Styles {
		if st.LineHeight > lineHeight {
			lineHeight = st.LineHeight
		}
		if st.Ascent > ascent {
			ascent = st.Ascent
		}
	}
	return lineHeight, ascent
}

// printOptions are the document-specific print settings.
type printOptions struct {
	LineNumbers      bool
	TabSize          int
	Language         *editor.Language
	WrapIndent       bool
	WrapIndentDeeper bool
}

// printSpan is a run of row text in one syntax token kind.
type printSpan struct {
	Kind editor.TokenKind
	Text string
	// Background overrides the token kind's background for this span when
	// HasBackground is true (used by EscSeq's per-span ANSI colour cells).
	Background    uint32
	HasBackground bool
}

// printRow is one display row on a page. Text is the wrapped portion of the
// document line; First is true only for the document line's first row, which
// is where its line number is printed. Spans partitions Text by syntax token
// kind when the document has a language, and is nil for plain text.
type printRow struct {
	Line  int
	First bool
	Text  string
	Spans []printSpan
	// Indent is the continuation indent in device pixels for wrapped sublines
	// when wrap indent is enabled (zero otherwise).
	Indent int
}

// printLayout is a paginated document. Pages holds each page's rows in order.
type printLayout struct {
	Pages            [][]printRow
	Geometry         printPageGeometry
	Metrics          printMetrics
	LineNumbers      bool
	TabSize          int
	LineNumberWidth  int
	TextWidth        int
	RowsPerPage      int
	WrapIndent       bool
	WrapIndentDeeper bool
}

// printFontForSettings returns the font family and point size used for
// printing. BowPad prints with the editor font (Consolas 11 pt by default).
// MyGoPad's default editor font is 13 logical pixels with no family override;
// that default maps to Consolas 11 pt so default prints match BowPad. A
// customized family or size is used as configured, converting logical pixels
// to points at 96 DPI.
func printFontForSettings(cfg Settings) (family string, pointSize float64) {
	family = strings.TrimSpace(cfg.FontFamily)
	if family == "" {
		family = "Consolas"
	}
	pointSize = 11
	if cfg.FontFamily != "" || cfg.FontSize != 13 {
		pointSize = cfg.FontSize * 72 / 96
		if pointSize <= 0 {
			pointSize = 11
		}
	}
	return family, pointSize
}

// syntheticPrintMetrics returns deterministic fixed-width metrics at 96 DPI
// for the text fallback and non-Windows previews.
func syntheticPrintMetrics(pointSize float64) printMetrics {
	if pointSize <= 0 {
		pointSize = 11
	}
	px := int(math.Round(pointSize * 96 / 72))
	if px < 4 {
		px = 4
	}
	cell := max(1, (px*3+4)/5)
	lineHeight := max(1, int(math.Round(float64(px)*4.0/3.0)))
	return printMetrics{
		Family:       "Consolas",
		PointSize:    pointSize,
		AveCharWidth: cell,
		SpaceWidth:   cell,
		LineHeight:   lineHeight,
		Ascent:       lineHeight * 3 / 4,
	}
}

// letterPrintGeometry returns Letter paper at 96 DPI with no unprintable area.
func letterPrintGeometry(margins pageMargins) printPageGeometry {
	const dpi = 96
	return computePrintGeometry(dpi, dpi, 816, 1056, 0, 0, 816, 1056, margins)
}

// splitPrintLines splits text into Scintilla-style document lines. Every line
// ending style is accepted, and a trailing line ending produces a final empty
// line, as in Scintilla where the document has LinesTotal lines.
func splitPrintLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}

func isPrintBreakSpace(r rune) bool {
	return r >= 0 && r <= ' '
}

// printLinePositions returns the cumulative x position of every rune boundary
// in a document line. Tabs advance to the next tab stop, matching Scintilla's
// LineLayout::CalculatePositions; non-tab runes advance by their token
// style's font width when kinds is non-nil.
func printLinePositions(runes []rune, kinds []editor.TokenKind, m printMetrics, tabWidth int) []int {
	pos := make([]int, len(runes)+1)
	x := 0
	for i, r := range runes {
		pos[i] = x
		if r == '\t' && tabWidth > 0 {
			x = (x/tabWidth + 1) * tabWidth
		} else if kinds != nil {
			x += m.styleRuneWidth(kinds[i], r)
		} else {
			x += m.runeWidth(r)
		}
	}
	pos[len(runes)] = x
	return pos
}

// wrapPrintRunes ports Scintilla's LineLayout::WrapLine for Wrap::Word with
// BowPad's WrapVisualFlag::End reservation and zero wrap indent. The line is
// split at the last break space (a space/control boundary) or token style
// boundary before the first character that would overflow; when there is no
// such boundary the line is split at the overflow position. The line-start
// offsets behave exactly like Scintilla's, including the strict "<"
// comparison against cumulative positions, which is why the End flag reserves
// a full average character width.
func wrapPrintRunes(runes []rune, pos []int, width, aveCharWidth int, kinds []editor.TokenKind, wrapIndent int) [][2]int {
	n := len(runes)
	width = max(width, printMinWrapWidth)
	if width > pos[n] {
		return [][2]int{{0, n}}
	}
	wrapWidth := width - aveCharWidth
	var rows [][2]int
	lastLineStart := 0
	startOffset := wrapWidth
	p := 0
	for p < n {
		for p < n && pos[p+1] < startOffset {
			p++
		}
		if p >= n {
			break
		}
		lastGoodBreak := p
		foundBreak := false
		q := lastGoodBreak
		for q > lastLineStart {
			// Scintilla checks the style boundary first: a token style change is a
			// break opportunity even without whitespace.
			if kinds != nil && kinds[q-1] != kinds[q] {
				break
			}
			if isPrintBreakSpace(runes[q-1]) && !isPrintBreakSpace(runes[q]) {
				break
			}
			q--
		}
		if q > lastLineStart {
			lastGoodBreak = q
			foundBreak = true
		}
		if !foundBreak && lastGoodBreak == lastLineStart {
			// Ensure at least one character on the row.
			lastGoodBreak = lastLineStart + 1
		}
		rows = append(rows, [2]int{lastLineStart, lastGoodBreak})
		lastLineStart = lastGoodBreak
		// Scintilla: startOffset += wrapWidth - wrapIndent for continuation rows.
		startOffset = pos[lastLineStart] + wrapWidth - wrapIndent
		p = lastLineStart + 1
	}
	rows = append(rows, [2]int{lastLineStart, n})
	return rows
}

// printRuneKinds maps a line's syntax tokens (byte End offsets, as returned by
// editor.Tokenizer) onto one token kind per rune. Bytes not covered by a token
// stay TokenText.
func printRuneKinds(line string, runes []rune, tokens []editor.Token) []editor.TokenKind {
	kinds := make([]editor.TokenKind, len(runes))
	if len(runes) == 0 || len(tokens) == 0 {
		return kinds
	}
	offsets := make([]int, len(runes)+1)
	ri := 0
	for off := range line {
		if ri < len(runes) {
			offsets[ri] = off
			ri++
		}
	}
	offsets[len(runes)] = len(line)
	ri = 0
	prevEnd := 0
	for _, tok := range tokens {
		end := min(max(tok.End, 0), len(line))
		if end <= prevEnd {
			continue
		}
		for ri < len(runes) && offsets[ri] < end {
			if offsets[ri] >= prevEnd {
				kinds[ri] = tok.Kind
			}
			ri++
		}
		prevEnd = end
		if ri >= len(runes) {
			break
		}
	}
	return kinds
}

// printSegmentSpans splits one wrapped segment into syntax style spans,
// merging adjacent runes of the same token kind (and the same per-rune
// background when bgs is non-nil).
func printSegmentSpans(runes []rune, kinds []editor.TokenKind, bgs []uint32, from, to int) []printSpan {
	if kinds == nil || from >= to {
		return nil
	}
	spans := make([]printSpan, 0, 2)
	for i := from; i < to; {
		k := kinds[i]
		j := i + 1
		for j < to && kinds[j] == k && (bgs == nil || bgs[j] == bgs[i]) {
			j++
		}
		sp := printSpan{Kind: k, Text: string(runes[i:j])}
		if bgs != nil {
			sp.Background = bgs[i]
			sp.HasBackground = true
		}
		spans = append(spans, sp)
		i = j
	}
	return spans
}

// printRowSegment is one wrapped display row together with the rune range of
// the document line it covers. The rune ranges locate the display row that
// contains a selection's starting position.
type printRowSegment struct {
	row       printRow
	startRune int
}

// newPrintLayout validates the page geometry and font, measures the optional
// line-number column, and computes how many display rows fit on a page.
func newPrintLayout(geom printPageGeometry, m printMetrics, opts printOptions) (printLayout, error) {
	lineHeight, ascent := m.globalLineMetrics()
	if lineHeight <= 0 {
		return printLayout{}, errors.New("print font has no line height")
	}
	bodyW := geom.Right - geom.Left
	bodyH := geom.Bottom - geom.Top
	if bodyW <= 0 || bodyH <= 0 {
		return printLayout{}, errors.New("the printable page area is empty; check the page margins")
	}
	rowsPerPage := bodyH / lineHeight
	if rowsPerPage < 1 {
		return printLayout{}, errors.New("the printable page height is too small for the print font")
	}
	m.LineHeight = lineHeight
	m.Ascent = ascent
	layout := printLayout{
		Geometry:         geom,
		Metrics:          m,
		LineNumbers:      opts.LineNumbers,
		TabSize:          max(1, opts.TabSize),
		RowsPerPage:      rowsPerPage,
		WrapIndent:       opts.WrapIndent,
		WrapIndentDeeper: opts.WrapIndentDeeper,
	}
	if opts.LineNumbers {
		layout.LineNumberWidth = max(0, m.textWidth(printLineNumberTemplate))
	}
	layout.TextWidth = bodyW - layout.LineNumberWidth
	return layout, nil
}

// wrapPrintDocumentSegments wraps every document line of text using the
// layout's text width and tab size. When lang is non-nil, each line is
// tokenized from the previous line's state, positions use the token style's
// font width, and wrapping may break at style boundaries; each row records
// its syntax spans for styled rendering.
func wrapPrintDocumentSegments(text string, layout printLayout, lang *editor.Language) [][]printRowSegment {
	lines := splitPrintLines(text)
	out := make([][]printRowSegment, len(lines))
	tabWidth := layout.Metrics.SpaceWidth * layout.TabSize
	if tabWidth <= 0 {
		tabWidth = layout.Metrics.runeWidth(' ') * layout.TabSize
	}
	var state uint64
	var ansiState uint64
	var tokens []editor.Token
	for li, line := range lines {
		runes := []rune(line)
		var kinds []editor.TokenKind
		var bgs []uint32
		if lang != nil && lang.Tokenizer != nil {
			tokens, state = lang.Tokenizer.Tokenize(line, state, tokens[:0])
			kinds = printRuneKinds(line, runes, tokens)
			if strings.EqualFold(lang.Name, "EscSeq") {
				bgs, ansiState = bowpadlang.EscSeqBackgroundsForRunes(line, runes, ansiState)
			}
		}
		pos := printLinePositions(runes, kinds, layout.Metrics, tabWidth)
		wrapIndent := 0
		if layout.WrapIndent {
			// Match MyGo editor.view.wrapIndent: leading ASCII spaces align
			// continuation rows (WrapIndentSame), or TabSize extra columns in
			// WrapIndentDeeper mode, capped at half the wrap width. Leading tabs
			// and non-space whitespace do not add indent.
			leadingSpaces := 0
			for leadingSpaces < len(runes) && runes[leadingSpaces] == ' ' {
				leadingSpaces++
			}
			cols := leadingSpaces
			if layout.WrapIndentDeeper {
				cols += layout.TabSize
			}
			spaceWidth := layout.Metrics.SpaceWidth
			if spaceWidth <= 0 {
				spaceWidth = max(1, layout.Metrics.runeWidth(' '))
			}
			wrapWidth := max(layout.TextWidth, printMinWrapWidth) - layout.Metrics.AveCharWidth
			wrapIndent = min(cols*spaceWidth, wrapWidth/2)
		}
		for si, seg := range wrapPrintRunes(runes, pos, layout.TextWidth, layout.Metrics.AveCharWidth, kinds, wrapIndent) {
			row := printRow{
				Line:  li + 1,
				First: si == 0,
				Text:  string(runes[seg[0]:seg[1]]),
			}
			if si > 0 {
				row.Indent = wrapIndent
			}
			if kinds != nil {
				row.Spans = printSegmentSpans(runes, kinds, bgs, seg[0], seg[1])
			}
			out[li] = append(out[li], printRowSegment{row: row, startRune: seg[0]})
		}
	}
	return out
}

// paginatePrintRows splits display rows into pages of RowsPerPage rows, which
// is how BowPad's Print loop consumes Scintilla's FormatRangeFull output.
func paginatePrintRows(layout printLayout, rows []printRow) printLayout {
	for from := 0; from < len(rows); from += layout.RowsPerPage {
		to := min(len(rows), from+layout.RowsPerPage)
		layout.Pages = append(layout.Pages, rows[from:to])
	}
	return layout
}

// layoutPrintDocument paginates text the way BowPad's printing loop drives
// Scintilla's FormatRangeFull:
//
//   - body width = geometry right-left minus the line number column, clamped
//     to Scintilla's 20-pixel minimum;
//   - each document line is word-wrapped using wrapPrintRunes;
//   - each page holds floor(bodyHeight / lineHeight) display rows, so wrapped
//     lines are continued at the exact overflow segment on the next page;
//   - an empty document produces no pages (BowPad's Print loop runs zero
//     times because lengthPrinted == lengthDoc == 0).
func layoutPrintDocument(text string, geom printPageGeometry, m printMetrics, opts printOptions) (printLayout, error) {
	layout, err := newPrintLayout(geom, m, opts)
	if err != nil {
		return printLayout{}, err
	}
	if text == "" {
		return layout, nil
	}
	segments := wrapPrintDocumentSegments(text, layout, opts.Language)
	var rows []printRow
	for _, lineSegs := range segments {
		for _, seg := range lineSegs {
			rows = append(rows, seg.row)
		}
	}
	return paginatePrintRows(layout, rows), nil
}

// normalizePrintTextWithOffsets converts CRLF/CR line endings to LF and maps
// byte offsets in text onto the normalized text. Offsets already in LF text
// pass through unchanged.
func normalizePrintTextWithOffsets(text string, start, end int) (string, int, int) {
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		if v > len(text) {
			return len(text)
		}
		return v
	}
	start, end = clamp(start), clamp(end)
	if start > end {
		start, end = end, start
	}
	if !strings.ContainsRune(text, '\r') {
		return text, start, end
	}
	var b strings.Builder
	b.Grow(len(text))
	pos := make([]int, len(text)+1)
	i := 0
	for i < len(text) {
		pos[i] = b.Len()
		switch text[i] {
		case '\r':
			if i+1 < len(text) && text[i+1] == '\n' {
				pos[i+1] = b.Len()
				i += 2
			} else {
				i++
			}
			b.WriteByte('\n')
		case '\n':
			b.WriteByte('\n')
			i++
		default:
			_, size := utf8.DecodeRuneInString(text[i:])
			if size < 1 {
				size = 1
			}
			for k := 1; k < size && i+k < len(text); k++ {
				pos[i+k] = b.Len()
			}
			b.WriteString(text[i : i+size])
			i += size
		}
	}
	pos[len(text)] = b.Len()
	return b.String(), pos[start], pos[end]
}

// layoutPrintRange reproduces Scintilla's selection printing as BowPad drives
// it through FormatRangeFull with chrg.cpMin/cpMax:
//
//   - cpMin/cpMax are byte offsets in the document's LF-normalized buffer;
//   - printing starts at the display row containing cpMin (the whole wrapped
//     subline is printed, and its line number is omitted when it is a
//     continuation row);
//   - the document line containing cpMax is printed through its last display
//     row, with the original document line numbers;
//   - an empty range prints the whole document.
func layoutPrintRange(text string, startByte, endByte int, geom printPageGeometry, m printMetrics, opts printOptions) (printLayout, error) {
	if startByte > endByte {
		startByte, endByte = endByte, startByte
	}
	if startByte == endByte {
		return layoutPrintDocument(text, geom, m, opts)
	}
	layout, err := newPrintLayout(geom, m, opts)
	if err != nil {
		return printLayout{}, err
	}
	if text == "" {
		return layout, nil
	}
	norm, ns, ne := normalizePrintTextWithOffsets(text, startByte, endByte)
	if ns == ne {
		return layoutPrintDocument(text, geom, m, opts)
	}
	segments := wrapPrintDocumentSegments(norm, layout, opts.Language)
	lines := splitPrintLines(norm)
	lineStarts := make([]int, len(lines))
	for i := 1; i < len(lines); i++ {
		lineStarts[i] = lineStarts[i-1] + utf8.RuneCountInString(lines[i-1]) + 1
	}
	totalRunes := lineStarts[len(lines)-1] + utf8.RuneCountInString(lines[len(lines)-1])
	runeAt := func(byteOff int) int {
		if byteOff <= 0 {
			return 0
		}
		if byteOff > len(norm) {
			byteOff = len(norm)
		}
		r := utf8.RuneCountInString(norm[:byteOff])
		if r > totalRunes {
			r = totalRunes
		}
		return r
	}
	startRune, endRune := runeAt(ns), runeAt(ne)
	findLine := func(r int) int {
		idx := 0
		for i, start := range lineStarts {
			if start <= r {
				idx = i
			} else {
				break
			}
		}
		return idx
	}
	startLine, endLine := findLine(startRune), findLine(endRune)
	if endLine < startLine {
		endLine = startLine
	}
	startCol := startRune - lineStarts[startLine]
	startSeg := 0
	for i, seg := range segments[startLine] {
		if seg.startRune <= startCol {
			startSeg = i
		} else {
			break
		}
	}
	var rows []printRow
	for li := startLine; li <= endLine; li++ {
		from := 0
		if li == startLine {
			from = startSeg
		}
		for _, seg := range segments[li][from:] {
			rows = append(rows, seg.row)
		}
	}
	return paginatePrintRows(layout, rows), nil
}

// layoutPrintJobWithMetrics lays out a print job for a specific printer or
// preview geometry and font, applying the selection range when present.
func layoutPrintJobWithMetrics(job printJob, geom printPageGeometry, m printMetrics) (printLayout, error) {
	opts := printOptions{LineNumbers: job.LineNumbers, TabSize: job.TabSize, Language: job.Language, WrapIndent: job.WrapIndent, WrapIndentDeeper: job.WrapIndentDeeper}
	if job.Selection {
		return layoutPrintRange(job.Text, job.SelectionStart, job.SelectionEnd, geom, m, opts)
	}
	return layoutPrintDocument(job.Text, geom, m, opts)
}

// printRowText returns the row as text, with the line-number gutter aligned
// the way BowPad right-justifies numbers in its fixed-width print column.
// Wrapped continuation rows get blank gutter cells.
func printRowText(row printRow, layout printLayout) string {
	cell := max(1, layout.Metrics.AveCharWidth)
	body := row.Text
	if row.Indent > 0 {
		indentCols := (row.Indent + cell - 1) / cell
		body = strings.Repeat(" ", indentCols) + body
	}
	if layout.LineNumberWidth <= 0 {
		return body
	}
	cols := (layout.LineNumberWidth + cell - 1) / cell
	if !row.First {
		return strings.Repeat(" ", cols) + body
	}
	num := fmt.Sprintf("%d   ", row.Line)
	pad := max(0, cols-utf8.RuneCountInString(num))
	return strings.Repeat(" ", pad) + num + body
}

// formatPrintLayout renders a layout as plain text with form feeds between
// pages, used by the non-Windows print fallback and the fallback preview.
func formatPrintLayout(layout printLayout) string {
	if len(layout.Pages) == 0 {
		return ""
	}
	pages := make([]string, len(layout.Pages))
	for i, rows := range layout.Pages {
		lines := make([]string, len(rows))
		for j, row := range rows {
			lines[j] = printRowText(row, layout)
		}
		pages[i] = strings.Join(lines, "\n")
	}
	return strings.Join(pages, "\n\f\n") + "\n"
}

// formatPrintJobText formats job using the deterministic 96-DPI Letter
// fallback used on platforms without native printing and for the text
// preview while GDI images are being rendered.
func formatPrintJobText(job printJob) string {
	m := syntheticPrintMetrics(job.FontPointSize)
	geom := letterPrintGeometry(job.Margins)
	layout, err := layoutPrintJobWithMetrics(job, geom, m)
	if err != nil {
		return ""
	}
	return formatPrintLayout(layout)
}
