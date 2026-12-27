package bowpadlang

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestNginxLanguageDetection(t *testing.T) {
	for _, name := range []string{
		"nginx.conf",
		"conf/nginx.conf",
		"my-nginx.conf",
		"site.nginx.conf.bak",
		`C:\etc\NGINX.CONF`,
	} {
		if got := languageName(languageForFile(name, "")); got != "Nginx" {
			t.Errorf("languageForFile(%q) = %q, want Nginx", name, got)
		}
	}
	for _, name := range []string{"app.conf", "nginx.txt", "nginxconf"} {
		if got := languageName(languageForFile(name, "")); got == "Nginx" {
			t.Errorf("languageForFile(%q) unexpectedly chose Nginx", name)
		}
	}
	lang := languageByToken("Nginx")
	if lang == nil {
		t.Fatal("Nginx language not registered")
	}
	toks, _ := tokenizeLine(t, lang, `server_name example.com; # note`, 0)
	if !hasTokenKind(toks, "server_name", editor.TokenKeyword) {
		t.Errorf("server_name token = %+v, want keyword", toks)
	}
	if !hasTokenKind(toks, "# note", editor.TokenComment) {
		t.Errorf("comment token = %+v, want comment", toks)
	}
	toks, _ = tokenizeLine(t, lang, `proxy_set_header Host $host;`, 0)
	if !hasTokenKind(toks, "proxy_set_header", editor.TokenKeyword) || !hasTokenKind(toks, "$host", editor.TokenVariable) {
		t.Errorf("proxy_set_header/$host tokens = %+v", toks)
	}
}
