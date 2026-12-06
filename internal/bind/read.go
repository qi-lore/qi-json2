package bind

// read.go holds the value-only decode helpers. Each reads exactly one JSON
// value, an array or null, from a Reader, and never reads the object key, so the
// caller reads Reader.Key and dispatches in a switch before calling. A JSON null
// yields a nil slice; a value of the wrong kind is reported by the Reader as a
// *decode.TypeError (or a structural syntax error for a non-array container).

import "github.com/qi-lore/qi-json2/internal/decode"

// sliceInitCap is the capacity a decoded slice starts with. Most JSON arrays in
// a record are small, so starting at a few elements lets the common case grow at
// most once instead of reallocating on every element; a non-nil empty array
// still decodes to a non-nil empty slice.
const sliceInitCap = 4

// ReadStringSlice reads a JSON array of strings, or JSON null as a nil slice. A
// non-nil empty array decodes to a non-nil empty slice.
func ReadStringSlice(r *decode.Reader) ([]string, error) {
	if ok, err := r.IsNull(); err != nil || ok {
		return nil, err
	}
	if err := r.BeginArray(); err != nil {
		return nil, err
	}
	out := make([]string, 0, sliceInitCap)
	for {
		more, err := r.More()
		if err != nil {
			return nil, err
		}
		if !more {
			break
		}
		s, err := r.ReadString()
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if err := r.EndArray(); err != nil {
		return nil, err
	}
	return out, nil
}

// ReadBoolSlice reads a JSON array of booleans, or JSON null as a nil slice.
func ReadBoolSlice(r *decode.Reader) ([]bool, error) {
	if ok, err := r.IsNull(); err != nil || ok {
		return nil, err
	}
	if err := r.BeginArray(); err != nil {
		return nil, err
	}
	out := make([]bool, 0, sliceInitCap)
	for {
		more, err := r.More()
		if err != nil {
			return nil, err
		}
		if !more {
			break
		}
		b, err := r.ReadBool()
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if err := r.EndArray(); err != nil {
		return nil, err
	}
	return out, nil
}

// ReadInt64Slice reads a JSON array of integers, or JSON null as a nil slice.
func ReadInt64Slice(r *decode.Reader) ([]int64, error) {
	if ok, err := r.IsNull(); err != nil || ok {
		return nil, err
	}
	if err := r.BeginArray(); err != nil {
		return nil, err
	}
	out := make([]int64, 0, sliceInitCap)
	for {
		more, err := r.More()
		if err != nil {
			return nil, err
		}
		if !more {
			break
		}
		n, err := r.ReadInt()
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	if err := r.EndArray(); err != nil {
		return nil, err
	}
	return out, nil
}

// ReadUint64Slice reads a JSON array of unsigned integers, or JSON null as a nil
// slice.
func ReadUint64Slice(r *decode.Reader) ([]uint64, error) {
	if ok, err := r.IsNull(); err != nil || ok {
		return nil, err
	}
	if err := r.BeginArray(); err != nil {
		return nil, err
	}
	out := make([]uint64, 0, sliceInitCap)
	for {
		more, err := r.More()
		if err != nil {
			return nil, err
		}
		if !more {
			break
		}
		n, err := r.ReadUint()
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	if err := r.EndArray(); err != nil {
		return nil, err
	}
	return out, nil
}

// ReadFloat64Slice reads a JSON array of numbers as float64, or JSON null as a
// nil slice.
func ReadFloat64Slice(r *decode.Reader) ([]float64, error) {
	if ok, err := r.IsNull(); err != nil || ok {
		return nil, err
	}
	if err := r.BeginArray(); err != nil {
		return nil, err
	}
	out := make([]float64, 0, sliceInitCap)
	for {
		more, err := r.More()
		if err != nil {
			return nil, err
		}
		if !more {
			break
		}
		f, err := r.ReadFloat64()
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	if err := r.EndArray(); err != nil {
		return nil, err
	}
	return out, nil
}

// ReadStructSlice reads a JSON array of nested values, whose pointer type
// implements decode.Unmarshaler, or JSON null as a nil slice. The destination is
// a caller's []T, which the non-generic helper cannot name, so the caller
// supplies two compile-time accessors: reset prepares the destination — called
// with null=true for JSON null it must set the slice to nil, and with null=false
// for a JSON array it must set the slice to an empty, non-nil slice so a reused
// value never accumulates — and elem appends one fresh zero element and returns
// it as a decode.Unmarshaler. reset is not called and elem is not invoked unless
// the value is an array (reset(false)) or JSON null (reset(true)).
func ReadStructSlice(r *decode.Reader, reset func(null bool), elem func() decode.Unmarshaler) error {
	if ok, err := r.IsNull(); err != nil || ok {
		if ok {
			reset(true)
		}
		return err
	}
	if err := r.BeginArray(); err != nil {
		return err
	}
	reset(false)
	for {
		more, err := r.More()
		if err != nil {
			return err
		}
		if !more {
			break
		}
		if err := elem().DecodeJSON(r); err != nil {
			return err
		}
	}
	return r.EndArray()
}
