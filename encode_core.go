// encode_core.go implements the reflection-driven encoder core: the pooled
// encodeState buffer, the per-type encoderFunc cache, and the per-kind encoders
// that reproduce encoding/json's observable output byte-for-byte. The dispatch
// is reflective but the type logic is computed once per type and cached, so the
// per-value loop is a tree of straight-line function calls.
package json

import (
	"encoding/base64"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// encOpts carries the per-value encoding options threaded through the encoder
// tree.
type encOpts struct {
	// quoted encodes primitive fields inside a JSON string (the ,string tag).
	quoted bool
	// escapeHTML escapes <, > and & inside JSON strings.
	escapeHTML bool
}

// encoderFunc writes the JSON encoding of v to e.
type encoderFunc func(e *encodeState, v reflect.Value, opts encOpts)

// encodeState accumulates the JSON output of a single Marshal call. It is pooled
// and reused across calls.
type encodeState struct {
	buf []byte

	// ptrLevel and ptrSeen detect pointer cycles once the encoder is nested
	// deeper than startDetectingCyclesAfter, mirroring encoding/json so that a
	// self-referential value fails with the same error instead of overflowing
	// the stack.
	ptrLevel uint
	ptrSeen  map[any]struct{}
}

// startDetectingCyclesAfter is the nesting depth after which pointer cycles are
// tracked.
const startDetectingCyclesAfter = 1000

var encodeStatePool = sync.Pool{New: func() any { return new(encodeState) }}

func newEncodeState() *encodeState {
	e := encodeStatePool.Get().(*encodeState)
	e.reset()
	return e
}

func (e *encodeState) reset() {
	e.buf = e.buf[:0]
	e.ptrLevel = 0
	if len(e.ptrSeen) > 0 {
		clear(e.ptrSeen)
	}
}

func (e *encodeState) writeString(s string) { e.buf = append(e.buf, s...) }
func (e *encodeState) writeByte(c byte)     { e.buf = append(e.buf, c) }

// markCycle records ptr in the seen set and reports whether it was already
// present, i.e. whether a pointer cycle has been detected.
func (e *encodeState) markCycle(ptr any) bool {
	if e.ptrSeen == nil {
		e.ptrSeen = make(map[any]struct{})
	}
	if _, ok := e.ptrSeen[ptr]; ok {
		return true
	}
	e.ptrSeen[ptr] = struct{}{}
	return false
}

// jsonError wraps an encoder error so the top-level recover can distinguish an
// intentional abort from an unrelated panic.
type jsonError struct{ error }

func (e *encodeState) error(err error) { panic(jsonError{err}) }

func (e *encodeState) marshal(v any, opts encOpts) (err error) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		je, ok := r.(jsonError)
		if !ok {
			panic(r)
		}
		err = je.error
	}()
	e.reflectValue(reflect.ValueOf(v), opts)
	return nil
}

func (e *encodeState) reflectValue(v reflect.Value, opts encOpts) {
	valueEncoder(v)(e, v, opts)
}

// appendMarshaler compacts and, when escapeHTML is set, HTML-escapes the bytes
// returned by a MarshalJSON implementation, matching encoding/json.
func (e *encodeState) appendMarshaler(b []byte, err error, escapeHTML bool) error {
	if err != nil {
		return err
	}
	out, cerr := appendCompact(e.buf, b, escapeHTML)
	if cerr != nil {
		return cerr
	}
	e.buf = out
	return nil
}

var encoderCache sync.Map // map[reflect.Type]encoderFunc

func valueEncoder(v reflect.Value) encoderFunc {
	if !v.IsValid() {
		return invalidValueEncoder
	}
	return typeEncoder(v.Type())
}

// typeEncoder returns the encoder for t, building and caching it at most once.
// Recursive types are handled by storing an indirect wrapper before the type is
// fully built, so a self-referential type resolves to that wrapper.
func typeEncoder(t reflect.Type) encoderFunc {
	if fi, ok := encoderCache.Load(t); ok {
		return fi.(encoderFunc)
	}
	// A build-time-generated specialization takes precedence over the reflection
	// fallback. generatedEncoders is populated by the generated file's package
	// initializer and is read-only afterwards.
	if f, ok := generatedEncoders[t]; ok {
		encoderCache.Store(t, f)
		return f
	}
	indirect := sync.OnceValue(func() encoderFunc { return newTypeEncoder(t, true) })
	fi, loaded := encoderCache.LoadOrStore(t, encoderFunc(func(e *encodeState, v reflect.Value, opts encOpts) {
		indirect()(e, v, opts)
	}))
	if loaded {
		return fi.(encoderFunc)
	}
	f := indirect()
	encoderCache.Store(t, f)
	return f
}

