//go:build windows

package app

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/egoist/mygo/ui/editor"
)

// platformPrintFallback is used when no native printer dialog is available on
// Windows (for example tests or systems without comdlg32 printing): it writes
// the deterministic layout text for notepad.exe /p.
func platformPrintFallback(job printJob) (string, string) {
	return ".txt", formatPrintJobText(job)
}

// Native printing with the Windows extended print dialog (PrintDlgExW) and GDI.
// Pagination matches BowPad's Scintilla-based printing: the selected
// printer's HDC supplies the font metrics, printable area and physical
// margins, and each page is filled with wrapped display rows.

var (
	printComdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	printGDI32    = syscall.NewLazyDLL("gdi32.dll")
	printKernel32 = syscall.NewLazyDLL("kernel32.dll")
	printUser32   = syscall.NewLazyDLL("user32.dll")

	procPrintDlgExW           = printComdlg32.NewProc("PrintDlgExW")
	procCommDlgExtendedError  = printComdlg32.NewProc("CommDlgExtendedError")
	procGetDesktopWindow      = printUser32.NewProc("GetDesktopWindow")
	procCreateFontW           = printGDI32.NewProc("CreateFontW")
	procSelectObject          = printGDI32.NewProc("SelectObject")
	procDeleteObject          = printGDI32.NewProc("DeleteObject")
	procDeleteDC              = printGDI32.NewProc("DeleteDC")
	procSetBkMode             = printGDI32.NewProc("SetBkMode")
	procSetTextColor          = printGDI32.NewProc("SetTextColor")
	procSetTextAlign          = printGDI32.NewProc("SetTextAlign")
	procGetDeviceCaps         = printGDI32.NewProc("GetDeviceCaps")
	procGetTextMetricsW       = printGDI32.NewProc("GetTextMetricsW")
	procStartDocW             = printGDI32.NewProc("StartDocW")
	procStartPage             = printGDI32.NewProc("StartPage")
	procEndPage               = printGDI32.NewProc("EndPage")
	procEndDoc                = printGDI32.NewProc("EndDoc")
	procTextOutW              = printGDI32.NewProc("TextOutW")
	procGetTextExtentPoint32W = printGDI32.NewProc("GetTextExtentPoint32W")
	procGetStockObject        = printGDI32.NewProc("GetStockObject")
	procSetDCBrushColor       = printGDI32.NewProc("SetDCBrushColor")
	procGlobalFree            = printKernel32.NewProc("GlobalFree")
)

// printDlgExW mirrors PRINTDLGEXW from commdlg.h (the extended print dialog
// BowPad uses through PrintDlgExW). Go's field alignment inserts the same
// padding as the C struct: 136 bytes on 64-bit Windows, 84 on 32-bit.
type printDlgExW struct {
	lStructSize         uint32
	hwndOwner           uintptr
	hDevMode            uintptr
	hDevNames           uintptr
	hDC                 uintptr
	Flags               uint32
	Flags2              uint32
	ExclusionFlags      uint32
	nPageRanges         uint32
	nMaxPageRanges      uint32
	lpPageRanges        uintptr
	nMinPage            uint32
	nMaxPage            uint32
	nCopies             uint32
	hInstance           uintptr
	lpPrintTemplateName uintptr
	lpCallback          uintptr
	nPropertyPages      uint32
	lphPropertyPages    uintptr
	nStartPage          uint32
	dwResultAction      uint32
}

// docInfoW mirrors DOCINFOW from wingdi.h.
type docInfoW struct {
	cbSize       uint32
	lpszDocName  uintptr
	lpszOutput   uintptr
	lpszDatatype uintptr
	fwType       uint32
}

// textMetricW mirrors TEXTMETRICW from wingdi.h.
type textMetricW struct {
	Height, Ascent, Descent, InternalLeading, ExternalLeading int32
	AveCharWidth, MaxCharWidth, Weight, Overhang              int32
	DigitizedAspectX, DigitizedAspectY                        int32
	FirstChar, LastChar, DefaultChar, BreakChar               uint16
	Italic, Underlined, StruckOut, PitchAndFamily, CharSet    byte
}

