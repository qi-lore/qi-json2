package json

// decode.go defines the unmarshal-side public surface: the Reader and
// Unmarshaler aliases, the Unmarshal entry point and the Number type, all
// delegating to the reflection-free decoder core in internal/decode.

import (
	"errors"
	"strconv"

	"github.com/qi-lore/qi-json2/internal/decode"
)

// Reader is the pull-based parser an Unmarshaler reads its JSON from. It is an
// alias of the decoder core's Reader, so a type that implements
// DecodeJSON(*Reader) error satisfies Unmarshaler.
type Reader = decode.Reader

// Unmarshaler is implemented by a type that decodes itself from JSON by reading
// from a Reader. DecodeJSON must read exactly one JSON value from r. The
// compiler — not reflection — decides how a value is decoded, so the entry
// points accept only types that implement this interface.
type Unmarshaler = decode.Unmarshaler

// Unmarshal decodes the JSON in data into v. v's own DecodeJSON method reads the
// value from a Reader, so the compiler — not reflection — decides how v is
// decoded. Use the build-time generator (cmd/qi-json2-gen) or hand-written code
// to supply that method.
//
// A nil Unmarshaler is reported as an *InvalidUnmarshalError. A syntax error is
// reported as a *SyntaxError and a value of the wrong type as an
// *UnmarshalTypeError, both matchable with errors.As.
//
// A document that is exactly null reaches DecodeJSON like any other value. The
// generated decoders follow encoding/json and treat it as a no-op, leaving the
// destination untouched; a hand-written DecodeJSON decides for itself.
func Unmarshal(data []byte, v Unmarshaler) error {
	if v == nil {
		return &InvalidUnmarshalError{}
	}
	return mapError(decode.Unmarshal(data, v))
}

// A Number represents a JSON number literal.
type Number string

// String returns the literal text of the number.
func (n Number) String() string { return string(n) }

// Float64 returns the number as a float64.
func (n Number) Float64() (float64, error) {
	return strconv.ParseFloat(string(n), 64)
}

// Int64 returns the number as an int64.
func (n Number) Int64() (int64, error) {
	return strconv.ParseInt(string(n), 10, 64)
}

// EncodeJSON implements Marshaler: it writes the number literal. A literal that
// is not a valid JSON number is an error.
func (n Number) EncodeJSON(w *Writer) error {
	if !validNumber(string(n)) {
		return errors.New("invalid number literal " + strconv.Quote(string(n)))
	}
	return w.WriteRaw([]byte(n))
}

// DecodeJSON implements Unmarshaler: it reads a JSON number literal. A JSON
// null is a no-op that leaves the value unchanged, and a value of another kind
// is reported as a *decode.TypeError, which the facade maps to
// *UnmarshalTypeError.
func (n *Number) DecodeJSON(r *Reader) error {
	raw, err := r.ReadRaw()
	if err != nil {
		return err
	}
	if string(raw) == "null" {
		return nil
	}
	if !validNumber(string(raw)) {
		return &decode.TypeError{Value: "number " + string(raw), Target: "Number", Offset: r.Offset()}
	}
	*n = Number(raw)
	return nil
}

// validNumber reports whether s is a valid JSON number literal, matching
// encoding/json's isValidNumber: an optional minus, an integer part with no
// leading zero, an optional fraction and an optional exponent.
func validNumber(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '-' {
		s = s[1:]
		if s == "" {
			return false
		}
	}
	switch {
	default:
		return false
	case s[0] == '0':
		s = s[1:]
	case '1' <= s[0] && s[0] <= '9':
		s = s[1:]
		for len(s) > 0 && '0' <= s[0] && s[0] <= '9' {
			s = s[1:]
		}
	}
	if len(s) >= 2 && s[0] == '.' && '0' <= s[1] && s[1] <= '9' {
		s = s[2:]
		for len(s) > 0 && '0' <= s[0] && s[0] <= '9' {
			s = s[1:]
		}
	}
	if len(s) >= 2 && (s[0] == 'e' || s[0] == 'E') {
		s = s[1:]
		if s[0] == '+' || s[0] == '-' {
			s = s[1:]
			if s == "" {
				return false
			}
		}
		for len(s) > 0 && '0' <= s[0] && s[0] <= '9' {
			s = s[1:]
		}
	}
	return s == ""
}
