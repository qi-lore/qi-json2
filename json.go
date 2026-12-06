package json

// json.go is the public facade of package json. The implementation lives in
// the internal/json package and is re-exported here through type aliases and
// one-line wrapper functions, so external code keeps importing
// github.com/qi-lore/qi-json2 and keeps the json package name.
//
// The aliases are true type aliases (=), not defined types: they preserve type
// identity, method sets and errors.As/errors.Is behaviour across the package
// boundary, so an error produced by the implementation is still matched by a
// caller's *json.SyntaxError assertion, and a type that implements
// EncodeJSON(*json.Writer) error satisfies json.Marshaler.

import (
	"io"

	impl "github.com/qi-lore/qi-json2/internal/json"
)

// Type aliases: aliases (not new types) preserve type identity, method sets
// and errors.As/errors.Is behaviour across the boundary.
type (
	// Writer is the buffer a Marshaler writes its JSON to.
	Writer = impl.Writer
	// Reader is the parser an Unmarshaler reads its JSON from.
	Reader = impl.Reader
	// Marshaler is implemented by a type that encodes itself as JSON.
	Marshaler = impl.Marshaler
	// Unmarshaler is implemented by a type that decodes itself from JSON.
	Unmarshaler = impl.Unmarshaler

	RawMessage = impl.RawMessage
	Number     = impl.Number
	Encoder    = impl.Encoder
	Decoder    = impl.Decoder

	MarshalerError        = impl.MarshalerError
	UnmarshalTypeError    = impl.UnmarshalTypeError
	SyntaxError           = impl.SyntaxError
	InvalidUnmarshalError = impl.InvalidUnmarshalError
)

// One-line wrappers.
func Marshal(v Marshaler) ([]byte, error) { return impl.Marshal(v) }

func MarshalIndent(v Marshaler, prefix, indent string) ([]byte, error) {
	return impl.MarshalIndent(v, prefix, indent)
}

func Unmarshal(data []byte, v Unmarshaler) error { return impl.Unmarshal(data, v) }

func Valid(data []byte) bool { return impl.Valid(data) }

func NewEncoder(w io.Writer) *Encoder { return impl.NewEncoder(w) }

func NewDecoder(r io.Reader) *Decoder { return impl.NewDecoder(r) }
