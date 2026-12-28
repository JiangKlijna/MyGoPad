package plugins

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestEnsureCreatesDefaultPluginsOnFirstRun(t *testing.T) {
	dir := t.TempDir()
	list, err := Ensure(dir)
	if err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("first run created %d plugins, want 3: %+v", len(list), list)
	}
	names := map[string]Plugin{}
	for _, p := range list {
		names[p.Name] = p
	}
	jsonP, ok := names["Format JSON"]
	if !ok || jsonP.Script == "" || jsonP.Icon != "code" || jsonP.Color == "" {
		t.Errorf("Format JSON default = %+v, ok=%v", jsonP, ok)
	}
	dateP, ok := names["Date"]
	if !ok || !strings.Contains(dateP.Script, "runCommand") || !strings.Contains(dateP.Script, "date") ||
		!strings.Contains(dateP.Script, "getOS") || !strings.Contains(dateP.Script, "insertText") || dateP.Icon != "clock" {
		t.Errorf("Date default = %+v, ok=%v", dateP, ok)
	}
	ipP, ok := names["Public IP"]
	if !ok || !strings.Contains(ipP.Script, "httpGet") || !strings.Contains(ipP.Script, "ifconfig.me") ||
		!strings.Contains(ipP.Script, "insertText") || ipP.Icon != "globe" || ipP.Color == "" {
		t.Errorf("Public IP default = %+v, ok=%v", ipP, ok)
	}
	// Files live in one folder per plugin: plugin.json + plugin.js.
	for _, p := range list {
		folder := filepath.Join(Dir(dir), p.ID)
		if _, err := os.Stat(filepath.Join(folder, "plugin.json")); err != nil {
			t.Errorf("%s missing plugin.json: %v", p.ID, err)
		}
		if _, err := os.Stat(filepath.Join(folder, "plugin.js")); err != nil {
			t.Errorf("%s missing plugin.js: %v", p.ID, err)
		}
	}
	// A second launch loads the same plugins without duplicating them.
	again, err := Ensure(dir)
	if err != nil || len(again) != 3 {
		t.Fatalf("second Ensure = %d plugins, err=%v", len(again), err)
	}
	// Deleting a default plugin must not recreate it on the next launch.
	if err := Delete(dir, jsonP.ID); err != nil {
		t.Fatal(err)
	}
	after, err := Ensure(dir)
	if err != nil || len(after) != 2 {
		t.Fatalf("after deleting Format JSON: %+v, err=%v", after, err)
	}
	for _, p := range after {
		if p.Name == "Format JSON" {
			t.Error("deleted default Format JSON was recreated")
		}
	}
}

