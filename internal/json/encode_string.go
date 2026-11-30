// encode_string.go holds the JSON string escaping used by the encoder: the
// ASCII "safe" lookup tables, the hexadecimal digit table, and appendString,
// which quotes and escapes a string or byte slice exactly as encoding/json does
// (control characters, quote and backslash, optional HTML escaping of <, > and
// &, U+2028/U+2029, and invalid UTF-8 coerced to U+FFFD).
package json

import "unicode/utf8"

// hexDigits maps a nibble to its lowercase hexadecimal digit.
const hexDigits = "0123456789abcdef"

// safeSet marks the ASCII bytes that need no escaping inside a JSON string.
var safeSet = buildSafeSet(false)

// htmlSafeSet marks the ASCII bytes that need no escaping inside a JSON string
// that must also be safe to embed in an HTML <script> element.
var htmlSafeSet = buildSafeSet(true)

// buildSafeSet returns an escape lookup table. Every ASCII byte is safe by
// default; the control bytes 0x00-0x1f, the double quote and the backslash are
// never safe, and the HTML variant additionally marks <, > and & unsafe.
func buildSafeSet(html bool) [utf8.RuneSelf]bool {
	var set [utf8.RuneSelf]bool
	for i := range set {
		set[i] = true
	}
	for i := 0; i < 0x20; i++ {
		set[i] = false
	}
	set['"'] = false
	set['\\'] = false
	if html {
		set['<'] = false
		set['>'] = false
		set['&'] = false
	}
	return set
}

// appendString appends the JSON-quoted form of src to dst. src may be a string
// or a byte slice. When escapeHTML is true, <, > and & are additionally escaped
// so the result is safe inside an HTML <script> element.
func appendString[Bytes []byte | string](dst []byte, src Bytes, escapeHTML bool) []byte {
	dst = append(dst, '"')
	start := 0
	for i := 0; i < len(src); {
		if b := src[i]; b < utf8.RuneSelf {
			if htmlSafeSet[b] || (!escapeHTML && safeSet[b]) {
				i++
				continue
			}
			dst = append(dst, src[start:i]...)
			switch b {
			case '\\', '"':
				dst = append(dst, '\\', b)
			case '\b':
				dst = append(dst, '\\', 'b')
			case '\f':
				dst = append(dst, '\\', 'f')
			case '\n':
				dst = append(dst, '\\', 'n')
			case '\r':
				dst = append(dst, '\\', 'r')
			case '\t':
				dst = append(dst, '\\', 't')
			default:
				dst = append(dst, '\\', 'u', '0', '0', hexDigits[b>>4], hexDigits[b&0xF])
			}
			i++
			start = i
			continue
		}
		n := min(len(src)-i, utf8.UTFMax)
		r, size := utf8.DecodeRuneInString(string(src[i : i+n]))
		if r == utf8.RuneError && size == 1 {
			dst = append(dst, src[start:i]...)
			dst = append(dst, `\ufffd`...)
			i += size
			start = i
			continue
		}
		if r == '\u2028' || r == '\u2029' {
			dst = append(dst, src[start:i]...)
			dst = append(dst, '\\', 'u', '2', '0', '2', hexDigits[r&0xF])
			i += size
			start = i
			continue
		}
		i += size
	}
	dst = append(dst, src[start:]...)
	dst = append(dst, '"')
	return dst
}

// appendHTMLEscape appends src to dst with <, >, &, U+2028 and U+2029 replaced
// by their \uXXXX escapes. It is used to precompute HTML-safe struct field
// names.
func appendHTMLEscape(dst, src []byte) []byte {
	start := 0
	for i, c := range src {
		if c == '<' || c == '>' || c == '&' {
			dst = append(dst, src[start:i]...)
			dst = append(dst, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xF])
			start = i + 1
		}
		if c == 0xE2 && i+2 < len(src) && src[i+1] == 0x80 && src[i+2]&^1 == 0xA8 {
			dst = append(dst, src[start:i]...)
			dst = append(dst, '\\', 'u', '2', '0', '2', hexDigits[src[i+2]&0xF])
			start = i + 3
		}
	}
	return append(dst, src[start:]...)
}
