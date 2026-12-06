package json

// encode.go defines the marshal-side public surface: the Writer and Marshaler
// aliases and the Marshal and MarshalIndent entry points, all delegating to the
// reflection-free encoder core in internal/encode.

import "github.com/qi-lore/qi-json2/internal/encode"

// Writer is the append-oriented buffer a Marshaler writes its JSON to. It is an
// alias of the encoder core's Writer, so a type that implements
// EncodeJSON(*Writer) error satisfies Marshaler.
type Writer = encode.Writer

// Marshaler is implemented by a type that encodes itself as JSON by writing to a
// Writer. EncodeJSON must write exactly one JSON value to w. The compiler — not
// reflection — decides how a value is encoded, so the entry points accept only
// types that implement this interface.
type Marshaler = encode.Marshaler

// Marshal encodes v as JSON and returns the result. v's own EncodeJSON method
// writes the value to a Writer, so the compiler — not reflection — decides how v
// is encoded. Use the build-time generator (cmd/qi-json2-gen) or hand-written
// code to supply that method.
//
// The returned slice is freshly allocated and owned by the caller. A nil
// Marshaler, or a Marshaler that does not write exactly one complete JSON value,
// is reported as an error. An error returned by EncodeJSON is wrapped in a
// *MarshalerError, matching encoding/json, so errors.As matches it and Unwrap
// chains to the original error. Marshal is safe for concurrent use.
func Marshal(v Marshaler) ([]byte, error) {
	return encode.Marshal(v)
}

// MarshalIndent is like Marshal but applies indentation to format the output.
// Each JSON element begins on a new line, beginning with prefix, followed by one
// or more copies of indent according to the nesting depth.
func MarshalIndent(v Marshaler, prefix, indent string) ([]byte, error) {
	b, err := encode.Marshal(v)
	if err != nil {
		return nil, err
	}
	return indentBytes(b, prefix, indent), nil
}
