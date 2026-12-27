//go:build windows

package app

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/ui/editor"
)

func TestWindowsNativePrintWiring(t *testing.T) {
	if platformNativePrinter() == nil {
		t.Fatal("Windows should provide the native print dialog")
	}
	if platformNativeDefaultPrinter() == nil {
		t.Fatal("Windows should provide the Print Now (default printer) path")
	}
	if got := printDialogErrorText(printHRESULTCancelled); !strings.Contains(got, "canceled") {
		t.Errorf("printDialogErrorText(cancelled) = %q, want a canceled message", got)
	}
	if got := printDialogErrorText(0x8007000e); !strings.Contains(got, "HRESULT 0x8007000E") {
		t.Errorf("printDialogErrorText(0x8007000E) = %q, want the HRESULT in the message", got)
	}
	// PRINTDLGEXW is 136 bytes on 64-bit Windows and 88 bytes on 32-bit
	// Windows; a mismatch would make PrintDlgExW reject lStructSize. Check
	// the offsets of padding-sensitive fields too.
	wantDlg, wantCopies, wantInstance, wantPropPages, wantLph, wantStart, wantResult := uintptr(84), uintptr(52), uintptr(56), uintptr(68), uintptr(72), uintptr(76), uintptr(80)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantDlg, wantCopies, wantInstance, wantPropPages, wantLph, wantStart, wantResult = 136, 80, 88, 112, 120, 128, 132
	}
	if got := unsafe.Sizeof(printDlgExW{}); got != wantDlg {
		t.Errorf("sizeof(printDlgExW) = %d, want %d", got, wantDlg)
	}
	for name, got := range map[string]uintptr{
		"nCopies":          unsafe.Offsetof(printDlgExW{}.nCopies),
		"hInstance":        unsafe.Offsetof(printDlgExW{}.hInstance),
		"nPropertyPages":   unsafe.Offsetof(printDlgExW{}.nPropertyPages),
		"lphPropertyPages": unsafe.Offsetof(printDlgExW{}.lphPropertyPages),
		"nStartPage":       unsafe.Offsetof(printDlgExW{}.nStartPage),
		"dwResultAction":   unsafe.Offsetof(printDlgExW{}.dwResultAction),
	} {
		want := map[string]uintptr{
			"nCopies": wantCopies, "hInstance": wantInstance, "nPropertyPages": wantPropPages,
			"lphPropertyPages": wantLph, "nStartPage": wantStart, "dwResultAction": wantResult,
		}[name]
		if got != want {
			t.Errorf("offsetof(printDlgExW.%s) = %d, want %d", name, got, want)
		}
	}
	// DOCINFOW is 40 bytes on 64-bit Windows and 20 bytes on 32-bit.
	wantDoc := uintptr(20)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantDoc = 40
	}
	if got := unsafe.Sizeof(docInfoW{}); got != wantDoc {
		t.Errorf("sizeof(docInfoW) = %d, want %d", got, wantDoc)
	}
	// PAGESETUPDLGW is 128 bytes on 64-bit Windows and 84 bytes on 32-bit.
	wantPS := uintptr(84)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantPS = 128
	}
	if got := unsafe.Sizeof(pageSetupDlgW{}); got != wantPS {
		t.Errorf("sizeof(pageSetupDlgW) = %d, want %d", got, wantPS)
	}
	// TEXTMETRICW is 60 bytes.
	if got := unsafe.Sizeof(textMetricW{}); got != 60 {
		t.Errorf("sizeof(textMetricW) = %d, want 60", got)
	}
	// The BowPad flag/result values used by PrintDlgExW.
	if printPDReturnDC != 0x100 || printPDReturnDefault != 0x400 ||
		printPDUseDevModeCopiesAndCollate != 0x40000 || printPDNoCurrentPage != 0x800000 ||
		printPDSelection != 1 || printPDNoSelection != 4 || printPDNoPageNums != 8 ||
		printPDAllPages != 0 || printStartPageGeneral != 0xffffffff || printPDResultPrint != 1 ||
		printHRESULTCancelled != 0x800704c7 {
		t.Errorf("PrintDlgEx flag/result constants changed")
	}
}

