package app

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// tokenByFirstN returns a test language whose lines tokenize as the first n
// bytes of kindA and the remaining bytes of kindB.
func tokenByFirstN(n int, kindA, kindB editor.TokenKind) *editor.Language {
	return &editor.Language{
		Name: "TestTokens",
		Tokenizer: editor.TokenizerFunc(func(line string, state uint64, toks []editor.Token) ([]editor.Token, uint64) {
			if line == "" {
				return toks, 0
			}
			cut := min(n, len(line))
			toks = append(toks, editor.Token{End: cut, Kind: kindA})
			if cut < len(line) {
				toks = append(toks, editor.Token{End: len(line), Kind: kindB})
			}
			return toks, 0
		}),
	}
}

func fixedPrintMetrics(cell int) printMetrics {
	return printMetrics{
		Family:       "Test Mono",
		PointSize:    11,
		AveCharWidth: cell,
		SpaceWidth:   cell,
		LineHeight:   20,
		Ascent:       15,
	}
}

func bodyGeometry(width, height int) printPageGeometry {
	return computePrintGeometry(96, 96, width, height, 0, 0, width, height, pageMargins{})
}

func printRowsOf(t *testing.T, text string, width int, opts printOptions, m printMetrics) [][]printRow {
	t.Helper()
	layout, err := layoutPrintDocument(text, bodyGeometry(width, 1000), m, opts)
	if err != nil {
		t.Fatalf("layoutPrintDocument(%q, width %d): %v", text, width, err)
	}
	return layout.Pages
}

// TestPrintGeometryMatchesBowPad checks the margin arithmetic from BowPad's
// CmdPrint.cpp: printer unprintable margins, Page Setup margins in thousandths
// of an inch, clamping to the printable area, and all-zero margins meaning
// "physical margins only".
func TestPrintGeometryMatchesBowPad(t *testing.T) {
	// 8.5x11 in at 600 DPI, with 100-unit unprintable borders.
	const dpi, physW, physH, offX, offY, horz, vert = 600, 5100, 6600, 100, 100, 4900, 6400

	g := computePrintGeometry(dpi, dpi, physW, physH, offX, offY, horz, vert, pageMargins{})
	if g.Left != 0 || g.Top != 0 || g.Right != horz || g.Bottom != vert {
		t.Errorf("zero margins body = %d,%d..%d,%d, want full printable area 0,0..%d,%d",
			g.Left, g.Top, g.Right, g.Bottom, horz, vert)
	}
	if g.UnprintableLeft != offX || g.UnprintableTop != offY || g.UnprintableRight != 100 || g.UnprintableBot != 100 {
		t.Errorf("unprintable margins = L%d T%d R%d B%d, want 100 all around",
			g.UnprintableLeft, g.UnprintableTop, g.UnprintableRight, g.UnprintableBot)
	}

	// Default 1-inch margins: 600 device units, which exceed the 100-unit
	// physical borders by 500 units on every side.
	g = computePrintGeometry(dpi, dpi, physW, physH, offX, offY, horz, vert, pageMargins{1000, 1000, 1000, 1000})
	if want := (printPageGeometry{Left: 500, Top: 500, Right: 4400, Bottom: 5900}); g.Left != want.Left || g.Top != want.Top || g.Right != want.Right || g.Bottom != want.Bottom {
		t.Errorf("1-inch margins body = %d,%d..%d,%d, want %d,%d..%d,%d",
			g.Left, g.Top, g.Right, g.Bottom, want.Left, want.Top, want.Right, want.Bottom)
	}

	// Margins smaller than the printer's physical border are clamped to it:
	// 100 mils = 60 units < 100, so it behaves like zero margins.
	g = computePrintGeometry(dpi, dpi, physW, physH, offX, offY, horz, vert, pageMargins{100, 100, 100, 100})
	if g.Left != 0 || g.Top != 0 || g.Right != horz || g.Bottom != vert {
		t.Errorf("clamped small margins = %d,%d..%d,%d, want full printable area", g.Left, g.Top, g.Right, g.Bottom)
	}

	// Per-side clamp: left is 500 units past the physical border, the right
	// margin is smaller than the physical right border (200 mils -> 120 units
	// < 100? no: 120 > 100 by 20, so right loses 20 units).
	g = computePrintGeometry(dpi, dpi, physW, physH, offX, offY, horz, vert, pageMargins{1000, 0, 200, 0})
	if g.Left != 500 || g.Top != 0 || g.Right != 4880 || g.Bottom != vert {
		t.Errorf("mixed margins body = %d,%d..%d,%d, want 500,0..4880,%d", g.Left, g.Top, g.Right, g.Bottom, vert)
	}

	// 96 DPI Letter with the 1000-mil default gives 96-pixel margins.
	g = computePrintGeometry(96, 96, 816, 1056, 0, 0, 816, 1056, pageMargins{1000, 1000, 1000, 1000})
	if g.Left != 96 || g.Top != 96 || g.Right != 720 || g.Bottom != 960 {
		t.Errorf("96 DPI default margins body = %d,%d..%d,%d, want 96,96..720,960", g.Left, g.Top, g.Right, g.Bottom)
	}
}

// TestScintillaPrintWordWrap checks Scintilla's Wrap::Word layout as used by
// BowPad printing: WrapVisualFlag::End reserves one average character width,
// wrap positions use a strict '<' test, breaks keep trailing spaces on the
// previous row, and overlong words break at the overflow position.
func TestScintillaPrintWordWrap(t *testing.T) {
	m := fixedPrintMetrics(10)
	cases := []struct {
		name  string
		text  string
		width int
		want  []string
	}{
		{"short", "short", 120, []string{"short"}},
		{"fits after End reservation", "hello world", 120, []string{"hello world"}},
		{"breaks at space", "hello world", 110, []string{"hello ", "world"}},
		{"two spaces kept on first row", "alpha beta gamma", 110, []string{"alpha ", "beta ", "gamma"}},
		{"space run kept together", "hello   world", 110, []string{"hello   ", "world"}},
		{"long word breaks at overflow", "abcdefghijklmno", 60, []string{"abcd", "efgh", "ijkl", "mno"}},
		{"empty line", "", 110, []string{""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pages := printRowsOf(t, tc.text, tc.width, printOptions{}, m)
			var got []string
			for _, rows := range pages {
				for _, row := range rows {
					got = append(got, row.Text)
				}
			}
			if strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Errorf("rows for %q at width %d = %q, want %q", tc.text, tc.width, got, tc.want)
			}
		})
	}
}

func TestPrintPaginationContinuesWrappedLines(t *testing.T) {
	m := fixedPrintMetrics(10)
	// 60-pixel body: 4 whole characters per row with the End reservation
	// (wrap budget 50px). 40-pixel body height -> two 20px rows per page.
	geom := bodyGeometry(60, 40)
	layout, err := layoutPrintDocument("abcdefghijklmno", geom, m, printOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if layout.RowsPerPage != 2 {
		t.Fatalf("RowsPerPage = %d, want 2", layout.RowsPerPage)
	}
	if len(layout.Pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(layout.Pages))
	}
	wantRows := [][]string{{"abcd", "efgh"}, {"ijkl", "mno"}}
	wantFirst := [][]bool{{true, false}, {false, false}}
	for pi, page := range layout.Pages {
		if len(page) != 2 {
			t.Fatalf("page %d has %d rows, want 2", pi+1, len(page))
		}
		for ri, row := range page {
			if row.Text != wantRows[pi][ri] || row.First != wantFirst[pi][ri] || row.Line != 1 {
				t.Errorf("page %d row %d = %+v, want text %q first=%v line 1",
					pi+1, ri, row, wantRows[pi][ri], wantFirst[pi][ri])
			}
		}
	}
	// Concatenating the wrapped rows reproduces the document line; the second
	// page starts at the exact segment where the first page overflowed.
	var joined strings.Builder
	for _, page := range layout.Pages {
		for _, row := range page {
			joined.WriteString(row.Text)
		}
	}
	if joined.String() != "abcdefghijklmno" {
		t.Errorf("joined rows = %q", joined.String())
	}

	// Scintilla documents always have a line after a trailing line ending;
	// that empty line prints as a row (and can be a page of its own).
	layout, err = layoutPrintDocument("l1\nl2\nl3\nl4\n", geom, m, printOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Pages) != 3 {
		t.Fatalf("pages for 4 lines plus trailing empty line = %d, want 3", len(layout.Pages))
	}
	if len(layout.Pages[2]) != 1 || layout.Pages[2][0].Text != "" || layout.Pages[2][0].Line != 5 || !layout.Pages[2][0].First {
		t.Errorf("last page = %+v, want the empty line 5 row", layout.Pages[2])
	}

	// An empty document produces no pages (BowPad's print loop runs zero
	// times), and a page too short for one row is a reported error.
	layout, err = layoutPrintDocument("", geom, m, printOptions{})
	if err != nil || len(layout.Pages) != 0 {
		t.Errorf("empty document pages=%d err=%v, want 0 pages and no error", len(layout.Pages), err)
	}
	if _, err := layoutPrintDocument("x", bodyGeometry(60, 19), m, printOptions{}); err == nil {
		t.Errorf("body shorter than one line should be an error")
	}
}

