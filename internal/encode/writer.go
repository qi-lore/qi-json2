package encode

// writer.go implements the Writer: the append-oriented buffer, the native-type
// write methods, the container framing with automatic comma and key separation,
// and the sticky error. It uses no reflection and does not import encoding/json.

import (
	"encoding/base64"
	"errors"
	"math"
	"strconv"
)

// frame is one open object or array on the Writer's stack.
type frame struct {
	// object reports whether the frame is an object rather than an array.
	object bool

	// count is the number of members (objects) or elements (arrays) completed.
	count int
}

// Writer builds a JSON document in memory. The zero value is ready to use.
//
// Write one JSON value with the Write* methods, framing objects and arrays with
// BeginObject/EndObject and BeginArray/EndArray and naming object members with
// Key. The comma between members or elements and the ':' after a member name are
// inserted automatically, so a caller never writes a separator.
//
// A mistake — Key outside an object, a value in an object before its Key, an
// unbalanced End, or a second top-level value — sets a sticky error: the
// remaining calls are no-ops and Bytes returns nil. Read the failure with Err.
//
// The wire format matches encoding/json (v1) for the native types the Write*
// methods cover. By default strings are not HTML-escaped; Marshal turns that
// escaping on to match encoding/json's Marshal.
//
// A Writer is not safe for concurrent use; give each goroutine its own. It must
// not be copied after first use.
type Writer struct {
	buf   []byte
	err   error
	stack []frame

	// keyed is set between a Key and the value that must follow it.
	keyed bool

	// root records that the single top-level value has been written.
	root bool

	// escapeHTML makes WriteString and Key escape the HTML-sensitive bytes so
	// the output is safe inside an HTML <script> element. Marshal turns it on;
	// the zero value leaves it off.
	escapeHTML bool
}

// Errors reported for misuse of the Writer API. They are programming errors,
// not properties of input, so they are plain sentinels rather than typed errors.
var (
	errKeyOutsideObject = errors.New("json: Writer.Key called outside an object")
	errValueWithoutKey  = errors.New("json: object member needs a Key before its value")
	errKeyWithoutValue  = errors.New("json: object member has a Key but no value")
	errEndWithoutBegin  = errors.New("json: Writer.End called without a matching Begin")
	errMultipleRoots    = errors.New("json: multiple top-level values")
)

// unsupportedValueError reports a value that has no JSON representation.
type unsupportedValueError struct{ str string }

// Error implements the error interface.
func (e *unsupportedValueError) Error() string { return "json: unsupported value: " + e.str }

// Reset clears the buffer, the sticky error and the container state so the
// Writer can build a fresh document. It keeps the allocated buffer and stack.
func (w *Writer) Reset() {
	w.buf = w.buf[:0]
	w.err = nil
	w.stack = w.stack[:0]
	w.keyed = false
	w.root = false
}

// Bytes returns the JSON written so far, or nil if the Writer has failed. The
// slice aliases the Writer's internal buffer: the caller must not modify it, and
// it is valid only until the next write or Reset.
func (w *Writer) Bytes() []byte {
	if w.err != nil {
		return nil
	}
	return w.buf
}

// Err returns the first error the Writer hit, or nil. The error is sticky: once
// set it is never cleared except by Reset, and every later call reports it.
func (w *Writer) Err() error { return w.err }

// fail records err as the sticky error unless one is already set, and returns
// the sticky error.
func (w *Writer) fail(err error) error {
	if w.err == nil {
		w.err = err
	}
	return w.err
}

// beginValue validates the position of the next value and writes the separator
// an array element needs. A value inside an object must follow a Key; the comma
// before a member is written by Key instead.
func (w *Writer) beginValue() error {
	if w.err != nil {
		return w.err
	}
	if len(w.stack) == 0 {
		if w.root {
			return w.fail(errMultipleRoots)
		}
		return nil
	}
	top := &w.stack[len(w.stack)-1]
	if top.object {
		if !w.keyed {
			return w.fail(errValueWithoutKey)
		}
		w.keyed = false
		return nil
	}
	if top.count > 0 {
		w.buf = append(w.buf, ',')
	}
	return nil
}

// endValue records that a value completed in its container, or that the single
// top-level value was written.
func (w *Writer) endValue() {
	if len(w.stack) == 0 {
		w.root = true
		return
	}
	w.stack[len(w.stack)-1].count++
}

// complete reports whether w holds exactly one complete top-level JSON value:
// the root value was written, every container it opened was closed, and the
// value produced at least one byte.
func (w *Writer) complete() bool {
	return w.err == nil && w.root && len(w.stack) == 0 && len(w.buf) > 0
}

// WriteNull writes a JSON null.
func (w *Writer) WriteNull() error {
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = append(w.buf, "null"...)
	w.endValue()
	return nil
}

// WriteBool writes a JSON boolean.
func (w *Writer) WriteBool(v bool) error {
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = strconv.AppendBool(w.buf, v)
	w.endValue()
	return nil
}

// WriteInt writes a JSON number from an int64.
func (w *Writer) WriteInt(v int64) error {
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = strconv.AppendInt(w.buf, v, 10)
	w.endValue()
	return nil
}

// WriteUint writes a JSON number from a uint64.
func (w *Writer) WriteUint(v uint64) error {
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = strconv.AppendUint(w.buf, v, 10)
	w.endValue()
	return nil
}

