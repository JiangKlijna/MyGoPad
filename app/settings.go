package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Settings are the user's preferences, saved as JSON in the app's config
// directory.
type Settings struct {
	Theme               string   `json:"theme"`        // theme family: bowpad, vscode, eclipse, idea, solarized (see themes.go)
	ThemeVariant        string   `json:"themeVariant"` // appearance of that family: light, dark, system (follow desktop)
	RibbonSize          string   `json:"ribbonSize"`   // ribbon toolbar size: small, default, large
	FontSize            float64  `json:"fontSize"`
	FontFamily          string   `json:"fontFamily"`
	FontBold            bool     `json:"fontBold"`   // editor base font bold (BowPad View/FontBold)
	FontItalic          bool     `json:"fontItalic"` // editor base font italic (BowPad View/FontItalic)
	TabSize             int      `json:"tabSize"`
	UseTabs             bool     `json:"useTabs"`
	WordWrap            bool     `json:"wordWrap"`
	WrapIndent          bool     `json:"wrapIndent"`       // indent wrapped continuation rows (MyGo WrapIndentSame)
	WrapIndentDeeper    bool     `json:"wrapIndentDeeper"` // use MyGo WrapIndentDeeper (leading spaces + TabSize)
	LineNumbers         bool     `json:"lineNumbers"`
	Folding             bool     `json:"folding"`        // show fold markers and allow folding commands
	ShowWhitespace      string   `json:"showWhitespace"` // none, selection, trailing, all
	HighlightLine       bool     `json:"highlightActiveLine"`
	BracketColors       bool     `json:"bracketColors"`
	AutoBraces          bool     `json:"autoBraces"`
	AutoComplete        bool     `json:"autoComplete"`
	AutoSave            bool     `json:"autoSave"`
	RestoreSession      bool     `json:"restoreSession"`
	SessionBackup       bool     `json:"sessionBackup"` // back up unsaved buffers when closing
	DefaultEncoding     string   `json:"defaultEncoding"`
	DefaultEOL          string   `json:"defaultEOL"` // "\r\n", "\n", "\r"
	WrapGuide           int      `json:"wrapGuide"`
	Recent              []string `json:"recent"`
	FileTreeOpen        bool     `json:"fileTreeOpen"`
	FileTreeWidth       float64  `json:"fileTreeWidth"`
	LastFolder          string   `json:"lastFolder"` // folder of the active file, where file dialogs start
	Minimap             bool     `json:"minimap"`
	ConfirmOnClose      bool     `json:"confirmOnClose"`
	SpellCheck          bool     `json:"spellCheck"`
	SpellLanguage       string   `json:"spellLanguage"`       // auto, builtin, system:<lang>
	SpellCheckUppercase bool     `json:"spellCheckUppercase"` // check words with capital letters in the middle / acronyms
	SpellCheckAll       bool     `json:"spellCheckAll"`       // check every word; false checks only comments and strings in code
	TabColorByPath      bool     `json:"tabColorByPath"`
	RememberOpenTabs    bool     `json:"rememberOpenTabs"`

	// Windows integration: whether the first-run association prompt was
	// shown, and the extensions the user chose as MyGoPad defaults.
	FileAssocPrompted bool     `json:"fileAssocPrompted,omitempty"`
	FileAssociations  []string `json:"fileAssociations,omitempty"`

	// Custom syntax colors (Style Configurator).
	CustomStyle bool        `json:"customStyle"`
	StyleColors StyleColors `json:"styleColors"`

	// Page Setup margins in thousandths of an inch, as returned by the
	// Windows PageSetupDlg. BowPad's default is one inch per side; all zero
	// means "use only the printer's unprintable margins" (BowPad's behaviour
	// when every Page Setup margin is zero).
	PrintPageMarginLeft   int `json:"printPageMarginLeft"`
	PrintPageMarginTop    int `json:"printPageMarginTop"`
	PrintPageMarginRight  int `json:"printPageMarginRight"`
	PrintPageMarginBottom int `json:"printPageMarginBottom"`

	// Legacy custom commands (migrated to JavaScript plugins on startup)
	// and shortcut overrides.
	CustomCommands []CustomCommand   `json:"customCommands,omitempty"`
	KeyBindings    map[string]string `json:"keyBindings,omitempty"`
}

// CustomCommand is the legacy user-defined command line stored by older
// versions. newApp migrates each one into a JavaScript plugin.
type CustomCommand struct {
	Name     string `json:"name"`
	Command  string `json:"command"`
	Shortcut string `json:"shortcut,omitempty"`
}