var (
	marshalerType     = reflect.TypeFor[Marshaler]()
	textMarshalerType = reflect.TypeFor[TextMarshaler]()
	numberType        = reflect.TypeFor[Number]()
)

// newTypeEncoder builds the encoder for t. It only checks CanAddr when allowAddr
// is true, so a value whose type implements Marshaler with a pointer receiver is
// addressed rather than boxed.
func newTypeEncoder(t reflect.Type, allowAddr bool) encoderFunc {
	if t.Kind() != reflect.Pointer && allowAddr && reflect.PointerTo(t).Implements(marshalerType) {
		return newCondAddrEncoder(addrMarshalerEncoder, newTypeEncoder(t, false))
	}
	if t.Implements(marshalerType) {
		return marshalerEncoder
	}
	if t.Kind() != reflect.Pointer && allowAddr && reflect.PointerTo(t).Implements(textMarshalerType) {
		return newCondAddrEncoder(addrTextMarshalerEncoder, newTypeEncoder(t, false))
	}
	if t.Implements(textMarshalerType) {
		return textMarshalerEncoder
	}

	switch t.Kind() {
	case reflect.Bool:
		return boolEncoder
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return intEncoder
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return uintEncoder
	case reflect.Float32:
		return floatEncoder(32).encode
	case reflect.Float64:
		return floatEncoder(64).encode
	case reflect.String:
		return stringEncoder
	case reflect.Interface:
		return interfaceEncoder
	case reflect.Struct:
		return newStructEncoder(t)
	case reflect.Map:
		return newMapEncoder(t)
	case reflect.Slice:
		return newSliceEncoder(t)
	case reflect.Array:
		return newArrayEncoder(t)
	case reflect.Pointer:
		return newPtrEncoder(t)
	default:
		return unsupportedTypeEncoder
	}
}

func invalidValueEncoder(e *encodeState, _ reflect.Value, _ encOpts) {
	e.writeString("null")
}

func marshalerEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	if v.Kind() == reflect.Pointer && v.IsNil() {
		e.writeString("null")
		return
	}
	m, ok := v.Interface().(Marshaler)
	if !ok {
		e.writeString("null")
		return
	}
	b, merr := m.MarshalJSON()
	if err := e.appendMarshaler(b, merr, opts.escapeHTML); err != nil {
		e.error(&MarshalerError{Type: v.Type(), Err: err, sourceFunc: "MarshalJSON"})
	}
}

func addrMarshalerEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	va := v.Addr()
	if va.IsNil() {
		e.writeString("null")
		return
	}
	m := va.Interface().(Marshaler)
	b, merr := m.MarshalJSON()
	if err := e.appendMarshaler(b, merr, opts.escapeHTML); err != nil {
		e.error(&MarshalerError{Type: v.Type(), Err: err, sourceFunc: "MarshalJSON"})
	}
}

func textMarshalerEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	if v.Kind() == reflect.Pointer && v.IsNil() {
		e.writeString("null")
		return
	}
	m, ok := v.Interface().(TextMarshaler)
	if !ok {
		e.writeString("null")
		return
	}
	b, err := m.MarshalText()
	if err != nil {
		e.error(&MarshalerError{Type: v.Type(), Err: err, sourceFunc: "MarshalText"})
	}
	e.buf = appendString(e.buf, b, opts.escapeHTML)
}

func addrTextMarshalerEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	va := v.Addr()
	if va.IsNil() {
		e.writeString("null")
		return
	}
	m := va.Interface().(TextMarshaler)
	b, err := m.MarshalText()
	if err != nil {
		e.error(&MarshalerError{Type: v.Type(), Err: err, sourceFunc: "MarshalText"})
	}
	e.buf = appendString(e.buf, b, opts.escapeHTML)
}

func boolEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	b := e.buf
	if opts.quoted {
		b = append(b, '"')
	}
	b = strconv.AppendBool(b, v.Bool())
	if opts.quoted {
		b = append(b, '"')
	}
	e.buf = b
}

func intEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	b := e.buf
	if opts.quoted {
		b = append(b, '"')
	}
	b = strconv.AppendInt(b, v.Int(), 10)
	if opts.quoted {
		b = append(b, '"')
	}
	e.buf = b
}

func uintEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	b := e.buf
	if opts.quoted {
		b = append(b, '"')
	}
	b = strconv.AppendUint(b, v.Uint(), 10)
	if opts.quoted {
		b = append(b, '"')
	}
	e.buf = b
}

// floatEncoder formats a float with encoding/json's ES6-style rules: 'f' by
// default and 'e' when the magnitude is below 1e-6 or at least 1e21, with the
// e-09 to e-9 exponent cleanup. The value is its bit size (32 or 64).
type floatEncoder int

func (bits floatEncoder) encode(e *encodeState, v reflect.Value, opts encOpts) {
	e.buf = e.appendFloat(v.Float(), int(bits), opts.quoted)
}

// appendFloat appends the ES6-style encoding of f to the buffer, using bits to
// select the float32 or float64 cutoffs. It is shared with generated code.
func (e *encodeState) appendFloat(f float64, bits int, quoted bool) []byte {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		e.error(&unsupportedValueError{strconv.FormatFloat(f, 'g', -1, bits)})
	}
	b := e.buf
	if quoted {
		b = append(b, '"')
	}
	abs := math.Abs(f)
	format := byte('f')
	// Use float32 comparisons for a float32 value so the cutoffs are exact.
	if abs != 0 {
		if bits == 64 && (abs < 1e-6 || abs >= 1e21) || bits == 32 && (float32(abs) < 1e-6 || float32(abs) >= 1e21) {
			format = 'e'
		}
	}
	b = strconv.AppendFloat(b, f, format, -1, bits)
	if format == 'e' {
		// Clean up e-09 to e-9.
		n := len(b)
		if n >= 4 && b[n-4] == 'e' && b[n-3] == '-' && b[n-2] == '0' {
			b[n-2] = b[n-1]
			b = b[:n-1]
		}
	}
	if quoted {
		b = append(b, '"')
	}
	return b
}

func stringEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	if v.Type() == numberType {
		numStr := v.String()
		// Number's zero value is the empty string, which encodes as "0".
		if numStr == "" {
			numStr = "0"
		}
		if !isValidNumber(numStr) {
			e.error(fmt.Errorf("json: invalid number literal %q", numStr))
		}
		b := e.buf
		if opts.quoted {
			b = append(b, '"')
		}
		b = append(b, numStr...)
		if opts.quoted {
			b = append(b, '"')
		}
		e.buf = b
		return
	}
	if opts.quoted {
		// Encode the string twice: the inner pass escapes it, the outer pass
		// only quotes the already-escaped bytes.
		inner := appendString(nil, v.String(), opts.escapeHTML)
		e.buf = appendString(e.buf, inner, false)
		return
	}
	e.buf = appendString(e.buf, v.String(), opts.escapeHTML)
}

// isValidNumber reports whether s is a valid JSON number literal.
func isValidNumber(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '-' {
		s = s[1:]
		if s == "" {
			return false
		}
	}
	switch {
	default:
		return false
	case s[0] == '0':
		s = s[1:]
	case '1' <= s[0] && s[0] <= '9':
		s = s[1:]
		for len(s) > 0 && '0' <= s[0] && s[0] <= '9' {
			s = s[1:]
		}
	}
	if len(s) >= 2 && s[0] == '.' && '0' <= s[1] && s[1] <= '9' {
		s = s[2:]
		for len(s) > 0 && '0' <= s[0] && s[0] <= '9' {
			s = s[1:]
		}
	}
	if len(s) >= 2 && (s[0] == 'e' || s[0] == 'E') {
		s = s[1:]
		if s[0] == '+' || s[0] == '-' {
			s = s[1:]
			if s == "" {
				return false
			}
		}
		for len(s) > 0 && '0' <= s[0] && s[0] <= '9' {
			s = s[1:]
		}
	}
	return s == ""
}

func interfaceEncoder(e *encodeState, v reflect.Value, opts encOpts) {
	if v.IsNil() {
		e.writeString("null")
		return
	}
	e.reflectValue(v.Elem(), opts)
}

