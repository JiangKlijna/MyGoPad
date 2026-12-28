package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSpellCheckerDictionaryAndSuggestions(t *testing.T) {
	dir := t.TempDir()
	s := newSpellCheckerForLanguage(dir, "builtin")
	if s.SystemActive() {
		t.Fatalf("builtin choice unexpectedly activated a system spell checker")
	}
	for _, w := range []string{"hello", "world", "document", "keyboard", "beautiful", "running", "stopped"} {
		if !s.Known(w) {
			t.Errorf("built-in dictionary is missing %q", w)
		}
		if !s.Known(strings.ToUpper(w[:1]) + w[1:]) {
			t.Errorf("Known should ignore case for %q", w)
		}
	}
	for _, w := range []string{"wrold", "recieve", "teh", "definately", "runing", "qqqqzzz"} {
		if s.Known(w) {
			t.Errorf("dictionary should not accept misspelling %q", w)
		}
	}
	has := func(list []string, want string) bool {
		for _, x := range list {
			if x == want {
				return true
			}
		}
		return false
	}
	if got := s.Suggestions("teh", 5); !has(got, "the") {
		t.Errorf("Suggestions(teh) = %v, want to include \"the\"", got)
	}
	if got := s.Suggestions("recieve", 6); !has(got, "receive") {
		t.Errorf("Suggestions(recieve) = %v, want to include \"receive\"", got)
	}
	if got := s.Suggestions("wrold", 6); !has(got, "world") {
		t.Errorf("Suggestions(wrold) = %v, want to include \"world\"", got)
	}
	if got := s.Suggestions("hello", 5); len(got) != 0 {
		t.Errorf("Suggestions(hello) = %v, want none for a correctly spelled word", got)
	}

	// A user word is persisted to dictionary.txt and loaded by a new checker.
	added, err := s.Add("Quuxify")
	if err != nil || !added {
		t.Fatalf("Add(Quuxify) = %v, %v; want true, nil", added, err)
	}
	if !s.Known("quuxify") {
		t.Errorf("added word not known")
	}
	data, err := os.ReadFile(filepath.Join(dir, "dictionary.txt"))
	if err != nil {
		t.Fatalf("dictionary.txt not written: %v", err)
	}
	if !strings.Contains(string(data), "quuxify") {
		t.Errorf("dictionary.txt = %q, want it to contain quuxify", data)
	}
	again, err := s.Add("QUUXIFY")
	if err != nil || again {
		t.Errorf("Add of an existing word = %v, %v; want false, nil", again, err)
	}
	reloaded := newSpellCheckerForLanguage(dir, "builtin")
	if !reloaded.Known("Quuxify") {
		t.Errorf("user dictionary did not survive a reload")
	}
}