// gdiTestMetrics realizes the job's print fonts at 96 DPI and returns the same
// measurements the preview/printing code uses.
func gdiTestMetrics(t *testing.T, job printJob) (printMetrics, func()) {
	t.Helper()
	fonts, err := newWinPrintFonts(job, 96)
	if err != nil {
		t.Fatal(err)
	}
	return fonts.metrics, fonts.Close
}

func previewDarkPixels(img image.Image, x0, y0, x1, y1 int) int {
	b := img.Bounds()
	x0, y0 = max(x0, b.Min.X), max(y0, b.Min.Y)
	x1, y1 = min(x1, b.Max.X), min(y1, b.Max.Y)
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r < 0x8000 {
				n++
			}
		}
	}
	return n
}

func previewFirstDark(img image.Image) (int, int, bool) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r < 0x8000 {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

func previewJob(text string, cfg Settings) printJob {
	return printJob{
		Title: "note.txt", Text: text,
		Margins:     pageMargins{cfg.PrintPageMarginLeft, cfg.PrintPageMarginTop, cfg.PrintPageMarginRight, cfg.PrintPageMarginBottom},
		LineNumbers: cfg.LineNumbers, TabSize: cfg.TabSize,
		FontFamily: "Consolas", FontPointSize: 11,
	}
}

// TestWindowsGDIPrintPreview checks that the Windows preview uses real GDI
// font metrics, the BowPad margin arithmetic, wrapped line pagination and the
// optional gray line-number gutter.
func TestWindowsGDIPrintPreview(t *testing.T) {
	cfg := defaultSettings()
	paper := printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}
	job := previewJob("hello world\nsecond line\n", cfg)
	metrics, closeMetrics := gdiTestMetrics(t, job)
	defer closeMetrics()
	if metrics.LineHeight <= metrics.Ascent || metrics.Ascent <= 0 || metrics.AveCharWidth <= 0 {
		t.Fatalf("GDI metrics look wrong: %+v", metrics)
	}

	imgs := platformRenderPrintPreview(job, paper, job.Margins)
	if len(imgs) != 1 {
		t.Fatalf("preview pages = %d, want 1 for two short lines", len(imgs))
	}
	img := imgs[0]
	b := img.Bounds()
	wantW, wantH := 8500*96/1000, 11000*96/1000
	if b.Dx() != wantW || b.Dy() != wantH {
		t.Errorf("preview page size = %dx%d, want %dx%d", b.Dx(), b.Dy(), wantW, wantH)
	}
	if dark := previewDarkPixels(img, 0, 0, wantW, wantH); dark < 100 {
		t.Errorf("preview page has %d dark pixels, want rendered text", dark)
	}
	if r, _, _, _ := img.At(0, 0).RGBA(); r < 0xf000 {
		t.Errorf("preview page corner is not white: %v", r)
	}

	// Page breaks for a longer document must exactly match the engine fed
	// with the same GDI metrics and Letter geometry.
	var longText strings.Builder
	for i := 1; i <= 120; i++ {
		fmt.Fprintf(&longText, "line %03d with some words that wrap when the body is narrow enough\n", i)
	}
	longJob := previewJob(longText.String(), cfg)
	geom := computePrintGeometry(96, 96, wantW, wantH, 0, 0, wantW, wantH, longJob.Margins)
	layout, err := layoutPrintDocument(longJob.Text, geom, metrics, printOptions{
		LineNumbers: longJob.LineNumbers, TabSize: longJob.TabSize,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Pages) < 2 {
		t.Fatalf("long preview layout has %d pages, want multiple pages", len(layout.Pages))
	}
	longImgs := platformRenderPrintPreview(longJob, paper, longJob.Margins)
	if len(longImgs) != len(layout.Pages) {
		t.Fatalf("preview pages = %d, want %d from the shared layout engine", len(longImgs), len(layout.Pages))
	}
	// The first page is full: text continues at the top of page 2.
	if dark := previewDarkPixels(longImgs[1], 0, 0, wantW, 80); dark != 0 {
		t.Errorf("page 2 has %d dark pixels above the top margin; continuation must start at the margin", dark)
	}
	if dark := previewDarkPixels(longImgs[1], geom.Left, geom.Top, geom.Right, geom.Bottom); dark < 100 {
		t.Errorf("page 2 has only %d dark pixels in the body, want continued text", dark)
	}

	if got := platformRenderPrintPreview(printJob{}, paper, pageMargins{}); got != nil {
		t.Errorf("empty job preview = %v, want nil", got)
	}
	if got := platformRenderPrintPreview(previewJob("", cfg), paper, job.Margins); got != nil {
		t.Errorf("empty text preview = %v, want nil", got)
	}
}

// TestWindowsHighDPIPrintPreview checks the interactive 192-DPI preview path:
// bitmap dimensions scale with previewRenderDPI, GDI fonts are realized at the
// same DPI, margins map to 192 pixels per inch and empty jobs still return nil.
func TestWindowsHighDPIPrintPreview(t *testing.T) {
	if previewRenderDPI != 192 {
		t.Fatalf("previewRenderDPI = %d, want 192", previewRenderDPI)
	}
	cfg := defaultSettings()
	paper := printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}
	job := previewJob("hello high dpi\nsecond line\n", cfg)
	imgs := platformRenderPrintPreviewHighDPI(job, paper, pageMargins{1000, 1000, 1000, 1000})
	if len(imgs) != 1 {
		t.Fatalf("high-DPI preview pages = %d, want 1", len(imgs))
	}
	img := imgs[0]
	b := img.Bounds()
	wantW, wantH := 8500*previewRenderDPI/1000, 11000*previewRenderDPI/1000
	if b.Dx() != wantW || b.Dy() != wantH {
		t.Errorf("high-DPI preview size = %dx%d, want %dx%d", b.Dx(), b.Dy(), wantW, wantH)
	}
	if dark := previewDarkPixels(img, 0, 0, wantW, wantH); dark < 400 {
		t.Errorf("high-DPI preview has %d dark pixels, want rendered text", dark)
	}
	x, y, ok := previewFirstDark(img)
	if !ok {
		t.Fatal("high-DPI preview has no dark text pixels")
	}
	if x < previewRenderDPI || y < previewRenderDPI {
		t.Errorf("first dark pixel at (%d,%d), want inside 1-inch margins (>=192,>=192)", x, y)
	}
	fonts, err := newWinPrintFonts(job, previewRenderDPI)
	if err != nil {
		t.Fatal(err)
	}
	defer fonts.Close()
	if y >= previewRenderDPI+fonts.metrics.Ascent {
		t.Errorf("first dark pixel y=%d, want above first baseline %d+%d (TA_BASELINE)", y, previewRenderDPI, fonts.metrics.Ascent)
	}
	if got := platformRenderPrintPreviewHighDPI(printJob{}, paper, pageMargins{}); got != nil {
		t.Errorf("empty high-DPI preview = %v, want nil", got)
	}
}

