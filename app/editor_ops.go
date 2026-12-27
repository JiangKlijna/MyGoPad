package app

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// selectedLineRange returns the zero-based inclusive line range the
// selections cover. With wholeIfNoSelection and no non-empty selection, it
// returns the whole document. A selection ending exactly at the start of a
// line does not include that line.
func selectedLineRange(d *Document, wholeIfNoSelection bool) (first, last int) {
	snap := d.Buf.Snapshot()
	n := snap.LineCount()
	if n == 0 {
		return 0, 0
	}
	sels := d.St.Selections()
	hasSelection := false
	for _, s := range sels {
		if s.Anchor != s.Head {
			hasSelection = true
			break
		}
	}
	if !hasSelection {
		if wholeIfNoSelection {
			return 0, n - 1
		}
		line := d.St.CursorPos().Line
		return max(0, min(line, n-1)), max(0, min(line, n-1))
	}
	lo, hi := snap.Len(), 0
	for _, s := range sels {
		a, b := s.Anchor, s.Head
		if a > b {
			a, b = b, a
		}
		lo, hi = min(lo, a), max(hi, b)
	}
	first = snap.LineOf(max(0, lo))
	last = snap.LineOf(max(0, min(hi, snap.Len())))
	if last > first && hi == snap.LineStart(last) {
		last--
	}
	return max(0, first), min(n-1, last)
}

// transformLines applies fn to the selected lines (or the whole document or
// current line) as one undoable edit named name.
func transformLines(d *Document, wholeIfNoSelection bool, name string, fn func([]string) []string) bool {
	if d.ReadOnly {
		return false
	}
	snap := d.Buf.Snapshot()
	first, last := selectedLineRange(d, wholeIfNoSelection)
	lines := make([]string, last-first+1)
	for i := range lines {
		lines[i] = snap.Line(first + i)
	}
	out := fn(lines)
	// Replacing through the start of the next line removes the range's
	// trailing line ending too; keep a terminator when the range ended in
	// one so the text after it stays on its own line.
	end := snap.LineEnd(last)
	hasEnd := snap.LineEndingAt(last) != ""
	if last+1 < snap.LineCount() {
		end = snap.LineStart(last + 1)
	}
	var b strings.Builder
	for i, l := range out {
		b.WriteString(l)
		if i < len(out)-1 || hasEnd {
			b.WriteByte('\n')
		}
	}
	editStart := snap.LineStart(first)
	newText := b.String()
	old := snap.Slice(editStart, end)
	if old == newText {
		return false
	}
	sels := d.St.Selections()
	d.Buf.Transact(func() {
		d.Buf.NameStep(name)
		d.Buf.Edit(editor.Edit{Start: editStart, End: end, Text: newText})
	})
	// Edits made outside the editor's own commands collapse its selections
	// to their end. Map the selections through the edit so command-line
	// operations such as Comment followed by Uncomment keep acting on the
	// same lines, and the caret stays on its line.
	delta := len(newText) - (end - editStart)
	mapOff := func(off int) int {
		switch {
		case off <= editStart:
			return off
		case off >= end:
			return off + delta
		default:
			return editStart + min(off-editStart, len(newText))
		}
	}
	lineStarts := make([]int, len(out))
	pos := editStart
	for i, l := range out {
		lineStarts[i] = pos
		pos += len(l) + 1
	}
	mapped := make([]editor.Selection, 0, len(sels))
	for _, s := range sels {
		if s.Anchor == s.Head {
			off := s.Head
			newOff := mapOff(off)
			if off >= editStart && off < end {
				if len(out) == 0 {
					newOff = editStart
				} else {
					p := snap.Pos(off)
					rel := max(0, min(p.Line-first, len(out)-1))
					newOff = lineStarts[rel] + min(p.Col, len(out[rel]))
				}
			}
			mapped = append(mapped, editor.Selection{Anchor: newOff, Head: newOff})
			continue
		}
		mapped = append(mapped, editor.Selection{Anchor: mapOff(s.Anchor), Head: mapOff(s.Head)})
	}
	if len(mapped) > 0 {
		d.St.SetSelections(mapped...)
	}
	return true
}

// trimTrailingLines strips spaces and tabs from the ends of lines.
func trimTrailingLines(d *Document, wholeIfNoSelection bool) bool {
	return transformLines(d, wholeIfNoSelection, "Trim Trailing Whitespace", func(lines []string) []string {
		out := make([]string, len(lines))
		for i, l := range lines {
			out[i] = strings.TrimRight(l, " \t")
		}
		return out
	})
}

// removeEmptyLines deletes blank or whitespace-only lines in the range.
func removeEmptyLines(d *Document, wholeIfNoSelection bool) bool {
	return transformLines(d, wholeIfNoSelection, "Remove Empty Lines", func(lines []string) []string {
		out := make([]string, 0, len(lines))
		for _, l := range lines {
			if strings.TrimSpace(l) != "" {
				out = append(out, l)
			}
		}
		return out
	})
}

