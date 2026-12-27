package printstyle

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"
)

// Style is how one syntax token kind prints. Color and Background are
// 0xRRGGBB; a zero Background with HasBackground false means the paper's
// white background (no fill). HasBackground distinguishes an actual black
// background (0x000000) from no fill.
// Font overrides the editor family when non-empty, and SizeScale scales the
// editor point size when positive and not 1.
type Style struct {
	Color         uint32
	Background    uint32
	HasBackground bool
	Bold          bool
	Italic        bool
	Underline     bool
	Font          string
	SizeScale     float64
}

// StyleTable maps token kinds to their print style.
type StyleTable map[editor.TokenKind]Style

// PrintTokenKinds lists every editor token kind, in declaration order. The
// Windows print backend realizes a font for each kind (sharing identical
// fonts) and fills printMetrics.Styles from this list.
var PrintTokenKinds = []editor.TokenKind{
	editor.TokenText,
	editor.TokenKeyword,
	editor.TokenType,
	editor.TokenFunction,
	editor.TokenVariable,
	editor.TokenProperty,
	editor.TokenConstant,
	editor.TokenNumber,
	editor.TokenString,
	editor.TokenEscape,
	editor.TokenRegexp,
	editor.TokenComment,
	editor.TokenOperator,
	editor.TokenPunctuation,
	editor.TokenTag,
	editor.TokenAttribute,
	editor.TokenMeta,
	editor.TokenHeading,
	editor.TokenEmphasis,
	editor.TokenStrong,
	editor.TokenLink,
	editor.TokenCode,
	editor.TokenInserted,
	editor.TokenDeleted,
	editor.TokenInvalid,
}

func (t StyleTable) StyleFor(kind editor.TokenKind) Style {
	if st, ok := t[kind]; ok {
		return st
	}
	return Style{}
}

func StyleColorRGB(hex string) uint32 {
	c, ok := ParseHexColor(hex)
	if !ok {
		return 0
	}
	return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
}

// bowPadDefaultPrintStyles returns BowPad's Properties.ini [variables] default
// palette mapped onto MyGo's token kinds. Foregrounds, backgrounds (zero means
// white paper), weights and slants come from the classic BowPad variables:
// KEYWORDS 0000FF bold, COMMENT 008000, NUMBER FF8000, STRING 808080, TYPE WORD
// 8000FF, OPERATOR 000080 bold, TAG 0000FF, ATTRIBUTE FF0000, CONSTANT FF0000,
// REGEX FF0000 bold, PREPROCESSOR 804000, URL 0000FF, ILLEGAL 800000 italic.
func BowPadDefaultPrintStyles() StyleTable {
	return StyleTable{
		editor.TokenText:        {Color: 0x000000},
		editor.TokenKeyword:     {Color: 0x0000ff, Bold: true},
		editor.TokenType:        {Color: 0x8000ff},
		editor.TokenFunction:    {Color: 0xff00ff}, // DEFNAME
		editor.TokenVariable:    {Color: 0x000000},
		editor.TokenProperty:    {Color: 0x0000ff}, // IDENTIFIER
		editor.TokenConstant:    {Color: 0xff0000}, // CONSTANT
		editor.TokenNumber:      {Color: 0xff8000},
		editor.TokenString:      {Color: 0x808080},
		editor.TokenEscape:      {Color: 0x808080},
		editor.TokenRegexp:      {Color: 0xff0000, Bold: true},
		editor.TokenComment:     {Color: 0x008000},
		editor.TokenOperator:    {Color: 0x000080, Bold: true},
		editor.TokenPunctuation: {Color: 0x000000},
		editor.TokenTag:         {Color: 0x0000ff},
		editor.TokenAttribute:   {Color: 0xff0000},
		editor.TokenMeta:        {Color: 0x804000}, // PREPROCESSOR
		editor.TokenHeading:     {Color: 0x0000ff, Bold: true},
		editor.TokenEmphasis:    {Color: 0x000000, Italic: true},
		editor.TokenStrong:      {Color: 0x000000, Bold: true},
		editor.TokenLink:        {Color: 0x0000ff}, // URL
		editor.TokenCode:        {Color: 0x800000}, // VERBATIM
		editor.TokenInserted:    {Color: 0x008000},
		editor.TokenDeleted:     {Color: 0xff0000},
		editor.TokenInvalid:     {Color: 0x800000, Italic: true},
	}
}

// bowPadDarkRGB applies BowPad's darktheme.ini substitutions to a classic
// Properties.ini color.
func BowPadDarkRGB(rgb uint32) uint32 {
	switch rgb {
	case 0x000000:
		return 0xbbbbbb
	case 0xffffff:
		return 0x151515
	case 0x008000, 0x008080:
		return rgb
	case 0x0000ff:
		return 0x7070ff
	case 0xffff00:
		return 0x505000
	}
	return rgb
}

func RGBStyleColor(rgb uint32) s.Color {
	return s.RGB(uint8(rgb>>16), uint8(rgb>>8), uint8(rgb))
}

// bowPadAdaptiveColor returns a light/dark adaptive color for a BowPad
// Properties.ini RGB value, following darktheme.ini substitutions.
func BowPadAdaptiveColor(rgb uint32) s.Color {
	light := RGBStyleColor(rgb)
	dark := RGBStyleColor(BowPadDarkRGB(rgb))
	if light == dark {
		return light
	}
	return s.LightDark(light, dark)
}

// bowPadEditorTheme builds the default editor theme from BowPad's
// Properties.ini [variables] palette and weights (the same table as printing),
// adaptive to the window's light/dark appearance. Token backgrounds are not
// part of editor.Theme.TokenStyle; tokenBackgroundRanges supplies them to the
// editor as TextBackground ranges, matching print/preview. Chrome colors stay
// zero so they inherit from the current UI theme.
func BowPadEditorTheme() *editor.Theme {
	th := &editor.Theme{}
	styles := BowPadDefaultPrintStyles()
	for _, k := range PrintTokenKinds {
		st := styles.StyleFor(k)
		ts := &th.Tokens[k]
		ts.Color = BowPadAdaptiveColor(st.Color)
		ts.Bold = st.Bold
		ts.Italic = st.Italic
		ts.Underline = st.Underline
		ts.Font = st.Font
		ts.SizeScale = float32(st.SizeScale)
	}
	return th
}

// IsConfigurablePrintKind reports whether kind is one of the ten token kinds
// edited by the Style Configurator.
func IsConfigurablePrintKind(kind editor.TokenKind) bool {
	for _, d := range StyleTokenDefs {
		if d.Kind == kind {
			return true
		}
	}
	return false
}