// TestPrintLineNumberColumn checks BowPad's printed line numbers: the column
// width is measured from "99999   ", the column is taken out of the wrapping
// width, numbers are printed once per document line on its first row, and
// continuation rows get a blank gutter.
func TestPrintLineNumberColumn(t *testing.T) {
	m := fixedPrintMetrics(10)
	text := "abcdefghijklmnopqrstuvwx" // 24 chars = 240 pixels

	plain, err := layoutPrintDocument(text, bodyGeometry(300, 1000), m, printOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if plain.LineNumberWidth != 0 || plain.TextWidth != 300 || len(plain.Pages) != 1 || len(plain.Pages[0]) != 1 {
		t.Fatalf("without line numbers: width=%d textWidth=%d pages=%v", plain.LineNumberWidth, plain.TextWidth, plain.Pages)
	}

	numbered, err := layoutPrintDocument(text, bodyGeometry(300, 1000), m, printOptions{LineNumbers: true})
	if err != nil {
		t.Fatal(err)
	}
	if numbered.LineNumberWidth != 80 {
		t.Errorf("LineNumberWidth = %d, want width of %q = 80", numbered.LineNumberWidth, printLineNumberTemplate)
	}
	if numbered.TextWidth != 220 {
		t.Errorf("TextWidth = %d, want 300-80 = 220", numbered.TextWidth)
	}
	if len(numbered.Pages) != 1 || len(numbered.Pages[0]) != 2 {
		t.Fatalf("numbered pages = %+v, want two rows on one page", numbered.Pages)
	}
	rows := numbered.Pages[0]
	if rows[0].Text != "abcdefghijklmnopqrst" || !rows[0].First || rows[0].Line != 1 {
		t.Errorf("first row = %+v", rows[0])
	}
	if rows[1].Text != "uvwx" || rows[1].First || rows[1].Line != 1 {
		t.Errorf("continuation row = %+v", rows[1])
	}
	// Text fallback: 8-column gutter, "1   " right-aligned, continuation blank.
	want := "    1   abcdefghijklmnopqrst\n        uvwx\n"
	if got := formatPrintLayout(numbered); got != want {
		t.Errorf("numbered text layout = %q, want %q", got, want)
	}

	// Numbers appear once per document line, and line 10's number still fits
	// the 8-column gutter.
	lines := strings.Repeat("x\n", 10)
	numbered, err = layoutPrintDocument(lines, bodyGeometry(300, 1000), m, printOptions{LineNumbers: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(numbered.Pages[0]) != 11 {
		t.Fatalf("rows for 10 newlines = %d, want 11", len(numbered.Pages[0]))
	}
	if got := printRowText(numbered.Pages[0][9], numbered); got != "   10   x" {
		t.Errorf("line 10 row text = %q, want %q", got, "   10   x")
	}
	if got := printRowText(numbered.Pages[0][10], numbered); got != "   11   " {
		t.Errorf("trailing empty line text = %q, want its right-aligned line number and blank body", got)
	}
}

// TestPrintSelectionMatchesScintillaRows checks selection printing as
// BowPad drives Scintilla with chrg.cpMin/cpMax: output starts at the display
// row containing cpMin, includes the document line containing cpMax through
// its last wrapped row, and keeps the original document line numbers.
func TestPrintSelectionMatchesScintillaRows(t *testing.T) {
	m := fixedPrintMetrics(10)
	geom := bodyGeometry(300, 1000)
	opts := printOptions{LineNumbers: true}
	text := "alpha\nbeta\ngamma\ndelta\n" // offsets: alpha 0..5, beta 6..10, gamma 11..16, delta 17..22

	// Mid-line start expands to the whole first display row; the end line is
	// printed through its end, with original line numbers 1 and 2.
	layout, err := layoutPrintRange(text, 2, 9, geom, m, opts)
	if err != nil {
		t.Fatal(err)
	}
	var got []printRow
	for _, page := range layout.Pages {
		got = append(got, page...)
	}
	if len(got) != 2 || got[0].Text != "alpha" || got[1].Text != "beta" ||
		got[0].Line != 1 || got[1].Line != 2 || !got[0].First || !got[1].First {
		t.Fatalf("selection 2..9 rows = %+v, want whole lines alpha and beta with original numbers", got)
	}
	if gotText, want := formatPrintLayout(layout), "    1   alpha\n    2   beta\n"; gotText != want {
		t.Errorf("selection 2..9 text = %q, want %q", gotText, want)
	}

	// Scintilla's SciLineFromPosition(cpMax) assigns a cpMax sitting exactly at
	// the start of line 3 to line 3, so the selection ending at that boundary
	// includes line 3 (full line). Line numbers stay 2 and 3.
	layout, err = layoutPrintRange(text, 6, 11, geom, m, opts)
	if err != nil {
		t.Fatal(err)
	}
	got = got[:0]
	for _, page := range layout.Pages {
		got = append(got, page...)
	}
	if len(got) != 2 || got[0].Text != "beta" || got[1].Text != "gamma" || got[0].Line != 2 || got[1].Line != 3 {
		t.Fatalf("selection 6..11 rows = %+v, want original lines 2 (beta) and 3 (gamma)", got)
	}
	if gotText, want := formatPrintLayout(layout), "    2   beta\n    3   gamma\n"; gotText != want {
		t.Errorf("selection 6..11 text = %q, want %q", gotText, want)
	}

	// An empty range prints the whole document (5 lines including the trailing
	// empty line).
	layout, err = layoutPrintRange(text, 6, 6, geom, m, opts)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, page := range layout.Pages {
		count += len(page)
	}
	if count != 5 {
		t.Errorf("empty selection rows = %d, want all 5 rows of the document", count)
	}

	// Wrapped selection: text at offset 5 is in line 1's second display row
	// (rows are "abcd", "efgh", "ijkl", "mno"), so that subline, the rest of
	// line 1 and all of line 2 are printed. Line 1's continuation rows have no
	// First flag (no line number), while line 2 starts with First=true.
	wrapped := "abcdefghijklmno\nsecond\n"
	layout, err = layoutPrintRange(wrapped, 5, 16, bodyGeometry(60, 1000), m, printOptions{})
	if err != nil {
		t.Fatal(err)
	}
	got = got[:0]
	for _, page := range layout.Pages {
		got = append(got, page...)
	}
	wantTexts := []string{"efgh", "ijkl", "mno", "seco", "nd"}
	var wantFirst = []bool{false, false, false, true, false}
	wantLines := []int{1, 1, 1, 2, 2}
	if len(got) != len(wantTexts) {
		t.Fatalf("wrapped selection rows = %+v, want %q", got, wantTexts)
	}
	for i := range got {
		if got[i].Text != wantTexts[i] || got[i].First != wantFirst[i] || got[i].Line != wantLines[i] {
			t.Errorf("wrapped selection row %d = %+v, want text %q first=%v line=%d", i, got[i], wantTexts[i], wantFirst[i], wantLines[i])
		}
	}

	// Selection offsets map through CRLF/CR normalization.
	norm, ns, ne := normalizePrintTextWithOffsets("a\r\nb\rc", 1, 4)
	if norm != "a\nb\nc" || ns != 1 || ne != 3 {
		t.Errorf("normalize offsets = (%q,%d,%d), want (\"a\\nb\\nc\",1,3)", norm, ns, ne)
	}
}

// TestPrintWrapIndentMatchesEditor checks that print wrap indent uses the same
// WrapIndentSame semantics as the MyGo editor: continuation rows align with the
// line's leading ASCII spaces, clamped to half the wrap width. Leading tabs do
// not add indent. This unifies editor and print rendering within what the MyGo
// editor API supports (BowPad's extra max(1, tabWidth/2) base indent and its
// 15-character fallback cannot be expressed by editor.WrapIndent).
func TestPrintWrapIndentMatchesEditor(t *testing.T) {
	m := fixedPrintMetrics(10) // 10px cells
	text := "  abcdefghijklmnopqrstuvwxyz0123456789"
	opts := printOptions{TabSize: 4, WrapIndent: true}
	layout, err := layoutPrintDocument(text, bodyGeometry(300, 1000), m, opts)
	if err != nil {
		t.Fatal(err)
	}
	rows := layout.Pages[0]
	if len(rows) != 3 {
		t.Fatalf("wrap-indent rows = %+v, want 3 rows", rows)
	}
	if rows[0].Indent != 0 || rows[0].Text != "  " {
		t.Errorf("first row = %+v, want the two leading spaces and no indent", rows[0])
	}
	// Leading two spaces = 20px, below the half-width cap (290/2 = 145px).
	if rows[1].Indent != 20 || rows[2].Indent != 20 {
		t.Errorf("continuation indent = %d/%d, want 20px (leading-space width, editor WrapIndentSame)", rows[1].Indent, rows[2].Indent)
	}
	if rows[1].Text != "abcdefghijklmnopqrstuvwxyz" {
		t.Errorf("indented continuation row = %q, want all 26 letters fitting the reduced width", rows[1].Text)
	}
	if rows[2].Text != "0123456789" {
		t.Errorf("last row = %q, want 0123456789", rows[2].Text)
	}
	if got := printRowText(rows[1], layout); got != "  abcdefghijklmnopqrstuvwxyz" {
		t.Errorf("text fallback indented row = %q, want two leading spaces", got)
	}

	// Without wrap indent continuation rows have zero indent and the full
	// wrap budget.
	plain, err := layoutPrintDocument(text, bodyGeometry(300, 1000), m, printOptions{TabSize: 4})
	if err != nil {
		t.Fatal(err)
	}
	prows := plain.Pages[0]
	if len(prows) != 3 || prows[1].Indent != 0 || prows[1].Text != "abcdefghijklmnopqrstuvwxyz01" {
		t.Errorf("non-indented rows = %+v, want 0 indent and 28 characters on row 2", prows)
	}

	// Wide leading spaces clamp the indent to half the wrap width (editor
	// wrapIndent's min(w, wrapWidth/2) cap).
	wideIndent, err := layoutPrintDocument(strings.Repeat(" ", 20)+strings.Repeat("x", 30), bodyGeometry(300, 1000), m, opts)
	if err != nil {
		t.Fatal(err)
	}
	wrows := wideIndent.Pages[0]
	if len(wrows) < 2 || wrows[1].Indent != 145 { // wrapWidth after End reservation = 290, half = 145
		t.Errorf("capped wrap-indent rows = %+v, want continuation indent capped at 145px", wrows)
	}

	// Leading tabs are not counted by the editor's WrapIndentSame, so the
	// printed continuation indent matches the editor at zero.
	tabbed, err := layoutPrintDocument("\tabcdefghij", bodyGeometry(80, 1000), m, opts)
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range tabbed.Pages[0] {
		if i > 0 && row.Indent != 0 {
			t.Errorf("tab-indented continuation row %d indent = %d, want 0 (leading tabs ignored by WrapIndentSame)", i, row.Indent)
		}
	}

	// Narrow bodies still clamp to half the wrap width: 100px wrap budget ->
	// cap 50px, while two leading spaces are 20px.
	narrow, err := layoutPrintDocument("  abcdefghijklmnopqrstuvwxyz", bodyGeometry(110, 1000), m, opts)
	if err != nil {
		t.Fatal(err)
	}
	nrows := narrow.Pages[0]
	if len(nrows) < 2 || nrows[1].Indent != 20 {
		t.Errorf("narrow wrap-indent rows = %+v, want continuation indent 20px", nrows)
	}
}

// TestPrintStylesForSettings checks the print token styles: the light syntax
// palette, BowPad-style bold keywords/operators, heading/strong/emphasis
// attributes, and Style Configurator overrides for its ten token kinds.
func TestPrintStylesForSettings(t *testing.T) {
	cfg := defaultSettings()
	styles := printStylesForSettings(cfg)
	if got := styles.StyleFor(editor.TokenText); got.Color != 0 || got.Bold || got.Italic {
		t.Errorf("text style = %+v, want plain black", got)
	}
	kw := styles.StyleFor(editor.TokenKeyword)
	if kw.Color != 0x0000ff || !kw.Bold {
		t.Errorf("keyword style = %+v, want BowPad #0000ff bold", kw)
	}
	op := styles.StyleFor(editor.TokenOperator)
	if op.Color != 0x000080 || !op.Bold {
		t.Errorf("operator style = %+v, want BowPad #000080 bold", op)
	}
	if got := styles.StyleFor(editor.TokenComment); got.Color != 0x008000 || got.Bold || got.Italic {
		t.Errorf("comment style = %+v, want BowPad #008000 normal", got)
	}
	if got := styles.StyleFor(editor.TokenString); got.Color != 0x808080 {
		t.Errorf("string style = %+v, want BowPad #808080", got)
	}
	if got := styles.StyleFor(editor.TokenNumber); got.Color != 0xff8000 {
		t.Errorf("number style = %+v, want BowPad #ff8000", got)
	}
	if got := styles.StyleFor(editor.TokenType); got.Color != 0x8000ff {
		t.Errorf("type style = %+v, want BowPad TYPE WORD #8000ff", got)
	}
	if got := styles.StyleFor(editor.TokenMeta); got.Color != 0x804000 {
		t.Errorf("meta style = %+v, want BowPad PREPROCESSOR #804000", got)
	}
	if got := styles.StyleFor(editor.TokenHeading); !got.Bold || got.Color != 0x0000ff {
		t.Errorf("heading style = %+v, want BowPad #0000ff bold", got)
	}
	if got := styles.StyleFor(editor.TokenStrong); !got.Bold {
		t.Errorf("strong style = %+v, want bold", got)
	}
	if got := styles.StyleFor(editor.TokenEmphasis); !got.Italic {
		t.Errorf("emphasis style = %+v, want italic", got)
	}

	cfg.CustomStyle = true
	cfg.StyleColors = StyleColors{
		Keyword: "#112233", Comment: "#445566", String: "#778899", Number: "#aabbcc",
		Function: "#010203", Type: "#040506", Operator: "#070809", Tag: "#0a0b0c",
		Attribute: "#0d0e0f", Constant: "#101112",
		Attributes: map[string]TokenStyleSettings{
			"keyword": {Bold: false, Italic: true, Underline: true, Font: "Cascadia Mono", SizeScale: 1.5},
			"comment": {Bold: true, SizeScale: 1},
		},
	}
	custom := printStylesForSettings(cfg)
	wantColors := map[editor.TokenKind]uint32{
		editor.TokenKeyword:   0x112233,
		editor.TokenComment:   0x445566,
		editor.TokenString:    0x778899,
		editor.TokenNumber:    0xaabbcc,
		editor.TokenFunction:  0x010203,
		editor.TokenType:      0x040506,
		editor.TokenOperator:  0x070809,
		editor.TokenTag:       0x0a0b0c,
		editor.TokenAttribute: 0x0d0e0f,
		editor.TokenConstant:  0x101112,
	}
	for kind, want := range wantColors {
		if got := custom.StyleFor(kind).Color; got != want {
			t.Errorf("custom style for kind %d color = #%06x, want #%06x", kind, got, want)
		}
	}
	kw = custom.StyleFor(editor.TokenKeyword)
	if kw.Bold || !kw.Italic || !kw.Underline || kw.Font != "Cascadia Mono" || kw.SizeScale != 1.5 {
		t.Errorf("custom keyword style = %+v, want not bold, italic, underlined, Cascadia Mono, 1.5x", kw)
	}
	if cm := custom.StyleFor(editor.TokenComment); !cm.Bold || cm.Italic || cm.Underline || cm.Font != "" || cm.SizeScale != 1 {
		t.Errorf("custom comment style = %+v, want bold only at default font/scale", cm)
	}
	if op := custom.StyleFor(editor.TokenOperator); !op.Bold || op.Italic || op.Font != "" || op.SizeScale != 1 {
		t.Errorf("custom operator style = %+v, want untouched default bold normal", op)
	}
	if head := custom.StyleFor(editor.TokenHeading); head.Color != 0x0000ff || !head.Bold {
		t.Errorf("custom heading style = %+v, want default BowPad heading color/bold", head)
	}

	// With custom styles disabled, the saved attributes are ignored and the
	// default print styles apply (keywords bold, no font override).
	cfg.CustomStyle = false
	plain := printStylesForSettings(cfg)
	if kw := plain.StyleFor(editor.TokenKeyword); !kw.Bold || kw.Italic || kw.Underline || kw.Font != "" || kw.SizeScale != 0 {
		t.Errorf("default keyword style with custom disabled = %+v, want bold normal", kw)
	}
	if cm := plain.StyleFor(editor.TokenComment); cm.Bold {
		t.Errorf("default comment style with custom disabled = %+v, want normal", cm)
	}
}

// TestBowPadLanguagePrintStyles checks the BowPad-style style layer transcribed
// from Properties.ini lexer sections: Diff line backgrounds, JSON literal
// styles, Markdown heading/strong/emphasis/link/code styles and Python
// class/definition styles. Custom style colors win for configurable tokens
// while non-configurable language styles (such as Diff backgrounds) remain.
func TestBowPadLanguagePrintStyles(t *testing.T) {
	base := printStylesForSettings(defaultSettings())

	diff := applyPrintLanguageStyles(base, &editor.Language{Name: "Diff"}, false)
	if st := diff.StyleFor(editor.TokenInserted); st.Color != 0x000000 || st.Background != 0x80ff80 {
		t.Errorf("Diff inserted style = %+v, want black on #80ff80", st)
	}
	if st := diff.StyleFor(editor.TokenDeleted); st.Color != 0x000000 || st.Background != 0xff8080 {
		t.Errorf("Diff deleted style = %+v, want black on #ff8080", st)
	}
	if st := diff.StyleFor(editor.TokenMeta); st.Color != 0x000080 || st.Background != 0xffff80 {
		t.Errorf("Diff header style = %+v, want #000080 on #ffff80", st)
	}
	if st := diff.StyleFor(editor.TokenKeyword); st.Color != 0xff0000 || st.Bold {
		t.Errorf("Diff hunk-position style = %+v, want #ff0000 not bold", st)
	}
	if st := base.StyleFor(editor.TokenInserted); st.Background != 0 {
		t.Errorf("language override mutated the base table: %+v", st)
	}

	jsonStyles := applyPrintLanguageStyles(base, &editor.Language{Name: "JSON"}, false)
	for kind, want := range map[editor.TokenKind]uint32{
		editor.TokenString:   0x800000,
		editor.TokenProperty: 0x880ae8,
		editor.TokenEscape:   0x0b982e,
		editor.TokenOperator: 0x18644a,
		editor.TokenKeyword:  0x0000ff,
	} {
		if got := jsonStyles.StyleFor(kind).Color; got != want {
			t.Errorf("JSON token kind %d color = #%06x, want #%06x", kind, got, want)
		}
	}
	if st := jsonStyles.StyleFor(editor.TokenInvalid); st.Color != 0x008080 || !st.Italic {
		t.Errorf("JSON error style = %+v, want #008080 italic", st)
	}

	md := applyPrintLanguageStyles(base, &editor.Language{Name: "Markdown"}, false)
	if st := md.StyleFor(editor.TokenHeading); st.Color != 0xe20700 || !st.Bold {
		t.Errorf("Markdown heading style = %+v, want #e20700 bold", st)
	}
	if st := md.StyleFor(editor.TokenStrong); st.Color != 0x445675 || !st.Bold {
		t.Errorf("Markdown strong style = %+v, want #445675 bold", st)
	}
	if st := md.StyleFor(editor.TokenEmphasis); st.Color != 0x653a39 || !st.Italic {
		t.Errorf("Markdown emphasis style = %+v, want #653a39 italic", st)
	}
	if st := md.StyleFor(editor.TokenLink); st.Color != 0x0000ff || !st.Bold {
		t.Errorf("Markdown link style = %+v, want #0000ff bold", st)
	}
	if st := md.StyleFor(editor.TokenCode); st.Color != 0x009f00 {
		t.Errorf("Markdown code style = %+v, want #009f00", st)
	}

	py := applyPrintLanguageStyles(base, &editor.Language{Name: "Python"}, false)
	if st := py.StyleFor(editor.TokenType); st.Color != 0x000000 || !st.Bold {
		t.Errorf("Python classname style = %+v, want #000000 bold", st)
	}
	if st := py.StyleFor(editor.TokenFunction); st.Color != 0xff00ff {
		t.Errorf("Python defname style = %+v, want #ff00ff", st)
	}

	mk := applyPrintLanguageStyles(base, &editor.Language{Name: "Makefile"}, false)
	if st := mk.StyleFor(editor.TokenProperty); st.Color != 0xff0000 {
		t.Errorf("Makefile target style = %+v, want #ff0000", st)
	}
	perl := applyPrintLanguageStyles(base, &editor.Language{Name: "Perl"}, false)
	if st := perl.StyleFor(editor.TokenPunctuation); st.Color != 0x804000 {
		t.Errorf("Perl punctuation style = %+v, want #804000", st)
	}
	if st := perl.StyleFor(editor.TokenEscape); st.Color != 0x808080 {
		t.Errorf("Perl string variable style = %+v, want #808080", st)
	}
	erl := applyPrintLanguageStyles(base, &editor.Language{Name: "Erlang"}, false)
	if st := erl.StyleFor(editor.TokenFunction); st.Color != 0x0000ff || !st.Bold {
		t.Errorf("Erlang BIF style = %+v, want #0000ff bold", st)
	}

	// Verilog direction keywords are remapped to dedicated token kinds by
	// verilogDirectionTokenizer and receive BowPad's literal styles.
	vl := languageForFile("top.sv", "")
	if vl == nil || vl.Name != "Verilog" || vl.Tokenizer == nil {
		t.Fatalf("Verilog language lookup = %v", vl)
	}
	vstyles := applyPrintLanguageStyles(base, vl, false)
	if st := vstyles.StyleFor(editor.TokenLink); st.Color != 0x005000 || !st.Bold {
		t.Errorf("Verilog input style = %+v, want #005000 bold", st)
	}
	if st := vstyles.StyleFor(editor.TokenCode); st.Color != 0x000050 || !st.Bold {
		t.Errorf("Verilog output style = %+v, want #000050 bold", st)
	}
	if st := vstyles.StyleFor(editor.TokenInserted); st.Color != 0x005050 || !st.Bold {
		t.Errorf("Verilog inout style = %+v, want #005050 bold", st)
	}
	if st := vstyles.StyleFor(editor.TokenProperty); st.Color != 0x500000 || !st.Bold {
		t.Errorf("Verilog port connect style = %+v, want #500000 bold", st)
	}
	if st := vstyles.StyleFor(editor.TokenVariable); st != base.StyleFor(editor.TokenVariable) {
		t.Errorf("Verilog override changed ordinary identifier style: %+v", st)
	}
	src := "module m(input a, output b, inout c);"
	toks, _ := vl.Tokenizer.Tokenize(src, 0, nil)
	prev := 0
	gotKinds := map[string]editor.TokenKind{}
	for _, tok := range toks {
		end := min(max(tok.End, prev), len(src))
		gotKinds[src[prev:end]] = tok.Kind
		prev = end
	}
	for word, want := range map[string]editor.TokenKind{
		"module": editor.TokenKeyword,
		"input":  editor.TokenLink,
		"output": editor.TokenCode,
		"inout":  editor.TokenInserted,
		"a":      editor.TokenVariable,
	} {
		if got, ok := gotKinds[word]; !ok || got != want {
			t.Errorf("Verilog token %q kind = %v (present %v), want %v", word, got, ok, want)
		}
	}
	portSrc := "child u(.clk(clk), .rst(rst));"
	portToks, _ := vl.Tokenizer.Tokenize(portSrc, 0, nil)
	prev = 0
	portKinds := map[string]editor.TokenKind{}
	for _, tok := range portToks {
		end := min(max(tok.End, prev), len(portSrc))
		portKinds[portSrc[prev:end]] = tok.Kind
		prev = end
	}
	if portKinds[".clk"] != editor.TokenProperty || portKinds[".rst"] != editor.TokenProperty {
		t.Errorf("Verilog port connections = %v, want .clk/.rst as TokenProperty", portKinds)
	}
	if got := portKinds["clk"]; got != editor.TokenVariable {
		t.Errorf("Verilog port argument clk kind = %v, want TokenVariable", got)
	}
	if same := applyPrintLanguageStyles(base, &editor.Language{Name: "Verilog"}, false); same.StyleFor(editor.TokenEscape).Color != base.StyleFor(editor.TokenEscape).Color {
		t.Errorf("Verilog override changed string escape color")
	}

	if same := applyPrintLanguageStyles(base, &editor.Language{Name: "NoSuchLexer"}, false); same == nil || len(same) != len(base) {
		t.Errorf("unknown language should return the base table unchanged")
	}

	// With custom styles enabled, configurable kinds keep the user's style,
	// while non-configurable language styles such as Diff backgrounds remain.
	cfg := defaultSettings()
	cfg.CustomStyle = true
	cfg.StyleColors.Keyword = "#123456"
	customBase := printStylesForSettings(cfg)
	customDiff := applyPrintLanguageStyles(customBase, &editor.Language{Name: "Diff"}, true)
	if st := customDiff.StyleFor(editor.TokenKeyword); st.Color != 0x123456 || !st.Bold {
		t.Errorf("custom Diff keyword = %+v, want custom #123456 bold (hunk-position override skipped)", st)
	}
	if st := customDiff.StyleFor(editor.TokenInserted); st.Background != 0x80ff80 {
		t.Errorf("custom Diff inserted background = %+v, want language background #80ff80", st)
	}
	customMD := applyPrintLanguageStyles(customBase, &editor.Language{Name: "Markdown"}, true)
	if st := customMD.StyleFor(editor.TokenHeading); st.Color != 0xe20700 || !st.Bold {
		t.Errorf("custom Markdown heading = %+v, want language heading style #e20700 bold", st)
	}
}

// TestTokenBackgroundRanges checks that BowPad's literal token background
// colors (Diff ADDED/DELETED/HEADER) become editor.TextBackground ranges with
// correct byte spans and colors, that languages without background styles
// return nil, and that custom styles keep non-configurable language
// backgrounds.
func TestTokenBackgroundRanges(t *testing.T) {
	cfg := defaultSettings()
	lang := editor.LanguageFor("x.diff")
	if lang == nil || lang.Name != "Diff" {
		t.Fatalf("Diff language lookup = %v", lang)
	}
	text := "+added line\n-removed line\n+++ b/file\n"
	ranges := tokenBackgroundRanges(text, lang, cfg)
	want := []struct {
		start, end int
		color      uint32
	}{
		{0, 11, 0x80ff80},  // +added line (ADDED)
		{12, 25, 0xff8080}, // -removed line (DELETED)
		{26, 36, 0xffff80}, // +++ b/file (HEADER)
	}
	if len(ranges) != len(want) {
		t.Fatalf("token background ranges = %+v, want %d ranges", ranges, len(want))
	}
	for i, w := range want {
		r := ranges[i]
		if r.Start != w.start || r.End != w.end || r.Color != rgbStyleColor(w.color) {
			t.Errorf("range %d = {%d..%d color %v}, want {%d..%d color %v}", i, r.Start, r.End, r.Color, w.start, w.end, rgbStyleColor(w.color))
		}
		if s := text[r.Start:r.End]; s == "" {
			t.Errorf("range %d is empty", i)
		}
	}

	if got := tokenBackgroundRanges("package main\n", editor.LanguageFor("x.go"), cfg); got != nil {
		t.Errorf("Go document token backgrounds = %+v, want nil (no background styles)", got)
	}
	if got := tokenBackgroundRanges("", lang, cfg); got != nil {
		t.Errorf("empty diff token backgrounds = %+v, want nil", got)
	}

	// Enabling custom styles keeps non-configurable Diff backgrounds.
	cfg.CustomStyle = true
	cfg.StyleColors.Keyword = "#123456"
	if got := tokenBackgroundRanges(text, lang, cfg); len(got) != 3 {
		t.Errorf("custom-style diff token backgrounds = %+v, want 3 background ranges", got)
	}
}

// TestDiffDocumentShowsTokenBackgroundsInEditor checks the UI path: opening a
// Diff document sets editor TextBackgrounds for added/deleted/header lines and
// applies the Diff language text colors (black on the light backgrounds) to
// the document theme, so the editor displays the same backgrounds as print.
func TestDiffDocumentShowsTokenBackgroundsInEditor(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "change.diff")
	if err := os.WriteFile(path, []byte("+added line\n-removed line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if d.St.Theme == nil {
		t.Fatal("Diff document has no theme")
	}
	if got, want := d.St.Theme.Tokens[editor.TokenInserted].Color, bowPadAdaptiveColor(0x000000); got != want {
		t.Errorf("Diff inserted editor color = %v, want language override %v (black)", got, want)
	}
	if got, want := d.St.Theme.Tokens[editor.TokenKeyword].Color, bowPadAdaptiveColor(0xff0000); got != want {
		t.Errorf("Diff hunk-position editor color = %v, want %v (#ff0000)", got, want)
	}
	if len(d.St.TextBackgrounds) != 2 {
		t.Fatalf("editor token backgrounds = %+v, want 2 (added + deleted)", d.St.TextBackgrounds)
	}
	if got := d.St.TextBackgrounds[0]; got.Start != 0 || got.End != 11 || got.Color != rgbStyleColor(0x80ff80) {
		t.Errorf("added background = %+v, want 0..11 #80ff80", got)
	}
	if got := d.St.TextBackgrounds[1]; got.Start != 12 || got.End != 25 || got.Color != rgbStyleColor(0xff8080) {
		t.Errorf("deleted background = %+v, want 12..25 #ff8080", got)
	}

	// Editing the buffer refreshes the token backgrounds through wireDocument's
	// OnEdit -> refreshGutter path.
	d.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "+++ b/new\n"})
	a.refreshGutter(d)
	if len(d.St.TextBackgrounds) != 3 {
		t.Fatalf("editor token backgrounds after edit = %+v, want 3", d.St.TextBackgrounds)
	}
	if got := d.St.TextBackgrounds[0]; got.Start != 0 || got.End != 9 || got.Color != rgbStyleColor(0xffff80) {
		t.Errorf("new header background = %+v, want 0..9 #ffff80", got)
	}
}

// TestStyledPrintSyntaxSpansAndStyleBoundaryWrap checks that tokens are mapped
// onto runes, rows carry style spans, and Scintilla's style-boundary break is
// used as a wrap opportunity before whitespace.
func TestStyledPrintSyntaxSpansAndStyleBoundaryWrap(t *testing.T) {
	m := fixedPrintMetrics(10)
	// Width 60 with the End reservation gives the same 4-character overflow as
	// a long word. Tokens are keyword [0,3) and comment [3,6), so Scintilla
	// breaks at the style boundary at 3 instead of wrapping mid-style at 4.
	lang := tokenByFirstN(3, editor.TokenKeyword, editor.TokenComment)
	layout, err := layoutPrintDocument("abcdef", bodyGeometry(60, 1000), m, printOptions{Language: lang})
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Pages) != 1 || len(layout.Pages[0]) != 2 {
		t.Fatalf("styled wrap rows = %+v, want two rows on one page", layout.Pages)
	}
	rows := layout.Pages[0]
	if rows[0].Text != "abc" || rows[1].Text != "def" {
		t.Fatalf("style-boundary rows = %q, %q, want abc, def (boundary break at 3)", rows[0].Text, rows[1].Text)
	}
	if len(rows[0].Spans) != 1 || rows[0].Spans[0] != (printSpan{Kind: editor.TokenKeyword, Text: "abc"}) {
		t.Errorf("row 0 spans = %+v, want keyword abc", rows[0].Spans)
	}
	if len(rows[1].Spans) != 1 || rows[1].Spans[0] != (printSpan{Kind: editor.TokenComment, Text: "def"}) {
		t.Errorf("row 1 spans = %+v, want comment def", rows[1].Spans)
	}

	// The same text without a language wraps mid-word at the overflow position.
	plain, err := layoutPrintDocument("abcdef", bodyGeometry(60, 1000), m, printOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := plain.Pages[0][0].Text; got != "abcd" {
		t.Errorf("plain first row = %q, want abcd (no style boundary)", got)
	}
	if plain.Pages[0][0].Spans != nil {
		t.Errorf("plain row has syntax spans: %+v", plain.Pages[0][0].Spans)
	}

	// Spans preserve multiple kinds after wrapping: "aa" (keyword), then "a"
	// (keyword) + "b" (text) on the continuation row.
	layout, err = layoutPrintDocument("aaab", bodyGeometry(40, 1000), m, printOptions{Language: tokenByFirstN(3, editor.TokenKeyword, editor.TokenText)})
	if err != nil {
		t.Fatal(err)
	}
	rows = layout.Pages[0]
	if len(rows) != 2 || rows[0].Text != "aa" || rows[1].Text != "ab" {
		t.Fatalf("split styled rows = %+v, want aa then ab", rows)
	}
	if len(rows[1].Spans) != 2 || rows[1].Spans[0] != (printSpan{Kind: editor.TokenKeyword, Text: "a"}) ||
		rows[1].Spans[1] != (printSpan{Kind: editor.TokenText, Text: "b"}) {
		t.Errorf("continuation spans = %+v, want keyword a + text b", rows[1].Spans)
	}

	// Multi-line tokenization carries the tokenizer state from line to line and
	// assigns byte token offsets correctly around UTF-8 runes.
	linesLang := &editor.Language{Name: "Lines", Tokenizer: editor.TokenizerFunc(func(line string, state uint64, toks []editor.Token) ([]editor.Token, uint64) {
		if strings.HasPrefix(line, "中") {
			toks = append(toks, editor.Token{End: len("中"), Kind: editor.TokenString})
			if len(line) > len("中") {
				toks = append(toks, editor.Token{End: len(line), Kind: editor.TokenText})
			}
		} else if line != "" {
			toks = append(toks, editor.Token{End: len(line), Kind: editor.TokenComment})
		}
		return toks, state + 1
	})}
	layout, err = layoutPrintDocument("中x\nabc\n", bodyGeometry(300, 1000), m, printOptions{Language: linesLang})
	if err != nil {
		t.Fatal(err)
	}
	rows = layout.Pages[0]
	if len(rows) != 3 { // lines: "中x", "abc", trailing empty line
		t.Fatalf("multi-line rows = %d (%+v), want 3", len(rows), rows)
	}
	if len(rows[0].Spans) != 2 || rows[0].Spans[0] != (printSpan{Kind: editor.TokenString, Text: "中"}) ||
		rows[0].Spans[1] != (printSpan{Kind: editor.TokenText, Text: "x"}) {
		t.Errorf("UTF-8 spans = %+v, want string 中 + text x", rows[0].Spans)
	}
	if len(rows[1].Spans) != 1 || rows[1].Spans[0] != (printSpan{Kind: editor.TokenComment, Text: "abc"}) {
		t.Errorf("second line spans = %+v, want comment abc", rows[1].Spans)
	}
}

// TestStyledPrintFontMetrics checks that per-token style metrics drive widths
// and the global row height/baseline (Scintilla's maxAscent/maxDescent across
// all realized style fonts).
func TestStyledPrintFontMetrics(t *testing.T) {
	m := fixedPrintMetrics(10) // base: cell 10, line height 20, ascent 15
	m.Styles = map[editor.TokenKind]printStyleMetrics{
		editor.TokenKeyword: {
			AveCharWidth: 12, Ascent: 18, LineHeight: 24,
		},
		editor.TokenEmphasis: {
			AveCharWidth: 6, Ascent: 12, LineHeight: 16,
		},
	}
	lang := tokenByFirstN(3, editor.TokenKeyword, editor.TokenText)
	layout, err := layoutPrintDocument("aaab", bodyGeometry(46, 48), m, printOptions{Language: lang})
	if err != nil {
		t.Fatal(err)
	}
	if layout.Metrics.LineHeight != 24 || layout.Metrics.Ascent != 18 {
		t.Errorf("global line metrics = height %d ascent %d, want 24/18 from the bold keyword style",
			layout.Metrics.LineHeight, layout.Metrics.Ascent)
	}
	if layout.RowsPerPage != 2 { // 48px body / 24px global row height
		t.Errorf("RowsPerPage = %d, want 2 from the global 24px row height", layout.RowsPerPage)
	}
	pages := layout.Pages
	if len(pages) != 1 || len(pages[0]) != 2 {
		t.Fatalf("pages = %+v, want one page of two rows", pages)
	}
	if pages[0][0].Text != "aa" || pages[0][1].Text != "ab" {
		t.Errorf("style-width rows = %q, %q, want aa, ab (keyword rune width 12)", pages[0][0].Text, pages[0][1].Text)
	}
}

func TestPrintFontForSettings(t *testing.T) {
	cfg := defaultSettings()
	family, size := printFontForSettings(cfg)
	if family != "Consolas" || size != 11 {
		t.Errorf("default print font = %q %.2fpt, want Consolas 11pt (BowPad default)", family, size)
	}
	cfg.FontFamily = "Cascadia Mono"
	cfg.FontSize = 16
	family, size = printFontForSettings(cfg)
	if family != "Cascadia Mono" || size != 12 {
		t.Errorf("custom print font = %q %.2fpt, want Cascadia Mono 12pt", family, size)
	}
	cfg.FontFamily = ""
	cfg.FontSize = 20
	family, size = printFontForSettings(cfg)
	if family != "Consolas" || size != 15 {
		t.Errorf("default family, size 20 print font = %q %.2fpt, want Consolas 15pt", family, size)
	}
}

// TestFormatPrintJobTextFallback checks the deterministic non-Windows/text
// fallback: the same line numbers and BowPad wrapping, no invented
// header/footer rows, form feeds between pages, and Scintilla-style empty
// trailing lines.
func TestFormatPrintJobTextFallback(t *testing.T) {
	cfg := defaultSettings()
	var b strings.Builder
	for i := 1; i <= 200; i++ {
		fmt.Fprintf(&b, "line %03d\n", i)
	}
	job := buildPrintJob("note.txt", b.String(), cfg)
	if job.FontFamily != "Consolas" || job.FontPointSize != 11 {
		t.Fatalf("default job font = %q %.2f", job.FontFamily, job.FontPointSize)
	}
	if job.Margins != (pageMargins{1000, 1000, 1000, 1000}) {
		t.Fatalf("default job margins = %+v, want 1 inch per side", job.Margins)
	}
	out := formatPrintJobText(job)
	pages := strings.Split(out, "\n\f\n")
	// Synthetic metrics at 11pt: cell=9, line height=20, Letter body 624x864
	// after 1-inch margins -> 43 rows per page; 200 lines -> 5 pages.
	if len(pages) != 5 {
		t.Fatalf("formatted pages = %d, want 5 (rows per page 43)", len(pages))
	}
	firstPage := strings.Split(strings.TrimSuffix(pages[0], "\n"), "\n")
	if len(firstPage) != 43 {
		t.Errorf("first page rows = %d, want 43", len(firstPage))
	}
	if !strings.HasPrefix(firstPage[0], "    1   line 001") {
		t.Errorf("first formatted row = %q, want 8-column line gutter + text", firstPage[0])
	}
	if !strings.Contains(pages[4], "  200   line 200\n") || !strings.HasSuffix(pages[4], "  201   \n") {
		t.Errorf("last page should end with line 200 followed by the trailing empty line 201: %q", pages[4][max(0, len(pages[4])-60):])
	}
	for _, forbidden := range []string{"Page 1 of", "note.txt"} {
		if strings.Contains(out, forbidden) {
			t.Errorf("fallback output contains invented header/footer text %q", forbidden)
		}
	}

	// Empty documents have no pages; line endings normalize.
	if got := formatPrintJobText(buildPrintJob("empty", "", cfg)); got != "" {
		t.Errorf("empty document formatted text = %q, want empty", got)
	}
	crlf := buildPrintJob("crlf", "a\r\nb\rc", cfg)
	if got, want := formatPrintJobText(crlf), "    1   a\n    2   b\n    3   c\n"; got != want {
		t.Errorf("CRLF/CR formatted text = %q, want %q", got, want)
	}

	// Zero margins means physical margins only: synthetic paper has no
	// unprintable area, so the body is the whole 816x1056 page.
	zero := cfg
	zero.PrintPageMarginLeft, zero.PrintPageMarginTop, zero.PrintPageMarginRight, zero.PrintPageMarginBottom = 0, 0, 0, 0
	zeroJob := buildPrintJob("zero", "x", zero)
	if got := formatPrintJobText(zeroJob); got != "    1   x\n" {
		t.Errorf("zero-margin formatted text = %q", got)
	}
}

// TestPrintPostScriptFallback checks the PostScript stream generated for the
// non-Windows lp fallback: DSC headers, one showpage per layout page, line
// numbers, syntax font/color selection, token background fills (including a
// true black background) and empty-job handling.
func TestPrintPostScriptFallback(t *testing.T) {
	cfg := defaultSettings()
	cfg.LineNumbers = true
	job := buildPrintJob("note.txt", "alpha\tbeta\nsecond\n", cfg)
	ps := formatPrintJobPostScript(job)
	for _, want := range []string{
		"%!PS-Adobe-3.0", "%%Pages: 1", "%%BoundingBox: 0 0 612 792",
		"%%Page: 1 1", "showpage", "%%EOF", "setrgbcolor", "findfont",
		"(alpha) show", "(beta) show", "1   ",
	} {
		if !strings.Contains(ps, want) {
			t.Errorf("PostScript output missing %q:\n%s", want, ps)
		}
	}
	if strings.Contains(ps, "\t") {
		t.Errorf("PostScript output contains a raw tab character")
	}

	// Multi-page documents emit one showpage per layout page.
	var longText strings.Builder
	for i := 0; i < 150; i++ {
		fmt.Fprintf(&longText, "line %03d with enough text to fill the page\n", i)
	}
	longJob := buildPrintJob("long.txt", longText.String(), cfg)
	psLong := formatPrintJobPostScript(longJob)
	pages := strings.Count(psLong, "showpage")
	if pages < 2 || !strings.Contains(psLong, fmt.Sprintf("%%%%Pages: %d", pages)) {
		t.Errorf("long PostScript pages = %d, header/trailer mismatch:\n%s", pages, psLong[:min(len(psLong), 300)])
	}

	// Syntax styles select Courier variants and token backgrounds fill spans.
	cfg.CustomStyle = true
	cfg.StyleColors = defaultStyleColors()
	ka := cfg.StyleColors.Attributes["keyword"]
	ka.Background = "#000000"
	cfg.StyleColors.Attributes["keyword"] = ka
	styledJob := buildPrintJob("code.go", "package main\n", cfg)
	styledJob.Language = languageForFile("main.go", "")
	psStyled := formatPrintJobPostScript(styledJob)
	if !strings.Contains(psStyled, "Courier-Bold") {
		t.Errorf("styled PostScript missing bold keyword font:\n%s", psStyled)
	}
	if !strings.Contains(psStyled, "rectfill") || !strings.Contains(psStyled, "0.0000 0.0000 0.0000 setrgbcolor") {
		t.Errorf("styled PostScript missing black background rectfill:\n%s", psStyled)
	}

	if got := formatPrintJobPostScript(printJob{}); got != "" {
		t.Errorf("empty PostScript job = %q, want empty", got)
	}
}

// TestPureGoPrintPreview checks the non-GDI preview renderer used on
// non-Windows platforms: paper-sized bitmaps at 96 and 192 DPI, visible dark
// text, empty-job nil, and EscSeq per-span blue background with yellow bold
// foreground pixels.
func TestPureGoPrintPreview(t *testing.T) {
	cfg := defaultSettings()
	paper := printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}
	job := buildPrintJob("note.txt", "hello world\nsecond line\n", cfg)
	imgs := renderPrintPreviewPureGo(job, paper, job.Margins, 96)
	if len(imgs) != 1 {
		t.Fatalf("pure-Go preview pages = %d, want 1", len(imgs))
	}
	b := imgs[0].Bounds()
	if b.Dx() != 816 || b.Dy() != 1056 {
		t.Errorf("pure-Go 96-DPI preview size = %dx%d, want 816x1056", b.Dx(), b.Dy())
	}
	if r, g, bl, _ := imgs[0].At(0, 0).RGBA(); r < 0xf000 || g < 0xf000 || bl < 0xf000 {
		t.Errorf("pure-Go preview corner is not white")
	}
	dark := 0
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			r, g, bl, _ := imgs[0].At(x, y).RGBA()
			if r < 0x8000 || g < 0x8000 || bl < 0x8000 {
				dark++
			}
		}
	}
	if dark < 50 {
		t.Errorf("pure-Go preview has %d non-white pixels, want rendered text", dark)
	}
	firstNonWhite := func(img image.Image) (int, int, bool) {
		bb := img.Bounds()
		for y := bb.Min.Y; y < bb.Max.Y; y++ {
			for x := bb.Min.X; x < bb.Max.X; x++ {
				r, g, bl, _ := img.At(x, y).RGBA()
				if r < 0xf000 || g < 0xf000 || bl < 0xf000 {
					return x, y, true
				}
			}
		}
		return 0, 0, false
	}
	if x, y, ok := firstNonWhite(imgs[0]); !ok || x < 96 || y < 96 {
		t.Errorf("pure-Go 96-DPI first ink at (%d,%d) ok=%v, want inside 1-inch margins", x, y, ok)
	}
	hi := renderPrintPreviewPureGo(job, paper, job.Margins, previewRenderDPI)
	if len(hi) != 1 || hi[0].Bounds().Dx() != 1632 || hi[0].Bounds().Dy() != 2112 {
		t.Fatalf("pure-Go 192-DPI preview size = %v, want 1632x2112", hi[0].Bounds())
	}
	if x, y, ok := firstNonWhite(hi[0]); !ok || x < previewRenderDPI || y < previewRenderDPI {
		t.Errorf("pure-Go 192-DPI first ink at (%d,%d) ok=%v, want inside 1-inch margins (>=192)", x, y, ok)
	}
	if _, _, ok := firstNonWhite(hi[0]); !ok {
		t.Errorf("pure-Go 192-DPI preview has no ink")
	}

	escJob := buildPrintJob("x.esc", "\x1b[44;33;1mAA\x1b[0m\n", cfg)
	escJob.Language = languageForFile("x.esc", "")
	escImgs := renderPrintPreviewPureGo(escJob, paper, escJob.Margins, 96)
	if len(escImgs) != 1 {
		t.Fatalf("pure-Go EscSeq preview pages = %d, want 1", len(escImgs))
	}
	blue, yellow := 0, 0
	eb := escImgs[0].Bounds()
	for y := 0; y < eb.Dy(); y++ {
		for x := 0; x < eb.Dx(); x++ {
			r, g, bl, _ := escImgs[0].At(x, y).RGBA()
			ri, gi, bi := int(r>>8), int(g>>8), int(bl>>8)
			if bi > ri+80 && bi > gi+80 {
				blue++
			}
			if ri > 200 && gi > 200 && bi < 100 {
				yellow++
			}
		}
	}
	if blue < 100 || yellow < 5 {
		t.Errorf("pure-Go EscSeq preview pixels: blue=%d yellow=%d, want blue background and yellow bold text", blue, yellow)
	}

	if got := renderPrintPreviewPureGo(printJob{}, paper, pageMargins{}, 96); got != nil {
		t.Errorf("empty pure-Go preview = %v, want nil", got)
	}
}

