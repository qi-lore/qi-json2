package bind

// bind_coverage_test.go drives the bind helpers' error branches that bind_test.go
// does not reach: the "more elements" peek failure on an unterminated array, the
// nested-struct-slice begin/element failures and the slice writer's BeginArray
// failure on an already-failed Writer, plus a failing element Marshaler. It never
// imports encoding/json, reflect or unsafe.

import (
	"errors"
	"testing"

	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
)

// TestReadSliceMoreErrors pins that an unterminated array surfaces the error
// from the element-count peek in every scalar-slice reader.
func TestReadSliceMoreErrors(t *testing.T) {
	cases := []struct {
		name string
		in   string
		read func(*decode.Reader) error
	}{
		{"string", `["a"`, func(r *decode.Reader) error { _, err := ReadStringSlice(r); return err }},
		{"bool", `[true`, func(r *decode.Reader) error { _, err := ReadBoolSlice(r); return err }},
		{"int64", `[1`, func(r *decode.Reader) error { _, err := ReadInt64Slice(r); return err }},
		{"uint64", `[1`, func(r *decode.Reader) error { _, err := ReadUint64Slice(r); return err }},
		{"float64", `[1.5`, func(r *decode.Reader) error { _, err := ReadFloat64Slice(r); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.read(decode.NewReader([]byte(tc.in))); err == nil {
				t.Fatalf("%s: want an error for an unterminated array", tc.in)
			}
		})
	}
}

// TestReadSliceNonArrayInput pins that reading a scalar-slice where the value is
// neither an array nor null fails at BeginArray for every helper.
func TestReadSliceNonArrayInput(t *testing.T) {
	cases := []struct {
		name string
		read func(*decode.Reader) error
	}{
		{"bool", func(r *decode.Reader) error { _, err := ReadBoolSlice(r); return err }},
		{"int64", func(r *decode.Reader) error { _, err := ReadInt64Slice(r); return err }},
		{"uint64", func(r *decode.Reader) error { _, err := ReadUint64Slice(r); return err }},
		{"float64", func(r *decode.Reader) error { _, err := ReadFloat64Slice(r); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.read(decode.NewReader([]byte("123"))); err == nil {
				t.Fatal("read of a number: want an error")
			}
		})
	}
}

// TestReadStructSliceErrors pins the nested-struct-slice failures: a value that
// is neither an array nor null, an unterminated array, and an element that fails
// to decode.
func TestReadStructSliceErrors(t *testing.T) {
	t.Run("not an array", func(t *testing.T) {
		err := ReadStructSlice(decode.NewReader([]byte("123")),
			func(bool) {}, func() decode.Unmarshaler { return &item{} })
		if err == nil {
			t.Fatal("ReadStructSlice(123) = nil, want an error")
		}
	})
	t.Run("more error", func(t *testing.T) {
		var dst []item
		err := ReadStructSlice(decode.NewReader([]byte(`[{}`)),
			func(null bool) { dst = []item{} },
			func() decode.Unmarshaler {
				dst = append(dst, item{})
				return &dst[len(dst)-1]
			})
		if err == nil {
			t.Fatal("ReadStructSlice on an unterminated array = nil, want an error")
		}
	})
	t.Run("element error", func(t *testing.T) {
		err := ReadStructSlice(decode.NewReader([]byte(`[1]`)),
			func(bool) {}, func() decode.Unmarshaler { return &item{} })
		if err == nil {
			t.Fatal("ReadStructSlice([1]) = nil, want the element decode error")
		}
	})
}

// failingMarshaler is an encode.Marshaler whose EncodeJSON fails without
// touching the Writer, to drive WriteStructSlice's element-error path.
type failingMarshaler struct{}

func (failingMarshaler) EncodeJSON(*encode.Writer) error { return errors.New("element failed") }

// stickyWriter returns a fresh Writer that has already written a top-level
// value, so every subsequent write reports the sticky error.
func stickyWriter(t *testing.T) *encode.Writer {
	t.Helper()
	w := &encode.Writer{}
	if err := w.WriteNull(); err != nil {
		t.Fatalf("WriteNull: %v", err)
	}
	return w
}

// TestWriteSliceBeginArrayErrors pins that each slice writer surfaces a
// BeginArray failure on an already-failed Writer.
func TestWriteSliceBeginArrayErrors(t *testing.T) {
	cases := []struct {
		name  string
		write func(w *encode.Writer) error
	}{
		{"bool", func(w *encode.Writer) error { return WriteBoolSlice(w, []bool{true}) }},
		{"int64", func(w *encode.Writer) error { return WriteInt64Slice(w, []int64{1}) }},
		{"uint64", func(w *encode.Writer) error { return WriteUint64Slice(w, []uint64{1}) }},
		{"float64", func(w *encode.Writer) error { return WriteFloat64Slice(w, []float64{1}) }},
		{"struct", func(w *encode.Writer) error {
			return WriteStructSlice(w, false, 1, func(int) encode.Marshaler { return failingMarshaler{} })
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.write(stickyWriter(t)); err == nil {
				t.Fatal("write on a failed Writer = nil, want the sticky error")
			}
		})
	}
}

// TestWriteStructSliceElementError pins that an element's EncodeJSON error is
// returned from WriteStructSlice while the Writer is still usable.
func TestWriteStructSliceElementError(t *testing.T) {
	w := &encode.Writer{}
	err := WriteStructSlice(w, false, 1, func(int) encode.Marshaler { return failingMarshaler{} })
	if err == nil {
		t.Fatal("WriteStructSlice = nil, want the element's error")
	}
}
