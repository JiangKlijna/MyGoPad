package encoding

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

// Encodings supported by MyGoPad. The names are the ones shown in the
// status bar and in the Load as / Convert to menus.
const (
	EncUTF8     = "UTF-8"
	EncUTF8BOM  = "UTF-8 BOM"
	EncUTF16LE  = "UTF-16 LE"
	EncUTF16BE  = "UTF-16 BE"
	EncUTF32LE  = "UTF-32 LE"
	EncUTF32BE  = "UTF-32 BE"
	EncANSI     = "Windows-1252"
	EncLatin1   = "ISO-8859-1"
	EncGB18030  = "GB18030"
	EncGBK      = "GBK"
	EncBig5     = "Big5"
	EncShiftJIS = "Shift_JIS"
	EncEUCJP    = "EUC-JP"
	EncEUCKR    = "EUC-KR"
)

// EncodingNames lists every encoding the app can load and save, in menu order.
var EncodingNames = []string{
	EncUTF8, EncUTF8BOM, EncUTF16LE, EncUTF16BE, EncUTF32LE, EncUTF32BE,
	EncANSI, EncLatin1, EncGB18030, EncGBK, EncBig5, EncShiftJIS, EncEUCJP, EncEUCKR,
}

// encodingBOM returns the byte order mark of enc, or nil.
func EncodingBOM(enc string) []byte {
	switch enc {
	case EncUTF8BOM:
		return []byte{0xEF, 0xBB, 0xBF}
	case EncUTF16LE:
		return []byte{0xFF, 0xFE}
	case EncUTF16BE:
		return []byte{0xFE, 0xFF}
	case EncUTF32LE:
		return []byte{0xFF, 0xFE, 0x00, 0x00}
	case EncUTF32BE:
		return []byte{0x00, 0x00, 0xFE, 0xFF}
	}
	return nil
}

// isBinaryData reports whether data looks like a binary file rather than
// text. UTF-16 and UTF-32 text contains NUL bytes, so BOM-marked Unicode text
// is not binary.
func isBinaryData(data []byte) bool {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}),
		bytes.HasPrefix(data, []byte{0xFE, 0xFF}),
		bytes.HasPrefix(data, []byte{0x00, 0x00, 0xFE, 0xFF}):
		return false
	}
	return bytes.IndexByte(data, 0) >= 0
}

// detectEncoding guesses a file's encoding from its BOM and contents. Files
// that are valid UTF-8 are UTF-8; files with BOMs are what the BOM says;
// other files use fallback, or Windows-1252 when fallback is empty.
func detectEncoding(data []byte, fallback string) string {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		return EncUTF8BOM
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE, 0x00, 0x00}):
		return EncUTF32LE
	case bytes.HasPrefix(data, []byte{0x00, 0x00, 0xFE, 0xFF}):
		return EncUTF32BE
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return EncUTF16LE
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return EncUTF16BE
	}
	if len(data) == 0 {
		return EncUTF8
	}
	// NUL bytes are valid UTF-8, so check for BOM-less UTF-32/16 before
	// accepting the bytes as UTF-8.
	if enc := detectBOMlessUTF32(data); enc != "" {
		return enc
	}
	if enc := detectBOMlessUTF16(data); enc != "" {
		return enc
	}
	if utf8.Valid(data) {
		return EncUTF8
	}
	if fallback != "" && fallback != EncUTF8 && fallback != EncUTF8BOM {
		return fallback
	}
	return EncANSI
}

// detectBOMlessUTF16 notices the alternating zero bytes of mostly ASCII text
// stored as UTF-16 without a BOM.
func detectBOMlessUTF16(data []byte) string {
	if len(data) < 4 || len(data)%2 != 0 {
		return ""
	}
	n := min(len(data), 4096)
	n -= n % 2
	var evenZero, oddZero int
	for i := 0; i < n; i += 2 {
		if data[i] == 0 {
			evenZero++
		}
		if data[i+1] == 0 {
			oddZero++
		}
	}
	pairs := n / 2
	switch {
	case oddZero > pairs/2 && evenZero < pairs/4:
		return EncUTF16LE
	case evenZero > pairs/2 && oddZero < pairs/4:
		return EncUTF16BE
	}
	return ""
}

// detectBOMlessUTF32 notices UTF-32 without a BOM by the zero bytes of its
// code units.
func detectBOMlessUTF32(data []byte) string {
	if len(data) < 8 || len(data)%4 != 0 {
		return ""
	}
	n := min(len(data), 4096)
	n -= n % 4
	var zero [4]int
	for i := 0; i < n; i++ {
		if data[i] == 0 {
			zero[i%4]++
		}
	}
	units := n / 4
	le := zero[1] > units/2 && zero[2] > units/2 && zero[3] > units/2 && zero[0] < units/8
	be := zero[0] > units/2 && zero[1] > units/2 && zero[2] > units/2 && zero[3] < units/8
	switch {
	case le:
		return EncUTF32LE
	case be:
		return EncUTF32BE
	}
	return ""
}

// textEncoding returns the x/text encoding for enc, for the single-byte and
// multi-byte encodings. The Unicode encodings and UTF-8 are handled directly
// by decodeBytes and encodeString.
func textEncoding(enc string) (encoding.Encoding, bool) {
	switch enc {
	case EncANSI:
		return charmap.Windows1252, true
	case EncLatin1:
		return charmap.ISO8859_1, true
	case EncGB18030:
		return simplifiedchinese.GB18030, true
	case EncGBK:
		return simplifiedchinese.GBK, true
	case EncBig5:
		return traditionalchinese.Big5, true
	case EncShiftJIS:
		return japanese.ShiftJIS, true
	case EncEUCJP:
		return japanese.EUCJP, true
	case EncEUCKR:
		return korean.EUCKR, true
	}
	return nil, false
}

