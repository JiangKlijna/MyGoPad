//go:build windows

package app

import (
	"fmt"
	"image"
	"runtime"
	"syscall"
	"unsafe"
)

// Windows PageSetupDlgW, default printer paper lookup, and GDI page preview
// rendering to images. Preview pages use the same layout engine and font as
// printer output, rendered at 96 DPI onto a Letter/A4-sized white bitmap.

var (
	previewWinspool = syscall.NewLazyDLL("winspool.drv")

	procPageSetupDlgW      = printComdlg32.NewProc("PageSetupDlgW")
	procCreateDCW          = printGDI32.NewProc("CreateDCW")
	procCreateCompatibleDC = printGDI32.NewProc("CreateCompatibleDC")
	procCreateDIBSection   = printGDI32.NewProc("CreateDIBSection")
	procPatBlt             = printGDI32.NewProc("PatBlt")
	procGetDefaultPrinterW = previewWinspool.NewProc("GetDefaultPrinterW")
	procGetLocaleInfoW     = printKernel32.NewProc("GetLocaleInfoW")
)

// pageSetupDlgW mirrors PAGESETUPDLGW from commdlg.h.
type pageSetupPointW struct{ X, Y int32 }
type pageSetupRectW struct{ Left, Top, Right, Bottom int32 }
type pageSetupDlgW struct {
	lStructSize             uint32
	hwndOwner               uintptr
	hDevMode                uintptr
	hDevNames               uintptr
	Flags                   uint32
	ptPaperSize             pageSetupPointW
	rtMinMargin             pageSetupRectW
	rtMargin                pageSetupRectW
	hInstance               uintptr
	lCustData               uintptr
	lpfnPageSetupHook       uintptr
	lpfnPagePaintHook       uintptr
	lpPageSetupTemplateName uintptr
	hPageSetupTemplate      uintptr
}

const (
	psdMargins            = 0x00000002
	psdDisableOrientation = 0x00000100
	psdDisablePaper       = 0x00000200

	localeUserDefault = 0x0400
	localeIMeasure    = 0x000D

	previewWhiteness = 0x00FF0062 // PatBlt WHITENESS
	previewDIBRGB    = 0
)

