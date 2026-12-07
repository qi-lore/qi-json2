package bind

// bind_test.go is the white-box unit test of the bind helpers: the scalar-slice
// and nested-struct-slice value helpers and the null-vs-zero preservation path.
// It asserts literal JSON and decoded values and never imports encoding/json
// (constitution V); the cross-library parity gate lives in the bench module.

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
)

// writeValue runs write on a fresh zero Writer (HTML escaping off, so the
// assertion is on the raw framing) and returns its bytes.
func writeValue(t *testing.T, write func(w *encode.Writer) error) string {
	t.Helper()
	w := &encode.Writer{}
	if err := write(w); err != nil {
		t.Fatalf("write: %v", err)
	}
	return string(w.Bytes())
}

// assertTypeError reads in with read and fails unless the error is a
// *decode.TypeError, the mismatch a JSON value of the wrong kind yields through
// the Reader.
func assertTypeError(t *testing.T, read func(r *decode.Reader) error, in string) {
	t.Helper()
	err := read(decode.NewReader([]byte(in)))
	var te *decode.TypeError
	if !errors.As(err, &te) {
		t.Fatalf("read(%s) error = %v (%T), want *decode.TypeError", in, err, err)
	}
}

// TestWriteScalarSlices pins the encoding of every scalar-slice helper: nil is
// JSON null, a non-nil empty slice is [], and the elements use the Writer's
// native rules (float 'f'/'e' cutoffs, integer ranges).
func TestWriteScalarSlices(t *testing.T) {
	cases := []struct {
		name  string
		write func(w *encode.Writer) error
		want  string
	}{
		{"string/nil", func(w *encode.Writer) error { return WriteStringSlice(w, nil) }, "null"},
		{"string/empty", func(w *encode.Writer) error { return WriteStringSlice(w, []string{}) }, "[]"},
		{"string/values", func(w *encode.Writer) error { return WriteStringSlice(w, []string{"a", "b"}) }, `["a","b"]`},
		{"bool/nil", func(w *encode.Writer) error { return WriteBoolSlice(w, nil) }, "null"},
		{"bool/empty", func(w *encode.Writer) error { return WriteBoolSlice(w, []bool{}) }, "[]"},
		{"bool/values", func(w *encode.Writer) error { return WriteBoolSlice(w, []bool{true, false}) }, "[true,false]"},
		{"int64/nil", func(w *encode.Writer) error { return WriteInt64Slice(w, nil) }, "null"},
		{"int64/values", func(w *encode.Writer) error { return WriteInt64Slice(w, []int64{math.MinInt64, 0, math.MaxInt64}) }, "[-9223372036854775808,0,9223372036854775807]"},
		{"uint64/nil", func(w *encode.Writer) error { return WriteUint64Slice(w, nil) }, "null"},
		{"uint64/values", func(w *encode.Writer) error { return WriteUint64Slice(w, []uint64{0, math.MaxUint64}) }, "[0,18446744073709551615]"},
		{"float64/nil", func(w *encode.Writer) error { return WriteFloat64Slice(w, nil) }, "null"},
		{"float64/values", func(w *encode.Writer) error { return WriteFloat64Slice(w, []float64{9.75, 1e21, 1e-7}) }, "[9.75,1e+21,1e-7]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := writeValue(t, tc.write); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

// readStrings reads a []string helper call and fails on error.
func readStrings(t *testing.T, in string) []string {
	t.Helper()
	got, err := ReadStringSlice(decode.NewReader([]byte(in)))
	if err != nil {
		t.Fatalf("ReadStringSlice(%s): %v", in, err)
	}
	return got
}

// readBools reads a []bool helper call and fails on error.
func readBools(t *testing.T, in string) []bool {
	t.Helper()
	got, err := ReadBoolSlice(decode.NewReader([]byte(in)))
	if err != nil {
		t.Fatalf("ReadBoolSlice(%s): %v", in, err)
	}
	return got
}

// readInt64s reads a []int64 helper call and fails on error.
func readInt64s(t *testing.T, in string) []int64 {
	t.Helper()
	got, err := ReadInt64Slice(decode.NewReader([]byte(in)))
	if err != nil {
		t.Fatalf("ReadInt64Slice(%s): %v", in, err)
	}
	return got
}

// readUint64s reads a []uint64 helper call and fails on error.
func readUint64s(t *testing.T, in string) []uint64 {
	t.Helper()
	got, err := ReadUint64Slice(decode.NewReader([]byte(in)))
	if err != nil {
		t.Fatalf("ReadUint64Slice(%s): %v", in, err)
	}
	return got
}

// readFloat64s reads a []float64 helper call and fails on error.
func readFloat64s(t *testing.T, in string) []float64 {
	t.Helper()
	got, err := ReadFloat64Slice(decode.NewReader([]byte(in)))
	if err != nil {
		t.Fatalf("ReadFloat64Slice(%s): %v", in, err)
	}
	return got
}

// TestReadStringSlice pins the string-slice decode contract: null is nil, a
// non-nil empty array is [], values decode, and a non-string element is a
// *decode.TypeError.
func TestReadStringSlice(t *testing.T) {
	if got := readStrings(t, "null"); got != nil {
		t.Fatalf("null: got %#v, want nil", got)
	}
	if got := readStrings(t, "[]"); got == nil || len(got) != 0 {
		t.Fatalf("[]: got %#v, want non-nil empty", got)
	}
	if got := readStrings(t, `["a","b"]`); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("values: got %#v", got)
	}
	assertTypeError(t, func(r *decode.Reader) error { _, err := ReadStringSlice(r); return err }, `[1]`)
}

// TestReadBoolSlice pins the bool-slice decode contract.
func TestReadBoolSlice(t *testing.T) {
	if got := readBools(t, "null"); got != nil {
		t.Fatalf("null: got %#v, want nil", got)
	}
	if got := readBools(t, "[]"); got == nil || len(got) != 0 {
		t.Fatalf("[]: got %#v, want non-nil empty", got)
	}
	if got := readBools(t, "[true,false]"); !slices.Equal(got, []bool{true, false}) {
		t.Fatalf("values: got %#v", got)
	}
	assertTypeError(t, func(r *decode.Reader) error { _, err := ReadBoolSlice(r); return err }, `["x"]`)
}

// TestReadInt64Slice pins the int64-slice decode contract.
func TestReadInt64Slice(t *testing.T) {
	if got := readInt64s(t, "null"); got != nil {
		t.Fatalf("null: got %#v, want nil", got)
	}
	if got := readInt64s(t, "[]"); got == nil || len(got) != 0 {
		t.Fatalf("[]: got %#v, want non-nil empty", got)
	}
	if got := readInt64s(t, "[-1,0,42]"); !slices.Equal(got, []int64{-1, 0, 42}) {
		t.Fatalf("values: got %#v", got)
	}
	assertTypeError(t, func(r *decode.Reader) error { _, err := ReadInt64Slice(r); return err }, `["x"]`)
}

// TestReadUint64Slice pins the uint64-slice decode contract.
func TestReadUint64Slice(t *testing.T) {
	if got := readUint64s(t, "null"); got != nil {
		t.Fatalf("null: got %#v, want nil", got)
	}
	if got := readUint64s(t, "[]"); got == nil || len(got) != 0 {
		t.Fatalf("[]: got %#v, want non-nil empty", got)
	}
	if got := readUint64s(t, "[0,18446744073709551615]"); !slices.Equal(got, []uint64{0, math.MaxUint64}) {
		t.Fatalf("values: got %#v", got)
	}
	assertTypeError(t, func(r *decode.Reader) error { _, err := ReadUint64Slice(r); return err }, `[-1]`)
}

// TestReadFloat64Slice pins the float64-slice decode contract.
func TestReadFloat64Slice(t *testing.T) {
	if got := readFloat64s(t, "null"); got != nil {
		t.Fatalf("null: got %#v, want nil", got)
	}
	if got := readFloat64s(t, "[]"); got == nil || len(got) != 0 {
		t.Fatalf("[]: got %#v, want non-nil empty", got)
	}
	if got := readFloat64s(t, "[9.75,1e21]"); !slices.Equal(got, []float64{9.75, 1e21}) {
		t.Fatalf("values: got %#v", got)
	}
	assertTypeError(t, func(r *decode.Reader) error { _, err := ReadFloat64Slice(r); return err }, `["x"]`)
}

// TestWriteStructSlice pins the nested-struct-slice encode helper: a nil slice
// is JSON null and a non-nil slice is an array of the elements the accessor
// returns.
func TestWriteStructSlice(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		got := writeValue(t, func(w *encode.Writer) error {
			return WriteStructSlice(w, true, 0, func(i int) encode.Marshaler { return nil })
		})
		if got != "null" {
			t.Fatalf("got %s, want null", got)
		}
	})
	t.Run("empty", func(t *testing.T) {
		got := writeValue(t, func(w *encode.Writer) error {
			return WriteStructSlice(w, false, 0, func(i int) encode.Marshaler { return nil })
		})
		if got != "[]" {
			t.Fatalf("got %s, want []", got)
		}
	})
	t.Run("values", func(t *testing.T) {
		items := []item{{SKU: "A", Qty: 1, Price: 2.5}, {SKU: "B"}}
		got := writeValue(t, func(w *encode.Writer) error {
			return WriteStructSlice(w, items == nil, len(items), func(i int) encode.Marshaler { return &items[i] })
		})
		want := `[{"sku":"A","qty":1,"price":2.5},{"sku":"B","qty":0,"price":0}]`
		if got != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	})
}