type gdiSize struct{ cx, cy int32 }

const (
	printPDSelection                  = 0x00000001
	printPDNoSelection                = 0x00000004
	printPDNoPageNums                 = 0x00000008
	printPDReturnDC                   = 0x00000100
	printPDReturnDefault              = 0x00000400
	printPDUseDevModeCopiesAndCollate = 0x00040000
	printPDNoCurrentPage              = 0x00800000
	printPDAllPages                   = 0x00000000
	printStartPageGeneral             = 0xffffffff
	printPDResultPrint                = 1
	printHRESULTCancelled             = 0x800704c7

	printHorzRes      = 8
	printVertRes      = 10
	printLogPixelsX   = 88
	printLogPixelsY   = 90
	printPhysicalW    = 110
	printPhysicalH    = 111
	printPhysicalOffX = 112
	printPhysicalOffY = 113

	winTABaseline = 24         // TA_BASELINE from wingdi.h
	winDCBrush    = 18         // DC_BRUSH stock object
	winPatCopy    = 0x00F00021 // PATCOPY raster op
)

// platformNativePrinter returns the Windows native print implementation.
func platformNativePrinter() func(uintptr, printJob) (bool, error) {
	return nativePrintWindows
}

// platformNativeDefaultPrinter returns the Print Now implementation, which
// uses PD_RETURNDEFAULT exactly like BowPad's CCmdPrint::Print(false).
func platformNativeDefaultPrinter() func(uintptr, printJob) (bool, error) {
	return nativePrintDefaultWindows
}

func globalFree(h uintptr) {
	if h != 0 {
		procGlobalFree.Call(h)
	}
}

// nativePrintWindows shows the system print dialog and, when the user presses
// Print, draws job on the chosen printer's DC.
func nativePrintWindows(owner uintptr, job printJob) (bool, error) {
	return runWindowsPrintDialog(owner, job, false)
}

// nativePrintDefaultWindows prints to the default printer without a dialog.
func nativePrintDefaultWindows(owner uintptr, job printJob) (bool, error) {
	return runWindowsPrintDialog(owner, job, true)
}

// printDialogErrorText describes a PrintDlgExW failure HRESULT.
func printDialogErrorText(hr uint32) string {
	if hr == printHRESULTCancelled {
		return "print dialog was canceled"
	}
	return fmt.Sprintf("print dialog failed (HRESULT 0x%08X)", hr)
}

// runWindowsPrintDialog shows the extended Windows print dialog (PrintDlgExW)
// or uses PD_RETURNDEFAULT, with the same flags, page range and result-action
// checks as BowPad's CCmdPrint::Print.
func runWindowsPrintDialog(owner uintptr, job printJob, useDefault bool) (bool, error) {
	if owner == 0 {
		// PrintDlgExW with PD_RETURNDEFAULT fails with ERROR_INVALID_HANDLE when
		// hwndOwner is null; a valid owner (the app window, or the desktop as a
		// fallback) makes the default-printer query succeed.
		owner, _, _ = procGetDesktopWindow.Call()
	}
	dlg := printDlgExW{
		lStructSize: uint32(unsafe.Sizeof(printDlgExW{})),
		hwndOwner:   owner,
		nMinPage:    1,
		nMaxPage:    0xffff,
		nCopies:     1,
		nStartPage:  printStartPageGeneral,
	}
	dlg.Flags = uint32(printPDAllPages | printPDReturnDC | printPDUseDevModeCopiesAndCollate | printPDNoPageNums | printPDNoCurrentPage)
	if useDefault {
		dlg.Flags |= printPDReturnDefault
	} else if job.Selection {
		dlg.Flags |= printPDSelection
	} else {
		dlg.Flags |= printPDNoSelection
	}
	hr, _, _ := procPrintDlgExW.Call(uintptr(unsafe.Pointer(&dlg)))
	hr32 := uint32(hr)
	if hr32 != 0 {
		globalFree(dlg.hDevMode)
		globalFree(dlg.hDevNames)
		globalFree(dlg.lpPageRanges)
		if hr32 == printHRESULTCancelled {
			return false, nil // the user canceled
		}
		return false, fmt.Errorf("%s", printDialogErrorText(hr32))
	}
	if !useDefault && dlg.dwResultAction != printPDResultPrint {
		globalFree(dlg.hDevMode)
		globalFree(dlg.hDevNames)
		globalFree(dlg.lpPageRanges)
		return false, nil // canceled or closed without pressing Print
	}
	defer globalFree(dlg.hDevMode)
	defer globalFree(dlg.hDevNames)
	defer globalFree(dlg.lpPageRanges)
	hdc := dlg.hDC
	if hdc == 0 {
		return false, fmt.Errorf("print dialog did not return a printer device context")
	}
	defer procDeleteDC.Call(hdc)
	if err := drawPrintJobGDI(hdc, job); err != nil {
		return false, err
	}
	return true, nil
}