// printUsesMetric reports whether the user's locale uses the metric system
// (LOCALE_IMEASURE == '0'), the same check BowPad's CmdPrint.cpp performs to
// interpret PageSetupDlg margins (2540 hundredths of a millimetre per inch)
// versus US units (1000 thousandths of an inch per inch).
func printUsesMetric() bool {
	buf := make([]uint16, 3)
	n, _, _ := procGetLocaleInfoW.Call(localeUserDefault, localeIMeasure, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return n >= 1 && buf[0] == '0'
}

// platformNativePageSetup opens the Windows PageSetupDlgW with BowPad's
// flags: margins enabled, paper and orientation disabled, and no unit flag so
// the dialog uses the locale's default units. The PageSetupDlg margin values
// are converted to and from the settings' canonical thousandths of an inch.
func platformNativePageSetup(owner uintptr, current pageMargins) (pageMargins, bool, error) {
	metric := printUsesMetric()
	toDialog := func(mils int) int32 {
		if mils < 0 {
			return 0
		}
		if metric {
			return int32(mulDivRound(mils, 2540, 1000))
		}
		return int32(mils)
	}
	fromDialog := func(v int32) int {
		if v < 0 {
			return 0
		}
		if metric {
			return mulDivRound(int(v), 1000, 2540)
		}
		return int(v)
	}
	dlg := pageSetupDlgW{
		lStructSize: uint32(unsafe.Sizeof(pageSetupDlgW{})),
		hwndOwner:   owner,
		Flags:       psdMargins | psdDisablePaper | psdDisableOrientation,
	}
	if current != (pageMargins{}) {
		dlg.rtMargin = pageSetupRectW{
			Left: toDialog(current.Left), Top: toDialog(current.Top),
			Right: toDialog(current.Right), Bottom: toDialog(current.Bottom),
		}
	}
	r, _, _ := procPageSetupDlgW.Call(uintptr(unsafe.Pointer(&dlg)))
	if r == 0 {
		code, _, _ := procCommDlgExtendedError.Call()
		globalFree(dlg.hDevMode)
		globalFree(dlg.hDevNames)
		if code == 0 {
			return pageMargins{}, false, nil // canceled
		}
		return pageMargins{}, false, fmt.Errorf("page setup dialog failed (error %#x)", code)
	}
	defer globalFree(dlg.hDevMode)
	defer globalFree(dlg.hDevNames)
	return pageMargins{
		Left: fromDialog(dlg.rtMargin.Left), Top: fromDialog(dlg.rtMargin.Top),
		Right: fromDialog(dlg.rtMargin.Right), Bottom: fromDialog(dlg.rtMargin.Bottom),
	}, true, nil
}

// platformDefaultPrinterInfo returns the default printer's name, physical
// paper size and unprintable margins by opening its device context (which
// reflects the printer's DEVMODE defaults).
func platformDefaultPrinterInfo() (printerPaper, error) {
	var size uint32
	procGetDefaultPrinterW.Call(0, uintptr(unsafe.Pointer(&size)))
	if size == 0 {
		return printerPaper{}, fmt.Errorf("no default printer is installed")
	}
	buf := make([]uint16, size)
	r, _, _ := procGetDefaultPrinterW.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r == 0 {
		return printerPaper{}, fmt.Errorf("no default printer is installed")
	}
	name := syscall.UTF16ToString(buf)
	driver, _ := syscall.UTF16PtrFromString("WINSPOOL")
	dev, _ := syscall.UTF16PtrFromString(name)
	dc, _, _ := procCreateDCW.Call(uintptr(unsafe.Pointer(driver)), uintptr(unsafe.Pointer(dev)), 0, 0)
	runtime.KeepAlive(driver)
	runtime.KeepAlive(dev)
	if dc == 0 {
		return printerPaper{}, fmt.Errorf("could not open printer %s", name)
	}
	defer procDeleteDC.Call(dc)
	dpiX, dpiY := getDeviceCaps(dc, printLogPixelsX), getDeviceCaps(dc, printLogPixelsY)
	if dpiX <= 0 {
		dpiX = 96
	}
	if dpiY <= 0 {
		dpiY = 96
	}
	physW, physH := getDeviceCaps(dc, printPhysicalW), getDeviceCaps(dc, printPhysicalH)
	horz, vert := getDeviceCaps(dc, printHorzRes), getDeviceCaps(dc, printVertRes)
	offX, offY := getDeviceCaps(dc, printPhysicalOffX), getDeviceCaps(dc, printPhysicalOffY)
	if physW <= 0 || physH <= 0 {
		physW, physH = horz, vert
	}
	p := printerPaper{Name: name}
	if physW > 0 && physH > 0 {
		p.Width = physW * 1000 / dpiX
		p.Height = physH * 1000 / dpiY
		p.Unprintable = pageMargins{
			Left:   offX * 1000 / dpiX,
			Top:    offY * 1000 / dpiY,
			Right:  max(0, physW-horz-offX) * 1000 / dpiX,
			Bottom: max(0, physH-vert-offY) * 1000 / dpiY,
		}
	} else {
		p.Width, p.Height = 8500, 11000
	}
	return p, nil
}

type previewBitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type previewBitmapInfo struct {
	bmiHeader previewBitmapInfoHeader
	bmiColors [1]uint32
}

// platformRenderPrintPreview draws job's pages onto 96-DPI white page images
// of paper's size. Layout uses the same BowPad/Scintilla rules and font as
// printing, with margins in thousandths of an inch and the paper's
// unprintable area taken into account. It returns nil when GDI rendering is
// unavailable or the document has no pages.
func platformRenderPrintPreview(job printJob, paper printerPaper, margins pageMargins) []image.Image {
	return platformRenderPrintPreviewAtDPI(job, paper, margins, 96)
}

// platformRenderPrintPreviewHighDPI renders the interactive preview at
// previewRenderDPI (192 DPI).
func platformRenderPrintPreviewHighDPI(job printJob, paper printerPaper, margins pageMargins) []image.Image {
	return platformRenderPrintPreviewAtDPI(job, paper, margins, previewRenderDPI)
}

func platformRenderPrintPreviewAtDPI(job printJob, paper printerPaper, margins pageMargins, dpi int) []image.Image {
	if job.Text == "" {
		return nil
	}
	if dpi <= 0 {
		dpi = 96
	}
	w, h := paper.Width*dpi/1000, paper.Height*dpi/1000
	if w < 200 || h < 200 {
		w, h = 816*dpi/96, 1056*dpi/96 // Letter at the requested DPI
	}
	offX := max(0, paper.Unprintable.Left*dpi/1000)
	offY := max(0, paper.Unprintable.Top*dpi/1000)
	offR := max(0, paper.Unprintable.Right*dpi/1000)
	offB := max(0, paper.Unprintable.Bottom*dpi/1000)
	horz, vert := w-offX-offR, h-offY-offB
	if horz < 60 || vert < 60 {
		offX, offY, horz, vert = 0, 0, w, h
	}
	geom := computePrintGeometry(dpi, dpi, w, h, offX, offY, horz, vert, margins)
	if geom.Right <= geom.Left || geom.Bottom <= geom.Top {
		return nil
	}

	fonts, err := newWinPrintFonts(job, dpi)
	if err != nil {
		return nil
	}
	defer fonts.Close()
	layout, err := layoutPrintJobWithMetrics(job, geom, fonts.metrics)
	if err != nil || len(layout.Pages) == 0 {
		return nil
	}
	out := make([]image.Image, 0, len(layout.Pages))
	for _, rows := range layout.Pages {
		img := renderPrintPageDIB(w, h, rows, layout, fonts, offX, offY)
		if img == nil {
			return nil
		}
		out = append(out, img)
	}
	return out
}

// renderPrintPageDIB draws one page's rows onto a white 32-bit top-down DIB
// and copies the pixels into an RGBA image. originX/originY are the physical
// offsets of the printable area inside the bitmap.
func renderPrintPageDIB(w, h int, rows []printRow, layout printLayout, fonts *winPrintFonts, originX, originY int) image.Image {
	dc, _, _ := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		return nil
	}
	bmi := previewBitmapInfo{bmiHeader: previewBitmapInfoHeader{
		biSize:        uint32(unsafe.Sizeof(previewBitmapInfoHeader{})),
		biWidth:       int32(w),
		biHeight:      int32(-h), // top-down
		biPlanes:      1,
		biBitCount:    32,
		biCompression: 0, // BI_RGB
	}}
	var bits unsafe.Pointer
	hbmp, _, _ := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bmi)), previewDIBRGB, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbmp == 0 || bits == nil {
		procDeleteDC.Call(dc)
		return nil
	}
	oldBmp, _, _ := procSelectObject.Call(dc, hbmp)
	if oldBmp == 0 || oldBmp == ^uintptr(0) {
		procDeleteObject.Call(hbmp)
		procDeleteDC.Call(dc)
		return nil
	}
	oldFont, _, _ := procSelectObject.Call(dc, fonts.base.hfont)
	if oldFont == 0 || oldFont == ^uintptr(0) {
		procSelectObject.Call(dc, oldBmp)
		procDeleteObject.Call(hbmp)
		procDeleteDC.Call(dc)
		return nil
	}
	procPatBlt.Call(dc, 0, 0, uintptr(w), uintptr(h), previewWhiteness)
	procSetTextAlign.Call(dc, winTABaseline)
	procSetBkMode.Call(dc, 1) // TRANSPARENT
	drawPrintPageRows(dc, rows, layout, originX, originY, fonts)

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	src := unsafe.Slice((*byte)(bits), w*h*4)
	for y := 0; y < h; y++ {
		so := y * w * 4
		do := y * img.Stride
		for x := 0; x < w; x++ {
			b, g, r := src[so], src[so+1], src[so+2]
			img.Pix[do] = r
			img.Pix[do+1] = g
			img.Pix[do+2] = b
			img.Pix[do+3] = 255
			so += 4
			do += 4
		}
	}
	procSelectObject.Call(dc, oldFont)
	procSelectObject.Call(dc, oldBmp)
	procDeleteObject.Call(hbmp)
	procDeleteDC.Call(dc)
	return img
}
