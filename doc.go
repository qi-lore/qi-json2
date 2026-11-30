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
// The exported API lives in the single root package json. Its files are:
//
//   - encode.go — Marshal, MarshalIndent, and the marshal-side interfaces
//     Marshaler, TextMarshaler and TextUnmarshaler.
//   - decode.go — Unmarshal, the Unmarshaler interface, and Number.
//   - stream.go — Encoder, Decoder, NewEncoder, NewDecoder, and RawMessage.
//   - valid.go  — Valid.
//   - errors.go — the exported error types and the unexported sentinel.
//   - doc.go    — this documentation.
//
// Internally the implementation is planned to be split into unexported
// packages, materialized by later tasks rather than by this one:
//
//   - syntax/scanner — the byte-at-a-time JSON syntax state machine shared by
//     validation and decoding.
//   - encode — the encoder core.
//   - decode — the decoder core.
//   - stream — the streaming state machines.
//   - codegen — the build-time generator.
//
// This file records that decision only. The exported surface is currently a
// compilable skeleton: bodies return the zero value and an unexported sentinel
// error, and the single configuration setter is a no-op. Behaviour is
// implemented in later tasks.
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
