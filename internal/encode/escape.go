package encode

// escape.go holds the JSON string escaping the Writer uses: the ASCII "safe"
// lookup tables and appendQuoted, which quotes and escapes a string or object
// key exactly as encoding/json does — the control characters, quote and
// backslash, the optional HTML escaping of '<', '>', '&', the characters
// U+2028 and U+2029, and invalid UTF-8 coerced to U+FFFD.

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

// appendQuoted appends the JSON-quoted form of s to dst. When escapeHTML is
// true, '<', '>', '&' are additionally escaped so the result is safe inside an
// HTML <script> element; the U+2028 and U+2029 escapes are always applied, as
// in encoding/json.
func appendQuoted(dst []byte, s string, escapeHTML bool) []byte {
	dst = append(dst, '"')
	start := 0
	for i := 0; i < len(s); {
		if b := s[i]; b < utf8.RuneSelf {
			if htmlSafeSet[b] || (!escapeHTML && safeSet[b]) {
				i++
				continue
			}
			dst = append(dst, s[start:i]...)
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
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			dst = append(dst, s[start:i]...)
			dst = append(dst, `\ufffd`...)
			i += size
			start = i
			continue
		}
		if r == '\u2028' || r == '\u2029' {
			dst = append(dst, s[start:i]...)
			dst = append(dst, '\\', 'u', '2', '0', '2', hexDigits[r&0xF])
			i += size
			start = i
			continue
		}
		i += size
	}
	dst = append(dst, s[start:]...)
	dst = append(dst, '"')
	return dst
}
