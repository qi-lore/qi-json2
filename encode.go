// This file defines the marshal-side public surface: Marshal, MarshalIndent,
// and the marshal-side interfaces. Bodies are skeletons.

package json

// Marshaler is the interface implemented by types that can marshal themselves
// into valid JSON.
type Marshaler interface {
	MarshalJSON() ([]byte, error)
}

// TextMarshaler is the interface implemented by types that can marshal
// themselves into a textual form. The json package marshals a value to JSON by
// encoding the text returned by its MarshalText method.
type TextMarshaler interface {
	MarshalText() ([]byte, error)
}

// TextUnmarshaler is the interface implemented by types that can unmarshal a
// textual representation of themselves.
type TextUnmarshaler interface {
	UnmarshalText([]byte) error
}

// Marshal returns the JSON encoding of v.
//
// Marshal traverses the value v recursively. If an encountered value implements
// Marshaler and is not a nil pointer, Marshal calls MarshalJSON to produce JSON.
// If no MarshalJSON method is present but the value implements TextMarshaler,
// Marshal calls MarshalText and encodes the result as a JSON string.
//
// Otherwise Marshal uses the encoding/json default encodings: booleans, numbers,
// strings (HTML-escaped so the output is safe inside a <script> element), arrays
// and slices as JSON arrays (except []byte, which is base64-encoded), structs as
// JSON objects, maps with sorted keys, pointers as the pointed-to value, and
// interfaces as the contained value. The nil value encodes as null.
//
// Channel, complex and function values cannot be encoded and cause Marshal to
// return an error; NaN and infinite floats do likewise. Cyclic values are not
// supported and cause an error.
func Marshal(v any) ([]byte, error) {
	e := newEncodeState()
	defer encodeStatePool.Put(e)

	if err := e.marshal(v, encOpts{escapeHTML: true}); err != nil {
		return nil, err
	}
	out := make([]byte, len(e.buf))
	copy(out, e.buf)
	return out, nil
}

// MarshalIndent is like Marshal but applies indentation to format the output.
// Each JSON element in the output begins on a new line, beginning with prefix,
// followed by one or more copies of indent according to the indentation
// nesting.
//
// skeleton; implemented in T003/T006.
func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	return nil, errNotImplemented
}
