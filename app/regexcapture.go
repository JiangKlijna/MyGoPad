package app

import (
	"fmt"
	"regexp"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// regexCaptureText runs pattern over text and formats every match with
// format. The format understands the usual regexp expansions ($1, ${name},
// $0) and BowPad's $& for the whole match. addNewline appends a newline after
// each expansion.
func regexCaptureText(text, pattern, format string, ignoreCase, dotAll, addNewline bool) (string, int, error) {
	if pattern == "" {
		return "", 0, fmt.Errorf("enter a regular expression")
	}
	expr := pattern
	if ignoreCase {
		expr = "(?i)" + expr
	}
	if dotAll {
		expr = "(?s)" + expr
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return "", 0, fmt.Errorf("invalid regular expression: %v", err)
	}
	if format == "" {
		format = "$&"
	}
	format = strings.ReplaceAll(format, "$&", "${0}")
	matches := re.FindAllStringSubmatchIndex(text, -1)
	var b strings.Builder
	for _, m := range matches {
		b.Write(re.ExpandString(nil, format, text, m))
		if addNewline {
			b.WriteByte('\n')
		}
	}
	return b.String(), len(matches), nil
}

// openRegexCapture shows the Regex Capture dialog with empty results.
func (a *App) openRegexCapture() {
	a.regexResult.Set("")
	a.regexInfo.Set("")
	a.regexOpen.Set(true)
}

// runRegexCapture computes the capture preview from the active document.
func (a *App) runRegexCapture() {
	d := a.activeDoc()
	if d == nil {
		return
	}
	text := d.Buf.String()
	if sel := d.St.SelectedText(); sel != "" {
		text = sel
	}
	out, n, err := regexCaptureText(text, a.regexPattern.Peek(), a.regexFormat.Peek(),
		a.regexCase.Peek(), a.regexDotAll.Peek(), a.regexAddNewline.Peek())
	if err != nil {
		a.regexResult.Set("")
		a.regexInfo.Set(err.Error())
		return
	}
	a.regexResult.Set(out)
	if n == 0 {
		a.regexInfo.Set("No matches")
		return
	}
	a.regexInfo.Set(fmt.Sprintf("Captured %d match(es)", n))
}

// insertRegexResult inserts the captured text at the active caret and closes
// the dialog.
func (a *App) insertRegexResult() {
	d := a.activeDoc()
	if d == nil || d.ReadOnly || d.St.ReadOnly {
		a.regexInfo.Set("The active document is read-only")
		return
	}
	out := a.regexResult.Peek()
	if out == "" {
		a.regexInfo.Set("Nothing to insert; run Capture first")
		return
	}
	d.St.Insert(out)
	a.regexOpen.Set(false)
	a.toast("Inserted captured text")
}

// copyRegexResult copies the captured text to the clipboard.
func (a *App) copyRegexResult() {
	out := a.regexResult.Peek()
	if out == "" {
		a.regexInfo.Set("Nothing to copy; run Capture first")
		return
	}
	a.setClipboard(out)
	a.regexInfo.Set("Copied captured text to the clipboard")
}

// regexCaptureDialog renders the Regex Capture dialog.
func (a *App) regexCaptureDialog() {
	ui.Dialog(a.regexOpen, func(panel ui.Element) {
		panel.Label("Regex Capture")
		panel.Style(s.Width(680), s.Height(620), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icRegex, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Regex Capture").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Regex Capture").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.regexOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Column().Style(s.Gap(5), s.Width(s.Fill)).Children(func() {
			ui.Text("Regular expression").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.regexPattern).Placeholder(`e.g. (\w+)=(\d+)`).
				OnSubmit(a.runRegexCapture).Label("Regular expression").AutoFocus().Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Gap(5), s.Width(s.Fill)).Children(func() {
			ui.Text("Capture format").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.regexFormat).Placeholder("$& whole match, $1 first group, ${name} named group").
				OnSubmit(a.runRegexCapture).Label("Capture format").Style(s.Width(s.Fill))
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Checkbox(a.regexCase, "Ignore case").Label("Ignore case")
			ui.Checkbox(a.regexDotAll, "Dot matches newline").Label("Dot matches newline")
			ui.Checkbox(a.regexAddNewline, "Add newline after each match").Label("Add newline after each match")
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.PrimaryButton("Capture").OnClick(a.runRegexCapture)
			ui.Button("Copy").OnClick(a.copyRegexResult)
			ui.Button("Insert at Cursor").OnClick(a.insertRegexResult)
			ui.Box().Style(s.Grow(1))
			ui.Text(a.regexInfo).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(s.Palette.Background), s.Radius(6),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			if a.regexResult.Peek() == "" {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(4)).Children(func() {
					ui.Text("Captured text appears here").Style(s.TextColor(s.Palette.TextMuted))
					ui.Text("Uses the selection when there is one, otherwise the whole document.").
						Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			}
			ui.TextArea(a.regexResult).ReadOnly(true).Label("Captured text preview").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
		})
	})
}
