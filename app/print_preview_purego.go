package app

import (
	"fmt"
	"image"
	"image/color"
	stddraw "image/draw"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"github.com/egoist/mygo/ui/editor"
)

// previewRenderDPI is the resolution used by the interactive print preview
// dialog. Rendering at 2x the classic 96 DPI keeps text crisp on HiDPI
// displays; the same layout engine and margins are used at any DPI.
const previewRenderDPI = 192

func rgbImageColor(rgb uint32) color.RGBA {
	return color.RGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}
}

var (
	pureGoFontsOnce sync.Once
	pureGoFonts     [2][2]*sfnt.Font // [italic][bold]
	pureGoFontsErr  error
)

func loadPureGoFonts() ([2][2]*sfnt.Font, error) {
	pureGoFontsOnce.Do(func() {
		parse := func(data []byte) (*sfnt.Font, error) {
			return opentype.Parse(data)
		}
		var err error
		pureGoFonts[0][0], err = parse(gomono.TTF)
		if err != nil {
			pureGoFontsErr = err
			return
		}
		pureGoFonts[0][1], err = parse(gomonobold.TTF)
		if err != nil {
			pureGoFontsErr = err
			return
		}
		pureGoFonts[1][0], err = parse(gomonoitalic.TTF)
		if err != nil {
			pureGoFontsErr = err
			return
		}
		pureGoFonts[1][1], err = parse(gomonobolditalic.TTF)
		if err != nil {
			pureGoFontsErr = err
			return
		}
	})
	return pureGoFonts, pureGoFontsErr
}

func pureGoNewFace(bold, italic bool, size, dpi float64) (font.Face, error) {
	fonts, err := loadPureGoFonts()
	if err != nil {
		return nil, err
	}
	if size <= 0 {
		size = 11
	}
	ii, bb := 0, 0
	if italic {
		ii = 1
	}
	if bold {
		bb = 1
	}
	return opentype.NewFace(fonts[ii][bb], &opentype.FaceOptions{
		Size: size, DPI: dpi, Hinting: font.HintingFull,
	})
}

func facePrintMetrics(f font.Face) printStyleMetrics {
	m := f.Metrics()
	lineHeight := max(1, m.Height.Round())
	ascent := max(0, m.Ascent.Round())
	if lineHeight <= ascent {
		lineHeight = ascent + max(1, m.Descent.Round())
	}
	measure := func(s string) int {
		if s == "" {
			return 0
		}
		return max(0, font.MeasureString(f, s).Round())
	}
	cell := measure("M")
	if cell <= 0 {
		cell = 1
	}
	return printStyleMetrics{
		AveCharWidth: cell,
		Ascent:       ascent,
		LineHeight:   lineHeight,
		Measure:      measure,
		RuneMeasure: func(r rune) int {
			return measure(string(r))
		},
	}
}

