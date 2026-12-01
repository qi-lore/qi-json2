// errors.go defines the exported error types and the mapping from the decode
// core's errors to them.
//
// The decode core (internal/decode) reports a syntax failure as a
// scanner.Error and a type mismatch as a *decode.TypeError; the facade maps
// both to the public types here, so a caller can match them with errors.As.
//
// MarshalerError is not defined here: the encoder core (internal/encode) owns
// it, because Marshal wraps a Marshaler's error there. It is re-exported as an
// alias so its type identity is preserved across the package boundary.
package json

import (
	"errors"
	"fmt"

	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
	"github.com/qi-lore/qi-json2/internal/scanner"
)

// MarshalerError represents an error from calling a Marshaler's EncodeJSON
// method. It is defined in the encoder core, which wraps the error there; the
// alias preserves type identity, so a caller's *json.MarshalerError assertion
// still matches an error produced by Marshal.
type MarshalerError = encode.MarshalerError

// typeString renders an error's Type field. The field holds a type name string
// in the reflection-free API; a fmt.Stringer is also accepted so a caller that
// fills Type with a richer value still gets a readable message.
func typeString(t any) string {
	if s, ok := t.(interface{ String() string }); ok {
		return s.String()
	}
	return fmt.Sprint(t)
}

// UnmarshalTypeError describes a JSON value that was not appropriate for a value
// of a specific Go type.
//
// Type names the Go type the caller asked for, held as any so the field does not
// force reflection into the exported surface; the decode core fills it with the
// target type name (for example "int64").
type UnmarshalTypeError struct {
	Value  string
	Type   any
	Offset int64
	Struct string
	Field  string
}

// Error implements the error interface.
func (e *UnmarshalTypeError) Error() string {
	if e.Struct != "" || e.Field != "" {
		return "json: cannot unmarshal " + e.Value + " into Go struct field " +
			e.Struct + "." + e.Field + " of type " + typeString(e.Type)
	}
	return "json: cannot unmarshal " + e.Value + " into Go value of type " + typeString(e.Type)
}

// SyntaxError is a description of a JSON syntax error. Offset is the 1-based
// position of the offending byte, or the length of the input for an
// end-of-input error.
type SyntaxError struct {
	msg    string
	Offset int64
}

// Error implements the error interface.
func (e *SyntaxError) Error() string { return e.msg }

// InvalidUnmarshalError describes an invalid argument passed to Unmarshal or
// Decoder.Decode. (The argument must be a non-nil Unmarshaler.)
//
// Type is held as any so the field does not force reflection into the exported
// surface; it is nil for the reflection-free API.
type InvalidUnmarshalError struct {
	Type any
}

// Error implements the error interface.
func (e *InvalidUnmarshalError) Error() string {
	if e.Type == nil {
		return "json: Unmarshal(nil)"
	}
	return "json: Unmarshal(non-pointer " + typeString(e.Type) + ")"
}

// mapError translates an error from the decode core into its public form: a
// scanner.Error becomes a *SyntaxError and a *decode.TypeError becomes an
// *UnmarshalTypeError. Any other error (a structural misuse, a nil Unmarshaler,
// or an error returned by a DecodeJSON method) is returned unchanged.
func mapError(err error) error {
	if err == nil {
		return nil
	}
	var se scanner.Error
	if errors.As(err, &se) {
		return &SyntaxError{msg: se.Error(), Offset: se.Offset}
	}
	var te *decode.TypeError
	if errors.As(err, &te) {
		return &UnmarshalTypeError{Value: te.Value, Type: te.Target, Offset: te.Offset}
	}
	return err
}