func getDeviceCaps(hdc uintptr, index int) int {
	r, _, _ := procGetDeviceCaps.Call(hdc, uintptr(index))
	return int(int32(r))
}

// createGDIFontStyle creates a GDI font with the given pixel height (negative
// lfHeight selects the character height), weight and italic/underline style.
func createGDIFontStyle(face string, height int, bold, italic, underline bool) uintptr {
	if height <= 0 {
		height = 1
	}
	name, err := syscall.UTF16PtrFromString(face)
	if err != nil {
		return 0
	}
	weight := uintptr(400)
	if bold {
		weight = 700
	}
	var italicFlag, underlineFlag uintptr
	if italic {
		italicFlag = 1
	}
	if underline {
		underlineFlag = 1
	}
	f, _, _ := procCreateFontW.Call(
		uintptr(int32(-height)), 0, 0, 0, weight,
		italicFlag, underlineFlag, 0,
		1,       // DEFAULT_CHARSET
		0, 0, 0, // default precision, clipping and quality
		0x31, // FIXED_PITCH | FF_MODERN
		uintptr(unsafe.Pointer(name)),
	)
	runtime.KeepAlive(name)
	return f
}

// measureTextWidth returns the width of s in the font selected in hdc.
func measureTextWidth(hdc uintptr, s string) int32 {
	u16, err := syscall.UTF16FromString(s)
	if err != nil || len(u16) <= 1 {
		return 0
	}
	var sz gdiSize
	ok, _, _ := procGetTextExtentPoint32W.Call(hdc, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), uintptr(unsafe.Pointer(&sz)))
	runtime.KeepAlive(u16)
	if ok == 0 {
		return 0
	}
	return sz.cx
}

// winFontSpec identifies one GDI font realization. Styles that resolve to the
// same spec share a font and its measurements.
type winFontSpec struct {
	family    string
	pointSize float64
	bold      bool
	italic    bool
	underline bool
}

// winPrintFontEntry owns one GDI font selected into its own measuring DC, so
// its width closures stay valid alongside the other style fonts.
type winPrintFontEntry struct {
	spec         winFontSpec
	hfont        uintptr
	dc           uintptr
	oldFont      uintptr
	styleMetrics printStyleMetrics
	cache        map[rune]int
}

func (e *winPrintFontEntry) measureText(s string) int {
	return int(measureTextWidth(e.dc, s))
}

func (e *winPrintFontEntry) runeWidth(r rune) int {
	if w, ok := e.cache[r]; ok {
		return w
	}
	w := e.measureText(string(r))
	if w < 0 {
		w = 0
	}
	e.cache[r] = w
	return w
}