// renderPrintPreviewPureGo renders print preview pages in pure Go without GDI
// (used on non-Windows platforms and testable everywhere). It parses the
// bundled Go Mono regular/bold/italic/bold-italic vector fonts at the target
// DPI, feeds their real metrics into the shared layout engine, and draws every
// page with font.Drawer: paper size, margins, line numbers, syntax colours and
// per-span backgrounds match printing at native 96 or 192 DPI resolution.
func renderPrintPreviewPureGo(job printJob, paper printerPaper, margins pageMargins, dpi int) []image.Image {
	if job.Text == "" {
		return nil
	}
	if dpi <= 0 {
		dpi = 96
	}
	fonts, err := loadPureGoFonts()
	_ = fonts
	if err != nil {
		return nil
	}
	w, h := paper.Width*dpi/1000, paper.Height*dpi/1000
	if w < 200 || h < 200 {
		w, h = 816*dpi/96, 1056*dpi/96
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
	baseSize := job.FontPointSize
	if baseSize <= 0 {
		baseSize = 11
	}
	styles := job.Styles
	if len(styles) == 0 {
		styles = bowPadDefaultPrintStyles()
	}
	styles = applyPrintBaseFontStyle(applyPrintLanguageStyles(styles, job.Language, job.CustomStyle), job.FontBold, job.FontItalic)

	baseStyle := styles.StyleFor(editor.TokenText)
	baseFace, err := pureGoNewFace(baseStyle.Bold, baseStyle.Italic, baseSize, float64(dpi))
	if err != nil {
		return nil
	}
	metrics := printMetrics{Family: "Go Mono", PointSize: baseSize, Styles: map[editor.TokenKind]printStyleMetrics{}}
	baseMetrics := facePrintMetrics(baseFace)
	metrics.AveCharWidth = baseMetrics.AveCharWidth
	metrics.SpaceWidth = max(1, font.MeasureString(baseFace, " ").Round())
	metrics.LineHeight = baseMetrics.LineHeight
	metrics.Ascent = baseMetrics.Ascent
	metrics.Measure = baseMetrics.Measure
	metrics.RuneMeasure = baseMetrics.RuneMeasure
	faces := make(map[editor.TokenKind]font.Face, len(printTokenKinds))
	for _, kind := range printTokenKinds {
		st := styles.StyleFor(kind)
		size := baseSize
		if st.SizeScale > 0 && st.SizeScale != 1 {
			size *= st.SizeScale
		}
		f, err := pureGoNewFace(st.Bold, st.Italic, size, float64(dpi))
		if err != nil {
			return nil
		}
		faces[kind] = f
		metrics.Styles[kind] = facePrintMetrics(f)
	}
	layout, err := layoutPrintJobWithMetrics(job, geom, metrics)
	if err != nil || len(layout.Pages) == 0 {
		return nil
	}

	white := color.White
	tabWidth := layout.Metrics.SpaceWidth * layout.TabSize
	if tabWidth <= 0 {
		tabWidth = max(1, layout.Metrics.runeWidth(' ')*layout.TabSize)
	}
	out := make([]image.Image, 0, len(layout.Pages))
	for _, rows := range layout.Pages {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		stddraw.Draw(img, img.Bounds(), image.NewUniform(white), image.Point{}, stddraw.Src)
		for i, row := range rows {
			rowTop := geom.Top + i*layout.Metrics.LineHeight
			yBaseline := rowTop + layout.Metrics.Ascent
			rowBottom := min(h, rowTop+layout.Metrics.LineHeight)
			if layout.LineNumberWidth > 0 && row.First {
				num := fmt.Sprintf("%d   ", row.Line)
				x := geom.Left + layout.LineNumberWidth - layout.Metrics.textWidth(num)
				d := &font.Drawer{Dst: img, Src: image.NewUniform(rgbImageColor(printLineNumberColor)), Face: baseFace, Dot: fixed.P(x, yBaseline)}
				d.DrawString(num)
			}
			if row.Text == "" {
				continue
			}
			spans := row.Spans
			if len(spans) == 0 {
				spans = []printSpan{{Kind: editor.TokenText, Text: row.Text}}
			}
			cursor := geom.Left + layout.LineNumberWidth + row.Indent
			for _, span := range spans {
				if span.Text == "" {
					continue
				}
				style := styles.StyleFor(span.Kind)
				face := faces[span.Kind]
				if face == nil {
					face = baseFace
				}
				endX := cursor
				for _, r := range span.Text {
					if r == '\t' {
						endX = (endX/tabWidth + 1) * tabWidth
					} else {
						endX += layout.Metrics.styleRuneWidth(span.Kind, r)
					}
				}
				bg, hasBg := style.Background, style.Background != 0 || style.HasBackground
				if span.HasBackground {
					bg, hasBg = span.Background, true
				}
				if hasBg && endX > cursor {
					x0, x1 := max(0, cursor), min(w, endX)
					if x1 > x0 && rowBottom > rowTop {
						stddraw.Draw(img, image.Rect(x0, rowTop, x1, rowBottom), image.NewUniform(rgbImageColor(bg)), image.Point{}, stddraw.Src)
					}
				}
				col := rgbImageColor(style.Color)
				x := cursor
				for _, r := range span.Text {
					if r == '\t' {
						x = (x/tabWidth + 1) * tabWidth
						continue
					}
					if x >= w {
						break
					}
					adv := layout.Metrics.styleRuneWidth(span.Kind, r)
					d := &font.Drawer{Dst: img, Src: image.NewUniform(col), Face: face, Dot: fixed.P(x, yBaseline)}
					d.DrawString(string(r))
					if style.Underline && adv > 0 && yBaseline+2 < h {
						uh := max(1, dpi/96)
						stddraw.Draw(img, image.Rect(x, yBaseline+2, min(w, x+adv), min(h, yBaseline+2+uh)), image.NewUniform(col), image.Point{}, stddraw.Src)
					}
					x += adv
				}
				cursor = endX
			}
		}
		out = append(out, img)
	}
	return out
}
