// This file defines the streaming surface: Encoder, Decoder, and RawMessage.
// Bodies are skeletons.

package json

import "io"

// RawMessage is a raw encoded JSON value. It implements Marshaler and
// Unmarshaler and can be used to delay JSON decoding or precompute a JSON
// encoding.
type RawMessage []byte

// MarshalJSON returns m as the JSON encoding of m.
//
// skeleton; implemented in T005.
func (m RawMessage) MarshalJSON() ([]byte, error) {
	return nil, errNotImplemented
}

// UnmarshalJSON sets *m to a copy of data.
//
// skeleton; implemented in T005.
func (m *RawMessage) UnmarshalJSON(data []byte) error {
	return errNotImplemented
}

// A Decoder reads and decodes JSON values from an input stream.
type Decoder struct{}

// NewDecoder returns a new decoder that reads from r.
//
// The decoder introduces its own buffering and may read data from r beyond the
// JSON values requested.
//
// skeleton; implemented in T005.
func NewDecoder(r io.Reader) *Decoder {
	return &Decoder{}
}

// Decode reads the next JSON-encoded value from its input and stores it in the
// value pointed to by v.
//
// skeleton; implemented in T005.
func (dec *Decoder) Decode(v any) error {
	return errNotImplemented
}

// An Encoder writes JSON values to an output stream.
type Encoder struct{}

// NewEncoder returns a new encoder that writes to w.
//
// skeleton; implemented in T005.
func NewEncoder(w io.Writer) *Encoder {
	return &Encoder{}
}

// Encode writes the JSON encoding of v to the stream, followed by a newline
// character.
//
// skeleton; implemented in T005.
func (enc *Encoder) Encode(v any) error {
	return errNotImplemented
}

// SetIndent instructs the encoder to format each encoded value with the given
// prefix and indent. An empty indent string disables indentation (the
// default).
//
// skeleton; implemented in T005.
func (enc *Encoder) SetIndent(prefix, indent string) {}