// defaultSettings returns the defaults of a fresh installation.
func defaultSettings() Settings {
	eol := "\n"
	if runtime.GOOS == "windows" {
		eol = "\r\n"
	}
	return Settings{
		Theme:                 defaultThemeFamilyID,
		ThemeVariant:          themeVariantSystem,
		RibbonSize:            "default",
		FontSize:              13,
		TabSize:               4,
		UseTabs:               false,
		WordWrap:              false,
		LineNumbers:           true,
		Folding:               true,
		ShowWhitespace:        "selection",
		HighlightLine:         true,
		BracketColors:         true,
		AutoBraces:            true,
		AutoComplete:          true,
		AutoSave:              false,
		RestoreSession:        true,
		SessionBackup:         true,
		DefaultEncoding:       EncUTF8,
		DefaultEOL:            eol,
		WrapGuide:             0,
		FileTreeOpen:          true,
		FileTreeWidth:         260,
		Minimap:               false,
		ConfirmOnClose:        true,
		SpellCheck:            false,
		SpellLanguage:         "auto",
		SpellCheckUppercase:   true,
		SpellCheckAll:         true,
		TabColorByPath:        true,
		RememberOpenTabs:      true,
		StyleColors:           defaultStyleColors(),
		PrintPageMarginLeft:   printDefaultMarginMils,
		PrintPageMarginTop:    printDefaultMarginMils,
		PrintPageMarginRight:  printDefaultMarginMils,
		PrintPageMarginBottom: printDefaultMarginMils,
		KeyBindings:           map[string]string{},
	}
}

// normalizeSettings fixes up values read from an old or hand-edited file and
// fills defaults for settings that are missing.
func normalizeSettings(s Settings) Settings {
	d := defaultSettings()
	themeSel := normalizeThemeSelection(s.Theme, s.ThemeVariant)
	s.Theme, s.ThemeVariant = themeSel.Family, themeSel.Variant
	s.RibbonSize = normalizeRibbonSize(s.RibbonSize)
	if s.FontSize < 8 || s.FontSize > 48 {
		s.FontSize = d.FontSize
	}
	if s.TabSize < 1 || s.TabSize > 16 {
		s.TabSize = d.TabSize
	}
	if !slices.Contains([]string{"none", "selection", "trailing", "all"}, s.ShowWhitespace) {
		s.ShowWhitespace = d.ShowWhitespace
	}
	if !slices.Contains(EncodingNames, s.DefaultEncoding) {
		s.DefaultEncoding = d.DefaultEncoding
	}
	if s.DefaultEOL != "\r\n" && s.DefaultEOL != "\n" && s.DefaultEOL != "\r" {
		s.DefaultEOL = d.DefaultEOL
	}
	if s.WrapGuide < 0 || s.WrapGuide > 1000 {
		s.WrapGuide = 0
	}
	if s.FileTreeWidth < 160 || s.FileTreeWidth > 600 {
		s.FileTreeWidth = d.FileTreeWidth
	}
	s.StyleColors = normalizeStyleColors(s.StyleColors)
	if !validSpellLanguageSetting(s.SpellLanguage) {
		s.SpellLanguage = d.SpellLanguage
	}
	// Missing margin settings decode as zero. Zero is a meaningful BowPad
	// value ("use the printer's unprintable margins"), so defaults are filled
	// before decoding in loadSettings; here only out-of-range values are fixed.
	for _, m := range []*int{&s.PrintPageMarginLeft, &s.PrintPageMarginTop, &s.PrintPageMarginRight, &s.PrintPageMarginBottom} {
		if *m < 0 || *m > 5000 {
			*m = 0
		}
	}
	if s.CustomCommands == nil {
		s.CustomCommands = []CustomCommand{}
	}
	if s.KeyBindings == nil {
		s.KeyBindings = map[string]string{}
	}
	// Bool settings that default to true need their value from the file.
	// A JSON document that omits them decodes them as false, which is a
	// legitimate choice for settings toggled off, so loadSettings fills the
	// defaults before decoding.
	return s
}

// validSpellLanguageSetting reports whether s is a spell checker choice the
// settings accept: "auto", "builtin", or "system:<language tag>".
func validSpellLanguageSetting(s string) bool {
	if s == "auto" || s == "builtin" {
		return true
	}
	lang, ok := strings.CutPrefix(s, "system:")
	if !ok || lang == "" || len(lang) > 64 {
		return false
	}
	for i := 0; i < len(lang); i++ {
		c := lang[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// configDirectory returns the directory holding settings.json and session.json.
func configDirectory() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "mygopad")
}

// loadSettings reads settings from dir/settings.json. Missing or invalid
// files yield the defaults; fields missing from an older file keep their
// default value.
func loadSettings(dir string) Settings {
	s := defaultSettings()
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		return s
	}
	// Decode over the defaults so settings added later start with the
	// defaults instead of their zero value.
	if err := json.Unmarshal(data, &s); err != nil {
		return defaultSettings()
	}
	s = normalizeSettings(s)
	if s.Recent == nil {
		s.Recent = []string{}
	}
	return s
}

