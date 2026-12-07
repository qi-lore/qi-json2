package json_test

// api_test.go is the API-freeze test. It contains compile-time shape assertions
// only: every exported symbol of package json is bound to a typed variable so
// that any signature drift fails compilation. There are no behavioural tests
// here; behavioural and parity tests live in the other _test.go files and in the
// nested bench module.
//
// The pinned surface is the compile-time-enforced, reflection-free API: the
// entry points take the typed Marshaler/Unmarshaler interfaces, never any.

import (
	"io"

	json "github.com/qi-lore/qi-json2"
)

// Package-level function signatures.
var (
	_ func(json.Marshaler) ([]byte, error)                 = json.Marshal
	_ func(json.Marshaler, string, string) ([]byte, error) = json.MarshalIndent
	_ func([]byte, json.Unmarshaler) error                 = json.Unmarshal
	_ func([]byte) bool                                    = json.Valid
)

// Constructors.
var (
	_ func(io.Writer) *json.Encoder = json.NewEncoder
	_ func(io.Reader) *json.Decoder = json.NewDecoder
)

// Encoder and Decoder method expressions.
var (
	_ func(*json.Encoder, json.Marshaler) error   = (*json.Encoder).Encode
	_ func(*json.Encoder, string, string)         = (*json.Encoder).SetIndent
	_ func(*json.Decoder, json.Unmarshaler) error = (*json.Decoder).Decode
)

// RawMessage and Number method expressions.
var (
	_ func(json.RawMessage, *json.Writer) error  = json.RawMessage.EncodeJSON
	_ func(*json.RawMessage, *json.Reader) error = (*json.RawMessage).DecodeJSON
	_ func(json.Number) string                   = json.Number.String
	_ func(json.Number) (float64, error)         = json.Number.Float64
	_ func(json.Number) (int64, error)           = json.Number.Int64
	_ func(json.Number, *json.Writer) error      = json.Number.EncodeJSON
	_ func(*json.Number, *json.Reader) error     = (*json.Number).DecodeJSON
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
	_ json.Marshaler   = json.Number("")
	_ json.Unmarshaler = (*json.Number)(nil)
)

// The Writer and Reader primitives the interfaces are built on.
var (
	_ func(*json.Writer, string) error   = (*json.Writer).WriteString
	_ func(*json.Writer, int64) error    = (*json.Writer).WriteInt
	_ func(*json.Writer) error           = (*json.Writer).BeginObject
	_ func(*json.Writer) error           = (*json.Writer).EndObject
	_ func(*json.Reader) (string, error) = (*json.Reader).ReadString
	_ func(*json.Reader) (int64, error)  = (*json.Reader).ReadInt
	_ func(*json.Reader) error           = (*json.Reader).BeginObject
	_ func(*json.Reader) error           = (*json.Reader).EndObject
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
	_ string = json.MarshalerError{}.Type
	_ error  = json.MarshalerError{}.Err
	_ string = json.UnmarshalTypeError{}.Value
	_ string = json.UnmarshalTypeError{}.Type
	_ int64  = json.UnmarshalTypeError{}.Offset
	_ string = json.UnmarshalTypeError{}.Struct
	_ string = json.UnmarshalTypeError{}.Field
	_ int64  = json.SyntaxError{}.Offset
	_ string = json.InvalidUnmarshalError{}.Type
)
