package json

// indent.go implements the reformatting behind MarshalIndent and
// Encoder.SetIndent. It reproduces encoding/json's Indent: newlines and
// indentation are inserted around the structural punctuation, an empty object or
// array is left as {} or [], and a colon is followed by a single space.

// indentBytes returns src reformatted with prefix and indent. src must be a
// single valid JSON value (as produced by Marshal); the reformatting inserts
// whitespace only and never changes the value, so it cannot fail.
func indentBytes(src []byte, prefix, indent string) []byte {
	dst := make([]byte, 0, len(src)+len(src)/2)
	depth := 0
	needIndent := false
	inString := false
	escaped := false
	for _, c := range src {
		if inString {
			dst = append(dst, c)
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case ' ', '\t', '\n', '\r':
			continue
		}
		if needIndent && c != '}' && c != ']' {
			needIndent = false
			depth++
			dst = appendNewline(dst, prefix, indent, depth)
		}
		switch c {
		case '{', '[':
			needIndent = true
			dst = append(dst, c)
		case ',':
			dst = append(dst, c)
			dst = appendNewline(dst, prefix, indent, depth)
		case ':':
			dst = append(dst, c, ' ')
		case '}', ']':
			if needIndent {
				// Suppress the indent of an empty object or array.
				needIndent = false
			} else {
				depth--
				dst = appendNewline(dst, prefix, indent, depth)
			}
			dst = append(dst, c)
		case '"':
			inString = true
			dst = append(dst, c)
		default:
			dst = append(dst, c)
		}
	}
	return dst
}

// appendNewline appends a newline followed by prefix and depth copies of indent.
func appendNewline(dst []byte, prefix, indent string, depth int) []byte {
	dst = append(dst, '\n')
	dst = append(dst, prefix...)
	for i := 0; i < depth; i++ {
		dst = append(dst, indent...)
	}
	return dst
}