func TestPageSetupOpensNativeDialogAndPersistsMargins(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1360, 860)
	var gotCurrent pageMargins
	calls := 0
	a.nativePageSetup = func(owner uintptr, cur pageMargins) (pageMargins, bool, error) {
		calls++
		gotCurrent = cur
		return pageMargins{Left: 800, Top: 900, Right: 1000, Bottom: 1100}, true, nil
	}
	if !a.runCommand("file.pageSetup") {
		t.Fatalf("file.pageSetup command missing or disabled")
	}
	if calls != 1 {
		t.Fatalf("native PageSetupDlg called %d times, want 1", calls)
	}
	if gotCurrent != (pageMargins{1000, 1000, 1000, 1000}) {
		t.Errorf("initial Page Setup margins = %+v, want BowPad default 1 inch per side", gotCurrent)
	}
	if tt.HasText("Columns per page") || tt.HasText("Custom print command") {
		t.Errorf("Page Setup should open the native dialog directly, not the old character-grid dialog: %q", tt.Texts())
	}
	if got := (pageMargins{a.cfg.PrintPageMarginLeft, a.cfg.PrintPageMarginTop, a.cfg.PrintPageMarginRight, a.cfg.PrintPageMarginBottom}); got != (pageMargins{800, 900, 1000, 1100}) {
		t.Errorf("stored page margins = %+v, want 800/900/1000/1100", got)
	}
	loaded := loadSettings(a.configDir)
	if loaded.PrintPageMarginLeft != 800 || loaded.PrintPageMarginTop != 900 || loaded.PrintPageMarginRight != 1000 || loaded.PrintPageMarginBottom != 1100 {
		t.Errorf("page margins not persisted: %+v", loaded)
	}
	if got := a.toastText.Peek(); got != "Printer page margins updated" {
		t.Errorf("toast = %q", got)
	}

	// The next invocation receives the stored margins; canceling leaves them
	// unchanged.
	a.nativePageSetup = func(owner uintptr, cur pageMargins) (pageMargins, bool, error) {
		gotCurrent = cur
		return pageMargins{Left: 2000}, false, nil
	}
	a.openPageSetup()
	if gotCurrent != (pageMargins{800, 900, 1000, 1100}) {
		t.Errorf("second Page Setup current margins = %+v", gotCurrent)
	}
	if got := (pageMargins{a.cfg.PrintPageMarginLeft, a.cfg.PrintPageMarginTop, a.cfg.PrintPageMarginRight, a.cfg.PrintPageMarginBottom}); got != (pageMargins{800, 900, 1000, 1100}) {
		t.Errorf("canceled Page Setup changed margins to %+v", got)
	}

	// Dialog errors are reported instead of changing settings.
	a.nativePageSetup = func(owner uintptr, cur pageMargins) (pageMargins, bool, error) {
		return pageMargins{}, false, errors.New("page setup failed")
	}
	a.openPageSetup()
	if got := a.toastText.Peek(); !strings.Contains(got, "page setup failed") {
		t.Errorf("Page Setup error toast = %q", got)
	}
	if a.cfg.PrintPageMarginLeft != 800 {
		t.Errorf("failed Page Setup changed margins: %+v", a.cfg)
	}
}

