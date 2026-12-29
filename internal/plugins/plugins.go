// Package plugins implements MyGoPad's plugin system: JavaScript (ES5)
// plugins run by the pure-Go Otto engine (github.com/robertkrimen/otto).
// Legacy command templates are loaded as JavaScript plugins too.
//
// A plugin lives in its own folder under <config>/plugins/<id>/:
//
//	plugin.json  metadata (name, description, icon, color, shortcut, command)
//	plugin.js    the script implementing Execute()
//
// It mirrors BowPad's plugin layout (one folder per plugin, a script with
// callbacks and a host object) while using a small pure-Go JavaScript engine
// instead of Microsoft JScript.
package plugins

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/robertkrimen/otto"
)

// Plugin is one configured plugin. ID is the folder name on disk. Plugins are
// always JavaScript scripts; legacy command-only folders are converted to a
// script by CommandTemplateScript when loaded.
type Plugin struct {
	ID          string `json:"-"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Script      string `json:"-"`
	Icon        string `json:"icon,omitempty"`
	SVG         string `json:"svg,omitempty"` // custom SVG icon markup when Icon == "custom"
	Color       string `json:"color,omitempty"`
	Shortcut    string `json:"shortcut,omitempty"`
}

// CommandTemplateScript wraps a legacy command line (with {file}, {dir},
// {name}, {line} and {sel} placeholders) into a JavaScript plugin script that
// runs it through MyGoPad.runCommand.
func CommandTemplateScript(tpl string) string {
	quoted, _ := json.Marshal(tpl)
	return `function Version() { return 100; }

function Execute() {
    var cmd = ` + string(quoted) + `;
    var sel = MyGoPad.hasSelection() ? MyGoPad.getSelectedText() : "";
    cmd = cmd.replace(/\{file\}/g, function () { return MyGoPad.getFilePath(); })
             .replace(/\{dir\}/g, function () { return MyGoPad.getDir(); })
             .replace(/\{name\}/g, function () { return MyGoPad.getFileName(); })
             .replace(/\{line\}/g, function () { return String(MyGoPad.getLine()); })
             .replace(/\{sel\}/g, function () { return sel; });
    var res = MyGoPad.runCommand(cmd);
    if (res.code !== 0) {
        MyGoPad.alert((res.stderr || "").trim() || ("command failed with exit code " + res.code));
        return false;
    }
    return true;
}
`
}

// datePluginScript prints the date in the unified YYYY-MM-DD HH:MM:SS format
// on every platform: PowerShell's InvariantCulture on Windows and LC_ALL=C
// date on Unix. This avoids localized weekday names such as "周一" and
// encoding issues in command output.
const datePluginScript = `function Version() { return 100; }

function Execute() {
    var cmd = MyGoPad.getOS() === "windows"
        ? "powershell -NoProfile -Command [DateTime]::Now.ToString('yyyy-MM-dd HH:mm:ss',[Globalization.CultureInfo]::InvariantCulture)"
        : "LC_ALL=C date '+%Y-%m-%d %H:%M:%S'";
    var res = MyGoPad.runCommand(cmd);
    if (res.code !== 0) {
        var msg = (res.stderr || "").trim();
        MyGoPad.alert(msg || "date failed with exit code " + res.code);
        return false;
    }
    var out = (res.stdout || "").trim();
    if (!out) {
        MyGoPad.alert("date printed nothing");
        return false;
    }
    MyGoPad.insertText(out + "\n");
    return true;
}
`

// Dir returns the plugins directory for a config directory.
func Dir(configDir string) string {
	return filepath.Join(configDir, "plugins")
}

// DefaultPlugins returns the examples seeded on first launch (and added to
// older installations once): a JSON formatter (content/selection transform in
// JavaScript), Date (command execution via MyGoPad.runCommand, inserting the
// command output into the editor) and Public IP (HTTP access via
// MyGoPad.httpGet, inserting the result into the editor).
func DefaultPlugins() []Plugin {
	return []Plugin{
		{
			Name:        "Format JSON",
			Description: "Pretty-print the selected JSON or the whole document with a 2-space indent, validating it first and reporting a clear error when the input is not valid JSON.",
			Icon:        "code",
			Color:       "#eab308",
			Script: `function Version() { return 100; }

function Execute() {
    var text = MyGoPad.getText();
    if (!text || !text.trim()) {
        MyGoPad.alert("Nothing to format");
        return false;
    }
    try {
        var value = JSON.parse(text);
        var out = JSON.stringify(value, null, 2);
        if (/[\r\n]$/.test(text)) {
            out += "\n";
        }
        MyGoPad.setText(out);
        return true;
    } catch (e) {
        MyGoPad.alert("Invalid JSON: " + e.message);
        return false;
    }
}
`,
		},
		{
			Name:        "Date",
			Description: "Run the system date command in the unified YYYY-MM-DD HH:MM:SS format using invariant English numerals and insert the result at the caret.",
			Icon:        "clock",
			Color:       "#0d9488",
			Script:      datePluginScript,
		},
		{
			Name:        "Public IP",
			Description: "Fetch the current public IP address from ifconfig.me over HTTP(S) and insert it into the document as a line beginning with Public IP:.",
			Icon:        "globe",
			Color:       "#0891b2",
			Script: `function Version() { return 100; }

function Execute() {
    var res;
    try {
        res = MyGoPad.httpGet("https://ifconfig.me/ip");
    } catch (e) {
        MyGoPad.alert("Could not reach ifconfig.me: " + e.message);
        return false;
    }
    if (res.status !== 200) {
        MyGoPad.alert("ifconfig.me returned HTTP " + res.status);
        return false;
    }
    var ip = (res.body || "").trim();
    if (!ip) {
        MyGoPad.alert("ifconfig.me returned an empty response");
        return false;
    }
    MyGoPad.insertText("Public IP: " + ip + "\n");
    return true;
}
`,
		},
	}
}

// defaultsMarker records which built-in default plugins were already offered,
// so a new default added in a later version is seeded once on upgrade while
// defaults the user deleted stay deleted.
const defaultsMarker = ".defaults.json"

// Ensure loads all plugins, seeding the built-in defaults that were never
// offered before: on first launch all of them are created; on later launches
// only newly added defaults are created.
func Ensure(configDir string) ([]Plugin, error) {
	dir := Dir(configDir)
	markerPath := filepath.Join(dir, defaultsMarker)
	_, statErr := os.Stat(dir)
	fresh := errors.Is(statErr, os.ErrNotExist)
	if fresh {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	} else if statErr != nil {
		return nil, statErr
	}
	seeded := map[string]bool{}
	changed := false
	if data, err := os.ReadFile(markerPath); err == nil {
		if json.Unmarshal(data, &seeded) != nil {
			seeded = map[string]bool{}
			changed = true
		}
	} else {
		// Fresh directory or an older installation from before the marker:
		// offer all current defaults once (skipping ones already present).
		seeded = map[string]bool{}
		changed = true
	}
	existing, err := LoadAll(configDir)
	if err != nil {
		return nil, err
	}
	// Upgrade the bundled Date example from its earlier localized "date /t"
	// or "yyyy-MM-dd ddd HH:mm:ss" versions to the unified numeric format.
	for _, e := range existing {
		if e.ID == "date" && strings.EqualFold(e.Name, "Date") &&
			(strings.Contains(e.Script, "date /t") || strings.Contains(e.Script, "yyyy-MM-dd ddd HH:mm:ss")) {
			e.Script = datePluginScript
			e.Description = "Run the system date command in the unified YYYY-MM-DD HH:MM:SS format using invariant English numerals and insert the result at the caret."
			if _, err := Save(configDir, e.ID, e); err != nil {
				return nil, err
			}
			changed = true
		}
	}
	if changed {
		if existing, err = LoadAll(configDir); err != nil {
			return nil, err
		}
	}
	// The bundled "Go fmt" example was replaced by "Date" in a later version.
	// Remove the untouched default folder once so existing installations get
	// the new default instead of keeping both.
	if !seeded["Date"] {
		replaced := false
		for _, e := range existing {
			if e.ID == "go-fmt" && strings.EqualFold(e.Name, "Go fmt") {
				_ = Delete(configDir, e.ID)
				replaced = true
			}
		}
		if replaced {
			delete(seeded, "Go fmt")
			changed = true
			if existing, err = LoadAll(configDir); err != nil {
				return nil, err
			}
		}
	}
	for _, p := range DefaultPlugins() {
		if seeded[p.Name] {
			continue
		}
		exists := false
		for _, e := range existing {
			if strings.EqualFold(e.Name, p.Name) {
				exists = true
				break
			}
		}
		if !exists {
			saved, err := Save(configDir, "", p)
			if err != nil {
				return nil, err
			}
			existing = append(existing, saved)
		}
		seeded[p.Name] = true
		changed = true
	}
	if changed {
		data, err := json.MarshalIndent(seeded, "", "  ")
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(markerPath, data, 0o644); err != nil {
			return nil, err
		}
	}
	return LoadAll(configDir)
}

// LoadAll reads every plugin folder under Dir(configDir), sorted by name.
// Folder names become IDs.
func LoadAll(configDir string) ([]Plugin, error) {
	dir := Dir(configDir)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []Plugin{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]Plugin, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		p, err := Load(configDir, e.Name())
		if err != nil {
			continue // a malformed plugin folder is ignored rather than breaking startup
		}
		out = append(out, p)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Name), strings.ToLower(out[j].Name)
		if a != b {
			return a < b
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// Load reads one plugin folder.
func Load(configDir, id string) (Plugin, error) {
	if id == "" || filepath.Base(id) != id || id == "." || id == ".." {
		return Plugin{}, fmt.Errorf("invalid plugin id %q", id)
	}
	folder := filepath.Join(Dir(configDir), id)
	data, err := os.ReadFile(filepath.Join(folder, "plugin.json"))
	if err != nil {
		return Plugin{}, err
	}
	var raw struct {
		Name        string `json:"name"`
		Description string `json:"description,omitempty"`
		Icon        string `json:"icon,omitempty"`
		SVG         string `json:"svg,omitempty"`
		Color       string `json:"color,omitempty"`
		Shortcut    string `json:"shortcut,omitempty"`
		Command     string `json:"command,omitempty"` // legacy command-line plugins
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return Plugin{}, fmt.Errorf("plugin %s: %w", id, err)
	}
	p := Plugin{
		ID: id, Name: raw.Name, Description: raw.Description,
		Icon: raw.Icon, SVG: raw.SVG, Color: raw.Color, Shortcut: raw.Shortcut,
	}
	if strings.TrimSpace(p.Name) == "" {
		p.Name = id
	}
	if script, err := os.ReadFile(filepath.Join(folder, "plugin.js")); err == nil {
		p.Script = string(script)
	}
	if strings.TrimSpace(p.Script) == "" && strings.TrimSpace(raw.Command) != "" {
		p.Script = CommandTemplateScript(raw.Command)
	}
	return p, nil
}

// Save validates and writes p. oldID is the folder being edited ("" for a new
// plugin); when the name changes the folder is renamed. It returns the saved
// plugin with its ID set.
func Save(configDir, oldID string, p Plugin) (Plugin, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	p.Icon = strings.TrimSpace(p.Icon)
	p.SVG = strings.TrimSpace(p.SVG)
	p.Color = strings.TrimSpace(p.Color)
	p.Shortcut = strings.TrimSpace(p.Shortcut)
	if p.Name == "" {
		return Plugin{}, fmt.Errorf("enter a plugin name")
	}
	if strings.TrimSpace(p.Script) == "" {
		return Plugin{}, fmt.Errorf("enter a plugin script")
	}
	vm := otto.New()
	if _, err := vm.Compile(p.Name+".js", p.Script); err != nil {
		return Plugin{}, fmt.Errorf("script error: %w", err)
	}
	// Keep an existing folder when editing unless the new name collides with
	// another plugin; otherwise derive a stable folder from the name.
	id := slugify(p.Name)
	if oldID != "" && (id == oldID || !pluginExists(configDir, id)) {
		id = oldID
	}
	id = uniqueID(configDir, id, oldID)
	p.ID = id
	folder := filepath.Join(Dir(configDir), id)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return Plugin{}, err
	}
	meta, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return Plugin{}, err
	}
	if err := os.WriteFile(filepath.Join(folder, "plugin.json"), meta, 0o644); err != nil {
		return Plugin{}, err
	}
	scriptPath := filepath.Join(folder, "plugin.js")
	if err := os.WriteFile(scriptPath, []byte(p.Script), 0o644); err != nil {
		return Plugin{}, err
	}
	if oldID != "" && oldID != id {
		_ = os.RemoveAll(filepath.Join(Dir(configDir), oldID))
	}
	return p, nil
}

// Delete removes the plugin folder with the given id.
func Delete(configDir, id string) error {
	if id == "" || filepath.Base(id) != id || id == "." || id == ".." {
		return fmt.Errorf("invalid plugin id %q", id)
	}
	return os.RemoveAll(filepath.Join(Dir(configDir), id))
}

func pluginExists(configDir, id string) bool {
	_, err := os.Stat(filepath.Join(Dir(configDir), id))
	return err == nil
}

// uniqueID returns base, or base-2, base-3… when another plugin already uses
// that folder (except the folder being edited).
func uniqueID(configDir, base, keep string) string {
	if base == keep || !pluginExists(configDir, base) {
		return base
	}
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s-%d", base, i)
		if !pluginExists(configDir, cand) {
			return cand
		}
	}
}

// slugify turns a plugin name into a safe folder name: lowercase ASCII
// letters and digits joined by hyphens.
func slugify(name string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "plugin"
	}
	return out
}

// ValidateColor reports whether color is empty or a #RGB/#RRGGBB hex color.
func ValidateColor(color string) bool {
	color = strings.TrimSpace(color)
	if color == "" {
		return true
	}
	if color[0] != '#' {
		return false
	}
	hex := color[1:]
	if len(hex) != 3 && len(hex) != 6 {
		return false
	}
	for i := 0; i < len(hex); i++ {
		c := hex[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}
