package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// xWords builds a keyword map for the extra languages.
func xWords(kind editor.TokenKind, list ...string) map[string]editor.TokenKind {
	m := make(map[string]editor.TokenKind, len(list))
	for _, w := range list {
		m[w] = kind
	}
	return m
}

// xMerge merges keyword maps.
func xMerge(parts ...map[string]editor.TokenKind) map[string]editor.TokenKind {
	out := map[string]editor.TokenKind{}
	for _, p := range parts {
		for k, v := range p {
			out[k] = v
		}
	}
	return out
}

// xBase builds a rule-based language.
func xBase(name, comment string, exts []string, rules editor.LexerRules) *editor.Language {
	if comment != "" && len(rules.LineComments) == 0 {
		rules.LineComments = []string{comment}
	}
	if rules.Operators == "" {
		rules.Operators = "+-*/%=&|^!<>~?:."
	}
	if len(rules.Strings) == 0 {
		rules.Strings = []editor.StringRule{{Open: `"`, Close: `"`, Escape: '\\'}, {Open: `'`, Close: `'`, Escape: '\\'}}
	}
	tok, err := editor.NewLexer(rules)
	if err != nil {
		panic(name + ": " + err.Error())
	}
	return &editor.Language{
		Name: name, Extensions: exts, LineComment: comment, Tokenizer: tok,
		Brackets: []editor.BracketPair{{Open: "(", Close: ")"}, {Open: "[", Close: "]"}, {Open: "{", Close: "}"}},
	}
}

// xClone makes another language that shares a built-in tokenizer, as JSP
// shares HTML's.
func xClone(baseFile, name string, exts []string, filenames ...string) *editor.Language {
	b := editor.LanguageFor(baseFile)
	if b == nil {
		return nil
	}
	c := *b
	c.Name = name
	c.Extensions = append([]string(nil), exts...)
	c.Filenames = append([]string(nil), filenames...)
	return &c
}

// xMarker is one delimiter pair of a template language.
type xMarker struct {
	open, close string
	kind        editor.TokenKind
}

// xTemplate builds a template language that colors delimited regions, as
// Handlebars' {{expr}} or Twig's {% tag %}, and leaves the rest as text.
func xTemplate(name string, exts []string, markers []xMarker) *editor.Language {
	tok := editor.TokenizerFunc(func(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
		pos := 0
		for pos < len(line) {
			best, at := -1, len(line)+1
			for i, m := range markers {
				if p := strings.Index(line[pos:], m.open); p >= 0 && pos+p < at {
					best, at = i, pos+p
				}
			}
			if best < 0 {
				tokens = append(tokens, editor.Token{End: len(line), Kind: editor.TokenText})
				break
			}
			if at > pos {
				tokens = append(tokens, editor.Token{End: at, Kind: editor.TokenText})
			}
			m := markers[best]
			end := len(line)
			if c := strings.Index(line[at+len(m.open):], m.close); c >= 0 {
				end = at + len(m.open) + c + len(m.close)
			}
			tokens = append(tokens, editor.Token{End: end, Kind: m.kind})
			pos = end
		}
		return tokens, 0
	})
	return &editor.Language{Name: name, Extensions: exts, Tokenizer: tok}
}

// extraLanguages returns the extra rule-based languages MyGoPad registers.
func extraLanguages() []*editor.Language {
	out := append(append(extraLanguagesA(), extraLanguagesB()...), extraLanguagesC()...)
	return append(out, extraBowPadLanguages()...)
}

