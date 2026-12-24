package ansimate

import "golang.org/x/text/encoding/charmap"

// mapAmigaByte converts an ISO-8859-1 byte to the matching CP437 glyph byte.
func mapAmigaByte(b byte) byte {
	r := charmap.ISO8859_1.DecodeByte(b)
	if out, ok := charmap.CodePage437.EncodeRune(r); ok {
		return out
	}

	return asciiSpace
}