func unsupportedTypeEncoder(e *encodeState, v reflect.Value, _ encOpts) {
	e.error(&unsupportedTypeError{v.Type()})
}

// structEncoder encodes a struct value from its cached field layout.
type structEncoder struct {
	fields structFields
}

func (se structEncoder) encode(e *encodeState, v reflect.Value, opts encOpts) {
	next := byte('{')
FieldLoop:
	for i := range se.fields.list {
		f := &se.fields.list[i]

		// Follow f.index through embedded fields.
		fv := v
		for _, idx := range f.index {
			if fv.Kind() == reflect.Pointer {
				if fv.IsNil() {
					continue FieldLoop
				}
				fv = fv.Elem()
			}
			fv = fv.Field(idx)
		}

		if f.omitEmpty && isEmptyValue(fv) {
			continue
		}
		if f.omitZero && (f.isZero == nil && fv.IsZero() || f.isZero != nil && f.isZero(fv)) {
			continue
		}
		e.writeByte(next)
		next = ','
		if opts.escapeHTML {
			e.writeString(f.nameEscHTML)
		} else {
			e.writeString(f.nameNonEsc)
		}
		opts.quoted = f.quoted
		f.encoder(e, fv, opts)
	}
	if next == '{' {
		e.writeString("{}")
	} else {
		e.writeByte('}')
	}
}

func newStructEncoder(t reflect.Type) encoderFunc {
	se := structEncoder{fields: cachedTypeFields(t)}
	return se.encode
}

// mapEncoder encodes a map with sorted keys, matching encoding/json.
type mapEncoder struct {
	elemEnc encoderFunc
}

func (me mapEncoder) encode(e *encodeState, v reflect.Value, opts encOpts) {
	if v.IsNil() {
		e.writeString("null")
		return
	}
	if e.ptrLevel++; e.ptrLevel > startDetectingCyclesAfter {
		ptr := v.UnsafePointer()
		if e.markCycle(ptr) {
			e.error(&unsupportedValueError{fmt.Sprintf("encountered a cycle via %s", v.Type())})
		}
		defer delete(e.ptrSeen, ptr)
	}
	e.writeByte('{')

	keys := make([]reflectWithString, v.Len())
	mi := v.MapRange()
	for i := 0; mi.Next(); i++ {
		ks, err := resolveKeyName(mi.Key())
		if err != nil {
			e.error(fmt.Errorf("json: encoding error for type %q: %q", v.Type().String(), err.Error()))
		}
		keys[i].ks = ks
		keys[i].v = mi.Value()
	}
	slices.SortFunc(keys, func(a, b reflectWithString) int {
		return strings.Compare(a.ks, b.ks)
	})

	for i, kv := range keys {
		if i > 0 {
			e.writeByte(',')
		}
		e.buf = appendString(e.buf, kv.ks, opts.escapeHTML)
		e.writeByte(':')
		me.elemEnc(e, kv.v, opts)
	}
	e.writeByte('}')
	e.ptrLevel--
}

func newMapEncoder(t reflect.Type) encoderFunc {
	switch t.Key().Kind() {
	case reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
	default:
		if !t.Key().Implements(textMarshalerType) {
			return unsupportedTypeEncoder
		}
	}
	me := mapEncoder{elemEnc: typeEncoder(t.Elem())}
	return me.encode
}

func encodeByteSlice(e *encodeState, v reflect.Value, _ encOpts) {
	if v.IsNil() {
		e.writeString("null")
		return
	}
	b := e.buf
	b = append(b, '"')
	b = base64.StdEncoding.AppendEncode(b, v.Bytes())
	b = append(b, '"')
	e.buf = b
}

// sliceEncoder wraps an arrayEncoder, checking that the slice is not nil.
type sliceEncoder struct {
	arrayEnc encoderFunc
}

func (se sliceEncoder) encode(e *encodeState, v reflect.Value, opts encOpts) {
	if v.IsNil() {
		e.writeString("null")
		return
	}
	if e.ptrLevel++; e.ptrLevel > startDetectingCyclesAfter {
		// Memorise the backing pointer and length to detect a slice cycle.
		ptr := struct {
			ptr any
			len int
		}{v.UnsafePointer(), v.Len()}
		if e.markCycle(ptr) {
			e.error(&unsupportedValueError{fmt.Sprintf("encountered a cycle via %s", v.Type())})
		}
		defer delete(e.ptrSeen, ptr)
	}
	se.arrayEnc(e, v, opts)
	e.ptrLevel--
}

