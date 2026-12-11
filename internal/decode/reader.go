package decode

// reader.go implements the Reader: the native-type read methods, the container
// framing with key/value validation, JSON null handling and the sticky error. It
// drives the scanner Tokenizer for single-pass, syntax-validated parsing, uses
// no reflection and does not import encoding/json.

import (
	"errors"
	"strconv"

	"github.com/qi-lore/qi-json2/internal/scanner"
)

// frame is one open object or array on the Reader's stack.
type frame struct {
	// object reports whether the frame is an object rather than an array.
	object bool

	// keyed is set between a Key and the value that must follow it. It is
	// always false for an array.
	keyed bool
}

// Reader reads a JSON document from memory. Construct one with NewReader; the
// zero value is not ready to use.
//
// Drive it with the Read* methods, framing objects and arrays with BeginObject/
// EndObject and BeginArray/EndArray. Inside an object each member is a Key
// followed by its value; More reports whether the current object or array has
// another member or element, and IsNull reports whether the next value is JSON
// null. The comma between members or elements and the ':' after a member name
// are consumed automatically, so a caller never reads a separator.
//
// A value that does not fit the requested Go type — a string where a number was
// expected, or a number outside the target's range — records a *TypeError. A
// mistake in the call sequence — Key outside an object, a value in an object
// before its Key, an unbalanced End, or a second top-level value — sets a sticky
// error: the remaining calls are no-ops and every one returns it.
//
// A JSON null decoded by a scalar Read* method yields the zero value and no
// error, matching encoding/json's treatment of null for the native types.
//
// A Reader is not safe for concurrent use; give each goroutine its own. It must
// not be copied after first use.
type Reader struct {
	tok   scanner.Tokenizer
	stack []frame
	err   error

	// root records that the single top-level value has been consumed.
	root bool
}

// Errors reported for misuse of the Reader API. They are programming errors, not
// properties of the input, so they are plain sentinels rather than typed errors.
var (
	errKeyOutsideObject = errors.New("json: Reader.Key called outside an object")
	errValueWithoutKey  = errors.New("json: object member needs a Key before its value")
	errKeyWithoutValue  = errors.New("json: object member has a Key but no value")
	errEndWithoutBegin  = errors.New("json: Reader.End called without a matching Begin")
	errMoreOutside      = errors.New("json: Reader.More called outside an object or array")
	errMultipleRoots    = errors.New("json: multiple top-level values")
)

// NewReader returns a Reader positioned at the start of data. The Reader reads
// from data without copying: the caller must keep data alive and unmodified for
// the Reader's lifetime.
func NewReader(data []byte) *Reader {
	r := &Reader{}
	r.Reset(data)
	return r
}

// Reset points the Reader at data and clears the container state and the sticky
// error so it can read a fresh document. It keeps the allocated frame stack and
// the tokenizer's nesting stack.
func (r *Reader) Reset(data []byte) {
	r.err = nil
	r.stack = r.stack[:0]
	r.root = false
	r.tok.Reset(data)
}

// Err returns the first error the Reader hit, or nil. The error is sticky: once
// set it is never cleared except by Reset, and every later call reports it.
func (r *Reader) Err() error { return r.err }

// Offset returns the number of bytes of input consumed so far: the 0-based
// offset of the next byte to read. After NewReader it is 0.
func (r *Reader) Offset() int64 { return r.tok.Offset() }

// fail records err as the sticky error unless one is already set, and returns
// the sticky error.
func (r *Reader) fail(err error) error {
	if r.err == nil {
		r.err = err
	}
	return r.err
}

// beginValue validates the position of the next value. A value inside an object
// must follow a Key.
func (r *Reader) beginValue() error {
	if r.err != nil {
		return r.err
	}
	if len(r.stack) == 0 {
		if r.root {
			return r.fail(errMultipleRoots)
		}
		return nil
	}
	top := &r.stack[len(r.stack)-1]
	if top.object {
		if !top.keyed {
			return r.fail(errValueWithoutKey)
		}
		top.keyed = false
	}
	return nil
}

// endValue records that a value completed at the top level.
func (r *Reader) endValue() {
	if len(r.stack) == 0 {
		r.root = true
	}
}

// beginScalar validates the value position and peeks the next value. A JSON null
// is consumed and reported with ok=false and a nil error, so the caller returns
// the zero value; a value of a kind other than want (and other than null) is a
// *TypeError. A KindEnd is returned to the caller so the tokenizer reports the
// structural error itself.
func (r *Reader) beginScalar(want scanner.Kind, target string) (k scanner.Kind, ok bool, err error) {
	if err := r.beginValue(); err != nil {
		return 0, false, err
	}
	k, err = r.tok.Peek()
	if err != nil {
		return 0, false, r.fail(err)
	}
	if k == scanner.KindNull {
		if err := r.tok.ReadNull(); err != nil {
			return 0, false, r.fail(err)
		}
		r.endValue()
		return k, false, nil
	}
	if k != want {
		if v, isValue := kindValue(k); isValue {
			return 0, false, r.fail(&TypeError{Value: v, Target: target, Offset: r.tok.Offset()})
		}
	}
	return k, true, nil
}

