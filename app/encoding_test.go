package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestEncodingRoundTrips(t *testing.T) {
	texts := []struct {
		name string
		text string
	}{
		{"ascii", "hello world\r\nsecond line\r\n"},
		{"unicode", "Hello, 世界! café — Καλημέρα — 😀\r\nsecond\r\n"},
		{"cjk-mixed", "中文测试\n日本語テスト\n한국어\n"},
	}
	for _, enc := range []string{EncUTF8, EncUTF8BOM, EncUTF16LE, EncUTF16BE, EncUTF32LE, EncUTF32BE} {
		for _, tc := range texts {
			encBytes, err := encodeWithEncoding(tc.text, enc)
			if err != nil {
				t.Fatalf("%s/%s encode: %v", enc, tc.name, err)
			}
			if bom := encodingBOM(enc); bom != nil && !bytes.HasPrefix(encBytes, bom) {
				t.Errorf("%s/%s: missing BOM", enc, tc.name)
			}
			got, err := decodeWithEncoding(encBytes, enc)
			if err != nil {
				t.Fatalf("%s/%s decode: %v", enc, tc.name, err)
			}
			if got != tc.text {
				t.Errorf("%s/%s roundtrip = %q, want %q", enc, tc.name, got, tc.text)
			}
			det := detectEncoding(encBytes, "")
			if enc == EncUTF8 && tc.name == "ascii" {
				if det != EncUTF8 {
					t.Errorf("detect ASCII = %s", det)
				}
			} else if det != enc {
				t.Errorf("detect %s/%s = %s, want %s", enc, tc.name, det, enc)
			}
		}
	}
}

func TestLegacyEncodings(t *testing.T) {
	cases := []struct {
		enc  string
		text string
	}{
		{EncANSI, "café — “quotes” €\r\n"},
		{EncLatin1, "café naïve\r\n"},
		{EncGBK, "中文编码测试\r\n第二行\r\n"},
		{EncGB18030, "中文编码测试\r\n第二行\r\n"},
		{EncBig5, "繁體中文測試\r\n"},
		{EncShiftJIS, "日本語のテスト\r\n"},
		{EncEUCJP, "日本語のテスト\r\n"},
		{EncEUCKR, "한국어 테스트\r\n"},
	}
	for _, tc := range cases {
		b, err := encodeWithEncoding(tc.text, tc.enc)
		if err != nil {
			t.Fatalf("%s encode: %v", tc.enc, err)
		}
		got, err := decodeWithEncoding(b, tc.enc)
		if err != nil {
			t.Fatalf("%s decode: %v", tc.enc, err)
		}
		if got != tc.text {
			t.Errorf("%s roundtrip = %q, want %q", tc.enc, got, tc.text)
		}
		if _, err := encodeWithEncoding("unencodable: 😀", tc.enc); err == nil {
			if tc.enc != EncGB18030 { // GB18030 can encode emoji as four-byte sequences
				t.Errorf("%s accepted an emoji, want an encoding error", tc.enc)
			}
		}
	}
}

func TestDetectBOMlessUTF16AndFallback(t *testing.T) {
	// Mostly ASCII text encoded as UTF-16 LE/BE without a BOM.
	le := []byte{'H', 0, 'i', 0, '!', 0, '\n', 0, 'x', 0}
	if got := detectEncoding(le, ""); got != EncUTF16LE {
		t.Errorf("BOM-less UTF-16LE detected as %s", got)
	}
	be := []byte{0, 'H', 0, 'i', 0, '!', 0, '\n', 0, 'x'}
	if got := detectEncoding(be, ""); got != EncUTF16BE {
		t.Errorf("BOM-less UTF-16BE detected as %s", got)
	}
	// Latin-1 bytes are not valid UTF-8 and fall back to the preferred
	// single-byte encoding.
	data := []byte{'c', 'a', 'f', 0xE9, '\r', '\n'}
	if got := detectEncoding(data, ""); got != EncANSI {
		t.Errorf("fallback encoding = %s, want %s", got, EncANSI)
	}
	if got := detectEncoding(data, EncGBK); got != EncGBK {
		t.Errorf("fallback encoding = %s, want %s", got, EncGBK)
	}
}

