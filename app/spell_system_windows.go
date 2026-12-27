//go:build windows

package app

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

// Windows Spell Checking API (spellcheck.h): the same ISpellCheckerFactory /
// ISpellChecker COM interfaces BowPad uses. All vtable calls happen on one
// goroutine locked to its OS thread, as COM apartment objects require.
// Interface pointers are kept as unsafe.Pointer throughout.

type winGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	spellCLSIDFactory = winGUID{0x7AB36653, 0x1796, 0x484B, [8]byte{0xBD, 0xFA, 0xE7, 0x4F, 0x1D, 0xB7, 0xC1, 0xDC}}
	spellIIDFactory   = winGUID{0x8E018A9D, 0x2415, 0x4677, [8]byte{0xBF, 0x08, 0x79, 0x4E, 0xA6, 0x1F, 0x94, 0xBB}}
)

var (
	winOle32    = syscall.NewLazyDLL("ole32.dll")
	winKernel32 = syscall.NewLazyDLL("kernel32.dll")

	procSpellCoInitializeEx      = winOle32.NewProc("CoInitializeEx")
	procSpellCoUninitialize      = winOle32.NewProc("CoUninitialize")
	procSpellCoCreateInstance    = winOle32.NewProc("CoCreateInstance")
	procSpellCoTaskMemFree       = winOle32.NewProc("CoTaskMemFree")
	procGetUserDefaultLocaleName = winKernel32.NewProc("GetUserDefaultLocaleName")
)

// comFunc reads the function pointer at index of the vtable of p.
func comFunc(p unsafe.Pointer, index int) uintptr {
	vtbl := *(**[128]uintptr)(p)
	return vtbl[index]
}

// comCall invokes the vtable method at index with this=p and args.
func comCall(p unsafe.Pointer, index int, args ...uintptr) uintptr {
	all := make([]uintptr, 0, len(args)+1)
	all = append(all, uintptr(p))
	all = append(all, args...)
	r, _, _ := syscall.SyscallN(comFunc(p, index), all...)
	return r
}

// comRelease calls IUnknown::Release.
func comRelease(p unsafe.Pointer) {
	if p != nil {
		comCall(p, 2)
	}
}

// winCoTaskString reads a string allocated with CoTaskMemAlloc and returns a
// Go copy. The caller frees the original.
func winCoTaskString(p unsafe.Pointer) string {
	if p == nil {
		return ""
	}
	n := 0
	for n < 4096 {
		if *(*uint16)(unsafe.Add(p, uintptr(n)*2)) == 0 {
			break
		}
		n++
	}
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice((*uint16)(p), n))
}

// winEnumStrings drains an IEnumString, calling fn with each string.
func winEnumStrings(enum unsafe.Pointer, max int, fn func(string)) {
	done := 0
	for done < max {
		var s unsafe.Pointer
		var fetched uint32
		hr := comCall(enum, 3, 1, uintptr(unsafe.Pointer(&s)), uintptr(unsafe.Pointer(&fetched)))
		if hr != 0 || fetched == 0 || s == nil {
			return
		}
		fn(winCoTaskString(s))
		procSpellCoTaskMemFree.Call(uintptr(s))
		done++
	}
}

// winEnumLanguages lists the languages of a factory's supported checkers.
func winEnumLanguages(factory unsafe.Pointer) []string {
	var enum unsafe.Pointer
	hr := comCall(factory, 3, uintptr(unsafe.Pointer(&enum)))
	if hr != 0 || enum == nil {
		return nil
	}
	defer comRelease(enum)
	var out []string
	winEnumStrings(enum, 512, func(s string) {
		if s != "" {
			out = append(out, s)
		}
	})
	return out
}

// winUserLocale returns the user's default locale name, such as "en-US".
func winUserLocale() string {
	var buf [85]uint16
	n, _, _ := procGetUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	length := int(n) - 1
	if length < 0 || length > len(buf) {
		return ""
	}
	return syscall.UTF16ToString(buf[:length])
}

// winChooseLanguage picks the checker language for an empty preferred tag:
// the user's locale when supported, else en-US, else the first supported.
func winChooseLanguage(supported []string) string {
	want := strings.ToLower(winUserLocale())
	for _, l := range supported {
		if strings.ToLower(l) == want {
			return l
		}
	}
	for _, l := range supported {
		if strings.EqualFold(l, "en-US") {
			return l
		}
	}
	if len(supported) > 0 {
		return supported[0]
	}
	return ""
}

// withWinCOM runs fn on the current thread with COM initialized.
func withWinCOM(fn func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := procSpellCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
	if hr == 0 || hr == 1 {
		defer procSpellCoUninitialize.Call()
	} else if hr != 0x80010106 { // RPC_E_CHANGED_MODE: COM already usable
		return fmt.Errorf("CoInitializeEx failed: %#x", hr)
	}
	fn()
	return nil
}

