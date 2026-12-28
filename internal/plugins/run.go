package plugins

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/robertkrimen/otto"
)

// DefaultTimeout bounds how long a plugin script may run.
const DefaultTimeout = 10 * time.Second

// pluginTimeout is replaceable in tests.
var pluginTimeout = DefaultTimeout

// CommandResult is the result of running a shell command line, returned to
// JavaScript as {code, stdout, stderr}.
type CommandResult struct {
	Code   int
	Stdout string
	Stderr string
}

// HTTPResult is the result of MyGoPad.httpGet(): the HTTP status code and the
// response body (limited to 1 MiB).
type HTTPResult struct {
	Status int
	Body   string
}

// Context is the document snapshot and host services a plugin runs against.
// SelectionStart/SelectionEnd are byte offsets into Text and are -1 when the
// document has no non-empty selection. Cursor is the active caret offset.
type Context struct {
	Text           string
	SelectionStart int
	SelectionEnd   int
	Cursor         int
	FilePath       string
	FileName       string
	Dir            string
	Line           int
	Column         int
	Language       string
	Encoding       string
	RunCommand     func(command, input, dir string) (CommandResult, error)
	HTTPGet        func(url string) (HTTPResult, error)
}

// Result is what a plugin produced. Text is the full document text after the
// plugin ran (equal to Context.Text when unchanged). HasSelection and
// SelectionStart/End describe the selection after a plugin that edited the
// selected text; Alerts are messages from MyGoPad.alert().
type Result struct {
	Text           string
	HasSelection   bool
	SelectionStart int
	SelectionEnd   int
	Alerts         []string
	Success        bool
}

// Execute runs plugin p against ctx by calling its Execute() callback in Otto
// with the MyGoPad host object.
func Execute(p Plugin, ctx Context) (res Result, err error) {
	// Otto implements timeouts by panicking from the interrupt handler; turn
	// any panic raised while running a plugin into an ordinary error.
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("%v", r)
			}
		}
	}()
	if strings.TrimSpace(p.Script) == "" {
		return Result{}, fmt.Errorf("plugin %q has no script", p.Name)
	}
	return executeScript(p, ctx)
}

// scriptSession is the virtual document state a script edits. Edits are
// collected here and applied to the real document once the script finishes,
// so scripts can read back what they wrote and never touch UI state directly.
type scriptSession struct {
	text          string
	hasSel        bool
	selStart      int
	selEnd        int
	cursor        int
	caretOverride bool
	overrideStart int
	overrideEnd   int
	ctx           Context
	alerts        []string
}

func (s *scriptSession) getText() string {
	if s.hasSel {
		return s.text[s.selStart:s.selEnd]
	}
	return s.text
}

func (s *scriptSession) setText(v string) {
	if s.hasSel {
		ns := s.text[:s.selStart] + v + s.text[s.selEnd:]
		s.text = ns
		s.selEnd = s.selStart + len(v)
		return
	}
	s.text = v
	s.cursor = max(0, min(s.cursor, len(s.text)))
}

func (s *scriptSession) setDocumentText(v string) {
	s.text = v
	if s.hasSel {
		s.selStart = min(s.selStart, len(s.text))
		s.selEnd = max(s.selStart, min(s.selEnd, len(s.text)))
	}
	s.cursor = max(0, min(s.cursor, len(s.text)))
}

// insertText inserts v at the caret (replacing the selection when there is
// one) and leaves the caret right after the inserted text.
func (s *scriptSession) insertText(v string) {
	if s.hasSel {
		s.text = s.text[:s.selStart] + v + s.text[s.selEnd:]
		s.cursor = s.selStart + len(v)
		s.hasSel = false
	} else {
		c := max(0, min(s.cursor, len(s.text)))
		s.text = s.text[:c] + v + s.text[c:]
		s.cursor = c + len(v)
	}
	s.caretOverride = true
	s.overrideStart, s.overrideEnd = s.cursor, s.cursor
}

func (s *scriptSession) alert(msg string) {
	msg = strings.TrimSpace(msg)
	if msg != "" {
		s.alerts = append(s.alerts, msg)
	}
}

