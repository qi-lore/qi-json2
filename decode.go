// This file defines the unmarshal-side public surface: Unmarshal, the
// Unmarshaler interface, and the Number type. Bodies are skeletons.

package json

// Unmarshaler is the interface implemented by types that can unmarshal a JSON
// description of themselves.
type Unmarshaler interface {
	UnmarshalJSON([]byte) error
}

// Unmarshal parses the JSON-encoded data and stores the result in the value
// pointed to by v. If v is nil or not a pointer, Unmarshal returns an
// InvalidUnmarshalError.
//
// skeleton; implemented in T004.
func Unmarshal(data []byte, v any) error {
	return errNotImplemented
}

// A Number represents a JSON number literal.
type Number string

// String returns the literal text of the number.
func (n Number) String() string { return string(n) }

// Float64 returns the number as a float64.
//
// skeleton; implemented in T004.
func (n Number) Float64() (float64, error) {
	return 0, errNotImplemented
}

// Int64 returns the number as an int64.
//
// skeleton; implemented in T004.
func (n Number) Int64() (int64, error) {
	return 0, errNotImplemented
}
