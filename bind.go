package json

// bind.go re-exports the struct-binding helpers of internal/bind on the public
// json package. Generated accessors (cmd/qi-json2-gen) reference these helpers
// through the public package, so their output imports only
// github.com/qi-lore/qi-json2 and compiles for an external consumer — Go's
// internal-package rule forbids importing another module's internal tree.
//
// The signatures are expressed through the public Writer/Reader/Marshaler/
// Unmarshaler aliases, which are identical to the internal core types, so each
// helper is a one-line delegate with no conversion. See internal/bind for the
// wire semantics of each helper.

import "github.com/qi-lore/qi-json2/internal/bind"

// WriteStringSlice writes v as a JSON array, or JSON null when v is nil. A
// non-nil empty slice writes [].
func WriteStringSlice(w *Writer, v []string) error { return bind.WriteStringSlice(w, v) }

// WriteBoolSlice writes v as a JSON array, or JSON null when v is nil.
func WriteBoolSlice(w *Writer, v []bool) error { return bind.WriteBoolSlice(w, v) }

// WriteInt64Slice writes v as a JSON array, or JSON null when v is nil.
func WriteInt64Slice(w *Writer, v []int64) error { return bind.WriteInt64Slice(w, v) }

// WriteUint64Slice writes v as a JSON array, or JSON null when v is nil.
func WriteUint64Slice(w *Writer, v []uint64) error { return bind.WriteUint64Slice(w, v) }

// WriteFloat64Slice writes v as a JSON array using the Writer's float64 'f'/'e'
// cutoffs, or JSON null when v is nil.
func WriteFloat64Slice(w *Writer, v []float64) error { return bind.WriteFloat64Slice(w, v) }

// WriteStructSlice writes a caller's []T, whose pointer type implements
// Marshaler, as a JSON array of EncodeJSON calls, or JSON null when nilSlice is
// true. The helper cannot name the element type, so the caller supplies a
// compile-time accessor: length is the element count (consulted only when
// nilSlice is false) and at returns element i as a Marshaler. at must not return
// nil.
func WriteStructSlice(w *Writer, nilSlice bool, length int, at func(i int) Marshaler) error {
	return bind.WriteStructSlice(w, nilSlice, length, at)
}

// ReadStringSlice reads a JSON array of strings, or JSON null as a nil slice. A
// non-nil empty array decodes to a non-nil empty slice.
func ReadStringSlice(r *Reader) ([]string, error) { return bind.ReadStringSlice(r) }

// ReadBoolSlice reads a JSON array of booleans, or JSON null as a nil slice.
func ReadBoolSlice(r *Reader) ([]bool, error) { return bind.ReadBoolSlice(r) }

// ReadInt64Slice reads a JSON array of integers, or JSON null as a nil slice.
func ReadInt64Slice(r *Reader) ([]int64, error) { return bind.ReadInt64Slice(r) }

// ReadUint64Slice reads a JSON array of unsigned integers, or JSON null as a nil
// slice.
func ReadUint64Slice(r *Reader) ([]uint64, error) { return bind.ReadUint64Slice(r) }

// ReadFloat64Slice reads a JSON array of numbers as float64, or JSON null as a
// nil slice.
func ReadFloat64Slice(r *Reader) ([]float64, error) { return bind.ReadFloat64Slice(r) }

// ReadStructSlice reads a JSON array of nested values, whose pointer type
// implements Unmarshaler, or JSON null as a nil slice. The destination is a
// caller's []T, which the helper cannot name, so the caller supplies two
// compile-time accessors: reset prepares the destination — called with null=true
// for JSON null it must set the slice to nil, and with null=false for a JSON
// array it must set the slice to an empty, non-nil slice so a reused value never
// accumulates — and elem appends one fresh zero element and returns it as an
// Unmarshaler. reset is not called and elem is not invoked unless the value is an
// array (reset(false)) or JSON null (reset(true)).
func ReadStructSlice(r *Reader, reset func(null bool), elem func() Unmarshaler) error {
	return bind.ReadStructSlice(r, reset, elem)
}

// IfNotNull calls read when the next JSON value is not JSON null. When the value
// is null it consumes the null and returns nil without calling read, so the
// caller's pre-populated value is left unchanged. This matches encoding/json's v1
// null semantics for a non-pointer scalar or struct member. read must read
// exactly one JSON value.
func IfNotNull(r *Reader, read func(r *Reader) error) error { return bind.IfNotNull(r, read) }

// FoldKey returns the case-folded form of a JSON object key. It is the rule
// behind the generated decoders' case-insensitive object-key fallback: a decoder
// dispatches a folded key that did not match any field name exactly by switching
// on FoldKey(key). For every pair of keys x and y, FoldKey(x) equals FoldKey(y)
// exactly when bytes.EqualFold(x, y). See internal/bind for the folding rule.
func FoldKey(key []byte) []byte { return bind.FoldKey(key) }
