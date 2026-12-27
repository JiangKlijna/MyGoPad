package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// languageKeywords holds the common keywords of a language for word
// completion. Built-in highlighting supplies the colors; these entries give
// the completion list the words that are not already in the buffer.
var languageKeywords = map[string][]string{
	"Go":           {"break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough", "for", "func", "go", "goto", "if", "import", "interface", "map", "package", "range", "return", "select", "struct", "switch", "type", "var", "nil", "true", "false", "iota", "string", "int", "int64", "uint", "byte", "rune", "bool", "error", "float64"},
	"JavaScript":   {"async", "await", "break", "case", "catch", "class", "const", "continue", "debugger", "default", "delete", "do", "else", "export", "extends", "finally", "for", "function", "if", "import", "in", "instanceof", "let", "new", "null", "of", "return", "static", "super", "switch", "this", "throw", "try", "typeof", "undefined", "var", "void", "while", "with", "yield", "true", "false"},
	"TypeScript":   {"abstract", "any", "as", "async", "await", "boolean", "break", "case", "catch", "class", "const", "constructor", "continue", "declare", "default", "delete", "do", "else", "enum", "export", "extends", "false", "finally", "for", "from", "function", "get", "if", "implements", "import", "in", "infer", "instanceof", "interface", "is", "keyof", "let", "namespace", "never", "new", "null", "number", "of", "private", "protected", "public", "readonly", "return", "set", "static", "string", "super", "switch", "this", "throw", "true", "try", "type", "typeof", "undefined", "unknown", "var", "void", "while", "yield"},
	"Python":       {"and", "as", "assert", "async", "await", "break", "class", "continue", "def", "del", "elif", "else", "except", "False", "finally", "for", "from", "global", "if", "import", "in", "is", "lambda", "None", "nonlocal", "not", "or", "pass", "raise", "return", "True", "try", "while", "with", "yield"},
	"Rust":         {"as", "async", "await", "break", "const", "continue", "crate", "dyn", "else", "enum", "extern", "false", "fn", "for", "if", "impl", "in", "let", "loop", "match", "mod", "move", "mut", "pub", "ref", "return", "self", "Self", "static", "struct", "super", "trait", "true", "type", "unsafe", "use", "where", "while"},
	"C":            {"auto", "break", "case", "char", "const", "continue", "default", "do", "double", "else", "enum", "extern", "float", "for", "goto", "if", "inline", "int", "long", "register", "restrict", "return", "short", "signed", "sizeof", "static", "struct", "switch", "typedef", "union", "unsigned", "void", "volatile", "while", "NULL", "true", "false"},
	"C++":          {"alignas", "alignof", "auto", "bool", "break", "case", "catch", "char", "class", "const", "constexpr", "continue", "decltype", "default", "delete", "do", "double", "else", "enum", "explicit", "export", "extern", "false", "float", "for", "friend", "goto", "if", "inline", "int", "long", "mutable", "namespace", "new", "noexcept", "nullptr", "operator", "private", "protected", "public", "return", "short", "signed", "sizeof", "static", "struct", "switch", "template", "this", "throw", "true", "try", "typedef", "typename", "union", "unsigned", "using", "virtual", "void", "volatile", "while"},
	"Java":         {"abstract", "assert", "boolean", "break", "byte", "case", "catch", "char", "class", "const", "continue", "default", "do", "double", "else", "enum", "extends", "final", "finally", "float", "for", "goto", "if", "implements", "import", "instanceof", "int", "interface", "long", "native", "new", "null", "package", "private", "protected", "public", "return", "short", "static", "strictfp", "super", "switch", "synchronized", "this", "throw", "throws", "transient", "true", "false", "try", "void", "volatile", "while", "var", "record"},
	"Kotlin":       {"abstract", "as", "break", "by", "catch", "class", "companion", "const", "constructor", "continue", "data", "do", "else", "enum", "false", "final", "finally", "for", "fun", "if", "import", "in", "init", "interface", "internal", "is", "lateinit", "null", "object", "open", "operator", "override", "package", "private", "protected", "public", "return", "sealed", "super", "suspend", "this", "throw", "true", "try", "typealias", "val", "var", "when", "while"},
	"C#":           {"abstract", "as", "async", "await", "base", "bool", "break", "byte", "case", "catch", "char", "checked", "class", "const", "continue", "decimal", "default", "delegate", "do", "double", "else", "enum", "event", "explicit", "extern", "false", "finally", "fixed", "float", "for", "foreach", "get", "goto", "if", "implicit", "in", "int", "interface", "internal", "is", "lock", "long", "namespace", "new", "null", "object", "operator", "out", "override", "params", "private", "protected", "public", "readonly", "record", "ref", "return", "sealed", "set", "short", "sizeof", "static", "string", "struct", "switch", "this", "throw", "true", "try", "typeof", "uint", "ulong", "unchecked", "unsafe", "using", "var", "virtual", "void", "volatile", "while", "yield"},
	"PHP":          {"abstract", "and", "array", "as", "break", "callable", "case", "catch", "class", "clone", "const", "continue", "declare", "default", "do", "echo", "else", "elseif", "empty", "enddeclare", "endfor", "endforeach", "endif", "endswitch", "endwhile", "enum", "extends", "final", "finally", "fn", "for", "foreach", "function", "global", "goto", "if", "implements", "include", "include_once", "instanceof", "interface", "isset", "list", "match", "namespace", "new", "null", "or", "print", "private", "protected", "public", "readonly", "require", "require_once", "return", "static", "switch", "throw", "trait", "true", "false", "try", "unset", "use", "var", "while", "xor", "yield"},
	"SQL":          {"ADD", "ALL", "ALTER", "AND", "AS", "ASC", "BETWEEN", "BY", "CASE", "CHECK", "COLUMN", "CONSTRAINT", "CREATE", "CROSS", "DATABASE", "DEFAULT", "DELETE", "DESC", "DISTINCT", "DROP", "ELSE", "END", "EXISTS", "FOREIGN", "FROM", "FULL", "GROUP", "HAVING", "IN", "INDEX", "INNER", "INSERT", "INTO", "IS", "JOIN", "KEY", "LEFT", "LIKE", "LIMIT", "NOT", "NULL", "OFFSET", "ON", "OR", "ORDER", "OUTER", "PRIMARY", "REFERENCES", "RIGHT", "SELECT", "SET", "TABLE", "THEN", "UNION", "UNIQUE", "UPDATE", "USING", "VALUES", "VIEW", "WHEN", "WHERE"},
	"Shell":        {"awk", "case", "cat", "cd", "chmod", "cp", "do", "done", "echo", "elif", "else", "esac", "exit", "export", "fi", "find", "for", "function", "grep", "if", "in", "local", "mkdir", "mv", "read", "readonly", "return", "rm", "sed", "set", "shift", "source", "then", "trap", "unset", "until", "while"},
	"Lua":          {"and", "break", "do", "else", "elseif", "end", "false", "for", "function", "goto", "if", "in", "local", "nil", "not", "or", "repeat", "return", "then", "true", "until", "while"},
	"Ruby":         {"BEGIN", "END", "alias", "and", "begin", "break", "case", "class", "def", "defined?", "do", "else", "elsif", "end", "ensure", "false", "for", "if", "in", "module", "next", "nil", "not", "or", "redo", "rescue", "retry", "return", "self", "super", "then", "true", "undef", "unless", "until", "when", "while", "yield"},
	"R":            {"break", "else", "FALSE", "for", "function", "if", "in", "Inf", "NA", "NaN", "next", "NULL", "repeat", "return", "TRUE", "while"},
	"PowerShell":   {"begin", "break", "catch", "class", "continue", "data", "do", "dynamicparam", "else", "elseif", "end", "enum", "exit", "filter", "finally", "for", "foreach", "from", "function", "if", "in", "param", "process", "return", "switch", "throw", "trap", "try", "until", "using", "var", "while"},
	"Batch":        {"call", "cd", "cls", "copy", "del", "dir", "echo", "else", "endlocal", "exit", "for", "goto", "if", "in", "mkdir", "move", "not", "pause", "popd", "pushd", "rd", "rem", "ren", "set", "setlocal", "shift", "start", "type"},
	"Visual Basic": {"And", "As", "Boolean", "ByRef", "Byte", "ByVal", "Call", "Case", "Catch", "Class", "Const", "Continue", "Decimal", "Dim", "Do", "Double", "Each", "Else", "ElseIf", "End", "Enum", "Error", "Exit", "False", "Finally", "For", "Friend", "Function", "Get", "GoTo", "If", "Implements", "Imports", "In", "Inherits", "Integer", "Interface", "Is", "Let", "Long", "Loop", "Me", "Mod", "Module", "Namespace", "New", "Next", "Nothing", "Not", "Object", "On", "Option", "Optional", "Or", "Private", "Property", "Protected", "Public", "ReDim", "Resume", "Return", "Select", "Set", "Shared", "Short", "Single", "Static", "Step", "String", "Structure", "Sub", "Then", "Throw", "To", "True", "Try", "TypeOf", "Until", "Using", "Wend", "While", "With", "Xor"},
}

