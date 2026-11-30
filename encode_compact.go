// encode_compact.go holds the compaction applied to the bytes returned by a
// MarshalJSON implementation. encoding/json compacts that output, HTML-escapes
// it when escaping is enabled, and rejects it when it is not valid JSON; this
// file reproduces that behaviour with a small single-pass parser that copies the
// significant bytes verbatim.
package json

import "fmt"

// appendCompact appends src to dst with insignificant whitespace removed. When
// escapeHTML is true, <, >, &, U+2028 and U+2029 are also escaped. It returns an
// error if src is not a single valid JSON value.
func appendCompact(dst, src []byte, escapeHTML bool) ([]byte, error) {
	c := compactor{dst: dst, src: src, escapeHTML: escapeHTML}
	c.skipSpace()
	if err := c.value(); err != nil {
		return dst, err
	}
	c.skipSpace()
	if c.i < len(c.src) {
		return dst, fmt.Errorf("invalid character %q after top-level value", c.src[c.i])
	}
	return c.dst, nil
}

// compactor validates src as JSON while emitting its compacted form.
type compactor struct {
	dst        []byte
	src        []byte
	i          int
	escapeHTML bool
}

func (c *compactor) skipSpace() {
	for c.i < len(c.src) {
		switch c.src[c.i] {
		case ' ', '\t', '\n', '\r':
			c.i++
		default:
			return
		}
	}
}

func (c *compactor) value() error {
	if c.i >= len(c.src) {
		return fmt.Errorf("unexpected end of JSON input")
	}
	switch c.src[c.i] {
	case '{':
		return c.object()
	case '[':
		return c.array()
	case '"':
		return c.string()
	case 't':
		return c.literal("true")
	case 'f':
		return c.literal("false")
	case 'n':
		return c.literal("null")
	default:
		return c.number()
	}
}

func (c *compactor) object() error {
	c.dst = append(c.dst, '{')
	c.i++
	c.skipSpace()
	if c.i < len(c.src) && c.src[c.i] == '}' {
		c.dst = append(c.dst, '}')
		c.i++
		return nil
	}
	for first := true; ; first = false {
		c.skipSpace()
		if c.i >= len(c.src) {
			return fmt.Errorf("unexpected end of JSON input")
		}
		if c.src[c.i] != '"' {
			return fmt.Errorf("invalid character %q looking for beginning of object key string", c.src[c.i])
		}
		if !first {
			c.dst = append(c.dst, ',')
		}
		if err := c.string(); err != nil {
			return err
		}
		c.skipSpace()
		if c.i >= len(c.src) {
			return fmt.Errorf("unexpected end of JSON input")
		}
		if c.src[c.i] != ':' {
			return fmt.Errorf("invalid character %q after object key", c.src[c.i])
		}
		c.dst = append(c.dst, ':')
		c.i++
		c.skipSpace()
		if err := c.value(); err != nil {
			return err
		}
		c.skipSpace()
		if c.i >= len(c.src) {
			return fmt.Errorf("unexpected end of JSON input")
		}
		switch c.src[c.i] {
		case ',':
			c.i++
		case '}':
			c.dst = append(c.dst, '}')
			c.i++
			return nil
		default:
			return fmt.Errorf("invalid character %q after object key:value pair", c.src[c.i])
		}
	}
}

func (c *compactor) array() error {
	c.dst = append(c.dst, '[')
	c.i++
	c.skipSpace()
	if c.i < len(c.src) && c.src[c.i] == ']' {
		c.dst = append(c.dst, ']')
		c.i++
		return nil
	}
	for first := true; ; first = false {
		c.skipSpace()
		if !first {
			c.dst = append(c.dst, ',')
		}
		if err := c.value(); err != nil {
			return err
		}
		c.skipSpace()
		if c.i >= len(c.src) {
			return fmt.Errorf("unexpected end of JSON input")
		}
		switch c.src[c.i] {
		case ',':
			c.i++
		case ']':
			c.dst = append(c.dst, ']')
			c.i++
			return nil
		default:
			return fmt.Errorf("invalid character %q after array element", c.src[c.i])
		}
	}
}

func (c *compactor) string() error {
	start := c.i
	c.i++ // opening quote
	for c.i < len(c.src) {
		switch ch := c.src[c.i]; {
		case ch == '\\':
			c.i += 2
		case ch == '"':
			c.i++
			c.dst = c.appendEscaped(c.dst, c.src[start:c.i])
			return nil
		case ch < 0x20:
			return fmt.Errorf("invalid character %q in string literal", ch)
		default:
			c.i++
		}
	}
	return fmt.Errorf("unexpected end of JSON input")
}

func (c *compactor) literal(lit string) error {
	if c.i+len(lit) > len(c.src) || string(c.src[c.i:c.i+len(lit)]) != lit {
		return fmt.Errorf("invalid character %q looking for beginning of value", c.src[c.i])
	}
	c.dst = append(c.dst, lit...)
	c.i += len(lit)
	return nil
}

func (c *compactor) number() error {
	start := c.i
	for c.i < len(c.src) && !isNumberDelim(c.src[c.i]) {
		c.i++
	}
	tok := c.src[start:c.i]
	if !isValidNumber(string(tok)) {
		return fmt.Errorf("invalid character %q in numeric literal", c.src[start])
	}
	c.dst = append(c.dst, tok...)
	return nil
}

// isNumberDelim reports whether b terminates a JSON number token.
func isNumberDelim(b byte) bool {
	switch b {
	case ',', '}', ']', ' ', '\t', '\n', '\r':
		return true
	}
	return false
}

// appendEscaped appends the raw string bytes s, HTML-escaping them when
// requested.
func (c *compactor) appendEscaped(dst, s []byte) []byte {
	if c.escapeHTML {
		return appendHTMLEscape(dst, s)
	}
	return append(dst, s...)
}