// extraLanguagesA covers Perl, Haskell, Elixir, Erlang, Clojure, Lisp,
// OCaml, F#, VHDL and Verilog.
func extraLanguagesA() []*editor.Language {
	var out []*editor.Language

	out = append(out, xBase("Perl", "#", []string{".pl", ".pm", ".t"}, editor.LexerRules{
		Strings: []editor.StringRule{
			{Open: `"`, Close: `"`, Escape: '\\', Variables: true},
			{Open: `'`, Close: `'`, Escape: '\\'},
			{Open: "`", Close: "`", Escape: '\\', Variables: true},
		},
		Words:     xWords(editor.TokenKeyword, "my", "our", "local", "sub", "if", "elsif", "else", "unless", "while", "until", "for", "foreach", "do", "last", "next", "redo", "return", "use", "require", "package", "no", "BEGIN", "END", "eval", "die", "warn", "print", "printf", "say", "open", "close", "chomp", "push", "pop", "shift", "unshift", "splice", "keys", "values", "each", "map", "grep", "sort", "scalar", "ref", "bless", "new", "and", "or", "not", "eq", "ne", "lt", "gt", "le", "ge", "cmp", "defined", "undef", "exists", "delete"),
		Variables: true, Calls: true, Regexps: true,
	}))

	out = append(out, xBase("Haskell", "--", []string{".hs", ".lhs"}, editor.LexerRules{
		BlockComments: [][2]string{{"{-", "-}"}}, NestComments: true,
		Words:        xWords(editor.TokenKeyword, "module", "where", "import", "qualified", "as", "hiding", "data", "type", "newtype", "class", "instance", "deriving", "do", "let", "in", "if", "then", "else", "case", "of", "infix", "infixl", "infixr", "default", "foreign", "family", "forall", "stock", "via"),
		CapitalTypes: true, Calls: true, Operators: "+-*/=<>:&|!$%~^.@#",
	}))

	out = append(out, xBase("Elixir", "#", []string{".ex", ".exs"}, editor.LexerRules{
		Strings: []editor.StringRule{
			{Open: `"""`, Close: `"""`, Escape: '\\', Multiline: true, InterpolationOpen: "#{", InterpolationClose: "}"},
			{Open: `"`, Close: `"`, Escape: '\\', InterpolationOpen: "#{", InterpolationClose: "}"},
			{Open: `'`, Close: `'`, Escape: '\\'},
		},
		Words: xWords(editor.TokenKeyword, "def", "defp", "defmodule", "defmacro", "defmacrop", "defstruct", "defprotocol", "defimpl", "defguard", "do", "end", "if", "unless", "else", "case", "cond", "with", "when", "fn", "for", "try", "catch", "rescue", "after", "raise", "throw", "receive", "send", "import", "alias", "require", "use", "quote", "unquote", "and", "or", "not", "in", "true", "false", "nil", "return"),
		Calls: true, CapitalTypes: true,
	}))

	// Erlang is a direct port of Lexilla's LexErlang (see
	// languages_bowpad_erlang.go) instead of the old rule-based definition.
	out = append(out, bowPadErlangLanguage())

	out = append(out, xBase("Clojure", ";", []string{".clj", ".cljs", ".cljc", ".edn"}, editor.LexerRules{
		Words:      xWords(editor.TokenKeyword, "def", "defn", "defn-", "defmacro", "defmulti", "defmethod", "defprotocol", "defrecord", "deftype", "defonce", "fn", "let", "loop", "recur", "if", "if-let", "when", "when-let", "cond", "condp", "case", "do", "doseq", "dotimes", "for", "ns", "require", "import", "use", "refer", "quote", "try", "catch", "finally", "throw", "true", "false", "nil", "and", "or", "not"),
		IdentChars: "-?!*+", Calls: true,
	}))

	lisp := []string{"defun", "defvar", "defparameter", "defconstant", "defmacro", "defstruct", "defclass", "defmethod", "defgeneric", "defpackage", "lambda", "let", "let*", "if", "when", "unless", "cond", "case", "progn", "begin", "setf", "setq", "set!", "quote", "loop", "dolist", "dotimes", "do", "and", "or", "not", "nil", "t", "true", "false", "car", "cdr", "cons", "list", "append", "mapcar", "map", "require", "provide", "import", "export", "define", "define-syntax", "syntax-rules", "display", "newline"}
	for _, l := range []struct {
		name string
		exts []string
	}{
		{"Lisp", []string{".lisp", ".lsp", ".cl", ".el", ".scm", ".ss", ".rkt"}},
	} {
		out = append(out, xBase(l.name, ";", l.exts, editor.LexerRules{
			BlockComments: [][2]string{{"#|", "|#"}}, NestComments: true,
			Words: xWords(editor.TokenKeyword, lisp...), IdentChars: "-?!*+/<>=:", Calls: true,
		}))
	}

	ocaml := xBase("OCaml", "", []string{".ml", ".mli", ".sml"}, editor.LexerRules{
		BlockComments: [][2]string{{"(*", "*)"}}, NestComments: true,
		Words:        xWords(editor.TokenKeyword, "let", "rec", "in", "and", "fun", "function", "match", "with", "type", "module", "struct", "sig", "end", "open", "include", "if", "then", "else", "for", "to", "downto", "while", "do", "done", "try", "exception", "raise", "begin", "val", "mutable", "method", "class", "object", "inherit", "initializer", "external", "private", "virtual", "constraint", "when", "as", "of", "new", "true", "false", "not", "mod", "land", "lor", "lxor", "lsl", "lsr", "asr"),
		CapitalTypes: true, Calls: true, Operators: "+-*/=<>|&:@^!$%~.?",
	})
	ocaml.Tokenizer = camlLiteralTokenizer{base: ocaml.Tokenizer}
	out = append(out, ocaml)

	out = append(out, xBase("F#", "//", []string{".fs", ".fsi", ".fsx"}, editor.LexerRules{
		BlockComments: [][2]string{{"(*", "*)"}}, NestComments: true,
		Strings: []editor.StringRule{
			{Open: `"""`, Close: `"""`, Multiline: true},
			{Open: `@"`, Close: `"`, Multiline: true},
			{Open: `"`, Close: `"`, Escape: '\\'},
			{Open: `'`, Close: `'`, Escape: '\\'},
		},
		Words:        xWords(editor.TokenKeyword, "let", "rec", "in", "and", "fun", "function", "match", "with", "type", "module", "namespace", "open", "struct", "end", "if", "then", "elif", "else", "for", "to", "downto", "while", "do", "done", "try", "finally", "exception", "raise", "begin", "val", "mutable", "member", "class", "interface", "inherit", "override", "abstract", "static", "new", "true", "false", "null", "when", "as", "of", "yield", "return", "use", "async", "task"),
		CapitalTypes: true, Calls: true,
	}))

	out = append(out, xBase("VHDL", "--", []string{".vhd", ".vhdl"}, editor.LexerRules{
		Words:    xWords(editor.TokenKeyword, "library", "use", "entity", "is", "port", "generic", "end", "architecture", "of", "begin", "signal", "variable", "constant", "type", "subtype", "process", "if", "then", "elsif", "else", "case", "when", "others", "for", "loop", "while", "generate", "component", "package", "body", "function", "procedure", "return", "in", "out", "inout", "buffer", "downto", "to", "wait", "until", "on", "rising_edge", "falling_edge", "and", "or", "not", "nand", "nor", "xor", "xnor", "mod", "rem", "after", "severity", "report"),
		FoldCase: true, Calls: true, CapitalTypes: true,
	}))

	verilog := xBase("Verilog", "//", []string{".v", ".sv", ".svh", ".vh"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}},
		Strings:       []editor.StringRule{{Open: `"`, Close: `"`, Escape: '\\'}, {Open: "`", Close: "\n"}},
		Words:         xWords(editor.TokenKeyword, "module", "endmodule", "input", "output", "inout", "wire", "reg", "logic", "bit", "byte", "int", "integer", "parameter", "localparam", "assign", "always", "always_ff", "always_comb", "always_latch", "initial", "begin", "end", "if", "else", "case", "casex", "casez", "endcase", "default", "for", "while", "repeat", "forever", "function", "endfunction", "task", "endtask", "generate", "endgenerate", "genvar", "posedge", "negedge", "or", "and", "not", "typedef", "struct", "enum", "package", "endpackage", "import", "interface", "endinterface", "modport", "class", "endclass", "virtual", "assert", "property", "endproperty", "sequence", "endsequence"),
		CapitalTypes:  true, Calls: true, Directives: true, Operators: "+-*/%=&|^!<>~?:#@",
	})
	// BowPad's Properties.ini [SCLEX_VERILOG] gives INPUT, OUTPUT and INOUT
	// their own literal colors/weights. Map those three words onto token kinds
	// the Verilog rules never emit so the editor, preview and print style layer
	// can distinguish them from ordinary keywords.
	verilog.Tokenizer = verilogDirectionTokenizer{base: verilog.Tokenizer}
	out = append(out, verilog)

	return out
}