func TestSaveAndLoadPreservesEncodingAndLineEndings(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "utf16.txt")
	original := "first line\r\nsecond line — café\r\nthird\r\n"
	raw, err := encodeWithEncoding(original, EncUTF16LE)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.loadDocument(path, "", a.cfg.DefaultEncoding)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if d.Encoding != EncUTF16LE {
		t.Errorf("detected encoding = %s, want UTF-16 LE", d.Encoding)
	}
	if got := d.Buf.String(); got != "first line\nsecond line — café\nthird\n" {
		t.Errorf("buffer text = %q", got)
	}
	if got := d.EOLSig.Peek(); got != "CRLF" {
		t.Errorf("EOL = %s, want CRLF", got)
	}
	// Edit and save: bytes must be UTF-16 LE with BOM and CRLF endings.
	d.Buf.Edit(editor.Edit{Start: 0, End: 0, Text: "edited "})
	if err := a.saveDocument(d, ""); err != nil {
		t.Fatalf("save: %v", err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(saved, []byte{0xFF, 0xFE}) {
		t.Errorf("saved file lost its UTF-16 LE BOM")
	}
	decoded, err := decodeWithEncoding(saved, EncUTF16LE)
	if err != nil {
		t.Fatal(err)
	}
	want := "edited first line\r\nsecond line — café\r\nthird\r\n"
	if decoded != want {
		t.Errorf("saved text = %q, want %q", decoded, want)
	}
	if d.isDirty() {
		t.Errorf("document still dirty after save")
	}
}

func TestSaveAsUTF8BOMAndConvert(t *testing.T) {
	a := newTestApp(t)
	d := a.newUntitled()
	d.Buf.Reset("héllo\nworld\n")
	// Converting to UTF-8 BOM adds a BOM on save.
	if err := a.setDocumentEncoding(d, EncUTF8BOM); err != nil {
		t.Fatal(err)
	}
	if !d.isDirty() {
		t.Errorf("encoding conversion alone should mark the document dirty")
	}
	if d.EncodingSig.Peek() != EncUTF8BOM {
		t.Errorf("encoding signal = %q", d.EncodingSig.Peek())
	}
	path := filepath.Join(t.TempDir(), "bom.txt")
	if err := a.saveDocument(d, path); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		t.Errorf("saved file does not start with a UTF-8 BOM: % x", data[:min(4, len(data))])
	}
	// héllo is representable in Windows-1252, Chinese text is not.
	if err := a.setDocumentEncoding(d, EncANSI); err != nil {
		t.Fatalf("converting héllo to Windows-1252: %v", err)
	}
	cn := a.newDocument("", "中文\n", EncUTF8BOM, nil, false)
	if err := a.setDocumentEncoding(cn, EncANSI); err == nil {
		t.Errorf("converting Chinese text to Windows-1252 should fail")
	}
	if cn.Encoding != EncUTF8BOM {
		t.Errorf("failed conversion changed encoding to %s", cn.Encoding)
	}
	if got := cn.Buf.String(); got != "中文\n" {
		t.Errorf("text changed after failed conversion: %q", got)
	}
}

func TestLoadAsEncoding(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.txt")
	// "café" in Windows-1252: 0xE9 is not valid UTF-8.
	data := []byte{'c', 'a', 'f', 0xE9, '\n'}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := a.loadDocument(path, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if d.Encoding != EncANSI {
		t.Fatalf("fallback encoding = %s, want Windows-1252", d.Encoding)
	}
	if got := d.Buf.String(); got != "café\n" {
		t.Errorf("decoded = %q", got)
	}
	// Load as Latin-1 decodes the same byte differently.
	if err := a.loadAsEncoding(d, EncLatin1); err != nil {
		t.Fatal(err)
	}
	if got := d.Buf.String(); got != "café\n" { // 0xE9 is é in both, so same text
		t.Errorf("latin1 decoded = %q", got)
	}
	// Load as UTF-8 replaces invalid bytes with the replacement character.
	if err := a.loadAsEncoding(d, EncUTF8); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(d.Buf.String(), "\uFFFD") {
		t.Errorf("UTF-8 with invalid bytes = %q, want replacement rune", d.Buf.String())
	}
}