// sortLinesBy sorts the selected lines (or the selection's lines) with the
// chosen order and comparison. Numeric comparison parses the first number on
// each line, falling back to text for lines without one.
func sortLinesBy(d *Document, desc, caseSensitive, numeric bool) bool {
	return transformLines(d, false, "Sort Lines", func(lines []string) []string {
		out := append([]string(nil), lines...)
		key := func(s string) string {
			if caseSensitive {
				return s
			}
			return strings.ToLower(s)
		}
		numOf := func(s string) (float64, bool) {
			m := numberPrefix.FindString(strings.TrimSpace(s))
			if m == "" {
				return 0, false
			}
			v, err := strconv.ParseFloat(m, 64)
			return v, err == nil
		}
		sort.SliceStable(out, func(i, j int) bool {
			var less bool
			if numeric {
				ni, oki := numOf(out[i])
				nj, okj := numOf(out[j])
				switch {
				case oki && okj && ni != nj:
					less = ni < nj
				case oki != okj:
					less = oki
				default:
					less = key(out[i]) < key(out[j])
				}
			} else {
				less = key(out[i]) < key(out[j])
			}
			if out[i] == out[j] {
				return false
			}
			return less
		})
		if desc {
			for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
				out[i], out[j] = out[j], out[i]
			}
		}
		return out
	})
}

var numberPrefix = regexp.MustCompile(`[-+]?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?`)

// tabsToSpaces replaces leading tabs with spaces using tabSize columns.
func tabsToSpaces(d *Document, tabSize int) bool {
	tabSize = max(1, tabSize)
	return transformLines(d, true, "Tabs to Spaces", func(lines []string) []string {
		out := make([]string, len(lines))
		for i, l := range lines {
			col := 0
			j := 0
			var b strings.Builder
			for j < len(l) && (l[j] == ' ' || l[j] == '\t') {
				if l[j] == '\t' {
					n := tabSize - col%tabSize
					b.WriteString(strings.Repeat(" ", n))
					col += n
				} else {
					b.WriteByte(' ')
					col++
				}
				j++
			}
			b.WriteString(l[j:])
			out[i] = b.String()
		}
		return out
	})
}

// spacesToTabs replaces runs of leading spaces with tabs using tabSize
// columns.
func spacesToTabs(d *Document, tabSize int) bool {
	tabSize = max(1, tabSize)
	return transformLines(d, true, "Spaces to Tabs", func(lines []string) []string {
		out := make([]string, len(lines))
		for i, l := range lines {
			col := 0
			j := 0
			for j < len(l) && (l[j] == ' ' || l[j] == '\t') {
				if l[j] == '\t' {
					col += tabSize - col%tabSize
				} else {
					col++
				}
				j++
			}
			tabs := col / tabSize
			spaces := col % tabSize
			out[i] = strings.Repeat("\t", tabs) + strings.Repeat(" ", spaces) + l[j:]
		}
		return out
	})
}

// lineCommentMarker returns the language's line comment marker, defaulting
// to "//".
func lineCommentMarker(d *Document) string {
	if l := d.Buf.Language(); l != nil && l.LineComment != "" {
		return l.LineComment
	}
	return "//"
}

// commentLines adds the language's line comment marker to every selected
// line that is not blank or already commented. Languages without a line
// comment use the editor's block-comment toggle instead.
func commentLines(d *Document) bool {
	if d.ReadOnly {
		return false
	}
	lang := d.Buf.Language()
	if lang != nil && lang.LineComment == "" {
		// Markup and stylesheet languages use the editor's block-comment
		// toggle instead of a line marker.
		return d.St.Run(editor.ToggleComment)
	}
	// Plain text has no language; "//" is a harmless, familiar marker.
	marker := "//"
	if lang != nil && lang.LineComment != "" {
		marker = lang.LineComment
	}
	changed := transformLines(d, false, "Comment Lines", func(lines []string) []string {
		out := make([]string, len(lines))
		for i, l := range lines {
			trim := strings.TrimLeft(l, " \t")
			indent := l[:len(l)-len(trim)]
			if trim == "" || strings.HasPrefix(trim, marker) {
				out[i] = l
				continue
			}
			sep := " "
			if strings.HasSuffix(marker, " ") || marker == "#" || marker == "--" || marker == ";" || marker == "%" || marker == "!" || marker == "'" {
				sep = ""
			}
			if marker == "#" || marker == "'" || marker == ";" || marker == "%" || marker == "!" {
				sep = " "
			}
			out[i] = indent + marker + sep + trim
		}
		return out
	})
	return changed
}

