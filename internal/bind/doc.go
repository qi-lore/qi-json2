// Package bind is the struct-binding helper layer of qi-json2: the leaf helpers
// that hand-written and generated accessors build on to encode and decode the
// slice-valued members of a bound struct through the reflection-free
// encode.Writer and decode.Reader. It is the package the build-time generator
// (cmd/qi-json2-gen, T016) and the hand-written reference accessors share.
//
// Following constitution XII, the package is non-generic and reflection-free:
// no helper takes a type parameter and no helper uses reflect or unsafe. Each
// helper is value-only — it writes or reads exactly one JSON value, an array or
// null — so the caller writes Writer.Key before encoding and reads Reader.Key
// and dispatches in a switch before decoding; the object key is never folded
// into a helper. The few closures a helper takes are compile-time accessors that
// let a non-generic helper reach a concrete element type — the element accessors
// of the nested []T case and the read of the null-vs-zero path — so no
// reflection is involved.
//
// The package imports only internal/encode and internal/decode and, like them,
// does not import encoding/json (constitution V). The cross-library wire-parity
// gate lives in the non-shipped bench module. The package is internal and its
// surface may change without notice.
package bind