func executeScript(p Plugin, ctx Context) (Result, error) {
	s := &scriptSession{text: ctx.Text, ctx: ctx, cursor: max(0, min(ctx.Cursor, len(ctx.Text)))}
	if ctx.SelectionStart >= 0 && ctx.SelectionEnd > ctx.SelectionStart && ctx.SelectionEnd <= len(ctx.Text) {
		s.hasSel = true
		s.selStart, s.selEnd = ctx.SelectionStart, ctx.SelectionEnd
	}

	vm := otto.New()
	vm.SetStackDepthLimit(512)
	vm.Interrupt = make(chan func(), 1)
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		timer := time.NewTimer(pluginTimeout)
		defer timer.Stop()
		select {
		case <-stop:
			return
		case <-timer.C:
		}
		timeoutErr := fmt.Errorf("plugin timed out after %s", pluginTimeout)
		for {
			select {
			case <-stop:
				return
			case vm.Interrupt <- func() { panic(timeoutErr) }:
			}
			select {
			case <-stop:
				return
			case <-time.After(50 * time.Millisecond):
			}
		}
	}()

	toValue := func(v any) otto.Value {
		val, err := vm.ToValue(v)
		if err != nil {
			panic(vm.MakeCustomError("Error", err.Error()))
		}
		return val
	}
	throwErr := func(err error) {
		panic(vm.MakeCustomError("Error", err.Error()))
	}

	runCmd := func(call otto.FunctionCall) otto.Value {
		command := strings.TrimSpace(call.Argument(0).String())
		if command == "" {
			throwErr(fmt.Errorf("empty command line"))
		}
		if ctx.RunCommand == nil {
			throwErr(fmt.Errorf("running commands is not available"))
		}
		in := ""
		if len(call.ArgumentList) > 1 {
			if a := call.Argument(1); !a.IsUndefined() && !a.IsNull() {
				in = a.String()
			}
		}
		res, err := ctx.RunCommand(command, in, ctx.Dir)
		if err != nil {
			throwErr(err)
		}
		return toValue(map[string]any{"code": res.Code, "stdout": res.Stdout, "stderr": res.Stderr})
	}
	httpGet := func(call otto.FunctionCall) otto.Value {
		if ctx.HTTPGet == nil {
			throwErr(fmt.Errorf("HTTP access is not available"))
		}
		res, err := ctx.HTTPGet(call.Argument(0).String())
		if err != nil {
			throwErr(err)
		}
		return toValue(map[string]any{"status": res.Status, "body": res.Body})
	}
	argSetter := func(fn func(string)) func(otto.FunctionCall) otto.Value {
		return func(call otto.FunctionCall) otto.Value {
			fn(call.Argument(0).String())
			return otto.UndefinedValue()
		}
	}

	api := map[string]any{
		"getText": func(otto.FunctionCall) otto.Value { return toValue(s.getText()) },
		"getSelectedText": func(otto.FunctionCall) otto.Value {
			if s.hasSel {
				return toValue(s.text[s.selStart:s.selEnd])
			}
			return toValue("")
		},
		"getDocumentText": func(otto.FunctionCall) otto.Value { return toValue(s.text) },
		"setText":         argSetter(s.setText),
		"setDocumentText": argSetter(s.setDocumentText),
		"insertText":      argSetter(s.insertText),
		"hasSelection":    func(otto.FunctionCall) otto.Value { return toValue(s.hasSel) },
		"getFilePath":     func(otto.FunctionCall) otto.Value { return toValue(ctx.FilePath) },
		"getFileName":     func(otto.FunctionCall) otto.Value { return toValue(ctx.FileName) },
		"getDir":          func(otto.FunctionCall) otto.Value { return toValue(ctx.Dir) },
		"getLine":         func(otto.FunctionCall) otto.Value { return toValue(ctx.Line) },
		"getColumn":       func(otto.FunctionCall) otto.Value { return toValue(ctx.Column) },
		"getLanguage":     func(otto.FunctionCall) otto.Value { return toValue(ctx.Language) },
		"getEncoding":     func(otto.FunctionCall) otto.Value { return toValue(ctx.Encoding) },
		"getOS":           func(otto.FunctionCall) otto.Value { return toValue(runtime.GOOS) },
		"runCommand":      runCmd,
		"httpGet":         httpGet,
		"alert":           argSetter(s.alert),
		"log":             argSetter(s.alert),
		"debugprint":      argSetter(s.alert),
	}
	if err := vm.Set("MyGoPad", api); err != nil {
		return Result{}, err
	}
	if _, err := vm.Run(p.Script); err != nil {
		return Result{}, err
	}
	exec, err := vm.Get("Execute")
	if err != nil {
		return Result{}, err
	}
	if !exec.IsFunction() {
		return Result{}, fmt.Errorf("plugin %q has no Execute() function", p.Name)
	}
	v, err := exec.Call(otto.UndefinedValue())
	if err != nil {
		return Result{}, err
	}
	success := true
	if v.IsBoolean() {
		if b, e := v.ToBoolean(); e == nil && !b {
			success = false
		}
	}
	selStart, selEnd := s.selStart, s.selEnd
	hasSelection := s.hasSel
	if s.caretOverride {
		hasSelection = true
		selStart, selEnd = s.overrideStart, s.overrideEnd
	}
	res := Result{
		Text:           s.text,
		HasSelection:   hasSelection,
		SelectionStart: selStart,
		SelectionEnd:   selEnd,
		Alerts:         s.alerts,
		Success:        success,
	}
	if !hasSelection {
		res.SelectionStart, res.SelectionEnd = -1, -1
	}
	return res, nil
}

// RunShellCommand runs command through the platform shell (cmd /C on
// Windows, sh -c elsewhere) in dir, feeding input to stdin and capturing
// stdout/stderr. A non-zero exit is reported in the result, not as an error.
func RunShellCommand(command, input, dir string) (CommandResult, error) {
	if strings.TrimSpace(command) == "" {
		return CommandResult{}, fmt.Errorf("empty command line")
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}
	hideCommandWindow(cmd)
	if dir != "" {
		cmd.Dir = dir
	}
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	res := CommandResult{Stdout: decodeCommandOutput(stdout.Bytes()), Stderr: decodeCommandOutput(stderr.Bytes())}
	if err == nil {
		return res, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.Code = exitErr.ExitCode()
		return res, nil
	}
	return res, err
}
