package decode

// unquote.go decodes the bytes of a JSON string into its Go value. The
// tokenizer returns a string's bytes with the escape sequences intact, so this
// file performs the unescaping, matching encoding/json exactly.

import "unicode/utf8"

// unquote returns the decoded value of raw as a string. It is the string-valued
// wrapper over unquoteBytes; the conversion copies, so a decoded string never
// aliases the Reader's input.
func unquote(raw []byte) string {
	return string(unquoteBytes(raw))
}

// unquoteBytes returns the decoded value of raw, the bytes between the quotes of
// a JSON string as returned by the tokenizer. It decodes the two-character
// escapes and the \uXXXX escapes, combines surrogate pairs, replaces a lone or
// unpaired surrogate with U+FFFD, and replaces invalid UTF-8 with U+FFFD, as
// encoding/json does. raw is not modified.
//
// When raw holds neither a backslash nor invalid UTF-8 it is returned unchanged,
// so the result aliases raw and the call allocates nothing; this is the common
// case for object keys, which lets Key() return a key with no allocation.
// Otherwise a fresh, exactly sized slice is returned.
//
// The scanner has already validated the escape syntax and rejected raw control
// bytes and unescaped quotes, so raw contains only well-formed escapes; the
// defensive branches below still handle malformed input without panicking.
func unquoteBytes(raw []byte) []byte {
	// Fast path: a string with no backslash and only well-formed UTF-8 needs no
	// rebuilding, so raw is returned as-is.
	i := 0
	for i < len(raw) {
		c := raw[i]
		if c == '\\' {
			break
		}
		if c < utf8.RuneSelf {
			i++
			continue
		}
		r, size := utf8.DecodeRune(raw[i:])
		if r == utf8.RuneError && size == 1 {
			break
		}
		i += size
	}
	if i == len(raw) {
		return raw
	}
	return unescape(raw, i)
}

// unescape rebuilds raw[0:i] plus the remainder with every escape decoded. The
// returned slice is exactly sized.
func unescape(raw []byte, i int) []byte {
	b := make([]byte, len(raw)+2*utf8.UTFMax)
	w := copy(b, raw[:i])
	for i < len(raw) {
		// Two bytes of headroom per rune guarantee a replacement rune or an
		// escape output always fits before the next grow test.
		if w >= len(b)-2*utf8.UTFMax {
			nb := make([]byte, (len(b)+utf8.UTFMax)*2)
			copy(nb, b[:w])
			b = nb
		}
		c := raw[i]
		switch {
		case c == '\\':
			i++
			switch raw[i] {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				b[w] = unescapeByte(raw[i])
				i++
				w++
			case 'u':
				rr := getu4(raw[i-1:])
				if rr < 0 {
					// Malformed escape; copy the backslash and let the next
					// byte be processed as ordinary content.
					b[w] = '\\'
					w++
					continue
				}
				i += 5 // past the "\uXXXX"
				if isSurrogate(rr) {
					if dec, ok := decodeSurrogatePair(rr, getu4(raw[i:])); ok {
						i += 6 // consume the low half as well
						w += utf8.EncodeRune(b[w:], dec)
						continue
					}
					rr = utf8.RuneError
				}
				w += utf8.EncodeRune(b[w:], rr)
			default:
				// Malformed escape; copy the backslash and let the next byte
				// be processed as ordinary content.
				b[w] = '\\'
				w++
			}
		case c < utf8.RuneSelf:
			b[w] = c
			i++
			w++
		default:
			r, size := utf8.DecodeRune(raw[i:])
			i += size
			w += utf8.EncodeRune(b[w:], r)
		}
	}
	return b[:w]
}

// unescapeByte maps a single-character escape to the byte it denotes. The
// remaining cases ('"', '\\', '/') stand for themselves.
func unescapeByte(c byte) byte {
	switch c {
	case 'b':
		return '\b'
	case 'f':
		return '\f'
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 't':
		return '\t'
	default:
		return c
	}
}

// isSurrogate reports whether r is a UTF-16 surrogate code point.
func isSurrogate(r rune) bool { return 0xD800 <= r && r <= 0xDFFF }

// decodeSurrogatePair returns the rune the high and low halves of a UTF-16
// surrogate pair denote, reporting false when r1 and r2 are not a valid
// high-then-low pair.
func decodeSurrogatePair(r1, r2 rune) (rune, bool) {
	if 0xD800 <= r1 && r1 < 0xDC00 && 0xDC00 <= r2 && r2 < 0xE000 {
		return 0x10000 + (r1-0xD800)<<10 + (r2 - 0xDC00), true
	}
	return utf8.RuneError, false
}

// getu4 decodes the four hexadecimal digits of a "\uXXXX" escape whose backslash
// is at s[0]. It returns -1 when s is too short or the digits are not
// hexadecimal, as encoding/json's getu4 does.
func getu4(s []byte) rune {
	if len(s) < 6 || s[0] != '\\' || s[1] != 'u' {
		return -1
	}
	var r rune
	for _, c := range s[2:6] {
		var d rune
		switch {
		case '0' <= c && c <= '9':
			d = rune(c) - '0'
		case 'a' <= c && c <= 'f':
			d = rune(c) - 'a' + 10
		case 'A' <= c && c <= 'F':
			d = rune(c) - 'A' + 10
		default:
			return -1
		}
		r = r*16 + d
	}
	return r
}
