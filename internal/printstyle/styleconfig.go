package printstyle

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
)

// Config is the subset of application settings that affect print and token
// styles: whether custom Style Configurator colors are active and their values.
type Config struct {
	CustomStyle bool
	StyleColors StyleColors
}

// TokenStyleSettings holds the user-customizable font attributes and optional
// background color of one token kind: weight, slant, underline, font family
// override, size scale and background. A zero SizeScale is normalized to 1
// (the editor's line font size). An empty Background means the default paper
// background (no fill); otherwise it is a #RRGGBB/#RGB color.
type TokenStyleSettings struct {
	Bold       bool    `json:"bold"`
	Italic     bool    `json:"italic"`
	Underline  bool    `json:"underline"`
	Font       string  `json:"font,omitempty"`
	SizeScale  float64 `json:"sizeScale"`
	Background string  `json:"background,omitempty"`
}

// StyleColors holds the custom syntax colors and token font attributes chosen
// in the Style Configurator. Colors are #RRGGBB strings. Attributes is keyed
// by the lower-case token names in StyleTokenDefs.
type StyleColors struct {
	Keyword   string `json:"keyword"`
	Comment   string `json:"comment"`
	String    string `json:"string"`
	Number    string `json:"number"`
	Function  string `json:"function"`
	Type      string `json:"type"`
	Operator  string `json:"operator"`
	Tag       string `json:"tag"`
	Attribute string `json:"attribute"`
	Constant  string `json:"constant"`

	Attributes map[string]TokenStyleSettings `json:"attributes,omitempty"`
}

// styleTokenDef pairs a settings key and display label with its editor token
// kind. These are the ten token classes the Style Configurator edits.
type TokenDef struct {
	Key   string
	Label string
	Kind  editor.TokenKind
}

var StyleTokenDefs = []TokenDef{
	{"keyword", "Keyword", editor.TokenKeyword},
	{"comment", "Comment", editor.TokenComment},
	{"string", "String", editor.TokenString},
	{"number", "Number", editor.TokenNumber},
	{"function", "Function", editor.TokenFunction},
	{"type", "Type", editor.TokenType},
	{"operator", "Operator", editor.TokenOperator},
	{"tag", "Tag", editor.TokenTag},
	{"attribute", "Attribute", editor.TokenAttribute},
	{"constant", "Constant", editor.TokenConstant},
}

func StyleColorAt(c *StyleColors, key string) *string {
	switch key {
	case "keyword":
		return &c.Keyword
	case "comment":
		return &c.Comment
	case "string":
		return &c.String
	case "number":
		return &c.Number
	case "function":
		return &c.Function
	case "type":
		return &c.Type
	case "operator":
		return &c.Operator
	case "tag":
		return &c.Tag
	case "attribute":
		return &c.Attribute
	case "constant":
		return &c.Constant
	}
	return nil
}

// defaultTokenStyleSettings returns the default attributes for the ten
// configurable token kinds. Keywords and operators are bold, matching
// BowPad's Properties.ini KEYWORDS/OPERATOR convention; other kinds are normal
// at the editor's line font size.
func DefaultTokenStyleSettings() map[string]TokenStyleSettings {
	m := make(map[string]TokenStyleSettings, len(StyleTokenDefs))
	for _, d := range StyleTokenDefs {
		m[d.Key] = TokenStyleSettings{SizeScale: 1}
	}
	kw := m["keyword"]
	kw.Bold = true
	m["keyword"] = kw
	op := m["operator"]
	op.Bold = true
	m["operator"] = op
	return m
}

// defaultStyleColors returns the colors the Style Configurator starts from
// (MyGo's light-theme token palette).
func DefaultStyleColors() StyleColors {
	return StyleColors{
		Keyword:    "#cf222e",
		Comment:    "#6e7781",
		String:     "#0a3069",
		Number:     "#0550ae",
		Function:   "#8250df",
		Type:       "#953800",
		Operator:   "#cf222e",
		Tag:        "#116329",
		Attribute:  "#0550ae",
		Constant:   "#0550ae",
		Attributes: DefaultTokenStyleSettings(),
	}
}

// styleColorFields lists the editable colors in display order.
func StyleColorFields(c StyleColors) []struct {
	Label string
	Value string
} {
	return []struct {
		Label string
		Value string
	}{
		{"Keyword", c.Keyword},
		{"Comment", c.Comment},
		{"String", c.String},
		{"Number", c.Number},
		{"Function", c.Function},
		{"Type", c.Type},
		{"Operator", c.Operator},
		{"Tag", c.Tag},
		{"Attribute", c.Attribute},
		{"Constant", c.Constant},
	}
}

// parseHexColor parses #RGB or #RRGGBB (leading # optional) into a color.
func ParseHexColor(text string) (s.Color, bool) {
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "#")
	if len(text) == 3 {
		text = string([]byte{text[0], text[0], text[1], text[1], text[2], text[2]})
	}
	if len(text) != 6 {
		return s.Color{}, false
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return s.Color{}, false
		}
	}
	return s.Hex("#" + text), true
}

// validHexColor reports whether text is a color the configurator accepts.
func ValidHexColor(text string) bool {
	_, ok := ParseHexColor(text)
	return ok
}