func TestSystemSpellChecker(t *testing.T) {
	langs := systemSpellLanguages()
	sys, err := newSystemSpeller("en-US")
	if err != nil {
		t.Skipf("system spell checker for en-US unavailable: %v", err)
	}
	defer sys.Close()
	if got := sys.Language(); got != "en-US" {
		t.Errorf("system checker language = %q, want en-US", got)
	}
	if !hasString(langs, "en-US") {
		t.Errorf("system spell languages = %v, want to include en-US", langs)
	}
	words := []string{"hello", "wrold", "recieve", "teh", "keyboard", "document"}
	got := sys.KnownBatch(words)
	want := []bool{true, false, false, false, true, true}
	for i := range words {
		if got[i] != want[i] {
			t.Errorf("system KnownBatch(%q) = %v, want %v", words[i], got[i], want[i])
		}
	}
	if sugs := sys.Suggest("recieve", 5); !containsString(sugs, "receive") {
		t.Errorf("system suggestions for recieve = %v, want receive", sugs)
	}
	if sugs := sys.Suggest("teh", 5); !containsString(sugs, "the") {
		t.Errorf("system suggestions for teh = %v, want the", sugs)
	}
	const sentence = "This is a wrold with bad speling here"
	errs := sys.ComprehensiveCheck(sentence)
	foundWrold, foundSpeling := false, false
	for _, e := range errs {
		if e.Start < 0 || e.End > len(sentence) || e.End <= e.Start {
			t.Errorf("ComprehensiveCheck returned invalid range %+v", e)
			continue
		}
		switch sentence[e.Start:e.End] {
		case "wrold":
			foundWrold = true
		case "speling":
			foundSpeling = true
		}
	}
	if !foundWrold || !foundSpeling {
		t.Errorf("ComprehensiveCheck(%q) = %+v, want wrold and speling", sentence, errs)
	}

	// A SpellChecker bound to system:en-US uses the OS checker.
	dir := t.TempDir()
	sc := newSpellCheckerForLanguage(dir, "system:en-US")
	defer sc.Close()
	if !sc.SystemActive() || sc.SystemLanguage() != "en-US" {
		t.Fatalf("system:en-US checker active=%v lang=%q", sc.SystemActive(), sc.SystemLanguage())
	}
	sc.Prepare(words)
	if sc.Known("wrold") || !sc.Known("hello") || !sc.Known("document") {
		t.Errorf("system-backed SpellChecker known results are wrong")
	}
	if sugs := sc.Suggestions("wrold", 6); !containsString(sugs, "world") {
		t.Errorf("system-backed Suggestions(wrold) = %v, want world", sugs)
	}
	if sugs := sc.Suggestions("teh", 5); !containsString(sugs, "the") {
		t.Errorf("system-backed Suggestions(teh) = %v, want the", sugs)
	}
	// User dictionary words are still accepted on top of the system checker.
	if _, err := sc.Add("Quuxify"); err != nil || !sc.Known("quuxify") {
		t.Errorf("user dictionary not honored with system backend: err=%v", err)
	}

	// An unavailable language falls back to the built-in dictionary.
	fb := newSpellCheckerForLanguage(dir, "system:xx-XX")
	defer fb.Close()
	if fb.SystemActive() {
		t.Errorf("system:xx-XX unexpectedly active")
	}
	if !fb.Known("hello") || fb.Known("wrold") {
		t.Errorf("fallback builtin dictionary gave wrong results")
	}
}

func hasString(list []string, want string) bool {
	for _, x := range list {
		if x == want {
			return true
		}
	}
	return false
}

func containsString(list []string, want string) bool {
	for _, x := range list {
		if x == want {
			return true
		}
	}
	return false
}

func TestSpellLanguageSettingRebuildsChecker(t *testing.T) {
	for _, bad := range []string{"", "system:", "system:bad lang", "system:../../x", "weird", "system:" + strings.Repeat("a", 70)} {
		if validSpellLanguageSetting(bad) {
			t.Errorf("validSpellLanguageSetting(%q) = true, want false", bad)
		}
	}
	for _, good := range []string{"auto", "builtin", "system:en-US", "system:zh-Latn-CN-x-ext"} {
		if !validSpellLanguageSetting(good) {
			t.Errorf("validSpellLanguageSetting(%q) = false, want true", good)
		}
	}
	if got := normalizeSettings(Settings{SpellLanguage: "bogus"}).SpellLanguage; got != "auto" {
		t.Errorf("invalid spellLanguage normalized to %q, want auto", got)
	}

	a := newTestApp(t)
	a.setSpellCheck(true)
	d := a.newUntitled()
	d.Buf.Reset("This is a wrold.\n")
	if diags := d.St.Diagnostics(); len(diags) != 1 {
		t.Fatalf("diagnostics with default backend = %+v, want one", diags)
	}
	next := a.cfg
	next.SpellLanguage = "builtin"
	a.setSettings(next)
	if a.spell.SystemActive() {
		t.Errorf("choosing builtin kept a system checker active")
	}
	if loaded := loadSettings(a.configDir); loaded.SpellLanguage != "builtin" {
		t.Errorf("spell language not persisted: %q", loaded.SpellLanguage)
	}
	if diags := d.St.Diagnostics(); len(diags) != 1 || !strings.Contains(diags[0].Message, "wrold") {
		t.Errorf("diagnostics not refreshed after switching to builtin: %+v", diags)
	}

	if len(systemSpellLanguages()) > 0 {
		next = a.cfg
		next.SpellLanguage = "auto"
		a.setSettings(next)
		if !a.spell.SystemActive() || a.spell.SystemLanguage() == "" {
			t.Errorf("auto did not activate an installed system spell checker")
		}
		if diags := d.St.Diagnostics(); len(diags) != 1 || !strings.Contains(diags[0].Message, "wrold") {
			t.Errorf("diagnostics not refreshed after switching to auto: %+v", diags)
		}
	}
}