func isVerilogIdent(s string) bool {
	if s == "" || !(isASCIILetter(s[0]) || s[0] == '_') {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !(isASCIILetter(c) || isDigitByte(c) || c == '_' || c == '$') {
			return false
		}
	}
	return true
}

// verilogDirectionTokenizer remaps Verilog lexer tokens for BowPad's literal
// SCLEX_VERILOG styles: input -> TokenLink, output -> TokenCode, inout ->
// TokenInserted (kinds unused by the Verilog rules and not among the Style
// Configurator's configurable ten), and a '.port' port connection (the MyGo
// rules already mark the identifier after '.' as TokenProperty) is merged
// into a single TokenProperty run for BowPad's PORT CONNECT style. Every other
// token keeps its kind.
type verilogDirectionTokenizer struct {
	base editor.Tokenizer
}

func (t verilogDirectionTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	baseToks, state := t.base.Tokenize(line, state, tokens)
	var b tokenRunBuilder
	b.reset(make([]editor.Token, 0, len(baseToks)+2))
	start := 0
	for i := 0; i < len(baseToks); i++ {
		end := min(max(baseToks[i].End, start), len(line))
		text := line[start:end]
		kind := baseToks[i].Kind
		if kind == editor.TokenKeyword {
			switch text {
			case "input":
				kind = editor.TokenLink
			case "output":
				kind = editor.TokenCode
			case "inout":
				kind = editor.TokenInserted
			}
		} else if kind == editor.TokenPunctuation && strings.HasSuffix(text, ".") && i+1 < len(baseToks) {
			nextEnd := min(max(baseToks[i+1].End, end), len(line))
			nextKind := baseToks[i+1].Kind
			if (nextKind == editor.TokenProperty || nextKind == editor.TokenVariable || nextKind == editor.TokenFunction) && isVerilogIdent(line[end:nextEnd]) {
				// MyGo merges adjacent punctuation, so the token may be e.g.
				// "(.", ending with the port-connection dot: keep the prefix
				// punctuation and merge the dot with the identifier.
				if end-1 > start {
					b.add(end-1, kind)
				}
				b.add(nextEnd, editor.TokenProperty)
				start = nextEnd
				i++ // consume the identifier token
				continue
			}
		}
		b.add(end, kind)
		start = end
	}
	return b.finish(len(line), editor.TokenText), state
}
