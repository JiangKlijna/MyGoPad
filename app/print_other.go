//go:build !windows

package app

import (
	"errors"
	"image"
)

// platformPrintFallback generates DSC PostScript for lp on non-Windows
// platforms, preserving colors, font variants, token backgrounds, line
// numbers and pagination from the shared layout engine.
func platformPrintFallback(job printJob) (string, string) {
	return ".ps", formatPrintJobPostScript(job)
}

// platformNativePrinter returns nil on platforms without a native print
// dialog; printing then falls back to the platform print command.
func platformNativePrinter() func(uintptr, printJob) (bool, error) {
	return nil
}

// platformNativeDefaultPrinter is only available on Windows.
func platformNativeDefaultPrinter() func(uintptr, printJob) (bool, error) {
	return nil
}

// platformNativePageSetup reports that the native page setup dialog is only
// available on Windows.
func platformNativePageSetup(owner uintptr, current pageMargins) (pageMargins, bool, error) {
	return pageMargins{}, false, errors.New("system page setup is only available on Windows")
}

// platformDefaultPrinterInfo reports that default printer lookup is only
// available on Windows.
func platformDefaultPrinterInfo() (printerPaper, error) {
	return printerPaper{}, errors.New("printer information is only available on Windows")
}

// platformRenderPrintPreview renders the print preview in pure Go on
// platforms without GDI (shared layout, margins, line numbers, syntax colours
// and token/span backgrounds with the built-in bitmap font).
func platformRenderPrintPreview(job printJob, paper printerPaper, margins pageMargins) []image.Image {
	return renderPrintPreviewPureGo(job, paper, margins, 96)
}

// platformRenderPrintPreviewHighDPI renders the 192-DPI pure-Go preview.
func platformRenderPrintPreviewHighDPI(job printJob, paper printerPaper, margins pageMargins) []image.Image {
	return renderPrintPreviewPureGo(job, paper, margins, previewRenderDPI)
}