// fakeSystemSpeller is an in-memory systemSpeller for filtering tests.
type fakeSystemSpeller struct {
	errs  []textSpellError
	lang  string
	known map[string]bool
}

func (f *fakeSystemSpeller) KnownBatch(words []string) []bool {
	out := make([]bool, len(words))
	for i, w := range words {
		out[i] = f.known[strings.ToLower(w)]
	}
	return out
}
func (f *fakeSystemSpeller) Suggest(string, int) []string { return nil }
func (f *fakeSystemSpeller) ComprehensiveCheck(string) []textSpellError {
	return f.errs
}
func (f *fakeSystemSpeller) Language() string { return f.lang }
func (f *fakeSystemSpeller) Close()           {}

func TestComprehensiveCheckFilteringAndCJK(t *testing.T) {
	text := "这是中文测试。 mixed wrold abc123 ZZQX"
	cjkEnd := len("这是中文测试。")
	wroldStart := strings.Index(text, "wrold")
	wroldEnd := wroldStart + len("wrold")
	mixedStart := strings.Index(text, "mixed")
	mixedEnd := mixedStart + len("mixed")
	digStart := strings.Index(text, "abc123")
	digEnd := digStart + len("abc123")
	zzStart := strings.Index(text, "ZZQX")
	zzEnd := zzStart + len("ZZQX")
	fake := &fakeSystemSpeller{
		lang:  "en-US",
		known: map[string]bool{"mixed": true},
		errs: []textSpellError{
			{Start: 0, End: cjkEnd, Action: 1},
			{Start: wroldStart, End: wroldEnd, Action: 1},
			{Start: mixedStart, End: mixedEnd, Action: 1},
			{Start: digStart, End: digEnd, Action: 1},
			{Start: zzStart, End: zzEnd, Action: 1},
		},
	}
	a := newTestApp(t)
	if a.spell != nil {
		a.spell.Close()
	}
	a.spell = &SpellChecker{builtin: builtinDictionary(), user: map[string]struct{}{}, cache: map[string]bool{}, sys: fake}
	a.cfg.SpellCheck = true
	a.cfg.SpellCheckUppercase = false
	a.cfg.SpellCheckAll = true
	d := a.newUntitled() // Plain Text: uses ComprehensiveCheck through the fake system checker
	d.Buf.Reset(text)
	diagText := func() string {
		var parts []string
		for _, diag := range d.St.Diagnostics() {
			parts = append(parts, diag.Message)
		}
		return strings.Join(parts, " | ")
	}

	// en-US cannot judge uncased CJK text: that error is filtered. Known
	// words, words with digits, and (with uppercase off) ZZQX are skipped.
	got := diagText()
	if !strings.Contains(got, "wrold") {
		t.Errorf("diagnostics = %q, want wrold", got)
	}
	for _, unwanted := range []string{"中文", "mixed", "abc123", "ZZQX"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("diagnostics = %q, should not contain %q", got, unwanted)
		}
	}

	// With uppercase checking on, ZZQX is reported too.
	a.cfg.SpellCheckUppercase = true
	a.checkSpelling(d)
	if got := diagText(); !strings.Contains(got, "ZZQX") || !strings.Contains(got, "wrold") {
		t.Errorf("uppercase-on diagnostics = %q, want ZZQX and wrold", got)
	}

	// A Chinese checker language keeps errors made of uncased characters.
	fake.lang = "zh-CN"
	a.checkSpelling(d)
	diags := d.St.Diagnostics()
	foundCJK := false
	for _, diag := range diags {
		if strings.Contains(diag.Message, "这是中文测试。") {
			foundCJK = true
			if diag.Start != 0 || diag.End != cjkEnd {
				t.Errorf("CJK diagnostic range = [%d,%d), want [0,%d)", diag.Start, diag.End, cjkEnd)
			}
		}
	}
	if !foundCJK {
		t.Errorf("zh-CN diagnostics = %+v, want the Chinese phrase", diags)
	}

	// UTF-16 code-unit offsets convert to byte offsets.
	s := "a😀中b" // 1 + 2 (4-byte emoji) + 1 + 1 code units
	for _, tc := range []struct{ off, want int }{{0, 0}, {1, 1}, {3, 5}, {4, 8}, {5, 9}, {99, len(s)}} {
		if got := utf16OffsetToByte(s, tc.off); got != tc.want {
			t.Errorf("utf16OffsetToByte(%q, %d) = %d, want %d", s, tc.off, got, tc.want)
		}
	}
}

