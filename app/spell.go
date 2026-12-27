package app

import (
	_ "embed"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// spell_words.txt is a compact English word list generated from prose in the
// Go standard library documentation and MyGo's documentation, plus common
// inflections. It is embedded so spell checking works offline.
//
//go:embed spell_words.txt
var builtinWords string

var (
	spellBuiltinOnce sync.Once
	spellBuiltin     map[string]struct{}
)

// builtinDictionary returns the embedded word set, parsed once.
func builtinDictionary() map[string]struct{} {
	spellBuiltinOnce.Do(func() {
		spellBuiltin = make(map[string]struct{}, 100000)
		for _, line := range strings.Split(builtinWords, "\n") {
			w := strings.TrimSpace(line)
			if w != "" {
				spellBuiltin[w] = struct{}{}
			}
		}
	})
	return spellBuiltin
}

// textSpellError is a misspelled range found by a system spell checker's
// ComprehensiveCheck. Start and End are byte offsets into the checked text;
// Action is the Windows CORRECTIVE_ACTION (1 suggestion, 2 replace,
// 3 delete; 0 none).
type textSpellError struct {
	Start, End int
	Action     int
}

// systemSpeller is an operating system's spell checker. Implementations are
// safe for concurrent use. newSystemSpeller and systemSpellLanguages are
// provided per platform (spell_system_windows.go / spell_system_other.go).
type systemSpeller interface {
	KnownBatch(words []string) []bool
	Suggest(word string, limit int) []string
	ComprehensiveCheck(text string) []textSpellError
	Language() string
	Close()
}

// SpellChecker checks words with the operating system's spell checker when
// one is available for the chosen language, and otherwise with the embedded
// English dictionary. Words the user added to dictionary.txt in the config
// directory are always accepted.
type SpellChecker struct {
	mu       sync.RWMutex
	builtin  map[string]struct{}
	user     map[string]struct{}
	userPath string
	sys      systemSpeller

	cacheMu sync.RWMutex
	cache   map[string]bool // system Known results, keyed by lowercase word
}

// newSpellChecker builds a checker with automatic backend selection.
func newSpellChecker(configDir string) *SpellChecker {
	return newSpellCheckerForLanguage(configDir, "auto")
}

// newSpellCheckerForLanguage builds a checker whose user dictionary lives in
// configDir/dictionary.txt. preferred is "auto" (the system spell checker
// for the user's locale when installed, else the built-in English
// dictionary), "builtin" (always the built-in dictionary), or
// "system:<lang>" for a particular installed system spell checker.
func newSpellCheckerForLanguage(configDir, preferred string) *SpellChecker {
	s := &SpellChecker{
		builtin:  builtinDictionary(),
		user:     map[string]struct{}{},
		userPath: filepath.Join(configDir, "dictionary.txt"),
		cache:    map[string]bool{},
	}
	if data, err := os.ReadFile(s.userPath); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if w := strings.ToLower(strings.TrimSpace(line)); w != "" {
				s.user[w] = struct{}{}
			}
		}
	}
	switch {
	case preferred == "" || preferred == "auto":
		if sys, err := newSystemSpeller(""); err == nil {
			s.sys = sys
		}
	case preferred == "builtin":
		// Bundled dictionary only.
	case strings.HasPrefix(preferred, "system:"):
		lang := strings.TrimPrefix(preferred, "system:")
		if sys, err := newSystemSpeller(lang); err == nil {
			s.sys = sys
		}
	}
	return s
}

// SystemActive reports whether an operating-system spell checker backs s.
func (s *SpellChecker) SystemActive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sys != nil
}

// SystemLanguage returns the language tag of the active system spell
// checker, or "" when the built-in dictionary is used.
func (s *SpellChecker) SystemLanguage() string {
	s.mu.RLock()
	sys := s.sys
	s.mu.RUnlock()
	if sys == nil {
		return ""
	}
	return sys.Language()
}

// Close releases the system spell checker when one is active.
func (s *SpellChecker) Close() {
	s.mu.Lock()
	sys := s.sys
	s.sys = nil
	s.mu.Unlock()
	if sys != nil {
		sys.Close()
	}
}

// ComprehensiveCheck runs the system spell checker's ComprehensiveCheck
// over text and returns the misspelled byte ranges. It returns nil when no
// system spell checker is active.
func (s *SpellChecker) ComprehensiveCheck(text string) []textSpellError {
	s.mu.RLock()
	sys := s.sys
	s.mu.RUnlock()
	if sys == nil || text == "" {
		return nil
	}
	return sys.ComprehensiveCheck(text)
}

