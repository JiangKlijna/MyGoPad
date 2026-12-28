package app

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// relativeLuminance returns the WCAG relative luminance of an opaque color.
func relativeLuminance(c s.Color) float64 {
	lin := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// contrastRatio returns the WCAG contrast ratio of two colors (1 to 21).
func contrastRatio(a, b s.Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// blendOver composites foreground over an opaque background.
func blendOver(fg, bg s.Color) s.Color {
	a := float64(fg.A) / 255
	mix := func(f, b uint8) uint8 {
		return uint8(math.Round(float64(f)*a + float64(b)*(1-a)))
	}
	return s.RGBA(mix(fg.R, bg.R), mix(fg.G, bg.G), mix(fg.B, bg.B), 1)
}

// TestThemeFamiliesAndContrast checks the theme catalog: a theme is a family
// (BowPad, VS Code, Eclipse, IntelliJ IDEA, Solarized) and every family has
// its own Light and Dark variants. It also checks the legacy combined-ID
// migration into family + appearance, complete syntax palettes for the named
// families and WCAG AA contrast for selected rows and checked chips.
func TestThemeFamiliesAndContrast(t *testing.T) {
	wantFamilies := []string{"bowpad", "vscode", "eclipse", "idea", "solarized"}
	if got := themeFamilyOptions(); len(got) != len(wantFamilies) {
		t.Fatalf("theme families = %v, want %v", got, wantFamilies)
	}
	for i, id := range wantFamilies {
		if got := themeFamilyOptions()[i]; got != id {
			t.Errorf("theme family %d = %q, want %q", i, got, id)
		}
		fam := themeFamilyByID(id)
		if fam == nil || fam.Label == "" || fam.Description == "" {
			t.Fatalf("incomplete theme family %q: %+v", id, fam)
		}
		if fam.Light == nil || fam.Dark == nil {
			t.Fatalf("theme family %q needs both Light and Dark variants: %+v", id, fam)
		}
		if fam.Light.Variant != themeVariantLight || fam.Dark.Variant != themeVariantDark {
			t.Errorf("family %q variants = %q/%q, want light/dark", id, fam.Light.Variant, fam.Dark.Variant)
		}
		if fam.Light.Dark || !fam.Dark.Dark {
			t.Errorf("family %q: Light.Dark=%v Dark.Dark=%v, want false/true", id, fam.Light.Dark, fam.Dark.Dark)
		}
	}
	seenID := map[string]bool{}
	seenLabel := map[string]bool{}
	for _, fam := range themeFamilies {
		for _, def := range []*themeSpec{fam.Light, fam.Dark} {
			if def.ID == "" || def.Label == "" || def.Description == "" || def.FamilyLabel != fam.Label {
				t.Errorf("incomplete theme variant: %+v", def)
			}
			if seenID[def.ID] {
				t.Errorf("duplicate concrete theme ID %q", def.ID)
			}
			seenID[def.ID] = true
			if seenLabel[def.Label] {
				t.Errorf("duplicate theme label %q", def.Label)
			}
			seenLabel[def.Label] = true
			if def.UI == nil {
				t.Fatalf("theme variant %q has no ui.Theme palette", def.ID)
			}
			u := def.UI
			if u.Dark != def.Dark {
				t.Errorf("theme %q: UI.Dark=%v, spec.Dark=%v", def.ID, u.Dark, def.Dark)
			}
			if !u.Background.IsSet() || !u.Surface.IsSet() || !u.Text.IsSet() || !u.Accent.IsSet() || !u.Selection.IsSet() {
				t.Errorf("theme %q has unset core palette colors", def.ID)
			}
			if cr := contrastRatio(u.Text, u.Background); cr < 4.5 {
				t.Errorf("theme %q: text/background contrast %.2f < 4.5", def.ID, cr)
			}
			if cr := contrastRatio(u.TextMuted, u.Background); cr < 4.5 {
				t.Errorf("theme %q: muted text contrast %.2f < 4.5", def.ID, cr)
			}
			if cr := contrastRatio(u.AccentText, u.Accent); cr < 4.5 {
				t.Errorf("theme %q: selected-row text contrast %.2f < 4.5", def.ID, cr)
			}
			pill := blendOver(u.Selection, u.Surface)
			if cr := contrastRatio(u.Text, pill); cr < 4.5 {
				t.Errorf("theme %q: checked-chip text contrast %.2f < 4.5 on selection tint %v", def.ID, cr, pill)
			}
			if cr := contrastRatio(u.Accent, u.Background); cr < 3.0 {
				t.Errorf("theme %q: accent on background contrast %.2f < 3.0", def.ID, cr)
			}
			if fam.ID == "bowpad" {
				if def.Editor != nil {
					t.Errorf("BowPad %q should keep BowPad's adaptive palette, not a fixed Editor map", def.ID)
				}
				continue
			}
			if len(def.Editor) != len(printTokenKinds) {
				t.Errorf("theme %q: editor palette has %d token kinds, want %d", def.ID, len(def.Editor), len(printTokenKinds))
			}
			for _, kind := range printTokenKinds {
				if c, ok := def.Editor[kind]; !ok || !c.IsSet() || c.A == 0 {
					t.Errorf("theme %q: editor token kind %v missing or unset", def.ID, kind)
				}
			}
			for _, kind := range []editor.TokenKind{editor.TokenText, editor.TokenKeyword, editor.TokenString, editor.TokenComment, editor.TokenNumber, editor.TokenFunction, editor.TokenType} {
				if cr := contrastRatio(def.Editor[kind], u.Background); cr < 2.8 {
					t.Errorf("theme %q: syntax kind %v contrast %.2f < 2.8", def.ID, kind, cr)
				}
			}
		}
	}
	if got := themeVariantOptions(); len(got) != 3 || got[0] != "light" || got[1] != "dark" || got[2] != "system" {
		t.Errorf("appearance variants = %v, want [light dark system]", got)
	}
	if themeVariantLabel("light") != "Light" || themeVariantLabel("dark") != "Dark" || themeVariantLabel("system") != "Follow System" {
		t.Errorf("appearance labels = %q/%q/%q", themeVariantLabel("light"), themeVariantLabel("dark"), themeVariantLabel("system"))
	}
	if themeFamilyLabel("vscode") != "VS Code" || themeFamilyLabel("bogus") != "BowPad" {
		t.Errorf("family labels = %q/%q", themeFamilyLabel("vscode"), themeFamilyLabel("bogus"))
	}

	// Selection normalization: family + variant first, then legacy combined IDs.
	for _, tc := range []struct {
		theme, variant string
		want           themeSelection
	}{
		{"vscode", "dark", themeSelection{Family: "vscode", Variant: "dark"}},
		{"eclipse", "light", themeSelection{Family: "eclipse", Variant: "light"}},
		{"vscode", "bogus", themeSelection{Family: "vscode", Variant: "system"}},
		{"vscode-dark", "", themeSelection{Family: "vscode", Variant: "dark"}},
		{"vscode-light", "", themeSelection{Family: "vscode", Variant: "light"}},
		{"light", "", themeSelection{Family: "bowpad", Variant: "light"}},
		{"dark", "", themeSelection{Family: "bowpad", Variant: "dark"}},
		{"system", "", themeSelection{Family: "bowpad", Variant: "system"}},
		{"idea-light", "", themeSelection{Family: "idea", Variant: "light"}},
		{"darcula", "", themeSelection{Family: "idea", Variant: "dark"}},
		{"idea-dark", "", themeSelection{Family: "idea", Variant: "dark"}},
		{"eclipse-light", "", themeSelection{Family: "eclipse", Variant: "light"}},
		{"eclipse-dark", "", themeSelection{Family: "eclipse", Variant: "dark"}},
		{"solarized-dark", "", themeSelection{Family: "solarized", Variant: "dark"}},
		{"github-light", "", themeSelection{Family: "bowpad", Variant: "light"}},
		{"monokai", "", themeSelection{Family: "bowpad", Variant: "dark"}},
		{"mygopad-light", "", themeSelection{Family: "bowpad", Variant: "light"}},
		{"mygopad-dark", "", themeSelection{Family: "bowpad", Variant: "dark"}},
		{"mygopad", "dark", themeSelection{Family: "bowpad", Variant: "dark"}},
		{"mygopad", "light", themeSelection{Family: "bowpad", Variant: "light"}},
		{"neon", "dark", themeSelection{Family: "bowpad", Variant: "system"}},
	} {
		if got := normalizeThemeSelection(tc.theme, tc.variant); got != tc.want {
			t.Errorf("normalizeThemeSelection(%q,%q) = %+v, want %+v", tc.theme, tc.variant, got, tc.want)
		}
	}
	if got := normalizeSettings(Settings{Theme: "dark"}); got.Theme != "bowpad" || got.ThemeVariant != "dark" {
		t.Errorf("legacy dark settings migrated to %q/%q, want bowpad/dark", got.Theme, got.ThemeVariant)
	}
	if got := normalizeSettings(Settings{Theme: "mygopad", ThemeVariant: "light"}); got.Theme != "bowpad" || got.ThemeVariant != "light" {
		t.Errorf("earlier mygopad family migrated to %q/%q, want bowpad/light", got.Theme, got.ThemeVariant)
	}
	if got := normalizeSettings(Settings{Theme: "vscode-dark"}); got.Theme != "vscode" || got.ThemeVariant != "dark" {
		t.Errorf("legacy vscode-dark settings migrated to %q/%q, want vscode/dark", got.Theme, got.ThemeVariant)
	}
	if got := normalizeSettings(Settings{Theme: "vscode", ThemeVariant: "light"}); got.Theme != "vscode" || got.ThemeVariant != "light" {
		t.Errorf("family settings changed to %q/%q, want vscode/light", got.Theme, got.ThemeVariant)
	}
	if got := normalizeSettings(Settings{Theme: "bogus", ThemeVariant: "bogus"}); got.Theme != "bowpad" || got.ThemeVariant != "system" {
		t.Errorf("invalid selection normalized to %q/%q, want bowpad/system", got.Theme, got.ThemeVariant)
	}

	// Concrete variants and labels.
	if got := concreteSpec(themeSelection{Family: "vscode", Variant: "dark"}, false); got.ID != "vscode-dark" {
		t.Errorf("VSCode dark spec = %q", got.ID)
	}
	if got := concreteSpec(themeSelection{Family: "eclipse", Variant: "system"}, false); got.ID != "eclipse-light" {
		t.Errorf("Eclipse system (light desktop) = %q, want eclipse-light", got.ID)
	}
	if got := concreteSpec(themeSelection{Family: "eclipse", Variant: "system"}, true); got.ID != "eclipse-dark" {
		t.Errorf("Eclipse system (dark desktop) = %q, want eclipse-dark", got.ID)
	}
	if got := (themeSelection{Family: "vscode", Variant: "dark"}).Label(); got != "VS Code Dark+" {
		t.Errorf("selection label = %q, want VS Code Dark+", got)
	}
	if got := (themeSelection{Family: "eclipse", Variant: "system"}).Label(); got != "Eclipse · Follow System" {
		t.Errorf("system selection label = %q, want Eclipse · Follow System", got)
	}
	if got := themeSpecFor("darcula"); got == nil || got.ID != "idea-dark" {
		t.Errorf("themeSpecFor(darcula) = %+v, want idea-dark", got)
	}
	if dark, fixed := nativeThemeIsDark(themeSelection{Family: "vscode", Variant: "light"}); dark || !fixed {
		t.Errorf("light native theme = (%v,%v), want false,true", dark, fixed)
	}
	if dark, fixed := nativeThemeIsDark(themeSelection{Family: "vscode", Variant: "dark"}); !dark || !fixed {
		t.Errorf("dark native theme = (%v,%v), want true,true", dark, fixed)
	}
	if dark, fixed := nativeThemeIsDark(themeSelection{Family: "vscode", Variant: "system"}); dark || fixed {
		t.Errorf("system native theme = (%v,%v), want false,false", dark, fixed)
	}

	// Eclipse Light and Eclipse Dark are the two variants of the Eclipse family.
	ecl, idea := themeFamilyByID("eclipse"), themeFamilyByID("idea")
	if ecl.Light.Label != "Eclipse Light" || ecl.Dark.Label != "Eclipse Dark" {
		t.Errorf("Eclipse labels = %q / %q", ecl.Light.Label, ecl.Dark.Label)
	}
	if ecl.Light.Editor[editor.TokenKeyword] == ecl.Dark.Editor[editor.TokenKeyword] {
		t.Error("Eclipse Light and Eclipse Dark share the same keyword color")
	}
	if idea.Light.ID != "idea-light" || idea.Dark.ID != "idea-dark" {
		t.Errorf("IntelliJ IDEA variants = %q/%q, want idea-light/idea-dark", idea.Light.ID, idea.Dark.ID)
	}
}

// TestThemeEditorPaletteFollowSystemAndCustomStyle checks that each family's
// Light/Dark variants apply their own syntax colors, Follow System uses
// adaptive LightDark pairs for named families (and BowPad's adaptive palette
// for BowPad), and custom Style Configurator colors still win.
func TestThemeEditorPaletteFollowSystemAndCustomStyle(t *testing.T) {
	goLang := languageForFile("main.go", "")
	if goLang == nil {
		t.Fatal("Go language not found")
	}
	// BowPad keeps BowPad's adaptive light/dark palette in both variants.
	for _, variant := range []string{themeVariantLight, themeVariantDark, themeVariantSystem} {
		th := bowPadEditorThemeFor(Settings{Theme: "bowpad", ThemeVariant: variant}, goLang)
		if !th.Tokens[editor.TokenKeyword].Color.Themed() {
			t.Errorf("BowPad %s keyword color should stay adaptive", variant)
		}
	}
	// Named families replace the syntax palette per concrete variant.
	for _, fam := range themeFamilies {
		if fam.ID == "bowpad" {
			continue
		}
		for _, variant := range []struct {
			name string
			def  *themeSpec
		}{
			{themeVariantLight, fam.Light},
			{themeVariantDark, fam.Dark},
		} {
			th := bowPadEditorThemeFor(Settings{Theme: fam.ID, ThemeVariant: variant.name}, goLang)
			for _, kind := range printTokenKinds {
				if got, want := th.Tokens[kind].Color, variant.def.Editor[kind]; got != want {
					t.Errorf("%s %s: token %v color = %v, want %v", fam.ID, variant.name, kind, got, want)
				}
			}
		}
		// Follow System pairs the family's Light and Dark syntax colors, so
		// the editor resolves them against the actual window appearance.
		sys := bowPadEditorThemeFor(Settings{Theme: fam.ID, ThemeVariant: themeVariantSystem}, goLang)
		lightUI, darkUI := ui.LightTheme(), ui.DarkTheme()
		for _, kind := range printTokenKinds {
			c := sys.Tokens[kind].Color
			lightColor, darkColor := fam.Light.Editor[kind], fam.Dark.Editor[kind]
			// Different Light/Dark syntax colors become a LightDark pair that
			// follows the window's actual appearance; colors shared by both
			// variants stay one concrete color.
			if lightColor != darkColor && !c.Themed() {
				t.Errorf("%s system: token %v should be a LightDark pair, got %v", fam.ID, kind, c)
			}
			if got, want := lightUI.Resolve(c), lightColor; got != want {
				t.Errorf("%s system: token %v in light = %v, want %v", fam.ID, kind, got, want)
			}
			if got, want := darkUI.Resolve(c), darkColor; got != want {
				t.Errorf("%s system: token %v in dark = %v, want %v", fam.ID, kind, got, want)
			}
		}
	}
	// Custom style colors override named family variants.
	custom := defaultStyleColors()
	custom.Keyword = "#123456"
	th := bowPadEditorThemeFor(Settings{Theme: "vscode", ThemeVariant: "dark", CustomStyle: true, StyleColors: custom}, goLang)
	if got, want := th.Tokens[editor.TokenKeyword].Color, s.Hex("#123456"); got != want {
		t.Errorf("custom keyword color = %v, want %v (custom style must win over family variant)", got, want)
	}
}

// TestThemeGalleryFamilyVariantsAndPersistence exercises the family + Light/
// Dark model end to end: the ribbon Light/Dark toggles switch the current
// family's variant (keeping e.g. VS Code or Eclipse selected), the gallery
// shows five themes each with Light and Dark variant cards plus a Follow
// System appearance option, commands select families, pixel repainting works,
// and Settings persists Theme (family) + Appearance (variant).
func TestThemeGalleryFamilyVariantsAndPersistence(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	src := "package main\n\n// greet returns a greeting.\nfunc greet() string { return \"hi\" }\n"
	p := filepath.Join(dir, "main.go")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.openPath(p)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()
	if a.cfg.Theme != "bowpad" || a.cfg.ThemeVariant != "system" {
		t.Fatalf("default theme = %q/%q, want mygopad/system", a.cfg.Theme, a.cfg.ThemeVariant)
	}

	if err := tt.Click("Tool"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, needed := range []string{"Light", "Dark", "Themes"} {
		b, ok := tt.Find(needed)
		if !ok {
			t.Fatalf("View Appearance group missing the %s button", needed)
		}
		m := a.ribbonMetrics()
		if b.Y < m.topHeight || b.Y+b.H > m.topHeight+m.bodyHeight || b.X > 700 {
			t.Errorf("%s button box %+v is not in the compact Appearance group", needed, b)
		}
	}
	for _, gone := range []string{"System", "All Themes", "VS Code Dark+", "Eclipse", "Eclipse Light", "Eclipse Dark", "IDEA Light", "Darcula"} {
		if _, ok := tt.Find(gone); ok {
			t.Errorf("Tool ribbon should not show the non-base theme button %q", gone)
		}
	}
	// Light/Dark switch the current family's appearance.
	if err := tt.Click("Dark"); err != nil {
		t.Fatalf("click Dark in Appearance: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "bowpad" || a.cfg.ThemeVariant != "dark" || !tt.Checked("Dark") || tt.Checked("Light") {
		t.Errorf("Dark quick toggle: cfg=%q/%q dark=%v light=%v", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Dark"), tt.Checked("Light"))
	}
	if err := tt.Click("Light"); err != nil {
		t.Fatalf("click Light in Appearance: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "bowpad" || a.cfg.ThemeVariant != "light" || !tt.Checked("Light") || tt.Checked("Dark") {
		t.Errorf("Light quick toggle: cfg=%q/%q light=%v dark=%v", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Light"), tt.Checked("Dark"))
	}

	// Open the gallery: five families, each with Light and Dark cards.
	if err := tt.Click("Themes"); err != nil {
		t.Fatalf("open Theme Gallery from Tool ribbon: %v", err)
	}
	tt.Frame()
	if !a.themeGalleryOpen.Peek() || !tt.HasText("Theme Gallery") {
		t.Fatalf("Themes button did not open the gallery: open=%v", a.themeGalleryOpen.Peek())
	}
	for _, card := range []string{
		"Theme: BowPad Light", "Theme: BowPad Dark",
		"Theme: VS Code Light+", "Theme: VS Code Dark+",
		"Theme: Eclipse Light", "Theme: Eclipse Dark",
		"Theme: IntelliJ IDEA Light", "Theme: IntelliJ IDEA Dark (Darcula)",
		"Theme: Solarized Light", "Theme: Solarized Dark",
	} {
		if !tt.HasText(card) {
			t.Errorf("theme gallery is missing card %q", card)
		}
	}
	for _, fam := range []string{"BowPad", "VS Code", "Eclipse", "IntelliJ IDEA", "Solarized"} {
		if !tt.HasText(fam) {
			t.Errorf("theme gallery is missing family heading %q", fam)
		}
	}
	for _, gone := range []string{"GitHub Light", "GitHub Dark", "Nord", "Monokai"} {
		if tt.HasText(gone) {
			t.Errorf("theme gallery still offers the removed theme %q", gone)
		}
	}

	// Choose VS Code Dark+: family + variant update together.
	if err := tt.Click("Theme: VS Code Dark+"); err != nil {
		t.Fatalf("choose VS Code Dark+ in gallery: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "vscode" || a.cfg.ThemeVariant != "dark" || a.themeSig.Peek() != (themeSelection{Family: "vscode", Variant: "dark"}) {
		t.Fatalf("after gallery click: cfg=%q/%q sig=%+v, want vscode/dark", a.cfg.Theme, a.cfg.ThemeVariant, a.themeSig.Peek())
	}
	if saved := loadSettings(a.configDir); saved.Theme != "vscode" || saved.ThemeVariant != "dark" {
		t.Errorf("saved selection = %q/%q, want vscode/dark", saved.Theme, saved.ThemeVariant)
	}
	if !tt.Checked("Theme: VS Code Dark+") || tt.Checked("Theme: VS Code Light+") || tt.Checked("Theme: Eclipse Dark") {
		t.Errorf("gallery checks after VS Code Dark+: dark=%v light=%v eclipse=%v", tt.Checked("Theme: VS Code Dark+"), tt.Checked("Theme: VS Code Light+"), tt.Checked("Theme: Eclipse Dark"))
	}
	wantVSCodeDark := themeFamilyByID("vscode").Dark.Editor[editor.TokenKeyword]
	if got := d.St.Theme.Tokens[editor.TokenKeyword].Color; got != wantVSCodeDark {
		t.Errorf("editor keyword color = %v, want VS Code Dark+ %v", got, wantVSCodeDark)
	}

	// Choose Eclipse Light from the gallery; the family and variant switch.
	if err := tt.Click("Theme: Eclipse Light"); err != nil {
		t.Fatalf("choose Eclipse Light in gallery: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "eclipse" || a.cfg.ThemeVariant != "light" || !tt.Checked("Theme: Eclipse Light") || tt.Checked("Theme: Eclipse Dark") || tt.Checked("Theme: VS Code Dark+") {
		t.Fatalf("gallery Eclipse Light selection: cfg=%q/%q light=%v dark=%v", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Theme: Eclipse Light"), tt.Checked("Theme: Eclipse Dark"))
	}
	ecl := themeFamilyByID("eclipse")
	lightKeyword := ecl.Light.Editor[editor.TokenKeyword]
	if got := d.St.Theme.Tokens[editor.TokenKeyword].Color; got != lightKeyword {
		t.Errorf("Eclipse Light keyword color = %v, want %v", got, lightKeyword)
	}
	if err := tt.Click("Close Themes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.themeGalleryOpen.Peek() {
		t.Error("Close Themes did not close the gallery")
	}
	if img := tt.Image(); relativeLuminanceFromRGBA(img.RGBAAt(4, 500)) < 0.6 {
		t.Errorf("window pixel (4,500) = %v is not light after choosing Eclipse Light", img.RGBAAt(4, 500))
	}
	if !tt.Checked("Light") || tt.Checked("Dark") {
		t.Errorf("ribbon toggles after Eclipse Light: light=%v dark=%v", tt.Checked("Light"), tt.Checked("Dark"))
	}

	// Ctrl+Alt+D switches the current family (Eclipse) Light -> Dark -> Light.
	tt.Key(ui.Cmd|ui.Alt, ui.KeyD)
	tt.Frame()
	if a.cfg.Theme != "eclipse" || a.cfg.ThemeVariant != "dark" || !tt.Checked("Dark") || tt.Checked("Light") {
		t.Errorf("toggle from Eclipse Light = %q/%q (dark=%v light=%v), want eclipse/dark", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Dark"), tt.Checked("Light"))
	}
	darkKeyword := ecl.Dark.Editor[editor.TokenKeyword]
	if got := d.St.Theme.Tokens[editor.TokenKeyword].Color; got != darkKeyword || darkKeyword == lightKeyword {
		t.Errorf("Eclipse Dark keyword color = %v, want %v (distinct from light %v)", got, darkKeyword, lightKeyword)
	}
	if img := tt.Image(); relativeLuminanceFromRGBA(img.RGBAAt(4, 500)) > 0.25 {
		t.Errorf("window pixel (4,500) = %v is not dark after switching Eclipse to Dark", img.RGBAAt(4, 500))
	}
	tt.Key(ui.Cmd|ui.Alt, ui.KeyD)
	tt.Frame()
	if a.cfg.Theme != "eclipse" || a.cfg.ThemeVariant != "light" || !tt.Checked("Light") || tt.Checked("Dark") {
		t.Errorf("toggle back = %q/%q (light=%v dark=%v), want eclipse/light", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Light"), tt.Checked("Dark"))
	}

	// Reopen the gallery, pick VS Code Dark+, then use the Appearance strip:
	// Follow System keeps the VS Code family with adaptive syntax pairs, and
	// Light switches to VS Code Light+ (not BowPad Light).
	if err := tt.Click("Themes"); err != nil {
		t.Fatalf("reopen gallery from Themes button: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Theme: VS Code Dark+"); err != nil {
		t.Fatalf("choose VS Code Dark+ again: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Appearance: Follow System"); err != nil {
		t.Fatalf("choose Appearance: Follow System: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "vscode" || a.cfg.ThemeVariant != "system" || !tt.Checked("Appearance: Follow System") || tt.Checked("Appearance: Light") || tt.Checked("Appearance: Dark") {
		t.Errorf("Follow System appearance: cfg=%q/%q checks=%v/%v/%v", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Appearance: Light"), tt.Checked("Appearance: Dark"), tt.Checked("Appearance: Follow System"))
	}
	if got := d.St.Theme.Tokens[editor.TokenKeyword].Color; !got.Themed() {
		t.Errorf("VS Code Follow System keyword color = %v, want a LightDark adaptive pair", got)
	}
	if err := tt.Click("Appearance: Light"); err != nil {
		t.Fatalf("choose Appearance: Light: %v", err)
	}
	tt.Frame()
	if a.cfg.Theme != "vscode" || a.cfg.ThemeVariant != "light" || !tt.Checked("Appearance: Light") || !tt.Checked("Theme: VS Code Light+") || tt.Checked("Theme: VS Code Dark+") {
		t.Errorf("VS Code Light appearance: cfg=%q/%q lightAppearance=%v lightCard=%v darkCard=%v", a.cfg.Theme, a.cfg.ThemeVariant, tt.Checked("Appearance: Light"), tt.Checked("Theme: VS Code Light+"), tt.Checked("Theme: VS Code Dark+"))
	}
	if got, want := d.St.Theme.Tokens[editor.TokenKeyword].Color, themeFamilyByID("vscode").Light.Editor[editor.TokenKeyword]; got != want {
		t.Errorf("VS Code Light keyword color = %v, want %v", got, want)
	}
	if err := tt.Click("Close Themes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Checked("Light") || tt.Checked("Dark") {
		t.Errorf("ribbon toggles after VS Code Light: light=%v dark=%v", tt.Checked("Light"), tt.Checked("Dark"))
	}

	// Ribbon Dark on VS Code selects VS Code Dark+, not generic Dark.
	if err := tt.Click("Dark"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.cfg.Theme != "vscode" || a.cfg.ThemeVariant != "dark" || !tt.Checked("Dark") {
		t.Errorf("ribbon Dark on VS Code = %q/%q", a.cfg.Theme, a.cfg.ThemeVariant)
	}

	// Theme family commands keep the current appearance (dark here).
	for _, fam := range themeFamilies {
		if !a.runCommand("view.theme." + fam.ID) {
			t.Errorf("command view.theme.%s missing", fam.ID)
			continue
		}
		if a.cfg.Theme != fam.ID || a.cfg.ThemeVariant != "dark" {
			t.Errorf("view.theme.%s set cfg=%q/%q, want %s/dark", fam.ID, a.cfg.Theme, a.cfg.ThemeVariant, fam.ID)
			tt.Frame()
		}
	}
	if !a.runCommand("view.theme.idea") || a.cfg.Theme != "idea" || a.cfg.ThemeVariant != "dark" {
		t.Fatalf("IntelliJ IDEA family command failed: %q/%q", a.cfg.Theme, a.cfg.ThemeVariant)
	}
	if got, want := d.St.Theme.Tokens[editor.TokenKeyword].Color, themeFamilyByID("idea").Dark.Editor[editor.TokenKeyword]; got != want {
		t.Errorf("IntelliJ IDEA Dark keyword color = %v, want %v", got, want)
	}
	// Appearance commands switch the variant of the selected family.
	if !a.runCommand("view.themeLight") || a.cfg.Theme != "idea" || a.cfg.ThemeVariant != "light" {
		t.Errorf("view.themeLight set %q/%q, want idea/light", a.cfg.Theme, a.cfg.ThemeVariant)
	}
	if !a.runCommand("view.themeDark") || a.cfg.Theme != "idea" || a.cfg.ThemeVariant != "dark" {
		t.Errorf("view.themeDark set %q/%q, want idea/dark", a.cfg.Theme, a.cfg.ThemeVariant)
	}
	if !a.runCommand("view.themeSystem") || a.cfg.Theme != "idea" || a.cfg.ThemeVariant != "system" {
		t.Errorf("view.themeSystem set %q/%q, want idea/system", a.cfg.Theme, a.cfg.ThemeVariant)
	}
	if !a.runCommand("view.themeGallery") || !a.themeGalleryOpen.Peek() {
		t.Error("Theme Gallery command did not open the gallery")
	}
	a.themeGalleryOpen.Set(false)
	tt.Frame()

	// Settings no longer duplicates theme selection (it lives in Tool →
	// Appearance / Theme Gallery); family + appearance commands persist the
	// Solarized + Dark pair.
	if !a.runCommand("view.theme.solarized") || !a.runCommand("view.themeDark") {
		t.Fatal("Solarized/Dark theme commands failed")
	}
	tt.Frame()
	if a.cfg.Theme != "solarized" || a.cfg.ThemeVariant != "dark" {
		t.Fatalf("command theme = %q/%q, want solarized/dark", a.cfg.Theme, a.cfg.ThemeVariant)
	}
	if saved := loadSettings(a.configDir); saved.Theme != "solarized" || saved.ThemeVariant != "dark" {
		t.Errorf("saved settings = %q/%q, want solarized/dark", saved.Theme, saved.ThemeVariant)
	}
	if got, want := d.St.Theme.Tokens[editor.TokenKeyword].Color, themeFamilyByID("solarized").Dark.Editor[editor.TokenKeyword]; got != want {
		t.Errorf("Solarized Dark keyword color after commands = %v, want %v", got, want)
	}

	// Follow System as a final selection persists family + variant.
	a.setThemeSelection("solarized", themeVariantSystem)
	tt.Frame()
	if saved := loadSettings(a.configDir); saved.Theme != "solarized" || saved.ThemeVariant != "system" {
		t.Errorf("saved system selection = %q/%q, want solarized/system", saved.Theme, saved.ThemeVariant)
	}
}

// relativeLuminanceFromRGBA adapts an image color's sRGB bytes to WCAG
// relative luminance for pixel checks.
func relativeLuminanceFromRGBA(c interface{ RGBA() (r, g, b, a uint32) }) float64 {
	r, g, b, _ := c.RGBA()
	return relativeLuminance(s.RGB(uint8(r>>8), uint8(g>>8), uint8(b>>8)))
}
