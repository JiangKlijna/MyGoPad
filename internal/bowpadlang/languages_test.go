package bowpadlang

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestLanguageDetection(t *testing.T) {
	cases := []struct {
		file string
		want string
	}{
		{"main.go", "Go"},
		{"app.tsx", "TypeScript"},
		{"index.html", "HTML"},
		{"style.css", "CSS"},
		{"README.md", "Markdown"},
		{"deploy.sh", "Shell"},
		{"build.bat", "Batch"},
		{"setup.cmd", "Batch"},
		{"script.ps1", "PowerShell"},
		{"Module1.vb", "Visual Basic"},
		{"boot.asm", "Assembly"},
		{"paper.tex", "LaTeX"},
		{"build.gradle", "Groovy"},
		{"unit1.pas", "Pascal"},
		{"solver.f90", "Fortran"},
		{"CMakeLists.txt", "CMake"},
		{"CMakeLists.txt", "CMake"},
		{"process.awk", "AWK"},
		{"keys.reg", "Registry"},
		{"installer.nsi", "NSIS"},
		{"script.pl", "Perl"},
		{"Main.hs", "Haskell"},
		{"app.ex", "Elixir"},
		{"server.erl", "Erlang"},
		{"core.clj", "Clojure"},
		{"init.el", "Lisp"},
		{"parser.ml", "OCaml"},
		{"Program.fs", "F#"},
		{"counter.vhd", "VHDL"},
		{"top.sv", "Verilog"},
		{"legacy.cob", "COBOL"},
		{"tool.tcl", "Tcl"},
		{"macro.au3", "AutoIt"},
		{"setup.iss", "Inno Setup"},
		{"app.coffee", "CoffeeScript"},
		{"Main.as", "ActionScript"},
		{"engine.d", "D"},
		{"Game.hx", "Haxe"},
		{"main.nim", "Nim"},
		{"worker.cr", "Crystal"},
		{"model.jl", "Julia"},
		{"Token.sol", "Solidity"},
		{"player.gd", "GDScript"},
		{"shader.frag", "GLSL"},
		{"compute.wgsl", "WGSL"},
		{"light.hlsl", "HLSL"},
		{"api.thrift", "Thrift"},
		{"main.adb", "Ada"},
		{"rules.plg", "Prolog"},
		{"tests.robot", "Robot Framework"},
		{"index.jsp", "JSP"},
		{"default.asp", "ASP"},
		{"Index.cshtml", "Razor"},
		{"MainWindow.xaml", "XAML"},
		{"data.jsonl", "JSON Lines"},
		{"card.hbs", "Handlebars"},
		{"page.twig", "Twig"},
		{"theme.liquid", "Liquid"},
		{"Dockerfile", "Dockerfile"},
		{"Makefile", "Makefile"},
		{"notes.unknown", ""},
		// Plain .txt files use the Log highlighting (date/level/number colors).
		{"plain.txt", "Log"},
		{"app.log", "Log"},
	}
	for _, tc := range cases {
		lang := languageForFile(tc.file, "")
		got := ""
		if lang != nil {
			got = lang.Name
		}
		if got != tc.want {
			t.Errorf("languageForFile(%q) = %q, want %q", tc.file, got, tc.want)
		}
	}
	// Shebang detection still works for extensionless scripts.
	if got := languageName(languageForFile("script", "#!/usr/bin/env python3\nprint(1)\n")); got != "Python" {
		t.Errorf("shebang language = %q, want Python", got)
	}
}

func TestLanguageNamesAndAliases(t *testing.T) {
	names := languageNames()
	if names[0] != "Plain Text" {
		t.Errorf("first language = %q, want Plain Text", names[0])
	}
	if !slices.IsSorted(names[1:]) {
		t.Errorf("language names after Plain Text are not sorted: %v", names)
	}
	seen := map[string]bool{}
	for _, n := range names {
		if seen[n] {
			t.Errorf("duplicate language name %q", n)
		}
		seen[n] = true
	}
	for _, want := range []string{"Go", "JavaScript", "TypeScript", "Python", "Rust", "Batch", "PowerShell", "Visual Basic", "LaTeX", "Pascal", "Fortran", "CMake", "Groovy", "Registry", "NSIS"} {
		if !slices.Contains(names, want) {
			t.Errorf("languageNames() is missing %q", want)
		}
	}
	// Aliases resolve to both built-in and custom languages.
	for token, want := range map[string]string{
		"golang": "Go", "ts": "TypeScript", "py": "Python", "bat": "Batch",
		"pwsh": "PowerShell", "vba": "Visual Basic", "tex": "LaTeX",
		"delphi": "Pascal", "f90": "Fortran", "cmake": "CMake",
	} {
		got := languageName(languageByToken(token))
		if got != want {
			t.Errorf("languageByToken(%q) = %q, want %q", token, got, want)
		}
	}
	if l := languageByToken("Plain Text"); l != nil {
		t.Errorf("Plain Text should map to nil, got %v", l)
	}
}

