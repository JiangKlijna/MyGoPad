package bowpadlang

import "github.com/egoist/mygo/ui/editor"

// extraLanguagesC covers shader languages, Thrift, Ada, Prolog, Robot
// Framework, markup clones and template languages.
func extraLanguagesC() []*editor.Language {
	var out []*editor.Language

	shaderWords := func(extra ...string) map[string]editor.TokenKind {
		base := []string{"if", "else", "for", "while", "do", "switch", "case", "default", "break", "continue", "return", "discard", "struct", "const", "uniform", "in", "out", "inout", "void", "bool", "int", "uint", "float", "double", "vec2", "vec3", "vec4", "ivec2", "ivec3", "ivec4", "uvec2", "uvec3", "uvec4", "bvec2", "bvec3", "bvec4", "mat2", "mat3", "mat4", "mat2x2", "mat3x3", "mat4x4", "sampler2D", "samplerCube", "texture", "texture2D", "sample", "true", "false"}
		return xWords(editor.TokenKeyword, append(base, extra...)...)
	}
	out = append(out, xBase("GLSL", "//", []string{".glsl", ".vert", ".frag", ".geom", ".comp", ".tesc", ".tese"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}}, Words: shaderWords("layout", "precision", "highp", "mediump", "lowp", "attribute", "varying", "flat", "smooth", "noperspective", "centroid", "invariant", "shared", "buffer", "coherent", "volatile", "restrict", "readonly", "writeonly"), Calls: true, Directives: true, Decorator: '#',
	}))
	out = append(out, xBase("WGSL", "//", []string{".wgsl"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}}, NestComments: true, Words: shaderWords("fn", "let", "var", "const", "override", "alias", "struct", "enable", "requires", "diagnostic", "workgroup", "private", "function", "storage", "uniform", "handle", "binding", "group", "location", "builtin", "stage", "vertex", "fragment", "compute", "vec2f", "vec3f", "vec4f", "vec2i", "vec3i", "vec4i", "vec2u", "vec3u", "vec4u", "mat4x4f", "array", "atomic", "ptr", "bitcast", "select", "smoothstep", "mix", "clamp", "dot", "cross", "normalize", "length", "reflect", "refract", "pow", "sin", "cos", "tan", "fract", "floor", "ceil", "abs", "min", "max"), Calls: true, Decorator: '@', CapitalTypes: true,
	}))
	out = append(out, xBase("HLSL", "//", []string{".hlsl", ".fx", ".fxh", ".hlsli"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}}, Words: shaderWords("cbuffer", "tbuffer", "register", "packoffset", "namespace", "class", "interface", "technique", "pass", "compile", "static", "inline", "groupshared", "nointerpolation", "linear", "centroid", "sample", "row_major", "column_major", "StructuredBuffer", "ByteAddressBuffer", "RWStructuredBuffer", "Texture2D", "TextureCube", "SamplerState", "float2", "float3", "float4", "float2x2", "float3x3", "float4x4", "uint2", "uint3", "uint4", "min16float", "half", "half2", "half3", "half4"), Calls: true, CapitalTypes: true, Operators: "+-*/%=&|^!<>~?:",
	}))

	out = append(out, xBase("Thrift", "//", []string{".thrift"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}},
		Words:         xWords(editor.TokenKeyword, "namespace", "include", "cpp_include", "const", "typedef", "enum", "senum", "struct", "union", "exception", "service", "extends", "oneway", "void", "bool", "byte", "i8", "i16", "i32", "i64", "double", "string", "binary", "list", "set", "map", "optional", "required", "throws", "async", "true", "false"),
		Calls:         true, CapitalTypes: true,
	}))

	out = append(out, xBase("Ada", "--", []string{".adb", ".ads", ".ada"}, editor.LexerRules{
		Words:    xWords(editor.TokenKeyword, "procedure", "function", "package", "body", "is", "begin", "end", "with", "use", "type", "subtype", "record", "null", "array", "range", "of", "in", "out", "inout", "if", "then", "elsif", "else", "case", "when", "others", "for", "loop", "while", "reverse", "exit", "return", "declare", "constant", "renames", "exception", "raise", "pragma", "private", "limited", "abstract", "tagged", "new", "this", "and", "or", "not", "xor", "mod", "rem", "abs", "true", "false", "task", "protected", "entry", "accept", "select", "delay", "requeue", "terminate", "Generic", "Integer", "Natural", "Positive", "Float", "Boolean", "String", "Character"),
		FoldCase: true, Calls: true, CapitalTypes: true,
	}))

	out = append(out, xBase("Prolog", "%", []string{".prolog", ".pro", ".plg"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}},
		Words:         xWords(editor.TokenKeyword, "is", "mod", "rem", "div", "true", "false", "fail", "not", "once", "repeat", "call", "catch", "throw", "assert", "asserta", "assertz", "retract", "retractall", "findall", "bagof", "setof", "forall", "dynamic", "discontiguous", "multifile", "module_transparent", "initialization", "include", "ensure_loaded", "use_module", "op", "write", "writeln", "format", "read", "nl", "halt"),
		Variables:     true, Calls: true, Operators: "+-*/=<>:;!&|^~?.",
	}))

	out = append(out, xBase("Robot Framework", "#", []string{".robot", ".resource"}, editor.LexerRules{
		Words:     xWords(editor.TokenKeyword, "*** Settings ***", "*** Variables ***", "*** Test Cases ***", "*** Tasks ***", "*** Keywords ***", "*** Comments ***", "Documentation", "Library", "Resource", "Variables", "Suite Setup", "Suite Teardown", "Test Setup", "Test Teardown", "Test Template", "Test Timeout", "Force Tags", "Default Tags", "Metadata", "Set Variable", "Log", "Should Be Equal", "Should Be True", "Should Contain", "Run Keyword", "Run Keyword If", "Run Keywords", "Wait Until Keyword Succeeds", "Evaluate", "Catenate", "Create List", "Create Dictionary", "IF", "ELSE", "ELSE IF", "END", "FOR", "IN", "IN RANGE", "IN ENUMERATE", "END", "WHILE", "TRY", "EXCEPT", "FINALLY", "RETURN", "BREAK", "CONTINUE", "AND", "Given", "When", "Then", "But"),
		Variables: true, Calls: true, Operators: "=<>+-*/%",
	}))

	// Markup and data languages that share a built-in tokenizer.
	for _, c := range []struct {
		base, name string
		exts       []string
		names      []string
	}{
		{"a.html", "JSP", []string{".jsp", ".jspx", ".jspf"}, nil},
		{"a.html", "ASP", []string{".asp", ".asa"}, nil},
		{"a.html", "Razor", []string{".cshtml", ".razor"}, nil},
		{"a.xml", "XAML", []string{".xaml"}, nil},
		{"a.json", "JSON Lines", []string{".jsonl", ".ndjson"}, nil},
	} {
		if l := xClone(c.base, c.name, c.exts, c.names...); l != nil {
			out = append(out, l)
		}
	}

	// Template languages with their own delimiters.
	out = append(out, xTemplate("Handlebars", []string{".hbs", ".handlebars", ".mustache"}, []xMarker{
		{"{{!--", "--}}", editor.TokenComment},
		{"{{!", "}}", editor.TokenComment},
		{"<!--", "-->", editor.TokenComment},
		{"{{{", "}}}", editor.TokenTag},
		{"{{", "}}", editor.TokenTag},
	}))
	out = append(out, xTemplate("Twig", []string{".twig"}, []xMarker{
		{"{#", "#}", editor.TokenComment},
		{"{{", "}}", editor.TokenTag},
		{"{%", "%}", editor.TokenKeyword},
	}))
	out = append(out, xTemplate("Liquid", []string{".liquid"}, []xMarker{
		{"{%", "%}", editor.TokenKeyword},
		{"{{", "}}", editor.TokenTag},
	}))

	return out
}