func ValidTokenFont(f string) bool {
	f = strings.TrimSpace(f)
	if utf8.RuneCountInString(f) > 64 || strings.ContainsAny(f, "\r\n") {
		return false
	}
	for _, r := range f {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func ValidTokenSizeScale(v float64) bool {
	// Zero means "use the default scale 1"; the UI range is 0.5 to 3.0.
	return v == 0 || (!math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0.5 && v <= 3.0)
}

func ValidTokenBackground(text string) bool {
	text = strings.TrimSpace(text)
	return text == "" || ValidHexColor(text)
}

func NormalizeTokenStyleSettings(a TokenStyleSettings) TokenStyleSettings {
	a.Font = strings.TrimSpace(a.Font)
	if !ValidTokenFont(a.Font) {
		a.Font = ""
	}
	if a.SizeScale == 0 || math.IsNaN(a.SizeScale) || math.IsInf(a.SizeScale, 0) || a.SizeScale < 0.5 || a.SizeScale > 3.0 {
		a.SizeScale = 1
	}
	a.Background = strings.TrimSpace(a.Background)
	if !ValidTokenBackground(a.Background) {
		a.Background = ""
	}
	return a
}

// normalizeStyleColors replaces missing or invalid colors and token attributes
// with defaults.
func NormalizeStyleColors(c StyleColors) StyleColors {
	d := DefaultStyleColors()
	fix := func(v *string, def string) {
		if !ValidHexColor(*v) {
			*v = def
		}
	}
	fix(&c.Keyword, d.Keyword)
	fix(&c.Comment, d.Comment)
	fix(&c.String, d.String)
	fix(&c.Number, d.Number)
	fix(&c.Function, d.Function)
	fix(&c.Type, d.Type)
	fix(&c.Operator, d.Operator)
	fix(&c.Tag, d.Tag)
	fix(&c.Attribute, d.Attribute)
	fix(&c.Constant, d.Constant)
	defaults := DefaultTokenStyleSettings()
	attrs := make(map[string]TokenStyleSettings, len(defaults))
	for k, v := range c.Attributes {
		if _, known := defaults[k]; !known {
			continue
		}
		attrs[k] = NormalizeTokenStyleSettings(v)
	}
	for k, def := range defaults {
		if _, ok := attrs[k]; !ok {
			attrs[k] = def
		}
	}
	c.Attributes = attrs
	return c
}

// validateStyleColors returns an error naming the first invalid color or token
// style attribute.
func ValidateStyleColors(c StyleColors) error {
	for _, f := range StyleColorFields(c) {
		if !ValidHexColor(f.Value) {
			return fmt.Errorf("%s: %q is not a color; use #RRGGBB or #RGB", f.Label, f.Value)
		}
	}
	for _, d := range StyleTokenDefs {
		attr, ok := c.Attributes[d.Key]
		if !ok {
			continue
		}
		if !ValidTokenFont(attr.Font) {
			return fmt.Errorf("%s: font family %q is invalid; use at most 64 characters and no control characters", d.Label, attr.Font)
		}
		if !ValidTokenSizeScale(attr.SizeScale) {
			return fmt.Errorf("%s: size scale %.2f is outside the allowed range 0.5 to 3.0", d.Label, attr.SizeScale)
		}
		if !ValidTokenBackground(attr.Background) {
			return fmt.Errorf("%s: background %q is not a color; use #RRGGBB, #RGB or leave empty for the default", d.Label, attr.Background)
		}
	}
	return nil
}

// customEditorTheme builds an editor theme with the custom token colors and
// attributes. Colors not listed keep the editor's light/dark theme defaults;
// token attributes follow the Style Configurator values (defaulting to the
// built-in token attributes when an entry is missing).
func CustomEditorTheme(c StyleColors) *editor.Theme {
	th := &editor.Theme{}
	set := func(k editor.TokenKind, hex string) {
		if col, ok := ParseHexColor(hex); ok {
			th.Tokens[k].Color = col
		}
	}
	set(editor.TokenKeyword, c.Keyword)
	set(editor.TokenComment, c.Comment)
	set(editor.TokenString, c.String)
	set(editor.TokenNumber, c.Number)
	set(editor.TokenFunction, c.Function)
	set(editor.TokenType, c.Type)
	set(editor.TokenOperator, c.Operator)
	set(editor.TokenTag, c.Tag)
	set(editor.TokenAttribute, c.Attribute)
	set(editor.TokenConstant, c.Constant)
	defaults := DefaultTokenStyleSettings()
	for _, d := range StyleTokenDefs {
		attr, ok := c.Attributes[d.Key]
		if !ok {
			attr = defaults[d.Key]
		}
		attr = NormalizeTokenStyleSettings(attr)
		ts := &th.Tokens[d.Kind]
		ts.Bold = attr.Bold
		ts.Italic = attr.Italic
		ts.Underline = attr.Underline
		ts.Font = attr.Font
		ts.SizeScale = float32(attr.SizeScale)
	}
	// Tokens outside the configurable ten keep the editor's default emphasis.
	th.Tokens[editor.TokenHeading].Bold = true
	th.Tokens[editor.TokenStrong].Bold = true
	th.Tokens[editor.TokenEmphasis].Italic = true
	return th
}
