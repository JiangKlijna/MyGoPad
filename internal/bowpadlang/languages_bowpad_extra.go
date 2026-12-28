package bowpadlang

import (
	"github.com/egoist/mygo/ui/editor"
)

// bowPadBrackets is the default bracket set for the extra BowPad languages.
var bowPadBrackets = []editor.BracketPair{
	{Open: "(", Close: ")"},
	{Open: "[", Close: "]"},
	{Open: "{", Close: "}"},
}

// tokenRunBuilder appends contiguous editor.Token runs covering a line from
// byte 0. Adjacent runs of the same kind are merged so tokenizers can emit
// plain stretches freely.
type tokenRunBuilder struct {
	toks []editor.Token
	end  int
}

func (b *tokenRunBuilder) reset(dst []editor.Token) {
	b.toks = dst[:0]
	b.end = 0
}

func (b *tokenRunBuilder) add(end int, kind editor.TokenKind) {
	if end <= b.end {
		return
	}
	if n := len(b.toks); n > 0 && b.toks[n-1].Kind == kind {
		b.toks[n-1].End = end
	} else {
		b.toks = append(b.toks, editor.Token{End: end, Kind: kind})
	}
	b.end = end
}

func (b *tokenRunBuilder) finish(lineLen int, kind editor.TokenKind) []editor.Token {
	if b.end < lineLen {
		b.add(lineLen, kind)
	}
	return b.toks
}

// extraBowPadLanguages registers the BowPad/Scintilla languages that MyGo's
// built-in set does not provide. Their tokenizers emit the token kinds used by
// bowPadLanguageOverrides so the editor theme, print and preview share BowPad's
// literal Properties.ini colors and backgrounds.
func extraBowPadLanguages() []*editor.Language {
	langs := []*editor.Language{
		{
			Name:        "AutoHotkey",
			Extensions:  []string{".ahk", ".ahkl", ".ia", ".scriptlet"},
			LineComment: ";",
			Tokenizer:   ahkTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "AsciiDoc",
			Extensions:  []string{".adoc", ".asciidoc"},
			LineComment: "//",
			Tokenizer:   asciiDocTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "CSV",
			Extensions:  []string{".csv"},
			LineComment: "",
			Tokenizer:   csvTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "Log",
			Extensions:  []string{".log", ".txt"},
			LineComment: "",
			Tokenizer:   logTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "PO",
			Extensions:  []string{".po", ".pot"},
			LineComment: "#",
			Tokenizer:   poTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "Txt2Tags",
			Extensions:  []string{".t2t"},
			LineComment: "%",
			Tokenizer:   txt2TagsTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "Rebol",
			Extensions:  []string{".reb"},
			LineComment: ";",
			Tokenizer:   rebolTokenizer{},
			Brackets:    []editor.BracketPair{{Open: "(", Close: ")"}, {Open: "[", Close: "]"}, {Open: "{", Close: "}"}},
		},
		{
			Name:        "Smalltalk",
			Extensions:  []string{".st"},
			LineComment: "//",
			Tokenizer:   smalltalkTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "MPT Log",
			Extensions:  []string{".lot"},
			LineComment: "",
			Tokenizer:   lotTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "Forth",
			Extensions:  []string{".forth", ".fth", ".spf"},
			LineComment: "\\",
			Tokenizer:   forthTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "CSound",
			Extensions:  []string{".orc", ".sco", ".csd"},
			LineComment: ";",
			Tokenizer:   csoundTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "AviSynth",
			Extensions:  []string{".avs", ".avsi"},
			LineComment: "#",
			Tokenizer:   avsTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "HEX Intel",
			Extensions:  []string{".hex"},
			LineComment: "",
			Tokenizer:   hexIntelTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "HEX S-Record",
			Extensions:  []string{".mot", ".srec"},
			LineComment: "",
			Tokenizer:   hexSRecordTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "HEX Tektronix",
			Extensions:  []string{".tek"},
			LineComment: "",
			Tokenizer:   hexTekTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "Snippets",
			Extensions:  []string{".snippets", ".snippet"},
			LineComment: "",
			Tokenizer:   snippetsTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "Errorlist",
			Extensions:  []string{".err"},
			LineComment: "",
			Tokenizer:   errorlistTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "EscSeq",
			Extensions:  []string{".esc", ".ansi"},
			LineComment: "",
			Tokenizer:   escSeqTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "Spice",
			Extensions:  []string{".cir", ".sch", ".scp", ".als"},
			LineComment: "*",
			Tokenizer:   spiceTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "Troff",
			Extensions:  []string{".troff", ".groff", ".roff", ".me", ".mom", ".man", ".mdoc", ".tmac"},
			LineComment: `\"`,
			Tokenizer:   troffTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "NNCronTab",
			Extensions:  []string{".tab", ".nncrontab"},
			LineComment: "#",
			Tokenizer:   nnCronTabTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "Sinex",
			Extensions:  []string{".sinex"},
			LineComment: "*",
			Tokenizer:   sinexTokenizer{},
			Brackets:    nil,
		},
		{
			Name:        "MetaPost",
			Extensions:  []string{".mp", ".mpx"},
			LineComment: "%",
			Tokenizer:   metapostTokenizer{},
			Brackets:    bowPadBrackets,
		},
		{
			Name:        "ECL",
			Extensions:  []string{".ecl", ".eclattr", ".hql"},
			LineComment: "//",
			Tokenizer:   eclTokenizer{},
			Brackets:    bowPadBrackets,
		},
	}
	modula := xBase("Modula", "//", []string{".m3", ".mi", ".i3", ".mg", ".ig", ".mod", ".cp"}, editor.LexerRules{
		BlockComments: [][2]string{{"(*", "*)"}, {"/*", "*/"}},
		Words: xWords(editor.TokenKeyword,
			"and", "array", "begin", "by", "case", "const", "definition", "div", "do", "else", "elsif", "end",
			"exit", "export", "for", "from", "if", "implementation", "import", "in", "loop", "mod", "module",
			"not", "of", "or", "pointer", "procedure", "qualified", "record", "repeat", "return", "set", "then",
			"to", "type", "until", "var", "while", "with", "true", "false", "nil",
			"integer", "cardinal", "boolean", "char", "real", "longint", "longreal", "string", "byte", "word",
			"process", "finally"),
		FoldCase: true,
	})
	modula.Tokenizer = modulaBadStringTokenizer{base: modula.Tokenizer}
	langs = append(langs, modula)
	langs = append(langs, extraBowPadNicheLanguages()...)
	langs = append(langs, extraBowPadNicheLanguagesB()...)
	langs = append(langs, extraBowPadNicheLanguagesC()...)
	if mk := bowPadMakefileLanguage(); mk != nil {
		langs = append(langs, mk)
	}
	if sql := bowPadWrappedLanguage(editor.LanguageNamed("SQL"), func(t editor.Tokenizer) editor.Tokenizer {
		return sqlPlusTokenizer{base: t}
	}); sql != nil {
		langs = append(langs, sql)
	}
	return langs
}