// TestWindowsPreviewBowPadMarginsAndLineNumbers verifies the visible effects
// of BowPad's margin clamping and line-number column: default one-inch
// margins, all-zero margins using the physical page, and right-justified
// numbers only when line numbers are enabled.
func TestWindowsPreviewBowPadMarginsAndLineNumbers(t *testing.T) {
	cfg := defaultSettings()
	baseJob := previewJob("hello\n", cfg)
	baseJob.LineNumbers = false
	metrics, closeMetrics := gdiTestMetrics(t, baseJob)
	defer closeMetrics()
	paper := printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}

	const dpi = 96
	// 1000-mil default margins at 96 DPI = 96 pixels.
	imgs := platformRenderPrintPreview(baseJob, paper, pageMargins{1000, 1000, 1000, 1000})
	if len(imgs) != 1 {
		t.Fatalf("default-margin preview pages = %d, want 1", len(imgs))
	}
	x, y, ok := previewFirstDark(imgs[0])
	if !ok {
		t.Fatal("default-margin preview has no text")
	}
	if x < 96 || y < 96 {
		t.Errorf("first dark pixel at (%d,%d), want inside 1-inch margins (>=96,>=96)", x, y)
	}
	// Glyphs sit on the baseline at body top + font ascent, as Scintilla's
	// ExtTextOut drawing does with TA_BASELINE; an ascent of extra offset
	// would mean TA_TOP was used instead.
	if y >= 96+metrics.Ascent {
		t.Errorf("first dark pixel y=%d, want above the first baseline %d+%d=%d (TA_BASELINE)", y, 96, metrics.Ascent, 96+metrics.Ascent)
	}

	// 2000-mil margins put the text beyond 192 pixels on both axes.
	imgs = platformRenderPrintPreview(baseJob, paper, pageMargins{2000, 2000, 2000, 2000})
	if len(imgs) != 1 {
		t.Fatalf("2-inch-margin preview pages = %d, want 1", len(imgs))
	}
	x, y, ok = previewFirstDark(imgs[0])
	if !ok || x < 192 || y < 192 {
		t.Errorf("first dark pixel at (%d,%d) ok=%v, want inside 2-inch margins (>=192,>=192)", x, y, ok)
	}

	// All-zero margins mean "physical margins only" (here the page has no
	// unprintable area), so text starts near the paper corner, not at 96px.
	imgs = platformRenderPrintPreview(baseJob, paper, pageMargins{})
	x, y, ok = previewFirstDark(imgs[0])
	if !ok || x >= 96 || y >= 96 {
		t.Errorf("zero-margin first dark pixel at (%d,%d) ok=%v, want near the page origin", x, y, ok)
	}

	// Printer unprintable margins clamp small Page Setup margins: with an
	// unprintable left/top border of 500 mils, a 500-mil setup margin leaves
	// the body at the printable origin (48px in the bitmap).
	unprintablePaper := paper
	unprintablePaper.Unprintable = pageMargins{500, 500, 500, 500}
	imgs = platformRenderPrintPreview(baseJob, unprintablePaper, pageMargins{500, 500, 500, 500})
	x, y, ok = previewFirstDark(imgs[0])
	if !ok || x < 48 || x >= 96 || y < 48 || y >= 96 {
		t.Errorf("clamped-margin first dark pixel at (%d,%d) ok=%v, want at the 48px printable origin", x, y, ok)
	}

	// Line numbers: the column is measured from "99999   " (8 cells) and
	// numbers are right-justified inside it on the first row of each document
	// line. With numbers off, the body starts directly at geom.Left.
	lnWidth := metrics.textWidth(printLineNumberTemplate)
	if lnWidth <= 0 {
		t.Fatalf("measured line-number column width = %d", lnWidth)
	}
	geom := computePrintGeometry(96, 96, 816, 1056, 0, 0, 816, 1056, pageMargins{1000, 1000, 1000, 1000})
	textLeft := geom.Left + lnWidth
	numWidth := metrics.textWidth("1   ")

	noNumsJob := baseJob
	noNumsImgs := platformRenderPrintPreview(noNumsJob, paper, noNumsJob.Margins)
	noNums := noNumsImgs[0]
	// Without line numbers there is no gutter: the body starts at geom.Left.
	if x, _, ok := previewFirstDark(noNums); !ok || x < geom.Left || x >= textLeft {
		t.Errorf("line numbers disabled: first dark pixel x=%d ok=%v, want body text starting at geom.Left=%d", x, ok, geom.Left)
	}

	withNumsJob := baseJob
	withNumsJob.LineNumbers = true
	withNumsImgs := platformRenderPrintPreview(withNumsJob, paper, withNumsJob.Margins)
	withNums := withNumsImgs[0]
	if dark := previewDarkPixels(withNums, geom.Left, geom.Top, textLeft, geom.Top+metrics.LineHeight); dark == 0 {
		t.Errorf("line numbers enabled: no ink in the gutter column")
	}
	if x, _, ok := previewFirstDark(withNums); !ok || x < textLeft-numWidth || x >= textLeft {
		t.Errorf("line number starts at x=%d ok=%v, want right-justified in [%d,%d)", x, ok, textLeft-numWidth, textLeft)
	}
	// The body text must still begin at the right edge of the line-number
	// column: some ink exists at or after textLeft.
	if dark := previewDarkPixels(withNums, textLeft, geom.Top, geom.Right, geom.Top+metrics.LineHeight); dark == 0 {
		t.Errorf("line numbers enabled: no body text ink at or after x=%d", textLeft)
	}

	// Tabs advance to the configured tab stops and never reach GDI as raw
	// tab characters: the glyph after a tab is drawn further right.
	tabJob := baseJob
	tabJob.Text = "a\tb\n"
	tabJob.TabSize = 4
	tabImgs := platformRenderPrintPreview(tabJob, paper, tabJob.Margins)
	if len(tabImgs) != 1 {
		t.Fatalf("tab preview pages = %d, want 1", len(tabImgs))
	}
	if x, _, ok := previewFirstDark(tabImgs[0]); !ok || x < 96 {
		t.Errorf("tabbed line first dark x=%d ok=%v", x, ok)
	}
	tabStopX := 96 + 4*metrics.SpaceWidth
	if dark := previewDarkPixels(tabImgs[0], 96+metrics.AveCharWidth, 96, tabStopX, 96+metrics.LineHeight); dark != 0 {
		t.Errorf("tabbed line has %d dark pixels between 'a' and the first tab stop; tab was not expanded", dark)
	}
	if dark := previewDarkPixels(tabImgs[0], tabStopX, 96, tabStopX+metrics.AveCharWidth+2, 96+metrics.LineHeight); dark == 0 {
		t.Errorf("tabbed line has no ink at the first tab stop x=%d", tabStopX)
	}
}