// kindValue names a kind the way encoding/json's UnmarshalTypeError does. It
// reports false for KindEnd, which is a structural error rather than a value.
func kindValue(k scanner.Kind) (string, bool) {
	switch k {
	case scanner.KindNull:
		return "null", true
	case scanner.KindBool:
		return "bool", true
	case scanner.KindNumber:
		return "number", true
	case scanner.KindString:
		return "string", true
	case scanner.KindObject:
		return "object", true
	case scanner.KindArray:
		return "array", true
	default:
		return "", false
	}
}

// ReadNull reads a JSON null. A value of another kind is an error.
func (r *Reader) ReadNull() error {
	if err := r.beginValue(); err != nil {
		return err
	}
	if err := r.tok.ReadNull(); err != nil {
		return r.fail(err)
	}
	r.endValue()
	return nil
}

// ReadBool reads a JSON boolean.
func (r *Reader) ReadBool() (bool, error) {
	if _, ok, err := r.beginScalar(scanner.KindBool, "bool"); err != nil || !ok {
		return false, err
	}
	v, err := r.tok.ReadBool()
	if err != nil {
		return false, r.fail(err)
	}
	r.endValue()
	return v, nil
}

// ReadInt reads a JSON number as an int64. A number outside the int64 range or
// one that is not an integer literal is a *TypeError.
func (r *Reader) ReadInt() (int64, error) {
	if _, ok, err := r.beginScalar(scanner.KindNumber, "int64"); err != nil || !ok {
		return 0, err
	}
	raw, err := r.tok.ReadNumber()
	if err != nil {
		return 0, r.fail(err)
	}
	n, perr := strconv.ParseInt(string(raw), 10, 64)
	if perr != nil {
		return 0, r.fail(&TypeError{Value: "number " + string(raw), Target: "int64", Offset: r.tok.Offset()})
	}
	r.endValue()
	return n, nil
}

// ReadUint reads a JSON number as a uint64. A negative number, a number outside
// the uint64 range, or a non-integer literal is a *TypeError.
func (r *Reader) ReadUint() (uint64, error) {
	if _, ok, err := r.beginScalar(scanner.KindNumber, "uint64"); err != nil || !ok {
		return 0, err
	}
	raw, err := r.tok.ReadNumber()
	if err != nil {
		return 0, r.fail(err)
	}
	n, perr := strconv.ParseUint(string(raw), 10, 64)
	if perr != nil {
		return 0, r.fail(&TypeError{Value: "number " + string(raw), Target: "uint64", Offset: r.tok.Offset()})
	}
	r.endValue()
	return n, nil
}

// ReadFloat32 reads a JSON number as a float32.
func (r *Reader) ReadFloat32() (float32, error) {
	if _, ok, err := r.beginScalar(scanner.KindNumber, "float32"); err != nil || !ok {
		return 0, err
	}
	raw, err := r.tok.ReadNumber()
	if err != nil {
		return 0, r.fail(err)
	}
	f, perr := strconv.ParseFloat(string(raw), 32)
	if perr != nil {
		return 0, r.fail(&TypeError{Value: "number " + string(raw), Target: "float32", Offset: r.tok.Offset()})
	}
	r.endValue()
	return float32(f), nil
}

// ReadFloat64 reads a JSON number as a float64.
func (r *Reader) ReadFloat64() (float64, error) {
	if _, ok, err := r.beginScalar(scanner.KindNumber, "float64"); err != nil || !ok {
		return 0, err
	}
	raw, err := r.tok.ReadNumber()
	if err != nil {
		return 0, r.fail(err)
	}
	f, perr := strconv.ParseFloat(string(raw), 64)
	if perr != nil {
		return 0, r.fail(&TypeError{Value: "number " + string(raw), Target: "float64", Offset: r.tok.Offset()})
	}
	r.endValue()
	return f, nil
}

// ReadString reads a JSON string, decoding its escape sequences. It matches
// encoding/json: \uXXXX escapes, surrogate pairs, lone or unpaired surrogates
// replaced with U+FFFD, and invalid UTF-8 replaced with U+FFFD.
func (r *Reader) ReadString() (string, error) {
	if _, ok, err := r.beginScalar(scanner.KindString, "string"); err != nil || !ok {
		return "", err
	}
	raw, err := r.tok.ReadString()
	if err != nil {
		return "", r.fail(err)
	}
	r.endValue()
	return unquote(raw), nil
}

// ReadRaw reads the next JSON value, composites included, and returns its raw
// bytes exactly as they appear in the input. It is the counterpart to the
// Writer's WriteRaw and the primitive behind the facade's RawMessage and Number.
// The returned slice aliases the Reader's input; copy it to retain it.
func (r *Reader) ReadRaw() ([]byte, error) {
	if err := r.beginValue(); err != nil {
		return nil, err
	}
	raw, err := r.tok.ReadRaw()
	if err != nil {
		return nil, r.fail(err)
	}
	r.endValue()
	return raw, nil
}

