package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// allLanguagesLabel is the language choice that makes a user snippet
// available in every language.
const allLanguagesLabel = "All Languages"

// userSnippet is a completion snippet the user added in the Snippet Manager.
type userSnippet struct {
	Label    string `json:"label"`
	Language string `json:"language"`
	Body     string `json:"body"`
	Detail   string `json:"detail,omitempty"`
}

// snippetFilePath returns the file where user snippets of a config directory
// are stored.
func snippetFilePath(dir string) string {
	return filepath.Join(dir, "snippets.json")
}

// loadUserSnippets reads and validates user snippets. Entries whose template
// cannot be parsed are skipped so a hand-edited file cannot break completion.
func loadUserSnippets(dir string) []userSnippet {
	data, err := os.ReadFile(snippetFilePath(dir))
	if err != nil {
		return nil
	}
	var list []userSnippet
	if err := json.Unmarshal(data, &list); err != nil {
		return nil
	}
	out := make([]userSnippet, 0, len(list))
	for _, sn := range list {
		sn.Label = strings.TrimSpace(sn.Label)
		sn.Language = strings.TrimSpace(sn.Language)
		if sn.Language == "" {
			sn.Language = allLanguagesLabel
		}
		if sn.Label == "" || strings.TrimSpace(sn.Body) == "" {
			continue
		}
		if _, err := editor.ParseSnippet(sn.Body); err != nil {
			continue
		}
		out = append(out, sn)
	}
	return out
}

