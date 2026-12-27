package theme

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Theme appearance variants. A theme family (BowPad, VS Code, Eclipse,
// IntelliJ IDEA, Solarized) is chosen independently from its appearance:
// Light or Dark select that family's light/dark palette, while Follow System
// makes the family follow the desktop's light/dark setting.
const (
	VariantLight  = "light"
	VariantDark   = "dark"
	VariantSystem = "system"
)

const DefaultFamilyID = "bowpad"

// Spec is one concrete palette variant of a theme family. Built-in
// BowPad variants leave Editor nil and keep BowPad's adaptive syntax palette;
// the named families have a 25-token editor palette per variant.
type Spec struct {
	ID          string
	Label       string
	FamilyLabel string
	Variant     string // "light" or "dark"
	Description string
	Dark        bool
	UI          *ui.Theme
	Editor      map[editor.TokenKind]s.Color
}

// Family is a selectable theme (for example VS Code or IntelliJ IDEA)
// with its Light and Dark variants.
type Family struct {
	ID          string
	Label       string
	Description string
	Light       *Spec
	Dark        *Spec
}

// Selection is the user's choice: a theme family plus an appearance
// variant (light, dark or system).
type Selection struct {
	Family  string
	Variant string
}

// Colors are the raw palette values of a named theme variant. Empty
// fields keep the base light/dark value; accent shades (hover, pressed) are
// derived from accent.
type Colors struct {
	bg, surface, surfaceHover, surfacePressed, border string
	text, muted                                       string
	accent, accentText                                string
	selection, focus, scrollbar                       string
	radius                                            float32
}

// BuildUITheme creates the MyGo window theme for one concrete variant.
func BuildUITheme(dark bool, c Colors) *ui.Theme {
	th := ui.LightTheme()
	if dark {
		th = ui.DarkTheme()
	}
	set := func(dst *s.Color, hex string) {
		if hex != "" {
			*dst = s.Hex(hex)
		}
	}
	set(&th.Background, c.bg)
	set(&th.Surface, c.surface)
	set(&th.SurfaceHover, c.surfaceHover)
	set(&th.SurfacePressed, c.surfacePressed)
	set(&th.Border, c.border)
	set(&th.Text, c.text)
	set(&th.TextMuted, c.muted)
	if c.accent != "" {
		th = th.WithAccent(s.Hex(c.accent))
		th.InactiveAccent = th.TextMuted
	}
	set(&th.AccentText, c.accentText)
	set(&th.Selection, c.selection)
	set(&th.Focus, c.focus)
	set(&th.Scrollbar, c.scrollbar)
	if c.radius > 0 {
		th.Radius = c.radius
	}
	return th
}

// Families is the ordered catalog of selectable themes. Each family has
// a Light and a Dark variant; the gallery, Settings and commands present the
// family first and then its light/dark appearance.
var Families = BuildThemeFamilies()

func BuildThemeFamilies() []*Family {
	bowpadLight := &Spec{
		ID: "bowpad-light", Label: "BowPad Light", FamilyLabel: "BowPad", Variant: VariantLight,
		Description: "BowPad Light: clean white interface with a refined indigo accent and BowPad's adaptive syntax palette",
		UI: BuildUITheme(false, Colors{
			bg: "#ffffff", surface: "#f5f6f8", surfaceHover: "#eceef2", surfacePressed: "#dfe2e8",
			border: "#d9dde5", text: "#1b1f27", muted: "#667085",
			accent: "#3e63dd", accentText: "#ffffff",
			selection: "#3e63dd33", focus: "#3e63dd80", scrollbar: "#0f172a47", radius: 6,
		}),
	}
	bowpadDark := &Spec{
		ID: "bowpad-dark", Label: "BowPad Dark", FamilyLabel: "BowPad", Variant: VariantDark, Dark: true,
		Description: "BowPad Dark: deep slate interface with a soft indigo accent and BowPad's adaptive syntax palette",
		UI: BuildUITheme(true, Colors{
			bg: "#17191f", surface: "#222630", surfaceHover: "#2c313d", surfacePressed: "#363c4a",
			border: "#3a4150", text: "#e8ebf2", muted: "#98a2b3",
			accent: "#5b7cfa", accentText: "#10131a",
			selection: "#5b7cfa4d", focus: "#7c96ffa6", scrollbar: "#cbd5e159", radius: 6,
		}),
	}

	vscodeLight := &Spec{
		ID: "vscode-light", Label: "VS Code Light+", FamilyLabel: "VS Code", Variant: VariantLight,
		Description: "Visual Studio Code Light+ workbench and syntax colors",
		UI: BuildUITheme(false, Colors{
			bg: "#ffffff", surface: "#f3f3f3", surfaceHover: "#e8e8e8", surfacePressed: "#d8d8d8",
			border: "#d4d4d4", text: "#333333", muted: "#6f6f6f",
			accent: "#005fb8", accentText: "#ffffff",
			selection: "#005fb82e", focus: "#005fb885", scrollbar: "#4242424d", radius: 4,
		}),
		Editor: SyntaxVSCodeLight,
	}
	vscodeDark := &Spec{
		ID: "vscode-dark", Label: "VS Code Dark+", FamilyLabel: "VS Code", Variant: VariantDark, Dark: true,
		Description: "Visual Studio Code Dark+ workbench and syntax colors",
		UI: BuildUITheme(true, Colors{
			bg: "#1e1e1e", surface: "#252526", surfaceHover: "#2e2e30", surfacePressed: "#3a3a3c",
			border: "#3c3c3c", text: "#d4d4d4", muted: "#9d9d9d",
			accent: "#3794ff", accentText: "#101820",
			selection: "#264f78a6", focus: "#3794ffa6", scrollbar: "#79797966", radius: 4,
		}),
		Editor: SyntaxVSCodeDark,
	}

	eclipseLight := &Spec{
		ID: "eclipse-light", Label: "Eclipse Light", FamilyLabel: "Eclipse", Variant: VariantLight,
		Description: "Eclipse Light: white editor, steel blue accent, purple keywords and blue strings",
		UI: BuildUITheme(false, Colors{
			bg: "#ffffff", surface: "#f2f3f5", surfaceHover: "#e5e8ec", surfacePressed: "#d5dae1",
			border: "#c9ced6", text: "#1f2328", muted: "#5f6b7a",
			accent: "#2f6db5", accentText: "#ffffff",
			selection: "#2f6db52e", focus: "#2f6db585", scrollbar: "#3341554d", radius: 4,
		}),
		Editor: SyntaxEclipseLight,
	}
	eclipseDark := &Spec{
		ID: "eclipse-dark", Label: "Eclipse Dark", FamilyLabel: "Eclipse", Variant: VariantDark, Dark: true,
		Description: "Eclipse Dark: charcoal slate editor, steel blue accent, amber keywords and blue strings",
		UI: BuildUITheme(true, Colors{
			bg: "#25282c", surface: "#30343a", surfaceHover: "#3a3f46", surfacePressed: "#454b54",
			border: "#474d57", text: "#d8dde3", muted: "#9aa5b1",
			accent: "#6aa9e9", accentText: "#101820",
			selection: "#3b78b84d", focus: "#6aa9e9a6", scrollbar: "#a8b3bf59", radius: 4,
		}),
		Editor: SyntaxEclipseDark,
	}

	ideaLight := &Spec{
		ID: "idea-light", Label: "IntelliJ IDEA Light", FamilyLabel: "IntelliJ IDEA", Variant: VariantLight,
		Description: "IntelliJ IDEA Light: bright blue accent and JetBrains syntax colors",
		UI: BuildUITheme(false, Colors{
			bg: "#ffffff", surface: "#f2f3f5", surfaceHover: "#e5e7eb", surfacePressed: "#d4d7dc",
			border: "#d1d4d9", text: "#1e1f22", muted: "#6c707e",
			accent: "#2b65d9", accentText: "#ffffff",
			selection: "#2b65d92b", focus: "#2b65d985", scrollbar: "#3c3f414d", radius: 4,
		}),
		Editor: SyntaxIDEALight,
	}
	ideaDark := &Spec{
		ID: "idea-dark", Label: "IntelliJ IDEA Dark (Darcula)", FamilyLabel: "IntelliJ IDEA", Variant: VariantDark, Dark: true,
		Description: "IntelliJ IDEA Darcula: warm orange keywords and olive strings on charcoal",
		UI: BuildUITheme(true, Colors{
			bg: "#2b2b2b", surface: "#3c3f41", surfaceHover: "#4a4d4f", surfacePressed: "#575a5c",
			border: "#55585a", text: "#a9b7c6", muted: "#8a96a2",
			accent: "#6ea8e0", accentText: "#1c1f21",
			selection: "#214283a6", focus: "#6ea8e0a6", scrollbar: "#6e737866", radius: 4,
		}),
		Editor: SyntaxDarcula,
	}

	solarizedLight := &Spec{
		ID: "solarized-light", Label: "Solarized Light", FamilyLabel: "Solarized", Variant: VariantLight,
		Description: "Solarized Light: warm paper background with the classic Solarized palette",
		UI: BuildUITheme(false, Colors{
			bg: "#fdf6e3", surface: "#eee8d5", surfaceHover: "#e6dfc8", surfacePressed: "#d9d2bd",
			border: "#d3cbb7", text: "#455c63", muted: "#5f7476",
			accent: "#1f74ad", accentText: "#ffffff",
			selection: "#1f74ad33", focus: "#1f74ad80", scrollbar: "#586e754d", radius: 4,
		}),
		Editor: SyntaxSolarizedLight,
	}
	solarizedDark := &Spec{
		ID: "solarized-dark", Label: "Solarized Dark", FamilyLabel: "Solarized", Variant: VariantDark, Dark: true,
		Description: "Solarized Dark: deep teal background with the classic Solarized palette",
		UI: BuildUITheme(true, Colors{
			bg: "#002b36", surface: "#073642", surfaceHover: "#0c4350", surfacePressed: "#115260",
			border: "#14505c", text: "#a5b4b4", muted: "#7f9699",
			accent: "#40a9e8", accentText: "#002b36",
			selection: "#268bd233", focus: "#40a9e8a6", scrollbar: "#93a1a14d", radius: 4,
		}),
		Editor: SyntaxSolarizedDark,
	}

	return []*Family{
		{
			ID: "bowpad", Label: "BowPad",
			Description: "BowPad's classic look: clean surfaces and a refined indigo accent, with BowPad's adaptive syntax palette.",
			Light:       bowpadLight, Dark: bowpadDark,
		},
		{
			ID: "vscode", Label: "VS Code",
			Description: "Visual Studio Code Light+ and Dark+ workbench with their classic syntax colors.",
			Light:       vscodeLight, Dark: vscodeDark,
		},
		{
			ID: "eclipse", Label: "Eclipse",
			Description: "Eclipse Light and Eclipse Dark: purple/blue syntax on white, or amber/blue syntax on charcoal slate.",
			Light:       eclipseLight, Dark: eclipseDark,
		},
		{
			ID: "idea", Label: "IntelliJ IDEA",
			Description: "IntelliJ IDEA Light and its classic Darcula dark theme, with JetBrains syntax colors.",
			Light:       ideaLight, Dark: ideaDark,
		},
		{
			ID: "solarized", Label: "Solarized",
			Description: "Solarized Light's warm paper and Solarized Dark's deep teal, with the classic Solarized palette.",
			Light:       solarizedLight, Dark: solarizedDark,
		},
	}
}

// LegacySelections maps theme values saved by earlier versions (which
// stored one combined theme ID per variant) to the family + variant model.
// It also folds the removed extra themes into the closest remaining family.
var LegacySelections = map[string]Selection{
	"system":          {Family: "bowpad", Variant: VariantSystem},
	"light":           {Family: "bowpad", Variant: VariantLight},
	"dark":            {Family: "bowpad", Variant: VariantDark},
	"mygopad-light":   {Family: "bowpad", Variant: VariantLight},
	"mygopad-dark":    {Family: "bowpad", Variant: VariantDark},
	"vscode-light":    {Family: "vscode", Variant: VariantLight},
	"vscode-dark":     {Family: "vscode", Variant: VariantDark},
	"eclipse-light":   {Family: "eclipse", Variant: VariantLight},
	"eclipse-dark":    {Family: "eclipse", Variant: VariantDark},
	"idea-light":      {Family: "idea", Variant: VariantLight},
	"idea-dark":       {Family: "idea", Variant: VariantDark},
	"darcula":         {Family: "idea", Variant: VariantDark},
	"solarized-light": {Family: "solarized", Variant: VariantLight},
	"solarized-dark":  {Family: "solarized", Variant: VariantDark},
	"github-light":    {Family: "bowpad", Variant: VariantLight},
	"github-dark":     {Family: "bowpad", Variant: VariantDark},
	"nord":            {Family: "bowpad", Variant: VariantDark},
	"monokai":         {Family: "bowpad", Variant: VariantDark},
}

func FamilyByID(id string) *Family {
	for _, f := range Families {
		if f.ID == id {
			return f
		}
	}
	return nil
}

// FamilyOptions returns the selectable theme family IDs in display order.
func FamilyOptions() []string {
	out := make([]string, 0, len(Families))
	for _, f := range Families {
		out = append(out, f.ID)
	}
	return out
}

// FamilyLabel returns the display name of a theme family.
func FamilyLabel(id string) string {
	if f := FamilyByID(id); f != nil {
		return f.Label
	}
	return FamilyByID(DefaultFamilyID).Label
}

// VariantOptions returns the selectable appearance modes.
func VariantOptions() []string {
	return []string{VariantLight, VariantDark, VariantSystem}
}

// VariantLabel returns the display name of an appearance mode.
func VariantLabel(variant string) string {
	switch variant {
	case VariantLight:
		return "Light"
	case VariantDark:
		return "Dark"
	default:
		return "Follow System"
	}
}

// NormalizeVariant maps unknown variant strings to "system".
func NormalizeVariant(variant string) string {
	switch variant {
	case VariantLight, VariantDark, VariantSystem:
		return variant
	default:
		return VariantSystem
	}
}

// NormalizeSelection resolves the Settings theme fields into a family +
// variant selection. Current settings store a family ID in Theme and a
// variant in ThemeVariant. Legacy combined IDs (for example "vscode-dark",
// "light", "dark" or "darcula") and the earlier "mygopad" family ID are
// migrated from Theme; unknown values fall back to BowPad following the system.
func NormalizeSelection(theme, variant string) Selection {
	// The built-in family was briefly named "mygopad" before settling on
	// BowPad; migrate it while keeping the chosen Light/Dark/Follow System
	// appearance.
	if theme == "mygopad" {
		return Selection{Family: "bowpad", Variant: NormalizeVariant(variant)}
	}
	if f := FamilyByID(theme); f != nil {
		return Selection{Family: f.ID, Variant: NormalizeVariant(variant)}
	}
	if legacy, ok := LegacySelections[theme]; ok {
		return legacy
	}
	return Selection{Family: DefaultFamilyID, Variant: VariantSystem}
}

// FamilyForSelection resolves the selected family, falling back to BowPad.
func FamilyForSelection(sel Selection) *Family {
	if f := FamilyByID(sel.Family); f != nil {
		return f
	}
	return FamilyByID(DefaultFamilyID)
}

// ConcreteSpec returns the concrete Light or Dark palette of a selection.
// For "system", dark chooses the dark variant (used by callers that have
// already resolved the system's appearance).
func ConcreteSpec(sel Selection, dark bool) *Spec {
	f := FamilyForSelection(sel)
	switch NormalizeVariant(sel.Variant) {
	case VariantLight:
		return f.Light
	case VariantDark:
		return f.Dark
	default:
		if dark {
			return f.Dark
		}
		return f.Light
	}
}

// label returns the full display label of a selection, e.g. "VS Code Dark+"
// or "Eclipse · Follow System".
func (sel Selection) Label() string {
	sel = NormalizeSelection(sel.Family, sel.Variant)
	f := FamilyForSelection(sel)
	if sel.Variant == VariantSystem {
		return f.Label + " · Follow System"
	}
	return ConcreteSpec(sel, false).Label
}

// SpecFor returns the concrete variant spec with the given ID (including
// legacy combined IDs). "system" is not a concrete spec and returns nil.
func SpecFor(id string) *Spec {
	for _, f := range Families {
		if f.Light.ID == id {
			return f.Light
		}
		if f.Dark.ID == id {
			return f.Dark
		}
	}
	if legacy, ok := LegacySelections[id]; ok && legacy.Variant != VariantSystem {
		return ConcreteSpec(legacy, false)
	}
	return nil
}

// applyUITheme applies a theme selection to a MyGo UI context. Light and Dark
// set the selected family's concrete palette; Follow System registers the
// family's Light and Dark palettes as the window's light/dark themes so the
// window follows the desktop with that family's look.
func ApplyUITheme(ctx *ui.Context, sel Selection) {
	sel = NormalizeSelection(sel.Family, sel.Variant)
	f := FamilyForSelection(sel)
	switch sel.Variant {
	case VariantLight:
		ctx.SetTheme(f.Light.UI)
	case VariantDark:
		ctx.SetTheme(f.Dark.UI)
	default:
		ctx.SetThemes(f.Light.UI, f.Dark.UI)
	}
}

// applyThemeEditorPalette gives an editor theme the syntax colors of a theme
// selection. BowPad has no fixed Editor maps and keeps BowPad's adaptive
// palette. A named family in Light/Dark mode uses that variant's colors; in
// Follow System mode it uses Light/Dark adaptive pairs so the editor follows
// the window's actual light/dark appearance without rebuilding.
func ApplyThemeEditorPalette(th *editor.Theme, sel Selection) {
	if th == nil {
		return
	}
	sel = NormalizeSelection(sel.Family, sel.Variant)
	f := FamilyForSelection(sel)
	switch sel.Variant {
	case VariantLight:
		for kind, color := range f.Light.Editor {
			th.Tokens[kind].Color = color
		}
	case VariantDark:
		for kind, color := range f.Dark.Editor {
			th.Tokens[kind].Color = color
		}
	default:
		if f.Light.Editor == nil || f.Dark.Editor == nil {
			return
		}
		for kind, light := range f.Light.Editor {
			dark, ok := f.Dark.Editor[kind]
			if !ok {
				continue
			}
			if light == dark {
				th.Tokens[kind].Color = light
			} else {
				th.Tokens[kind].Color = s.LightDark(light, dark)
			}
		}
	}
}

// nativeThemeIsDark reports whether native window chrome should be forced
// dark (true) or light (false). Follow System is not fixed and returns
// fixed=false so the OS decides.
func NativeThemeIsDark(sel Selection) (dark, fixed bool) {
	switch NormalizeVariant(sel.Variant) {
	case VariantLight:
		return false, true
	case VariantDark:
		return true, true
	default:
		return false, false
	}
}

// themeKeywords returns command-palette keywords for a theme family.
func ThemeKeywords(f *Family) string {
	parts := []string{"theme", "appearance", "colors", "palette", "color scheme", strings.ToLower(f.Label), "light", "dark"}
	return strings.Join(parts, " ")
}