// StylesForSettings returns the base print style table. By default it is
// BowPad's Properties.ini [variables] palette; Style Configurator colors,
// optional token backgrounds and per-token font attributes override the ten
// configurable kinds when custom styles are enabled. A non-empty Background
// fills the token span on paper and in the editor; an empty one leaves the
// default paper/editor background. Language-specific overrides are applied
// separately by applyPrintLanguageStyles.
func StylesForSettings(cfg Config) StyleTable {
	t := BowPadDefaultPrintStyles()
	if !cfg.CustomStyle {
		return t
	}
	c := NormalizeStyleColors(cfg.StyleColors)
	for _, d := range StyleTokenDefs {
		st := t[d.Kind]
		if p := StyleColorAt(&c, d.Key); p != nil {
			st.Color = StyleColorRGB(*p)
		}
		attr := c.Attributes[d.Key]
		st.Background = 0
		st.HasBackground = false
		if attr.Background != "" {
			st.Background = StyleColorRGB(attr.Background)
			st.HasBackground = true
		}
		st.Bold = attr.Bold
		st.Italic = attr.Italic
		st.Underline = attr.Underline
		st.Font = attr.Font
		st.SizeScale = attr.SizeScale
		t[d.Kind] = st
	}
	return t
}

// bowPadLanguageOverrides returns literal per-language styles transcribed from
// BowPad's Properties.ini lexer sections: Diff, JSON, Markdown, Python,
// Makefile, SQL, Perl, Erlang, Verilog, AutoHotkey, AsciiDoc, Txt2Tags, Rebol,
// Smalltalk, CSV, Log, PO, MPT Log, Forth, CSound, AviSynth, HEX Intel,
// HEX S-Record, HEX Tektronix, MetaPost, Modula, ECL, OCaml (CAML), Snippets,
// Errorlist and EscSeq (9 fg x 9 bg x 2 bold grid; backgrounds supplied per
// span/range). Lexers that only reference [variables] (including the niche
// rule-based languages) need no override because the default table already
// carries those variables.
func BowPadLanguageOverrides(langName string) StyleTable {
	switch strings.ToLower(strings.TrimSpace(langName)) {
	case "diff": // Properties.ini [SCLEX_DIFF]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},                                     // DEFAULT
			editor.TokenComment:  {Color: 0x008000},                                     // COMMENT $(COMMENT)
			editor.TokenLink:     {Color: 0x0000ff, Bold: true},                         // COMMAND 0000FF bold
			editor.TokenMeta:     {Color: 0x000080, Background: 0xffff80},               // HEADER 000080 on FFFF80
			editor.TokenKeyword:  {Color: 0xff0000},                                     // POSITION FF0000
			editor.TokenDeleted:  {Color: 0x000000, Background: 0xff8080},               // DELETED black on FF8080
			editor.TokenInserted: {Color: 0x000000, Background: 0x80ff80},               // ADDED black on 80FF80
			editor.TokenHeading:  {Color: 0x000000, Background: 0x808080},               // CHANGED black on 808080
			editor.TokenEscape:   {Color: 0x000000, Background: 0x80ff80, Italic: true}, // PATCHADD italic
			editor.TokenRegexp:   {Color: 0x000000, Background: 0xff8080, Italic: true}, // PATCHDELETE italic
			editor.TokenVariable: {Color: 0x000000, Background: 0x60ff60, Italic: true}, // REMOVEDPATCHADD italic
			editor.TokenInvalid:  {Color: 0x000000, Background: 0xff6060, Italic: true}, // REMOVEDPATCHDELETE italic
		}
	case "json": // Properties.ini [SCLEX_JSON]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},                       // DEFAULT
			editor.TokenNumber:   {Color: 0xff8000},                       // NUMBER
			editor.TokenString:   {Color: 0x800000},                       // STRING
			editor.TokenDeleted:  {Color: 0xffffff, Background: 0xff0000}, // STRINGEOL FFFFFF on FF0000
			editor.TokenProperty: {Color: 0x880ae8},                       // PROPERTYNAME
			editor.TokenEscape:   {Color: 0x0b982e},                       // ESCAPESEQUENCE
			editor.TokenComment:  {Color: 0x008000},                       // LINECOMMENT/BLOCKCOMMENT
			editor.TokenOperator: {Color: 0x18644a},                       // OPERATOR
			editor.TokenLink:     {Color: 0x0000ff},                       // URI $(URL)
			editor.TokenHeading:  {Color: 0xd137c1},                       // COMPACTIRI
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true},           // KEYWORD $(KEYWORDS)
			editor.TokenStrong:   {Color: 0x0000b0, Bold: true},           // LDKEYWORD $(KEYWORD2)
			editor.TokenInvalid:  {Color: 0x008080, Italic: true},         // ERROR $(ERROR)
		}
	case "markdown": // Properties.ini [SCLEX_MARKDOWN]
		return StyleTable{
			editor.TokenText:        {Color: 0x000000},                                                        // DEFAULT/LINE BEGIN
			editor.TokenStrong:      {Color: 0x445675, Bold: true},                                            // STRONG1/STRONG2 445675 bold
			editor.TokenEmphasis:    {Color: 0x653a39, Italic: true},                                          // EM1 653A39 italic
			editor.TokenVariable:    {Color: 0x386742, Italic: true},                                          // EM2 386742 italic
			editor.TokenHeading:     {Color: 0xe20700, Bold: true},                                            // HEADER1/HEADER2 E20700 bold
			editor.TokenFunction:    {Color: 0xa81d05, Bold: true},                                            // HEADER3 A81D05 bold
			editor.TokenMeta:        {Color: 0x871704, Bold: true},                                            // HEADER4-6/PRECHAR 871704 bold
			editor.TokenPunctuation: {Color: 0xe300ee},                                                        // ULIST/OLIST ITEM E300EE
			editor.TokenProperty:    {Color: 0x015f52},                                                        // BLOCKQUOTE 015F52
			editor.TokenInvalid:     {Color: 0x644a9b, Underline: true},                                       // STRIKEOUT 644A9B fontstyle 4 (underlined)
			editor.TokenConstant:    {Color: 0xff901e},                                                        // HRULE FF901E
			editor.TokenLink:        {Color: 0x0000ff, Bold: true},                                            // LINK $(INSTRUCTION) 0000FF bold
			editor.TokenCode:        {Color: 0x009f00},                                                        // CODE/CODE2 009F00
			editor.TokenTag:         {Color: 0x005f00},                                                        // CODEBK 005F00
			editor.TokenAttribute:   {Color: 0x000000, Background: 0xfff7e0, HasBackground: true},             // FRONT MARK black on FFF7E0
			editor.TokenString:      {Color: 0x000000, Background: 0xfff3d0, HasBackground: true},             // FRONT black on FFF3D0
			editor.TokenInserted:    {Color: 0x000000, Background: 0xfff3d0, HasBackground: true, Bold: true}, // FRONT KEY black bold on FFF3D0
		}
	case "python": // Properties.ini [SCLEX_PYTHON]
		return StyleTable{
			editor.TokenType:     {Color: 0x000000, Bold: true}, // CLASSNAME 000000 bold
			editor.TokenFunction: {Color: 0xff00ff},             // DEFNAME FF00FF
		}
	case "makefile": // Properties.ini [SCLEX_MAKEFILE]
		return StyleTable{
			// TARGET literals before ':' are TokenProperty in MyGo's Makefile lexer.
			editor.TokenProperty: {Color: 0xff0000},
			// makefileIdeolTokenizer marks a trailing identifier with TokenRegexp.
			editor.TokenRegexp: {Color: 0x000000, Background: 0xfff0f0}, // IDEOL 000000 on FFF0F0
		}
	case "sql": // Properties.ini [SCLEX_SQL]
		return StyleTable{
			// sqlPlusTokenizer remaps SQL*Plus command lines onto dedicated kinds.
			editor.TokenMeta:    {Color: 0x804000}, // SQLPLUS 804000
			editor.TokenLink:    {Color: 0x008000}, // SQLPLUS PROMPT 008000
			editor.TokenComment: {Color: 0x008000}, // SQLPLUS COMMENT $(COMMENT)
		}
	case "perl": // Properties.ini [SCLEX_PERL]
		return StyleTable{
			editor.TokenPunctuation: {Color: 0x804000}, // PUNCTUATION 804000
			editor.TokenEscape:      {Color: 0x808080}, // STRING VAR 808080
		}
	case "erlang": // Properties.ini [SCLEX_ERLANG]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},               // DEFAULT / UNKNOWN $(DEFAULT)
			editor.TokenComment:  {Color: 0x008000},               // COMMENT $(COMMENT)
			editor.TokenVariable: {Color: 0x000050, Italic: true}, // VARIABLE 000050 italic
			editor.TokenNumber:   {Color: 0xff8000},               // NUMBER $(NUMBER)
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true},   // KEYWORD $(KEYWORDS)
			editor.TokenString:   {Color: 0x808080},               // STRING/CHARACTER $(STRING/CHARACTER)
			editor.TokenOperator: {Color: 0x000080, Bold: true},   // OPERATOR $(OPERATOR)
			editor.TokenProperty: {Color: 0x0000b0, Bold: true},   // ATOM / ATOM QUOTED $(KEYWORD2)
			editor.TokenStrong:   {Color: 0x000000, Bold: true},   // FUNCTION NAME / MODULES / MODULES ATT $(CLASSNAME)
			editor.TokenMeta:     {Color: 0x804000},               // MACRO / PREPROC / MACRO QUOTED $(PREPROCESSOR)
			editor.TokenType:     {Color: 0x0000a0, Bold: true},   // RECORD / RECORD QUOTED / NODE NAME QUOTED $(KEYWORD3)
			editor.TokenConstant: {Color: 0x000090, Bold: true},   // NODE NAME $(KEYWORD4)
			editor.TokenFunction: {Color: 0x0000ff, Bold: true},   // BIFS 0000FF bold
		}
	case "lout": // Properties.ini [SCLEX_LOUT]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},             // DEFAULT $(DEFAULT)
			editor.TokenComment:  {Color: 0x008000},             // COMMENT $(COMMENT)
			editor.TokenNumber:   {Color: 0xff8000},             // NUMBER $(NUMBER)
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true}, // WORD $(KEYWORDS)
			editor.TokenFunction: {Color: 0x0000b0, Bold: true}, // WORD2 $(KEYWORD2)
			editor.TokenType:     {Color: 0x0000a0, Bold: true}, // WORD3 $(KEYWORD3)
			editor.TokenConstant: {Color: 0x000090, Bold: true}, // WORD4 $(KEYWORD4)
			editor.TokenString:   {Color: 0x808080},             // STRING $(STRING)
			editor.TokenOperator: {Color: 0x000080, Bold: true}, // OPERATOR $(OPERATOR)
			editor.TokenProperty: {Color: 0x0000ff},             // IDENTIFIER $(IDENTIFIER)
			editor.TokenEmphasis: {Color: 0xc08080},             // STRING EOL $(STRING EOL)
		}
	case "asn.1": // Properties.ini [SCLEX_ASN1]
		return StyleTable{
			editor.TokenText:      {Color: 0x000000},             // DEFAULT $(DEFAULT)
			editor.TokenComment:   {Color: 0x008000},             // COMMENT $(COMMENT)
			editor.TokenProperty:  {Color: 0x0000ff},             // IDENTIFIER $(IDENTIFIER)
			editor.TokenString:    {Color: 0x808080},             // STRING $(STRING)
			editor.TokenConstant:  {Color: 0xff0000},             // OID $(CONSTANT)
			editor.TokenNumber:    {Color: 0xff8000},             // SCALAR $(SCALAR)
			editor.TokenKeyword:   {Color: 0x0000ff, Bold: true}, // KEYWORD $(KEYWORDS)
			editor.TokenAttribute: {Color: 0xff0000},             // ATTRIBUTE $(ATTRIBUTE)
			editor.TokenType:      {Color: 0x8000ff},             // DESCRIPTOR/TYPE $(TYPE WORD)
			editor.TokenOperator:  {Color: 0x000080, Bold: true}, // OPERATOR $(OPERATOR)
		}
	case "kix": // Properties.ini [SCLEX_KIX]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},               // DEFAULT $(DEFAULT)
			editor.TokenComment:  {Color: 0x008000},               // COMMENT/COMMENT STREAM $(COMMENT)
			editor.TokenString:   {Color: 0x808080},               // STRING1/STRING2 $(STRING)
			editor.TokenNumber:   {Color: 0xff8000},               // NUMBER $(NUMBER)
			editor.TokenVariable: {Color: 0x000050, Italic: true}, // VAR $(VARIABLE) 000050 italic
			editor.TokenMeta:     {Color: 0x804000},               // MACRO $(PREPROCESSOR)
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true},   // KEYWORD $(KEYWORDS)
			editor.TokenFunction: {Color: 0x0000ff, Bold: true},   // FUNCTIONS $(KEYWORDS)
			editor.TokenOperator: {Color: 0x000080, Bold: true},   // OPERATOR $(OPERATOR)
			editor.TokenType:     {Color: 0x0000b0, Bold: true},   // IDENTIFIER $(KEYWORD2)
		}
	case "spice": // Properties.ini [SCLEX_SPICE]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},             // DEFAULT $(DEFAULT)
			editor.TokenProperty: {Color: 0x0000ff},             // IDENTIFIER $(IDENTIFIER)
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true}, // KEYWORD $(KEYWORDS)
			editor.TokenFunction: {Color: 0x0000b0, Bold: true}, // KEYWORD2 $(KEYWORD2)
			editor.TokenType:     {Color: 0x0000a0, Bold: true}, // KEYWORD3 $(KEYWORD3)
			editor.TokenNumber:   {Color: 0xff8000},             // NUMBER $(NUMBER)
			editor.TokenOperator: {Color: 0x000080, Bold: true}, // DELIMITER $(DELIMITER)
			editor.TokenConstant: {Color: 0xff8000},             // VALUE $(VALUE)
			editor.TokenComment:  {Color: 0x008000},             // COMMENT LINE $(COMMENT LINE)
		}
	case "tcl": // Properties.ini [SCLEX_TCL]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},             // DEFAULT / EXPAND $(EXPAND)
			editor.TokenComment:  {Color: 0x008000},             // COMMENT / COMMENT LINE / COMMENT BOX / BLOCK COMMENT
			editor.TokenNumber:   {Color: 0xff8000},             // NUMBER $(NUMBER)
			editor.TokenString:   {Color: 0x808080},             // WORD IN QUOTE / IN QUOTE / SUBSTITUTION / SUB BRACE
			editor.TokenOperator: {Color: 0x000080, Bold: true}, // OPERATOR $(OPERATOR)
			editor.TokenProperty: {Color: 0x0000ff},             // IDENTIFIER $(IDENTIFIER)
			editor.TokenMeta:     {Color: 0x804000},             // MODIFIER $(MODIFIER)
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true}, // WORD $(KEYWORDS)
			editor.TokenFunction: {Color: 0x0000b0, Bold: true}, // WORD2 $(KEYWORD2)
			editor.TokenType:     {Color: 0x0000a0, Bold: true}, // WORD3 $(KEYWORD3)
			editor.TokenConstant: {Color: 0x000090, Bold: true}, // WORD4-8 $(KEYWORD4)
		}
	case "verilog": // Properties.ini [SCLEX_VERILOG]
		return StyleTable{
			// verilogDirectionTokenizer maps input/output/inout onto kinds the
			// Verilog rules never emit; see languages_extra.go.
			editor.TokenLink:     {Color: 0x005000, Bold: true}, // INPUT 005000 bold
			editor.TokenCode:     {Color: 0x000050, Bold: true}, // OUTPUT 000050 bold
			editor.TokenInserted: {Color: 0x005050, Bold: true}, // INOUT 005050 bold
			editor.TokenProperty: {Color: 0x500000, Bold: true}, // PORT CONNECT 500000 bold
		}
	case "autohotkey": // Properties.ini [SCLEX_AHK]
		return StyleTable{
			editor.TokenComment:  {Color: 0x008000},
			editor.TokenEscape:   {Color: 0xff8000}, // Escape $(NUMBER)
			editor.TokenOperator: {Color: 0x7f200f}, // SyntaxOperator
			editor.TokenRegexp:   {Color: 0xff4f00}, // ExpressionOperator
			editor.TokenString:   {Color: 0x747474},
			editor.TokenNumber:   {Color: 0x416cad},
			editor.TokenVariable: {Color: 0xcf2f0f},                                     // Identifier
			editor.TokenProperty: {Color: 0xcf2f0f, Background: 0xe4ffe4},               // VariableDereferencing
			editor.TokenHeading:  {Color: 0x000000, Background: 0xffffa1},               // Label
			editor.TokenKeyword:  {Color: 0x880088, Bold: true},                         // FlowOfControl
			editor.TokenFunction: {Color: 0x0036d9},                                     // Command
			editor.TokenType:     {Color: 0x0f707f, Italic: true},                       // Function
			editor.TokenMeta:     {Color: 0xf04020, Italic: true},                       // Directive
			editor.TokenInserted: {Color: 0xff00ff, Bold: true},                         // KeysButtons
			editor.TokenCode:     {Color: 0xcf00cf, Italic: true, Background: 0xf9f9ff}, // BuiltInVariables
			editor.TokenLink:     {Color: 0xbd8e00, Italic: true},                       // Special
			editor.TokenStrong:   {Color: 0xcf00cf, Italic: true, Background: 0xf9f9ff}, // VariableKeyword
			editor.TokenInvalid:  {Color: 0x008080, Italic: true},                       // Error
		}
	case "asciidoc": // Properties.ini [SCLEX_ASCIIDOC]
		return StyleTable{
			editor.TokenHeading:     {Color: 0xe20700, Bold: true},   // HEADER1/2
			editor.TokenInserted:    {Color: 0xa81d05, Bold: true},   // HEADER3
			editor.TokenDeleted:     {Color: 0x871704, Bold: true},   // HEADER4-6
			editor.TokenStrong:      {Color: 0x445675, Bold: true},   // STRONG
			editor.TokenEmphasis:    {Color: 0x653a39, Italic: true}, // EM1
			editor.TokenVariable:    {Color: 0x386742, Italic: true}, // EM2
			editor.TokenPunctuation: {Color: 0xe300ee},               // ULIST/OLIST
			editor.TokenProperty:    {Color: 0x015f52},               // BLOCKQUOTE
			editor.TokenLink:        {Color: 0x0000ff, Bold: true},   // LINK/INSTRUCTION
			editor.TokenCode:        {Color: 0x005f00},               // CODEBK
			editor.TokenEscape:      {Color: 0x009f00},               // PASSBK
			editor.TokenComment:     {Color: 0x008000},
			editor.TokenString:      {Color: 0x808080}, // LITERAL
			editor.TokenAttribute:   {Color: 0xff0000}, // ATTRIB/ATTRIBVAL
			editor.TokenMeta:        {Color: 0x804000}, // MACRO
		}
	case "txt2tags": // Properties.ini [SCLEX_TXT2TAGS]
		return StyleTable{
			editor.TokenHeading:     {Color: 0xe20700, Bold: true},   // HEADER1/2
			editor.TokenInserted:    {Color: 0xa81d05, Bold: true},   // HEADER3
			editor.TokenDeleted:     {Color: 0x871704, Bold: true},   // HEADER4-6
			editor.TokenStrong:      {Color: 0x445675, Bold: true},   // STRONG
			editor.TokenEmphasis:    {Color: 0x653a39, Italic: true}, // EM
			editor.TokenVariable:    {Color: 0x644a9b},               // STRIKEOUT
			editor.TokenProperty:    {Color: 0xff901e},               // HRULE
			editor.TokenPunctuation: {Color: 0xe300ee},               // ULIST/QLIST
			editor.TokenLink:        {Color: 0x0000ff, Bold: true},   // LINK
			editor.TokenCode:        {Color: 0x009f00},               // CODE/CODE2
			editor.TokenRegexp:      {Color: 0x005f00},               // CODEBK
			editor.TokenComment:     {Color: 0x008000},
			editor.TokenMeta:        {Color: 0x804000}, // PREPROC
			editor.TokenEscape:      {Color: 0xc05600}, // POSTPROC
		}
	case "rebol": // Properties.ini [SCLEX_REBOL]
		return StyleTable{
			editor.TokenComment:  {Color: 0x008000},
			editor.TokenOperator: {Color: 0x000080, Bold: true},
			editor.TokenString:   {Color: 0x808080},
			editor.TokenNumber:   {Color: 0xff8000},
			editor.TokenVariable: {Color: 0x005090},             // PAIR
			editor.TokenProperty: {Color: 0x005090},             // TUPLE
			editor.TokenEscape:   {Color: 0xc000c0},             // BINARY
			editor.TokenRegexp:   {Color: 0x003070},             // MONEY
			editor.TokenMeta:     {Color: 0x800000},             // ISSUE
			editor.TokenTag:      {Color: 0x0000ff},             // TAG
			editor.TokenLink:     {Color: 0x0000ff},             // IDENTIFIER/FILE/EMAIL/URL
			editor.TokenStrong:   {Color: 0x00ff00},             // DATE/TIME
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true}, // WORD $(KEYWORDS)
			editor.TokenType:     {Color: 0x0000a0, Bold: true}, // WORD3 $(KEYWORD3)
			editor.TokenFunction: {Color: 0x0000b0, Bold: true}, // WORD2 $(KEYWORD2)
			editor.TokenConstant: {Color: 0x000090, Bold: true}, // WORD4..8 $(KEYWORD4)
		}
	case "smalltalk": // Properties.ini [SCLEX_SMALLTALK]
		return StyleTable{
			editor.TokenString:      {Color: 0x808080},
			editor.TokenNumber:      {Color: 0xff8000},
			editor.TokenComment:     {Color: 0x008000},
			editor.TokenKeyword:     {Color: 0x0000ff, Bold: true}, // SYMBOL $(KEYWORDS)
			editor.TokenOperator:    {Color: 0x000080, Bold: true}, // BINARY $(OPERATOR)
			editor.TokenFunction:    {Color: 0x0000b0, Bold: true}, // BOOL $(KEYWORD2)
			editor.TokenType:        {Color: 0x0000a0, Bold: true}, // SELF $(KEYWORD3)
			editor.TokenConstant:    {Color: 0x000090, Bold: true}, // SUPER/NIL $(KEYWORD4)
			editor.TokenVariable:    {Color: 0x000000, Bold: true}, // GLOBAL
			editor.TokenLink:        {Color: 0x008000},             // KWSEND
			editor.TokenStrong:      {Color: 0x000000, Bold: true}, // RETURN/ASSIGN
			editor.TokenCode:        {Color: 0x800000},             // SPECIAL $(SPECIAL)
			editor.TokenEscape:      {Color: 0x808080},             // CHARACTER $(CHARACTER)
			editor.TokenProperty:    {Color: 0x0000ff},             // SPEC SEL $(TAG)
			editor.TokenPunctuation: {Color: 0x000000},
		}
	case "ini": // Properties.ini [SCLEX_PROPERTIES] / LexProps
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},             // DEFAULT
			editor.TokenComment:  {Color: 0x008000},             // COMMENT $(COMMENT)
			editor.TokenHeading:  {Color: 0xff8000},             // SECTION $(SECTION)
			editor.TokenStrong:   {Color: 0x800000, Bold: true}, // ASSIGNEMENT $(ASSIGNEMENT)
			editor.TokenMeta:     {Color: 0x804000},             // DEFVAL $(DEFVAL)
			editor.TokenProperty: {Color: 0x000090, Bold: true}, // KEY $(KEYWORD4)
		}
	case "csv": // Properties.ini [SCLEX_CSV]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000}, // DELIMITER $(DEFAULT)
			editor.TokenVariable: {Color: 0x800000}, // Col0
			editor.TokenProperty: {Color: 0x008000}, // Col1
			editor.TokenEscape:   {Color: 0xb04a00}, // Col2
			editor.TokenRegexp:   {Color: 0x808000}, // Col3
			editor.TokenMeta:     {Color: 0x008080}, // Col4
			editor.TokenHeading:  {Color: 0x5a00a0}, // Col5
			editor.TokenEmphasis: {Color: 0xa000a0}, // Col6
			editor.TokenStrong:   {Color: 0x0040c0}, // Col7
			editor.TokenLink:     {Color: 0xa00040}, // Col8
			editor.TokenCode:     {Color: 0x404040}, // Col9
		}
	case "log": // Properties.ini [SCLEX_LOG]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},                       // INFODEFAULT
			editor.TokenComment:  {Color: 0x808080},                       // INFOBLOCK
			editor.TokenString:   {Color: 0xff8000},                       // INFOSTRING
			editor.TokenNumber:   {Color: 0x000080},                       // INFONUMBER
			editor.TokenMeta:     {Color: 0x008030},                       // INFODATE
			editor.TokenInserted: {Color: 0x000000, Background: 0xffffc0}, // WARNDEFAULT
			editor.TokenEmphasis: {Color: 0x808080, Background: 0xffffc0}, // WARNBLOCK
			editor.TokenStrong:   {Color: 0xff8000, Background: 0xffffc0}, // WARNSTRING
			editor.TokenLink:     {Color: 0x000080, Background: 0xffffc0}, // WARNNUMBER
			editor.TokenCode:     {Color: 0x008030, Background: 0xffffc0}, // WARNDATE
			editor.TokenVariable: {Color: 0x000000, Background: 0xffc0c0}, // ERRORDEFAULT
			editor.TokenProperty: {Color: 0x808080, Background: 0xffc0c0}, // ERRORBLOCK
			editor.TokenEscape:   {Color: 0xff8000, Background: 0xffc0c0}, // ERRORSTRING
			editor.TokenRegexp:   {Color: 0x000080, Background: 0xffc0c0}, // ERRORNUMBER
			editor.TokenHeading:  {Color: 0x008030, Background: 0xffc0c0}, // ERRORDATE
		}
	case "po": // Properties.ini [SCLEX_PO]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},               // DEFAULT
			editor.TokenComment:  {Color: 0x008000},               // COMMENT
			editor.TokenKeyword:  {Color: 0x000080, Bold: true},   // MSGID
			editor.TokenFunction: {Color: 0x000040, Bold: true},   // MSGSTR
			editor.TokenType:     {Color: 0x800000, Bold: true},   // MSGCTXT
			editor.TokenVariable: {Color: 0x000080},               // MSGID TEXT
			editor.TokenEscape:   {Color: 0x000040},               // MSGSTR TEXT
			editor.TokenProperty: {Color: 0x800000},               // MSGCTXT TEXT
			editor.TokenStrong:   {Color: 0x008000, Bold: true},   // FUZZY
			editor.TokenString:   {Color: 0x808080},               // REFERENCE $(STRING)
			editor.TokenMeta:     {Color: 0x804000},               // FLAGS $(PREPROCESSOR)
			editor.TokenDeleted:  {Color: 0x808000},               // MSGSTR TEXT EOL
			editor.TokenInvalid:  {Color: 0x008080, Italic: true}, // ERROR $(ERROR)
		}
	case "mpt log": // Properties.ini [SCLEX_LOT]
		return StyleTable{
			editor.TokenMeta:     {Color: 0xff8000},                                   // HEADER $(SECTION)
			editor.TokenInserted: {Color: 0x000000, Background: 0xffff00},             // BREAK black on FFFF00
			editor.TokenCode:     {Color: 0xffffff, Background: 0x0000ff, Bold: true}, // SET white on 0000FF bold
			editor.TokenLink:     {Color: 0x00ff00},                                   // PASS 00FF00
			editor.TokenInvalid:  {Color: 0x008080, Italic: true},                     // FAIL/ABORT $(ERROR)
		}
	case "forth": // Properties.ini [SCLEX_FORTH]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000}, // DEFAULT $(DEFAULT)
			editor.TokenComment:  {Color: 0x008000},
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true}, // IDENTIFIER/KEYWORD $(KEYWORDS)
			editor.TokenMeta:     {Color: 0x800000},             // CONTROL $(SPECIAL)
			editor.TokenFunction: {Color: 0x0000b0, Bold: true}, // DEFWORD $(KEYWORD2)
			editor.TokenType:     {Color: 0x0000a0, Bold: true}, // PREWORD1 $(KEYWORD3)
			editor.TokenVariable: {Color: 0x000090, Bold: true}, // PREWORD2 $(KEYWORD4)
			editor.TokenNumber:   {Color: 0xff8000},
			editor.TokenString:   {Color: 0x808080},
			editor.TokenEscape:   {Color: 0x0000cc}, // LOCALE 0000CC
		}
	case "csound": // Properties.ini [SCLEX_CSOUND]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000}, // DEFAULT $(DEFAULT)
			editor.TokenComment:  {Color: 0x008000},
			editor.TokenNumber:   {Color: 0xff8000},
			editor.TokenOperator: {Color: 0x000080, Bold: true},
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true}, // INSTRUCTION/OPCODE
			editor.TokenLink:     {Color: 0x0000ff},             // IDENTIFIER
			editor.TokenMeta:     {Color: 0xcc2200},             // HEADERSTMT
			editor.TokenType:     {Color: 0x0000a0, Bold: true}, // USERKEYWORD $(KEYWORD3)
			editor.TokenEscape:   {Color: 0x000050},             // PARAMETER
			editor.TokenProperty: {Color: 0x660099},             // ARATE/KRATE/IRATE VAR
			editor.TokenStrong:   {Color: 0x000000, Bold: true}, // GLOBAL VAR
			editor.TokenString:   {Color: 0x808080},
			editor.TokenEmphasis: {Color: 0xc08080}, // STRING EOL
		}
	case "avisynth": // Properties.ini [SCLEX_AVS]
		return StyleTable{
			editor.TokenComment:  {Color: 0x008000},
			editor.TokenNumber:   {Color: 0xff8000},
			editor.TokenOperator: {Color: 0x000080, Bold: true},
			editor.TokenString:   {Color: 0x808080},
			editor.TokenKeyword:  {Color: 0x0000b0, Bold: true}, // KEYWORD $(KEYWORD2)
			editor.TokenType:     {Color: 0x0080c0, Bold: true}, // PLUGIN
			editor.TokenFunction: {Color: 0x000080, Bold: true}, // FILTER
			editor.TokenInserted: {Color: 0x0000a0, Bold: true}, // FUNCTION $(KEYWORD3)
			editor.TokenProperty: {Color: 0x000080},             // CLIPPROP
			editor.TokenStrong:   {Color: 0x000090, Bold: true}, // USERDEFINE $(KEYWORD4)
			editor.TokenVariable: {Color: 0x0000ff, Bold: true}, // IDENTIFIER $(KEYWORDS)
		}
	case "metapost": // Properties.ini [SCLEX_METAPOST]
		return StyleTable{
			editor.TokenComment:  {Color: 0x008000},
			editor.TokenNumber:   {Color: 0xff8000},
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true},   // COMMAND $(KEYWORDS)
			editor.TokenString:   {Color: 0x808080},               // TEXT $(STRING)
			editor.TokenVariable: {Color: 0x000080, Bold: true},   // SYMBOL $(SYMBOLS)
			editor.TokenProperty: {Color: 0x800000},               // GROUP 800000
			editor.TokenMeta:     {Color: 0x008080},               // SPECIAL 008080
			editor.TokenEmphasis: {Color: 0x008000, Italic: true}, // EXTRA 008000 italic
		}
	case "modula": // Properties.ini [SCLEX_MODULA]
		return StyleTable{
			editor.TokenComment:  {Color: 0x008000},             // COMMENT $(COMMENT)
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true}, // KEYWORD $(KEYWORDS)
			editor.TokenNumber:   {Color: 0xff8000},
			editor.TokenOperator: {Color: 0x000080, Bold: true},
			editor.TokenString:   {Color: 0x808080},
			editor.TokenInvalid:  {Color: 0x808080, Italic: true}, // BADSTR 808080 italic
			editor.TokenVariable: {Color: 0x000000},               // identifiers/default
		}
	case "ecl": // Properties.ini [SCLEX_ECL]
		return StyleTable{
			editor.TokenComment:  {Color: 0x008000},
			editor.TokenNumber:   {Color: 0xff8000},
			editor.TokenString:   {Color: 0x808080},
			editor.TokenKeyword:  {Color: 0x0000ff, Bold: true}, // WORD0 $(KEYWORDS)
			editor.TokenFunction: {Color: 0x0000b0, Bold: true}, // WORD2 $(KEYWORD2)
			editor.TokenType:     {Color: 0x0000a0, Bold: true}, // WORD3 $(KEYWORD3)
			editor.TokenConstant: {Color: 0x000090, Bold: true}, // WORD4 $(KEYWORD4)
			editor.TokenOperator: {Color: 0x000080, Bold: true},
			editor.TokenLink:     {Color: 0x0000ff},                       // IDENTIFIER $(IDENTIFIER)
			editor.TokenMeta:     {Color: 0x804000},                       // PREPROCESSOR 804000
			editor.TokenRegexp:   {Color: 0xff0000, Italic: true},         // UUID FF0000 italic
			editor.TokenTag:      {Color: 0xff0000, Bold: true},           // REGEX $(REGEX)
			editor.TokenEmphasis: {Color: 0xc08080},                       // STRING EOL C08080
			editor.TokenCode:     {Color: 0x800000},                       // VERBATIM $(VERBATIM)
			editor.TokenInserted: {Color: 0x000000, Background: 0x80ff80}, // ADDED
			editor.TokenDeleted:  {Color: 0x000000, Background: 0xff8080}, // DELETED
			editor.TokenHeading:  {Color: 0x000000, Background: 0x808080}, // CHANGED
			editor.TokenProperty: {Color: 0x000000, Background: 0x808080}, // MOVED
		}
	case "hex intel", "hex s-record", "hex tektronix": // Properties.ini [SCLEX_IHEX]/[SCLEX_SREC]/[SCLEX_TEHEX]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},
			editor.TokenProperty: {Color: 0x808000},               // BYTECOUNT
			editor.TokenMeta:     {Color: 0x800000},               // RECTYPE
			editor.TokenRegexp:   {Color: 0x800000, Italic: true}, // RECTYPE UNKNOWN
			editor.TokenEscape:   {Color: 0x8000ff},               // NOADDRESS/RECCOUNT
			editor.TokenLink:     {Color: 0x0080ff},               // DATAADDRESS/STARTADDRESS/EXTENDEDADDRESS
			editor.TokenStrong:   {Color: 0x000000, Bold: true},   // DATA ODD/EVEN
			editor.TokenCode:     {Color: 0x00c000},               // CHECKSUM
			editor.TokenEmphasis: {Color: 0x0080ff, Italic: true}, // GARBAGE/ADDRESS UNKNOWN
		}
	case "ocaml": // Properties.ini [SCLEX_CAML]
		return StyleTable{
			editor.TokenHeading: {Color: 0xc0c0c0},                       // LINENUM C0C0C0
			editor.TokenStrong:  {Color: 0x000000, Background: 0xe0e0e0}, // WHITE 000000 on E0E0E0
		}
	case "snippets": // Properties.ini [SCLEX_SNIPPETS]
		return StyleTable{
			editor.TokenText:     {Color: 0x000000},
			editor.TokenMeta:     {Color: 0xff8000}, // CARETSTART/CARETEND FF8000
			editor.TokenLink:     {Color: 0x000080}, // MARK 000080
			editor.TokenVariable: {Color: 0x008000}, // MARKNUMBER 008000
			editor.TokenProperty: {Color: 0x800000}, // MARK0 800000
		}
	case "errorlist": // Properties.ini [SCLEX_ERRORLIST]
		return StyleTable{
			editor.TokenText:        {Color: 0x000000}, // DEFAULT / ES BLACK 000000
			editor.TokenMeta:        {Color: 0x800080}, // GCC/GCC INCLUDED FROM 800080
			editor.TokenProperty:    {Color: 0xff0000}, // PYTHON/PERL/NET/LUA/PHP/ELF/IFC/... FF0000
			editor.TokenStrong:      {Color: 0x808000}, // MS 808000
			editor.TokenLink:        {Color: 0x0000ff}, // CMD/CTAG 0000FF
			editor.TokenHeading:     {Color: 0xb06000}, // BORLAND B06000
			editor.TokenCode:        {Color: 0xff8000}, // VALUE FF8000
			editor.TokenVariable:    {Color: 0x008000}, // DIFF CHANGED 008000 / ES GREEN
			editor.TokenEscape:      {Color: 0x000080}, // DIFF ADDITION 000080 / ES BLUE
			editor.TokenRegexp:      {Color: 0x008080}, // DIFF DELETION 008080
			editor.TokenEmphasis:    {Color: 0x800000}, // DIFF MESSAGE 800000 / ES RED
			editor.TokenString:      {Color: 0x808080}, // ESCSEQ $(STRING) 808080 / ES GRAY
			editor.TokenDeleted:     {Color: 0xa52a2a}, // ES BROWN A52A2A
			editor.TokenPunctuation: {Color: 0xff00ff}, // ES MAGENTA FF00FF
			editor.TokenInserted:    {Color: 0x00ffff}, // ES CYAN 00FFFF
			editor.TokenInvalid:     {Color: 0x505050}, // ES DARK GRAY 505050
			editor.TokenKeyword:     {Color: 0xa00000}, // ES BRIGHT RED A00000
			editor.TokenComment:     {Color: 0x00a000}, // ES BRIGHT GREEN 00A000
			editor.TokenNumber:      {Color: 0xffff00}, // ES YELLOW FFFF00
			editor.TokenFunction:    {Color: 0x0000a0}, // ES BRIGHT BLUE 0000A0
			editor.TokenType:        {Color: 0xff80ff}, // ES BRIGHT MAGENTA FF80FF
			editor.TokenTag:         {Color: 0x80ffff}, // ES BRIGHT CYAN 80FFFF
			editor.TokenAttribute:   {Color: 0xffffff}, // ES WHITE FFFFFF
		}
	case "escseq": // Properties.ini [SCLEX_ESCSEQ] 9 fg x 9 bg x 2 bold grid
		// Backgrounds are supplied per segment/span by the EscSeq tokenizer's
		// ANSI state (editor TextBackgrounds, printSpan.HasBackground).
		return StyleTable{
			// Normal foregrounds (DEFAULT + BLACK..WHITE).
			editor.TokenText:        {Color: 0x000000}, // DEFAULT
			editor.TokenVariable:    {Color: 0x000000}, // BLACK
			editor.TokenProperty:    {Color: 0xff0000}, // RED
			editor.TokenEscape:      {Color: 0x00ff00}, // GREEN
			editor.TokenRegexp:      {Color: 0xffff00}, // YELLOW
			editor.TokenMeta:        {Color: 0x0000ff}, // BLUE
			editor.TokenPunctuation: {Color: 0xff00ff}, // MAGENTA
			editor.TokenCode:        {Color: 0x00ffff}, // CYAN
			editor.TokenHeading:     {Color: 0xffffff}, // WHITE
			// Bold foregrounds (BOLD DEFAULT + BOLD BLACK..WHITE).
			editor.TokenKeyword:   {Color: 0x000000, Bold: true}, // BOLD DEFAULT
			editor.TokenFunction:  {Color: 0x000000, Bold: true}, // BOLD BLACK
			editor.TokenType:      {Color: 0xff0000, Bold: true}, // BOLD RED
			editor.TokenConstant:  {Color: 0x00ff00, Bold: true}, // BOLD GREEN
			editor.TokenOperator:  {Color: 0xffff00, Bold: true}, // BOLD YELLOW
			editor.TokenTag:       {Color: 0x0000ff, Bold: true}, // BOLD BLUE
			editor.TokenAttribute: {Color: 0xff00ff, Bold: true}, // BOLD MAGENTA
			editor.TokenEmphasis:  {Color: 0x00ffff, Bold: true}, // BOLD CYAN
			editor.TokenStrong:    {Color: 0xffffff, Bold: true}, // BOLD WHITE
		}
	}
	return nil
}