// TestReadStructSlice pins the nested-struct-slice decode helper: null resets
// the destination to nil, an empty array resets it to an empty non-nil slice,
// and an array appends one decoded element per JSON element.
func TestReadStructSlice(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		dst := []item{{SKU: "keep"}}
		err := ReadStructSlice(decode.NewReader([]byte("null")),
			func(null bool) {
				if !null {
					t.Fatal("reset called with null=false for JSON null")
				}
				dst = nil
			},
			func() decode.Unmarshaler {
				t.Fatal("elem called for JSON null")
				return nil
			},
		)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if dst != nil {
			t.Fatalf("dst = %#v, want nil", dst)
		}
	})
	t.Run("empty", func(t *testing.T) {
		dst := []item{{SKU: "keep"}}
		err := ReadStructSlice(decode.NewReader([]byte("[]")),
			func(null bool) {
				if null {
					t.Fatal("reset called with null=true for an array")
				}
				dst = []item{}
			},
			func() decode.Unmarshaler {
				t.Fatal("elem called for an empty array")
				return nil
			},
		)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if dst == nil || len(dst) != 0 {
			t.Fatalf("dst = %#v, want non-nil empty", dst)
		}
	})
	t.Run("values", func(t *testing.T) {
		var dst []item
		err := ReadStructSlice(decode.NewReader([]byte(`[{"sku":"A","qty":1,"price":2.5},{"sku":"B"}]`)),
			func(null bool) { dst = []item{} },
			func() decode.Unmarshaler {
				dst = append(dst, item{})
				return &dst[len(dst)-1]
			},
		)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		want := []item{{SKU: "A", Qty: 1, Price: 2.5}, {SKU: "B"}}
		if !slices.Equal(dst, want) {
			t.Fatalf("got %#v, want %#v", dst, want)
		}
	})
}