// languageSnippets returns completion templates for a language, parsed once.
func languageSnippets(name string) []editor.Completion {
	type snip struct{ label, detail, body string }
	var defs []snip
	switch name {
	case "Go":
		defs = []snip{
			{"func", "function", "func ${1:name}(${2:args}) ${3:error} {\n\t$0\n}"},
			{"forrange", "range loop", "for ${1:index}, ${2:value} := range ${3:items} {\n\t$0\n}"},
			{"fori", "for loop", "for ${1:i} := 0; $1 < ${2:n}; $1++ {\n\t$0\n}"},
			{"iferr", "error check", "if err != nil {\n\treturn ${1:err}\n}"},
			{"struct", "struct", "type ${1:Name} struct {\n\t$0\n}"},
			{"iface", "interface", "type ${1:Name} interface {\n\t$0\n}"},
			{"test", "test function", "func Test${1:Name}(t *testing.T) {\n\t$0\n}"},
			{"main", "main package", "package main\n\nfunc main() {\n\t$0\n}\n"},
		}
	case "JavaScript", "TypeScript":
		defs = []snip{
			{"func", "function", "function ${1:name}(${2:args}) {\n\t$0\n}"},
			{"arrow", "arrow function", "const ${1:name} = (${2:args}) => {\n\t$0\n}"},
			{"forof", "for…of loop", "for (const ${1:item} of ${2:items}) {\n\t$0\n}"},
			{"class", "class", "class ${1:Name} {\n\tconstructor(${2:args}) {\n\t\t$0\n\t}\n}"},
			{"log", "console.log", "console.log(${1:value});"},
			{"iface", "interface (TypeScript)", "interface ${1:Name} {\n\t$0\n}"},
		}
	case "Python":
		defs = []snip{
			{"def", "function", "def ${1:name}(${2:args}):\n\t$0"},
			{"class", "class", "class ${1:Name}:\n\tdef __init__(self${2:, args}):\n\t\t$0"},
			{"for", "for loop", "for ${1:item} in ${2:items}:\n\t$0"},
			{"ifmain", "main guard", "if __name__ == \"__main__\":\n\t$0"},
			{"try", "try/except", "try:\n\t$0\nexcept ${1:Exception} as e:\n\t${2:pass}"},
		}
	case "Rust":
		defs = []snip{
			{"fn", "function", "fn ${1:name}(${2:args}) ${3:-> ReturnType} {\n\t$0\n}"},
			{"struct", "struct", "struct ${1:Name} {\n\t$0\n}"},
			{"impl", "impl block", "impl ${1:Name} {\n\t$0\n}"},
			{"test", "test", "#[test]\nfn ${1:name}() {\n\t$0\n}"},
		}
	case "C", "C++", "Java", "C#", "Kotlin", "Swift", "Dart":
		defs = []snip{
			{"func", "function", "${1:void} ${2:name}(${3:args}) {\n\t$0\n}"},
			{"for", "for loop", "for (int ${1:i} = 0; $1 < ${2:n}; $1++) {\n\t$0\n}"},
			{"if", "if statement", "if (${1:condition}) {\n\t$0\n}"},
			{"class", "class", "class ${1:Name} {\n\t$0\n};"},
		}
	case "HTML":
		defs = []snip{
			{"html5", "HTML5 document", "<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n\t<meta charset=\"UTF-8\">\n\t<title>${1:Title}</title>\n</head>\n<body>\n\t$0\n</body>\n</html>"},
			{"div", "div element", "<div class=\"${1:name}\">$0</div>"},
			{"a", "link", "<a href=\"${1:url}\">${2:text}</a>"},
		}
	case "CSS":
		defs = []snip{
			{"rule", "CSS rule", ".${1:selector} {\n\t$0\n}"},
			{"flex", "flex container", "display: flex;\nalign-items: center;\njustify-content: center;"},
		}
	case "Markdown":
		defs = []snip{
			{"link", "link", "[${1:text}](${2:url})"},
			{"code", "code fence", "```${1:lang}\n$0\n```"},
			{"table", "table", "| ${1:Column} | ${2:Column} |\n| --- | --- |\n| $0 |  |"},
		}
	}
	out := make([]editor.Completion, 0, len(defs))
	for _, d := range defs {
		s, err := editor.ParseSnippet(d.body)
		if err != nil {
			continue
		}
		out = append(out, editor.Completion{Label: d.label, Kind: editor.CompletionSnippet, Detail: d.detail, Snippet: s})
	}
	return out
}