func TestEnsureUpgradesDefaultsAndReplacesGoFmt(t *testing.T) {
	dir := t.TempDir()
	// Simulate an older installation: Format JSON and the old default Go fmt
	// folder exist without a .defaults.json marker; Public IP and Date are new.
	if err := os.MkdirAll(Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	defaults := DefaultPlugins()
	if _, err := Save(dir, "", defaults[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := Save(dir, "", Plugin{Name: "Go fmt", Script: "function Execute() { return true; }", Icon: "terminal"}); err != nil {
		t.Fatal(err)
	}
	list, err := Ensure(dir)
	if err != nil {
		t.Fatalf("Ensure upgrade: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("upgrade has %d plugins, want 3: %+v", len(list), list)
	}
	names := map[string]bool{}
	for _, p := range list {
		names[p.Name] = true
	}
	if names["Go fmt"] {
		t.Error("old default Go fmt should be replaced by Date")
	}
	for _, want := range []string{"Format JSON", "Date", "Public IP"} {
		if !names[want] {
			t.Errorf("upgrade missing default %q: %+v", want, list)
		}
	}
	// Deleting a default after the upgrade keeps it deleted on later launches.
	var dateID string
	for _, p := range list {
		if p.Name == "Date" {
			dateID = p.ID
		}
	}
	if err := Delete(dir, dateID); err != nil {
		t.Fatal(err)
	}
	after, err := Ensure(dir)
	if err != nil || len(after) != 2 {
		t.Fatalf("after deleting upgraded default: %d plugins, err=%v", len(after), err)
	}
}

func TestDateDefaultPluginInsertsCommandOutput(t *testing.T) {
	dateP := DefaultPlugins()[1]
	var gotCmd, gotInput string
	res, err := Execute(dateP, Context{
		Text: "today: ", Cursor: 7, SelectionStart: -1, SelectionEnd: -1,
		RunCommand: func(command, input, dir string) (CommandResult, error) {
			gotCmd, gotInput = command, input
			return CommandResult{Code: 0, Stdout: "2026-12-28 21:30:00\n"}, nil
		},
	})
	if err != nil || !res.Success {
		t.Fatalf("Date plugin failed: res=%+v err=%v", res, err)
	}
	if runtime.GOOS == "windows" {
		if !strings.HasPrefix(gotCmd, "powershell ") || !strings.Contains(gotCmd, "InvariantCulture") ||
			!strings.Contains(gotCmd, "yyyy-MM-dd HH:mm:ss") || strings.Contains(gotCmd, "ddd") {
			t.Errorf("Date Windows command = %q, want PowerShell numeric yyyy-MM-dd HH:mm:ss format", gotCmd)
		}
	} else {
		if !strings.HasPrefix(gotCmd, "LC_ALL=C date ") || !strings.Contains(gotCmd, "%Y-%m-%d %H:%M:%S") {
			t.Errorf("Date Unix command = %q, want LC_ALL=C date numeric format", gotCmd)
		}
	}
	if gotInput != "" {
		t.Errorf("Date input = %q, want empty", gotInput)
	}
	want := "today: 2026-12-28 21:30:00\n"
	if res.Text != want {
		t.Errorf("Date result text = %q, want %q", res.Text, want)
	}
	if res.HasSelection && res.SelectionStart != len(want) {
		t.Errorf("caret after Date = %d, want %d", res.SelectionStart, len(want))
	}
	// A failing command alerts and leaves the document untouched.
	res, err = Execute(dateP, Context{
		Text: "x", Cursor: 1, SelectionStart: -1, SelectionEnd: -1,
		RunCommand: func(command, input, dir string) (CommandResult, error) {
			return CommandResult{Code: 1, Stderr: "date failed"}, nil
		},
	})
	if err != nil || res.Success || res.Text != "x" || len(res.Alerts) == 0 || !strings.Contains(res.Alerts[0], "date failed") {
		t.Errorf("failed Date result = %+v, err=%v", res, err)
	}
}

func TestEnsureUpgradesOldDateScript(t *testing.T) {
	for name, oldScript := range map[string]string{
		"date-t": "function Execute() { var cmd = MyGoPad.getOS() === \"windows\" ? \"date /t\" : \"date\"; return true; }",
		"weekday": "function Execute() { var cmd = MyGoPad.getOS() === \"windows\" ? " +
			"\"powershell -NoProfile -Command [DateTime]::Now.ToString('yyyy-MM-dd ddd HH:mm:ss',[Globalization.CultureInfo]::InvariantCulture)\" : " +
			"\"LC_ALL=C date '+%Y-%m-%d %a %H:%M:%S'\"; return true; }",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			old := Plugin{Name: "Date", Icon: "clock", Color: "#0d9488", Script: oldScript}
			if _, err := Save(dir, "", old); err != nil {
				t.Fatal(err)
			}
			// Marker says Date was already seeded, so regular seeding would not
			// overwrite the old script; the explicit upgrade must still fix it.
			marker := `{"Format JSON":true,"Date":true,"Public IP":true}`
			if err := os.WriteFile(filepath.Join(Dir(dir), defaultsMarker), []byte(marker), 0o644); err != nil {
				t.Fatal(err)
			}
			list, err := Ensure(dir)
			if err != nil {
				t.Fatalf("Ensure: %v", err)
			}
			found := false
			for _, p := range list {
				if p.Name == "Date" {
					found = true
					if strings.Contains(p.Script, "date /t") || strings.Contains(p.Script, "ddd") ||
						!strings.Contains(p.Script, "yyyy-MM-dd HH:mm:ss") || !strings.Contains(p.Script, "%Y-%m-%d %H:%M:%S") {
						t.Errorf("old Date script was not upgraded: %q", p.Script)
					}
				}
			}
			if !found {
				t.Fatalf("Date plugin missing: %+v", list)
			}
		})
	}
}

func TestDatePluginRealOutputIsPureEnglish(t *testing.T) {
	dateP := DefaultPlugins()[1]
	res, err := Execute(dateP, Context{
		Text: "", Cursor: 0, SelectionStart: -1, SelectionEnd: -1,
		RunCommand: RunShellCommand,
	})
	if err != nil || !res.Success {
		t.Fatalf("Date plugin real command failed: res=%+v err=%v", res, err)
	}
	out := strings.TrimSpace(res.Text)
	for _, r := range out {
		if r > 127 {
			t.Fatalf("Date output contains non-ASCII/non-English characters: %q", out)
		}
	}
	if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$`).MatchString(out) {
		t.Errorf("Date output = %q, want 'YYYY-MM-DD HH:MM:SS'", out)
	}
}

func TestSaveValidatesLoadsAndRenamesPlugins(t *testing.T) {
	dir := t.TempDir()
	if _, err := Save(dir, "", Plugin{Name: "", Script: "function Execute() {}"}); err == nil {
		t.Error("empty name accepted")
	}
	if _, err := Save(dir, "", Plugin{Name: "Nothing"}); err == nil {
		t.Error("plugin with no script accepted")
	}
	if _, err := Save(dir, "", Plugin{Name: "Broken", Script: "function Execute( {"}); err == nil {
		t.Error("syntax error accepted")
	}
	p, err := Save(dir, "", Plugin{Name: "Say Hi", Script: "function Execute() { return 1; }", Icon: "terminal", Color: "#ff8800", Shortcut: "Ctrl+Shift+E"})
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if p.ID != "say-hi" {
		t.Errorf("ID = %q, want say-hi", p.ID)
	}
	// A duplicate name gets its own folder.
	p2, err := Save(dir, "", Plugin{Name: "Say Hi", Script: "function Execute() { return 2; }"})
	if err != nil {
		t.Fatalf("Save duplicate: %v", err)
	}
	if p2.ID == p.ID {
		t.Errorf("duplicate plugin reused folder %q", p.ID)
	}
	// Editing keeps the folder when the name changes and no collision exists.
	renamed, err := Save(dir, p.ID, Plugin{Name: "Greet", Script: "function Execute() { return 3; }", Shortcut: "Ctrl+Shift+E"})
	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	if renamed.ID != p.ID {
		t.Errorf("rename changed folder %q -> %q", p.ID, renamed.ID)
	}
	loaded, err := Load(dir, renamed.ID)
	if err != nil || loaded.Name != "Greet" || !strings.Contains(loaded.Script, "return 3") || loaded.Color != "" {
		t.Errorf("reloaded = %+v, err=%v", loaded, err)
	}
	// Script plugins round-trip through plugin.js.
	sp, err := Save(dir, "", Plugin{Name: "Scripted", Script: "function Execute() { return true; }\n"})
	if err != nil {
		t.Fatal(err)
	}
	sl, err := Load(dir, sp.ID)
	if err != nil || !strings.Contains(sl.Script, "return true") {
		t.Errorf("reloaded script = %q, err=%v", sl.Script, err)
	}
	all, err := LoadAll(dir)
	if err != nil || len(all) != 3 {
		t.Fatalf("LoadAll = %d, err=%v", len(all), err)
	}
	if err := Delete(dir, sp.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir, sp.ID); err == nil {
		t.Error("deleted plugin still loads")
	}
}

func TestExecuteJSONFormatWholeDocumentAndSelection(t *testing.T) {
	p := DefaultPlugins()[0]
	res, err := Execute(p, Context{Text: `{"a":1,"b":[2,3]}`, SelectionStart: -1, SelectionEnd: -1})
	if err != nil {
		t.Fatalf("Execute whole doc: %v", err)
	}
	want := "{\n  \"a\": 1,\n  \"b\": [\n    2,\n    3\n  ]\n}"
	if !res.Success || res.Text != want {
		t.Errorf("formatted = %q (success=%v), want %q", res.Text, res.Success, want)
	}
	if res.HasSelection {
		t.Errorf("whole-document format should not force a selection: %+v", res)
	}

	// With a selection, only the selected JSON is replaced and the trailing
	// newline rule follows the selected text.
	text := "before {\"x\":1} after\n"
	start := strings.Index(text, "{")
	end := strings.Index(text, "}") + 1
	res, err = Execute(p, Context{Text: text, SelectionStart: start, SelectionEnd: end})
	if err != nil {
		t.Fatalf("Execute selection: %v", err)
	}
	wantSel := "{\n  \"x\": 1\n}"
	wantText := "before " + wantSel + " after\n"
	if !res.Success || res.Text != wantText {
		t.Errorf("selection formatted = %q, want %q", res.Text, wantText)
	}
	if !res.HasSelection || res.SelectionStart != start || res.SelectionEnd != start+len(wantSel) {
		t.Errorf("selection after format = (%v, %d, %d), want %d..%d", res.HasSelection, res.SelectionStart, res.SelectionEnd, start, start+len(wantSel))
	}

	// Trailing newline of the whole document is preserved.
	res, err = Execute(p, Context{Text: "{\"a\": 1}\n", SelectionStart: -1, SelectionEnd: -1})
	if err != nil || !strings.HasSuffix(res.Text, "\n") {
		t.Errorf("trailing newline lost: %q err=%v", res.Text, err)
	}

	// Invalid JSON alerts and reports failure without throwing.
	res, err = Execute(p, Context{Text: "{bad", SelectionStart: -1, SelectionEnd: -1})
	if err != nil {
		t.Fatalf("invalid JSON returned error: %v", err)
	}
	if res.Success || len(res.Alerts) == 0 || !strings.Contains(res.Alerts[0], "Invalid JSON") {
		t.Errorf("invalid JSON result = %+v", res)
	}
}

func TestExecuteScriptRunCommandAndPlaceholders(t *testing.T) {
	// Script plugin calling MyGoPad.runCommand(command, stdin).
	script := `function Execute() {
    var src = MyGoPad.getText();
    var res = MyGoPad.runCommand("fmt", src);
    if (res.code !== 0) { MyGoPad.alert(res.stderr); return false; }
    MyGoPad.setText(res.stdout.toUpperCase());
    return true;
}`
	var gotCmd, gotInput, gotDir string
	ctx := Context{
		Text: "abc", SelectionStart: 0, SelectionEnd: 3, Dir: "C:/work", FilePath: "C:/work/a.go", FileName: "a.go", Line: 2, Column: 3,
		RunCommand: func(command, input, dir string) (CommandResult, error) {
			gotCmd, gotInput, gotDir = command, input, dir
			return CommandResult{Code: 0, Stdout: "XYZ\n"}, nil
		},
	}
	res, err := Execute(Plugin{Name: "Upper", Script: script}, ctx)
	if err != nil {
		t.Fatalf("Execute script: %v", err)
	}
	if gotCmd != "fmt" || gotInput != "abc" || gotDir != "C:/work" {
		t.Errorf("runCommand called with (%q, %q, %q)", gotCmd, gotInput, gotDir)
	}
	if !res.Success || res.Text != "XYZ\n" {
		t.Errorf("script result = %+v", res)
	}

	// Non-zero exit is surfaced to the script as code/stderr, not a Go error.
	scriptFail := `function Execute() {
    var res = MyGoPad.runCommand("bad");
    MyGoPad.alert(res.code + ": " + res.stderr);
    return false;
}`
	ctx.RunCommand = func(command, input, dir string) (CommandResult, error) {
		return CommandResult{Code: 2, Stderr: "boom"}, nil
	}
	res, err = Execute(Plugin{Name: "Fail", Script: scriptFail}, ctx)
	if err != nil {
		t.Fatalf("failing command threw: %v", err)
	}
	if res.Success || len(res.Alerts) != 1 || res.Alerts[0] != "2: boom" {
		t.Errorf("failing command result = %+v", res)
	}

	// Legacy command templates are wrapped into JavaScript scripts that expand
	// placeholders and run the command in the document dir.
	var expanded string
	ctx = Context{
		Text: "hello world", SelectionStart: 6, SelectionEnd: 11, Dir: "/tmp/x", FilePath: "/tmp/x/note.txt", FileName: "note.txt", Line: 4,
		RunCommand: func(command, input, dir string) (CommandResult, error) {
			expanded = command
			if dir != "/tmp/x" || input != "" {
				t.Errorf("command dir=%q input=%q", dir, input)
			}
			return CommandResult{Code: 0}, nil
		},
	}
	legacy := Plugin{Name: "Cmd", Script: CommandTemplateScript(`tool --file "{file}" --dir "{dir}" --name "{name}" --line {line} --sel "{sel}"`)}
	res, err = Execute(legacy, ctx)
	if err != nil {
		t.Fatalf("legacy command script: %v", err)
	}
	want := `tool --file "/tmp/x/note.txt" --dir "/tmp/x" --name "note.txt" --line 4 --sel "world"`
	if expanded != want {
		t.Errorf("expanded command = %q, want %q", expanded, want)
	}
	if !res.Success || res.Text != ctx.Text {
		t.Errorf("legacy command result = %+v", res)
	}
	// Non-zero exit alerts and reports failure.
	ctx.RunCommand = func(command, input, dir string) (CommandResult, error) {
		return CommandResult{Code: 1, Stderr: "bad syntax"}, nil
	}
	res, err = Execute(legacy, ctx)
	if err != nil || res.Success || len(res.Alerts) == 0 || !strings.Contains(res.Alerts[0], "bad syntax") {
		t.Errorf("non-zero command result = %+v, err=%v", res, err)
	}

	// A legacy plugin.json with only a command and no plugin.js loads as a
	// JavaScript plugin.
	legacyDir := t.TempDir()
	folder := filepath.Join(Dir(legacyDir), "legacy")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "plugin.json"), []byte(`{"name":"Legacy","command":"echo {sel}"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(legacyDir, "legacy")
	if err != nil || !strings.Contains(loaded.Script, "echo {sel}") || !strings.Contains(loaded.Script, "runCommand") {
		t.Errorf("legacy plugin Load = %+v, err=%v", loaded, err)
	}
	// A script without Execute() is an error.
	if _, err := Execute(Plugin{Name: "NoExec", Script: "function Version() { return 1; }"}, Context{}); err == nil {
		t.Error("missing Execute() did not error")
	}
}

func TestExecuteInsertTextAndHTTPGet(t *testing.T) {
	// insertText writes at the caret without replacing the rest of the text.
	script := `function Execute() {
    MyGoPad.insertText("IP: 203.0.113.7\n");
    return true;
}`
	res, err := Execute(Plugin{Name: "Insert", Script: script}, Context{Text: "before\nafter\n", Cursor: 7, SelectionStart: -1, SelectionEnd: -1})
	if err != nil {
		t.Fatalf("insertText plugin: %v", err)
	}
	if !res.Success || res.Text != "before\nIP: 203.0.113.7\nafter\n" {
		t.Errorf("insertText result = %+v", res)
	}
	if !res.HasSelection || res.SelectionStart != 7+len("IP: 203.0.113.7\n") || res.SelectionEnd != res.SelectionStart {
		t.Errorf("caret after insertText = (%v, %d, %d)", res.HasSelection, res.SelectionStart, res.SelectionEnd)
	}

	// Public IP default plugin uses MyGoPad.httpGet("https://ifconfig.me/ip")
	// and inserts the trimmed body.
	ip := DefaultPlugins()[2]
	var gotURL string
	res, err = Execute(ip, Context{
		Text: "start", Cursor: 5, SelectionStart: -1, SelectionEnd: -1,
		HTTPGet: func(rawurl string) (HTTPResult, error) {
			gotURL = rawurl
			return HTTPResult{Status: 200, Body: "203.0.113.7\n"}, nil
		},
	})
	if err != nil {
		t.Fatalf("Public IP plugin: %v", err)
	}
	if gotURL != "https://ifconfig.me/ip" {
		t.Errorf("Public IP requested %q, want https://ifconfig.me/ip", gotURL)
	}
	if !res.Success || res.Text != "startPublic IP: 203.0.113.7\n" {
		t.Errorf("Public IP result = %+v", res)
	}

	// HTTP errors and non-200 responses alert and leave the text unchanged.
	res, err = Execute(ip, Context{
		Text: "x", Cursor: 1, SelectionStart: -1, SelectionEnd: -1,
		HTTPGet: func(string) (HTTPResult, error) { return HTTPResult{}, os.ErrDeadlineExceeded },
	})
	if err != nil || res.Success || res.Text != "x" || len(res.Alerts) == 0 || !strings.Contains(res.Alerts[0], "Could not reach ifconfig.me") {
		t.Errorf("HTTP error result = %+v, err=%v", res, err)
	}
	res, err = Execute(ip, Context{
		Text: "x", SelectionStart: -1, SelectionEnd: -1,
		HTTPGet: func(string) (HTTPResult, error) { return HTTPResult{Status: 503, Body: "busy"}, nil },
	})
	if err != nil || res.Success || res.Text != "x" || len(res.Alerts) == 0 || !strings.Contains(res.Alerts[0], "HTTP 503") {
		t.Errorf("HTTP 503 result = %+v, err=%v", res, err)
	}
}

func TestScriptTimeout(t *testing.T) {
	old := pluginTimeout
	pluginTimeout = 60 * time.Millisecond
	defer func() { pluginTimeout = old }()
	start := time.Now()
	_, err := Execute(Plugin{Name: "Loop", Script: "function Execute() { while (true) {} }"}, Context{})
	if err == nil {
		t.Fatal("infinite script did not time out")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Errorf("script timeout took %v, want about 60ms", elapsed)
	}
}

func TestHTTPGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("HTTPGet sent no User-Agent")
		}
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/ip", http.StatusFound)
		case "/chunked":
			flusher, _ := w.(http.Flusher)
			_, _ = w.Write([]byte("203."))
			if flusher != nil {
				flusher.Flush()
			}
			_, _ = w.Write([]byte("0.113.7\n"))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("203.0.113.7\n"))
		}
	}))
	defer srv.Close()
	res, err := HTTPGet(srv.URL)
	if err != nil {
		t.Fatalf("HTTPGet: %v", err)
	}
	if res.Status != 200 || res.Body != "203.0.113.7\n" {
		t.Errorf("HTTPGet = %+v", res)
	}
	// Redirects are followed.
	res, err = HTTPGet(srv.URL + "/redirect")
	if err != nil || res.Status != 200 || res.Body != "203.0.113.7\n" {
		t.Errorf("HTTPGet redirect = %+v, err=%v", res, err)
	}
	// Chunked responses are decoded.
	res, err = HTTPGet(srv.URL + "/chunked")
	if err != nil || res.Status != 200 || res.Body != "203.0.113.7\n" {
		t.Errorf("HTTPGet chunked = %+v, err=%v", res, err)
	}
	for _, bad := range []string{"file:///etc/passwd", "ftp://example.com/x", "not a url", ""} {
		if _, err := HTTPGet(bad); err == nil {
			t.Errorf("HTTPGet(%q) accepted an unsupported URL", bad)
		}
	}
}

