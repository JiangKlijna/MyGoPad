package app

import (
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// TestLargeFileSkipsDuplicateDiffBase checks the large-document memory path:
// files over maxDiffBaseBytes do not keep a second Saved buffer or a DiffBase,
// editing and refreshing the gutter does not copy the whole text, saving
// streams UTF-8 back to disk, and small files still keep change markers.
func TestLargeFileSkipsDuplicateDiffBase(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "big.log")
	line := "2026-12-27 12:34:56 INFO SomeService - request completed successfully in 12ms id=abcdef123456\n"
	var b strings.Builder
	for b.Len() < maxDiffBaseBytes+512<<10 {
		b.WriteString(line)
	}
	data := b.String()
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t)
	d, err := a.openPath(p)
	if err != nil {
		t.Fatal(err)
	}
	if d.Saved != nil {
		t.Errorf("large document kept a duplicate Saved buffer (%d bytes)", d.Saved.Len())
	}
	if d.St.DiffBase != nil {
		t.Error("large document still has a DiffBase")
	}
	if d.Buf.Len() != len(data) {
		t.Errorf("buffer length = %d, want %d", d.Buf.Len(), len(data))
	}
	if got := languageName(d.Buf.Language()); got != "Log" {
		t.Errorf("big.log language = %q, want Log", got)
	}

	// Editing and refreshing the gutter on a log must not require a duplicate
	// buffer; the edit still marks the document dirty and saves normally.
	d.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "X"})
	a.refreshGutter(d)
	if !d.isDirty() {
		t.Error("edited large document is not dirty")
	}
	if err := a.saveDocument(d, ""); err != nil {
		t.Fatalf("save large document: %v", err)
	}
	if d.Saved != nil {
		t.Error("saving a large document recreated the duplicate Saved buffer")
	}
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "X"+data {
		t.Errorf("saved large file differs (got %d bytes, want %d)", len(got), len(data)+1)
	}

	// Small documents keep the Saved diff base used for gutter change marks.
	small := filepath.Join(dir, "small.txt")
	if err := os.WriteFile(small, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sd, err := a.openPath(small)
	if err != nil {
		t.Fatal(err)
	}
	if sd.Saved == nil || sd.St.DiffBase != sd.Saved {
		t.Errorf("small document missing Saved diff base: Saved=%v DiffBase=%v", sd.Saved, sd.St.DiffBase)
	}
	sd.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "Y"})
	if !sd.Buf.Modified() {
		t.Error("edited small document is not modified")
	}
}

// TestCloseLargeFileCollectsAfterFrameAndReleasesMemory checks that closing a
// large document runs the deferred collection only after the frame that drops
// its editor tree, and that the freed memory is actually returned rather than
// staying in the heap or the process working set.
func TestCloseLargeFileCollectsAfterFrameAndReleasesMemory(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "large.log")
	line := "2026-12-27 12:34:56 INFO SomeService - request completed successfully in 12ms id=abcdef123456\n"
	var b strings.Builder
	for b.Len() < 16<<20 {
		b.WriteString(line)
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	b.Reset()

	a := newTestApp(t)
	a.newUntitled()
	tt := ui.NewTester(a.view, 1360, 860)
	tt.Frame()

	runtime.GC()
	debug.FreeOSMemory()
	var base runtime.MemStats
	runtime.ReadMemStats(&base)

	d, err := a.openPath(p)
	if err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	runtime.GC()
	debug.FreeOSMemory()
	var open runtime.MemStats
	runtime.ReadMemStats(&open)
	if open.HeapInuse < base.HeapInuse+8<<20 {
		t.Fatalf("large document did not stay in memory as expected: base=%.1fMB open=%.1fMB",
			float64(base.HeapInuse)/1e6, float64(open.HeapInuse)/1e6)
	}

	if !a.closeDocumentAfterPrompt(d) {
		t.Fatal("closing large document failed")
	}
	d = nil
	beforeRuns := a.gcRuns.Load()
	tt.Frame()
	deadline := time.Now().Add(3 * time.Second)
	for a.gcRuns.Load() == beforeRuns && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if a.gcRuns.Load() == beforeRuns {
		t.Fatal("closing the tab did not run the deferred collection after the frame")
	}
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	if after.HeapAlloc > base.HeapAlloc+4<<20 {
		t.Errorf("heap after closing large document = %.1fMB, base = %.1fMB (open = %.1fMB)",
			float64(after.HeapAlloc)/1e6, float64(base.HeapAlloc)/1e6, float64(open.HeapAlloc)/1e6)
	}
	if after.HeapInuse > open.HeapInuse-8<<20 {
		t.Errorf("heap in use did not drop: open=%.1fMB after=%.1fMB",
			float64(open.HeapInuse)/1e6, float64(after.HeapInuse)/1e6)
	}
	if unreleased := after.HeapIdle - after.HeapReleased; unreleased > 8<<20 {
		t.Errorf("freed pages were not released to the OS: idle=%.1fMB released=%.1fMB unreleased=%.1fMB",
			float64(after.HeapIdle)/1e6, float64(after.HeapReleased)/1e6, float64(unreleased)/1e6)
	}
}

// TestCountInBufferChunkBoundary checks the chunked hover word counter against
// strings.Count, including matches spanning chunk boundaries.
func TestCountInBufferChunkBoundary(t *testing.T) {
	text := strings.Repeat("ab", 40000)
	for _, sub := range []string{"a", "b", "ab", "ba", "aba", "abab", "bab", "zz", "aa"} {
		buf := editor.NewBuffer(text)
		if got, want := countInBuffer(buf, sub), strings.Count(text, sub); got != want {
			t.Errorf("countInBuffer(%q) = %d, want %d", sub, got, want)
		}
	}
	if got := countInBuffer(editor.NewBuffer(""), "a"); got != 0 {
		t.Errorf("empty buffer count = %d, want 0", got)
	}
	if got := countInBuffer(editor.NewBuffer("abc"), ""); got != 0 {
		t.Errorf("empty pattern count = %d, want 0", got)
	}
}
