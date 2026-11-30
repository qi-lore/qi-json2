// This file is the API-freeze test. It contains compile-time shape assertions
// only: every exported symbol of package json is bound to a typed variable so
// that any signature drift fails compilation. There are no behavioural tests
// here; behavioural and parity tests land in later tasks.

package json_test

import (
	"io"

	json "github.com/qi-lore/qi-json2"
)

// Package-level function signatures.
var (
	_ func(any) ([]byte, error)                 = json.Marshal
	_ func(any, string, string) ([]byte, error) = json.MarshalIndent
	_ func([]byte, any) error                   = json.Unmarshal
	_ func([]byte) bool                         = json.Valid
)

// Constructors.
var (
	_ func(io.Writer) *json.Encoder = json.NewEncoder
	_ func(io.Reader) *json.Decoder = json.NewDecoder
)

// Encoder and Decoder method expressions.
var (
	_ func(*json.Encoder, any) error      = (*json.Encoder).Encode
	_ func(*json.Encoder, string, string) = (*json.Encoder).SetIndent
	_ func(*json.Decoder, any) error      = (*json.Decoder).Decode
)

// RawMessage and Number method expressions.
var (
	_ func(json.RawMessage) ([]byte, error) = json.RawMessage.MarshalJSON
	_ func(*json.RawMessage, []byte) error  = (*json.RawMessage).UnmarshalJSON
	_ func(json.Number) string              = json.Number.String
	_ func(json.Number) (float64, error)    = json.Number.Float64
	_ func(json.Number) (int64, error)      = json.Number.Int64
)

// Exported error-type method expressions.
var (
	_ func(*json.MarshalerError) string        = (*json.MarshalerError).Error
	_ func(*json.MarshalerError) error         = (*json.MarshalerError).Unwrap
	_ func(*json.UnmarshalTypeError) string    = (*json.UnmarshalTypeError).Error
	_ func(*json.SyntaxError) string           = (*json.SyntaxError).Error
	_ func(*json.InvalidUnmarshalError) string = (*json.InvalidUnmarshalError).Error
)

// Type shapes. The conversion pins Number's underlying type (it compiles only
// if Number's underlying type is string); RawMessage is pinned against the
// unnamed slice type.
var (
	_ []byte = json.RawMessage(nil)
	_ string = string(json.Number(""))
)

// Interface method sets pinned by the package's own types.
var (
	_ json.Marshaler   = json.RawMessage(nil)
	_ json.Unmarshaler = (*json.RawMessage)(nil)
)

// textMarshaler and textUnmarshaler exist only to pin the TextMarshaler and
// TextUnmarshaler method sets at compile time.
type textMarshaler struct{}

func (textMarshaler) MarshalText() ([]byte, error) { return nil, nil }

type textUnmarshaler struct{}

func (*textUnmarshaler) UnmarshalText([]byte) error { return nil }

var (
	_ json.TextMarshaler   = textMarshaler{}
	_ json.TextUnmarshaler = (*textUnmarshaler)(nil)
)

// Every exported error type implements error.
var (
	_ error = (*json.MarshalerError)(nil)
	_ error = (*json.UnmarshalTypeError)(nil)
	_ error = (*json.SyntaxError)(nil)
	_ error = (*json.InvalidUnmarshalError)(nil)
)

// Exported error-type field shapes.
var (
	_ any    = json.MarshalerError{}.Type
	_ error  = json.MarshalerError{}.Err
	_ string = json.UnmarshalTypeError{}.Value
	_ any    = json.UnmarshalTypeError{}.Type
	_ int64  = json.UnmarshalTypeError{}.Offset
	_ string = json.UnmarshalTypeError{}.Struct
	_ string = json.UnmarshalTypeError{}.Field
	_ int64  = json.SyntaxError{}.Offset
	_ any    = json.InvalidUnmarshalError{}.Type
)