// withWinFactory runs fn with a SpellCheckerFactory created on this thread.
func withWinFactory(fn func(factory unsafe.Pointer)) error {
	return withWinCOM(func() {
		var factory unsafe.Pointer
		hr, _, _ := procSpellCoCreateInstance.Call(
			uintptr(unsafe.Pointer(&spellCLSIDFactory)), 0, 1, // CLSCTX_INPROC_SERVER
			uintptr(unsafe.Pointer(&spellIIDFactory)), uintptr(unsafe.Pointer(&factory)))
		if hr != 0 || factory == nil {
			return
		}
		defer comRelease(factory)
		fn(factory)
	})
}

var (
	systemLangsOnce sync.Once
	systemLangs     []string
)

// systemSpellLanguages returns the language tags of the operating system's
// installed spell checkers, or nil when system spell checking is unavailable.
func systemSpellLanguages() []string {
	systemLangsOnce.Do(func() {
		_ = withWinFactory(func(factory unsafe.Pointer) {
			systemLangs = winEnumLanguages(factory)
		})
	})
	return append([]string(nil), systemLangs...)
}

// winCheckWord asks an ISpellChecker whether word is spelled correctly: it
// is misspelled when Check reports an error with any corrective action.
func winCheckWord(checker unsafe.Pointer, word string) bool {
	ptr, err := syscall.UTF16PtrFromString(word)
	if err != nil {
		return true
	}
	var enum unsafe.Pointer
	hr := comCall(checker, 4, uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(&enum)))
	runtime.KeepAlive(ptr)
	if hr != 0 {
		return true // a failed check must not flag the word
	}
	if enum == nil {
		return true
	}
	defer comRelease(enum)
	for {
		var errObj unsafe.Pointer
		h := comCall(enum, 3, uintptr(unsafe.Pointer(&errObj)))
		if h != 0 || errObj == nil {
			return true
		}
		var action uint32
		comCall(errObj, 5, uintptr(unsafe.Pointer(&action)))
		comRelease(errObj)
		if action != 0 { // CORRECTIVE_ACTION_NONE is 0
			return false
		}
	}
}

// winSuggestWords asks an ISpellChecker for up to limit suggestions for word.
func winSuggestWords(checker unsafe.Pointer, word string, limit int) []string {
	if limit <= 0 {
		return nil
	}
	ptr, err := syscall.UTF16PtrFromString(word)
	if err != nil {
		return nil
	}
	var enum unsafe.Pointer
	hr := comCall(checker, 5, uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(&enum)))
	runtime.KeepAlive(ptr)
	if hr != 0 || enum == nil {
		return nil
	}
	defer comRelease(enum)
	out := make([]string, 0, limit)
	winEnumStrings(enum, limit, func(s string) {
		if s != "" {
			out = append(out, s)
		}
	})
	return out
}

const (
	winSpellKindCheck = iota
	winSpellKindSuggest
	winSpellKindComprehensive
)

type winSpellRequest struct {
	kind     int
	words    []string
	limit    int
	text     string
	known    []bool
	suggest  []string
	textErrs []textSpellError
	reply    chan struct{}
}

// systemSpellerWindows is an ISpellChecker living on a worker goroutine
// locked to its OS thread.
type systemSpellerWindows struct {
	lang      string
	reqs      chan *winSpellRequest
	ready     chan error
	done      chan struct{}
	mu        sync.RWMutex
	closed    bool
	closeOnce sync.Once
}

// newSystemSpeller opens the Windows spell checker for lang. An empty lang
// picks the user's locale when installed, else en-US, else the first
// installed language.
func newSystemSpeller(lang string) (systemSpeller, error) {
	w := &systemSpellerWindows{
		lang:  strings.TrimSpace(lang),
		reqs:  make(chan *winSpellRequest),
		ready: make(chan error, 1),
		done:  make(chan struct{}),
	}
	go w.run()
	if err := <-w.ready; err != nil {
		return nil, err
	}
	return w, nil
}