// decodeFileText decodes bytes read from a file into UTF-8. For UTF-8 it
// returns a string sharing data's bytes instead of copying the whole file;
// callers must not modify data afterwards. The buffer copies the text into its
// rope, so the shared bytes are released once loading finishes.
func decodeFileText(data []byte, enc string) (string, error) {
	if enc == EncUTF8 || enc == EncUTF8BOM {
		b := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
		if len(b) == 0 {
			return "", nil
		}
		return unsafe.String(unsafe.SliceData(b), len(b)), nil
	}
	return decodeWithEncoding(data, enc)
}

// decodeWithEncoding decodes data in enc into UTF-8, keeping its line endings.
func decodeWithEncoding(data []byte, enc string) (string, error) {
	switch enc {
	case EncUTF8:
		return string(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})), nil
	case EncUTF8BOM:
		return string(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})), nil
	case EncUTF16LE, EncUTF16BE:
		data = bytes.TrimPrefix(data, []byte{0xFF, 0xFE})
		data = bytes.TrimPrefix(data, []byte{0xFE, 0xFF})
		if len(data)%2 != 0 {
			data = data[:len(data)-1]
		}
		u := make([]uint16, len(data)/2)
		for i := range u {
			if enc == EncUTF16LE {
				u[i] = binary.LittleEndian.Uint16(data[i*2:])
			} else {
				u[i] = binary.BigEndian.Uint16(data[i*2:])
			}
		}
		return string(utf16.Decode(u)), nil
	case EncUTF32LE, EncUTF32BE:
		data = bytes.TrimPrefix(data, []byte{0xFF, 0xFE, 0x00, 0x00})
		data = bytes.TrimPrefix(data, []byte{0x00, 0x00, 0xFE, 0xFF})
		var b bytes.Buffer
		for i := 0; i+3 < len(data); i += 4 {
			var r rune
			if enc == EncUTF32LE {
				r = rune(binary.LittleEndian.Uint32(data[i:]))
			} else {
				r = rune(binary.BigEndian.Uint32(data[i:]))
			}
			if !utf8.ValidRune(r) {
				r = utf8.RuneError
			}
			b.WriteRune(r)
		}
		return b.String(), nil
	}
	if e, ok := textEncoding(enc); ok {
		out, err := e.NewDecoder().Bytes(data)
		if err != nil {
			return "", fmt.Errorf("decode as %s: %w", enc, err)
		}
		return string(out), nil
	}
	return "", fmt.Errorf("unknown encoding %q", enc)
}

// encodeWithEncoding encodes UTF-8 text (with its line endings) in enc,
// including the encoding's BOM where it has one.
func encodeWithEncoding(text, enc string) ([]byte, error) {
	switch enc {
	case EncUTF8:
		return []byte(text), nil
	case EncUTF8BOM:
		return append(append([]byte{}, 0xEF, 0xBB, 0xBF), text...), nil
	case EncUTF16LE, EncUTF16BE:
		s := text
		if enc == EncUTF16LE {
			s = string(bytes.TrimPrefix([]byte(s), []byte{0xEF, 0xBB, 0xBF}))
		}
		u := utf16.Encode([]rune(s))
		out := make([]byte, 0, 2+len(u)*2)
		out = append(out, EncodingBOM(enc)...)
		for _, c := range u {
			var tmp [2]byte
			if enc == EncUTF16LE {
				binary.LittleEndian.PutUint16(tmp[:], c)
			} else {
				binary.BigEndian.PutUint16(tmp[:], c)
			}
			out = append(out, tmp[:]...)
		}
		return out, nil
	case EncUTF32LE, EncUTF32BE:
		out := append([]byte{}, EncodingBOM(enc)...)
		for _, r := range text {
			var tmp [4]byte
			if enc == EncUTF32LE {
				binary.LittleEndian.PutUint32(tmp[:], uint32(r))
			} else {
				binary.BigEndian.PutUint32(tmp[:], uint32(r))
			}
			out = append(out, tmp[:]...)
		}
		return out, nil
	}
	if e, ok := textEncoding(enc); ok {
		out, err := e.NewEncoder().Bytes([]byte(text))
		if err != nil {
			return nil, fmt.Errorf("text contains characters that %s cannot store; use Convert to to change the encoding first", enc)
		}
		// Some x/text encoders substitute HTML entities or question marks
		// for unrepresentable runes instead of failing. Verify the bytes
		// decode back to the same text so saving never silently loses data.
		back, err := e.NewDecoder().Bytes(out)
		if err != nil || string(back) != text {
			return nil, fmt.Errorf("text contains characters that %s cannot store; use Convert to to change the encoding first", enc)
		}
		return out, nil
	}
	return nil, fmt.Errorf("unknown encoding %q", enc)
}

// Exported API used by the application package.

func DetectEncoding(data []byte, fallback string) string { return detectEncoding(data, fallback) }
func DecodeWithEncoding(data []byte, enc string) (string, error) {
	return decodeWithEncoding(data, enc)
}
func DecodeFileText(data []byte, enc string) (string, error) { return decodeFileText(data, enc) }
func EncodeWithEncoding(text, enc string) ([]byte, error) {
	return encodeWithEncoding(text, enc)
}
func IsBinaryData(data []byte) bool { return isBinaryData(data) }
