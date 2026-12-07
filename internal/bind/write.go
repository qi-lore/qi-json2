package bind

// write.go holds the value-only encode helpers. Each writes exactly one JSON
// value, an array or null, to a Writer, and never writes the object key, so the
// caller writes Writer.Key before calling. The Writer is sticky, so a failed
// element write surfaces through the closing EndArray; the helpers still check
// each Write* call so the returned error is the real one.

import "github.com/qi-lore/qi-json2/internal/encode"

// WriteStringSlice writes v as a JSON array, or JSON null when v is nil. A
// non-nil empty slice writes [].
func WriteStringSlice(w *encode.Writer, v []string) error {
	if v == nil {
		return w.WriteNull()
	}
	if err := w.BeginArray(); err != nil {
		return err
	}
	for _, s := range v {
		if err := w.WriteString(s); err != nil {
			return err
		}
	}
	return w.EndArray()
}

// WriteBoolSlice writes v as a JSON array, or JSON null when v is nil.
func WriteBoolSlice(w *encode.Writer, v []bool) error {
	if v == nil {
		return w.WriteNull()
	}
	if err := w.BeginArray(); err != nil {
		return err
	}
	for _, b := range v {
		if err := w.WriteBool(b); err != nil {
			return err
		}
	}
	return w.EndArray()
}

// WriteInt64Slice writes v as a JSON array, or JSON null when v is nil.
func WriteInt64Slice(w *encode.Writer, v []int64) error {
	if v == nil {
		return w.WriteNull()
	}
	if err := w.BeginArray(); err != nil {
		return err
	}
	for _, n := range v {
		if err := w.WriteInt(n); err != nil {
			return err
		}
	}
	return w.EndArray()
}

// WriteUint64Slice writes v as a JSON array, or JSON null when v is nil.
func WriteUint64Slice(w *encode.Writer, v []uint64) error {
	if v == nil {
		return w.WriteNull()
	}
	if err := w.BeginArray(); err != nil {
		return err
	}
	for _, n := range v {
		if err := w.WriteUint(n); err != nil {
			return err
		}
	}
	return w.EndArray()
}

// WriteFloat64Slice writes v as a JSON array using the Writer's float64 'f'/'e'
// cutoffs, or JSON null when v is nil.
func WriteFloat64Slice(w *encode.Writer, v []float64) error {
	if v == nil {
		return w.WriteNull()
	}
	if err := w.BeginArray(); err != nil {
		return err
	}
	for _, f := range v {
		if err := w.WriteFloat64(f); err != nil {
			return err
		}
	}
	return w.EndArray()
}

// WriteStructSlice writes a caller's []T, whose pointer type implements
// encode.Marshaler, as a JSON array of EncodeJSON calls, or JSON null when
// nilSlice is true. The non-generic helper cannot name the element type, so the
// caller supplies a compile-time accessor: length is the element count
// (consulted only when nilSlice is false) and at returns element i as an
// encode.Marshaler. at must not return nil.
func WriteStructSlice(w *encode.Writer, nilSlice bool, length int, at func(i int) encode.Marshaler) error {
	if nilSlice {
		return w.WriteNull()
	}
	if err := w.BeginArray(); err != nil {
		return err
	}
	for i := 0; i < length; i++ {
		if err := at(i).EncodeJSON(w); err != nil {
			return err
		}
	}
	return w.EndArray()
}
