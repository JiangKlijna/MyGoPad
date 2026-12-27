package bowpadlang

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

// customLanguages extends MyGo's built-in syntax highlighting with common
// formats BowPad highlights that MyGo does not ship. They are matched before
// the built-ins, by extension or exact file name.
var customLanguages = buildCustomLanguages()

func buildCustomLanguages() []*editor.Language {
	words := func(kind editor.TokenKind, list ...string) map[string]editor.TokenKind {
		m := make(map[string]editor.TokenKind, len(list))
		for _, w := range list {
			m[w] = kind
		}
		return m
	}
	mergeWords := func(parts ...map[string]editor.TokenKind) map[string]editor.TokenKind {
		out := map[string]editor.TokenKind{}
		for _, p := range parts {
			for k, v := range p {
				out[k] = v
			}
		}
		return out
	}
	mustLexer := func(r editor.LexerRules) editor.Tokenizer {
		t, err := editor.NewLexer(r)
		if err != nil {
			panic(err)
		}
		return t
	}
	cBrackets := []editor.BracketPair{{Open: "(", Close: ")"}, {Open: "[", Close: "]"}, {Open: "{", Close: "}"}}
	base := func(name, comment string, exts []string, rules editor.LexerRules) *editor.Language {
		if comment != "" && len(rules.LineComments) == 0 {
			rules.LineComments = []string{comment}
		}
		if rules.Operators == "" {
			rules.Operators = "+-*/%=&|^!<>~?:."
		}
		if len(rules.Strings) == 0 {
			rules.Strings = []editor.StringRule{{Open: `"`, Close: `"`, Escape: '\\'}, {Open: "'", Close: "'", Escape: '\\'}}
		}
		return &editor.Language{
			Name: name, Extensions: exts, LineComment: comment,
			Tokenizer: mustLexer(rules), Brackets: cBrackets,
		}
	}

	var out []*editor.Language

	// Batch files.
	batchWords := words(editor.TokenKeyword, "@echo", "set", "if", "else", "for", "in", "do", "goto", "call", "exit", "rem", "not", "exist", "defined", "setlocal", "endlocal", "shift", "pause", "echo", "cd", "pushd", "popd", "start")
	for _, k := range []string{"on", "off", "errorlevel", "equ", "neq", "lss", "leq", "gtr", "geq"} {
		batchWords[strings.ToUpper(k)] = editor.TokenKeyword
		batchWords[k] = editor.TokenKeyword
	}
	batch := base("Batch", "REM", []string{".bat", ".cmd"}, editor.LexerRules{
		LineComments: []string{"REM", "rem", "Rem", "::"},
		Words:        batchWords, FoldCase: true, Variables: true, Calls: true,
	})
	out = append(out, batch)

	// PowerShell.
	ps := base("PowerShell", "#", []string{".ps1", ".psm1", ".psd1"}, editor.LexerRules{
		BlockComments: [][2]string{{"<#", "#>"}},
		Strings: []editor.StringRule{
			{Open: `"`, Close: `"`, Escape: '`', Variables: true},
			{Open: `'`, Close: `'`, Escape: '`'},
		},
		Words:     words(editor.TokenKeyword, "function", "param", "if", "elseif", "else", "switch", "foreach", "for", "while", "do", "until", "break", "continue", "return", "try", "catch", "finally", "throw", "class", "enum", "filter", "begin", "process", "end", "in", "where", "select", "sort", "measure", "echo", "write-host", "write-output", "get-childitem", "get-content", "set-content", "new-object", "import-module"),
		Variables: true, Calls: true, IdentChars: "-", Decorator: 0,
	})
	ps.LineComment = "#"
	out = append(out, ps)

	// Visual Basic / VBScript.
	vb := base("Visual Basic", "'", []string{".vb", ".vbs", ".bas", ".frm", ".cls"}, editor.LexerRules{
		Words:    words(editor.TokenKeyword, "dim", "as", "sub", "function", "end", "if", "then", "else", "elseif", "for", "to", "next", "each", "in", "while", "wend", "do", "loop", "until", "select", "case", "with", "set", "let", "const", "byval", "byref", "optional", "class", "module", "public", "private", "protected", "friend", "new", "nothing", "true", "false", "and", "or", "not", "xor", "mod", "is", "call", "exit", "on", "error", "goto", "resume", "redim", "preserve", "option", "explicit", "strict", "property", "get", "return", "try", "catch", "finally", "throw", "inherits", "implements", "namespace", "imports", "me", "mybase"),
		FoldCase: true, Calls: true,
	})
	out = append(out, vb)

	// x86 assembly.
	asm := base("Assembly", ";", []string{".asm", ".nasm", ".masm"}, editor.LexerRules{
		Words: mergeWords(
			words(editor.TokenKeyword, "mov", "add", "sub", "mul", "imul", "div", "idiv", "inc", "dec", "and", "or", "xor", "not", "neg", "shl", "shr", "sar", "sal", "rol", "ror", "cmp", "test", "jmp", "je", "jne", "jz", "jnz", "jg", "jge", "jl", "jle", "ja", "jae", "jb", "jbe", "call", "ret", "push", "pop", "lea", "nop", "int", "syscall", "loop", "rep", "movs", "stos", "lods", "cmps", "scas"),
			words(editor.TokenConstant, "eax", "ebx", "ecx", "edx", "esi", "edi", "esp", "ebp", "rax", "rbx", "rcx", "rdx", "rsi", "rdi", "rsp", "rbp", "r8", "r9", "r10", "r11", "r12", "r13", "r14", "r15", "ax", "bx", "cx", "dx", "al", "bl", "cl", "dl", "ah", "bh", "ch", "dh"),
		),
		FoldCase: true, Calls: true, Directives: false,
	})
	asm.LineComment = ";"
	out = append(out, asm)

	// LaTeX.
	tex := base("LaTeX", "%", []string{".tex", ".sty", ".cls", ".bib"}, editor.LexerRules{
		Words: mergeWords(
			words(editor.TokenKeyword, `\documentclass`, `\usepackage`, `\begin`, `\end`, `\section`, `\subsection`, `\subsubsection`, `\paragraph`, `\chapter`, `\title`, `\author`, `\date`, `\maketitle`, `\label`, `\ref`, `\cite`, `\bibliography`, `\bibliographystyle`, `\input`, `\include`, `\newcommand`, `\renewcommand`, `\def`, `\let`, `\item`, `\textbf`, `\textit`, `\emph`, `\underline`, `\texttt`, `\frac`, `\sqrt`, `\sum`, `\int`, `\left`, `\right`, `\times`, `\cdot`, `\infty`, `\alpha`, `\beta`, `\gamma`, `\delta`, `\epsilon`, `\lambda`, `\mu`, `\pi`, `\sigma`, `\omega`),
		),
		IdentChars: `\`, Calls: false,
	})
	tex.LineComment = "%"
	out = append(out, tex)

	// Groovy / Gradle, close enough to Java's C-like syntax.
	groovy := base("Groovy", "//", []string{".groovy", ".gradle", ".gvy"}, editor.LexerRules{
		BlockComments: [][2]string{{"/*", "*/"}},
		Strings: []editor.StringRule{
			{Open: `"""`, Close: `"""`, Escape: '\\', Multiline: true, InterpolationOpen: "${", InterpolationClose: "}"},
			{Open: `'''`, Close: `'''`, Multiline: true},
			{Open: `"`, Close: `"`, Escape: '\\', Variables: true},
			{Open: `'`, Close: `'`, Escape: '\\'},
		},
		Words: words(editor.TokenKeyword, "package", "import", "class", "interface", "trait", "enum", "extends", "implements", "def", "var", "val", "final", "static", "public", "private", "protected", "abstract", "if", "else", "for", "while", "do", "switch", "case", "default", "break", "continue", "return", "try", "catch", "finally", "throw", "throws", "new", "this", "super", "null", "true", "false", "in", "as", "instanceof", "assert", "void", "int", "long", "double", "float", "boolean", "char", "byte", "short", "String", "List", "Map", "Set"),
		Calls: true, CapitalTypes: true, Decorator: '@',
	})
	out = append(out, groovy)

	// Pascal / Delphi.
	pascal := base("Pascal", "//", []string{".pas", ".pp", ".dpr", ".lpr", ".dfm"}, editor.LexerRules{
		BlockComments: [][2]string{{"{", "}"}, {"(*", "*)"}},
		Words:         words(editor.TokenKeyword, "program", "unit", "uses", "interface", "implementation", "initialization", "finalization", "begin", "end", "var", "const", "type", "procedure", "function", "constructor", "destructor", "class", "record", "object", "interface", "if", "then", "else", "case", "of", "for", "to", "downto", "do", "while", "repeat", "until", "with", "try", "except", "finally", "raise", "array", "set", "file", "string", "integer", "boolean", "real", "char", "true", "false", "nil", "and", "or", "not", "xor", "div", "mod", "in", "is", "as", "public", "private", "protected", "published", "property", "inherited", "out"),
		FoldCase:      true, Calls: true,
	})
	out = append(out, pascal)

	// Fortran.
	fortran := base("Fortran", "!", []string{".f90", ".f95", ".f03", ".f08", ".for", ".f"}, editor.LexerRules{
		Words:    words(editor.TokenKeyword, "program", "module", "use", "implicit", "none", "contains", "subroutine", "function", "end", "if", "then", "else", "elseif", "endif", "do", "enddo", "while", "select", "case", "type", "class", "integer", "real", "complex", "logical", "character", "dimension", "allocatable", "intent", "in", "out", "inout", "parameter", "call", "return", "stop", "print", "write", "read", "open", "close", "format", "continue", "cycle", "exit", "where", "forall", "associate", "block", "result", "recursive", "pure", "elemental", "public", "private"),
		FoldCase: true, Calls: true,
	})
	out = append(out, fortran)

	// CMake.
	cmake := base("CMake", "#", []string{".cmake"}, editor.LexerRules{
		Words:    words(editor.TokenKeyword, "cmake_minimum_required", "project", "add_executable", "add_library", "target_link_libraries", "target_include_directories", "target_compile_features", "set", "unset", "option", "if", "elseif", "else", "endif", "foreach", "endforeach", "while", "endwhile", "function", "endfunction", "macro", "endmacro", "include", "find_package", "install", "message", "configure_file", "add_subdirectory", "file", "string", "list", "math", "return", "break", "continue"),
		FoldCase: true, Calls: true, Variables: true,
	})
	cmake.Filenames = []string{"CMakeLists.txt"}
	out = append(out, cmake)

	// AWK / sed scripts.
	awk := base("AWK", "#", []string{".awk", ".sed"}, editor.LexerRules{
		Words:    words(editor.TokenKeyword, "BEGIN", "END", "if", "else", "while", "for", "do", "break", "continue", "next", "exit", "function", "return", "print", "printf", "getline", "in", "delete", "sed", "s", "y", "d", "p", "q", "a", "i", "c"),
		FoldCase: false, Variables: true, Calls: true,
	})
	out = append(out, awk)

	// Windows registry files.
	reg := base("Registry", ";", []string{".reg"}, editor.LexerRules{
		Strings: []editor.StringRule{{Open: `"`, Close: `"`, Escape: '\\'}},
		Words:   words(editor.TokenKeyword, "REGEDIT4", "dword", "hex"),
	})
	reg.Brackets = nil
	out = append(out, reg)

	// NSIS installers.
	nsis := base("NSIS", ";", []string{".nsi", ".nsh"}, editor.LexerRules{
		LineComments: []string{";", "#"},
		Words:        words(editor.TokenKeyword, "Name", "OutFile", "InstallDir", "RequestExecutionLevel", "Page", "PageEx", "Section", "SectionEnd", "Function", "FunctionEnd", "SetOutPath", "File", "WriteRegStr", "WriteRegDWORD", "DeleteRegKey", "CreateShortCut", "ExecWait", "ExecShell", "MessageBox", "IfFileExists", "StrCmp", "StrCpy", "IntOp", "Goto", "Return", "Call", "Quit", "SilentInstall", "SetShellVarContext", "SetCompressor", "Unicode", "Var", "!define", "!include", "!macro", "!macroend", "!ifdef", "!endif"),
		FoldCase:     true, Variables: true, Calls: true,
	})
	out = append(out, nsis)

	// Nginx configuration files (nginx.conf and any file name containing it).
	nginx := base("Nginx", "#", nil, editor.LexerRules{
		Strings: []editor.StringRule{
			{Open: `"`, Close: `"`, Escape: '\\', Variables: true},
			{Open: `'`, Close: `'`, Escape: '\\', Variables: true},
		},
		Words: mergeWords(
			words(editor.TokenKeyword,
				"events", "http", "server", "location", "upstream", "stream", "mail", "map", "geo", "types", "if", "limit_except",
				"listen", "server_name", "root", "alias", "index", "error_page", "try_files", "return", "rewrite", "rewrite_log",
				"proxy_pass", "proxy_set_header", "proxy_redirect", "proxy_http_version", "proxy_buffering", "proxy_cache",
				"proxy_connect_timeout", "proxy_read_timeout", "proxy_send_timeout",
				"fastcgi_pass", "fastcgi_param", "fastcgi_index", "uwsgi_pass", "scgi_pass", "grpc_pass",
				"include", "add_header", "expires", "access_log", "error_log", "log_format", "open_file_cache",
				"sendfile", "tcp_nopush", "tcp_nodelay", "keepalive_timeout", "keepalive_requests",
				"gzip", "gzip_types", "gzip_min_length", "gzip_comp_level",
				"client_max_body_size", "client_body_timeout", "client_header_timeout", "large_client_header_buffers",
				"ssl_certificate", "ssl_certificate_key", "ssl_protocols", "ssl_ciphers", "ssl_session_cache", "ssl_session_timeout",
				"worker_processes", "worker_connections", "worker_rlimit_nofile", "user", "pid", "daemon", "master_process",
				"default_type", "types_hash_max_size", "server_tokens", "charset", "source_charset",
				"autoindex", "autoindex_exact_size", "autoindex_localtime", "allow", "deny",
				"auth_basic", "auth_basic_user_file", "satisfy", "internal",
				"limit_req", "limit_req_zone", "limit_conn", "limit_conn_zone", "set", "break",
				"uninitialized_variable_warn", "resolver", "resolver_timeout"),
			words(editor.TokenConstant, "on", "off", "true", "false", "GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS", "PATCH"),
		),
		Variables: true, Calls: false, Operators: "=~*^!<>+-",
	})
	nginx.Filenames = []string{"nginx.conf"}
	out = append(out, nginx)

	// BowPad's Diff/Patch lexer (Lexilla LexDiff) replaces MyGo's built-in
	// Git-oriented Diff tokenizer, and Lexilla LexJSON replaces MyGo's JSON
	// tokenizer with BowPad's [SCLEX_JSON] styles.
	out = append(out, bowPadDiffLanguage(), bowPadJSONLanguage(), bowPadIniLanguage())
	if md := bowPadMarkdownLanguage(); md != nil {
		out = append(out, md)
	}

	// Extra rule-based languages and template tokenizers live in
	// languages_extra*.go to keep this table readable.
	out = append(out, extraLanguages()...)

	// CMakeLists.txt and a few other names handled above. Lower-case
	// extensions are matched by editor.LanguageFor.
	for _, l := range out {
		for i, e := range l.Extensions {
			l.Extensions[i] = strings.ToLower(e)
		}
	}
	return out
}

// languageAliases maps common alternate names to MyGo's built-in names.
var languageAliases = map[string]string{
	"golang": "go", "js": "javascript", "node": "javascript", "mjs": "javascript", "cjs": "javascript",
	"ts": "typescript", "py": "python", "python3": "python", "rs": "rust", "cxx": "c++", "cc": "c++",
	"csharp": "c#", "cs": "c#", "sh": "shell", "bash": "shell", "zsh": "shell", "yml": "yaml",
	"md": "markdown", "htm": "html", "jsonc": "json", "docker": "dockerfile", "make": "makefile",
	"proto": "protobuf", "gql": "graphql", "tf": "hcl", "terraform": "hcl", "rb": "ruby", "pl": "perl",
	"ps": "powershell", "pwsh": "powershell", "vb": "visual basic", "vba": "visual basic", "vbs": "visual basic",
	"bat": "batch", "cmd": "batch", "asm": "assembly", "nasm": "assembly", "tex": "latex", "latex": "latex",
	"pas": "pascal", "delphi": "pascal", "f90": "fortran", "cmake": "cmake", "awk": "awk", "sed": "awk",
}

// languageByToken finds a custom language by extension, file name or name.
func languageByToken(token string) *editor.Language {
	token = strings.ToLower(strings.TrimSpace(token))
	if token == "" {
		return nil
	}
	findCustom := func(t string) *editor.Language {
		for _, l := range customLanguages {
			if strings.ToLower(l.Name) == t {
				return l
			}
			for _, e := range l.Extensions {
				if e == "."+t || e == t {
					return l
				}
			}
			for _, f := range l.Filenames {
				if strings.EqualFold(f, t) {
					return l
				}
			}
		}
		return nil
	}
	// Custom languages include BowPad wrappers around built-ins (Makefile
	// IDEOL, SQL*Plus), so they take precedence over the built-in lookup.
	if l := findCustom(token); l != nil {
		return l
	}
	if l := editor.LanguageNamed(token); l != nil {
		return l
	}
	if alias, ok := languageAliases[token]; ok {
		if l := findCustom(alias); l != nil {
			return l
		}
		if l := editor.LanguageNamed(alias); l != nil {
			return l
		}
	}
	return nil
}

// languageForFile chooses the syntax language for a file, checking custom
// languages first, then MyGo's built-ins and shebang interpreters. It returns
// nil for plain text.
func languageForFile(filename, text string) *editor.Language {
	base := strings.ToLower(filepath.Base(strings.ReplaceAll(filename, "\\", "/")))
	ext := strings.ToLower(filepath.Ext(base))
	if filename != "" {
		// Nginx configurations are often renamed (my-nginx.conf, site.nginx.conf,
		// nginx.conf.bak); any base name containing "nginx.conf" uses Nginx.
		if strings.Contains(base, "nginx.conf") {
			if l := languageByToken("nginx"); l != nil {
				return l
			}
		}
		for _, l := range customLanguages {
			for _, f := range l.Filenames {
				if strings.EqualFold(f, base) {
					return l
				}
			}
		}
		for _, l := range customLanguages {
			if slices.Contains(l.Extensions, ext) {
				return l
			}
		}
	}
	if l := editor.LanguageForText(filename, text); l != nil {
		return l
	}
	if filename != "" {
		if l := languageByToken(ext); l != nil {
			return l
		}
	}
	return nil
}

// languageForBuffer picks the language for path from a buffer without
// copying the whole text out: the file name settles most cases, and otherwise
// only the first line is needed for a #! interpreter.
func languageForBuffer(filename string, buf *editor.Buffer) *editor.Language {
	if l := languageForFile(filename, ""); l != nil {
		return l
	}
	if buf != nil && buf.LineCount() > 0 {
		return languageForFile(filename, buf.Line(0))
	}
	return nil
}

// languageName returns the display name of a language, "Plain Text" for nil.
func languageName(l *editor.Language) string {
	if l == nil {
		return "Plain Text"
	}
	return l.Name
}

// languageNames returns every language name offered in menus, plain text
// first, then built-in languages, then the custom ones, sorted.
func languageNames() []string {
	seen := map[string]bool{"Plain Text": true}
	out := []string{"Plain Text"}
	add := func(name string) {
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	for _, l := range editor.Languages() {
		add(l.Name)
	}
	for _, l := range customLanguages {
		add(l.Name)
	}
	slices.Sort(out[1:])
	return out
}

// Exported API used by the editor application.
var CustomLanguages = customLanguages

func LanguageForFile(filename, text string) *editor.Language { return languageForFile(filename, text) }
func LanguageForBuffer(filename string, buf *editor.Buffer) *editor.Language {
	return languageForBuffer(filename, buf)
}
func LanguageByToken(token string) *editor.Language { return languageByToken(token) }
func LanguageName(l *editor.Language) string        { return languageName(l) }
func LanguageNames() []string                       { return languageNames() }