func (w *systemSpellerWindows) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(w.done)
	hr, _, _ := procSpellCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
	if hr == 0 || hr == 1 {
		defer procSpellCoUninitialize.Call()
	} else if hr != 0x80010106 { // RPC_E_CHANGED_MODE
		w.ready <- fmt.Errorf("CoInitializeEx failed: %#x", hr)
		return
	}
	var factory unsafe.Pointer
	hr, _, _ = procSpellCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&spellCLSIDFactory)), 0, 1,
		uintptr(unsafe.Pointer(&spellIIDFactory)), uintptr(unsafe.Pointer(&factory)))
	if hr != 0 || factory == nil {
		w.ready <- fmt.Errorf("Windows spell checker factory is unavailable (%#x)", hr)
		return
	}
	defer comRelease(factory)
	lang := w.lang
	if lang == "" {
		lang = winChooseLanguage(winEnumLanguages(factory))
	}
	if lang == "" {
		w.ready <- fmt.Errorf("no Windows spell checker language is installed")
		return
	}
	lptr, err := syscall.UTF16PtrFromString(lang)
	if err != nil {
		w.ready <- err
		return
	}
	var checker unsafe.Pointer
	hr = comCall(factory, 5, uintptr(unsafe.Pointer(lptr)), uintptr(unsafe.Pointer(&checker)))
	runtime.KeepAlive(lptr)
	if hr != 0 || checker == nil {
		w.ready <- fmt.Errorf("Windows spell checker for %s is unavailable (%#x)", lang, hr)
		return
	}
	defer comRelease(checker)
	w.lang = lang
	w.ready <- nil
	for req := range w.reqs {
		switch req.kind {
		case winSpellKindCheck:
			req.known = make([]bool, len(req.words))
			for i, word := range req.words {
				req.known[i] = winCheckWord(checker, word)
			}
		case winSpellKindSuggest:
			if len(req.words) > 0 {
				req.suggest = winSuggestWords(checker, req.words[0], req.limit)
			}
		case winSpellKindComprehensive:
			req.textErrs = winComprehensiveCheck(checker, req.text)
		}
		req.reply <- struct{}{}
	}
}

// do sends req to the worker and waits for its reply. It reports false
// after Close.
func (w *systemSpellerWindows) do(req *winSpellRequest) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if w.closed {
		return false
	}
	req.reply = make(chan struct{}, 1)
	w.reqs <- req
	<-req.reply
	return true
}

// KnownBatch checks words with ISpellChecker::Check. When the worker is not
// available every word is reported known, so a closing app never flags text.
func (w *systemSpellerWindows) KnownBatch(words []string) []bool {
	out := make([]bool, len(words))
	for i := range out {
		out[i] = true
	}
	if len(words) == 0 {
		return out
	}
	req := &winSpellRequest{kind: winSpellKindCheck, words: words}
	if w.do(req) && len(req.known) == len(words) {
		copy(out, req.known)
	}
	return out
}

// Suggest returns the checker's suggestions for word.
func (w *systemSpellerWindows) Suggest(word string, limit int) []string {
	req := &winSpellRequest{kind: winSpellKindSuggest, words: []string{word}, limit: limit}
	if w.do(req) {
		return req.suggest
	}
	return nil
}

// ComprehensiveCheck runs ISpellChecker::ComprehensiveCheck (vtable slot 16)
// over text and returns byte-offset errors.
func (w *systemSpellerWindows) ComprehensiveCheck(text string) []textSpellError {
	if text == "" {
		return nil
	}
	req := &winSpellRequest{kind: winSpellKindComprehensive, text: text}
	if w.do(req) {
		return req.textErrs
	}
	return nil
}

// winComprehensiveCheck calls ISpellChecker::ComprehensiveCheck and collects
// its spelling errors with byte offsets into text.
func winComprehensiveCheck(checker unsafe.Pointer, text string) []textSpellError {
	u16, err := syscall.UTF16FromString(text)
	if err != nil || len(u16) <= 1 {
		return nil
	}
	var enum unsafe.Pointer
	hr := comCall(checker, 16, uintptr(unsafe.Pointer(&u16[0])), uintptr(unsafe.Pointer(&enum)))
	runtime.KeepAlive(u16)
	if hr != 0 || enum == nil {
		return nil
	}
	defer comRelease(enum)
	var out []textSpellError
	for n := 0; n < 2000; n++ {
		var errObj unsafe.Pointer
		h := comCall(enum, 3, uintptr(unsafe.Pointer(&errObj)))
		if h != 0 || errObj == nil {
			break
		}
		var start, length, action uint32
		comCall(errObj, 3, uintptr(unsafe.Pointer(&start)))
		comCall(errObj, 4, uintptr(unsafe.Pointer(&length)))
		comCall(errObj, 5, uintptr(unsafe.Pointer(&action)))
		comRelease(errObj)
		if action == 0 || length == 0 {
			continue
		}
		bStart := utf16OffsetToByte(text, int(start))
		bEnd := utf16OffsetToByte(text, int(start+length))
		if bEnd > bStart && bEnd <= len(text) {
			out = append(out, textSpellError{Start: bStart, End: bEnd, Action: int(action)})
		}
	}
	return out
}

// Language returns the language tag of the checker that was opened.
func (w *systemSpellerWindows) Language() string { return w.lang }

// Close stops the worker and releases its COM objects.
func (w *systemSpellerWindows) Close() {
	w.closeOnce.Do(func() {
		w.mu.Lock()
		w.closed = true
		close(w.reqs)
		w.mu.Unlock()
		<-w.done
	})
}
