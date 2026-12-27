package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRegexCaptureText(t *testing.T) {
	cases := []struct {
		name                   string
		text, pat, format      string
		ignoreCase, dotAll, nl bool
		want                   string
		count                  int
	}{
		{
			name: "groups and whole match",
			text: "a=1 b=22", pat: `(\w+)=(\d+)`, format: "$2:$1 ($&);",
			want: "1:a (a=1);22:b (b=22);", count: 2,
		},
		{
			name: "named groups",
			text: "name=Ada lang=Go", pat: `(?P<k>\w+)=(?P<v>\w+)`, format: "${v}=${k}\n",
			want: "Ada=name\nGo=lang\n", count: 2,
		},
		{
			name: "default format is the whole match",
			text: "x 12 y 345", pat: `\d+`, format: "",
			want: "12345", count: 2,
		},
		{
			name: "ignore case",
			text: "Foo foo FOO", pat: "foo", format: "[$&]", ignoreCase: true,
			want: "[Foo][foo][FOO]", count: 3,
		},
		{
			name: "dot all",
			text: "a\nb a\nb", pat: "a.b", format: "x", dotAll: true,
			want: "xx", count: 2,
		},
		{
			name: "dot does not cross newline by default",
			text: "a\nb", pat: "a.b", format: "x",
			want: "", count: 0,
		},
		{
			name: "add newline after each match",
			text: "x y z", pat: `\w`, format: "[$&]", nl: true,
			want: "[x]\n[y]\n[z]\n", count: 3,
		},
		{
			name: "no matches",
			text: "abc", pat: `\d+`, format: "$&",
			want: "", count: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, n, err := regexCaptureText(tc.text, tc.pat, tc.format, tc.ignoreCase, tc.dotAll, tc.nl)
			if err != nil {
				t.Fatalf("regexCaptureText error: %v", err)
			}
			if got != tc.want || n != tc.count {
				t.Errorf("regexCaptureText = %q, %d matches; want %q, %d", got, n, tc.want, tc.count)
			}
		})
	}
	if _, _, err := regexCaptureText("x", "", "$&", false, false, false); err == nil {
		t.Errorf("empty pattern should be an error")
	}
	if _, _, err := regexCaptureText("x", "(", "$&", false, false, false); err == nil || !strings.Contains(err.Error(), "invalid regular expression") {
		t.Errorf("invalid pattern error = %v", err)
	}
}

func TestRegexCaptureDialogCaptureCopyAndInsert(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("id=10\nid=20\n")
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("Regex Capture"); err != nil {
		t.Fatalf("open Regex Capture from the ribbon: %v", err)
	}
	if !a.regexOpen.Peek() {
		t.Fatal("Regex Capture dialog did not open")
	}
	if !tt.HasText("Captured text appears here") {
		t.Fatalf("dialog content missing: %q", tt.Texts())
	}
	// The pattern field has focus, so typing fills it.
	tt.Type(`id=(\d+)`)
	if err := tt.Click("Add newline after each match"); err != nil {
		t.Fatalf("toggle newline option: %v", err)
	}
	if err := tt.Click("Capture"); err != nil {
		t.Fatalf("click Capture: %v", err)
	}
	if got := a.regexResult.Peek(); got != "id=10\nid=20\n" {
		t.Errorf("captured text = %q, want whole matches each on its own line", got)
	}
	if !strings.Contains(a.regexInfo.Peek(), "Captured 2 match") {
		t.Errorf("capture info = %q", a.regexInfo.Peek())
	}
	if !tt.HasText("Captured 2 match(es)") {
		t.Errorf("match count not shown in the dialog: %q", tt.Texts())
	}

	// Insert at the caret appends the captured text and closes the dialog.
	if err := tt.Click("Insert at Cursor"); err != nil {
		t.Fatalf("click Insert at Cursor: %v", err)
	}
	if a.regexOpen.Peek() {
		t.Errorf("dialog stayed open after inserting")
	}
	if got := d.Buf.String(); strings.Count(got, "id=10\nid=20\n") != 2 {
		t.Errorf("buffer after insert = %q, want the captured text inserted", got)
	}

	// Copy puts the captured text on the clipboard; the format field accepts
	// capture group references.
	d.Buf.Reset("id=10\nid=20\n")
	copied := ""
	a.writeClipboard = func(s string) { copied = s }
	a.regexPattern.Set(`id=(\d+)`)
	a.regexFormat.Set("$1")
	a.regexAddNewline.Set(false)
	a.openRegexCapture()
	tt.Frame()
	if err := tt.Click("Capture"); err != nil {
		t.Fatalf("Capture: %v", err)
	}
	if got := a.regexResult.Peek(); got != "1020" {
		t.Errorf("group capture = %q, want 1020", got)
	}
	if err := tt.Click("Copy"); err != nil {
		t.Fatalf("Copy: %v", err)
	}
	if copied != "1020" {
		t.Errorf("clipboard = %q, want 1020", copied)
	}

	// With a selection only the selected text is scanned.
	d.St.Select(0, 5) // "id=10"
	a.regexFormat.Set("$&")
	a.runRegexCapture()
	if got := a.regexResult.Peek(); got != "id=10" {
		t.Errorf("selection capture = %q, want id=10", got)
	}

	// Invalid patterns report an error instead of clearing silently.
	a.regexPattern.Set("(")
	a.runRegexCapture()
	if a.regexResult.Peek() != "" || !strings.Contains(a.regexInfo.Peek(), "invalid regular expression") {
		t.Errorf("invalid pattern result=%q info=%q", a.regexResult.Peek(), a.regexInfo.Peek())
	}
}