// BeginObjectOrNull begins the innermost object, or consumes a JSON null and
// reports it. encoding/json v1 treats a top-level null as a no-op, so a
// generated decoder calls this instead of BeginObject and leaves its receiver
// untouched when null is true. The tokenizer caches the peek, so the object
// path costs no more than BeginObject alone.
func (r *Reader) BeginObjectOrNull() (bool, error) {
	if r.err != nil {
		return false, r.err
	}
	k, err := r.tok.Peek()
	if err != nil {
		return false, r.fail(err)
	}
	if k != scanner.KindNull {
		return false, r.BeginObject()
	}
	return true, r.ReadNull()
}

// BeginObject starts a JSON object. Read each member as Key followed by its
// value, end it with EndObject.
func (r *Reader) BeginObject() error {
	if err := r.beginValue(); err != nil {
		return err
	}
	if err := r.tok.BeginObject(); err != nil {
		return r.fail(err)
	}
	r.stack = append(r.stack, frame{object: true})
	return nil
}

// EndObject closes the innermost object.
func (r *Reader) EndObject() error {
	if r.err != nil {
		return r.err
	}
	if len(r.stack) == 0 || !r.stack[len(r.stack)-1].object {
		return r.fail(errEndWithoutBegin)
	}
	if r.stack[len(r.stack)-1].keyed {
		return r.fail(errKeyWithoutValue)
	}
	if err := r.tok.EndObject(); err != nil {
		return r.fail(err)
	}
	r.stack = r.stack[:len(r.stack)-1]
	r.endValue()
	return nil
}

// BeginArray starts a JSON array. Read each element value, end it with EndArray.
func (r *Reader) BeginArray() error {
	if err := r.beginValue(); err != nil {
		return err
	}
	if err := r.tok.BeginArray(); err != nil {
		return r.fail(err)
	}
	r.stack = append(r.stack, frame{})
	return nil
}

// EndArray closes the innermost array.
func (r *Reader) EndArray() error {
	if r.err != nil {
		return r.err
	}
	if len(r.stack) == 0 || r.stack[len(r.stack)-1].object {
		return r.fail(errEndWithoutBegin)
	}
	if err := r.tok.EndArray(); err != nil {
		return r.fail(err)
	}
	r.stack = r.stack[:len(r.stack)-1]
	r.endValue()
	return nil
}

// Key reads the next object member name. It must be called inside an object,
// immediately before the member's value, and its escapes are decoded.
//
// The returned slice aliases the Reader's input and is valid only until the next
// call to the Reader: do not modify it, and copy it to retain it. A key that
// contains no escape sequence and no invalid UTF-8 is returned as a sub-slice of
// the input, so dispatching on it with switch string(key) allocates nothing;
// only a key that needs unescaping allocates.
func (r *Reader) Key() ([]byte, error) {
	if r.err != nil {
		return nil, r.err
	}
	if len(r.stack) == 0 || !r.stack[len(r.stack)-1].object {
		return nil, r.fail(errKeyOutsideObject)
	}
	if r.stack[len(r.stack)-1].keyed {
		return nil, r.fail(errKeyWithoutValue)
	}
	raw, err := r.tok.ReadString()
	if err != nil {
		return nil, r.fail(err)
	}
	r.stack[len(r.stack)-1].keyed = true
	return unquoteBytes(raw), nil
}

// More reports whether the current object or array has another member or element
// to read. It consumes nothing and must be called at a member or element
// position inside an open container.
func (r *Reader) More() (bool, error) {
	if r.err != nil {
		return false, r.err
	}
	if len(r.stack) == 0 {
		return false, r.fail(errMoreOutside)
	}
	if top := &r.stack[len(r.stack)-1]; top.object && top.keyed {
		return false, r.fail(errKeyWithoutValue)
	}
	k, err := r.tok.Peek()
	if err != nil {
		return false, r.fail(err)
	}
	return k != scanner.KindEnd, nil
}

// IsNull reports whether the next value is JSON null, consuming it when it is.
// It must be called where a value is expected; when it reports false the next
// value is still unread.
func (r *Reader) IsNull() (bool, error) {
	if r.err != nil {
		return false, r.err
	}
	k, err := r.tok.Peek()
	if err != nil {
		return false, r.fail(err)
	}
	if k != scanner.KindNull {
		return false, nil
	}
	if err := r.beginValue(); err != nil {
		return false, err
	}
	if err := r.tok.ReadNull(); err != nil {
		return false, r.fail(err)
	}
	r.endValue()
	return true, nil
}

// Skip consumes and discards the next value, composites included.
func (r *Reader) Skip() error {
	if err := r.beginValue(); err != nil {
		return err
	}
	if err := r.tok.Skip(); err != nil {
		return r.fail(err)
	}
	r.endValue()
	return nil
}

// finish reports an error unless the Reader holds exactly one complete top-level
// JSON value: the value was read, every container it opened was closed, and no
// non-whitespace input remains.
func (r *Reader) finish() error {
	if r.err != nil {
		return r.err
	}
	if len(r.stack) != 0 || !r.root {
		return errIncomplete
	}
	k, err := r.tok.Peek()
	if err != nil {
		return err
	}
	if k != scanner.KindEnd {
		return errIncomplete
	}
	return nil
}
