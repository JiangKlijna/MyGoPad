package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// previewLimitBytes is how much of a file that would not fit in available
// memory is shown in a read-only preview tab. Any file opens: there is no
// binary or extension rejection; only the amount read is bounded when loading
// the whole file would exhaust memory.
var previewLimitBytes int64 = 16 << 20

// loadMemoryHeadroom is kept free on top of the estimate of roughly twice the
// file size needed while loading: the bytes returned by ReadFile stay alive
// until the editor Buffer has built its rope copy.
const loadMemoryHeadroom = 128 << 20

// availableMemory and totalMemory are replaceable in tests; normal loads use
// the current available and total physical memory.
var availableMemory = availableMemoryBytes
var totalMemory = totalMemoryBytes

// systemMemoryLimitError rejects a file whose size alone exceeds the system's
// physical memory. Unlike binary content heuristics this is a hard resource
// limit: such a file cannot be loaded into memory on this machine at all.
func systemMemoryLimitError(path string, size int64, total uint64) error {
	if size <= 0 || total == 0 || uint64(size) <= total {
		return nil
	}
	return fmt.Errorf("%s is larger than this system's memory (%s file, %s memory); cannot open it",
		filepath.Base(path), formatBytes(size), formatBytes(int64(total)))
}

// loadMemoryError reports whether a file of size bytes would exceed a safe
// loading budget given available bytes of free memory. It is used to decide
// between a full load and a bounded read-only preview, never to reject a file.
func loadMemoryError(size int64, available uint64) error {
	if size <= 0 || available == 0 {
		return nil
	}
	need := uint64(size)*2 + loadMemoryHeadroom
	limit := available - available/4
	if need <= limit {
		return nil
	}
	return fmt.Errorf("needs about %s, %s available", formatBytes(int64(need)), formatBytes(int64(available)))
}

// shouldPreviewFile reports whether size should open as a bounded read-only
// preview instead of being loaded whole.
func shouldPreviewFile(size int64, available uint64) bool {
	return size > previewLimitBytes && loadMemoryError(size, available) != nil
}

// readFilePrefix reads up to max bytes from the start of path.
func readFilePrefix(path string, max int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, max)
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, err
	}
	return buf[:n], nil
}

// loadFileText reads path as text. A file larger than the system's physical
// memory is rejected; when size fits total memory but exceeds the safe loading
// budget given currently available memory it reads only the preview prefix and
// reports preview=true; otherwise it reads the whole file. Any file content and
// extension is accepted.
func loadFileText(path string, size int64, forcedEncoding, fallbackEncoding string) (text, enc string, preview bool, err error) {
	if err := systemMemoryLimitError(path, size, totalMemory()); err != nil {
		return "", "", false, err
	}
	preview = shouldPreviewFile(size, availableMemory())
	var data []byte
	if preview {
		data, err = readFilePrefix(path, previewLimitBytes)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return "", "", false, err
	}
	enc = forcedEncoding
	if enc == "" {
		enc = detectEncoding(data, fallbackEncoding)
	}
	text, err = decodeFileText(data, enc)
	if err != nil {
		return "", "", false, err
	}
	if enc == EncUTF8 || enc == EncUTF8BOM {
		if !utf8.ValidString(text) {
			text = strings.ToValidUTF8(text, "\uFFFD")
		}
	}
	return text, enc, preview, nil
}
