package app

import (
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// findFilesDialog shows the Find in Files / Find in Open Tabs dialog.
func (a *App) findFilesDialog() {
	ui.Dialog(a.findFilesOpen, func(panel ui.Element) {
		panel.Label("Find in Files")
		panel.Style(s.Width(800), s.Height(700), s.Padding(18), s.Gap(10))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			iconEl(icFindSel, 20).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Find in Files").Style(s.FontSize(18), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Find in Files").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.findFilesOpen.Set(false) }).Children(func() { iconEl(icClose, 15) })
		})
		ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Text("Find").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.ffQuery).Placeholder("Text or regular expression to find").
				OnSubmit(func() { a.startFindInFiles() }).Label("Search text").AutoFocus().Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Text("Folder").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.TextInput(a.ffFolder).Placeholder("Folder to search").
					OnSubmit(func() { a.startFindInFiles() }).Label("Search folder").Style(s.Grow(1))
				ui.Button("Browse…").OnClick(func() { a.chooseFindFolder() })
			})
		})
		ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Text("Replace with").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(a.ffReplace).Placeholder("Replacement text (optional; regular expressions may use $1)").Label("Replace text").Style(s.Width(s.Fill))
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Checkbox(a.ffCase, "Match case").Label("Match case")
			ui.Checkbox(a.ffWord, "Whole word").Label("Whole word")
			ui.Checkbox(a.ffRegex, "Regular expression").Label("Regular expression")
			ui.Checkbox(a.ffSubfolders, "Include subfolders").Label("Include subfolders")
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.PrimaryButton("Find in Folder").OnClick(func() { a.startFindInFiles() })
			ui.Button("Search Open Tabs").OnClick(func() { a.startFindInOpenTabs() })
			ui.Show(a.ffSearching, func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Spinner().Style(s.Width(14), s.Height(14))
					ui.Text("Searching…").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Box().Style(s.Grow(1))
			ui.Text(a.ffSummary).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.Button("Replace in Folder").OnClick(func() { a.startReplaceInFolder() })
			ui.Button("Replace in Open Tabs").OnClick(func() { a.startReplaceInOpenTabs() })
			ui.Box().Style(s.Grow(1))
			ui.Text("Replace uses the text, folder and options above.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Background(s.Palette.Background), s.Radius(6),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			ui.Show(func() bool { return len(a.ffResults.Get()) == 0 }, func() {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Padding(20)).Children(func() {
					ui.Text("Search a folder or the open tabs").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
					ui.Text("Results show the file, line number and matching text.").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(1), s.Padding(4), s.Width(s.Fill)).Children(func() {
					ui.For(a.ffResults, func(r searchResult) string {
						return fmt.Sprintf("%d|%s|%d|%d", r.DocID, r.Path, r.Line, r.Col)
					}, func(r searchResult) {
						label := findFilesResultLabel(r)
						name := baseName(r.Path)
						if r.Path == "" {
							name = fmt.Sprintf("Untitled %d", r.DocID)
						}
						ui.Row().Label(label).Role(ui.RoleButton).Focusable().
							Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(4, 8), s.Width(s.Fill),
								s.Radius(4), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
							OnClick(func() { a.openSearchResult(r) }).Children(func() {
							ui.Text(fmt.Sprintf("%s:%d", name, r.Line+1)).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.NoWrap(true))
							ui.Text(r.Text).Style(s.FontSize(12), s.SingleLine(true), s.Grow(1))
						})
					})
				})
			})
		})
	})
}

// chooseFindFolder shows the native folder picker for the Find in Files
// dialog and puts the chosen folder in its Folder field.
func (a *App) chooseFindFolder() {
	opts := mygo.OpenDialogOptions{Parent: a.win, Title: "Choose Search Folder", Directory: true}
	if f := a.ffFolder.Peek(); f != "" && fileExists(f) {
		opts.DefaultPath = f
	}
	a.runAsync(func() {
		paths, err := a.pickFiles(opts)
		if err != nil {
			a.uiDo(func() { a.reportError("Choose Search Folder", err) })
			return
		}
		if len(paths) > 0 {
			a.uiDo(func() { a.ffFolder.Set(paths[0]) })
		}
	})
}