// applyPrintBaseFontStyle overlays the editor base font's bold/italic onto
// every token style, mirroring BowPad's StyleClearAll from STYLE_DEFAULT
// (which copies FontBold/FontItalic to all styles) before lexer styles are
// applied. Lexer styles only ever set bold/italic true in BowPad, so a bold or
// italic base makes every token style bold/italic respectively.
func ApplyPrintBaseFontStyle(styles StyleTable, bold, italic bool) StyleTable {
	if !bold && !italic {
		return styles
	}
	out := make(StyleTable, len(styles))
	for k, v := range styles {
		if bold {
			v.Bold = true
		}
		if italic {
			v.Italic = true
		}
		out[k] = v
	}
	return out
}

// applyPrintLanguageStyles returns a copy of styles with BowPad's literal
// per-language lexer styles merged in. When custom styles are enabled, the ten
// user-configurable token kinds keep the user's custom colors and attributes;
// non-configurable kinds (for example Diff Inserted/Deleted background colors
// or Markdown heading/strong/emphasis) still receive the language overrides.
func ApplyPrintLanguageStyles(styles StyleTable, lang *editor.Language, custom bool) StyleTable {
	if lang == nil {
		return styles
	}
	overrides := BowPadLanguageOverrides(lang.Name)
	if len(overrides) == 0 {
		return styles
	}
	out := make(StyleTable, len(styles)+len(overrides))
	for k, v := range styles {
		out[k] = v
	}
	for k, v := range overrides {
		if custom && IsConfigurablePrintKind(k) && !strings.EqualFold(lang.Name, "EscSeq") {
			continue
		}
		out[k] = v
	}
	return out
}

