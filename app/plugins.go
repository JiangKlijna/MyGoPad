package app

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/jiangklijna/MyGoPad/internal/plugins"
)

// pluginIconChoice is one icon a plugin button can use.
type pluginIconChoice struct {
	Key   string
	Label string
	Icon  *ui.SVG
}

// pluginIconChoices lists the icon catalog offered in the plugin manager.
var pluginIconChoices = []pluginIconChoice{
	{"code", "Code", icCode},
	{"terminal", "Terminal", icTerminal},
	{"lightning", "Lightning", icLightning},
	{"globe", "Globe", icGlobe},
	{"braces", "Braces", icBraces},
	{"command", "Command", icCustomCmd},
	{"palette", "Palette", icPalette},
	{"spell", "Spell", icSpell},
	{"snippet", "Snippet", icSnippet},
	{"regex", "Regex", icRegex},
	{"sort", "Sort", icSort},
	{"case", "Case", icCase},
	{"trim", "Trim", icTrim},
	{"wrap", "Wrap", icWrap},
	{"selection", "Selection", icSelection},
	{"file", "File", icFile},
	{"folder", "Folder", icFolderOp},
	{"save", "Save", icSave},
	{"copy", "Copy", icCopy},
	{"cut", "Cut", icCut},
	{"search", "Search", icFind},
	{"hash", "Hash", icHash},
	{"link", "Link", icLink},
	{"lock", "Lock", icLock},
	{"bookmark", "Bookmark", icBookmark},
	{"tag", "Tag", icTag},
	{"flag", "Flag", icFlag},
	{"star", "Star", icStar},
	{"heart", "Heart", icHeart},
	{"book", "Book", icBook},
	{"rocket", "Rocket", icRocket},
	{"shield", "Shield", icShield},
	{"bug", "Bug", icBug},
	{"play", "Play", icPlay},
	{"check", "Check", icCheck},
	{"wrench", "Wrench", icWrench},
	{"settings", "Settings", icSettings},
	{"calendar", "Calendar", icCalendar},
	{"clock", "Clock", icClock},
	{"compass", "Compass", icCompass},
	{"location", "Location", icLocation},
	{"home", "Home", icHome},
	{"key", "Key", icKey},
	{"eye", "Eye", icEye},
	{"bell", "Bell", icBell},
	{"mail", "Mail", icMail},
	{"cloud", "Cloud", icCloud},
	{"download", "Download", icDownload},
	{"upload", "Upload", icUpload},
	{"database", "Database", icDatabase},
	{"server", "Server", icServer},
	{"wifi", "WiFi", icWifi},
	{"cpu", "CPU", icCPU},
	{"layers", "Layers", icLayers},
	{"grid", "Grid", icGrid},
	{"chart", "Chart", icChart},
	{"activity", "Activity", icActivity},
	{"filter", "Filter", icFilter},
	{"package", "Package", icPackage},
	{"gift", "Gift", icGift},
	{"coffee", "Coffee", icCoffee},
	{"monitor", "Monitor", icMonitor},
	{"printer", "Printer", icPrint},
	{"keyboard", "Keyboard", icKeyboard},
	{"trash", "Trash", icTrash},
	{"info", "Info", icInfo},
}

// pluginColorChoice is one color swatch in the plugin manager.
type pluginColorChoice struct {
	Label string
	Hex   string
}

var pluginColorChoices = []pluginColorChoice{
	{"Default", ""},
	{"Amber", "#eab308"},
	{"Orange", "#ea580c"},
	{"Red", "#dc2626"},
	{"Pink", "#db2777"},
	{"Purple", "#7c3aed"},
	{"Blue", "#2563eb"},
	{"Cyan", "#0891b2"},
	{"Teal", "#0d9488"},
	{"Green", "#16a34a"},
}

func pluginIconChoiceFor(key string) *ui.SVG {
	for _, c := range pluginIconChoices {
		if c.Key == key {
			return c.Icon
		}
	}
	return icCustomCmd
}

func pluginIconLabel(key string) string {
	for _, c := range pluginIconChoices {
		if c.Key == key {
			return c.Label
		}
	}
	return "Command"
}