func (e *winPrintFontEntry) Close() {
	if e == nil {
		return
	}
	if e.dc != 0 && e.oldFont != 0 {
		procSelectObject.Call(e.dc, e.oldFont)
	}
	if e.hfont != 0 {
		procDeleteObject.Call(e.hfont)
		e.hfont = 0
	}
	if e.dc != 0 {
		procDeleteDC.Call(e.dc)
		e.dc = 0
	}
}

func newWinPrintFontEntry(spec winFontSpec, dpiY int) (*winPrintFontEntry, error) {
	height := int(math.Round(spec.pointSize * float64(dpiY) / 72))
	if height < 1 {
		height = 1
	}
	candidates := []string{spec.family}
	if !strings.EqualFold(spec.family, "Consolas") {
		candidates = append(candidates, "Consolas")
	}
	if !strings.EqualFold(spec.family, "Courier New") {
		candidates = append(candidates, "Courier New")
	}
	var hfont uintptr
	for _, face := range candidates {
		if hfont = createGDIFontStyle(face, height, spec.bold, spec.italic, spec.underline); hfont != 0 {
			break
		}
	}
	if hfont == 0 {
		return nil, fmt.Errorf("could not create print font %q", spec.family)
	}
	dc, _, _ := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		procDeleteObject.Call(hfont)
		return nil, fmt.Errorf("could not create a measuring device context for print font %q", spec.family)
	}
	old, _, _ := procSelectObject.Call(dc, hfont)
	if old == 0 || old == ^uintptr(0) {
		procDeleteDC.Call(dc)
		procDeleteObject.Call(hfont)
		return nil, fmt.Errorf("could not select print font %q", spec.family)
	}
	e := &winPrintFontEntry{spec: spec, hfont: hfont, dc: dc, oldFont: old, cache: make(map[rune]int)}
	var tm textMetricW
	procGetTextMetricsW.Call(dc, uintptr(unsafe.Pointer(&tm)))
	ave := int(tm.AveCharWidth)
	if ave <= 0 {
		ave = e.measureText("M")
	}
	if ave <= 0 {
		ave = max(1, height*3/5)
	}
	lineH := int(tm.Height)
	if lineH <= 0 {
		lineH = int(tm.Ascent + tm.Descent)
	}
	if lineH <= 0 {
		lineH = height
	}
	ascent := int(tm.Ascent)
	if ascent <= 0 {
		ascent = lineH * 3 / 4
	}
	e.styleMetrics = printStyleMetrics{
		AveCharWidth: ave,
		Ascent:       ascent,
		LineHeight:   lineH,
		Measure:      e.measureText,
		RuneMeasure:  e.runeWidth,
	}
	return e, nil
}

// winPrintFonts realizes the base print font and every token style's font,
// sharing identical specs, and exposes the base plus per-token measurements
// as printMetrics. Token colors and attributes stay in styles.
type winPrintFonts struct {
	entries []*winPrintFontEntry
	bySpec  map[winFontSpec]*winPrintFontEntry
	kind    map[editor.TokenKind]*winPrintFontEntry
	base    *winPrintFontEntry
	styles  printStyleTable
	metrics printMetrics
}

func (f *winPrintFonts) Close() {
	if f == nil {
		return
	}
	for _, e := range f.entries {
		e.Close()
	}
	f.entries = nil
}

func (f *winPrintFonts) fontFor(kind editor.TokenKind) *winPrintFontEntry {
	if e, ok := f.kind[kind]; ok {
		return e
	}
	return f.base
}

func (f *winPrintFonts) StyleFor(kind editor.TokenKind) printStyle {
	return f.styles.StyleFor(kind)
}