// TestWindowsStyledPrintPreview checks styled GDI rendering: token colors from
// the style table and per-token fonts (bold, italic, family override and size
// scale) realized by newWinPrintFonts and selected per span.
func TestWindowsStyledPrintPreview(t *testing.T) {
	cfg := defaultSettings()
	paper := printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}
	job := previewJob("aaaaBBBB\n", cfg)
	job.LineNumbers = false
	job.Styles = printStyleTable{
		editor.TokenKeyword: {Color: 0xff0000, Bold: true},
		editor.TokenComment: {Color: 0x0000ff, Italic: true},
		editor.TokenText:    {Color: 0x008000},
	}
	job.Language = tokenByFirstN(4, editor.TokenKeyword, editor.TokenComment)

	imgs := platformRenderPrintPreview(job, paper, job.Margins)
	if len(imgs) != 1 {
		t.Fatalf("styled preview pages = %d, want 1", len(imgs))
	}
	img := imgs[0]
	b := img.Bounds()
	red, blue := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r16, g16, b16, _ := img.At(x, y).RGBA()
			r, g, bl := int(r16>>8), int(g16>>8), int(b16>>8)
			if r > g+60 && r > bl+60 {
				red++
			}
			if bl > r+60 && bl > g+60 {
				blue++
			}
		}
	}
	if red < 10 || blue < 10 {
		t.Errorf("styled preview dominant pixels: red=%d blue=%d, want both keyword and comment ink colored", red, blue)
	}

	// The style table realizes distinct bold/italic fonts and shares the base
	// font for unstyled kinds.
	fonts, err := newWinPrintFonts(job, 96)
	if err != nil {
		t.Fatal(err)
	}
	defer fonts.Close()
	kw := fonts.fontFor(editor.TokenKeyword)
	cm := fonts.fontFor(editor.TokenComment)
	if kw == fonts.base || !kw.spec.bold || kw.spec.italic || kw.spec.underline {
		t.Errorf("keyword font spec = %+v, want distinct bold-only font", kw.spec)
	}
	if cm == fonts.base || !cm.spec.italic || cm.spec.bold {
		t.Errorf("comment font spec = %+v, want distinct italic-only font", cm.spec)
	}
	if kw == cm {
		t.Errorf("keyword and comment share a font entry; bold and italic must differ")
	}
	if fonts.fontFor(editor.TokenText) != fonts.base {
		t.Errorf("TokenText should use the base font")
	}

	// Font family and SizeScale overrides create their own font; the scaled
	// style's larger metrics feed printMetrics.Styles and the global row height.
	mod := job
	mod.Styles = printStyleTable{
		editor.TokenKeyword: {Font: "Courier New", SizeScale: 2, Bold: true, Italic: true, Underline: true},
	}
	mf, err := newWinPrintFonts(mod, 96)
	if err != nil {
		t.Fatal(err)
	}
	defer mf.Close()
	k := mf.fontFor(editor.TokenKeyword)
	if k == mf.base || k.spec.family != "Courier New" || k.spec.pointSize != 22 ||
		!k.spec.bold || !k.spec.italic || !k.spec.underline {
		t.Errorf("overridden keyword font spec = %+v, want Courier New 22pt bold italic underline", k.spec)
	}
	if _, ok := mf.metrics.Styles[editor.TokenKeyword]; !ok {
		t.Fatalf("scaled keyword style missing from printMetrics.Styles")
	}
	if k.styleMetrics.LineHeight <= mf.base.styleMetrics.LineHeight {
		t.Errorf("scaled keyword line height %d <= base %d, want larger", k.styleMetrics.LineHeight, mf.base.styleMetrics.LineHeight)
	}
	geom := computePrintGeometry(96, 96, 816, 1056, 0, 0, 816, 1056, mod.Margins)
	layout, err := layoutPrintJobWithMetrics(mod, geom, mf.metrics)
	if err != nil {
		t.Fatal(err)
	}
	if layout.Metrics.LineHeight < k.styleMetrics.LineHeight || layout.Metrics.LineHeight <= mf.base.styleMetrics.LineHeight {
		t.Errorf("layout global line height = %d, want at least scaled style %d (base %d)",
			layout.Metrics.LineHeight, k.styleMetrics.LineHeight, mf.base.styleMetrics.LineHeight)
	}
}

