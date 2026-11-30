// This file defines the exported error types produced by the package and the
// unexported sentinel returned by the skeleton stubs.

package json

import (
	"errors"
	"fmt"
)

// errNotImplemented is returned by the skeleton stubs. It is unexported so
// that it does not become part of the public API surface.
var errNotImplemented = errors.New("json: not implemented")

// MarshalerError represents an error from calling a MarshalJSON or MarshalText
// method.
//
// Type is the reflect.Type of the value whose method failed, held as any so the
// field does not force reflection into the exported surface. sourceFunc records
// which method was called ("MarshalJSON" or "MarshalText").
type MarshalerError struct {
	Type any
	Err  error

	sourceFunc string
}

// Error implements the error interface.
func (e *MarshalerError) Error() string {
	srcFunc := e.sourceFunc
	if srcFunc == "" {
		srcFunc = "MarshalJSON"
	}
	return "json: error calling " + srcFunc +
		" for type " + typeString(e.Type) +
		": " + e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *MarshalerError) Unwrap() error { return e.Err }

// typeString renders an error's Type field, which holds a reflect.Type.
func typeString(t any) string {
	if s, ok := t.(interface{ String() string }); ok {
		return s.String()
	}
	return fmt.Sprint(t)
}

// UnmarshalTypeError describes a JSON value that was not appropriate for a
// value of a specific Go type.
//
// Type is declared as any in this skeleton and becomes reflect.Type once the
// reflection fallback lands, matching the standard library's json package.
type UnmarshalTypeError struct {
	Value  string
	Type   any
	Offset int64
	Struct string
	Field  string
}

// Error implements the error interface.
//
// skeleton; implemented in T004.
func (e *UnmarshalTypeError) Error() string {
	return "json: cannot unmarshal value into Go value of type"
}

// SyntaxError is a description of a JSON syntax error.
type SyntaxError struct {
	msg    string
	Offset int64
}

// Error implements the error interface.
//
// skeleton; implemented in T006.
func (e *SyntaxError) Error() string { return e.msg }

// InvalidUnmarshalError describes an invalid argument passed to Unmarshal.
// (The argument to Unmarshal must be a non-nil pointer.)
//
// Type is declared as any in this skeleton and becomes reflect.Type once the
// reflection fallback lands, matching the standard library's json package.
type InvalidUnmarshalError struct {
	Type any
}

// Error implements the error interface.
//
// skeleton; implemented in T004.
func (e *InvalidUnmarshalError) Error() string {
	return "json: Unmarshal(non-pointer or nil pointer)"
}
