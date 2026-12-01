// Package json implements JSON encoding and decoding with a compile-time
// enforced, reflection-free API.
//
// The API is not the standard library's any-based surface. The entry points
// take typed interfaces, so the compiler — not runtime reflection — decides what
// can be encoded or decoded:
//
//	func Marshal(v Marshaler) ([]byte, error)
//	func MarshalIndent(v Marshaler, prefix, indent string) ([]byte, error)
//	func Unmarshal(data []byte, v Unmarshaler) error
//	func Valid(data []byte) bool
//
// A type encodes itself by implementing Marshaler (EncodeJSON(*Writer) error)
// and decodes itself by implementing Unmarshaler (DecodeJSON(*Reader) error).
// The build-time generator cmd/qi-json2-gen, or hand-written code, supplies
// those methods; the Writer and Reader are the primitives they use. The
// streaming Encoder and Decoder wrap an io.Writer and an io.Reader, and
// RawMessage and Number carry pre-encoded values.
//
// qi-json2 is speed-first: it aims to be faster than the standard library JSON
// codec and comparable in performance to mailru/easyjson. Its wire semantics
// match the standard library's observable JSON semantics where that does not
// cost speed. The project constitution is the authority for the principles that
// govern it.
//
// # Package layout
//
// The public API is the root package json. It is a thin facade: type aliases
// and one-line wrapper functions that re-export the implementation from the
// internal/json package. External code imports github.com/qi-lore/qi-json2 and
// keeps the json package name; the aliases preserve type identity, so errors.As
// and errors.Is behave as if the types were declared here.
//
// The implementation is split into reflection-free internal packages:
//
//   - internal/scanner — the single-pass syntax validator (Valid) and the
//     tokenizer the decoder consumes.
//   - internal/encode — the append-oriented Writer and the Marshaler interface.
//   - internal/decode — the Reader and the Unmarshaler interface.
//   - internal/bind — the value-only helpers that struct accessors build on.
//   - internal/json — the public types and the entry points, re-exported by the
//     facade.
//
// The build-time generator is the cmd/qi-json2-gen command. It emits the
// EncodeJSON and DecodeJSON accessors for a struct type and is never imported by
// the library's runtime path.
//
// # Compile-time enforcement, no reflection
//
// The shipped runtime uses no reflect and no unsafe, and does not import
// encoding/json (constitution Principles V and VI). A value is encoded by its
// own EncodeJSON method and decoded by its own DecodeJSON method, which the
// compiler requires through the interfaces, so the type of a value — not a
// runtime type switch — decides how it is encoded or decoded. Reflection is
// permitted only in the build-time generator, which runs at build time and is
// never imported by the runtime path.
package json
