package decode

// reader_edge_test.go adds the error and misuse branches not exercised by the
// main table tests, so the decode core's statement coverage stays high.

import (
	"errors"
	"testing"
)

func TestReaderScalarErrors(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		call func(*Reader) error
	}{
		{"int_on_empty", ``, func(r *Reader) error { _, err := r.ReadInt(); return err }},
		{"int_on_string", `"s"`, func(r *Reader) error { _, err := r.ReadInt(); return err }},
		{"uint_on_string", `"s"`, func(r *Reader) error { _, err := r.ReadUint(); return err }},
		{"float64_on_string", `"s"`, func(r *Reader) error { _, err := r.ReadFloat64(); return err }},
		{"float32_on_string", `"s"`, func(r *Reader) error { _, err := r.ReadFloat32(); return err }},
		{"bool_on_number", `1`, func(r *Reader) error { _, err := r.ReadBool(); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewReader([]byte(tc.doc))
			if err := tc.call(r); err == nil {
				t.Fatal("want an error, got nil")
			}
		})
	}
}

func TestReaderFloatRangeErrors(t *testing.T) {
	r := NewReader([]byte("1e400"))
	if _, err := r.ReadFloat64(); err == nil {
		t.Fatal("ReadFloat64(1e400): want a range error")
	}
	r = NewReader([]byte("1e39"))
	if _, err := r.ReadFloat32(); err == nil {
		t.Fatal("ReadFloat32(1e39): want a range error")
	}
}

func TestReaderReadAtEndOfArray(t *testing.T) {
	r := NewReader([]byte("[]"))
	if err := r.BeginArray(); err != nil {
		t.Fatalf("BeginArray: %v", err)
	}
	if _, err := r.ReadInt(); err == nil {
		t.Fatal("ReadInt at ']': want an error")
	}
}

func TestReaderBeginKindErrors(t *testing.T) {
	if err := NewReader([]byte("1")).BeginObject(); err == nil {
		t.Fatal("BeginObject on a number: want an error")
	}
	if err := NewReader([]byte("1")).BeginArray(); err == nil {
		t.Fatal("BeginArray on a number: want an error")
	}
}

func TestReaderIsNullErrors(t *testing.T) {
	if _, err := NewReader(nil).IsNull(); err == nil {
		t.Fatal("IsNull on empty input: want an error")
	}
}

func TestReaderKeyErrors(t *testing.T) {
	// Key after the object's members are exhausted.
	r := NewReader([]byte("{}"))
	if err := r.BeginObject(); err != nil {
		t.Fatalf("BeginObject: %v", err)
	}
	if _, err := r.Key(); err == nil {
		t.Fatal("Key on an empty object: want an error")
	}
}

func TestReaderSkipScalar(t *testing.T) {
	r := NewReader([]byte(`"x"`))
	if err := r.Skip(); err != nil {
		t.Fatalf("Skip: %v", err)
	}
	if err := r.finish(); err != nil {
		t.Fatalf("finish: %v", err)
	}
}

func TestReaderScalarNullInObjectIsZero(t *testing.T) {
	r := NewReader([]byte(`{"a":null}`))
	if err := r.BeginObject(); err != nil {
		t.Fatalf("BeginObject: %v", err)
	}
	if _, err := r.Key(); err != nil {
		t.Fatalf("Key: %v", err)
	}
	v, err := r.ReadInt()
	if err != nil || v != 0 {
		t.Fatalf("ReadInt(null) = %d, %v, want 0, nil", v, err)
	}
	if err := r.EndObject(); err != nil {
		t.Fatalf("EndObject: %v", err)
	}
}

func TestTypeErrorFields(t *testing.T) {
	r := NewReader([]byte(`"s"`))
	_, _ = r.ReadInt()
	var te *TypeError
	if !errors.As(r.Err(), &te) {
		t.Fatalf("error type = %T, want *TypeError", r.Err())
	}
	if te.Value != "string" || te.Target != "int64" || te.Offset != 0 {
		t.Fatalf("TypeError = %+v, want Value=string Target=int64 Offset=0", te)
	}
}