// newWinPrintFonts realizes every token kind's font at dpiY using the job's
// base family/point size and style table, and reads the same measurements
// Scintilla's ViewStyle uses: TEXTMETRICW ascent/height/average width and
// GetTextExtentPoint32W widths.
func newWinPrintFonts(job printJob, dpiY int) (*winPrintFonts, error) {
	family := strings.TrimSpace(job.FontFamily)
	if family == "" {
		family = "Consolas"
	}
	pointSize := job.FontPointSize
	if pointSize <= 0 {
		pointSize = 11
	}
	if dpiY <= 0 {
		dpiY = 96
	}
	wf := &winPrintFonts{
		bySpec: make(map[winFontSpec]*winPrintFontEntry),
		kind:   make(map[editor.TokenKind]*winPrintFontEntry),
		styles: applyPrintBaseFontStyle(applyPrintLanguageStyles(job.Styles, job.Language, job.CustomStyle), job.FontBold, job.FontItalic),
	}
	getEntry := func(kind editor.TokenKind) (*winPrintFontEntry, error) {
		st := wf.styles.StyleFor(kind)
		spec := winFontSpec{
			family: family, pointSize: pointSize,
			bold: st.Bold, italic: st.Italic, underline: st.Underline,
		}
		if f := strings.TrimSpace(st.Font); f != "" {
			spec.family = f
		}
		if st.SizeScale > 0 && st.SizeScale != 1 {
			spec.pointSize = pointSize * st.SizeScale
			if spec.pointSize <= 0 {
				spec.pointSize = pointSize
			}
		}
		if e, ok := wf.bySpec[spec]; ok {
			return e, nil
		}
		e, err := newWinPrintFontEntry(spec, dpiY)
		if err != nil {
			return nil, err
		}
		wf.bySpec[spec] = e
		wf.entries = append(wf.entries, e)
		return e, nil
	}
	for _, k := range printTokenKinds {
		e, err := getEntry(k)
		if err != nil {
			wf.Close()
			return nil, err
		}
		wf.kind[k] = e
	}
	wf.base = wf.kind[editor.TokenText]
	bm := wf.base.styleMetrics
	space := wf.base.measureText(" ")
	if space <= 0 {
		space = bm.AveCharWidth
	}
	pm := printMetrics{
		Family:       family,
		PointSize:    pointSize,
		AveCharWidth: bm.AveCharWidth,
		SpaceWidth:   space,
		LineHeight:   bm.LineHeight,
		Ascent:       bm.Ascent,
		Measure:      wf.base.measureText,
		RuneMeasure:  wf.base.runeWidth,
	}
	for _, k := range printTokenKinds {
		if e := wf.kind[k]; e != wf.base {
			if pm.Styles == nil {
				pm.Styles = make(map[editor.TokenKind]printStyleMetrics)
			}
			pm.Styles[k] = e.styleMetrics
		}
	}
	wf.metrics = pm
	return wf, nil
}

// printDeviceGeometry reads the page geometry of a printer or memory DC.
func printDeviceGeometry(hdc uintptr, margins pageMargins) printPageGeometry {
	dpiX, dpiY := getDeviceCaps(hdc, printLogPixelsX), getDeviceCaps(hdc, printLogPixelsY)
	if dpiX <= 0 {
		dpiX = 96
	}
	if dpiY <= 0 {
		dpiY = 96
	}
	physW := getDeviceCaps(hdc, printPhysicalW)
	physH := getDeviceCaps(hdc, printPhysicalH)
	offX, offY := getDeviceCaps(hdc, printPhysicalOffX), getDeviceCaps(hdc, printPhysicalOffY)
	horz, vert := getDeviceCaps(hdc, printHorzRes), getDeviceCaps(hdc, printVertRes)
	if physW <= 0 || physH <= 0 {
		physW, physH = horz+max(0, offX), vert+max(0, offY)
	}
	return computePrintGeometry(dpiX, dpiY, physW, physH, offX, offY, horz, vert, margins)
}

// drawGDIString draws one UTF-16 string with TextOutW. The DC must have
// TA_BASELINE selected, so y is the text baseline.
func drawGDIString(hdc uintptr, x, y int, s string) {
	if s == "" {
		return
	}
	u16, err := syscall.UTF16FromString(s)
	if err != nil || len(u16) <= 1 {
		return
	}
	procTextOutW.Call(hdc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1))
	runtime.KeepAlive(u16)
}

