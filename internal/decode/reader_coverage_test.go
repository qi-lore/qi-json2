package decode

// reader_coverage_test.go drives the Reader's error and misuse branches that the
// main table tests and reader_edge_test.go do not reach: a classified but
// malformed token, multiple top-level values, unbalanced End calls, the sticky
// error guards and the finish checks. It never imports encoding/json, reflect or
// unsafe.

import (
	"errors"
	"testing"
)

// TestReaderMalformedTokenReads pins the "peek classified the token by its
// first byte but the literal is malformed" paths: the typed read fails after a
// successful classification.
func TestReaderMalformedTokenReads(t *testing.T) {
	cases := []struct {
		name string
		in   string
		call func(*Reader) error
	}{
		{"bool", "tru", func(r *Reader) error { _, err := r.ReadBool(); return err }},
		{"uint", "-", func(r *Reader) error { _, err := r.ReadUint(); return err }},
		{"float32", "-", func(r *Reader) error { _, err := r.ReadFloat32(); return err }},
		{"float64", "-", func(r *Reader) error { _, err := r.ReadFloat64(); return err }},
		{"string", `"\q"`, func(r *Reader) error { _, err := r.ReadString(); return err }},
		{"raw", "-", func(r *Reader) error { _, err := r.ReadRaw(); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(NewReader([]byte(tc.in))); err == nil {
				t.Fatalf("read of %q = nil, want an error", tc.in)
			}
		})
	}
}

// TestReaderNullLiteralErrors pins the paths where a truncated null literal
// classifies as KindNull but fails to consume, both through a scalar read and
// through IsNull.
func TestReaderNullLiteralErrors(t *testing.T) {
	if _, err := NewReader([]byte("nul")).ReadInt(); err == nil {
		t.Fatal("ReadInt on a truncated null literal: want an error")
	}
	if _, err := NewReader([]byte("nul")).IsNull(); err == nil {
		t.Fatal("IsNull on a truncated null literal: want an error")
	}
}

// TestReaderKindValueObject pins that reading a scalar where an object is
// present reports the mismatched value kind as the TypeError's Value.
func TestReaderKindValueObject(t *testing.T) {
	_, err := NewReader([]byte("{}")).ReadInt()
	var te *TypeError
	if !errors.As(err, &te) {
		t.Fatalf("ReadInt on an object = %v (%T), want *TypeError", err, err)
	}
	if te.Value != "object" {
		t.Fatalf("TypeError.Value = %q, want %q", te.Value, "object")
	}
}

// TestReaderSkipsAtEnd pins that Skip at the closing bracket of an array (where
// no value follows) is an error.
func TestReaderSkipsAtEnd(t *testing.T) {
	r := NewReader([]byte("[]"))
	if err := r.BeginArray(); err != nil {
		t.Fatalf("BeginArray: %v", err)
	}
	if err := r.Skip(); err == nil {
		t.Fatal("Skip at ']': want an error")
	}
}

// TestReaderMultipleRoots pins the beginValue misuse guard through each entry
// point that validates a value position: BeginObject, BeginArray and ReadNull.
func TestReaderMultipleRoots(t *testing.T) {
	r := NewReader([]byte("1 2"))
	if _, err := r.ReadInt(); err != nil {
		t.Fatalf("first ReadInt: %v", err)
	}
	if err := r.BeginObject(); err == nil {
		t.Fatal("BeginObject after a top-level value: want an error")
	}
	if err := r.BeginArray(); err == nil {
		t.Fatal("BeginArray after a top-level value: want an error")
	}
	if err := r.ReadNull(); err == nil {
		t.Fatal("ReadNull after a top-level value: want an error")
	}
}

// TestReaderUnterminatedEnds pins that closing an unterminated container is an
// error.
func TestReaderUnterminatedEnds(t *testing.T) {
	t.Run("array", func(t *testing.T) {
		r := NewReader([]byte("[1"))
		if err := r.BeginArray(); err != nil {
			t.Fatalf("BeginArray: %v", err)
		}
		if _, err := r.ReadInt(); err != nil {
			t.Fatalf("ReadInt: %v", err)
		}
		if err := r.EndArray(); err == nil {
			t.Fatal("EndArray on an unterminated array: want an error")
		}
	})
	t.Run("object", func(t *testing.T) {
		r := NewReader([]byte(`{"a":1`))
		if err := r.BeginObject(); err != nil {
			t.Fatalf("BeginObject: %v", err)
		}
		if _, err := r.Key(); err != nil {
			t.Fatalf("Key: %v", err)
		}
		if _, err := r.ReadInt(); err != nil {
			t.Fatalf("ReadInt: %v", err)
		}
		if err := r.EndObject(); err == nil {
			t.Fatal("EndObject on an unterminated object: want an error")
		}
	})
}

// TestReaderReadRawMultipleRoots pins ReadRaw's beginValue guard: a second
// top-level value is rejected.
func TestReaderReadRawMultipleRoots(t *testing.T) {
	r := NewReader([]byte("1 2"))
	if _, err := r.ReadInt(); err != nil {
		t.Fatalf("ReadInt: %v", err)
	}
	if _, err := r.ReadRaw(); err == nil {
		t.Fatal("ReadRaw after a top-level value: want an error")
	}
}

// TestReaderStickyGuards pins that every position check reports the remembered
// error once the Reader has failed.
func TestReaderStickyGuards(t *testing.T) {
	r := NewReader(nil)
	if _, err := r.ReadInt(); err == nil {
		t.Fatal("ReadInt on empty input: want a sticky error")
	}
	if err := r.EndObject(); err == nil {
		t.Fatal("EndObject: want the sticky error")
	}
	if err := r.EndArray(); err == nil {
		t.Fatal("EndArray: want the sticky error")
	}
	if _, err := r.Key(); err == nil {
		t.Fatal("Key: want the sticky error")
	}
	if _, err := r.IsNull(); err == nil {
		t.Fatal("IsNull: want the sticky error")
	}
	if err := r.finish(); err == nil {
		t.Fatal("finish: want the sticky error")
	}
}
