package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestUserSnippetsCRUDAndCompletions(t *testing.T) {
	a := newTestApp(t)
	a.openSnippetManager()
	if !a.snippetsOpen.Peek() {
		t.Fatal("Snippet Manager did not open")
	}

	// Save a Go snippet.
	a.snippetLabel.Set("logd")
	a.snippetLang.Set("Go")
	a.snippetBody.Set(`log.Printf("${1:format}", $0)`)
	if !a.saveUserSnippet() {
		t.Fatalf("saveUserSnippet failed: %s", a.snippetMsg.Peek())
	}
	if len(a.snippets) != 1 || a.snippets[0].Label != "logd" || a.snippets[0].Language != "Go" {
		t.Fatalf("snippets = %+v", a.snippets)
	}
	if got := a.snippetList.Peek(); len(got) != 1 || got[0].Label != "logd" {
		t.Errorf("snippet list signal = %+v", got)
	}
	data, err := os.ReadFile(filepath.Join(a.configDir, "snippets.json"))
	if err != nil || !strings.Contains(string(data), "logd") {
		t.Fatalf("snippets.json = %q, err=%v", data, err)
	}

	// A fresh app loads the saved snippets.
	a2 := newApp(a.configDir)
	if len(a2.snippets) != 1 || a2.snippets[0].Body != a.snippets[0].Body {
		t.Errorf("snippets after reload = %+v", a2.snippets)
	}

	// Invalid label, body and template are rejected.
	a.snippetLabel.Set("")
	if a.saveUserSnippet() {
		t.Errorf("empty label accepted")
	}
	a.snippetLabel.Set("bad")
	a.snippetBody.Set("${1:unclosed")
	if a.saveUserSnippet() {
		t.Errorf("invalid snippet template accepted")
	}
	a.snippetBody.Set("plain $0")
	a.snippetLang.Set("Not A Language")
	if a.saveUserSnippet() {
		t.Errorf("unknown language accepted")
	}
	a.snippetLang.Set("Plain Text")
	if !a.saveUserSnippet() {
		t.Errorf("Plain Text snippet rejected: %s", a.snippetMsg.Peek())
	}
	a.deleteUserSnippet("bad", "Plain Text")

	// A user snippet appears in Go completions as a snippet completion.
	d := a.newUntitled()
	a.setLanguageActive("Go")
	items := a.completionsFor(d, "log")
	var user *editor.Completion
	builtinFunc := false
	for i := range items {
		switch items[i].Label {
		case "logd":
			user = &items[i]
		case "func":
			builtinFunc = items[i].Kind == editor.CompletionSnippet
		}
	}
	if user == nil || user.Kind != editor.CompletionSnippet || user.Snippet == nil {
		t.Fatalf("user snippet missing from Go completions: %+v", items)
	}
	if !builtinFunc {
		t.Errorf("built-in func snippet missing from completions")
	}
	// A Go-document completion must not include a snippet restricted to
	// another language; the all-languages Plain Text snippet does appear.
	onlyGo := a.userSnippetCompletions("Go")
	labels := map[string]bool{}
	for _, it := range onlyGo {
		labels[it.Label] = true
	}
	if !labels["logd"] || labels["bad"] {
		t.Errorf("Go user snippets = %v", labels)
	}
	if got := a.userSnippetCompletions("Python"); len(got) != 0 {
		t.Errorf("Go snippet offered for Python: %+v", got)
	}

	// A user snippet overrides the built-in snippet with the same label.
	a.snippetLabel.Set("forrange")
	a.snippetLang.Set("Go")
	a.snippetBody.Set("for range ${1:items} { $0 }")
	if !a.saveUserSnippet() {
		t.Fatalf("saving overriding snippet: %s", a.snippetMsg.Peek())
	}
	n := 0
	for _, it := range a.completionsFor(d, "for") {
		if it.Label == "forrange" {
			n++
			if it.Detail != "user snippet" && it.Detail != "" && it.Snippet == nil {
				t.Errorf("overridden forrange = %+v", it)
			}
		}
	}
	if n != 1 {
		t.Errorf("forrange appears %d times in completions, want 1 (user overrides built-in)", n)
	}

	// Updating an existing snippet replaces it instead of adding a duplicate.
	a.snippetLabel.Set("logd")
	a.snippetLang.Set("Go")
	a.snippetBody.Set(`log.Println($0)`)
	if !a.saveUserSnippet() {
		t.Fatalf("update snippet: %s", a.snippetMsg.Peek())
	}
	count := 0
	for _, sn := range a.snippets {
		if sn.Label == "logd" {
			count++
			if sn.Body != `log.Println($0)` {
				t.Errorf("logd body = %q, want updated body", sn.Body)
			}
		}
	}
	if count != 1 {
		t.Errorf("logd stored %d times after update, want 1", count)
	}

	// Deleting removes the snippet from memory and disk.
	if !a.deleteUserSnippet("logd", "Go") {
		t.Fatalf("delete logd: %s", a.snippetMsg.Peek())
	}
	reloaded := newApp(a.configDir)
	for _, sn := range reloaded.snippets {
		if sn.Label == "logd" {
			t.Errorf("deleted snippet came back after reload")
		}
	}
}

func TestSnippetManagerDialogUI(t *testing.T) {
	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)

	if err := tt.Click("View"); err != nil {
		t.Fatalf("click View tab: %v", err)
	}
	if err := tt.Click("Snippets"); err != nil {
		t.Fatalf("open Snippet Manager: %v", err)
	}
	if !tt.HasText("Snippet Manager") || !tt.HasText("Save Snippet") {
		t.Fatalf("Snippet Manager dialog did not open: %q", tt.Texts())
	}
	if err := tt.Click("Snippet name"); err != nil {
		t.Fatalf("focus snippet name: %v", err)
	}
	tt.Type("logd")
	if err := tt.Click("Snippet language"); err != nil {
		t.Fatalf("open snippet language select: %v", err)
	}
	if err := tt.Click("Plain Text"); err != nil {
		t.Fatalf("choose Plain Text: %v", err)
	}
	if err := tt.Click("Snippet text"); err != nil {
		t.Fatalf("focus snippet text: %v", err)
	}
	tt.Type(`log.Println($0)`)
	if err := tt.Click("Save Snippet"); err != nil {
		t.Fatalf("Save Snippet: %v", err)
	}
	if len(a.snippets) != 1 || a.snippets[0].Label != "logd" || a.snippets[0].Language != "Plain Text" {
		t.Fatalf("snippet saved from dialog = %+v (message %q)", a.snippets, a.snippetMsg.Peek())
	}
	if !tt.HasText("Added snippet logd") {
		t.Errorf("dialog did not confirm the save: %q", tt.Texts())
	}
}
