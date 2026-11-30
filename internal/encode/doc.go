// Package encode is the reflection-free encoder core of qi-json2: a Writer that
// builds a JSON document in memory and the Marshaler interface that types
// implement to encode themselves through it. It is the successor to the
// superseded reflection-driven encoder core in internal/json.
//
// The package uses no reflection and no unsafe, and does not import
// encoding/json (constitution V and VI). A value is encoded by its own
// EncodeJSON method, which the compiler requires through the Marshaler
// interface, so the type of a value — not a runtime type switch — decides how
// it is encoded. The build-time generator (cmd/qi-json2-gen) and hand-written
// code emit those methods; this package supplies the Writer they write to.
//
// The wire format matches encoding/json (v1) for the native types the Writer
// covers: booleans, signed and unsigned integers, float32 and float64 with v1's
// 'f'/'e' cutoffs, strings with v1's escaping (including HTML escaping and
// U+2028/U+2029), and []byte as base64. The cross-library parity gate lives in
// the non-shipped bench module, the only place encoding/json and
// mailru/easyjson may be imported.
//
// The package is internal and is re-exported by the root json facade; its
// surface may change without notice.
package encode