func TestPrintPreviewAndPrintActive(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	content := "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu\nline two\nline three\nline four\nline five\nline six\nline seven\nline eight\nline nine\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.openPath(path); err != nil {
		t.Fatal(err)
	}
	next := a.cfg
	next.PrintPageMarginLeft, next.PrintPageMarginTop, next.PrintPageMarginRight, next.PrintPageMarginBottom = 1000, 1000, 1000, 1000
	a.setSettings(next)
	a.printerInfo = func() (printerPaper, error) {
		return printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}, nil
	}

	// With no image renderer, the preview dialog uses the text fallback
	// generated by the same BowPad layout engine.
	a.renderPrintPreview = nil
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Tool"); err != nil {
		t.Fatalf("click Tool tab: %v", err)
	}
	if err := tt.Click("Print Preview"); err != nil {
		t.Fatalf("open Print Preview: %v", err)
	}
	if !a.printPreviewOpen.Peek() {
		t.Fatal("Print Preview dialog did not open")
	}
	preview := a.printPreviewText.Peek()
	for _, want := range []string{"1   alpha beta", "9   line nine", "line four"} {
		if !strings.Contains(preview, want) {
			t.Errorf("text print preview missing %q:\n%s", want, preview)
		}
	}
	if strings.Contains(preview, "Page 1 of") {
		t.Errorf("text preview contains invented footer text:\n%s", preview)
	}
	if len(a.previewImages.Peek()) != 0 {
		t.Errorf("preview images = %d, want 0 for text fallback", len(a.previewImages.Peek()))
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("close Print Preview: %v", err)
	}
	if a.printPreviewOpen.Peek() {
		t.Errorf("Print Preview stayed open")
	}

	// With a GDI renderer, the same job is sent to renderPrintPreview and
	// its pages drive the preview navigation. The page label uses effective
	// margins clamped against the printer's unprintable area.
	var gotJob printJob
	var gotPaper printerPaper
	var gotMargins pageMargins
	renderCalls := 0
	a.renderPrintPreview = func(job printJob, paper printerPaper, margins pageMargins) []image.Image {
		renderCalls++
		gotJob, gotPaper, gotMargins = job, paper, margins
		return []image.Image{
			image.NewRGBA(image.Rect(0, 0, 85, 110)),
			image.NewRGBA(image.Rect(0, 0, 85, 110)),
		}
	}
	a.openPrintPreview()
	tt.Frame()
	if renderCalls != 1 {
		t.Fatalf("renderPrintPreview called %d times, want 1", renderCalls)
	}
	if gotPaper.Name != "Test Printer" || gotPaper.Width != 8500 || gotPaper.Height != 11000 {
		t.Errorf("preview paper = %+v", gotPaper)
	}
	if gotMargins != (pageMargins{1000, 1000, 1000, 1000}) || gotJob.Margins != gotMargins {
		t.Errorf("preview margins job=%+v arg=%+v", gotJob.Margins, gotMargins)
	}
	if gotJob.Title != "note.txt" || gotJob.FontFamily != "Consolas" || gotJob.FontPointSize != 11 ||
		!gotJob.LineNumbers || gotJob.TabSize != 4 || gotJob.Selection {
		t.Errorf("preview job = %+v", gotJob)
	}
	if got := len(a.previewImages.Peek()); got != 2 {
		t.Fatalf("preview images = %d, want 2", got)
	}
	if got := a.previewPaper.Peek(); !strings.Contains(got, "Test Printer") || !strings.Contains(got, "8.50 × 11.00") {
		t.Errorf("preview paper label = %q", got)
	}
	if !tt.HasText("Page 1 of 2") {
		t.Errorf("preview page label missing: %q", tt.Texts())
	}
	if err := tt.Click("Next Page"); err != nil {
		t.Fatalf("click Next Page: %v", err)
	}
	if a.previewPage.Peek() != 1 || !tt.HasText("Page 2 of 2") {
		t.Errorf("after Next Page: index=%d texts=%q", a.previewPage.Peek(), tt.Texts())
	}
	if err := tt.Click("Prev Page"); err != nil {
		t.Fatalf("click Prev Page: %v", err)
	}
	if a.previewPage.Peek() != 0 {
		t.Errorf("after Prev Page: index=%d, want 0", a.previewPage.Peek())
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("close preview: %v", err)
	}
}