// pluginTint returns the chosen plugin color, falling back to the theme accent.
func pluginTint(color string) s.Color {
	if c, ok := parseHexColor(strings.TrimSpace(color)); ok {
		return c
	}
	return s.Palette.Accent
}

// migrateCustomCommands turns custom commands saved by older versions into
// JavaScript plugins, so existing user commands survive the switch to the
// plugin system.
func (a *App) migrateCustomCommands() {
	if len(a.cfg.CustomCommands) == 0 {
		return
	}
	changed := false
	for _, c := range a.cfg.CustomCommands {
		name := strings.TrimSpace(c.Name)
		cmd := strings.TrimSpace(c.Command)
		if name == "" || cmd == "" {
			changed = true
			continue
		}
		exists := false
		for _, p := range a.plugins {
			if strings.EqualFold(p.Name, name) {
				exists = true
				break
			}
		}
		if !exists {
			saved, err := plugins.Save(a.configDir, "", plugins.Plugin{
				Name: name, Script: plugins.CommandTemplateScript(cmd), Shortcut: strings.TrimSpace(c.Shortcut),
				Icon: "command", Color: "#7c3aed",
				Description: "Migrated from Custom Commands",
			})
			if err == nil {
				a.plugins = append(a.plugins, saved)
			}
		}
		changed = true
	}
	if changed {
		a.cfg.CustomCommands = []CustomCommand{}
		_ = saveSettings(a.configDir, a.cfg)
		a.pluginList.Set(slices.Clone(a.plugins))
	}
}

// reloadPlugins rereads the plugins directory and refreshes ribbon buttons,
// command palette entries and shortcuts.
func (a *App) reloadPlugins() {
	list, err := plugins.LoadAll(a.configDir)
	if err != nil {
		a.reportError("Plugins", err)
		return
	}
	a.plugins = list
	if a.pluginList != nil {
		a.pluginList.Set(slices.Clone(list))
	}
	a.applyAllOptions()
	a.notifyBindingChange()
}

// runPlugin executes p against the active document on a background goroutine
// (synchronously in headless tests) and applies the result on the UI thread.
func (a *App) runPlugin(p plugins.Plugin) {
	d := a.active.Peek()
	ctx := plugins.Context{SelectionStart: -1, SelectionEnd: -1, RunCommand: a.runPluginCommand, HTTPGet: a.runPluginHTTP}
	var version uint64
	if d != nil {
		version = d.Buf.Version()
		ctx.Text = d.Buf.String()
		ctx.Cursor = d.St.Cursor()
		sel := d.St.Selection()
		if sel.Anchor != sel.Head {
			lo, hi := sel.Anchor, sel.Head
			if lo > hi {
				lo, hi = hi, lo
			}
			lo = max(0, min(lo, len(ctx.Text)))
			hi = max(lo, min(hi, len(ctx.Text)))
			ctx.SelectionStart, ctx.SelectionEnd = lo, hi
		}
		pos := d.St.CursorPos()
		ctx.Line, ctx.Column = pos.Line+1, pos.Col+1
		ctx.FilePath = d.Path
		ctx.FileName = d.displayName()
		if d.Path != "" {
			ctx.Dir = filepath.Dir(d.Path)
		}
		ctx.Language = languageName(d.Buf.Language())
		ctx.Encoding = d.Encoding
	}
	if ctx.Dir == "" {
		ctx.Dir = a.effectiveRootDir()
	}
	a.runAsync(func() {
		res, err := plugins.Execute(p, ctx)
		a.uiDo(func() { a.finishPluginRun(d, version, ctx, p, res, err) })
	})
}

func (a *App) finishPluginRun(d *Document, version uint64, ctx plugins.Context, p plugins.Plugin, res plugins.Result, err error) {
	if err != nil {
		a.reportError("Plugin "+p.Name, err)
		return
	}
	if len(res.Alerts) > 0 {
		a.toast(res.Alerts[len(res.Alerts)-1])
	} else if res.Success {
		a.toast("Ran plugin " + p.Name)
	} else {
		a.toast("Plugin " + p.Name + " returned false")
	}
	if !res.Success || d == nil || a.docIndex(d) < 0 {
		return
	}
	changed := res.Text != ctx.Text
	if changed {
		if d.Buf.Version() != version {
			a.toast("Document changed while the plugin was running; plugin output discarded")
			return
		}
		if d.ReadOnly || d.St.ReadOnly {
			a.reportError("Plugin "+p.Name, fmt.Errorf("%s is read-only; plugin changes were not applied", d.displayName()))
			return
		}
		a.applyPluginText(d, res, p.Name)
		return
	}
	// No text change: a plugin may still select a range.
	if res.HasSelection && res.SelectionStart >= 0 && res.SelectionEnd >= res.SelectionStart &&
		res.SelectionEnd <= d.Buf.Len() && d.Buf.Version() == version {
		d.St.SetSelections(editor.Selection{Anchor: res.SelectionStart, Head: res.SelectionEnd})
	}
}