func TestSpellingCandidatesUnicode(t *testing.T) {
	text := "café naïve über École 代码测试 don't foo_bar abc123"
	cands := spellingCandidates(text)
	var got []string
	for _, c := range cands {
		got = append(got, c.Word)
		if text[c.Start:c.End] != c.Word {
			t.Errorf("candidate offsets [%d,%d) cover %q, want %q", c.Start, c.End, text[c.Start:c.End], c.Word)
		}
	}
	want := []string{"café", "naïve", "über", "École"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("Unicode candidates = %v, want %v", got, want)
	}
	// spellingIssues lowercases for the known callback.
	issues := spellingIssues("Café café", func(w string) bool { return w == "café" })
	if len(issues) != 0 {
		t.Errorf("capitalized accented word was flagged: %+v", issues)
	}
}

func TestSpellingIssuesScanning(t *testing.T) {
	text := "This is a wrold with GitHub, HTTP, foo123, snake_case and runing fast. Don't panik!"
	known := map[string]bool{
		"this": true, "with": true, "and": true, "fast": true, "don": true, "panik": false,
	}
	issues := spellingIssues(text, func(w string) bool { return known[w] })
	var words []string
	for _, is := range issues {
		words = append(words, is.Word)
		if got := text[is.Start:is.End]; got != is.Word {
			t.Errorf("offsets [%d,%d) cover %q, want %q", is.Start, is.End, got, is.Word)
		}
	}
	want := []string{"wrold", "runing", "panik"}
	if strings.Join(words, ",") != strings.Join(want, ",") {
		t.Errorf("issues = %v, want %v", words, want)
	}
}