// TestPrintJobCapturesLanguageAndStyles verifies the UI path hands the active
// document's syntax language and the current syntax style table to printing,
// so the selected printer/preview can lay out and render styled spans.
// TestWrapIndentToggleAndPrintJob checks the persisted wrap-indent setting and
// that it reaches both the editor state and print jobs.
func TestWrapIndentToggleAndPrintJob(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	if a.cfg.WrapIndent || d.St.WrapIndent != editor.WrapIndentNone {
		t.Fatalf("default wrap indent: cfg=%v state=%v, want false/None", a.cfg.WrapIndent, d.St.WrapIndent)
	}
	if !a.runCommand("view.wrapIndent") {
		t.Fatal("view.wrapIndent command not found")
	}
	if !a.cfg.WrapIndent || d.St.WrapIndent != editor.WrapIndentSame {
		t.Errorf("after toggle: cfg=%v state=%v, want true/Same", a.cfg.WrapIndent, d.St.WrapIndent)
	}
	if loaded := loadSettings(a.configDir); !loaded.WrapIndent {
		t.Errorf("wrap indent not persisted")
	}
	var got printJob
	a.nativePrint = func(owner uintptr, job printJob) (bool, error) {
		got = job
		return true, nil
	}
	a.printPath = func(p string) error { return nil }
	// printActive saves untitled documents through Save As first; give it a path.
	path := filepath.Join(t.TempDir(), "x.txt")
	if err := os.WriteFile(path, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.openPath(path); err != nil {
		t.Fatal(err)
	}
	a.printActive()
	if !got.WrapIndent {
		t.Errorf("print job WrapIndent = false, want true from settings")
	}
	if !a.runCommand("view.wrapIndent") || a.cfg.WrapIndent {
		t.Errorf("second toggle did not turn wrap indent off: cfg=%v", a.cfg.WrapIndent)
	}
}

// TestWrapIndentDeeperAlternative checks the supported MyGo WrapIndentDeeper
// alternative to BowPad's half-tab base indent: enabling it turns wrap indent
// on, selects editor.WrapIndentDeeper, persists both settings, passes them to
// printJob and adds TabSize columns to the leading-space print indent (clamped
// to half the wrap width), matching editor.view.wrapIndent.
// TestFontBoldItalicCommandsAndPrint checks BowPad's View/FontBold and
// View/FontItalic ribbon font controls: the commands toggle and persist the
// base font style, update every open editor's editor.Font weight/italic, and
// carry bold/italic into print styles, PostScript font selection and the pure
// Go preview renderer.
func TestFontBoldItalicCommandsAndPrint(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	if a.cfg.FontBold || a.cfg.FontItalic || d.St.Font.Weight != 400 || d.St.Font.Italic {
		t.Fatalf("default font style: cfg=%v/%v weight=%d italic=%v, want false/false/400/false",
			a.cfg.FontBold, a.cfg.FontItalic, d.St.Font.Weight, d.St.Font.Italic)
	}
	if !a.runCommand("view.fontBold") {
		t.Fatal("view.fontBold command not found")
	}
	if !a.cfg.FontBold || a.cfg.FontItalic || d.St.Font.Weight != 700 || d.St.Font.Italic {
		t.Fatalf("after bold: cfg=%v/%v weight=%d italic=%v, want true/false/700/false",
			a.cfg.FontBold, a.cfg.FontItalic, d.St.Font.Weight, d.St.Font.Italic)
	}
	if loaded := loadSettings(a.configDir); !loaded.FontBold || loaded.FontItalic {
		t.Errorf("bold not persisted: %+v", loaded)
	}
	if !a.runCommand("view.fontItalic") {
		t.Fatal("view.fontItalic command not found")
	}
	if !a.cfg.FontBold || !a.cfg.FontItalic || d.St.Font.Weight != 700 || !d.St.Font.Italic {
		t.Fatalf("after italic: cfg=%v/%v weight=%d italic=%v, want true/true/700/true",
			a.cfg.FontBold, a.cfg.FontItalic, d.St.Font.Weight, d.St.Font.Italic)
	}
	if loaded := loadSettings(a.configDir); !loaded.FontBold || !loaded.FontItalic {
		t.Errorf("italic not persisted: %+v", loaded)
	}

	job := buildPrintJob("x.txt", "plain text\n", a.cfg)
	if !job.FontBold || !job.FontItalic {
		t.Fatalf("print job font style = %v/%v, want true/true", job.FontBold, job.FontItalic)
	}
	base := bowPadDefaultPrintStyles()
	styled := applyPrintBaseFontStyle(base, job.FontBold, job.FontItalic)
	for _, kind := range printTokenKinds {
		st := styled.StyleFor(kind)
		if !st.Bold || !st.Italic {
			t.Errorf("token kind %v base font style = bold %v italic %v, want both true", kind, st.Bold, st.Italic)
		}
	}
	if base.StyleFor(editor.TokenText).Bold || base.StyleFor(editor.TokenText).Italic {
		t.Errorf("applyPrintBaseFontStyle mutated the source table")
	}
	if same := applyPrintBaseFontStyle(base, false, false); len(same) != len(base) {
		t.Errorf("no-op base font style copied table")
	}
	if plain := applyPrintBaseFontStyle(base, true, false); !plain.StyleFor(editor.TokenText).Bold || plain.StyleFor(editor.TokenText).Italic {
		t.Errorf("bold-only base style = %+v", plain.StyleFor(editor.TokenText))
	}
	if italic := applyPrintBaseFontStyle(base, false, true); italic.StyleFor(editor.TokenText).Bold || !italic.StyleFor(editor.TokenText).Italic {
		t.Errorf("italic-only base style = %+v", italic.StyleFor(editor.TokenText))
	}

	// PostScript fallback picks Courier-BoldOblique from the base font style.
	ps := formatPrintJobPostScript(job)
	if !strings.Contains(ps, "Courier-BoldOblique") {
		t.Errorf("PostScript with bold+italic base font lacks Courier-BoldOblique:\n%s", ps)
	}
	// The pure-Go preview accepts the base bold/italic faces and still renders.
	paper := printerPaper{Name: "Test Printer", Width: 8500, Height: 11000}
	imgs := renderPrintPreviewPureGo(job, paper, job.Margins, 96)
	if len(imgs) != 1 || imgs[0].Bounds().Dx() != 816 || imgs[0].Bounds().Dy() != 1056 {
		t.Fatalf("bold+italic pure-Go preview = %d pages, want 1 page 816x1056", len(imgs))
	}
	dark := 0
	for y := 0; y < 1056; y++ {
		for x := 0; x < 816; x++ {
			r, g, bl, _ := imgs[0].At(x, y).RGBA()
			if r < 0x8000 || g < 0x8000 || bl < 0x8000 {
				dark++
			}
		}
	}
	if dark < 50 {
		t.Errorf("bold+italic pure-Go preview has %d ink pixels, want rendered text", dark)
	}

	if !a.runCommand("view.fontBold") || a.cfg.FontBold || d.St.Font.Weight != 400 || !d.St.Font.Italic {
		t.Errorf("bold off: cfg=%v weight=%d italic=%v, want false/400/true", a.cfg.FontBold, d.St.Font.Weight, d.St.Font.Italic)
	}
	if !a.runCommand("view.fontItalic") || a.cfg.FontItalic || d.St.Font.Italic {
		t.Errorf("italic off: cfg=%v italic=%v, want false/false", a.cfg.FontItalic, d.St.Font.Italic)
	}
}

func TestWrapIndentDeeperAlternative(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	if a.cfg.WrapIndent || a.cfg.WrapIndentDeeper || d.St.WrapIndent != editor.WrapIndentNone {
		t.Fatalf("default wrap indent: cfg=%v/%v state=%v, want false/false/None", a.cfg.WrapIndent, a.cfg.WrapIndentDeeper, d.St.WrapIndent)
	}
	if !a.runCommand("view.wrapIndentDeeper") {
		t.Fatal("view.wrapIndentDeeper command not found")
	}
	if !a.cfg.WrapIndent || !a.cfg.WrapIndentDeeper || d.St.WrapIndent != editor.WrapIndentDeeper {
		t.Fatalf("after deeper toggle: cfg=%v/%v state=%v, want true/true/Deeper", a.cfg.WrapIndent, a.cfg.WrapIndentDeeper, d.St.WrapIndent)
	}
	loaded := loadSettings(a.configDir)
	if !loaded.WrapIndent || !loaded.WrapIndentDeeper {
		t.Errorf("deeper wrap indent not persisted: %+v", loaded)
	}
	job := buildPrintJob("x", "x\n", a.cfg)
	if !job.WrapIndent || !job.WrapIndentDeeper {
		t.Errorf("print job deeper wrap = %v/%v, want true/true", job.WrapIndent, job.WrapIndentDeeper)
	}

	m := fixedPrintMetrics(10) // 10px cells, tab width 4
	text := "  abcdefghijklmnopqrstuvwxyz0123456789"
	deeper, err := layoutPrintDocument(text, bodyGeometry(300, 1000), m, printOptions{TabSize: 4, WrapIndent: true, WrapIndentDeeper: true})
	if err != nil {
		t.Fatal(err)
	}
	drows := deeper.Pages[0]
	if len(drows) < 2 || drows[1].Indent != 60 {
		t.Errorf("deeper wrap-indent rows = %+v, want continuation indent 60px (2 spaces + 4 TabSize cells)", drows)
	}
	capped, err := layoutPrintDocument(strings.Repeat(" ", 20)+strings.Repeat("x", 30), bodyGeometry(300, 1000), m, printOptions{TabSize: 4, WrapIndent: true, WrapIndentDeeper: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(capped.Pages[0]) < 2 || capped.Pages[0][1].Indent != 145 {
		t.Errorf("capped deeper wrap-indent rows = %+v, want continuation indent 145px", capped.Pages[0])
	}

	// Turning the deeper mode off falls back to WrapIndentSame while keeping
	// wrap indent enabled.
	if !a.runCommand("view.wrapIndentDeeper") || !a.cfg.WrapIndent || a.cfg.WrapIndentDeeper || d.St.WrapIndent != editor.WrapIndentSame {
		t.Errorf("deeper off: cfg=%v/%v state=%v, want true/false/Same", a.cfg.WrapIndent, a.cfg.WrapIndentDeeper, d.St.WrapIndent)
	}
	if !a.runCommand("view.wrapIndent") || a.cfg.WrapIndent || d.St.WrapIndent != editor.WrapIndentNone {
		t.Errorf("wrap off: cfg=%v state=%v, want false/None", a.cfg.WrapIndent, d.St.WrapIndent)
	}
}

func TestPrintJobCapturesLanguageAndStyles(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	if err := os.WriteFile(path, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.openPath(path); err != nil {
		t.Fatal(err)
	}
	var got printJob
	a.nativePrint = func(owner uintptr, job printJob) (bool, error) {
		got = job
		return true, nil
	}
	a.printActive()
	if got.Language == nil || languageName(got.Language) != "Go" {
		t.Fatalf("print job language = %v, want Go", got.Language)
	}
	kw := got.Styles.StyleFor(editor.TokenKeyword)
	if kw.Color != 0x0000ff || !kw.Bold {
		t.Errorf("print job keyword style = %+v, want BowPad #0000ff bold", kw)
	}
	layout, err := layoutPrintJobWithMetrics(got, letterPrintGeometry(got.Margins), syntheticPrintMetrics(got.FontPointSize))
	if err != nil {
		t.Fatal(err)
	}
	rows := layout.Pages[0]
	if len(rows) == 0 || len(rows[0].Spans) == 0 || rows[0].Spans[0] != (printSpan{Kind: editor.TokenKeyword, Text: "package"}) {
		t.Fatalf("Go print job first row spans = %+v, want keyword package", rows)
	}
}

func TestPrintActiveNativeDialogAndFallback(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	content := "alpha\nbeta\ngamma\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	next := a.cfg
	next.PrintPageMarginLeft, next.PrintPageMarginTop, next.PrintPageMarginRight, next.PrintPageMarginBottom = 800, 900, 1000, 1100
	a.setSettings(next)

	var gotJob printJob
	var gotOwner uintptr
	calls := 0
	a.nativePrint = func(owner uintptr, job printJob) (bool, error) {
		calls++
		gotOwner, gotJob = owner, job
		return true, nil
	}
	a.printPath = func(p string) error {
		t.Errorf("printPath should not run when a native print dialog is available: %s", p)
		return nil
	}
	a.printActive()
	if calls != 1 {
		t.Fatalf("nativePrint called %d times, want 1", calls)
	}
	if gotOwner != 0 {
		t.Errorf("owner = %#x, want 0 when headless", gotOwner)
	}
	if gotJob.Title != "note.txt" || gotJob.Selection || gotJob.Text != content {
		t.Fatalf("print job = title %q selection %v text %q", gotJob.Title, gotJob.Selection, gotJob.Text)
	}
	if gotJob.Margins != (pageMargins{800, 900, 1000, 1100}) {
		t.Errorf("print job margins = %+v", gotJob.Margins)
	}
	if gotJob.FontFamily != "Consolas" || gotJob.FontPointSize != 11 || !gotJob.LineNumbers || gotJob.TabSize != 4 {
		t.Errorf("print job font/layout settings = %+v", gotJob)
	}
	if got := a.toastText.Peek(); got != "Sent note.txt to the printer" {
		t.Errorf("toast = %q", got)
	}

	// Printing a selection sends only the selected text and marks the job.
	d.St.Select(0, 10) // "alpha\nbeta"
	gotJob = printJob{}
	a.nativePrint = func(owner uintptr, job printJob) (bool, error) {
		gotJob = job
		return true, nil
	}
	a.printActive()
	if !gotJob.Selection {
		t.Errorf("selection print job not marked as a selection")
	}
	if gotJob.Text != content || gotJob.SelectionStart != 0 || gotJob.SelectionEnd != 10 {
		t.Errorf("selection print job range = %d..%d text %q, want 0..10 in the full buffer", gotJob.SelectionStart, gotJob.SelectionEnd, gotJob.Text)
	}
	// The selection covers "alpha\nbeta" (offsets 0..10); Scintilla-style
	// selection printing prints those whole display rows with original line
	// numbers and leaves gamma out.
	selText := formatPrintJobText(gotJob)
	if selText != "    1   alpha\n    2   beta\n" {
		t.Errorf("selection formatted print text = %q, want only lines 1-2", selText)
	}
	if strings.Contains(selText, "gamma") {
		t.Errorf("selection print text includes unselected line gamma: %q", selText)
	}

	// Print Now uses the default-printer path (PD_RETURNDEFAULT) rather than
	// the print dialog.
	nowCalls := 0
	a.nativePrint = func(owner uintptr, job printJob) (bool, error) {
		t.Errorf("nativePrint (dialog) called by Print Now")
		return false, nil
	}
	a.nativePrintDefault = func(owner uintptr, job printJob) (bool, error) {
		nowCalls++
		gotJob = job
		return true, nil
	}
	a.printNow()
	if nowCalls != 1 || gotJob.Title != "note.txt" || !gotJob.Selection {
		t.Errorf("Print Now calls=%d job=%+v", nowCalls, gotJob)
	}
	if got := a.toastText.Peek(); got != "Sent note.txt to the printer" {
		t.Errorf("Print Now toast = %q", got)
	}

	// Canceling the dialog reports it without an error; printer errors are
	// reported through the error message.
	a.nativePrint = func(owner uintptr, job printJob) (bool, error) { return false, nil }
	a.printActive()
	if got := a.toastText.Peek(); got != "Print canceled" {
		t.Errorf("cancel message = %q, want Print canceled", got)
	}
	a.nativePrint = func(owner uintptr, job printJob) (bool, error) {
		return false, errors.New("no default printer is installed")
	}
	a.printActive()
	if got := a.toastText.Peek(); !strings.Contains(got, "no default printer is installed") {
		t.Errorf("error message = %q", got)
	}

	// Without native printing, the fallback writes the BowPad-layout text
	// (line numbers, wrapped rows, form feeds) and hands it to printPath.
	a.nativePrint = nil
	a.nativePrintDefault = nil
	d.St.Select(0, 0)
	var printedPath, printedContent string
	a.printPath = func(p string) error {
		printedPath = p
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		printedContent = string(b)
		return nil
	}
	a.printActive()
	if printedPath == "" || printedPath == path {
		t.Fatalf("printPath got %q, want a temporary formatted copy", printedPath)
	}
	for _, want := range []string{"    1   alpha", "    2   beta", "    3   gamma", "    4   "} {
		if !strings.Contains(printedContent, want) {
			t.Errorf("fallback print text missing %q:\n%s", want, printedContent)
		}
	}
	if strings.Contains(printedContent, "Page 1 of") || strings.Contains(printedContent, "note.txt") {
		t.Errorf("fallback print text has an invented header/footer:\n%s", printedContent)
	}
}