// saveSettings writes settings atomically to dir/settings.json.
func saveSettings(dir string, s Settings) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, "settings.json"), data)
}

// SessionSelection is one editor selection/caret saved with a tab. Anchor and
// Head are byte offsets in the buffer's LF-normalized text.
type SessionSelection struct {
	Anchor int `json:"anchor"`
	Head   int `json:"head"`
}

// SessionTextEdit is one reconstructed undo step: Old is the raw text
// (with its line endings) removed at normalized offset Start, and New is the
// raw text inserted there. Offsets count bytes in the buffer's normalized
// text, as editor.Edit does.
type SessionTextEdit struct {
	Start int    `json:"start"`
	Old   string `json:"old,omitempty"`
	New   string `json:"new,omitempty"`
}

// SessionUndoStep is one step of undo or redo history with its undo name.
type SessionUndoStep struct {
	Name string          `json:"name,omitempty"`
	Edit SessionTextEdit `json:"edit"`
}

// SessionHistory is a tab's undo/redo history. Undo steps are in forward
// chronological order (oldest first, ending at the tab's current text); Redo
// steps continue from the current text in the order Redo would apply them.
type SessionHistory struct {
	Undo []SessionUndoStep `json:"undo,omitempty"`
	Redo []SessionUndoStep `json:"redo,omitempty"`
}

// SessionEntry is one tab saved in session.json. Entries without Backup are
// ordinary files reopened from disk or clean untitled tabs. Entries with
// Backup carry the unsaved buffer of a dirty or untitled tab in the session
// backup directory; restoring them marks the document dirty relative to its
// original file. Selections, Folded, ScrollY/ScrollX and History restore the
// tab's editor view and undo/redo state.
type SessionEntry struct {
	Path          string             `json:"path,omitempty"`
	Title         string             `json:"title,omitempty"`
	Backup        string             `json:"backup,omitempty"`
	Encoding      string             `json:"encoding,omitempty"`
	SavedEncoding string             `json:"savedEncoding,omitempty"`
	Language      string             `json:"language,omitempty"`
	AutoLang      bool               `json:"autoLang,omitempty"`
	OrigModUnix   int64              `json:"origModUnix,omitempty"`
	Active        bool               `json:"active,omitempty"`
	Selections    []SessionSelection `json:"selections,omitempty"`
	Folded        []int              `json:"folded,omitempty"`
	ScrollY       float64            `json:"scrollY,omitempty"`
	ScrollX       float32            `json:"scrollX,omitempty"`
	History       *SessionHistory    `json:"history,omitempty"`
}

// Session is the list of files to reopen at the next start. The file tree
// follows the active file, so no folder is stored. Files and Active are kept
// for compatibility with older session.json files; Entries additionally keep
// unsaved buffers (Backup) and metadata needed to restore dirty tabs.
type Session struct {
	Files   []string       `json:"files"`
	Active  string         `json:"active,omitempty"`
	Entries []SessionEntry `json:"entries,omitempty"`
	// Closed holds unsaved buffers of dirty tabs closed without saving. Their
	// Backup files live in the closed-backup directory, not the open-session
	// backup directory, and are restored as dirty tabs on the next start.
	Closed []SessionEntry `json:"closed,omitempty"`
}

// loadSession reads dir/session.json, returning an empty session when it is
// missing or invalid.
func loadSession(dir string) Session {
	var s Session
	data, err := os.ReadFile(filepath.Join(dir, "session.json"))
	if err == nil {
		_ = json.Unmarshal(data, &s)
	}
	return s
}

// saveSession writes session.jsonatomically.
func saveSession(dir string, s Session) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(dir, "session.json"), data)
}

// writeFileAtomic writes data to path through a temporary file in the same
// directory, replacing path only once the write succeeds.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".mygopad-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	cleanup := func() { _ = os.Remove(name) }
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(name, path); err != nil {
		// Windows does not replace an existing file with Rename.
		_ = os.Remove(path)
		if err2 := os.Rename(name, path); err2 != nil {
			cleanup()
			return err2
		}
	}
	return nil
}

// addRecent moves path to the front of the recent file list, keeping at most
// 20 entries, and returns the new list.
func addRecent(recent []string, path string) []string {
	if path == "" {
		return recent
	}
	out := []string{path}
	for _, p := range recent {
		if !strings.EqualFold(p, path) {
			out = append(out, p)
		}
	}
	if len(out) > 20 {
		out = out[:20]
	}
	return out
}

// removeRecent removes path from the recent file list.
func removeRecent(recent []string, path string) []string {
	out := make([]string, 0, len(recent))
	for _, p := range recent {
		if !strings.EqualFold(p, path) {
			out = append(out, p)
		}
	}
	return out
}