func TestSpellCheckDiagnosticsAndDictionary(t *testing.T) {
	a := newTestApp(t)
	if a.cfg.SpellCheck || a.spellOn.Peek() {
		t.Fatal("spell check should be off by default")
	}
	a.setSpellCheck(true)
	if !a.cfg.SpellCheck || !a.spellOn.Peek() {
		t.Fatal("setSpellCheck(true) did not enable spell check")
	}
	d := a.newUntitled()
	d.Buf.Reset("This is a wrold.\n")
	diags := d.St.Diagnostics()
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %+v, want exactly one", diags)
	}
	diag := diags[0]
	if diag.Source != "Spelling" || !strings.Contains(diag.Message, "wrold") {
		t.Errorf("diagnostic = %+v, want a Spelling diagnostic for wrold", diag)
	}
	if got := d.Buf.Slice(diag.Start, diag.End); got != "wrold" {
		t.Errorf("diagnostic covers %q, want wrold", got)
	}

	// Applying a suggestion replaces the misspelled word and clears the mark.
	issue, ok := a.spellingIssueAt(d, diag.Start+1)
	if !ok || issue.Word != "wrold" {
		t.Fatalf("spellingIssueAt = %+v, %v; want wrold", issue, ok)
	}
	sugs := a.spell.Suggestions(issue.Word, 6)
	found := ""
	for _, s := range sugs {
		if s == "world" {
			found = s
		}
	}
	if found == "" {
		t.Fatalf("suggestions for wrold = %v, want world", sugs)
	}
	a.applySpellingSuggestion(d, issue, found)
	if got := d.Buf.String(); got != "This is a world.\n" {
		t.Errorf("buffer after suggestion = %q, want world", got)
	}
	if diags := d.St.Diagnostics(); len(diags) != 0 {
		t.Errorf("diagnostics after fix = %+v, want none", diags)
	}

	// Adding an unknown word to the dictionary removes its diagnostic and
	// persists across an app restart.
	d.Buf.Reset("Frobnicate this mispellled word.\n")
	if got := d.St.Diagnostics(); len(got) != 2 {
		t.Fatalf("diagnostics = %+v, want Frobnicate and mispellled", got)
	}
	if err := a.addWordToDictionary("frobnicate"); err != nil {
		t.Fatalf("addWordToDictionary: %v", err)
	}
	diags = d.St.Diagnostics()
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "mispellled") {
		t.Fatalf("diagnostics after adding Frobnicate = %+v, want only mispellled", diags)
	}
	a2 := newApp(a.configDir)
	if a2.spell == nil || !a2.spell.Known("frobnicate") {
		t.Errorf("user dictionary not loaded in a fresh app")
	}

	// Toggling off clears diagnostics; toggling on restores them.
	a.toggleSpellCheck()
	if a.cfg.SpellCheck || a.spellOn.Peek() {
		t.Errorf("spell check still on after toggle")
	}
	if diags := d.St.Diagnostics(); len(diags) != 0 {
		t.Errorf("diagnostics remain with spell check off: %+v", diags)
	}
	a.toggleSpellCheck()
	if !a.cfg.SpellCheck || !a.spellOn.Peek() {
		t.Errorf("spell check did not turn back on")
	}
	if diags := d.St.Diagnostics(); len(diags) == 0 {
		t.Errorf("diagnostics not restored when spell check is back on")
	}
	if loaded := loadSettings(a.configDir); !loaded.SpellCheck {
		t.Errorf("SpellCheck setting not persisted: %+v", loaded)
	}
}

func TestSpellCheckSkipsCodeKeywordsAndUI(t *testing.T) {
	a := newTestApp(t)
	a.setSpellCheck(true)
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.go")
	text := "package main\n\nfunc main() {\n\tmessage := \"hello world\"\n\t_ = message\n}\n"
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(path)
	if err != nil {
		t.Fatal(err)
	}
	// Go keywords such as package and func are accepted; misspellings in
	// comments are reported.
	d.Buf.Reset("package main\n// This is a wrold.\nfunc main() {}\n")
	diags := d.St.Diagnostics()
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "wrold") {
		t.Errorf("diagnostics = %+v, want only wrold", diags)
	}

	// Spell Check itself is toggled outside Settings (Tool → Tools → Spelling);
	// Settings only configures the checker backend and its options.
	tt := ui.NewTester(a.view, 1360, 860)
	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Spelling"); err != nil {
		t.Fatalf("toggle Spelling in View Tools: %v", err)
	}
	tt.Frame()
	if a.cfg.SpellCheck {
		t.Errorf("Spelling toggle in View Tools did not turn spell check off")
	}

	// The Settings dialog chooses the spell checker backend.
	if err := tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Spell check language"); err != nil {
		t.Fatalf("open Spell check language select: %v", err)
	}
	if err := tt.Click("Built-in English dictionary"); err != nil {
		t.Fatalf("choose built-in dictionary: %v", err)
	}
	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	if a.cfg.SpellLanguage != "builtin" || a.spell.SystemActive() {
		t.Errorf("spell language from Settings = %q, system active=%v; want builtin", a.cfg.SpellLanguage, a.spell.SystemActive())
	}
}
