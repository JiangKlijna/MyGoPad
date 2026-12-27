package app

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// searchResult is one matching line found by Find in Files or Find in Open
// Tabs.
type searchResult struct {
	Path  string
	Line  int // zero-based
	Col   int // byte column in the decoded line
	Text  string
	DocID int // nonzero for results in an open tab
}

// searchMatcher builds the regular expression for a query and its options.
func searchMatcher(query string, caseSensitive, wholeWord, isRegex bool) (*regexp.Regexp, error) {
	if query == "" {
		return nil, fmt.Errorf("enter something to search for")
	}
	pattern := query
	if !isRegex {
		pattern = regexp.QuoteMeta(pattern)
	}
	if wholeWord {
		pattern = `\b(?:` + pattern + `)\b`
	}
	if !caseSensitive {
		pattern = `(?i)` + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regular expression: %w", err)
	}
	return re, nil
}

// searchText searches lines of one text and appends results.
func searchText(text string, add func(line, col int, lineText string)) {
	line := 0
	for len(text) > 0 {
		start := 0
		l := text
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			l = text[:i]
			start = i + 1
		} else {
			start = len(text)
		}
		add(line, 0, strings.TrimSuffix(l, "\r"))
		line++
		text = text[start:]
	}
}

// maxSearchFileSize is the largest file Find in Files reads.
const maxSearchFileSize = 8 << 20

// maxSearchResults bounds Find in Files output.
const maxSearchResults = 2000