// WriteFloat32 writes a JSON number from a float32, using encoding/json's
// 32-bit precision. A NaN or infinite value has no JSON representation and is an
// error.
func (w *Writer) WriteFloat32(v float32) error { return w.writeFloat(float64(v), 32) }

// WriteFloat64 writes a JSON number from a float64. A NaN or infinite value has
// no JSON representation and is an error.
func (w *Writer) WriteFloat64(v float64) error { return w.writeFloat(v, 64) }

// writeFloat writes the v1 encoding of f at the given bit size. It checks for a
// non-finite value before touching the buffer so a rejected value writes
// nothing.
func (w *Writer) writeFloat(f float64, bits int) error {
	if w.err != nil {
		return w.err
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return w.fail(&unsupportedValueError{str: strconv.FormatFloat(f, 'g', -1, bits)})
	}
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = appendFloat(w.buf, f, bits)
	w.endValue()
	return nil
}

// appendFloat appends the v1 encoding of f, using the float32 or float64 cutoffs
// selected by bits: 'f' by default and 'e' when the magnitude is below 1e-6 or
// at least 1e21. It cleans the e-09 form to e-9 so the exponent matches
// encoding/json.
func appendFloat(dst []byte, f float64, bits int) []byte {
	abs := math.Abs(f)
	format := byte('f')
	if abs != 0 {
		if bits == 32 {
			if a := float32(abs); a < 1e-6 || a >= 1e21 {
				format = 'e'
			}
		} else if abs < 1e-6 || abs >= 1e21 {
			format = 'e'
		}
	}
	dst = strconv.AppendFloat(dst, f, format, -1, bits)
	if format == 'e' {
		n := len(dst)
		if n >= 4 && dst[n-4] == 'e' && dst[n-3] == '-' && dst[n-2] == '0' {
			dst[n-2] = dst[n-1]
			dst = dst[:n-1]
		}
	}
	return dst
}

// WriteString writes a JSON string. It escapes the characters JSON requires and,
// when escapeHTML is set, the HTML-sensitive bytes, so the output matches
// encoding/json's Marshal for the covered cases.
func (w *Writer) WriteString(v string) error {
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = appendQuoted(w.buf, v, w.escapeHTML)
	w.endValue()
	return nil
}

// WriteBytes writes a []byte as a base64-encoded JSON string, matching
// encoding/json. A nil slice writes null; an empty, non-nil slice writes "".
func (w *Writer) WriteBytes(v []byte) error {
	if v == nil {
		return w.WriteNull()
	}
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = append(w.buf, '"')
	w.buf = base64.StdEncoding.AppendEncode(w.buf, v)
	w.buf = append(w.buf, '"')
	w.endValue()
	return nil
}

// WriteRaw writes b as a JSON value without escaping or validating it. It is the
// primitive behind types that carry pre-encoded JSON, such as the facade's
// RawMessage and Number. b must be exactly one valid JSON value; the caller is
// responsible for its validity. An empty b writes nothing, so the Writer is left
// incomplete.
func (w *Writer) WriteRaw(b []byte) error {
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = append(w.buf, b...)
	w.endValue()
	return nil
}

// BeginObject starts a JSON object. End it with EndObject, writing each member
// as Key followed by a value.
func (w *Writer) BeginObject() error {
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = append(w.buf, '{')
	w.endValue()
	w.stack = append(w.stack, frame{object: true})
	return nil
}

// EndObject closes the innermost object.
func (w *Writer) EndObject() error {
	if w.err != nil {
		return w.err
	}
	if len(w.stack) == 0 || !w.stack[len(w.stack)-1].object {
		return w.fail(errEndWithoutBegin)
	}
	if w.keyed {
		return w.fail(errKeyWithoutValue)
	}
	w.stack = w.stack[:len(w.stack)-1]
	w.buf = append(w.buf, '}')
	return nil
}

// BeginArray starts a JSON array. End it with EndArray.
func (w *Writer) BeginArray() error {
	if err := w.beginValue(); err != nil {
		return err
	}
	w.buf = append(w.buf, '[')
	w.endValue()
	w.stack = append(w.stack, frame{})
	return nil
}

// EndArray closes the innermost array.
func (w *Writer) EndArray() error {
	if w.err != nil {
		return w.err
	}
	if len(w.stack) == 0 || w.stack[len(w.stack)-1].object {
		return w.fail(errEndWithoutBegin)
	}
	w.stack = w.stack[:len(w.stack)-1]
	w.buf = append(w.buf, ']')
	return nil
}

// Key writes an object member name and the ':' that must precede its value. It
// must be called inside an object, immediately before the member's value.
func (w *Writer) Key(name string) error {
	if w.err != nil {
		return w.err
	}
	if len(w.stack) == 0 || !w.stack[len(w.stack)-1].object {
		return w.fail(errKeyOutsideObject)
	}
	if w.keyed {
		return w.fail(errKeyWithoutValue)
	}
	top := &w.stack[len(w.stack)-1]
	if top.count > 0 {
		w.buf = append(w.buf, ',')
	}
	w.buf = appendQuoted(w.buf, name, w.escapeHTML)
	w.buf = append(w.buf, ':')
	w.keyed = true
	return nil
}
