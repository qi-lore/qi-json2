// Package json is the internal implementation of the qi-json2 JSON codec: the
// public types (the Marshaler/Unmarshaler and Writer/Reader aliases, the
// streaming Encoder/Decoder, RawMessage, Number and the exported error types)
// and the entry points that delegate to the reflection-free cores in
// internal/encode, internal/decode and internal/scanner. It is re-exported by
// the root package json facade, which is the public API; import
// github.com/qi-lore/qi-json2, not this package.
//
// The package is deliberately named json (not encode) so that a type name
// rendered in an error message reads json.X, matching the standard library's own
// types.
//
// This package is not a compatibility promise. It lives under internal/ and its
// API may change without notice; the stable surface is the root json package,
// which re-exports these symbols through type aliases and wrappers.
//
// Package json MUST NOT import encoding/json and MUST NOT use reflect or unsafe
// (constitution Principles V and VI). The API is compile-time enforced: the
// entry points take the typed Marshaler/Unmarshaler interfaces, so the compiler
// — not runtime reflection — decides what can be encoded or decoded.
package json