// applyPluginText replaces the changed range of d with the plugin's text as
// one undoable edit named after the plugin, keeping the selection or mapping
// existing carets through the edit.
func (a *App) applyPluginText(d *Document, res plugins.Result, pluginName string) {
	old := d.Buf.String()
	newText := res.Text
	start, oldEnd, newEnd := editBounds(old, newText)
	insert := newText[start:newEnd]
	if start == oldEnd && insert == "" {
		return
	}
	sels := d.St.Selections()
	d.Buf.Transact(func() {
		d.Buf.NameStep("Plugin: " + pluginName)
		d.Buf.Edit(editor.Edit{Start: start, End: oldEnd, Text: insert})
	})
	if res.HasSelection && res.SelectionStart >= 0 && res.SelectionEnd >= res.SelectionStart && res.SelectionEnd <= len(newText) {
		d.St.SetSelections(editor.Selection{Anchor: res.SelectionStart, Head: res.SelectionEnd})
		return
	}
	delta := len(insert) - (oldEnd - start)
	mapOff := func(off int) int {
		switch {
		case off <= start:
			return off
		case off >= oldEnd:
			return off + delta
		default:
			return start + min(off-start, len(insert))
		}
	}
	if len(sels) > 0 {
		mapped := make([]editor.Selection, 0, len(sels))
		for _, s := range sels {
			mapped = append(mapped, editor.Selection{Anchor: mapOff(s.Anchor), Head: mapOff(s.Head)})
		}
		d.St.SetSelections(mapped...)
	}
}

// editBounds returns the smallest byte range [start, oldEnd) of old that must
// be replaced by newText[start:newEnd] to produce newText. Both ends stay on
// UTF-8 rune boundaries.
func editBounds(old, newText string) (start, oldEnd, newEnd int) {
	prefix := 0
	for prefix < len(old) && prefix < len(newText) && old[prefix] == newText[prefix] {
		prefix++
	}
	for prefix > 0 && prefix < len(old) && prefix < len(newText) && !utf8.RuneStart(old[prefix]) {
		prefix--
	}
	maxSuffix := min(len(old)-prefix, len(newText)-prefix)
	suffix := 0
	for suffix < maxSuffix && old[len(old)-1-suffix] == newText[len(newText)-1-suffix] {
		suffix++
	}
	for suffix > 0 {
		oi, ni := len(old)-suffix, len(newText)-suffix
		if utf8.RuneStart(old[oi]) && utf8.RuneStart(newText[ni]) {
			break
		}
		suffix--
	}
	return prefix, len(old) - suffix, len(newText) - suffix
}

// openPluginManager opens the plugin manager with empty fields.
func (a *App) openPluginManager() {
	a.pluginEditID = ""
	a.pluginName.Set("")
	a.pluginDescription.Set("")
	a.pluginIcon.Set("command")
	a.pluginColor.Set("")
	a.pluginShortcut.Set(ui.KeyShortcut{})
	a.pluginScript.Set("")
	a.pluginMsg.Set("")
	a.refreshPluginList()
	a.pluginOpen.Set(true)
}

// refreshPluginList updates the signal the plugin manager lists.
func (a *App) refreshPluginList() {
	a.pluginList.Set(slices.Clone(a.plugins))
}

// editPlugin loads p into the plugin manager fields.
func (a *App) editPlugin(p plugins.Plugin) {
	a.pluginEditID = p.ID
	a.pluginName.Set(p.Name)
	a.pluginDescription.Set(p.Description)
	a.pluginIcon.Set(p.Icon)
	a.pluginColor.Set(p.Color)
	a.pluginShortcut.Set(parseBinding(p.Shortcut))
	a.pluginScript.Set(p.Script)
	a.pluginMsg.Set("Editing " + p.Name)
}