// gdiColor converts an 0xRRGGBB style color to GDI's COLORREF (0x00BBGGRR).
func gdiColor(rgb uint32) uintptr {
	return uintptr((rgb&0xff)<<16 | (rgb & 0xff00) | (rgb>>16)&0xff)
}

// fillGDIRect fills a rectangle with a solid color using the DC_BRUSH stock
// object, preserving the DC's previous brush.
func fillGDIRect(hdc uintptr, x0, y0, x1, y1 int, rgb uint32) {
	if x1 <= x0 || y1 <= y0 {
		return
	}
	brush, _, _ := procGetStockObject.Call(winDCBrush)
	if brush == 0 {
		return
	}
	old, _, _ := procSelectObject.Call(hdc, brush)
	procSetDCBrushColor.Call(hdc, gdiColor(rgb))
	procPatBlt.Call(hdc, uintptr(x0), uintptr(y0), uintptr(x1-x0), uintptr(y1-y0), winPatCopy)
	if old != 0 && old != ^uintptr(0) {
		procSelectObject.Call(hdc, old)
	}
}

// advanceGDITextWithTabs returns the cursor after text, expanding tabs to the
// same tab stops drawGDITextWithTabs uses (without drawing).
func advanceGDITextWithTabs(lineStart, x int, text string, sm printStyleMetrics, tabWidth int) int {
	if tabWidth <= 0 {
		tabWidth = max(1, sm.AveCharWidth)
	}
	cursor := x
	rest := text
	for {
		idx := strings.IndexByte(rest, '\t')
		seg := rest
		if idx >= 0 {
			seg = rest[:idx]
		}
		if seg != "" {
			cursor += sm.textWidth(seg)
		}
		if idx < 0 {
			return cursor
		}
		cursor = lineStart + ((cursor-lineStart)/tabWidth+1)*tabWidth
		rest = rest[idx+1:]
	}
}

// drawGDITextWithTabs draws one style span, expanding tabs to the same tab
// stops printLinePositions used for wrapping. Scintilla does not pass tab
// characters to GDI. It returns the cursor after the span.
func drawGDITextWithTabs(hdc uintptr, lineStart, x, y int, text string, sm printStyleMetrics, tabWidth int) int {
	if tabWidth <= 0 {
		tabWidth = max(1, sm.AveCharWidth)
	}
	cursor := x
	rest := text
	for {
		idx := strings.IndexByte(rest, '\t')
		seg := rest
		if idx >= 0 {
			seg = rest[:idx]
		}
		if seg != "" {
			drawGDIString(hdc, cursor, y, seg)
			cursor += sm.textWidth(seg)
		}
		if idx < 0 {
			return cursor
		}
		cursor = lineStart + ((cursor-lineStart)/tabWidth+1)*tabWidth
		rest = rest[idx+1:]
	}
}