func TestExtendedLanguageCoverage(t *testing.T) {
	n := len(languageNames()) - 1 // minus Plain Text
	if n < 80 {
		t.Errorf("only %d syntax languages registered, want at least 80", n)
	}
	exts := map[string]bool{}
	names := map[string]bool{}
	for _, l := range editor.Languages() {
		for _, e := range l.Extensions {
			exts[e] = true
		}
		for _, f := range l.Filenames {
			names[f] = true
		}
	}
	for _, l := range customLanguages {
		for _, e := range l.Extensions {
			exts[e] = true
		}
		for _, f := range l.Filenames {
			names[f] = true
		}
	}
	t.Logf("%d syntax languages, %d extensions, %d exact file names", n, len(exts), len(names))
}

func TestTemplateAndShaderHighlighting(t *testing.T) {
	hbs := languageForFile("card.hbs", "")
	toks, _ := hbs.Tokenizer.Tokenize("<div>{{name}}</div>", 0, nil)
	hasTag, hasText := false, false
	for _, tok := range toks {
		if tok.Kind == editor.TokenTag {
			hasTag = true
		}
		if tok.Kind == editor.TokenText {
			hasText = true
		}
	}
	if !hasTag || !hasText {
		t.Errorf("Handlebars tokens tag=%v text=%v: %+v", hasTag, hasText, toks)
	}
	twig := languageForFile("page.twig", "")
	toks, _ = twig.Tokenizer.Tokenize("{% if x %}{{ x }}{# note #}", 0, nil)
	kinds := map[editor.TokenKind]bool{}
	for _, tok := range toks {
		kinds[tok.Kind] = true
	}
	if !kinds[editor.TokenKeyword] || !kinds[editor.TokenTag] || !kinds[editor.TokenComment] {
		t.Errorf("Twig tokens missing kinds: %+v", toks)
	}
	glsl := languageForFile("shader.frag", "")
	toks, _ = glsl.Tokenizer.Tokenize("uniform vec3 color; void main() { gl_FragColor = vec4(color, 1.0); }", 0, nil)
	hasKeyword := false
	for _, tok := range toks {
		if tok.Kind == editor.TokenKeyword {
			hasKeyword = true
		}
	}
	if !hasKeyword {
		t.Errorf("GLSL keyword not highlighted: %+v", toks)
	}
	m := languageForFile("worker.cr", "")
	toks, _ = m.Tokenizer.Tokenize("def hello(name : String)", 0, nil)
	if len(toks) == 0 {
		t.Errorf("Crystal tokenizer returned no tokens")
	}
}

func TestCustomLanguageHighlighting(t *testing.T) {
	// Batch keywords should tokenize as keywords.
	l := languageForFile("build.bat", "")
	toks, _ := l.Tokenizer.Tokenize("@echo off", 0, nil)
	foundKeyword := false
	for _, tok := range toks {
		if tok.Kind == editor.TokenKeyword {
			foundKeyword = true
		}
	}
	if !foundKeyword {
		t.Errorf("Batch tokenizer found no keyword in %+v", toks)
	}
	// PowerShell variables and keywords.
	l = languageForFile("run.ps1", "")
	toks, _ = l.Tokenizer.Tokenize("if ($x -eq 1) { Write-Host \"hi\" }", 0, nil)
	foundVar, foundKeyword, foundString := false, false, false
	for _, tok := range toks {
		switch tok.Kind {
		case editor.TokenVariable:
			foundVar = true
		case editor.TokenKeyword:
			foundKeyword = true
		case editor.TokenString:
			foundString = true
		}
	}
	if !foundKeyword || !foundVar || !foundString {
		t.Errorf("PowerShell tokens keyword=%v variable=%v string=%v: %+v", foundKeyword, foundVar, foundString, toks)
	}
	// LaTeX has no // comments, % starts one.
	l = languageForFile("paper.tex", "")
	toks, _ = l.Tokenizer.Tokenize(`\section{Intro} % a comment`, 0, nil)
	hasComment := false
	for _, tok := range toks {
		if tok.Kind == editor.TokenComment {
			hasComment = true
		}
	}
	if !hasComment {
		t.Errorf("LaTeX comment not highlighted: %+v", toks)
	}
}