// Prepare checks a batch of words with the system spell checker in one
// request and caches the results, so Known calls during a document scan do
// not each pay a round trip.
func (s *SpellChecker) Prepare(words []string) {
	s.mu.RLock()
	sys := s.sys
	s.mu.RUnlock()
	if sys == nil {
		return
	}
	seen := make(map[string]bool, len(words))
	var missing []string
	s.cacheMu.RLock()
	for _, raw := range words {
		w := strings.ToLower(strings.TrimSpace(raw))
		if w == "" || seen[w] {
			continue
		}
		seen[w] = true
		if _, ok := s.cache[w]; ok {
			continue
		}
		s.mu.RLock()
		_, inUser := s.user[w]
		s.mu.RUnlock()
		if inUser {
			continue
		}
		missing = append(missing, w)
	}
	s.cacheMu.RUnlock()
	if len(missing) == 0 {
		return
	}
	results := sys.KnownBatch(missing)
	s.cacheMu.Lock()
	for i, w := range missing {
		if i < len(results) {
			s.cache[w] = results[i]
		}
	}
	s.cacheMu.Unlock()
}

// Known reports whether word is accepted by the active backend or the user
// dictionary. The comparison ignores case and surrounding punctuation.
func (s *SpellChecker) Known(word string) bool {
	w := strings.ToLower(strings.TrimSpace(word))
	if w == "" {
		return true
	}
	s.mu.RLock()
	_, inUser := s.user[w]
	sys := s.sys
	s.mu.RUnlock()
	if inUser {
		return true
	}
	if sys == nil {
		_, ok := s.builtin[w]
		return ok
	}
	s.cacheMu.RLock()
	v, ok := s.cache[w]
	s.cacheMu.RUnlock()
	if ok {
		return v
	}
	s.Prepare([]string{w})
	s.cacheMu.RLock()
	v, ok = s.cache[w]
	s.cacheMu.RUnlock()
	if ok {
		return v
	}
	return true
}

// Add puts word into the user dictionary and writes dictionary.txt. It
// reports whether the word was new.
func (s *SpellChecker) Add(word string) (bool, error) {
	w := strings.ToLower(strings.TrimSpace(word))
	if w == "" {
		return false, nil
	}
	s.mu.Lock()
	if _, ok := s.user[w]; ok {
		s.mu.Unlock()
		return false, nil
	}
	s.user[w] = struct{}{}
	words := make([]string, 0, len(s.user))
	for u := range s.user {
		words = append(words, u)
	}
	s.mu.Unlock()
	slices.Sort(words)
	data := []byte(strings.Join(words, "\n") + "\n")
	if err := os.MkdirAll(filepath.Dir(s.userPath), 0o755); err != nil {
		return true, err
	}
	return true, writeFileAtomic(s.userPath, data)
}

// Words returns every word of the dictionary, sorted, for suggestions.
func (s *SpellChecker) Words() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, 0, len(s.builtin)+len(s.user))
	for w := range s.builtin {
		out = append(out, w)
	}
	for w := range s.user {
		if _, ok := s.builtin[w]; !ok {
			out = append(out, w)
		}
	}
	slices.Sort(out)
	return out
}

