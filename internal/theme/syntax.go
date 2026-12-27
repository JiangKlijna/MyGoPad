package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
)

// Syntax describes the syntax colors of a named theme. Empty fields are
// derived from the text, keyword, number and string colors so each theme only
// lists the colors that give it its character.
type Syntax struct {
	text, keyword, typ, function, variable, property, constant, number string
	str, escape, regexp, comment, operator, punctuation                string
	tag, attribute, meta, heading, link, code                          string
	inserted, deleted, invalid                                         string
}

// colors converts the spec to editor token colors, filling in the derived
// kinds.
func (p Syntax) colors() map[editor.TokenKind]s.Color {
	pick := func(v, fallback string) s.Color {
		if v == "" {
			v = fallback
		}
		return s.Hex(v)
	}
	return map[editor.TokenKind]s.Color{
		editor.TokenText:        pick(p.text, "#000000"),
		editor.TokenKeyword:     pick(p.keyword, p.text),
		editor.TokenType:        pick(p.typ, p.text),
		editor.TokenFunction:    pick(p.function, p.keyword),
		editor.TokenVariable:    pick(p.variable, p.text),
		editor.TokenProperty:    pick(p.property, p.text),
		editor.TokenConstant:    pick(p.constant, p.number),
		editor.TokenNumber:      pick(p.number, p.text),
		editor.TokenString:      pick(p.str, p.text),
		editor.TokenEscape:      pick(p.escape, p.str),
		editor.TokenRegexp:      pick(p.regexp, p.str),
		editor.TokenComment:     pick(p.comment, p.text),
		editor.TokenOperator:    pick(p.operator, p.keyword),
		editor.TokenPunctuation: pick(p.punctuation, p.text),
		editor.TokenTag:         pick(p.tag, p.keyword),
		editor.TokenAttribute:   pick(p.attribute, p.typ),
		editor.TokenMeta:        pick(p.meta, p.comment),
		editor.TokenHeading:     pick(p.heading, p.keyword),
		editor.TokenEmphasis:    pick(p.punctuation, p.text),
		editor.TokenStrong:      pick(p.punctuation, p.text),
		editor.TokenLink:        pick(p.link, p.function),
		editor.TokenCode:        pick(p.code, p.str),
		editor.TokenInserted:    pick(p.inserted, p.str),
		editor.TokenDeleted:     pick(p.deleted, p.text),
		editor.TokenInvalid:     pick(p.invalid, p.text),
	}
}

