// Package lucideicons provides the complete Lucide icon set (ISC licensed,
// from the lucide-static package) used by the plugin preset icon picker.
package lucideicons

import (
	"embed"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/jiangklijna/MyGoPad/internal/iconpack"
)

//go:embed assets/icons.bin.gz
var assets embed.FS

// Icon is one selectable Lucide preset icon.
type Icon struct {
	ID    string
	Label string
}

// labelOverrides gives familiar display names to common acronyms and icons.
var labelOverrides = map[string]string{
	"api":      "API",
	"cpu":      "CPU",
	"css":      "CSS",
	"git":      "Git",
	"github":   "GitHub",
	"gitlab":   "GitLab",
	"html":     "HTML",
	"id":       "ID",
	"json":     "JSON",
	"npm":      "npm",
	"php":      "PHP",
	"qr-code":  "QR Code",
	"sql":      "SQL",
	"ui":       "UI",
	"ux":       "UX",
	"wifi":     "WiFi",
	"xml":      "XML",
	"zap":      "Lightning",
	"command":  "Command",
	"terminal": "Terminal",
}

var (
	loadOnce sync.Once
	bodies   map[string][]byte
	catalog  []Icon
	labels   map[string]string

	cacheMu sync.RWMutex
	cache   = map[string]*ui.SVG{}
)

// svgOpen is the shared root of every Lucide icon. The bundled bodies only
// contain the inner shapes; wrapping them at parse time keeps the bundle small.
const svgOpen = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">`
const svgClose = `</svg>`

func loadIcons() {
	loadOnce.Do(func() {
		compressed, err := assets.ReadFile("assets/icons.bin.gz")
		if err != nil {
			return
		}
		data, err := iconpack.Decode(compressed)
		if err != nil {
			return
		}
		bodies = data
		ids := make([]string, 0, len(bodies))
		for id := range bodies {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		catalog = make([]Icon, 0, len(ids))
		labels = make(map[string]string, len(ids))
		used := make(map[string]bool, len(ids))
		for _, id := range ids {
			label := labelOverrides[id]
			if label == "" {
				label = HumanizeID(id)
			}
			if used[label] {
				label = label + " (" + id + ")"
			}
			used[label] = true
			labels[id] = label
			catalog = append(catalog, Icon{ID: id, Label: label})
		}
	})
}

// HumanizeID turns a Lucide id such as "arrow-up-0-1" into "Arrow Up 0 1".
func HumanizeID(id string) string {
	parts := strings.FieldsFunc(strings.TrimSpace(id), func(r rune) bool { return r == '-' || r == '_' || r == ' ' })
	for i, p := range parts {
		r, n := utf8.DecodeRuneInString(p)
		if n > 0 {
			parts[i] = string(unicode.ToUpper(r)) + p[n:]
		}
	}
	return strings.Join(parts, " ")
}

// Catalog returns every Lucide preset icon in id order.
func Catalog() []Icon {
	loadIcons()
	return append([]Icon(nil), catalog...)
}

// Count returns the number of bundled Lucide icons.
func Count() int {
	loadIcons()
	return len(catalog)
}

// Lookup returns the parsed Lucide icon for id, or nil when unknown.
func Lookup(id string) *ui.SVG {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	cacheMu.RLock()
	if s, ok := cache[id]; ok {
		cacheMu.RUnlock()
		return s
	}
	cacheMu.RUnlock()
	loadIcons()
	body, ok := bodies[id]
	if !ok {
		return nil
	}
	src := svgOpen + string(body) + svgClose
	s, err := ui.ParseSVG([]byte(src))
	if err != nil {
		return nil
	}
	cacheMu.Lock()
	cache[id] = s
	cacheMu.Unlock()
	return s
}

// LabelForID returns the picker label for id, humanizing unknown ids.
func LabelForID(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	loadIcons()
	if label, ok := labels[id]; ok {
		return label
	}
	return HumanizeID(id)
}