// saveUserSnippets writes the user snippet list to snippets.json.
func (a *App) saveUserSnippets() error {
	if err := os.MkdirAll(a.configDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(a.snippets, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(snippetFilePath(a.configDir), data)
}

// refreshSnippetList updates the signal the Snippet Manager's list binds to.
func (a *App) refreshSnippetList() {
	a.snippetList.Set(slices.Clone(a.snippets))
}

// openSnippetManager shows the Snippet Manager with cleared fields.
func (a *App) openSnippetManager() {
	a.snippetLabel.Set("")
	a.snippetLang.Set(allLanguagesLabel)
	a.snippetBody.Set("")
	a.snippetMsg.Set("")
	a.refreshSnippetList()
	a.snippetsOpen.Set(true)
}

// editUserSnippet loads a snippet into the dialog's fields.
func (a *App) editUserSnippet(sn userSnippet) {
	a.snippetLabel.Set(sn.Label)
	a.snippetLang.Set(sn.Language)
	a.snippetBody.Set(sn.Body)
	a.snippetMsg.Set("Editing " + sn.Label)
}

// saveUserSnippet adds a snippet or updates one with the same label and
// language. It validates the label and the snippet template.
func (a *App) saveUserSnippet() bool {
	label := strings.TrimSpace(a.snippetLabel.Peek())
	lang := a.snippetLang.Peek()
	if lang == "" {
		lang = allLanguagesLabel
	}
	body := a.snippetBody.Peek()
	if label == "" {
		a.snippetMsg.Set("Enter a snippet name")
		return false
	}
	if strings.TrimSpace(body) == "" {
		a.snippetMsg.Set("Enter the snippet text")
		return false
	}
	if _, err := editor.ParseSnippet(body); err != nil {
		a.snippetMsg.Set("Invalid snippet: " + err.Error())
		return false
	}
	if lang != allLanguagesLabel && lang != "Plain Text" && languageByToken(lang) == nil {
		a.snippetMsg.Set("Choose a valid language")
		return false
	}
	updated := false
	for i := range a.snippets {
		if strings.EqualFold(a.snippets[i].Label, label) && strings.EqualFold(a.snippets[i].Language, lang) {
			a.snippets[i].Body = body
			updated = true
			break
		}
	}
	if !updated {
		a.snippets = append(a.snippets, userSnippet{Label: label, Language: lang, Body: body, Detail: "user snippet"})
	}
	if err := a.saveUserSnippets(); err != nil {
		a.snippetMsg.Set("Could not save snippets: " + err.Error())
		return false
	}
	a.refreshSnippetList()
	if updated {
		a.snippetMsg.Set("Updated snippet " + label)
	} else {
		a.snippetMsg.Set("Added snippet " + label)
	}
	return true
}

// deleteUserSnippet removes the snippet with label and language.
func (a *App) deleteUserSnippet(label, lang string) bool {
	label = strings.TrimSpace(label)
	if lang == "" {
		lang = allLanguagesLabel
	}
	for i, sn := range a.snippets {
		if strings.EqualFold(sn.Label, label) && strings.EqualFold(sn.Language, lang) {
			a.snippets = slices.Delete(a.snippets, i, i+1)
			if err := a.saveUserSnippets(); err != nil {
				a.snippetMsg.Set("Could not save snippets: " + err.Error())
				return false
			}
			a.refreshSnippetList()
			a.snippetMsg.Set("Deleted snippet " + label)
			return true
		}
	}
	a.snippetMsg.Set("No user snippet named " + label + " for " + lang)
	return false
}

// deleteSnippetFromDialog removes the snippet named in the dialog's fields.
func (a *App) deleteSnippetFromDialog() {
	if a.deleteUserSnippet(a.snippetLabel.Peek(), a.snippetLang.Peek()) {
		a.snippetLabel.Set("")
		a.snippetBody.Set("")
	}
}

// userSnippetCompletions returns the parsed user snippets available in lang.
func (a *App) userSnippetCompletions(lang string) []editor.Completion {
	var out []editor.Completion
	for _, sn := range a.snippets {
		if !strings.EqualFold(sn.Language, allLanguagesLabel) && !strings.EqualFold(sn.Language, lang) {
			continue
		}
		parsed, err := editor.ParseSnippet(sn.Body)
		if err != nil {
			continue
		}
		detail := sn.Detail
		if detail == "" {
			detail = "user snippet"
		}
		out = append(out, editor.Completion{Label: sn.Label, Kind: editor.CompletionSnippet, Detail: detail, Snippet: parsed})
	}
	return out
}

// snippetLanguages returns the language options of the Snippet Manager.
func snippetLanguages() []string {
	return append([]string{allLanguagesLabel}, languageNames()...)
}

// snippetKey returns a unique list key for a snippet.
func snippetKey(sn userSnippet) string { return sn.Language + "\x00" + sn.Label }

// snippetManagerDialog renders the Snippet Manager.
func (a *App) snippetManagerDialog() {
	ui.Dialog(a.snippetsOpen, func(panel ui.Element) {
		panel.Label("Snippet Manager")
		panel.Style(s.Width(720), s.Height(680), s.Padding(18), s.Gap(10), s.Overflow(s.Clip))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			iconEl(icSnippet, 18).Style(s.TextColor(s.Palette.Accent))
			ui.Text("Snippet Manager").Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button("").Label("Close Snippet Manager").Tooltip("Close").Style(qatStyle).
				OnClick(func() { a.snippetsOpen.Set(false) }).Children(func() { iconEl(icClose, 14) })
		})
		ui.Text("User snippets appear in autocomplete together with the built-in snippets. Use ${1:placeholder}, $0 for the final caret, or Tab to visit fields.").
			Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))

		// Saved snippets.
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("YOUR SNIPPETS").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
			ui.Box().Style(s.Height(130), s.Width(s.Fill), s.Background(s.Palette.Background), s.Radius(6),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
				ui.Show(func() bool { return len(a.snippetList.Get()) == 0 }, func() {
					ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text("No user snippets yet").Style(s.TextColor(s.Palette.TextMuted))
					})
				})
				ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Gap(1), s.Padding(3), s.Width(s.Fill)).Children(func() {
						ui.For(a.snippetList, snippetKey, func(sn userSnippet) {
							label := sn.Label + "  ·  " + sn.Language
							ui.Row().Label(label).Role(ui.RoleButton).Focusable().
								Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(4, 8), s.Width(s.Fill),
									s.Radius(4), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
								OnClick(func() { a.editUserSnippet(sn) }).Children(func() {
								ui.Text(sn.Label).Style(s.FontSize(12), s.FontWeight(s.Medium), s.NoWrap(true))
								ui.Text(sn.Language).Style(s.FontSize(11), s.TextColor(s.Palette.Accent))
								ui.Text(sn.Body).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1))
							})
						})
					})
				})
			})
		})

		// Editor fields.
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(10), s.Width(s.Fill), s.Align(s.End)).Children(func() {
			ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
				ui.Text("Name (autocomplete label)").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.TextInput(a.snippetLabel).Placeholder("e.g. logd").Label("Snippet name").Style(s.Width(s.Fill))
			})
			ui.Column().Style(s.Gap(4), s.Width(190), s.NoShrink(true)).Children(func() {
				ui.Text("Language").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.Select(a.snippetLang, snippetLanguages()).Label("Snippet language").Style(s.Width(s.Fill))
			})
		})
		ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
			ui.Text("Snippet text").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.TextArea(a.snippetBody).Placeholder("e.g. console.log(${1:value});").Label("Snippet text").
				Style(s.Width(s.Fill), s.MinHeight(90), s.MaxHeight(150))
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.PrimaryButton("Save Snippet").OnClick(func() { a.saveUserSnippet() })
			ui.Button("Delete Snippet").OnClick(a.deleteSnippetFromDialog)
			ui.Button("New Snippet").OnClick(func() {
				a.snippetLabel.Set("")
				a.snippetBody.Set("")
				a.snippetLang.Set(allLanguagesLabel)
				a.snippetMsg.Set("")
			})
			ui.Box().Style(s.Grow(1))
			ui.Text(a.snippetMsg).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Text("Built-in snippets: Go, JavaScript, TypeScript, Python, Rust, C-family, HTML, CSS and Markdown. Turn autocomplete off in Settings to disable all suggestions.").
			Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
	})
}
