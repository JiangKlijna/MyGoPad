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
	"github.com/jiangklijna/MyGoPad/internal/fileicons"
	"github.com/jiangklijna/MyGoPad/internal/lucideicons"
	"github.com/jiangklijna/MyGoPad/internal/plugins"
)

// legacyPresetAliases maps preset keys saved by older MyGoPad versions to
// their ids in the complete Lucide set.
var legacyPresetAliases = map[string]string{
	"code": "code", "terminal": "terminal", "lightning": "zap", "globe": "globe",
	"braces": "braces", "command": "command", "palette": "palette", "spell": "spell-check",
	"snippet": "braces", "regex": "regex", "sort": "arrow-down-a-z", "case": "case-sensitive",
	"trim": "scissors", "wrap": "wrap-text", "selection": "square-dashed", "file": "file",
	"folder": "folder-open", "save": "save", "copy": "copy", "cut": "scissors",
	"search": "search", "hash": "hash", "link": "link", "lock": "lock",
	"bookmark": "bookmark", "tag": "tag", "flag": "flag", "star": "star",
	"heart": "heart", "book": "book-open", "rocket": "rocket", "shield": "shield",
	"bug": "bug", "play": "play", "check": "check", "wrench": "wrench",
	"settings": "settings", "calendar": "calendar", "clock": "clock", "compass": "compass",
	"location": "map-pin", "home": "house", "key": "key", "eye": "eye",
	"bell": "bell", "mail": "mail", "cloud": "cloud", "download": "download",
	"upload": "upload", "database": "database", "server": "server", "wifi": "wifi",
	"cpu": "cpu", "layers": "layers", "grid": "layout-grid", "chart": "chart-column",
	"activity": "activity", "filter": "filter", "package": "package", "gift": "gift",
	"coffee": "coffee", "monitor": "monitor", "printer": "printer", "keyboard": "keyboard",
	"trash": "trash-2", "info": "info",
}

// presetIconID resolves a preset icon key to its Lucide id. New plugins store
// "lucide:<id>"; older plugin.json files use one of legacyPresetAliases.
func presetIconID(key string) string {
	key = strings.TrimSpace(key)
	if id, ok := strings.CutPrefix(key, "lucide:"); ok {
		return id
	}
	if id, ok := legacyPresetAliases[key]; ok {
		return id
	}
	return key
}

func presetIconSVG(key string) *ui.SVG {
	id := presetIconID(key)
	if id == "" {
		return nil
	}
	if ic := lucideicons.Lookup(id); ic != nil {
		return ic
	}
	return lucideicons.Lookup("command")
}

// pluginIconMode reports which icon picker tab a plugin icon belongs to:
// "preset" (Lucide, optionally "lucide:<id>"), "vscode" (vscode:<id>) or
// "custom" (inline SVG markup).
func pluginIconMode(key string) string {
	switch {
	case strings.TrimSpace(key) == "custom":
		return "custom"
	case strings.HasPrefix(strings.TrimSpace(key), "vscode:"):
		return "vscode"
	default:
		return "preset"
	}
}

// pluginIconElement renders a plugin's icon: a tinted preset Lucide icon, a
// full-color VS Code-style file icon, or the plugin's own SVG markup.
func pluginIconElement(iconKey, customSVG string, size float32, tint s.Color) ui.Element {
	key := strings.TrimSpace(iconKey)
	if id, ok := strings.CutPrefix(key, "vscode:"); ok {
		if s := fileicons.Lookup(id); s != nil {
			return coloredIconEl(s, size)
		}
	} else if key == "custom" {
		if s, err := ui.ParseSVG([]byte(strings.TrimSpace(customSVG))); err == nil && s != nil {
			return coloredIconEl(s, size)
		}
	} else if ic := presetIconSVG(key); ic != nil {
		return ui.Icon(ic).Style(s.Width(size), s.Height(size), s.TextColor(tint))
	}
	return ui.Icon(icCustomCmd).Style(s.Width(size), s.Height(size), s.TextColor(tint))
}

// pluginIconLabelFor returns the picker label of a plugin icon key.
func pluginIconLabelFor(iconKey string) string {
	key := strings.TrimSpace(iconKey)
	if id, ok := strings.CutPrefix(key, "vscode:"); ok {
		return "VS Code: " + fileicons.LabelForID(id)
	}
	if key == "custom" {
		return "Custom SVG"
	}
	id := presetIconID(key)
	if id == "" {
		return "Command"
	}
	return lucideicons.LabelForID(id)
}

// filterLucideIcons returns the Lucide preset icons matching query by label
// or id (case-insensitive); an empty query returns all of them.
func filterLucideIcons(query string) []lucideicons.Icon {
	all := lucideicons.Catalog()
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return all
	}
	out := make([]lucideicons.Icon, 0, 64)
	for _, ic := range all {
		if strings.Contains(strings.ToLower(ic.Label), q) || strings.Contains(strings.ToLower(ic.ID), q) {
			out = append(out, ic)
		}
	}
	return out
}

// filterVSCodeIcons returns the VS Code-style icons matching query by label
// or id (case-insensitive); an empty query returns all of them.
func filterVSCodeIcons(query string) []fileicons.Icon {
	all := fileicons.Catalog()
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return all
	}
	out := make([]fileicons.Icon, 0, 64)
	for _, ic := range all {
		if strings.Contains(strings.ToLower(ic.Label), q) || strings.Contains(strings.ToLower(ic.ID), q) {
			out = append(out, ic)
		}
	}
	return out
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
	a.pluginSvg.Set("")
	a.pluginPresetQuery.Set("")
	a.pluginVSCodeQuery.Set("")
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
	a.pluginSvg.Set(p.SVG)
	a.pluginPresetQuery.Set("")
	a.pluginVSCodeQuery.Set("")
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
	icon := strings.TrimSpace(a.pluginIcon.Peek())
	svg := ""
	if pluginIconMode(icon) == "custom" {
		svg = strings.TrimSpace(a.pluginSvg.Peek())
	}
	return plugins.Plugin{
		Name:        strings.TrimSpace(a.pluginName.Peek()),
		Description: strings.TrimSpace(a.pluginDescription.Peek()),
		Icon:        icon,
		SVG:         svg,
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
	if id, ok := strings.CutPrefix(p.Icon, "vscode:"); ok {
		if fileicons.Lookup(id) == nil {
			a.pluginMsg.Set("Choose a VS Code icon")
			return false
		}
	}
	if pluginIconMode(p.Icon) == "custom" {
		if p.SVG == "" {
			a.pluginMsg.Set("Enter SVG markup for the custom icon")
			return false
		}
		if len(p.SVG) > 64*1024 {
			a.pluginMsg.Set("SVG icon is too large (maximum 64 KB)")
			return false
		}
		if _, err := ui.ParseSVG([]byte(p.SVG)); err != nil {
			a.pluginMsg.Set("Invalid SVG: " + err.Error())
			return false
		}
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
	a.pluginSvg.Set("")
	a.pluginPresetQuery.Set("")
	a.pluginVSCodeQuery.Set("")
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