// TestWindowsCustomStyleAttributesToPrintFonts checks the persisted custom
// token attributes (Style Configurator/Settings) reach the print font table
// and preview colors: keyword becomes red bold italic underlined Courier New
// at 2x size, keyword becomes italic etc. through printStylesForSettings.
func TestWindowsCustomStyleAttributesToPrintFonts(t *testing.T) {
	cfg := defaultSettings()
	cfg.CustomStyle = true
	cfg.StyleColors.Keyword = "#ff0000"
	cfg.StyleColors.Attributes = map[string]TokenStyleSettings{
		"keyword": {Bold: true, Italic: true, Underline: true, Font: "Courier New", SizeScale: 2, Background: "#ffff00"},
	}
	styles := printStylesForSettings(cfg)
	paper := printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}
	job := previewJob("package main\n", cfg)
	job.Styles = styles
	job.Language = editor.LanguageFor("main.go")

	fonts, err := newWinPrintFonts(job, 96)
	if err != nil {
		t.Fatal(err)
	}
	defer fonts.Close()
	kw := fonts.fontFor(editor.TokenKeyword)
	if kw == fonts.base || !kw.spec.bold || !kw.spec.italic || !kw.spec.underline ||
		kw.spec.family != "Courier New" || kw.spec.pointSize != 22 {
		t.Errorf("keyword font spec = %+v, want distinct Courier New 22pt bold italic underline", kw.spec)
	}
	if got := fonts.StyleFor(editor.TokenKeyword).Color; got != 0xff0000 {
		t.Errorf("keyword print color = #%06x, want #ff0000", got)
	}
	if got := fonts.StyleFor(editor.TokenKeyword).Background; got != 0xffff00 {
		t.Errorf("keyword print background = #%06x, want #ffff00", got)
	}
	geom := computePrintGeometry(96, 96, 816, 1056, 0, 0, 816, 1056, job.Margins)
	layout, err := layoutPrintJobWithMetrics(job, geom, fonts.metrics)
	if err != nil {
		t.Fatal(err)
	}
	if layout.Metrics.LineHeight <= fonts.base.styleMetrics.LineHeight {
		t.Errorf("layout line height %d did not grow for the 2x keyword style (base %d)",
			layout.Metrics.LineHeight, fonts.base.styleMetrics.LineHeight)
	}

	imgs := platformRenderPrintPreview(job, paper, job.Margins)
	if len(imgs) == 0 {
		t.Fatal("styled custom preview returned no pages")
	}
	red, yellow := 0, 0
	img := imgs[0]
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r16, g16, b16, _ := img.At(x, y).RGBA()
			r, g, bl := int(r16>>8), int(g16>>8), int(b16>>8)
			if r > g+60 && r > bl+60 {
				red++
			}
			if r > 200 && g > 200 && bl < 80 {
				yellow++
			}
		}
	}
	if red < 10 {
		t.Errorf("custom styled preview has %d red-dominant pixels, want keyword ink in #ff0000", red)
	}
	if yellow < 200 {
		t.Errorf("custom styled preview has %d yellow background pixels, want keyword background fill #ffff00", yellow)
	}
}

