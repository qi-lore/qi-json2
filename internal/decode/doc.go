// Package decode is the reflection-free decoder core of qi-json2: a Reader that
// parses a JSON document from memory into Go values and the Unmarshaler
// interface that types implement to decode themselves through it. It is the
// counterpart to the encoder core in internal/encode.
//
// The package uses no reflection and no unsafe, and does not import
// encoding/json (constitution V and VI). A value is decoded by its own
// DecodeJSON method, which the compiler requires through the Unmarshaler
// interface, so the type of a value — not a runtime type switch — decides how it
// is decoded. The build-time generator (cmd/qi-json2-gen) and hand-written code
// emit those methods; this package supplies the Reader they read from.
//
// Parsing is single-pass and syntax-validated: the Reader drives the
// internal/scanner Tokenizer, which rejects invalid JSON, and the Reader adds
// the native-type semantics. The wire semantics match encoding/json (v1) for the
// native types the Reader covers: booleans, signed and unsigned integers with
// range checks, float32 and float64, and strings with encoding/json's unquoting
// (including \u escapes, surrogate pairs and invalid UTF-8 replaced by U+FFFD).
// The cross-library parity gate lives in the non-shipped bench module, the only
// place encoding/json and mailru/easyjson may be imported.
//
// Struct binding (the compile-time accessor closures), the generator and the
// public facade are separate tasks; this package is the decoding primitive they
// build on. It is internal and is re-exported by the root json facade; its
// surface may change without notice.
package decode