// applyLanguageThemeOverrides merges BowPad's literal per-language lexer
// styles into an editor theme, matching the print/preview style layer. With
// custom styles enabled, configurable token kinds keep the user's style; other
// kinds (Diff inserted/deleted colors, Markdown heading/strong/emphasis, etc.)
// still receive the language override.
func ApplyLanguageThemeOverrides(th *editor.Theme, lang *editor.Language, custom bool) {
	if th == nil || lang == nil {
		return
	}
	for kind, st := range BowPadLanguageOverrides(lang.Name) {
		if custom && IsConfigurablePrintKind(kind) && !strings.EqualFold(lang.Name, "EscSeq") {
			continue
		}
		ts := &th.Tokens[kind]
		ts.Color = BowPadAdaptiveColor(st.Color)
		ts.Bold = st.Bold
		ts.Italic = st.Italic
		ts.Underline = st.Underline
		ts.Font = st.Font
		ts.SizeScale = float32(st.SizeScale)
	}
}

// bowPadEditorThemeFor returns the editor theme for a document: BowPad's
// default palette or the user's custom style, or the syntax colors of the
// selected theme family variant (Light, Dark or adaptive LightDark pairs for
// Follow System), plus the document language's literal BowPad lexer overrides.
// Editor chrome (background, text, selection, current line) inherits from
// the window's ui.Theme.
// EscSeqBackgroundRanges is installed by the language package for the EscSeq
// ANSI lexer, whose segment backgrounds live with its tokenizer.
var EscSeqBackgroundRanges func(string) []editor.TextBackground

