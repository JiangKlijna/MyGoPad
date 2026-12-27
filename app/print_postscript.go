package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// formatPrintJobPostScript renders a print job as DSC PostScript using the
// same deterministically paginated layout as the text fallback (96-DPI Letter,
// synthetic monospace metrics). Non-Windows printing sends this to lp so
// syntax colors, bold/italic/underline font variants, token backgrounds, line
// numbers and selection ranges survive on PostScript-capable printers.
func formatPrintJobPostScript(job printJob) string {
	m := syntheticPrintMetrics(job.FontPointSize)
	geom := letterPrintGeometry(job.Margins)
	layout, err := layoutPrintJobWithMetrics(job, geom, m)
	if err != nil || len(layout.Pages) == 0 {
		return ""
	}
	const scale = 72.0 / 96.0
	pageW := float64(geom.PhysicalW) * scale
	pageH := float64(geom.PhysicalH) * scale
	if pageW <= 0 || pageH <= 0 {
		pageW, pageH = 612, 792
	}
	baseSize := job.FontPointSize
	if baseSize <= 0 {
		baseSize = 11
	}
	var sb strings.Builder
	sb.WriteString("%!PS-Adobe-3.0\n")
	sb.WriteString("%%Creator: MyGoPad\n")
	sb.WriteString("%%Pages: " + fmt.Sprint(len(layout.Pages)) + "\n")
	fmt.Fprintf(&sb, "%%%%BoundingBox: 0 0 %.0f %.0f\n", pageW, pageH)
	sb.WriteString("%%EndComments\n")
	tabWidth := layout.Metrics.SpaceWidth * layout.TabSize
	if tabWidth <= 0 {
		tabWidth = max(1, layout.Metrics.runeWidth(' ')*layout.TabSize)
	}
	psColor := func(rgb uint32) {
		fmt.Fprintf(&sb, "%.4f %.4f %.4f setrgbcolor\n", float64((rgb>>16)&0xff)/255, float64((rgb>>8)&0xff)/255, float64(rgb&0xff)/255)
	}
	psFont := func(style printStyle) {
		fontName := "Courier"
		if style.Bold && style.Italic {
			fontName = "Courier-BoldOblique"
		} else if style.Bold {
			fontName = "Courier-Bold"
		} else if style.Italic {
			fontName = "Courier-Oblique"
		}
		size := baseSize
		if style.SizeScale > 0 && style.SizeScale != 1 {
			size *= style.SizeScale
		}
		fmt.Fprintf(&sb, "/%s findfont %.2f scalefont setfont\n", fontName, size)
	}
	styles := job.Styles
	if len(styles) == 0 {
		styles = bowPadDefaultPrintStyles()
	}
	styles = applyPrintBaseFontStyle(applyPrintLanguageStyles(styles, job.Language, job.CustomStyle), job.FontBold, job.FontItalic)
	for pageIdx, rows := range layout.Pages {
		fmt.Fprintf(&sb, "%%%%Page: %d %d\n", pageIdx+1, pageIdx+1)
		for i, row := range rows {
			yBaseline := geom.Top + i*layout.Metrics.LineHeight + layout.Metrics.Ascent
			yPS := pageH - float64(yBaseline)*scale
			rowTop := geom.Top + i*layout.Metrics.LineHeight
			rectY := pageH - float64(rowTop+layout.Metrics.LineHeight)*scale
			rectH := float64(layout.Metrics.LineHeight) * scale
			rowX := geom.Left + layout.LineNumberWidth + row.Indent
			if layout.LineNumberWidth > 0 && row.First {
				num := fmt.Sprintf("%d   ", row.Line)
				x := geom.Left + layout.LineNumberWidth - layout.Metrics.textWidth(num)
				psColor(printLineNumberColor)
				psFont(printStyle{})
				fmt.Fprintf(&sb, "%.2f %.2f moveto (%s) show\n", float64(x)*scale, yPS, escapePSString(num))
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
				style := styles.StyleFor(span.Kind)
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
				if hasBg {
					psColor(bg)
					fmt.Fprintf(&sb, "%.2f %.2f %.2f %.2f rectfill\n",
						float64(cursor)*scale, rectY, float64(max(0, endX-cursor))*scale, rectH)
				}
				psColor(style.Color)
				psFont(style)
				// Draw chunks separated by tabs at their tab-expanded positions.
				x := cursor
				chunk := strings.Builder{}
				chunkX := x
				flush := func() {
					if chunk.Len() == 0 {
						return
					}
					fmt.Fprintf(&sb, "%.2f %.2f moveto (%s) show\n", float64(chunkX)*scale, yPS, escapePSString(chunk.String()))
					chunk.Reset()
				}
				for _, r := range span.Text {
					if r == '\t' {
						flush()
						x = (x/tabWidth + 1) * tabWidth
						chunkX = x
						continue
					}
					if chunk.Len() == 0 {
						chunkX = x
					}
					chunk.WriteRune(r)
					x += layout.Metrics.styleRuneWidth(span.Kind, r)
				}
				flush()
				cursor = endX
			}
		}
		sb.WriteString("showpage\n")
	}
	sb.WriteString("%%Trailer\n%%EOF\n")
	return sb.String()
}

// escapePSString escapes a literal PostScript string, octal-escaping bytes
// outside printable ASCII.
func escapePSString(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '(' || c == ')' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c < 0x20 || c >= 0x7f:
			fmt.Fprintf(&b, "\\%03o", c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
