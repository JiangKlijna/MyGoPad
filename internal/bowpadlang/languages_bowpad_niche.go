package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// extraBowPadNicheLanguages registers additional BowPad/Scintilla languages
// whose Properties.ini sections only reference the shared [variables] palette.
// They use MyGoPad's rule-based lexer with BowPad's default palette (the same
// table used by the editor theme and printing).
func extraBowPadNicheLanguages() []*editor.Language {
	return []*editor.Language{
		bowPadASN1Language(),
		xBase("Eiffel", "--", []string{".e"}, editor.LexerRules{
			Words: xWords(editor.TokenKeyword,
				"class", "deferred", "expanded", "separate", "inherit", "rename", "redefine", "undefine", "select", "export",
				"create", "feature", "require", "ensure", "local", "do", "once", "end", "if", "then", "else", "elseif",
				"from", "until", "loop", "variant", "invariant", "check", "debug", "rescue", "retry", "inspect", "when",
				"across", "some", "all", "as", "like", "agent", "result", "Current", "True", "False", "Void", "and", "or",
				"not", "xor", "implies", "old", "only", "precursor", "frozen", "obsolete", "attribute", "assign", "convert", "note"),
			FoldCase: true, Calls: true, CapitalTypes: true,
		}),
		xBase("POV-Ray", "//", []string{".pov"}, editor.LexerRules{
			BlockComments: [][2]string{{"/*", "*/"}},
			Words: xWords(editor.TokenKeyword,
				"camera", "light_source", "background", "sky_sphere", "object", "sphere", "box", "cylinder", "cone", "torus",
				"plane", "union", "intersection", "difference", "merge", "texture", "pigment", "color", "rgb", "rgbf", "rgbt",
				"finish", "normal", "material", "interior", "media", "declare", "local", "macro", "end", "include", "version",
				"if", "else", "elseif", "while", "for", "switch", "case", "break", "default", "range", "location", "look_at",
				"direction", "right", "up", "angle", "orthographic", "ambient", "diffuse", "specular", "reflection", "refraction",
				"phong", "metallic", "checker", "gradient", "bozo", "marble", "wood", "agate", "granite", "onion", "ripples",
				"cylindrical", "spherical", "planar", "boxed", "image_map", "bump_map", "normal_map", "slope_map", "color_map"),
			FoldCase: true, Calls: true, Operators: "+-*/=<>!&|^?:,;",
		}),
		xBase("Stata", "//", []string{".stata", ".dta"}, editor.LexerRules{
			Words: xWords(editor.TokenKeyword,
				"set", "use", "save", "clear", "gen", "generate", "replace", "drop", "keep", "merge", "append", "sort", "by",
				"if", "in", "regress", "reg", "summarize", "sum", "tabulate", "tab", "display", "di", "local", "global",
				"foreach", "forvalues", "while", "program", "end", "capture", "cap", "quietly", "qui", "noisily", "noi", "log",
				"import", "export", "describe", "des", "list", "count", "collapse", "reshape", "encode", "decode", "destring",
				"tostring", "label", "lab", "graph", "twoway", "scatter", "line", "histogram", "hist", "function", "return",
				"ret", "matrix", "mat", "mata", "do", "do-file", "cd", "pwd", "mkdir", "erase", "copy", "rename", "dir",
				"compress", "duplicates", "egen", "recode", "misstable", "assert", "confirm", "version", "help", "findit"),
			FoldCase: true, Calls: true, Operators: "+-*/=<>!&|^~:",
		}),
		xBase("TACL", "--", []string{".tacl"}, editor.LexerRules{
			Words: xWords(editor.TokenKeyword,
				"#IF", "#ELSE", "#ELSEIF", "#ENDIF", "#DEFINE", "#UNDEF", "#INCLUDE", "#SET", "#POP", "#PUSH", "#LOAD",
				"#UNLOAD", "#FRAME", "#SECTION", "#PAGE", "#20", "#OUTPUT", "#APPEND", "#FILES", "#FILTER", "#CHANGE",
				"?TACL", "?IN", "?OUT", "?FORMAL", "?ACTUAL", "?MYTERM", "?SERIALNO", "?JOBID", "?SYSTEM", "CALL", "LOAD",
				"RUN", "EXIT", "RETURN", "IF", "THEN", "ELSE", "WHILE", "DO", "UNTIL", "CASE", "OTHERWISE", "BEGIN", "END",
				"SET", "ADD", "DELETE", "ALTER", "DISPLAY", "MOVE", "COPY", "PURGE", "SUBMIT", "STATUS", "PAUSE", "WAIT"),
			FoldCase: true, Directives: true, Calls: true,
		}),
		bowPadKixLanguage(),
		xBase("BlitzBasic", ";", []string{".bb"}, editor.LexerRules{
			Words: xWords(editor.TokenKeyword,
				"if", "then", "else", "elseif", "endif", "for", "to", "step", "next", "while", "wend", "repeat", "until",
				"forever", "select", "case", "default", "end", "function", "return", "global", "local", "const", "dim",
				"type", "field", "new", "delete", "include", "data", "read", "restore", "goto", "gosub", "exit", "and", "or",
				"not", "xor", "mod", "shl", "shr", "true", "false", "null", "print", "input", "abs", "sgn", "int", "float", "str", "len", "left",
				"right", "mid", "instr", "chr", "asc", "rand", "rnd", "seedrnd", "millisecs", "keydown", "keyhit", "getkey",
				"flushkeys", "clear", "plot", "rect", "oval", "line", "text", "loadimage", "drawimage", "createimage", "loadsound",
				"playsound", "loadfont", "setfont", "origin", "viewport", "cls", "flip", "graphics", "setgraphics"),
			FoldCase: true, Calls: true,
		}),
		xBase("PureBasic", ";", []string{".pb"}, editor.LexerRules{
			Words: xWords(editor.TokenKeyword,
				"if", "else", "elseif", "endif", "for", "next", "foreach", "while", "wend", "repeat", "until", "procedure",
				"endprocedure", "function", "return", "structure", "endstructure", "enumeration", "endenumeration", "global",
				"protected", "static", "define", "dim", "newlist", "newmap", "select", "case", "default", "endselect", "import",
				"importc", "includefile", "includebinary", "usemodule", "macro", "endmacro", "debug", "print", "true", "false",
				"bool", "integer", "string", "float", "double", "long", "quad", "byte", "word", "character", "fixed", "with",
				"endwith", "datasection", "enddatasection", "data", "read", "restore", "goto", "gosub", "break", "continue",
				"and", "or", "not", "xor", "len", "left", "right", "mid", "findstring", "replace", "trim", "lcase", "ucase",
				"peekb", "peekw", "peekl", "peekq", "peeks", "peekf", "peekd", "pokeb", "pokew", "pokel", "pokeq", "pokes", "pokef", "poked"),
			FoldCase: true, Calls: true,
		}),
	}
}
