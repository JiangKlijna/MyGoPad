package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// extraLanguagesB covers COBOL, Tcl, AutoIt, Inno Setup, CoffeeScript,
// ActionScript, D, Haxe, Nim, Crystal, Julia, Solidity and GDScript.
func extraLanguagesB() []*editor.Language {
	var out []*editor.Language

	out = append(out, xBase("COBOL", "*", []string{".cob", ".cbl", ".cpy"}, editor.LexerRules{
		LineComments: []string{"*", "*>"},
		Strings:      []editor.StringRule{{Open: `"`, Close: `"`}, {Open: `'`, Close: `'`}},
		Words:        xWords(editor.TokenKeyword, "IDENTIFICATION", "DIVISION", "PROGRAM-ID", "DATA", "PROCEDURE", "WORKING-STORAGE", "SECTION", "PIC", "PICTURE", "VALUE", "MOVE", "TO", "ADD", "SUBTRACT", "MULTIPLY", "DIVIDE", "COMPUTE", "IF", "ELSE", "END-IF", "EVALUATE", "WHEN", "PERFORM", "UNTIL", "VARYING", "FROM", "BY", "DISPLAY", "ACCEPT", "STOP", "RUN", "OPEN", "CLOSE", "READ", "WRITE", "REWRITE", "DELETE", "CALL", "USING", "RETURNING", "GOBACK", "EXIT", "PROGRAM", "COPY", "OCCURS", "REDEFINES", "FILLER", "COMP", "COMP-3", "USAGE", "DECLARATIVES", "END-DECLARATIVES", "FUNCTION", "END-PERFORM", "END-EVALUATE", "END-READ", "END-WRITE"),
		FoldCase:     true, Calls: true,
	}))

	// Tcl is a direct port of Lexilla's LexTCL (see languages_bowpad_tcl.go).
	out = append(out, bowPadTclLanguage())

	out = append(out, xBase("AutoIt", ";", []string{".au3"}, editor.LexerRules{
		BlockComments: [][2]string{{"#cs", "#ce"}},
		Strings: []editor.StringRule{
			{Open: `"`, Close: `"`, Variables: true},
			{Open: `'`, Close: `'`, Variables: true},
		},
		Words:    xWords(editor.TokenKeyword, "Func", "EndFunc", "If", "Then", "ElseIf", "Else", "EndIf", "For", "To", "Step", "Next", "In", "While", "WEnd", "Do", "Until", "Select", "Case", "EndSelect", "Switch", "EndSwitch", "Return", "ExitLoop", "ContinueLoop", "Local", "Global", "Const", "Static", "Dim", "ReDim", "ByRef", "Volatile", "Default", "True", "False", "Null", "And", "Or", "Not", "Xor", "String", "Number", "MsgBox", "ConsoleWrite", "FileRead", "FileWrite", "FileOpen", "FileClose", "Run", "RunWait", "ShellExecute", "Sleep", "Send", "WinActivate", "WinWait", "ControlClick", "GUICreate", "GUISetState", "GUICtrlCreateButton", "GUICtrlRead", "GUIGetMsg", "GUIDelete"),
		FoldCase: true, Variables: true, Calls: true, IdentChars: "$", Decorator: '#',
	}))

	out = append(out, xBase("Inno Setup", ";", []string{".iss", ".isl"}, editor.LexerRules{
		Strings:   []editor.StringRule{{Open: `"`, Close: `"`}, {Open: `'`, Close: `'`}},
		Words:     xWords(editor.TokenKeyword, "AppName", "AppVersion", "AppPublisher", "AppId", "DefaultDirName", "DefaultGroupName", "OutputDir", "OutputBaseFilename", "Compression", "SolidCompression", "SetupIconFile", "UninstallDisplayIcon", "PrivilegesRequired", "ArchitecturesAllowed", "ArchitecturesInstallIn64BitMode", "WizardStyle", "LicenseFile", "InfoBeforeFile", "Setup", "Files", "Icons", "Run", "Registry", "Tasks", "Languages", "Components", "Types", "Dirs", "Code", "Source", "DestDir", "DestName", "Flags", "Filename", "Parameters", "WorkingDir", "Name", "Value", "Root", "Subkey", "Type", "Section", "Check", "function", "procedure", "begin", "end", "var", "if", "then", "else", "for", "to", "do", "while", "case", "of", "const", "array", "Exit", "Result", "True", "False"),
		Variables: true, Calls: true, Directives: false, Operators: "=<>+-*/&|!.:",
	}))

	out = append(out, xBase("CoffeeScript", "#", []string{".coffee", ".litcoffee"}, editor.LexerRules{
		BlockComments: [][2]string{{"###", "###"}},
		Strings: []editor.StringRule{
			{Open: `"""`, Close: `"""`, Escape: '\\', Multiline: true, InterpolationOpen: "#{", InterpolationClose: "}"},
			{Open: `'''`, Close: `'''`, Multiline: true},
			{Open: `"`, Close: `"`, Escape: '\\', InterpolationOpen: "#{", InterpolationClose: "}"},
			{Open: `'`, Close: `'`, Escape: '\\'},
		},
		Words: xWords(editor.TokenKeyword, "if", "unless", "else", "then", "switch", "when", "for", "in", "of", "by", "while", "until", "loop", "do", "return", "break", "continue", "throw", "try", "catch", "finally", "class", "extends", "super", "this", "new", "delete", "typeof", "instanceof", "in", "of", "and", "or", "not", "is", "isnt", "yes", "no", "on", "off", "true", "false", "null", "undefined", "import", "export", "from", "as", "await", "async", "yield"),
		Calls: true, CapitalTypes: true, Decorator: '@',
	}))

	out = append(out, xBase("ActionScript", "//", []string{".as"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}},
		Words:         xWords(editor.TokenKeyword, "package", "import", "class", "interface", "extends", "implements", "public", "private", "protected", "internal", "static", "final", "override", "dynamic", "native", "const", "var", "function", "get", "set", "if", "else", "for", "each", "in", "while", "do", "switch", "case", "default", "break", "continue", "return", "try", "catch", "finally", "throw", "new", "delete", "typeof", "is", "as", "this", "super", "null", "true", "false", "void", "int", "uint", "Number", "String", "Boolean", "Object", "Array", "Vector", "Function"),
		Decorator:     '@',
	}))

	out = append(out, xBase("D", "//", []string{".d", ".di"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}, {"/+", "+/"}}, NestComments: true,
		Strings: []editor.StringRule{
			{Open: "`", Close: "`", Multiline: true},
			{Open: "r\"", Close: "\"", Multiline: true},
			{Open: `"`, Close: `"`, Escape: '\\'},
		},
		Words:        xWords(editor.TokenKeyword, "module", "import", "public", "private", "protected", "package", "export", "static", "final", "const", "immutable", "shared", "inout", "ref", "out", "auto", "alias", "typedef", "enum", "struct", "union", "class", "interface", "template", "mixin", "this", "super", "new", "delete", "cast", "typeof", "typeid", "is", "in", "if", "else", "for", "foreach", "foreach_reverse", "while", "do", "switch", "case", "default", "break", "continue", "return", "goto", "try", "catch", "finally", "throw", "scope", "with", "assert", "pragma", "deprecated", "unittest", "version", "debug", "extern", "void", "bool", "byte", "ubyte", "short", "ushort", "int", "uint", "long", "ulong", "float", "double", "real", "char", "wchar", "dchar", "string", "true", "false", "null"),
		CapitalTypes: true, Calls: true, Decorator: '@',
	}))

	out = append(out, xBase("Haxe", "//", []string{".hx"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}},
		Words:         xWords(editor.TokenKeyword, "package", "import", "using", "class", "interface", "enum", "abstract", "typedef", "extends", "implements", "public", "private", "static", "inline", "dynamic", "override", "final", "extern", "macro", "function", "var", "final", "if", "else", "for", "while", "do", "switch", "case", "default", "break", "continue", "return", "try", "catch", "throw", "new", "this", "super", "null", "true", "false", "cast", "untyped", "trace", "Int", "Float", "Bool", "String", "Array", "Map", "Dynamic", "Void", "Any"),
		CapitalTypes:  true, Calls: true, Decorator: '@',
	}))

	out = append(out, xBase("Nim", "#", []string{".nim", ".nims", ".nimble"}, editor.LexerRules{
		BlockComments: [][2]string{{"#[", "]#"}}, NestComments: true,
		Strings: []editor.StringRule{
			{Open: `"""`, Close: `"""`, Multiline: true},
			{Open: `"`, Close: `"`, Escape: '\\'},
			{Open: `'`, Close: `'`, Escape: '\\'},
		},
		Words:        xWords(editor.TokenKeyword, "proc", "func", "method", "iterator", "template", "macro", "converter", "type", "object", "ref", "ptr", "var", "let", "const", "import", "from", "export", "include", "using", "if", "elif", "else", "when", "case", "of", "for", "in", "while", "block", "break", "continue", "return", "yield", "try", "except", "finally", "raise", "defer", "discard", "echo", "and", "or", "not", "xor", "shl", "shr", "div", "mod", "nil", "true", "false", "int", "float", "string", "bool", "seq", "array", "tuple", "void"),
		CapitalTypes: true, Calls: true, IdentChars: "_",
	}))

	out = append(out, xBase("Crystal", "#", []string{".cr"}, editor.LexerRules{
		BlockComments: [][2]string{{"=begin", "=end"}},
		Strings: []editor.StringRule{
			{Open: `"`, Close: `"`, Escape: '\\', InterpolationOpen: "#{", InterpolationClose: "}"},
			{Open: `'`, Close: `'`, Escape: '\\'},
		},
		Words:        xWords(editor.TokenKeyword, "def", "end", "class", "module", "struct", "enum", "lib", "fun", "macro", "if", "elsif", "else", "unless", "case", "when", "while", "until", "loop", "do", "begin", "rescue", "ensure", "return", "yield", "break", "next", "redo", "retry", "raise", "require", "include", "extend", "abstract", "private", "protected", "self", "super", "true", "false", "nil", "and", "or", "not", "in", "of", "as", "is_a?", "typeof", "sizeof", "alias", "pointerof", "spawn", "select", "with"),
		CapitalTypes: true, Calls: true, Decorator: '@',
	}))

	out = append(out, xBase("Julia", "#", []string{".jl"}, editor.LexerRules{
		BlockComments: [][2]string{{"#=", "=#"}}, NestComments: true,
		Strings: []editor.StringRule{
			{Open: `"""`, Close: `"""`, Escape: '\\', Multiline: true, InterpolationOpen: "$(", InterpolationClose: ")"},
			{Open: `"`, Close: `"`, Escape: '\\', InterpolationOpen: "$(", InterpolationClose: ")"},
			{Open: "`", Close: "`", Escape: '\\'},
		},
		Words:        xWords(editor.TokenKeyword, "function", "end", "macro", "module", "baremodule", "struct", "mutable", "abstract", "primitive", "type", "const", "global", "local", "if", "elseif", "else", "for", "while", "in", "begin", "let", "quote", "try", "catch", "finally", "throw", "return", "break", "continue", "do", "using", "import", "export", "where", "true", "false", "nothing", "missing", "NaN", "Inf", "and", "or", "not", "isa", "where"),
		CapitalTypes: true, Calls: true, Decorator: '@', IdentChars: "!",
	}))

	out = append(out, xBase("Solidity", "//", []string{".sol"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}},
		Words:         xWords(editor.TokenKeyword, "pragma", "solidity", "import", "contract", "interface", "library", "abstract", "is", "using", "for", "struct", "enum", "event", "error", "modifier", "function", "constructor", "fallback", "receive", "returns", "return", "public", "private", "internal", "external", "pure", "view", "payable", "virtual", "override", "immutable", "constant", "memory", "storage", "calldata", "if", "else", "for", "while", "do", "break", "continue", "try", "catch", "emit", "new", "delete", "this", "super", "msg", "block", "tx", "true", "false", "type", "mapping", "address", "bool", "string", "bytes", "uint", "uint256", "int", "int256", "wei", "ether", "gwei", "seconds", "minutes", "hours", "days"),
		CapitalTypes:  true, Calls: true, Decorator: '@',
	}))

	out = append(out, xBase("GDScript", "#", []string{".gd"}, editor.LexerRules{
		Strings: []editor.StringRule{
			{Open: `"""`, Close: `"""`, Escape: '\\', Multiline: true},
			{Open: `"`, Close: `"`, Escape: '\\'},
			{Open: `'`, Close: `'`, Escape: '\\'},
		},
		Words:        xWords(editor.TokenKeyword, "extends", "class_name", "class", "func", "static", "var", "const", "enum", "signal", "onready", "export", "tool", "if", "elif", "else", "for", "in", "while", "match", "break", "continue", "pass", "return", "yield", "await", "and", "or", "not", "is", "as", "self", "super", "true", "false", "null", "void", "int", "float", "bool", "String", "Vector2", "Vector3", "Color", "Node", "Node2D", "Node3D", "preload", "load", "assert", "setget", "remote", "master", "puppet", "sync"),
		CapitalTypes: true, Calls: true, Decorator: '@',
	}))

	return out
}
