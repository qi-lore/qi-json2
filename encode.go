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
// skeleton; implemented in T003.
func Marshal(v any) ([]byte, error) {
	return nil, errNotImplemented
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
