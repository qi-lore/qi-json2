// Package json is the internal implementation of the qi-json2 JSON codec:
// the encoder core, the streaming types, the syntax validator and the exported
// error types. It is re-exported by the root package json facade, which is the
// public API; import github.com/qi-lore/qi-json2, not this package.
//
// The package is deliberately named json (not encode) so that reflect-rendered
// type names in encoding/json-compatible error messages read json.X exactly as
// the standard library's own types do.
//
// This package is not a compatibility promise. It lives under internal/ and
// its API may change without notice; the stable surface is the root json
// package, which re-exports these symbols through type aliases and wrappers.
//
// Package json MUST NOT import encoding/json. The standard library codec is
// the behavioural contract and the benchmark reference, never a runtime
// dependency (constitution Principles I and V). Reflection is used only as the
// measured fallback described in the root package documentation.
package json
