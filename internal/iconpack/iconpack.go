// Package iconpack decodes the compressed icon bundles embedded by the icon
// packages. A bundle is gzip-compressed data holding a token table followed by
// id NUL encoded-body NUL entries. Common SVG attributes are replaced by
// single-byte tokens before gzip to keep the full icon sets small.
package iconpack

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"io"
)

// tokenCodes are the bytes used for token codes. They exclude NUL, tab, LF
// and CR; all bundled SVG sources are ASCII and contain none of these other
// control bytes.
func tokenCodes() []byte {
	var codes []byte
	for b := 1; b <= 31; b++ {
		if b == 9 || b == 10 || b == 13 {
			continue
		}
		codes = append(codes, byte(b))
	}
	for b := 127; b <= 255; b++ {
		codes = append(codes, byte(b))
	}
	return codes
}

// Decode unpacks compressed into a map from icon id to SVG data.
func Decode(compressed []byte) (map[string][]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(zr)
	_ = zr.Close()
	if err != nil {
		return nil, err
	}
	if len(raw) < 2 {
		return nil, errors.New("iconpack: short bundle")
	}
	tokenCount := int(binary.LittleEndian.Uint16(raw[:2]))
	pos := 2
	codes := tokenCodes()
	if tokenCount > len(codes) {
		return nil, errors.New("iconpack: too many tokens")
	}
	tokens := make([]string, tokenCount)
	for i := 0; i < tokenCount; i++ {
		if pos+2 > len(raw) {
			return nil, errors.New("iconpack: truncated token table")
		}
		n := int(binary.LittleEndian.Uint16(raw[pos : pos+2]))
		pos += 2
		if pos+n > len(raw) {
			return nil, errors.New("iconpack: truncated token")
		}
		tokens[i] = string(raw[pos : pos+n])
		pos += n
	}
	byCode := [256]string{}
	for i, tok := range tokens {
		byCode[codes[i]] = tok
	}
	parts := bytes.Split(raw[pos:], []byte{0})
	out := make(map[string][]byte, len(parts)/2)
	for i := 0; i+1 < len(parts); i += 2 {
		if len(parts[i]) == 0 {
			continue
		}
		id := string(parts[i])
		enc := parts[i+1]
		// Most icons use no token at all; decode only when a token is seen.
		var body bytes.Buffer
		body.Grow(len(enc))
		for _, b := range enc {
			if tok := byCode[b]; tok != "" {
				body.WriteString(tok)
			} else {
				body.WriteByte(b)
			}
		}
		out[id] = body.Bytes()
	}
	return out, nil
}
