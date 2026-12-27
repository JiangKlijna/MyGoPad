package app

import (
	"fmt"
	"os"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// printJob is a document ready to be laid out for a printer. Pagination is
// deliberately not fixed here: like BowPad, the selected printer's HDC
// determines the font metrics, printable area and margins, and therefore the
// page breaks.
//
// Text is always the full document buffer. When Selection is true,
// SelectionStart and SelectionEnd are the selection's byte offsets in that
// LF-normalized buffer; layoutPrintRange then reproduces Scintilla's
// selection printing (display rows containing the selection, with the
// original document line numbers), just as BowPad passes the selection range
// as chrg.cpMin/cpMax to FormatRangeFull.
type printJob struct {
	Title            string
	Text             string
	Selection        bool
	SelectionStart   int
	SelectionEnd     int
	Margins          pageMargins // thousandths of an inch; zero = physical margins only
	LineNumbers      bool
	TabSize          int
	FontFamily       string
	FontPointSize    float64
	Language         *editor.Language // nil = plain text
	Styles           printStyleTable  // token colors, backgrounds and font attributes
	CustomStyle      bool             // user custom styles override configurable token kinds
	FontBold         bool             // base font is bold (applies to every token style)
	FontItalic       bool             // base font is italic (applies to every token style)
	WrapIndent       bool             // indent wrapped continuation rows
	WrapIndentDeeper bool             // use MyGo WrapIndentDeeper (leading spaces + TabSize)
}

// printSelectionRange returns the primary selection's byte range in the
// document buffer (start <= end), or ok=false when the selection is empty.
func printSelectionRange(d *Document) (start, end int, ok bool) {
	sel := d.St.Selection()
	start, end = sel.Anchor, sel.Head
	if start > end {
		start, end = end, start
	}
	return start, end, start != end
}

// buildPrintJob captures the active document text and print settings. A
// selection range, when any, is applied by the caller from the editor
// selection.
func buildPrintJob(title, text string, cfg Settings) printJob {
	family, size := printFontForSettings(cfg)
	return printJob{
		Title: title,
		Text:  text,
		Margins: pageMargins{
			Left: cfg.PrintPageMarginLeft, Top: cfg.PrintPageMarginTop,
			Right: cfg.PrintPageMarginRight, Bottom: cfg.PrintPageMarginBottom,
		},
		LineNumbers:      cfg.LineNumbers,
		TabSize:          cfg.TabSize,
		FontFamily:       family,
		FontPointSize:    size,
		Styles:           printStylesForSettings(cfg),
		CustomStyle:      cfg.CustomStyle,
		FontBold:         cfg.FontBold,
		FontItalic:       cfg.FontItalic,
		WrapIndent:       cfg.WrapIndent,
		WrapIndentDeeper: cfg.WrapIndentDeeper,
	}
}

// effectivePrintMargins returns the physical margins BowPad actually uses on
// paper: the printer's unprintable margins when no Page Setup margins are
// set, otherwise the per-side maximum of those unprintable margins and the
// configured margins.
func effectivePrintMargins(paper printerPaper, m pageMargins) pageMargins {
	if m == (pageMargins{}) {
		return paper.Unprintable
	}
	return pageMargins{
		Left:   max(m.Left, paper.Unprintable.Left),
		Top:    max(m.Top, paper.Unprintable.Top),
		Right:  max(m.Right, paper.Unprintable.Right),
		Bottom: max(m.Bottom, paper.Unprintable.Bottom),
	}
}

// openNativePageSetup shows the platform's page setup dialog and stores the
// physical margins it returns. On Windows this is the native PageSetupDlgW;
// on other platforms the dialog is unavailable.
func (a *App) openNativePageSetup(done func(pageMargins)) {
	native := a.nativePageSetup
	if native == nil {
		a.toast("System page setup is only available on Windows")
		return
	}
	owner := uintptr(0)
	if a.win != nil {
		owner = a.win.NativeHandle()
	}
	cur := pageMargins{
		Left: a.cfg.PrintPageMarginLeft, Top: a.cfg.PrintPageMarginTop,
		Right: a.cfg.PrintPageMarginRight, Bottom: a.cfg.PrintPageMarginBottom,
	}
	a.runAsync(func() {
		m, ok, err := native(owner, cur)
		if err != nil {
			a.uiDo(func() { a.reportError("Page Setup", err) })
			return
		}
		if !ok {
			return
		}
		a.uiDo(func() {
			next := a.cfg
			next.PrintPageMarginLeft = m.Left
			next.PrintPageMarginTop = m.Top
			next.PrintPageMarginRight = m.Right
			next.PrintPageMarginBottom = m.Bottom
			a.setSettings(next)
			if done != nil {
				done(m)
			}
			a.toast("Printer page margins updated")
		})
	})
}

// openPageSetup opens the system Page Setup dialog directly, like BowPad's
// cmdPageSetup. BowPad only exposes margins, paper size and orientation there;
// paper and orientation are disabled with the same flags BowPad uses.
func (a *App) openPageSetup() {
	a.openNativePageSetup(nil)
}

// openPrintPreview shows the print preview of the active document. On
// Windows the pages are rendered with the same layout engine and default
// printer paper/margins used for printing, so the preview matches the
// printed output; when GDI output is unavailable the dialog shows the text
// fallback.
func (a *App) openPrintPreview() {
	d := a.activeDoc()
	if d == nil {
		return
	}
	cfg := a.cfg
	name := d.displayName()
	job := buildPrintJob(name, d.Buf.String(), cfg)
	job.Language = d.Buf.Language()
	if start, end, ok := printSelectionRange(d); ok {
		job.Selection = true
		job.SelectionStart, job.SelectionEnd = start, end
	}
	a.printPreviewText.Set(formatPrintJobText(job))
	a.previewPage.Set(0)
	a.previewImages.Set(nil)
	a.previewPaper.Set("")
	a.printPreviewOpen.Set(true)

	render := a.renderPrintPreview
	if render == nil {
		return
	}
	info := a.printerInfo
	a.runAsync(func() {
		paper := printerPaper{Name: "Default paper", Width: 8500, Height: 11000}
		desc := "No default printer reported; previewing Letter paper (8.50 × 11.00 in)"
		if info != nil {
			if p, err := info(); err == nil && p.Width > 0 && p.Height > 0 {
				paper = p
				desc = fmt.Sprintf("%s — paper %.2f × %.2f in", p.Name, float64(p.Width)/1000, float64(p.Height)/1000)
			}
		}
		m := effectivePrintMargins(paper, job.Margins)
		desc += fmt.Sprintf("; margins L %.2f / T %.2f / R %.2f / B %.2f in",
			float64(m.Left)/1000, float64(m.Top)/1000, float64(m.Right)/1000, float64(m.Bottom)/1000)
		imgs := render(job, paper, job.Margins)
		a.uiDo(func() {
			a.previewPaper.Set(desc)
			if len(imgs) > 0 && a.printPreviewOpen.Peek() {
				a.previewImages.Set(imgs)
			}
		})
	})
}

// printPreviewDialog renders the print preview: GDI-rendered page images
// with page navigation when available, otherwise a read-only text preview.
func (a *App) printPreviewDialog() {
	ui.Dialog(a.printPreviewOpen, func(panel ui.Element) {
		panel.Label("Print Preview")
		panel.Style(s.Width(760), s.Height(720), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icPrint, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Print Preview").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Print Preview").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.printPreviewOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Show(func() bool { return a.previewPaper.Get() != "" }, func() {
			ui.Text(a.previewPaper).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Box().Style(s.Height(500), s.Width(s.Fill), s.Background(s.Palette.Background), s.Radius(6),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			ui.Show(func() bool { return len(a.previewImages.Get()) > 0 }, func() {
				ui.Dynamic(func() {
					imgs := a.previewImages.Get()
					idx := a.previewPage.Get()
					if idx < 0 || idx >= len(imgs) {
						return
					}
					ui.Image(ui.NewBitmap(imgs[idx])).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			}, func() {
				ui.TextArea(a.printPreviewText).ReadOnly(true).Label("Print preview").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
			})
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Show(func() bool { return len(a.previewImages.Get()) > 0 }, func() {
				ui.Button("Prev Page").Disabled(func() bool { return a.previewPage.Get() <= 0 }).
					OnClick(func() {
						a.previewPage.Update(func(n int) int {
							if n > 0 {
								return n - 1
							}
							return 0
						})
					})
				ui.Text(func() string {
					return fmt.Sprintf("Page %d of %d", a.previewPage.Get()+1, len(a.previewImages.Get()))
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				ui.Button("Next Page").Disabled(func() bool {
					return a.previewPage.Get()+1 >= len(a.previewImages.Get())
				}).OnClick(func() {
					a.previewPage.Update(func(n int) int {
						if n+1 < len(a.previewImages.Peek()) {
							return n + 1
						}
						return n
					})
				})
				ui.Box().Style(s.Width(8))
			})
			ui.Button("Page Setup…").OnClick(func() {
				a.printPreviewOpen.Set(false)
				a.openPageSetup()
			})
			ui.Button("Close").OnClick(func() { a.printPreviewOpen.Set(false) })
			ui.PrimaryButton("Print").OnClick(func() {
				a.printPreviewOpen.Set(false)
				a.printActive()
			})
		})
	})
}

// printActive prints the active document through the native print dialog (or
// the platform fallback). With a selection, only the selected text is
// printed, matching BowPad's PD_SELECTION behaviour.
func (a *App) printActive() {
	a.printDocument(false)
}

// printNow prints the active document to the default printer without showing
// a dialog, matching BowPad's cmdPrintNow (PD_RETURNDEFAULT).
func (a *App) printNow() {
	a.printDocument(true)
}

func (a *App) printDocument(useDefaultPrinter bool) {
	d := a.activeDoc()
	if d == nil {
		return
	}
	if d.Path == "" {
		a.saveActiveAs()
		return
	}
	if d.isDirty() {
		if err := a.saveDocument(d, ""); err != nil {
			a.reportError("Print", err)
			return
		}
	}
	name := d.displayName()
	cfg := a.cfg
	job := buildPrintJob(name, d.Buf.String(), cfg)
	job.Language = d.Buf.Language()
	if start, end, ok := printSelectionRange(d); ok {
		job.Selection = true
		job.SelectionStart, job.SelectionEnd = start, end
	}

	// Native printing: the OS chooses the printer and copies, and the chosen
	// printer's DC drives the BowPad/Scintilla-compatible layout and GDI
	// output.
	native := a.nativePrint
	if useDefaultPrinter && a.nativePrintDefault != nil {
		native = a.nativePrintDefault
	}
	if native != nil {
		owner := uintptr(0)
		if a.win != nil {
			owner = a.win.NativeHandle()
		}
		a.runAsync(func() {
			printed, err := native(owner, job)
			if err != nil {
				a.uiDo(func() { a.reportError("Print", err) })
				return
			}
			if !printed {
				a.uiDo(func() { a.toast("Print canceled") })
				return
			}
			a.uiDo(func() { a.toast("Sent " + name + " to the printer") })
		})
		return
	}

	ext, formatted := platformPrintFallback(job)
	a.runAsync(func() {
		f, err := os.CreateTemp("", "mygopad-print-*"+ext)
		if err != nil {
			a.uiDo(func() { a.reportError("Print", err) })
			return
		}
		tmp := f.Name()
		if _, err := f.WriteString(formatted); err != nil {
			_ = f.Close()
			a.uiDo(func() { a.reportError("Print", err) })
			return
		}
		_ = f.Close()
		if err := a.printPath(tmp); err != nil {
			a.uiDo(func() { a.reportError("Print", err) })
			return
		}
		a.uiDo(func() { a.toast("Sent " + name + " to the printer") })
	})
}