func newSliceEncoder(t reflect.Type) encoderFunc {
	// Byte slices get special treatment; arrays do not.
	if t.Elem().Kind() == reflect.Uint8 {
		p := reflect.PointerTo(t.Elem())
		if !p.Implements(marshalerType) && !p.Implements(textMarshalerType) {
			return encodeByteSlice
		}
	}
	enc := sliceEncoder{arrayEnc: newArrayEncoder(t)}
	return enc.encode
}

// arrayEncoder encodes an array or the body of a slice.
type arrayEncoder struct {
	elemEnc encoderFunc
}

func (ae arrayEncoder) encode(e *encodeState, v reflect.Value, opts encOpts) {
	e.writeByte('[')
	n := v.Len()
	for i := 0; i < n; i++ {
		if i > 0 {
			e.writeByte(',')
		}
		ae.elemEnc(e, v.Index(i), opts)
	}
	e.writeByte(']')
}

func newArrayEncoder(t reflect.Type) encoderFunc {
	enc := arrayEncoder{elemEnc: typeEncoder(t.Elem())}
	return enc.encode
}

// ptrEncoder encodes the value a pointer points to.
type ptrEncoder struct {
	elemEnc encoderFunc
}

func (pe ptrEncoder) encode(e *encodeState, v reflect.Value, opts encOpts) {
	if v.IsNil() {
		e.writeString("null")
		return
	}
	if e.ptrLevel++; e.ptrLevel > startDetectingCyclesAfter {
		ptr := v.Interface()
		if e.markCycle(ptr) {
			e.error(&unsupportedValueError{fmt.Sprintf("encountered a cycle via %s", v.Type())})
		}
		defer delete(e.ptrSeen, ptr)
	}
	pe.elemEnc(e, v.Elem(), opts)
	e.ptrLevel--
}

func newPtrEncoder(t reflect.Type) encoderFunc {
	enc := ptrEncoder{elemEnc: typeEncoder(t.Elem())}
	return enc.encode
}

// condAddrEncoder delegates to canAddrEnc when the value is addressable and to
// elseEnc otherwise.
type condAddrEncoder struct {
	canAddrEnc, elseEnc encoderFunc
}

func (ce condAddrEncoder) encode(e *encodeState, v reflect.Value, opts encOpts) {
	if v.CanAddr() {
		ce.canAddrEnc(e, v, opts)
	} else {
		ce.elseEnc(e, v, opts)
	}
}

func newCondAddrEncoder(canAddrEnc, elseEnc encoderFunc) encoderFunc {
	enc := condAddrEncoder{canAddrEnc: canAddrEnc, elseEnc: elseEnc}
	return enc.encode
}

// reflectWithString pairs a map value with its resolved string key.
type reflectWithString struct {
	v  reflect.Value
	ks string
}

// resolveKeyName converts a map key to the string used as its JSON object key.
func resolveKeyName(k reflect.Value) (string, error) {
	if k.Kind() == reflect.String {
		return k.String(), nil
	}
	if tm, ok := k.Interface().(TextMarshaler); ok {
		if k.Kind() == reflect.Pointer && k.IsNil() {
			return "", nil
		}
		buf, err := tm.MarshalText()
		return string(buf), err
	}
	switch k.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(k.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(k.Uint(), 10), nil
	}
	panic("unexpected map key type")
}

// isEmptyValue reports whether v is the empty value for the omitempty option.
func isEmptyValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64,
		reflect.Interface, reflect.Pointer:
		return v.IsZero()
	}
	return false
}

// unsupportedTypeError is returned when a value's type cannot be encoded.
type unsupportedTypeError struct{ Type reflect.Type }

func (e *unsupportedTypeError) Error() string { return "json: unsupported type: " + e.Type.String() }

// unsupportedValueError is returned when a value cannot be encoded, such as a
// NaN or infinite float or a cyclic value.
type unsupportedValueError struct{ Str string }

func (e *unsupportedValueError) Error() string { return "json: unsupported value: " + e.Str }
