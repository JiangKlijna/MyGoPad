package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestURLAtOffset(t *testing.T) {
	line := "see (https://example.com/path_(x)). and www.example.org, mailto:a@b.com!"
	httpAt := strings.Index(line, "https://")
	wwwAt := strings.Index(line, "www.")
	mailAt := strings.Index(line, "mailto:")
	cases := []struct {
		offset int
		want   string
		ok     bool
	}{
		{httpAt, "https://example.com/path_(x)", true},
		{httpAt + 10, "https://example.com/path_(x)", true},
		{httpAt + len("https://example.com/path_(x)"), "", false}, // closing sentence paren
		{wwwAt, "https://www.example.org", true},
		{mailAt, "mailto:a@b.com", true},
		{0, "", false},
	}
	for _, tc := range cases {
		got, ok := urlAtOffset(line, tc.offset)
		if ok != tc.ok || got != tc.want {
			t.Errorf("urlAtOffset(%q, %d) = (%q, %v), want (%q, %v)", line, tc.offset, got, ok, tc.want, tc.ok)
		}
	}
	if got, ok := urlAtOffset("plain text", 3); ok || got != "" {
		t.Errorf("urlAtOffset plain = (%q, %v), want none", got, ok)
	}
	// CJK text/punctuation immediately after a URL is not swallowed.
	cjkLine := "请访问https://example.com/docs。然后继续"
	at := strings.Index(cjkLine, "https://")
	if got, ok := urlAtOffset(cjkLine, at+5); !ok || got != "https://example.com/docs" {
		t.Errorf("URL followed by CJK punctuation = (%q, %v), want https://example.com/docs", got, ok)
	}
}

func TestCtrlClickURLInEditorOpensBrowser(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("open https://example.com/docs now\n")
	var opened []string
	a.openURL = func(u string) error {
		opened = append(opened, u)
		return nil
	}
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()

	// Real pointer gesture: Ctrl+click at the rendered URL position.
	urlPos := len("open https://")
	box, ok := tt.Find("Editor")
	if !ok {
		t.Fatal("Editor box not found")
	}
	rect, ok := d.St.Rect(urlPos)
	if !ok {
		t.Fatalf("URL offset %d is not visible", urlPos)
	}
	pt := ui.Point{X: box.X + rect.X + rect.W/2, Y: box.Y + rect.Y + rect.H/2}
	tt.HoldModifiers(ui.Cmd)
	tt.ClickAt(pt)
	tt.HoldModifiers(0)
	tt.Frame()
	if len(opened) != 1 || opened[0] != "https://example.com/docs" {
		t.Fatalf("real Ctrl+click URL opened %v, want [https://example.com/docs] at %+v", opened, pt)
	}
	// Clicking a non-URL word with Ctrl does not open a browser.
	opened = opened[:0]
	d.St.Select(0, 0)
	tt.Frame()
	plainRect, ok := d.St.Rect(1)
	if !ok {
		t.Fatal("plain text offset not visible")
	}
	plainPt := ui.Point{X: box.X + plainRect.X + plainRect.W/2, Y: box.Y + plainRect.Y + plainRect.H/2}
	tt.HoldModifiers(ui.Cmd)
	tt.ClickAt(plainPt)
	tt.HoldModifiers(0)
	tt.Frame()
	if len(opened) != 0 {
		t.Errorf("Ctrl+click plain text opened %v, want none", opened)
	}
	// Plain click does not open the URL.
	opened = opened[:0]
	tt.ClickAt(pt)
	tt.Frame()
	if len(opened) != 0 {
		t.Errorf("plain click opened %v, want none", opened)
	}
}

func TestEditorContextMenuIsMinimal(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("hello world\n")
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()
	if err := tt.RightClick("Editor"); err != nil {
		t.Fatalf("right-click Editor: %v", err)
	}
	tt.Frame()
	got := tt.Menu()
	want := []string{"Cut", "Copy", "Paste", "-", "Select All"}
	if len(got) != len(want) {
		t.Fatalf("editor context menu = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("editor context menu = %q, want %q", got, want)
		}
	}
	tt.CloseMenu()
	// Cut/Copy/Paste/Select All still work through the menu.
	d.St.Select(0, 5)
	tt.Frame()
	if err := tt.RightClick("Editor"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Copy"); err != nil {
		t.Fatalf("choose Copy: %v", err)
	}
	tt.Frame()
	if got := d.St.SelectedText(); got != "hello" {
		t.Errorf("selection after menu = %q, want hello", got)
	}
}

func TestURLAtDocumentOffsetAcrossMultiline(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("first line\nsecond www.example.net tail\n")
	off := len("first line\nsecond www.")
	if got, ok := a.urlAtDocumentOffset(d, off); !ok || got != "https://www.example.net" {
		t.Errorf("urlAtDocumentOffset = (%q, %v), want https://www.example.net", got, ok)
	}
}