var (
	SyntaxVSCodeLight = Syntax{
		text: "#1f1f1f", keyword: "#0000ff", typ: "#267f99", function: "#795e26",
		variable: "#001080", property: "#001080", constant: "#0070c1", number: "#098658",
		str: "#a31515", escape: "#ee0000", regexp: "#811f3f", comment: "#008000",
		operator: "#1f1f1f", punctuation: "#1f1f1f", tag: "#800000", attribute: "#e50000",
		meta: "#0000ff", heading: "#800000", link: "#0451a5", code: "#a31515",
		inserted: "#098658", deleted: "#cd3131", invalid: "#cd3131",
	}.colors()

	SyntaxVSCodeDark = Syntax{
		text: "#d4d4d4", keyword: "#569cd6", typ: "#4ec9b0", function: "#dcdcaa",
		variable: "#9cdcfe", property: "#9cdcfe", constant: "#4fc1ff", number: "#b5cea8",
		str: "#ce9178", escape: "#d7ba7d", regexp: "#d16969", comment: "#6a9955",
		operator: "#d4d4d4", punctuation: "#d4d4d4", tag: "#569cd6", attribute: "#9cdcfe",
		meta: "#c586c0", heading: "#569cd6", link: "#3794ff", code: "#ce9178",
		inserted: "#b5cea8", deleted: "#f44747", invalid: "#f44747",
	}.colors()

	SyntaxEclipseLight = Syntax{
		text: "#000000", keyword: "#7f0055", typ: "#7f0055", function: "#7f0055",
		variable: "#000000", property: "#000000", constant: "#000000", number: "#000000",
		str: "#2a00ff", escape: "#2a00ff", regexp: "#2a00ff", comment: "#3f7f5f",
		operator: "#000000", punctuation: "#000000", tag: "#7f0055", attribute: "#7f0055",
		meta: "#7f9fbf", heading: "#7f0055", link: "#2a00ff", code: "#2a00ff",
		inserted: "#008000", deleted: "#ff0000", invalid: "#ff0000",
	}.colors()

	// Eclipse Dark keeps the Eclipse family's syntax identity in a dark
	// workbench: amber keywords, blue strings, olive comments and orange
	// numbers on charcoal slate.
	SyntaxEclipseDark = Syntax{
		text: "#d8dde3", keyword: "#d4a72c", typ: "#e5c07b", function: "#e5c07b",
		variable: "#d8dde3", property: "#9cdcfe", constant: "#c586c0", number: "#d19a66",
		str: "#4aa3df", escape: "#c586c0", regexp: "#4aa3df", comment: "#7f9f6a",
		operator: "#d8dde3", punctuation: "#d8dde3", tag: "#d4a72c", attribute: "#9cdcfe",
		meta: "#c586c0", heading: "#d4a72c", link: "#4aa3df", code: "#4aa3df",
		inserted: "#7ec699", deleted: "#e06c75", invalid: "#e06c75",
	}.colors()

	SyntaxIDEALight = Syntax{
		text: "#080808", keyword: "#0033b3", typ: "#00627a", function: "#00627a",
		variable: "#080808", property: "#871094", constant: "#871094", number: "#1750eb",
		str: "#067d17", escape: "#0033b3", regexp: "#067d17", comment: "#8c8c8c",
		operator: "#080808", punctuation: "#080808", tag: "#0033b3", attribute: "#174ad4",
		meta: "#9e880d", heading: "#0033b3", link: "#2470b3", code: "#067d17",
		inserted: "#067d17", deleted: "#d32f2f", invalid: "#d32f2f",
	}.colors()

	SyntaxDarcula = Syntax{
		text: "#a9b7c6", keyword: "#cc7832", typ: "#a9b7c6", function: "#ffc66d",
		variable: "#a9b7c6", property: "#9876aa", constant: "#9876aa", number: "#6897bb",
		str: "#6a8759", escape: "#cc7832", regexp: "#6a8759", comment: "#808080",
		operator: "#a9b7c6", punctuation: "#a9b7c6", tag: "#e8bf6a", attribute: "#bababa",
		meta: "#bbb529", heading: "#ffc66d", link: "#287bde", code: "#6a8759",
		inserted: "#6a8759", deleted: "#cc7832", invalid: "#bc3f3c",
	}.colors()

	SyntaxSolarizedLight = Syntax{
		text: "#586e75", keyword: "#859900", typ: "#b58900", function: "#268bd2",
		variable: "#268bd2", property: "#268bd2", constant: "#cb4b16", number: "#d33682",
		str: "#2aa198", escape: "#cb4b16", regexp: "#d33682", comment: "#6f8384",
		operator: "#859900", punctuation: "#586e75", tag: "#268bd2", attribute: "#b58900",
		meta: "#cb4b16", heading: "#cb4b16", link: "#268bd2", code: "#2aa198",
		inserted: "#859900", deleted: "#dc322f", invalid: "#dc322f",
	}.colors()

	SyntaxSolarizedDark = Syntax{
		text: "#839496", keyword: "#859900", typ: "#b58900", function: "#268bd2",
		variable: "#268bd2", property: "#268bd2", constant: "#cb4b16", number: "#d33682",
		str: "#2aa198", escape: "#cb4b16", regexp: "#d33682", comment: "#6f878c",
		operator: "#859900", punctuation: "#839496", tag: "#268bd2", attribute: "#b58900",
		meta: "#cb4b16", heading: "#cb4b16", link: "#268bd2", code: "#2aa198",
		inserted: "#859900", deleted: "#dc322f", invalid: "#dc322f",
	}.colors()
)
