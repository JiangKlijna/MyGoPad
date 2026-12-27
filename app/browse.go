package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// walkFiles calls fn for each regular file under dir, sorted by name, and
// stops early when fn returns false or when walkFiles returns false.
// Hidden entries (leading dot) and common dependency or cache folders are
// skipped; recursive controls whether subfolders are visited.
func walkFiles(dir string, recursive bool, fn func(path string) bool) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return true
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int {
		return strings.Compare(strings.ToLower(a.Name()), strings.ToLower(b.Name()))
	})
	var subdirs []string
	for _, e := range entries {
		name := e.Name()
		if name == "" || strings.HasPrefix(name, ".") {
			continue
		}
		p := filepath.Join(dir, name)
		if e.IsDir() {
			if !recursive {
				continue
			}
			switch strings.ToLower(name) {
			case "node_modules", "vendor", "__pycache__", "$recycle.bin", "system volume information":
				continue
			}
			subdirs = append(subdirs, p)
			continue
		}
		if !fn(p) {
			return false
		}
	}
	for _, sub := range subdirs {
		if !walkFiles(sub, true, fn) {
			return false
		}
	}
	return true
}

// findFilesByName searches folder for file names matching query and returns
// up to limit full paths. Without wildcards query is a case-insensitive
// substring of the name; with * or ? it is a case-insensitive wildcard
// pattern. Exact matches rank first, then prefix matches, then shorter
// relative paths, then alphabetical order.
func findFilesByName(folder, query string, subfolders bool, limit int) []string {
	query = strings.TrimSpace(query)
	if folder == "" || query == "" {
		return nil
	}
	abs, err := filepath.Abs(folder)
	if err != nil {
		abs = folder
	}
	if limit <= 0 {
		limit = 500
	}
	qLower := strings.ToLower(query)
	wildcard := strings.ContainsAny(query, "*?")
	type hit struct {
		path string
		rel  string
		rank int
	}
	var hits []hit
	walkFiles(abs, subfolders, func(p string) bool {
		base := strings.ToLower(filepath.Base(p))
		rank := -1
		if wildcard {
			if ok, _ := filepath.Match(qLower, base); ok {
				rank = 0
			}
		} else {
			switch {
			case base == qLower:
				rank = 0
			case strings.HasPrefix(base, qLower):
				rank = 1
			case strings.Contains(base, qLower):
				rank = 2
			}
		}
		if rank >= 0 {
			rel, relErr := filepath.Rel(abs, p)
			if relErr != nil {
				rel = filepath.Base(p)
			}
			hits = append(hits, hit{path: p, rel: rel, rank: rank})
		}
		return len(hits) < limit*8
	})
	slices.SortStableFunc(hits, func(x, y hit) int {
		if x.rank != y.rank {
			return x.rank - y.rank
		}
		if len(x.rel) != len(y.rel) {
			return len(x.rel) - len(y.rel)
		}
		return strings.Compare(strings.ToLower(x.rel), strings.ToLower(y.rel))
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.path
	}
	return out
}

// randomFileActive opens a random file from the active file's folder in
// place of the active tab, as BowPad's Random File command. Files already
// shown for that folder are skipped until every file has been shown; when
// non-.txt files are available they are preferred.
func (a *App) randomFileActive() {
	d := a.activeDoc()
	if d == nil {
		return
	}
	if d.Path == "" {
		a.toast("Save the file first; Random File needs its folder")
		return
	}
	dir := filepath.Dir(d.Path)
	if a.randomShown == nil {
		a.randomShown = map[string]map[string]bool{}
	}
	shown := a.randomShown[dir]
	if shown == nil {
		shown = map[string]bool{}
		a.randomShown[dir] = shown
	}
	files := make([]string, 0, 64)
	walkFiles(dir, true, func(p string) bool {
		files = append(files, p)
		return len(files) < 20000
	})
	pool := make([]string, 0, len(files))
	for _, p := range files {
		if !pathsEqual(p, d.Path) && !shown[p] {
			pool = append(pool, p)
		}
	}
	if len(pool) == 0 {
		// Every file was shown: start a new round for this folder.
		shown = map[string]bool{}
		a.randomShown[dir] = shown
		for _, p := range files {
			if !pathsEqual(p, d.Path) {
				pool = append(pool, p)
			}
		}
	}
	if len(pool) == 0 {
		a.toast("No other files in this folder")
		return
	}
	nonTxt := make([]string, 0, len(pool))
	for _, p := range pool {
		if !strings.EqualFold(filepath.Ext(p), ".txt") {
			nonTxt = append(nonTxt, p)
		}
	}
	if len(nonTxt) > 0 {
		pool = nonTxt
	}
	idx := 0
	if a.randInt != nil {
		idx = a.randInt(len(pool))
	}
	idx = ((idx % len(pool)) + len(pool)) % len(pool)
	chosen := pool[idx]
	shown[chosen] = true
	if _, err := a.openPath(chosen); err != nil {
		a.reportError("Random File", err)
		return
	}
	a.forceCloseDocument(d)
	a.toast("Opened " + filepath.Base(chosen) + " (random file)")
}

// openFindFile shows the Find File dialog in the active file's folder.
func (a *App) openFindFile() {
	a.findFileQuery.Set("")
	if folder := a.effectiveRootDir(); folder != "" {
		a.findFileFolder.Set(folder)
	}
	a.findFileSubfolders.Set(true)
	a.findFileResults.Set(nil)
	a.findFileSummary.Set("")
	a.findFileOpen.Set(true)
}

// startFindFile searches the dialog's folder for file names matching its
// query. A single match opens immediately; several matches are listed.
func (a *App) startFindFile() {
	folder := strings.TrimSpace(a.findFileFolder.Peek())
	query := strings.TrimSpace(a.findFileQuery.Peek())
	if query == "" {
		a.findFileSummary.Set("Enter a file name")
		return
	}
	if folder == "" {
		a.findFileSummary.Set("Enter a folder")
		return
	}
	if info, err := os.Stat(folder); err != nil || !info.IsDir() {
		a.findFileSummary.Set("Folder not found")
		return
	}
	sub := a.findFileSubfolders.Peek()
	a.findFileSummary.Set("Searching…")
	a.runAsync(func() {
		results := findFilesByName(folder, query, sub, 500)
		a.uiDo(func() {
			if len(results) == 1 {
				a.openFindFileResult(results[0])
				return
			}
			a.findFileResults.Set(results)
			if len(results) == 0 {
				a.findFileSummary.Set("No files match")
			} else {
				a.findFileSummary.Set(fmt.Sprintf("%d files found", len(results)))
			}
		})
	})
}

// openFindFileResult closes the Find File dialog and opens the chosen file.
func (a *App) openFindFileResult(path string) {
	a.findFileOpen.Set(false)
	if _, err := a.openPath(path); err != nil {
		a.reportError("Open "+baseName(path), err)
	}
}

// findFileDisplayPath returns the path of p relative to the Find File
// dialog's folder for display.
func (a *App) findFileDisplayPath(p string) string {
	if folder := a.findFileFolder.Peek(); folder != "" {
		if rel, err := filepath.Rel(folder, p); err == nil {
			return rel
		}
	}
	return p
}

// findFileDialog renders the Find File dialog, BowPad's Find File mode for
// locating files by name inside a folder.
func (a *App) findFileDialog() {
	ui.Dialog(a.findFileOpen, func(panel ui.Element) {
		panel.Label("Find File")
		panel.Style(s.Width(700), s.Height(600), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icFind, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Find File").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Find File").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.findFileOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("Find files by name in the active file's folder. Use * and ? as wildcards, or part of a name.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("Folder").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.findFileFolder).Placeholder("Folder to search").Label("Find file folder").Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("File name").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.findFileQuery).Placeholder("Part of a file name, or a wildcard such as *.go").
				OnSubmit(a.startFindFile).Label("File name").AutoFocus().Style(s.Width(s.Fill))
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(12), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.Checkbox(a.findFileSubfolders, "Include subfolders").Label("Include subfolders")
			ui.PrimaryButton("Find").OnClick(a.startFindFile)
			ui.Box().Style(s.Grow(1))
			ui.Text(a.findFileSummary).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(s.Palette.Background), s.Radius(6),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			ui.Show(func() bool { return len(a.findFileResults.Get()) == 0 }, func() {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Padding(20)).Children(func() {
					ui.Text("Type a file name and press Enter").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
					ui.Text("A single match opens immediately; several matches are listed here.").
						Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(1), s.Padding(4), s.Width(s.Fill)).Children(func() {
					ui.For(a.findFileResults, func(p string) string { return p }, func(p string) {
						rel := a.findFileDisplayPath(p)
						ui.Row().Label(rel).Role(ui.RoleButton).Focusable().
							Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(4, 8), s.Width(s.Fill),
								s.Radius(4), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
							OnClick(func() { a.openFindFileResult(p) }).Children(func() {
							ui.Text(rel).Style(s.FontSize(12), s.SingleLine(true), s.Grow(1))
						})
					})
				})
			})
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Button("Close").OnClick(func() { a.findFileOpen.Set(false) })
		})
	})
}
