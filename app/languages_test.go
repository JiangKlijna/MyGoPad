package app

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestSnippetsPerLanguage(t *testing.T) {
	if s := languageSnippets("Go"); len(s) < 5 {
		t.Errorf("Go snippets = %d, want at least 5", len(s))
	}
	if s := languageSnippets("Python"); len(s) == 0 {
		t.Errorf("Python has no snippets")
	}
	for _, s := range languageSnippets("Go") {
		if s.Kind != editor.CompletionSnippet || s.Snippet == nil {
			t.Errorf("bad snippet %+v", s)
		}
	}
	if s := languageSnippets("Plain Text"); len(s) != 0 {
		t.Errorf("Plain Text snippets = %d, want none", len(s))
	}
}

func TestFindSymbolsPlainTextDoesNotPanic(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("func fake() {}\nclass Fake {}\n")
	// Plain text has no language; scanning must not panic.
	syms := findSymbols(d)
	if len(syms) == 0 {
		t.Errorf("plain text symbol scan found nothing")
	}
}
