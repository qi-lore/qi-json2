// Package json implements JSON encoding and decoding with a public API that is
// compatible with the Go standard library's json package. Compatibility here
// means the same call-site ergonomics for the common paths: the Marshal,
// MarshalIndent, Unmarshal and Valid functions, the Encoder and Decoder
// streaming types, RawMessage, Number, the marshal/unmarshal interfaces, and
// the exported error types. Only the import path differs; the package name is
// json.
//
// It is deliberately not an entity-for-entity duplicate of the standard
// library. Entities outside this core are intentionally omitted rather than
// stubbed: the token API and its Token/Delim types, the reformatting helpers
// Compact/Indent/HTMLEscape, and the secondary Decoder/Encoder tuning methods.
// They may be added later, but only when a concrete need justifies widening the
// surface.
//
// qi-json2 is speed-first: it aims to be faster than the standard library JSON
// codec and comparable in performance to mailru/easyjson, while reproducing
// the standard library's observable JSON semantics for the surface it exposes.
// The project constitution is the authority for the principles that govern it.
//
// # Package layout
//
// The public API is the root package json. It is a thin facade: type aliases
// and one-line wrapper functions that re-export the implementation from the
// internal/json package. External code imports github.com/qi-lore/qi-json2
// and keeps the json package name; the aliases preserve type identity, so
// errors.As and errors.Is behave as if the types were declared here.
//
// The implementation and the types it owns live in internal/json:
//
//   - encode.go, decode.go, stream.go and valid.go — the public functions and
//     the streaming types, re-exported by the facade.
//   - errors.go — the exported error types, re-exported by the facade.
//   - encode_core.go, encode_fields.go, encode_string.go and encode_compact.go
//     — the reflection-driven encoder core.
//   - encode_gen.go and encode_generated.go — the generated-encoder target and
//     its build-time specialization.
//
// The build-time generator is the cmd/codegen command. It writes
// internal/json/encode_generated.go from internal/json/encode_gen.go and is
// invoked by the Makefile's generate target; it is never imported by the
// library's runtime path.
//
// # Generated code versus reflection
//
// qi-json2 adopts a hybrid architecture. Build-time generated fast paths
// reproduce the standard library's observable semantics exactly, and a measured
// reflection fallback covers types without a generated specialization and
// any-interface decoding. Reflection stays off the steady-state hot path: the
// type logic it needs is computed once per type and cached, so the per-value
// loop is straight-line generated code. This mirrors the middle ground taken by
// the standard library's own next-generation encoder and satisfies the
// project's minimal-reflection principle; the residual reflection cost is
// expected to be quantified by benchmarks in later tasks.
package json