// TestWindowsEscSeqPrintPreview checks the EscSeq full-grid rendering in GDI:
// a per-span blue background override (SGR 44) and bold yellow foreground
// (SGR 33 + 1) are painted by the Windows print preview.
func TestWindowsEscSeqPrintPreview(t *testing.T) {
	cfg := defaultSettings()
	paper := printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}
	job := previewJob("\x1b[44;33;1mAA\x1b[0m\n", cfg)
	job.LineNumbers = false
	job.Language = languageForFile("x.esc", "")
	if job.Language == nil || job.Language.Name != "EscSeq" {
		t.Fatalf("EscSeq language lookup = %v", job.Language)
	}
	job.Styles = printStylesForSettings(cfg)
	imgs := platformRenderPrintPreview(job, paper, job.Margins)
	if len(imgs) != 1 {
		t.Fatalf("EscSeq preview pages = %d, want 1", len(imgs))
	}
	img := imgs[0]
	b := img.Bounds()
	blue, yellow := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r16, g16, b16, _ := img.At(x, y).RGBA()
			r, g, bl := int(r16>>8), int(g16>>8), int(b16>>8)
			if bl > r+80 && bl > g+80 {
				blue++
			}
			if r > 200 && g > 200 && bl < 100 {
				yellow++
			}
		}
	}
	if blue < 200 {
		t.Errorf("EscSeq preview has %d blue background pixels, want per-span #0000ff fill", blue)
	}
	if yellow < 10 {
		t.Errorf("EscSeq preview has %d yellow ink pixels, want bold yellow foreground", yellow)
	}
}

