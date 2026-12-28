package plugins

import (
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

// decodeTextForCodePage converts command output from a Windows code page to
// UTF-8. cmd.exe built-ins such as "date /t" write text in the console/OEM
// code page (for example GBK/936 on Chinese Windows), so decoding them as
// raw UTF-8 used to produce mojibake. Unknown code pages and UTF-8 (65001)
// pass the bytes through unchanged.
func decodeTextForCodePage(data []byte, cp int) string {
	if len(data) == 0 || cp == 0 || cp == 65001 {
		return string(data)
	}
	var enc encoding.Encoding
	switch cp {
	case 936:
		enc = simplifiedchinese.GBK
	case 54936:
		enc = simplifiedchinese.GB18030
	case 950:
		enc = traditionalchinese.Big5
	case 932:
		enc = japanese.ShiftJIS
	case 949:
		enc = korean.EUCKR
	case 51932, 20932:
		enc = japanese.EUCJP
	case 1252:
		enc = charmap.Windows1252
	case 28591:
		enc = charmap.ISO8859_1
	case 437:
		enc = charmap.CodePage437
	case 850:
		enc = charmap.CodePage850
	case 852:
		enc = charmap.CodePage852
	case 855:
		enc = charmap.CodePage855
	case 858:
		enc = charmap.CodePage858
	case 860:
		enc = charmap.CodePage860
	case 862:
		enc = charmap.CodePage862
	case 863:
		enc = charmap.CodePage863
	case 865:
		enc = charmap.CodePage865
	case 866:
		enc = charmap.CodePage866
	}
	if enc == nil {
		return string(data)
	}
	out, err := enc.NewDecoder().Bytes(data)
	if err != nil {
		return string(data)
	}
	return string(out)
}