func TestDecodeCommandOutputCodePages(t *testing.T) {
	gbk := []byte{0xD6, 0xDC, 0xD2, 0xBB} // "周一" in GBK/CP936
	if got := decodeTextForCodePage(gbk, 936); got != "周一" {
		t.Errorf("CP936 decode = %q, want 周一", got)
	}
	big5 := []byte{0xA4, 0xA4, 0xA4, 0xE5} // "中文" in Big5/CP950
	if got := decodeTextForCodePage(big5, 950); got != "中文" {
		t.Errorf("CP950 decode = %q, want 中文", got)
	}
	if got := decodeTextForCodePage([]byte("周一"), 65001); got != "周一" {
		t.Errorf("CP65001 decode = %q, want 周一", got)
	}
	if got := decodeTextForCodePage([]byte{'c', 'a', 'f', 0xE9}, 1252); got != "café" {
		t.Errorf("CP1252 decode = %q, want café", got)
	}
	if got := decodeTextForCodePage([]byte("plain ascii"), 0); got != "plain ascii" {
		t.Errorf("unknown code page changed ASCII: %q", got)
	}
}

func TestRunShellCommand(t *testing.T) {
	res, err := RunShellCommand("echo hello", "", t.TempDir())
	if err != nil {
		t.Fatalf("RunShellCommand: %v", err)
	}
	if res.Code != 0 || !strings.Contains(res.Stdout, "hello") {
		t.Errorf("echo result = %+v", res)
	}
	res, err = RunShellCommand("exit 3", "", t.TempDir())
	if err != nil {
		t.Fatalf("exit 3 returned error: %v", err)
	}
	if res.Code != 3 {
		t.Errorf("exit code = %d, want 3", res.Code)
	}
	if runtime.GOOS == "windows" {
		// The built-in date command output is localized (GBK on Chinese
		// Windows) and must come back as valid UTF-8, not mojibake.
		res, err = RunShellCommand("date /t", "", t.TempDir())
		if err != nil || res.Code != 0 {
			t.Fatalf("date /t failed: %+v err=%v", res, err)
		}
		if strings.TrimSpace(res.Stdout) == "" || !utf8.ValidString(res.Stdout) || strings.ContainsRune(res.Stdout, '\uFFFD') {
			t.Errorf("date /t output is not valid UTF-8: %q", res.Stdout)
		}
	}
}