// Suggestions returns up to limit dictionary words close to word, ordered by
// edit distance (with transpositions) and then alphabetically.
func (s *SpellChecker) Suggestions(word string, limit int) []string {
	w := strings.ToLower(strings.TrimSpace(word))
	if w == "" || limit <= 0 || s.Known(w) {
		return nil
	}
	s.mu.RLock()
	sys := s.sys
	s.mu.RUnlock()
	if sys != nil {
		if out := sys.Suggest(w, limit); len(out) > 0 {
			if len(out) > limit {
				out = out[:limit]
			}
			return out
		}
	}
	type candidate struct {
		word string
		dist int
	}
	var found []candidate
	const maxScore = 4
	for _, cand := range s.Words() {
		if cand == w {
			continue
		}
		if len(cand) < len(w)-2 || len(cand) > len(w)+2 {
			continue
		}
		if d := editDistance(w, cand, maxScore); d <= maxScore {
			found = append(found, candidate{cand, d})
		}
	}
	slices.SortFunc(found, func(a, b candidate) int {
		if a.dist != b.dist {
			return a.dist - b.dist
		}
		// Prefer candidates that keep the first letter: most typos do.
		aFirst := a.word[0] == w[0]
		bFirst := b.word[0] == w[0]
		if aFirst != bFirst {
			if aFirst {
				return -1
			}
			return 1
		}
		if da, db := absInt(len(a.word)-len(w)), absInt(len(b.word)-len(w)); da != db {
			return da - db
		}
		return strings.Compare(a.word, b.word)
	})
	if len(found) > limit {
		found = found[:limit]
	}
	out := make([]string, len(found))
	for i, c := range found {
		out[i] = c.word
	}
	return out
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// editDistance returns a typo score between a and b, or max+1 when it
// exceeds max. A substitution, insertion or deletion costs 2, and swapping
// two adjacent letters costs 1, so "teh" ranks "the" ahead of "tea".
func editDistance(a, b string, max int) int {
	la, lb := len(a), len(b)
	if absInt(la-lb)*2 > max {
		return max + 1
	}
	if a == b {
		return 0
	}
	prev2 := make([]int, lb+1)
	prev := make([]int, lb+1)
	cur := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j * 2
	}
	for i := 1; i <= la; i++ {
		cur[0] = i * 2
		rowMin := cur[0]
		for j := 1; j <= lb; j++ {
			cost := 2
			if a[i-1] == b[j-1] {
				cost = 0
			}
			v := min(prev[j]+2, cur[j-1]+2, prev[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				v = min(v, prev2[j-2]+1)
			}
			cur[j] = v
			rowMin = min(rowMin, v)
		}
		if rowMin > max {
			return max + 1
		}
		prev2, prev, cur = prev, cur, prev2
	}
	return prev[lb]
}

// spellIssue is a word the dictionary does not know, at byte offsets
// [Start, End) in the document.
type spellIssue struct {
	Start, End int
	Word       string
}

// codeLineComments lists the line comment markers of the code languages
// whose "comments and strings only" spelling mode filters by syntax.
var codeLineComments = map[string][]string{
	"Go":           {"//"},
	"C":            {"//"},
	"C++":          {"//"},
	"C#":           {"//"},
	"Java":         {"//"},
	"Kotlin":       {"//"},
	"JavaScript":   {"//"},
	"TypeScript":   {"//"},
	"Rust":         {"//"},
	"PHP":          {"//", "#"},
	"Python":       {"#"},
	"Shell":        {"#"},
	"Ruby":         {"#"},
	"R":            {"#"},
	"PowerShell":   {"#"},
	"SQL":          {"--"},
	"Lua":          {"--"},
	"Visual Basic": {"'", "REM ", "rem "},
	"Batch":        {"REM ", "rem ", "::"},
}

// codeBlockComments lists languages with C-style /* ... */ block comments.
var codeBlockComments = map[string]bool{
	"Go": true, "C": true, "C++": true, "C#": true, "Java": true, "Kotlin": true,
	"JavaScript": true, "TypeScript": true, "Rust": true, "PHP": true, "SQL": true,
}

// commentStringSpans returns byte ranges of text, langName's comments and
// quoted strings, where "comments and strings only" spelling looks for
// words.
func commentStringSpans(text, langName string) [][2]int {
	lineMarkers := codeLineComments[langName]
	blockOK := codeBlockComments[langName]
	var spans [][2]int
	inBlock := false
	for i := 0; i < len(text); {
		lineEnd := strings.IndexByte(text[i:], '\n')
		if lineEnd < 0 {
			lineEnd = len(text)
		} else {
			lineEnd += i
		}
		pos := i
		if inBlock {
			if end := strings.Index(text[pos:lineEnd], "*/"); end >= 0 {
				spans = append(spans, [2]int{pos, pos + end})
				pos += end + 2
				inBlock = false
			} else {
				spans = append(spans, [2]int{pos, lineEnd})
				if lineEnd >= len(text) {
					break
				}
				i = lineEnd + 1
				continue
			}
		}
		var quote byte
		quoteStart := -1
	scan:
		for pos < lineEnd {
			if quote != 0 {
				if text[pos] == '\\' && pos+1 < lineEnd {
					pos += 2
					continue
				}
				if text[pos] == quote {
					spans = append(spans, [2]int{quoteStart, pos})
					quote = 0
					quoteStart = -1
				}
				pos++
				continue
			}
			if blockOK && strings.HasPrefix(text[pos:lineEnd], "/*") {
				if end := strings.Index(text[pos+2:lineEnd], "*/"); end >= 0 {
					spans = append(spans, [2]int{pos, pos + 2 + end})
					pos += 2 + end + 2
					continue
				}
				spans = append(spans, [2]int{pos, lineEnd})
				inBlock = true
				break scan
			}
			for _, marker := range lineMarkers {
				if strings.HasPrefix(text[pos:lineEnd], marker) {
					spans = append(spans, [2]int{pos, lineEnd})
					break scan
				}
			}
			c := text[pos]
			if c == '"' || c == '\'' || c == '`' {
				quote = c
				quoteStart = pos
				pos++
				continue
			}
			pos++
		}
		if quote != 0 && quoteStart >= 0 {
			spans = append(spans, [2]int{quoteStart, lineEnd})
		}
		if lineEnd >= len(text) {
			break
		}
		i = lineEnd + 1
	}
	return spans
}

// filterCandidatesToSpans keeps the candidates whose [Start, End) lies
// inside one of spans.
func filterCandidatesToSpans(cands []spellIssue, spans [][2]int) []spellIssue {
	if len(spans) == 0 {
		return nil
	}
	out := make([]spellIssue, 0, len(cands))
	for _, c := range cands {
		for _, sp := range spans {
			if c.Start >= sp[0] && c.End <= sp[1] {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// spellingCandidates scans text for words worth checking, skipping words
// with capital letters in the middle or all capitals. See
// spellingCandidatesOpt.
func spellingCandidates(text string) []spellIssue {
	return spellingCandidatesOpt(text, false)
}

// spellingCandidatesOpt scans text for words worth checking. Tokens
// containing digits, underscores or apostrophes are skipped, as are scripts
// without letter case (Chinese, Japanese, ...). Unless checkUpper is set,
// acronyms and mixed-case identifiers such as GitHub are skipped too. A
// capitalized sentence start is included and checked in lowercase. Start
// and End are byte offsets into text.
func spellingCandidatesOpt(text string, checkUpper bool) []spellIssue {
	var out []spellIssue
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if !isSpellTokenRune(r) {
			i += size
			continue
		}
		start := i
		for i < len(text) {
			r, size = utf8.DecodeRuneInString(text[i:])
			if !isSpellTokenRune(r) {
				break
			}
			i += size
		}
		raw := text[start:i]
		if utf8.RuneCountInString(raw) < 3 || strings.ContainsAny(raw, "_'’") {
			continue
		}
		hasDigit, cased, uppers, upperAfterFirst := false, 0, 0, false
		idx := 0
		for _, r := range raw {
			if unicode.IsDigit(r) {
				hasDigit = true
			}
			if unicode.IsLetter(r) {
				switch {
				case unicode.IsUpper(r) || unicode.IsTitle(r):
					cased++
					uppers++
					if idx > 0 {
						upperAfterFirst = true
					}
				case unicode.IsLower(r):
					cased++
				}
			}
			idx++
		}
		if hasDigit || cased == 0 {
			continue
		}
		if !checkUpper && (uppers == cased || upperAfterFirst) {
			continue
		}
		out = append(out, spellIssue{Start: start, End: i, Word: raw})
	}
	return out
}

func isSpellTokenRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_' || r == '\'' || r == '’'
}

// spellingIssues returns the candidates that known rejects. known reports
// whether a lowercase word is accepted.
func spellingIssues(text string, known func(string) bool) []spellIssue {
	cands := spellingCandidates(text)
	out := make([]spellIssue, 0, len(cands))
	for _, c := range cands {
		if !known(strings.ToLower(c.Word)) {
			out = append(out, c)
		}
	}
	return out
}

// spellLanguageValues returns the choices offered by Settings: automatic
// selection, the built-in English dictionary, and each installed operating
// system spell checker language.
func spellLanguageValues(current string) []string {
	vals := []string{"auto", "builtin"}
	for _, lang := range systemSpellLanguages() {
		vals = append(vals, "system:"+lang)
	}
	if strings.HasPrefix(current, "system:") && !slices.Contains(vals, current) {
		vals = append(vals, current)
	}
	return vals
}

// spellLanguageLabel describes a spell language setting in the Settings
// dialog.
func (a *App) spellLanguageLabel(v string) string {
	switch {
	case v == "" || v == "auto":
		if a.spell != nil {
			if lang := a.spell.SystemLanguage(); lang != "" {
				return "Automatic (system: " + lang + ")"
			}
		}
		return "Automatic (built-in English)"
	case v == "builtin":
		return "Built-in English dictionary"
	case strings.HasPrefix(v, "system:"):
		return "System: " + strings.TrimPrefix(v, "system:")
	}
	return v
}

// languageWordSet returns the completion keywords of langName in lowercase,
// so code keywords are not reported as misspellings.
func languageWordSet(langName string) map[string]bool {
	set := map[string]bool{}
	for _, k := range languageKeywords[langName] {
		set[strings.ToLower(k)] = true
	}
	return set
}

// checkSpelling recomputes d's spelling diagnostics. It clears them when
// spell checking is off, for documents too large to scan quickly, or when
// the document is read-only? Read-only text can still be checked.
func (a *App) checkSpelling(d *Document) {
	if d == nil || d.St == nil {
		return
	}
	if !a.cfg.SpellCheck || a.spell == nil {
		d.St.SetDiagnostics(d.Buf.Version(), nil)
		return
	}
	const maxSpellBytes = 1 << 20
	ver := d.Buf.Version()
	if d.Buf.Len() > maxSpellBytes {
		d.St.SetDiagnostics(ver, nil)
		return
	}
	langName := languageName(d.Buf.Language())
	langWords := languageWordSet(langName)
	text := d.Buf.String()
	// Plain text uses ISpellChecker::ComprehensiveCheck when a system spell
	// checker is active, as BowPad does: it checks sentences rather than
	// single words, which also covers uncased scripts such as Chinese when
	// the installed language pack supports them.
	if a.spell.SystemActive() && langName == "Plain Text" {
		issues := a.comprehensiveSpellIssues(text, langWords)
		d.St.SetDiagnostics(ver, spellDiagnostics(issues))
		return
	}
	cands := spellingCandidatesOpt(text, a.cfg.SpellCheckUppercase)
	if !a.cfg.SpellCheckAll {
		if _, isCode := codeLineComments[langName]; isCode {
			cands = filterCandidatesToSpans(cands, commentStringSpans(text, langName))
		}
	}
	if a.spell.SystemActive() {
		words := make([]string, 0, len(cands))
		for _, c := range cands {
			w := strings.ToLower(c.Word)
			if !langWords[w] {
				words = append(words, w)
			}
		}
		a.spell.Prepare(words)
	}
	issues := make([]spellIssue, 0, len(cands))
	for _, c := range cands {
		if langWords[strings.ToLower(c.Word)] || a.spell.Known(c.Word) {
			continue
		}
		issues = append(issues, c)
	}
	d.St.SetDiagnostics(ver, spellDiagnostics(issues))
}

// spellDiagnostics converts spelling issues into editor diagnostics, capped
// at 2000 entries.
func spellDiagnostics(issues []spellIssue) []editor.Diagnostic {
	const maxSpellDiagnostics = 2000
	if len(issues) > maxSpellDiagnostics {
		issues = issues[:maxSpellDiagnostics]
	}
	diags := make([]editor.Diagnostic, 0, len(issues))
	for _, is := range issues {
		diags = append(diags, editor.Diagnostic{
			Start: is.Start, End: is.End, Severity: editor.SeverityWarning,
			Message: "Misspelled word: " + is.Word, Source: "Spelling",
		})
	}
	return diags
}

// utf16OffsetToByte converts an offset in UTF-16 code units (as Windows
// spell checkers report error ranges) into a byte offset in text.
func utf16OffsetToByte(text string, off int) int {
	if off <= 0 {
		return 0
	}
	units := 0
	for i, r := range text {
		if units >= off {
			return i
		}
		if r > 0xFFFF {
			units += 2
		} else {
			units++
		}
	}
	return len(text)
}

// hasCasedLetter reports whether s contains a letter with case (Latin,
// Cyrillic, Greek, ...), as opposed to uncased scripts such as Chinese.
func hasCasedLetter(s string) bool {
	for _, r := range s {
		if unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r) {
			return true
		}
	}
	return false
}

// hasUpperAfterStart reports whether s has an uppercase letter after its
// first rune.
func hasUpperAfterStart(s string) bool {
	first := true
	for _, r := range s {
		if !first && (unicode.IsUpper(r) || unicode.IsTitle(r)) {
			return true
		}
		first = false
	}
	return false
}

// uncasedScriptLanguage reports whether a spell checker language tag is for
// a script without letter case (Chinese, Japanese, Korean), where errors
// made of uncased characters should be reported.
func uncasedScriptLanguage(lang string) bool {
	lang = strings.ToLower(lang)
	return strings.HasPrefix(lang, "zh") || strings.HasPrefix(lang, "ja") || strings.HasPrefix(lang, "ko")
}

// comprehensiveSpellIssues filters ISpellChecker::ComprehensiveCheck errors
// the same way the word scanner filters tokens: errors with digits are
// skipped, uppercase options are honored, known words and keywords are
// ignored, and errors made only of uncased characters are kept only when
// the active checker is for an uncased-script language.
func (a *App) comprehensiveSpellIssues(text string, langWords map[string]bool) []spellIssue {
	errs := a.spell.ComprehensiveCheck(text)
	if len(errs) == 0 {
		return nil
	}
	allowUncased := uncasedScriptLanguage(a.spell.SystemLanguage())
	var out []spellIssue
	for _, e := range errs {
		if e.Action == 0 || e.Start < 0 || e.End <= e.Start || e.End > len(text) {
			continue
		}
		word := text[e.Start:e.End]
		if !allowUncased && !hasCasedLetter(word) {
			continue
		}
		if strings.IndexFunc(word, unicode.IsDigit) >= 0 {
			continue
		}
		if !a.cfg.SpellCheckUppercase && hasUpperAfterStart(word) {
			continue
		}
		lower := strings.ToLower(word)
		if langWords[lower] || a.spell.Known(lower) {
			continue
		}
		out = append(out, spellIssue{Start: e.Start, End: e.End, Word: word})
		if len(out) >= 2000 {
			break
		}
	}
	return out
}

// checkAllSpelling recomputes spelling diagnostics of every open document.
func (a *App) checkAllSpelling() {
	for _, d := range a.docs.Peek() {
		a.checkSpelling(d)
	}
}

// setSpellCheck turns spell checking on or off, remembers the choice and
// refreshes every open document.
func (a *App) setSpellCheck(on bool) {
	next := a.cfg
	next.SpellCheck = on
	a.setSettings(next)
	if on {
		a.toast("Spell check on")
	} else {
		a.toast("Spell check off")
	}
}

// toggleSpellCheck flips spell checking.
func (a *App) toggleSpellCheck() {
	a.setSpellCheck(!a.cfg.SpellCheck)
}

// spellingIssueAt returns the misspelled word under or touching off, using
// the current diagnostics so it agrees with what the editor shows.
func (a *App) spellingIssueAt(d *Document, off int) (spellIssue, bool) {
	if d == nil || d.St == nil || !a.cfg.SpellCheck {
		return spellIssue{}, false
	}
	// The editor moves diagnostics through edits since they were computed.
	for _, diag := range d.St.Diagnostics() {
		if diag.Source != "Spelling" || diag.End <= diag.Start || diag.End > d.Buf.Len() {
			continue
		}
		if off >= diag.Start && off <= diag.End {
			return spellIssue{Start: diag.Start, End: diag.End, Word: d.Buf.Slice(diag.Start, diag.End)}, true
		}
	}
	return spellIssue{}, false
}

// replaceRange replaces [start, end) of d with text.
func (a *App) replaceRange(d *Document, start, end int, text string) {
	if d == nil || d.ReadOnly {
		return
	}
	if start < 0 || end < start || end > d.Buf.Len() {
		return
	}
	d.Buf.Edit(editor.Edit{Start: start, End: end, Text: text})
	d.St.Select(start+len(text), start+len(text))
}

// applySpellingSuggestion replaces the misspelled word at issue with
// replacement.
func (a *App) applySpellingSuggestion(d *Document, issue spellIssue, replacement string) {
	if d == nil || replacement == "" {
		return
	}
	a.replaceRange(d, issue.Start, issue.End, replacement)
}

// addWordToDictionary adds word to the user dictionary, persists it and
// refreshes diagnostics so the word is no longer marked.
func (a *App) addWordToDictionary(word string) error {
	if a.spell == nil {
		return nil
	}
	if _, err := a.spell.Add(word); err != nil {
		a.reportError("Dictionary", err)
		return err
	}
	a.checkAllSpelling()
	a.toast("Added \"" + strings.ToLower(strings.TrimSpace(word)) + "\" to the dictionary")
	return nil
}

// spellingMenu fills a context submenu for the misspelled word at issue in d.
func (a *App) spellingMenu(m *ui.Menu, d *Document, issue spellIssue) {
	suggestions := a.spell.Suggestions(issue.Word, 6)
	if len(suggestions) == 0 {
		m.Item("No suggestions").Disabled(true)
	}
	for _, sug := range suggestions {
		s := sug
		m.Item(s).OnClick(func() { a.applySpellingSuggestion(d, issue, s) })
	}
	m.Separator()
	m.Item("Add to Dictionary").OnClick(func() { _ = a.addWordToDictionary(issue.Word) })
}
