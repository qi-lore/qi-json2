package encode

// marshal.go defines the Marshaler interface and the Marshal entry point. A
// value is encoded by its own EncodeJSON method, which the compiler requires
// through the interface, so no reflection is involved.

import (
	"errors"
	"sync"
)

// Marshaler is implemented by a type that encodes itself as JSON by writing to a
// Writer. EncodeJSON must write exactly one JSON value to w.
//
// The method is named EncodeJSON rather than MarshalJSON on purpose: a method
// named MarshalJSON with this signature would collide with the encoding/json
// convention (MarshalJSON() ([]byte, error)) that go vet enforces, and it pairs
// with the Unmarshaler's DecodeJSON. The interface is named Marshaler because
// Marshal is the entry point that accepts it.
type Marshaler interface {
	EncodeJSON(*Writer) error
}

// errNilMarshaler reports Marshal called with a nil Marshaler.
var errNilMarshaler = errors.New("json: nil Marshaler")

// errIncomplete reports a Marshaler that returned nil without writing exactly
// one complete JSON value.
var errIncomplete = errors.New("json: encoder did not write one complete JSON value")

// Writer buffers are recycled so a short-lived Marshal starts from a warmed
// allocation instead of growing a slice from nil. pooledBufCap sizes a fresh
// buffer for a typical record; pooledBufMax caps what the pool retains so one
// large document does not pin memory there.
const (
	pooledBufCap = 1024
	pooledBufMax = 64 << 10
)

// writerPool recycles Writers across Marshal calls.
var writerPool = sync.Pool{
	New: func() any { return &Writer{buf: make([]byte, 0, pooledBufCap)} },
}

// getWriter returns a reset Writer with HTML escaping on, ready for Marshal.
func getWriter() *Writer {
	w := writerPool.Get().(*Writer)
	w.Reset()
	w.escapeHTML = true
	return w
}

// putWriter returns w to the pool, dropping an oversized buffer first so a large
// document does not pin memory there.
func putWriter(w *Writer) {
	if cap(w.buf) > pooledBufMax {
		w.buf = nil
	}
	w.Reset()
	w.escapeHTML = false
	writerPool.Put(w)
}

// Marshal encodes v as JSON and returns the result. v's own EncodeJSON method
// writes the value to a Writer, so the compiler — not reflection — decides how v
// is encoded. Use the build-time generator or hand-written code to supply that
// method.
//
// The returned slice is freshly allocated and owned by the caller; it does not
// alias any buffer reused across calls. A nil Marshaler is reported rather than
// panicking, and so is a Marshaler that returns nil without writing exactly one
// complete JSON value.
//
// A non-nil error from EncodeJSON is wrapped in a *MarshalerError, matching
// encoding/json, so errors.As matches it and Unwrap chains to the original
// error; an error that is already a *MarshalerError is returned unchanged. The
// core errors (a nil Marshaler, an incomplete write, or a sticky Writer error
// the Marshaler left behind) are returned as-is, not wrapped.
//
// Marshal is safe for concurrent use.
func Marshal(v Marshaler) ([]byte, error) {
	if v == nil {
		return nil, errNilMarshaler
	}
	w := getWriter()
	defer putWriter(w)

	if err := v.EncodeJSON(w); err != nil {
		var me *MarshalerError
		if errors.As(err, &me) {
			return nil, err
		}
		return nil, &MarshalerError{Err: err}
	}
	if w.err != nil {
		return nil, w.err
	}
	if !w.complete() {
		return nil, errIncomplete
	}
	out := make([]byte, len(w.buf))
	copy(out, w.buf)
	return out, nil
}