// TestWindowsDiffBackgroundPrintPreview checks BowPad's SCLEX_DIFF literal
// backgrounds (#80FF80 added, #FF8080 deleted) are applied by the styled print
// layer and painted as span background rectangles in the GDI preview.
func TestWindowsDiffBackgroundPrintPreview(t *testing.T) {
	cfg := defaultSettings()
	paper := printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}
	job := previewJob("+added line\n-removed line\n", cfg)
	job.LineNumbers = false
	job.Language = editor.LanguageFor("x.diff")
	if job.Language == nil {
		t.Fatal("Diff language not found")
	}
	job.Styles = printStylesForSettings(cfg)

	imgs := platformRenderPrintPreview(job, paper, job.Margins)
	if len(imgs) != 1 {
		t.Fatalf("diff preview pages = %d, want 1", len(imgs))
	}
	img := imgs[0]
	b := img.Bounds()
	green, red := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r16, g16, b16, _ := img.At(x, y).RGBA()
			r, g, bl := int(r16>>8), int(g16>>8), int(b16>>8)
			if g > r+60 && g > bl+60 && r > 60 {
				green++
			}
			if r > g+60 && r > bl+60 && g > 60 {
				red++
			}
		}
	}
	if green < 500 || red < 500 {
		t.Errorf("diff preview background pixels: added green=%d deleted red=%d, want both background rectangles painted", green, red)
	}
}

func TestWindowsDefaultPrinterInfo(t *testing.T) {
	p, err := platformDefaultPrinterInfo()
	if err != nil {
		if !strings.Contains(err.Error(), "no default printer") && !strings.Contains(err.Error(), "could not open printer") {
			t.Errorf("unexpected default printer error: %v", err)
		}
		return
	}
	if p.Name == "" || p.Width <= 0 || p.Height <= 0 {
		t.Errorf("default printer info = %+v", p)
	}
	if p.Unprintable.Left < 0 || p.Unprintable.Top < 0 || p.Unprintable.Right < 0 || p.Unprintable.Bottom < 0 {
		t.Errorf("default printer has negative unprintable margins: %+v", p.Unprintable)
	}
}
