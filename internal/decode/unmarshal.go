// unmarshal.go defines the Unmarshaler interface and the Unmarshal entry point.
// A value is decoded by its own DecodeJSON method, which the compiler requires
// through the interface, so no reflection is involved.
package decode

import "errors"

// Unmarshaler is implemented by a type that decodes itself from JSON by reading
// from a Reader. DecodeJSON must read exactly one JSON value from r.
//
// The method is named DecodeJSON rather than UnmarshalJSON on purpose: a method
// named UnmarshalJSON with this signature would collide with the encoding/json
// convention (UnmarshalJSON([]byte) error) that go vet enforces, and it pairs
// with the Marshaler's EncodeJSON.
type Unmarshaler interface {
	DecodeJSON(*Reader) error
}

// Errors reported by the Unmarshal entry point.
var (
	errNilUnmarshaler = errors.New("json: nil Unmarshaler")
	errIncomplete     = errors.New("json: decoder did not read exactly one complete JSON value")
)

// Unmarshal decodes the JSON in data into v. v's own DecodeJSON method reads the
// value from a Reader, so the compiler — not reflection — decides how v is
// decoded. Use the build-time generator or hand-written code to supply that
// method.
//
// A nil Unmarshaler is reported rather than panicking, and so is a decoder that
// returns nil without reading exactly one complete JSON value or that leaves
// trailing input. A non-nil error from DecodeJSON, or a sticky Reader error, is
// returned unchanged.
func Unmarshal(data []byte, v Unmarshaler) error {
	if v == nil {
		return errNilUnmarshaler
	}
	r := NewReader(data)
	if err := v.DecodeJSON(r); err != nil {
		return err
	}
	return r.finish()
}