// fieldsToPlugin builds a Plugin from the plugin manager fields.
func (a *App) fieldsToPlugin() plugins.Plugin {
	k := a.pluginShortcut.Peek()
	accel := ""
	if !k.IsZero() {
		accel = k.Accelerator()
	}
	return plugins.Plugin{
		Name:        strings.TrimSpace(a.pluginName.Peek()),
		Description: strings.TrimSpace(a.pluginDescription.Peek()),
		Icon:        strings.TrimSpace(a.pluginIcon.Peek()),
		Color:       strings.TrimSpace(a.pluginColor.Peek()),
		Shortcut:    accel,
		Script:      a.pluginScript.Peek(),
	}
}

// savePlugin validates the plugin manager fields, writes the plugin to
// <config>/plugins and refreshes the ribbon, palette and shortcuts.
func (a *App) savePlugin() bool {
	p := a.fieldsToPlugin()
	if p.Name == "" {
		a.pluginMsg.Set("Enter a plugin name")
		return false
	}
	if strings.TrimSpace(p.Script) == "" {
		a.pluginMsg.Set("Enter a plugin script")
		return false
	}
	if !plugins.ValidateColor(p.Color) {
		a.pluginMsg.Set("Color must be a hex value like #2563eb, or empty")
		return false
	}
	for _, other := range a.plugins {
		if other.ID != a.pluginEditID && strings.EqualFold(other.Name, p.Name) {
			a.pluginMsg.Set("A plugin named " + other.Name + " already exists")
			return false
		}
	}
	ownerID := ""
	if a.pluginEditID != "" {
		ownerID = "plugin:" + a.pluginEditID
	}
	k := a.pluginShortcut.Peek()
	if !k.IsZero() {
		if err := a.validateShortcut(k, ownerID); err != nil {
			a.pluginMsg.Set(err.Error())
			return false
		}
	}
	// Check the choice against the catalog; an unknown (hand-edited) value
	// falls back to the default icon.
	saved, err := plugins.Save(a.configDir, a.pluginEditID, p)
	if err != nil {
		a.pluginMsg.Set(err.Error())
		return false
	}
	updated := a.pluginEditID != ""
	a.pluginEditID = saved.ID
	a.plugins, err = plugins.LoadAll(a.configDir)
	if err != nil {
		a.reportError("Plugins", err)
		return false
	}
	a.refreshPluginList()
	a.applyAllOptions()
	a.notifyBindingChange()
	if updated {
		a.pluginMsg.Set("Updated plugin " + saved.Name)
	} else {
		a.pluginMsg.Set("Added plugin " + saved.Name)
	}
	return true
}

// deletePlugin removes the plugin loaded in the manager.
func (a *App) deletePlugin() bool {
	p, ok := a.pluginByID(a.pluginEditID)
	if !ok {
		a.pluginMsg.Set("Choose a saved plugin first")
		return false
	}
	if err := plugins.Delete(a.configDir, p.ID); err != nil {
		a.pluginMsg.Set(err.Error())
		return false
	}
	a.plugins, _ = plugins.LoadAll(a.configDir)
	a.refreshPluginList()
	a.pluginEditID = ""
	a.pluginName.Set("")
	a.pluginDescription.Set("")
	a.pluginIcon.Set("command")
	a.pluginColor.Set("")
	a.pluginShortcut.Set(ui.KeyShortcut{})
	a.pluginScript.Set("")
	a.pluginMsg.Set("Deleted plugin " + p.Name)
	a.applyAllOptions()
	a.notifyBindingChange()
	return true
}

// pluginByID finds a configured plugin by folder id.
func (a *App) pluginByID(id string) (plugins.Plugin, bool) {
	for _, p := range a.plugins {
		if p.ID == id {
			return p, true
		}
	}
	return plugins.Plugin{}, false
}

// openPluginsFolder reveals the plugins directory in the system file manager.
func (a *App) openPluginsFolder() {
	dir := plugins.Dir(a.configDir)
	if a.revealPath != nil {
		if err := a.revealPath(dir); err != nil {
			a.reportError("Open plugins folder", err)
		}
	}
}