// uncommentLines removes the language's line comment marker from selected
// lines.
func uncommentLines(d *Document) bool {
	if d.ReadOnly {
		return false
	}
	lang := d.Buf.Language()
	if lang != nil && lang.LineComment == "" {
		return d.St.Run(editor.ToggleComment)
	}
	marker := "//"
	if lang != nil && lang.LineComment != "" {
		marker = lang.LineComment
	}
	return transformLines(d, false, "Uncomment Lines", func(lines []string) []string {
		out := make([]string, len(lines))
		for i, l := range lines {
			trim := strings.TrimLeft(l, " \t")
			indent := l[:len(l)-len(trim)]
			rest, ok := strings.CutPrefix(trim, marker)
			if !ok {
				out[i] = l
				continue
			}
			rest = strings.TrimPrefix(rest, " ")
			out[i] = indent + rest
		}
		return out
	})
}

// duplicateLineDown implements BowPad's Ctrl+D: it duplicates the current
// line (or selected lines) below, leaving the caret on the new copy.
func duplicateLineDown(d *Document) bool {
	before := d.St.Selections()
	return d.St.Run(editor.DuplicateLinesDown) || len(before) == 0
}

// findDefinitions finds symbol definitions in d for the symbol list and go
// to symbol. It recognizes function, type, class and similar declarations
// in common languages.
type symbolItem struct {
	Name string
	Kind string
	Line int
	Col  int
}

var (
	symbolDeclRe = regexp.MustCompile(`^\s*(?:export\s+|default\s+)?(?:pub(?:lic)?\s+|private\s+|protected\s+|internal\s+|static\s+|async\s+|abstract\s+|final\s+|sealed\s+|open\s+|override\s+|virtual\s+|extern\s+|inline\s+|unsafe\s+|local\s+|my\s+)*(func|function|def|class|struct|interface|enum|trait|fun|fn|sub|procedure|type|const|let|var|module|namespace)\s+(?:\([^)]*\)\s*)?([A-Za-z_$][\w$]*)`)
	cFuncRe      = regexp.MustCompile(`^\s*(?:[A-Za-z_][\w:<>\*\[\]&]*\s+)+([A-Za-z_]\w*)\s*\([^;]*\)\s*(?:const\s*)?\{?\s*$`)
)

// findSymbols scans d and returns its top-level-ish symbols in line order.
func findSymbols(d *Document) []symbolItem {
	snap := d.Buf.Snapshot()
	var out []symbolItem
	for i := 0; i < snap.LineCount(); i++ {
		line := snap.Line(i)
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "//") || strings.HasPrefix(trim, "#") || strings.HasPrefix(trim, "/*") || strings.HasPrefix(trim, "*") {
			continue
		}
		if m := symbolDeclRe.FindStringSubmatchIndex(line); m != nil {
			kind := line[m[2]:m[3]]
			name := line[m[4]:m[5]]
			out = append(out, symbolItem{Name: name, Kind: kind, Line: i, Col: m[4]})
			continue
		}
		langName := ""
		if l := d.Buf.Language(); l != nil {
			langName = l.Name
		}
		switch langName {
		case "C", "C++", "C#", "Java", "JavaScript", "TypeScript", "Go", "Rust", "PHP":
			if m := cFuncRe.FindStringSubmatchIndex(line); m != nil && !strings.HasPrefix(trim, "if") && !strings.HasPrefix(trim, "for") && !strings.HasPrefix(trim, "while") && !strings.HasPrefix(trim, "switch") && !strings.HasPrefix(trim, "return") {
				name := line[m[2]:m[3]]
				out = append(out, symbolItem{Name: name, Kind: "func", Line: i, Col: m[2]})
			}
		}
	}
	return out
}

// symbolAtLine returns the nearest symbol at or before line, if any.
func symbolAtLine(syms []symbolItem, line int) (symbolItem, bool) {
	var best symbolItem
	ok := false
	for _, s := range syms {
		if s.Line <= line {
			best, ok = s, true
		}
	}
	return best, ok
}

// headerSourceCandidates returns the likely companion files of path (a
// header and a source) as existing paths, best match first.
func headerSourceCandidates(path string) []string {
	if path == "" {
		return nil
	}
	ext := strings.ToLower(filepathExt(path))
	base := path[:len(path)-len(ext)]
	var cands []string
	add := func(e string) { cands = append(cands, base+e) }
	switch ext {
	case ".h":
		add(".cpp")
		add(".c")
		add(".cc")
		add(".cxx")
	case ".hpp", ".hh", ".hxx":
		add(".cpp")
		add(".cc")
		add(".cxx")
	case ".cpp", ".cc", ".cxx", ".c", ".m", ".mm":
		add(".h")
		add(".hpp")
		add(".hh")
	case ".inl":
		add(".h")
		add(".hpp")
	}
	var out []string
	for _, c := range cands {
		if fileExists(c) {
			out = append(out, c)
		}
	}
	return out
}
