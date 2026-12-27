package bowpadlang

import (
	"github.com/egoist/mygo/ui/editor"
)

func hexValue(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'f':
		return int(b-'a') + 10
	case b >= 'A' && b <= 'F':
		return int(b-'A') + 10
	}
	return -1
}

func hexField(line string, pos, n int) (int, bool) {
	end := pos + n
	if pos < 0 || end > len(line) {
		return pos, false
	}
	for i := pos; i < end; i++ {
		if hexValue(line[i]) < 0 {
			return pos, false
		}
	}
	return end, true
}

func hexByteAt(line string, pos int) int {
	return hexValue(line[pos])<<4 | hexValue(line[pos+1])
}

// hexIntelTokenizer implements BowPad's SCLEX_IHEX literal record styles for
// Intel HEX lines :LLAAAATT[DD...]CC.
type hexIntelTokenizer struct{}

func (hexIntelTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	if line == "" {
		return nil, 0
	}
	if line[0] != ':' {
		b.add(len(line), editor.TokenEmphasis) // GARBAGE 0080FF italic
		return b.finish(len(line), editor.TokenText), 0
	}
	b.add(1, editor.TokenText) // RECSTART $(DEFAULT)
	i := 1
	countEnd, ok := hexField(line, i, 2)
	if !ok {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	byteCount := hexByteAt(line, i)
	b.add(countEnd, editor.TokenProperty) // BYTECOUNT 808000
	i = countEnd
	addrEnd, ok := hexField(line, i, 4)
	if !ok {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	typeEnd, ok := hexField(line, addrEnd, 2)
	if !ok {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	recType := hexByteAt(line, addrEnd)
	addrKind := editor.TokenLink // DATAADDRESS/STARTADDRESS/EXTENDEDADDRESS 0080FF
	switch {
	case recType == 1:
		addrKind = editor.TokenEscape // NOADDRESS 8000FF
	case recType > 5:
		addrKind = editor.TokenEmphasis // ADDRESSFIELD UNKNOWN 0080FF italic
	}
	b.add(addrEnd, addrKind)
	typeKind := editor.TokenMeta // RECTYPE 800000
	if recType > 5 {
		typeKind = editor.TokenRegexp // RECTYPE UNKNOWN 800000 italic
	}
	b.add(typeEnd, typeKind)
	i = typeEnd
	if byteCount > 0 {
		dataEnd, ok := hexField(line, i, byteCount*2)
		if !ok {
			b.add(len(line), editor.TokenEmphasis)
			return b.finish(len(line), editor.TokenText), 0
		}
		b.add(dataEnd, editor.TokenStrong) // DATA ODD/EVEN 000000 bold
		i = dataEnd
	}
	if sumEnd, ok := hexField(line, i, 2); ok {
		b.add(sumEnd, editor.TokenCode) // CHECKSUM 00C000
		i = sumEnd
	}
	if i < len(line) {
		b.add(len(line), editor.TokenEmphasis)
	}
	return b.finish(len(line), editor.TokenText), 0
}

// hexSRecordTokenizer implements BowPad's SCLEX_SREC literal record styles for
// Motorola S-record lines S<type><count><address><data><checksum>.
type hexSRecordTokenizer struct{}

func (hexSRecordTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	if line == "" {
		return nil, 0
	}
	if line[0] != 'S' || len(line) < 2 {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	b.add(1, editor.TokenText) // RECSTART
	recType := line[1]
	known := true
	addrBytes := 0
	addrKind := editor.TokenLink
	switch recType {
	case '0', '1', '9':
		addrBytes, addrKind = 2, editor.TokenLink
	case '2', '8':
		addrBytes, addrKind = 3, editor.TokenLink
	case '3', '7':
		addrBytes, addrKind = 4, editor.TokenLink
	case '5':
		addrBytes, addrKind = 2, editor.TokenEscape // RECCOUNT 8000FF
	case '6':
		addrBytes, addrKind = 3, editor.TokenEscape
	default:
		known = false
	}
	typeKind := editor.TokenMeta // RECTYPE 800000
	if !known {
		typeKind = editor.TokenRegexp // RECTYPE UNKNOWN 800000 italic
	}
	b.add(2, typeKind)
	i := 2
	countEnd, ok := hexField(line, i, 2)
	if !ok {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	byteCount := hexByteAt(line, i)
	b.add(countEnd, editor.TokenProperty) // BYTECOUNT 808000
	i = countEnd
	if !known {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	addrEnd, ok := hexField(line, i, addrBytes*2)
	if !ok {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	b.add(addrEnd, addrKind)
	i = addrEnd
	dataBytes := byteCount - addrBytes - 1
	if dataBytes < 0 {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	if dataBytes > 0 {
		dataEnd, ok := hexField(line, i, dataBytes*2)
		if !ok {
			b.add(len(line), editor.TokenEmphasis)
			return b.finish(len(line), editor.TokenText), 0
		}
		b.add(dataEnd, editor.TokenStrong) // DATA ODD/EVEN 000000 bold
		i = dataEnd
	}
	if sumEnd, ok := hexField(line, i, 2); ok {
		b.add(sumEnd, editor.TokenCode) // CHECKSUM 00C000
		i = sumEnd
	}
	if i < len(line) {
		b.add(len(line), editor.TokenEmphasis)
	}
	return b.finish(len(line), editor.TokenText), 0
}

// hexTekTokenizer implements BowPad's SCLEX_TEHEX record styles for Tektronix
// HEX lines %LLAAAATT[DD...]CC with an optional trailing '.' terminator.
type hexTekTokenizer struct{}

func (hexTekTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	if line == "" {
		return nil, 0
	}
	if line[0] != '%' {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	b.add(1, editor.TokenText) // RECSTART
	i := 1
	countEnd, ok := hexField(line, i, 2)
	if !ok {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	byteCount := hexByteAt(line, i)
	b.add(countEnd, editor.TokenProperty) // BYTECOUNT 808000
	i = countEnd
	addrEnd, ok := hexField(line, i, 4)
	if !ok {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	typeEnd, ok := hexField(line, addrEnd, 2)
	if !ok {
		b.add(len(line), editor.TokenEmphasis)
		return b.finish(len(line), editor.TokenText), 0
	}
	recType := hexByteAt(line, addrEnd)
	addrKind := editor.TokenLink // DATAADDRESS 0080FF
	switch {
	case recType == 8 || recType == 9:
		addrKind = editor.TokenEscape // termination/start records carry no data address
	case recType > 9:
		addrKind = editor.TokenEmphasis // ADDRESSFIELD UNKNOWN
	}
	b.add(addrEnd, addrKind)
	typeKind := editor.TokenMeta // RECTYPE 800000
	if recType > 9 {
		typeKind = editor.TokenRegexp // RECTYPE UNKNOWN 800000 italic
	}
	b.add(typeEnd, typeKind)
	i = typeEnd
	if byteCount > 0 {
		dataEnd, ok := hexField(line, i, byteCount*2)
		if !ok {
			b.add(len(line), editor.TokenEmphasis)
			return b.finish(len(line), editor.TokenText), 0
		}
		b.add(dataEnd, editor.TokenStrong) // DATA ODD/EVEN 000000 bold
		i = dataEnd
	}
	if sumEnd, ok := hexField(line, i, 2); ok {
		b.add(sumEnd, editor.TokenCode) // CHECKSUM 00C000
		i = sumEnd
	}
	if i < len(line) && line[i] == '.' {
		b.add(i+1, editor.TokenText)
		i++
	}
	if i < len(line) {
		b.add(len(line), editor.TokenEmphasis)
	}
	return b.finish(len(line), editor.TokenText), 0
}