// TokenBackgroundRanges returns editor.TextBackground ranges for token styles
// whose print/preview style has a non-white Background, using the same
// language/style table as printing. It returns nil quickly for the common case
// where no style for the language has a background (BowPad's literal lexer
// styles such as Diff ADDED/DELETED/HEADER, or a custom token background set
// in the Style Configurator). Byte offsets follow the buffer's real line
// endings (LF, CRLF or CR), so the ranges line up in files with any EOL.
func TokenBackgroundRanges(text string, lang *editor.Language, cfg Config) []editor.TextBackground {
	if lang == nil || lang.Tokenizer == nil || text == "" {
		return nil
	}
	if strings.EqualFold(lang.Name, "EscSeq") {
		if EscSeqBackgroundRanges == nil {
			return nil
		}
		return EscSeqBackgroundRanges(text)
	}
	bgByKind := TokenBackgroundKinds(lang, cfg)
	if len(bgByKind) == 0 {
		return nil
	}
	return TokenBackgroundRangesWithKinds(text, lang, bgByKind)
}

// TokenBackgroundKinds maps the token kinds that carry a background for lang
// and cfg. It is cheap and does not touch the document text, so callers can
// skip reading or copying a large buffer when no kind has a background.
func TokenBackgroundKinds(lang *editor.Language, cfg Config) map[editor.TokenKind]uint32 {
	styles := ApplyPrintLanguageStyles(StylesForSettings(cfg), lang, cfg.CustomStyle)
	bgByKind := make(map[editor.TokenKind]uint32)
	for _, kind := range PrintTokenKinds {
		if st := styles.StyleFor(kind); st.Background != 0 || st.HasBackground {
			bgByKind[kind] = st.Background
		}
	}
	return bgByKind
}