// TestIfNotNull pins the null-vs-zero path: a JSON null leaves a pre-populated
// target unchanged (matching encoding/json v1), while a value is decoded by the
// caller's read closure.
func TestIfNotNull(t *testing.T) {
	t.Run("null preserves", func(t *testing.T) {
		got := int64(7)
		err := IfNotNull(decode.NewReader([]byte("null")), func(r *decode.Reader) error {
			var e error
			got, e = r.ReadInt()
			return e
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if got != 7 {
			t.Fatalf("got %d, want 7 (unchanged)", got)
		}
	})
	t.Run("value decodes", func(t *testing.T) {
		got := int64(7)
		err := IfNotNull(decode.NewReader([]byte("42")), func(r *decode.Reader) error {
			var e error
			got, e = r.ReadInt()
			return e
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if got != 42 {
			t.Fatalf("got %d, want 42", got)
		}
	})
}

// TestWriteHelpersPropagateError pins that an encode helper surfaces a Writer
// failure: a non-finite float has no JSON representation, and a Writer already
// holding a sticky error rejects the helper.
func TestWriteHelpersPropagateError(t *testing.T) {
	t.Run("element", func(t *testing.T) {
		if err := WriteFloat64Slice(&encode.Writer{}, []float64{math.NaN()}); err == nil {
			t.Fatal("WriteFloat64Slice(NaN) = nil, want an error")
		}
	})
	t.Run("sticky writer", func(t *testing.T) {
		w := &encode.Writer{}
		if err := w.WriteNull(); err != nil {
			t.Fatalf("WriteNull: %v", err)
		}
		if err := w.WriteNull(); err == nil {
			t.Fatal("second top-level value = nil, want an error")
		}
		if err := WriteStringSlice(w, []string{"a"}); err == nil {
			t.Fatal("WriteStringSlice on a failed Writer = nil, want the sticky error")
		}
	})
}

// TestReadHelperWrongContainer pins that reading a slice where the value is
// neither an array nor null is an error (the Reader rejects it).
func TestReadHelperWrongContainer(t *testing.T) {
	if _, err := ReadStringSlice(decode.NewReader([]byte("123"))); err == nil {
		t.Fatal("ReadStringSlice(123) = nil, want an error")
	}
}
