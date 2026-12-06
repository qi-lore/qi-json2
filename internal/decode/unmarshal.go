package decode

// unmarshal.go defines the Unmarshaler interface and the Unmarshal entry point.
// A value is decoded by its own DecodeJSON method, which the compiler requires
// through the interface, so no reflection is involved.

import (
	"errors"
	"sync"
)

// Unmarshaler is implemented by a type that decodes itself from JSON by reading
// from a Reader. DecodeJSON must read exactly one JSON value from r.
//
// The method is named DecodeJSON rather than UnmarshalJSON on purpose: a method
// named UnmarshalJSON with this signature would collide with the encoding/json
// convention (UnmarshalJSON([]byte) error) that go vet enforces, and it pairs
// with the Marshaler's EncodeJSON.
type Unmarshaler interface {
	DecodeJSON(*Reader) error
}

// Errors reported by the Unmarshal entry point.
var (
	errNilUnmarshaler = errors.New("json: nil Unmarshaler")
	errIncomplete     = errors.New("json: decoder did not read exactly one complete JSON value")
)

// readerPool recycles Readers across Unmarshal calls so a decode starts from a
// warmed allocation — the frame stack and the tokenizer's nesting stack — instead
// of allocating them per call. A Reader carries no state that survives a Reset,
// so a pooled Reader is indistinguishable from a fresh one.
var readerPool = sync.Pool{
	New: func() any { return &Reader{} },
}

// Unmarshal decodes the JSON in data into v. v's own DecodeJSON method reads the
// value from a Reader, so the compiler — not reflection — decides how v is
// decoded. Use the build-time generator or hand-written code to supply that
// method.
//
// A nil Unmarshaler is reported rather than panicking, and so is a decoder that
// returns nil without reading exactly one complete JSON value or that leaves
// trailing input. A non-nil error from DecodeJSON, or a sticky Reader error, is
// returned unchanged.
func Unmarshal(data []byte, v Unmarshaler) error {
	if v == nil {
		return errNilUnmarshaler
	}
	r := readerPool.Get().(*Reader)
	r.Reset(data)
	err := v.DecodeJSON(r)
	if err == nil {
		err = r.finish()
	}
	// Drop the reference to the caller's input and clear the sticky error before
	// returning the Reader to the pool so it pins nothing between calls.
	r.Reset(nil)
	readerPool.Put(r)
	return err
}