// drawPrintPageRows draws a page of rows on hdc. originX/originY locate the
// printable area origin: (0,0) for a printer DC, or the physical unprintable
// offset for a preview bitmap. Each syntax span selects its own style font and
// foreground color; line numbers use the base font and BowPad's gray.
func drawPrintPageRows(hdc uintptr, rows []printRow, layout printLayout, originX, originY int, fonts *winPrintFonts) {
	geom := layout.Geometry
	m := layout.Metrics
	textX := originX + geom.Left + layout.LineNumberWidth
	tabWidth := m.SpaceWidth * layout.TabSize
	if tabWidth <= 0 {
		tabWidth = max(1, m.runeWidth(' ')*layout.TabSize)
	}
	for i, row := range rows {
		yBaseline := originY + geom.Top + i*m.LineHeight + m.Ascent
		rowX := textX + row.Indent
		if layout.LineNumberWidth > 0 && row.First {
			num := fmt.Sprintf("%d   ", row.Line)
			x := originX + geom.Left + layout.LineNumberWidth - m.textWidth(num)
			procSelectObject.Call(hdc, fonts.base.hfont)
			procSetTextColor.Call(hdc, printLineNumberColor)
			drawGDIString(hdc, x, yBaseline, num)
		}
		if row.Text == "" {
			continue
		}
		spans := row.Spans
		if len(spans) == 0 {
			spans = []printSpan{{Kind: editor.TokenText, Text: row.Text}}
		}
		cursor := rowX
		for _, span := range spans {
			if span.Text == "" {
				continue
			}
			entry := fonts.fontFor(span.Kind)
			style := fonts.StyleFor(span.Kind)
			endX := advanceGDITextWithTabs(rowX, cursor, span.Text, entry.styleMetrics, tabWidth)
			bg, hasBg := style.Background, style.Background != 0 || style.HasBackground
			if span.HasBackground {
				bg, hasBg = span.Background, true
			}
			if hasBg {
				rowTop := originY + geom.Top + i*m.LineHeight
				fillGDIRect(hdc, cursor, rowTop, endX, rowTop+m.LineHeight, bg)
			}
			procSelectObject.Call(hdc, entry.hfont)
			procSetTextColor.Call(hdc, gdiColor(style.Color))
			cursor = drawGDITextWithTabs(hdc, rowX, cursor, yBaseline, span.Text, entry.styleMetrics, tabWidth)
		}
	}
}

// drawPrintJobGDI lays out job for hdc and prints it. The caller owns hdc.
func drawPrintJobGDI(hdc uintptr, job printJob) error {
	geom := printDeviceGeometry(hdc, job.Margins)
	fonts, err := newWinPrintFonts(job, geom.DPIy)
	if err != nil {
		return err
	}
	defer fonts.Close()
	// Keep the printer DC's original font to restore before fonts.Close deletes
	// the style fonts: a GDI font selected into a DC cannot be deleted.
	if origFont, _, _ := procSelectObject.Call(hdc, fonts.base.hfont); origFont != 0 && origFont != ^uintptr(0) {
		defer procSelectObject.Call(hdc, origFont)
	}
	layout, err := layoutPrintJobWithMetrics(job, geom, fonts.metrics)
	if err != nil {
		return err
	}
	title := job.Title
	if title == "" {
		title = "MyGoPad"
	}
	namePtr, _ := syscall.UTF16PtrFromString(title)
	doc := docInfoW{cbSize: uint32(unsafe.Sizeof(docInfoW{})), lpszDocName: uintptr(unsafe.Pointer(namePtr))}
	started, _, callErr := procStartDocW.Call(hdc, uintptr(unsafe.Pointer(&doc)))
	runtime.KeepAlive(namePtr)
	if int32(started) <= 0 {
		return fmt.Errorf("could not start the print job: %v", callErr)
	}
	docOpen := true
	defer func() {
		if docOpen {
			procEndDoc.Call(hdc)
		}
	}()
	for pi, rows := range layout.Pages {
		ok, _, err := procStartPage.Call(hdc)
		if int32(ok) <= 0 {
			return fmt.Errorf("could not start page %d: %v", pi+1, err)
		}
		// Reassert the DC state per page: printer drivers are allowed to reset
		// context state at page boundaries.
		procSetTextAlign.Call(hdc, winTABaseline)
		procSetBkMode.Call(hdc, 1) // TRANSPARENT
		drawPrintPageRows(hdc, rows, layout, 0, 0, fonts)
		ok, _, err = procEndPage.Call(hdc)
		if int32(ok) <= 0 {
			return fmt.Errorf("could not finish page %d: %v", pi+1, err)
		}
	}
	ok, _, err := procEndDoc.Call(hdc)
	docOpen = false
	if int32(ok) <= 0 {
		return fmt.Errorf("could not finish the print job: %v", err)
	}
	return nil
}