// searchFolder walks folder and searches each text file. Results are
// collected up to maxSearchResults; the returned summary reports the count.
func searchFolder(folder, query string, caseSensitive, wholeWord, isRegex, subfolders bool) ([]searchResult, string, error) {
	re, err := searchMatcher(query, caseSensitive, wholeWord, isRegex)
	if err != nil {
		return nil, "", err
	}
	folder = filepath.Clean(folder)
	info, err := os.Stat(folder)
	if err != nil {
		return nil, "", err
	}
	if !info.IsDir() {
		return nil, "", fmt.Errorf("%s is not a folder", folder)
	}
	skipDirs := map[string]bool{".git": true, ".hg": true, ".svn": true, "node_modules": true, "__pycache__": true, ".idea": true}
	var results []searchResult
	truncated := false
	filesScanned := 0
	err = filepath.WalkDir(folder, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if path == folder {
				return nil
			}
			if skipDirs[d.Name()] {
				return fs.SkipDir
			}
			if !subfolders {
				return fs.SkipDir
			}
			return nil
		}
		if len(results) >= maxSearchResults {
			truncated = true
			return fs.SkipAll
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > maxSearchFileSize {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if isBinaryData(data) {
			return nil // binary
		}
		enc := detectEncoding(data, "")
		text, err := decodeWithEncoding(data, enc)
		if err != nil {
			return nil
		}
		filesScanned++
		lineNo := 0
		for _, line := range strings.Split(text, "\n") {
			line = strings.TrimSuffix(line, "\r")
			for _, m := range re.FindAllStringIndex(line, -1) {
				results = append(results, searchResult{Path: path, Line: lineNo, Col: m[0], Text: strings.TrimSpace(line)})
				if len(results) >= maxSearchResults {
					truncated = true
					break
				}
			}
			lineNo++
		}
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	summary := fmt.Sprintf("%d matches in %d files", len(results), filesScanned)
	if len(results) == 0 {
		summary = "No matches found"
	} else if truncated {
		summary += fmt.Sprintf(" (showing first %d)", maxSearchResults)
	}
	return results, summary, nil
}

// searchDocuments searches the open documents' current text.
func searchDocuments(docs []*Document, query string, caseSensitive, wholeWord, isRegex bool) ([]searchResult, string, error) {
	re, err := searchMatcher(query, caseSensitive, wholeWord, isRegex)
	if err != nil {
		return nil, "", err
	}
	var results []searchResult
	truncated := false
	for _, d := range docs {
		lineNo := 0
		for _, line := range strings.Split(d.Buf.String(), "\n") {
			for _, m := range re.FindAllStringIndex(line, -1) {
				results = append(results, searchResult{DocID: d.ID, Path: d.Path, Line: lineNo, Col: m[0], Text: strings.TrimSpace(line)})
				if len(results) >= maxSearchResults {
					truncated = true
					break
				}
			}
			if truncated {
				break
			}
			lineNo++
		}
		if truncated {
			break
		}
	}
	summary := fmt.Sprintf("%d matches in %d open tabs", len(results), len(docs))
	if len(results) == 0 {
		summary = "No matches found"
	} else if truncated {
		summary += fmt.Sprintf(" (showing first %d)", maxSearchResults)
	}
	return results, summary, nil
}

// startFindInFiles runs the dialog's search in the background and updates
// its results on the main thread.
func (a *App) startFindInFiles() {
	query := a.ffQuery.Peek()
	folder := strings.TrimSpace(a.ffFolder.Peek())
	caseSensitive, wholeWord, isRegex := a.ffCase.Peek(), a.ffWord.Peek(), a.ffRegex.Peek()
	subfolders := a.ffSubfolders.Peek()
	if folder == "" {
		a.ffSummary.Set("Choose a folder to search")
		return
	}
	if _, err := searchMatcher(query, caseSensitive, wholeWord, isRegex); err != nil {
		a.ffSummary.Set(err.Error())
		return
	}
	a.ffSearching.Set(true)
	a.ffSummary.Set("Searching…")
	a.runAsync(func() {
		results, summary, err := searchFolder(folder, query, caseSensitive, wholeWord, isRegex, subfolders)
		a.uiDo(func() {
			a.ffSearching.Set(false)
			if err != nil {
				a.ffResults.Set(nil)
				a.ffSummary.Set("Search failed: " + err.Error())
				return
			}
			a.ffResults.Set(results)
			a.ffSummary.Set(summary)
		})
	})
}

// startFindInOpenTabs searches the text of every open document in the
// background and shows the results in the same dialog.
func (a *App) startFindInOpenTabs() {
	query := a.ffQuery.Peek()
	caseSensitive, wholeWord, isRegex := a.ffCase.Peek(), a.ffWord.Peek(), a.ffRegex.Peek()
	if _, err := searchMatcher(query, caseSensitive, wholeWord, isRegex); err != nil {
		a.ffSummary.Set(err.Error())
		return
	}
	docs := append([]*Document(nil), a.docs.Peek()...)
	a.ffSearching.Set(true)
	a.ffSummary.Set("Searching…")
	a.runAsync(func() {
		results, summary, err := searchDocuments(docs, query, caseSensitive, wholeWord, isRegex)
		a.uiDo(func() {
			a.ffSearching.Set(false)
			if err != nil {
				a.ffResults.Set(nil)
				a.ffSummary.Set("Search failed: " + err.Error())
				return
			}
			a.ffResults.Set(results)
			a.ffSummary.Set(summary)
		})
	})
}

// replaceLine replaces every match of re in line. For regular expressions the
// replacement may use $1, ${name} and other Go regexp expansion; for literal
// searches it is inserted verbatim.
func replaceLine(re *regexp.Regexp, line, replacement string, isRegex bool) (string, int) {
	matches := re.FindAllStringIndex(line, -1)
	if len(matches) == 0 {
		return line, 0
	}
	if isRegex {
		return re.ReplaceAllString(line, replacement), len(matches)
	}
	return re.ReplaceAllStringFunc(line, func(string) string { return replacement }), len(matches)
}

// replaceFolder replaces matches in every text file under folder, writing
// changed files back in their own encoding and preserving line endings. It
// returns the number of files changed and occurrences replaced.
func replaceFolder(folder, query, replacement string, caseSensitive, wholeWord, isRegex, subfolders bool) (filesChanged, replacements int, err error) {
	re, err := searchMatcher(query, caseSensitive, wholeWord, isRegex)
	if err != nil {
		return 0, 0, err
	}
	folder = filepath.Clean(folder)
	info, err := os.Stat(folder)
	if err != nil {
		return 0, 0, err
	}
	if !info.IsDir() {
		return 0, 0, fmt.Errorf("%s is not a folder", folder)
	}
	skipDirs := map[string]bool{".git": true, ".hg": true, ".svn": true, "node_modules": true, "__pycache__": true, ".idea": true}
	err = filepath.WalkDir(folder, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if path == folder {
				return nil
			}
			if skipDirs[d.Name()] || !subfolders {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		fi, err := d.Info()
		if err != nil || fi.Size() > maxSearchFileSize {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if isBinaryData(data) {
			return nil
		}
		enc := detectEncoding(data, "")
		text, err := decodeWithEncoding(data, enc)
		if err != nil {
			return nil
		}
		lines := strings.Split(text, "\n")
		fileCount := 0
		for i, line := range lines {
			cr := ""
			body := line
			if strings.HasSuffix(body, "\r") {
				body, cr = strings.TrimSuffix(body, "\r"), "\r"
			}
			replaced, n := replaceLine(re, body, replacement, isRegex)
			if n > 0 {
				lines[i] = replaced + cr
				fileCount += n
			}
		}
		if fileCount == 0 {
			return nil
		}
		newText := strings.Join(lines, "\n")
		out, err := encodeWithEncoding(newText, enc)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		mode := fi.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		if err := os.WriteFile(path, out, mode); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		filesChanged++
		replacements += fileCount
		return nil
	})
	if err != nil {
		return filesChanged, replacements, err
	}
	return filesChanged, replacements, nil
}

// replaceDocuments replaces matches in the text of open documents as one
// undoable edit per document. It returns the number of documents changed and
// occurrences replaced.
func replaceDocuments(docs []*Document, query, replacement string, caseSensitive, wholeWord, isRegex bool) (filesChanged, replacements int, err error) {
	re, err := searchMatcher(query, caseSensitive, wholeWord, isRegex)
	if err != nil {
		return 0, 0, err
	}
	type pending struct {
		d       *Document
		newText string
		n       int
	}
	var edits []pending
	for _, d := range docs {
		if d.ReadOnly {
			continue
		}
		lines := strings.Split(d.Buf.String(), "\n")
		count := 0
		for i, line := range lines {
			replaced, n := replaceLine(re, line, replacement, isRegex)
			if n > 0 {
				lines[i] = replaced
				count += n
			}
		}
		if count == 0 {
			continue
		}
		newText := strings.Join(lines, "\n")
		if newText != d.Buf.String() {
			edits = append(edits, pending{d: d, newText: newText, n: count})
		}
	}
	for _, e := range edits {
		d := e.d
		d.Buf.Transact(func() {
			d.Buf.NameStep("Replace in Open Tabs")
			d.Buf.Edit(editor.Edit{Start: 0, End: d.Buf.Len(), Text: e.newText})
		})
		filesChanged++
		replacements += e.n
	}
	return filesChanged, replacements, nil
}

// startReplaceInFolder replaces matches in files under the dialog's folder in
// the background and reports the result in the dialog's summary.
func (a *App) startReplaceInFolder() {
	query, replacement := a.ffQuery.Peek(), a.ffReplace.Peek()
	folder := strings.TrimSpace(a.ffFolder.Peek())
	caseSensitive, wholeWord, isRegex := a.ffCase.Peek(), a.ffWord.Peek(), a.ffRegex.Peek()
	subfolders := a.ffSubfolders.Peek()
	if folder == "" {
		a.ffSummary.Set("Choose a folder to replace in")
		return
	}
	if _, err := searchMatcher(query, caseSensitive, wholeWord, isRegex); err != nil {
		a.ffSummary.Set(err.Error())
		return
	}
	a.ffSearching.Set(true)
	a.ffSummary.Set("Replacing…")
	a.runAsync(func() {
		files, n, err := replaceFolder(folder, query, replacement, caseSensitive, wholeWord, isRegex, subfolders)
		a.uiDo(func() {
			a.ffSearching.Set(false)
			switch {
			case err != nil:
				a.ffSummary.Set(fmt.Sprintf("Replaced %d occurrences in %d files, then failed: %v", n, files, err))
				a.reportError("Replace in Folder", err)
			case n == 0:
				a.ffSummary.Set("No matches found to replace")
			default:
				a.ffSummary.Set(fmt.Sprintf("Replaced %d occurrences in %d files", n, files))
				// Refresh any open documents whose files changed on disk and
				// have no unsaved edits of their own.
				for _, d := range a.docs.Peek() {
					if d.Path != "" && !d.isDirty() {
						if data, rerr := os.ReadFile(d.Path); rerr == nil {
							if text, derr := decodeFileText(data, d.Encoding); derr == nil {
								d.Buf.Reset(text)
								d.setDiffBaseText(text)
								d.Buf.MarkSaved()
								d.refreshMeta()
							}
						}
					}
				}
			}
		})
	})
}

// startReplaceInOpenTabs replaces matches in the open documents' current
// text as undoable edits.
func (a *App) startReplaceInOpenTabs() {
	query, replacement := a.ffQuery.Peek(), a.ffReplace.Peek()
	caseSensitive, wholeWord, isRegex := a.ffCase.Peek(), a.ffWord.Peek(), a.ffRegex.Peek()
	files, n, err := replaceDocuments(a.docs.Peek(), query, replacement, caseSensitive, wholeWord, isRegex)
	if err != nil {
		a.ffSummary.Set(err.Error())
		return
	}
	if n == 0 {
		a.ffSummary.Set("No matches found to replace")
		return
	}
	a.ffSummary.Set(fmt.Sprintf("Replaced %d occurrences in %d open tabs", n, files))
}

// openSearchResult opens the file and line of a Find in Files result.
func (a *App) openSearchResult(res searchResult) {
	var d *Document
	if res.DocID != 0 {
		for _, x := range a.docs.Peek() {
			if x.ID == res.DocID {
				d = x
				break
			}
		}
		if d != nil {
			a.activateDocument(d)
		}
	}
	if d == nil && res.Path != "" {
		var err error
		d, err = a.openPath(res.Path)
		if err != nil {
			a.reportError("Open "+filepath.Base(res.Path), err)
			return
		}
	}
	if d == nil {
		return
	}
	line := max(0, min(res.Line, d.Buf.LineCount()-1))
	col := max(0, min(res.Col, len(d.Buf.Line(line))))
	d.pushCursor(d.St.Cursor())
	d.St.GoTo(editor.Pos{Line: line, Col: col})
	d.St.ScrollTo(line)
	a.findFilesOpen.Set(false)
}

// findFilesResultLabel formats a search result row.
func findFilesResultLabel(res searchResult) string {
	name := filepath.Base(res.Path)
	if res.Path == "" {
		name = fmt.Sprintf("Untitled %d", res.DocID)
	}
	return fmt.Sprintf("%s:%d  %s", name, res.Line+1, res.Text)
}
