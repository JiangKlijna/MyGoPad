package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMemoryError(t *testing.T) {
	if err := loadMemoryError(1<<30, 8<<30); err != nil {
		t.Errorf("1GB with 8GB available marked too large: %v", err)
	}
	if err := loadMemoryError(3<<30, 4<<30); err == nil {
		t.Error("3GB with 4GB available should exceed the loading budget")
	}
	if err := loadMemoryError(100<<30, 0); err != nil {
		t.Errorf("unknown available memory should skip the preflight: %v", err)
	}
}

func TestBinaryFilesOpenInsteadOfBeingRejected(t *testing.T) {
	dir := t.TempDir()
	mp4 := filepath.Join(dir, "clip.mp4")
	// Video-like bytes with NULs: no binary or extension rejection is applied,
	// so it opens as text (decoded with the fallback encoding).
	data := make([]byte, 1<<20)
	copy(data, []byte{0, 0, 0, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2'})
	if err := os.WriteFile(mp4, data, 0o644); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t)
	d, err := a.openPath(mp4)
	if err != nil {
		t.Fatalf("openPath(clip.mp4) = %v, want it to open", err)
	}
	if d.Preview || d.ReadOnly {
		t.Errorf("small binary file opened as preview/read-only: preview=%v readOnly=%v", d.Preview, d.ReadOnly)
	}
	renamed := filepath.Join(dir, "renamed.txt")
	if err := os.WriteFile(renamed, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.openPath(renamed); err != nil {
		t.Fatalf("openPath(renamed.txt) = %v, want it to open", err)
	}
	if len(a.docs.Peek()) != 2 {
		t.Errorf("opened documents = %d, want 2", len(a.docs.Peek()))
	}
}

func TestFileLargerThanSystemMemoryIsRejected(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "too-big.log")
	if err := os.WriteFile(p, []byte(strings.Repeat("log line\n", 128<<10)), 0o644); err != nil {
		t.Fatal(err)
	}
	oldAvail := availableMemory
	oldTotal := totalMemory
	availableMemory = func() uint64 { return 4 << 30 }
	totalMemory = func() uint64 { return 512 << 10 }
	defer func() {
		availableMemory = oldAvail
		totalMemory = oldTotal
	}()

	a := newTestApp(t)
	if _, err := a.openPath(p); err == nil || !strings.Contains(err.Error(), "larger than this system's memory") {
		t.Fatalf("file larger than system memory error = %v, want hard system-memory rejection", err)
	}
	if len(a.docs.Peek()) != 0 {
		t.Errorf("system-memory-rejected file was added as a document")
	}

	totalMemory = func() uint64 { return 4 << 30 }
	if _, err := a.openPath(p); err != nil {
		t.Fatalf("file within system memory should open: %v", err)
	}
}

func TestHugeFileOpensAsReadOnlyPreview(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "huge.log")
	content := strings.Repeat("log line\n", 128<<10) // 1 MiB
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	oldAvail := availableMemory
	oldLimit := previewLimitBytes
	availableMemory = func() uint64 { return 32 << 20 }
	previewLimitBytes = 4096
	defer func() {
		availableMemory = oldAvail
		previewLimitBytes = oldLimit
	}()

	a := newTestApp(t)
	d, err := a.openPath(p)
	if err != nil {
		t.Fatalf("openPath(huge file) = %v, want a read-only preview instead of rejection", err)
	}
	if !d.Preview || !d.ReadOnly || !d.St.ReadOnly {
		t.Errorf("huge file flags: preview=%v readOnly=%v stateReadOnly=%v", d.Preview, d.ReadOnly, d.St.ReadOnly)
	}
	if d.Buf.Len() != int(previewLimitBytes) {
		t.Errorf("preview buffer length = %d, want %d", d.Buf.Len(), previewLimitBytes)
	}
	if got := d.Title.Peek(); !strings.HasSuffix(got, "(preview)") {
		t.Errorf("preview tab title = %q, want (preview) suffix", got)
	}
	if got := d.SizeSig.Peek(); !strings.Contains(got, "preview of") {
		t.Errorf("preview size status = %q, want preview of original size", got)
	}
	if !strings.Contains(a.toastText.Peek(), "read-only preview") {
		t.Errorf("preview toast = %q", a.toastText.Peek())
	}
	// A preview must never overwrite the original file, and Read-only cannot
	// be turned off to make it editable.
	if err := a.saveDocument(d, ""); err == nil {
		t.Error("saving a preview over the original unexpectedly succeeded")
	}
	if info, err := os.Stat(p); err != nil || info.Size() != int64(len(content)) {
		t.Errorf("original file changed after blocked save: size=%v err=%v", info, err)
	}
	a.toggleReadOnlyActive()
	if !d.ReadOnly {
		t.Error("toggleReadOnlyActive turned off read-only on a preview")
	}
	// With plenty of memory the same file opens fully after closing the preview.
	availableMemory = func() uint64 { return 4 << 30 }
	a.closeDocumentAfterPrompt(d)
	dFull, err := a.openPath(p)
	if err != nil {
		t.Fatalf("openPath with enough memory failed: %v", err)
	}
	if dFull.Preview || dFull.Buf.Len() != len(content) {
		t.Errorf("full open: preview=%v len=%d, want false/%d", dFull.Preview, dFull.Buf.Len(), len(content))
	}
}