// completionsFor returns words from the buffer, the language's keywords and
// its snippets. The word list is cached per buffer version.
func (a *App) completionsFor(d *Document, prefix string) []editor.Completion {
	ver := d.Buf.Version()
	if d.compVer != ver || d.compItems == nil {
		seen := map[string]bool{}
		var items []editor.Completion
		add := func(w string) {
			if len(w) < 2 || seen[w] || len(items) >= 4000 {
				return
			}
			seen[w] = true
			items = append(items, editor.Completion{Label: w, Kind: editor.CompletionText, Detail: "word"})
		}
		// Words in the open buffer, but not gigantic files' whole contents.
		if d.Buf.Len() <= 2<<20 {
			wordRunes(d.Buf.String(), add)
		}
		langName := languageName(d.Buf.Language())
		for _, k := range languageKeywords[langName] {
			if !seen[k] {
				seen[k] = true
				items = append(items, editor.Completion{Label: k, Kind: editor.CompletionKeyword, Detail: "keyword"})
			}
		}
		slices.SortFunc(items, func(x, y editor.Completion) int {
			return strings.Compare(strings.ToLower(x.Label), strings.ToLower(y.Label))
		})
		d.compVer, d.compItems = ver, items
	}
	out := slices.Clone(d.compItems)
	langName := languageName(d.Buf.Language())
	user := a.userSnippetCompletions(langName)
	// A user snippet with the same label replaces the built-in one.
	fromUser := map[string]bool{}
	for _, s := range user {
		fromUser[s.Label] = true
	}
	for _, s := range languageSnippets(langName) {
		if !fromUser[s.Label] {
			out = append(out, s)
		}
	}
	out = append(out, user...)
	return out
}
