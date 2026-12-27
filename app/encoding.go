package app

import enc "github.com/jiangklijna/MyGoPad/internal/encoding"

// Compatibility aliases over internal/encoding so the application keeps its
// existing names for encodings and conversions.
const (
	EncUTF8     = enc.EncUTF8
	EncUTF8BOM  = enc.EncUTF8BOM
	EncUTF16LE  = enc.EncUTF16LE
	EncUTF16BE  = enc.EncUTF16BE
	EncUTF32LE  = enc.EncUTF32LE
	EncUTF32BE  = enc.EncUTF32BE
	EncANSI     = enc.EncANSI
	EncLatin1   = enc.EncLatin1
	EncGB18030  = enc.EncGB18030
	EncGBK      = enc.EncGBK
	EncBig5     = enc.EncBig5
	EncShiftJIS = enc.EncShiftJIS
	EncEUCJP    = enc.EncEUCJP
	EncEUCKR    = enc.EncEUCKR
)

var EncodingNames = enc.EncodingNames

func encodingBOM(encName string) []byte { return enc.EncodingBOM(encName) }
func detectEncoding(data []byte, fallback string) string {
	return enc.DetectEncoding(data, fallback)
}
func decodeWithEncoding(data []byte, encName string) (string, error) {
	return enc.DecodeWithEncoding(data, encName)
}
func decodeFileText(data []byte, encName string) (string, error) {
	return enc.DecodeFileText(data, encName)
}
func encodeWithEncoding(text, encName string) ([]byte, error) {
	return enc.EncodeWithEncoding(text, encName)
}
func isBinaryData(data []byte) bool { return enc.IsBinaryData(data) }