// maxEditorTokenBackgroundBytes bounds the buffer size for editor token
// backgrounds; larger files skip the full-text token scan so editing stays
// responsive and the text is not copied out of the buffer.
const maxEditorTokenBackgroundBytes = 4 << 20

// bufferTokenBackgroundRanges is tokenBackgroundRanges for an editor buffer.
// It avoids extracting the whole text unless the language actually has
// background colors and the document is small enough to scan.
func BufferTokenBackgroundRanges(buf *editor.Buffer, lang *editor.Language, cfg Config) []editor.TextBackground {
	if buf == nil || lang == nil || lang.Tokenizer == nil || buf.Len() == 0 || buf.Len() > maxEditorTokenBackgroundBytes {
		return nil
	}
	if strings.EqualFold(lang.Name, "EscSeq") {
		if EscSeqBackgroundRanges == nil {
			return nil
		}
		return EscSeqBackgroundRanges(buf.Snapshot().String())
	}
	bgByKind := TokenBackgroundKinds(lang, cfg)
	if len(bgByKind) == 0 {
		return nil
	}
	return TokenBackgroundRangesWithKinds(buf.Snapshot().String(), lang, bgByKind)
}

func TokenBackgroundRangesWithKinds(text string, lang *editor.Language, bgByKind map[editor.TokenKind]uint32) []editor.TextBackground {
	const maxBackgroundRanges = 20000
	var out []editor.TextBackground
	var state uint64
	var tokens []editor.Token
	for pos := 0; pos < len(text); {
		lineStart := pos
		end := pos
		for end < len(text) && text[end] != '\n' && text[end] != '\r' {
			end++
		}
		line := text[lineStart:end]
		next := end
		if next < len(text) {
			if text[next] == '\r' && next+1 < len(text) && text[next+1] == '\n' {
				next += 2
			} else {
				next++
			}
		}
		tokens, state = lang.Tokenizer.Tokenize(line, state, tokens[:0])
		prev := 0
		for _, tok := range tokens {
			tokEnd := min(max(tok.End, 0), len(line))
			if tokEnd <= prev {
				continue
			}
			if bg, ok := bgByKind[tok.Kind]; ok {
				out = append(out, editor.TextBackground{
					Start: lineStart + prev,
					End:   lineStart + tokEnd,
					Color: RGBStyleColor(bg),
				})
				if len(out) >= maxBackgroundRanges {
					return out
				}
			}
			prev = tokEnd
		}
		pos = next
	}
	return out
}
