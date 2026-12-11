package decode

// reader_test.go is the white-box unit test of the Reader and the decode entry
// point: the native-type reads, the container framing, JSON null handling, the
// sticky error and the unmarshal contract. It asserts literal values and never
// imports encoding/json (constitution V); the cross-library parity check lives
// in the bench module.

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// testPoint is a hand-written Unmarshaler, the shape the build-time generator
// (T016) will emit: it reads an object with the Reader's native-type methods.
type testPoint struct {
	X, Y int64
}

// DecodeJSON implements Unmarshaler.
func (p *testPoint) DecodeJSON(r *Reader) error {
	if err := r.BeginObject(); err != nil {
		return err
	}
	for {
		more, err := r.More()
		if err != nil {
			return err
		}
		if !more {
			break
		}
		key, err := r.Key()
		if err != nil {
			return err
		}
		switch string(key) {
		case "x":
			p.X, err = r.ReadInt()
		case "y":
			p.Y, err = r.ReadInt()
		default:
			err = r.Skip()
		}
		if err != nil {
			return err
		}
	}
	return r.EndObject()
}

// The compile-time interface check: testPoint is an Unmarshaler.
var _ Unmarshaler = (*testPoint)(nil)

// readAtTop runs one read on a fresh Reader over in and returns the value.
func TestReaderReadInt(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"0", 0},
		{"-1", -1},
		{"42", 42},
		{"9223372036854775807", math.MaxInt64},
		{"-9223372036854775808", math.MinInt64},
		{" 7 ", 7},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			r := NewReader([]byte(tc.in))
			got, err := r.ReadInt()
			if err != nil {
				t.Fatalf("ReadInt(%q) error = %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("ReadInt(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestReaderReadIntOutOfRange(t *testing.T) {
	for _, in := range []string{"9223372036854775808", "-9223372036854775809", "1.5", "1e3"} {
		t.Run(in, func(t *testing.T) {
			r := NewReader([]byte(in))
			if _, err := r.ReadInt(); err == nil {
				t.Fatalf("ReadInt(%q) = nil error, want a type error", in)
			}
			var te *TypeError
			if !errors.As(r.Err(), &te) {
				t.Fatalf("ReadInt(%q) error type = %T, want *TypeError", in, r.Err())
			}
			if !strings.Contains(te.Error(), "number "+in) {
				t.Fatalf("TypeError = %q, want it to name %q", te.Error(), in)
			}
		})
	}
}

func TestReaderReadUint(t *testing.T) {
	cases := []struct {
		in   string
		want uint64
	}{
		{"0", 0},
		{"18446744073709551615", math.MaxUint64},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			r := NewReader([]byte(tc.in))
			got, err := r.ReadUint()
			if err != nil {
				t.Fatalf("ReadUint(%q) error = %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("ReadUint(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestReaderReadUintRejectsNegativeAndRange(t *testing.T) {
	for _, in := range []string{"-1", "18446744073709551616", "1.5"} {
		t.Run(in, func(t *testing.T) {
			r := NewReader([]byte(in))
			if _, err := r.ReadUint(); err == nil {
				t.Fatalf("ReadUint(%q) = nil error, want a type error", in)
			}
		})
	}
}

func TestReaderReadFloat64(t *testing.T) {
	cases := []struct {
		in   string
		want float64
	}{
		{"0", 0},
		{"-0.5", -0.5},
		{"9.75", 9.75},
		{"1e21", 1e21},
		{"1e-7", 1e-7},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			r := NewReader([]byte(tc.in))
			got, err := r.ReadFloat64()
			if err != nil {
				t.Fatalf("ReadFloat64(%q) error = %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("ReadFloat64(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestReaderReadFloat32(t *testing.T) {
	r := NewReader([]byte("3.5"))
	got, err := r.ReadFloat32()
	if err != nil {
		t.Fatalf("ReadFloat32 error = %v", err)
	}
	if got != 3.5 {
		t.Fatalf("ReadFloat32 = %v, want 3.5", got)
	}
}

func TestReaderReadBool(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want bool
	}{{"true", true}, {"false", false}} {
		r := NewReader([]byte(tt.in))
		got, err := r.ReadBool()
		if err != nil {
			t.Fatalf("ReadBool(%q) error = %v", tt.in, err)
		}
		if got != tt.want {
			t.Fatalf("ReadBool(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestReaderReadNull(t *testing.T) {
	r := NewReader([]byte("null"))
	if err := r.ReadNull(); err != nil {
		t.Fatalf("ReadNull error = %v", err)
	}
	r = NewReader([]byte("1"))
	if err := r.ReadNull(); err == nil {
		t.Fatal("ReadNull on 1 = nil, want an error")
	}
}

func TestReaderScalarsAcceptNullAsZero(t *testing.T) {
	r := NewReader([]byte("null"))
	if v, err := r.ReadInt(); err != nil || v != 0 {
		t.Fatalf("ReadInt(null) = %d, %v, want 0, nil", v, err)
	}
	r = NewReader([]byte("null"))
	if v, err := r.ReadString(); err != nil || v != "" {
		t.Fatalf("ReadString(null) = %q, %v, want \"\", nil", v, err)
	}
	r = NewReader([]byte("null"))
	if v, err := r.ReadBool(); err != nil || v {
		t.Fatalf("ReadBool(null) = %v, %v, want false, nil", v, err)
	}
}

func TestReaderReadStringEscapes(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{`"hello"`, "hello"},
		{`""`, ""},
		{`"a\"b"`, `a"b`},
		{`"a\\b"`, `a\b`},
		{`"a\/b"`, `a/b`},
		{`"a\nb"`, "a\nb"},
		{`"a\tb"`, "a\tb"},
		{`"a\rb"`, "a\rb"},
		{`"a\bb"`, "a\bb"},
		{`"a\fb"`, "a\fb"},
		{`"\u00e9"`, "é"},
		{`"\u2028"`, "\u2028"},
		{`"héllo ☃"`, "héllo ☃"},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			r := NewReader([]byte(tc.in))
			got, err := r.ReadString()
			if err != nil {
				t.Fatalf("ReadString(%s) error = %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("ReadString(%s) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestReaderReadStringTypeMismatch(t *testing.T) {
	r := NewReader([]byte("1"))
	if _, err := r.ReadString(); err == nil {
		t.Fatal("ReadString on a number: want a type error")
	}
	var te *TypeError
	if !errors.As(r.Err(), &te) {
		t.Fatalf("error type = %T, want *TypeError", r.Err())
	}
	if te.Value != "number" {
		t.Fatalf("TypeError.Value = %q, want %q", te.Value, "number")
	}
}

func TestReaderContainers(t *testing.T) {
	// Nested object/array driven by hand through the Reader.
	const in = `{"x":1,"y":[2,3,{"deep":true}]}`
	r := NewReader([]byte(in))
	if err := r.BeginObject(); err != nil {
		t.Fatalf("BeginObject: %v", err)
	}
	if k, err := r.Key(); err != nil || string(k) != "x" {
		t.Fatalf("Key = %q, %v, want x", k, err)
	}
	if v, err := r.ReadInt(); err != nil || v != 1 {
		t.Fatalf("ReadInt = %d, %v, want 1", v, err)
	}
	if k, err := r.Key(); err != nil || string(k) != "y" {
		t.Fatalf("Key = %q, %v, want y", k, err)
	}
	if err := r.BeginArray(); err != nil {
		t.Fatalf("BeginArray: %v", err)
	}
	for i, want := range []int64{2, 3} {
		if more, err := r.More(); err != nil || !more {
			t.Fatalf("More[%d] = %v, %v, want true", i, more, err)
		}
		if v, err := r.ReadInt(); err != nil || v != want {
			t.Fatalf("ReadInt[%d] = %d, %v, want %d", i, v, err, want)
		}
	}
	if more, err := r.More(); err != nil || !more {
		t.Fatalf("More before nested object = %v, %v, want true", more, err)
	}
	if err := r.Skip(); err != nil {
		t.Fatalf("Skip nested object: %v", err)
	}
	if more, err := r.More(); err != nil || more {
		t.Fatalf("More at array end = %v, %v, want false", more, err)
	}
	if err := r.EndArray(); err != nil {
		t.Fatalf("EndArray: %v", err)
	}
	if more, err := r.More(); err != nil || more {
		t.Fatalf("More at object end = %v, %v, want false", more, err)
	}
	if err := r.EndObject(); err != nil {
		t.Fatalf("EndObject: %v", err)
	}
}

func TestReaderIsNull(t *testing.T) {
	r := NewReader([]byte("null"))
	if ok, err := r.IsNull(); err != nil || !ok {
		t.Fatalf("IsNull(null) = %v, %v, want true, nil", ok, err)
	}
	// After consuming the null the document is complete.
	if err := r.finish(); err != nil {
		t.Fatalf("finish after IsNull(null) = %v", err)
	}

	r = NewReader([]byte(`[null,1]`))
	if err := r.BeginArray(); err != nil {
		t.Fatalf("BeginArray: %v", err)
	}
	if ok, err := r.IsNull(); err != nil || !ok {
		t.Fatalf("IsNull[0] = %v, %v, want true, nil", ok, err)
	}
	if ok, err := r.IsNull(); err != nil || ok {
		t.Fatalf("IsNull[1] = %v, %v, want false, nil", ok, err)
	}
	if v, err := r.ReadInt(); err != nil || v != 1 {
		t.Fatalf("ReadInt after IsNull=false = %d, %v, want 1", v, err)
	}
}

// TestReaderBeginObjectOrNull pins the generated decoder's entry point: an
// object is begun normally, a top-level null is consumed and reported as a
// no-op, a non-object value is a type error, and both a sticky error and a peek
// failure surface instead of being mistaken for a null document.
func TestReaderBeginObjectOrNull(t *testing.T) {
	r := NewReader([]byte(`{"a":1}`))
	if null, err := r.BeginObjectOrNull(); err != nil || null {
		t.Fatalf("BeginObjectOrNull({}) = %v, %v, want false, nil", null, err)
	}
	if _, err := r.Key(); err != nil {
		t.Fatalf("Key: %v", err)
	}
	if v, err := r.ReadInt(); err != nil || v != 1 {
		t.Fatalf("ReadInt = %d, %v, want 1", v, err)
	}
	if err := r.EndObject(); err != nil {
		t.Fatalf("EndObject: %v", err)
	}
	if err := r.finish(); err != nil {
		t.Fatalf("finish after object = %v", err)
	}

	r = NewReader([]byte("null"))
	if null, err := r.BeginObjectOrNull(); err != nil || !null {
		t.Fatalf("BeginObjectOrNull(null) = %v, %v, want true, nil", null, err)
	}
	if err := r.finish(); err != nil {
		t.Fatalf("finish after null = %v", err)
	}

	r = NewReader([]byte(`[1]`))
	if null, err := r.BeginObjectOrNull(); err == nil || null {
		t.Fatalf("BeginObjectOrNull([1]) = %v, %v, want false, an error", null, err)
	}

	r = NewReader([]byte("1"))
	if _, err := r.ReadInt(); err != nil {
		t.Fatalf("ReadInt: %v", err)
	}
	if _, err := r.BeginObjectOrNull(); err == nil {
		t.Fatal("BeginObjectOrNull after a completed root: want the sticky error")
	}

	r = NewReader([]byte(`{"x":1}`))
	if _, err := r.Key(); err == nil {
		t.Fatal("Key outside an object: want an error")
	}
	if null, err := r.BeginObjectOrNull(); err == nil || null {
		t.Fatalf("BeginObjectOrNull after a sticky error = %v, %v, want false, an error", null, err)
	}

	r = NewReader([]byte(""))
	if null, err := r.BeginObjectOrNull(); err == nil || null {
		t.Fatalf("BeginObjectOrNull(empty) = %v, %v, want false, an error", null, err)
	}
}

func TestReaderSkip(t *testing.T) {
	const in = `{"a":[1,{"b":2}],"c":null}`
	r := NewReader([]byte(in))
	if err := r.Skip(); err != nil {
		t.Fatalf("Skip: %v", err)
	}
	if err := r.finish(); err != nil {
		t.Fatalf("finish after Skip = %v", err)
	}
}

func TestReaderMisuse(t *testing.T) {
	cases := []struct {
		name string
		call func(*Reader) error
	}{
		{"key_outside_object", func(r *Reader) error { _, err := r.Key(); return err }},
		{"value_without_key", func(r *Reader) error {
			if err := r.BeginObject(); err != nil {
				return err
			}
			_, err := r.ReadInt()
			return err
		}},
		{"key_without_value", func(r *Reader) error {
			if err := r.BeginObject(); err != nil {
				return err
			}
			if _, err := r.Key(); err != nil {
				return err
			}
			return r.EndObject()
		}},
		{"two_keys_without_value", func(r *Reader) error {
			if err := r.BeginObject(); err != nil {
				return err
			}
			if _, err := r.Key(); err != nil {
				return err
			}
			_, err := r.Key()
			return err
		}},
		{"more_after_key", func(r *Reader) error {
			if err := r.BeginObject(); err != nil {
				return err
			}
			if _, err := r.Key(); err != nil {
				return err
			}
			_, err := r.More()
			return err
		}},
		{"end_object_without_begin", func(r *Reader) error { return r.EndObject() }},
		{"end_array_without_begin", func(r *Reader) error { return r.EndArray() }},
		{"end_object_closes_array", func(r *Reader) error {
			if err := r.BeginArray(); err != nil {
				return err
			}
			return r.EndObject()
		}},
		{"more_outside_container", func(r *Reader) error { _, err := r.More(); return err }},
		{"multiple_roots", func(r *Reader) error {
			if _, err := r.ReadInt(); err != nil {
				return err
			}
			_, err := r.ReadInt()
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewReader([]byte(`{"x":1,"y":2}`))
			if err := tc.call(r); err == nil {
				t.Fatal("want an error, got nil")
			}
			if r.Err() == nil {
				t.Fatal("Err: want the sticky error, got nil")
			}
		})
	}
}

func TestReaderStickyError(t *testing.T) {
	r := NewReader([]byte("1"))
	if _, err := r.Key(); err == nil {
		t.Fatal("Key outside object: want error")
	}
	first := r.Err()
	if _, err := r.ReadInt(); err != first {
		t.Fatalf("ReadInt after error = %v, want the sticky error %v", err, first)
	}
	if err := r.Skip(); err != first {
		t.Fatalf("Skip after error = %v, want the sticky error %v", err, first)
	}
	if _, err := r.More(); err != first {
		t.Fatalf("More after error = %v, want the sticky error %v", err, first)
	}
}

func TestReaderReset(t *testing.T) {
	r := NewReader([]byte("1"))
	if v, err := r.ReadInt(); err != nil || v != 1 {
		t.Fatalf("ReadInt = %d, %v, want 1", v, err)
	}
	r.Reset([]byte(`"x"`))
	if v, err := r.ReadString(); err != nil || v != "x" {
		t.Fatalf("after Reset ReadString = %q, %v, want x", v, err)
	}
}

func TestReaderDeepNesting(t *testing.T) {
	const depth = 100
	doc := strings.Repeat("[", depth) + "1" + strings.Repeat("]", depth)
	r := NewReader([]byte(doc))
	for i := 0; i < depth; i++ {
		if err := r.BeginArray(); err != nil {
			t.Fatalf("BeginArray %d: %v", i, err)
		}
	}
	if v, err := r.ReadInt(); err != nil || v != 1 {
		t.Fatalf("ReadInt = %d, %v, want 1", v, err)
	}
	for i := 0; i < depth; i++ {
		if err := r.EndArray(); err != nil {
			t.Fatalf("EndArray %d: %v", i, err)
		}
	}
	if err := r.finish(); err != nil {
		t.Fatalf("finish = %v", err)
	}
}

// TestReaderRejectsExceedingMaxNestingDepth pins that the scanner's nesting
// limit surfaces unchanged through the Reader: one level past the limit is an
// "exceeded max depth" error, matching encoding/json.
func TestReaderRejectsExceedingMaxNestingDepth(t *testing.T) {
	const depth = 10001 // one past encoding/json's max nesting depth
	doc := strings.Repeat("[", depth) + strings.Repeat("]", depth)

	err := NewReader([]byte(doc)).Skip()
	if err == nil {
		t.Fatal("Skip() = nil, want exceeded max depth")
	}
	const want = "invalid character '[' exceeded max depth"
	if got := err.Error(); got != want {
		t.Fatalf("Skip() error = %q, want %q", got, want)
	}
}

func TestUnmarshal(t *testing.T) {
	var p testPoint
	if err := Unmarshal([]byte(`{"y":2,"x":1,"extra":[true,null]}`), &p); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if p.X != 1 || p.Y != 2 {
		t.Fatalf("decoded = %+v, want {X:1 Y:2}", p)
	}
}

func TestUnmarshalNil(t *testing.T) {
	if err := Unmarshal([]byte("1"), nil); err == nil {
		t.Fatal("Unmarshal(nil): want an error, got nil")
	}
}

func TestUnmarshalTrailingData(t *testing.T) {
	var p testPoint
	if err := Unmarshal([]byte(`{"x":1,"y":2} 7`), &p); err == nil {
		t.Fatal("Unmarshal with trailing data: want an error, got nil")
	}
}

func TestUnmarshalIncomplete(t *testing.T) {
	// A value that DecodeJSON does not consume leaves the reader incomplete.
	r := NewReader([]byte(`[1]`))
	if _, err := r.ReadInt(); err == nil {
		t.Fatal("ReadInt on an array is misuse, want a type error")
	}
	// Direct finish contract: nothing read, so incomplete.
	r = NewReader([]byte(`1`))
	if err := r.finish(); err == nil {
		t.Fatal("finish with no value read: want an error, got nil")
	}
}

func TestUnmarshalSyntaxError(t *testing.T) {
	var p testPoint
	if err := Unmarshal([]byte(`{"x":1,`), &p); err == nil {
		t.Fatal("Unmarshal(truncated): want an error, got nil")
	}
}

func TestReaderKindNameInTypeError(t *testing.T) {
	cases := []struct {
		in   string
		read func(*Reader) error
		want string
	}{
		{`"s"`, func(r *Reader) error { _, err := r.ReadInt(); return err }, "string"},
		{`true`, func(r *Reader) error { _, err := r.ReadInt(); return err }, "bool"},
		{`{}`, func(r *Reader) error { _, err := r.ReadInt(); return err }, "object"},
		{`[]`, func(r *Reader) error { _, err := r.ReadInt(); return err }, "array"},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			r := NewReader([]byte(tc.in))
			err := tc.read(r)
			if err == nil {
				t.Fatal("want an error, got nil")
			}
			var te *TypeError
			if !errors.As(err, &te) {
				t.Fatalf("error type = %T, want *TypeError", err)
			}
			if te.Value != tc.want {
				t.Fatalf("TypeError.Value = %q, want %q", te.Value, tc.want)
			}
		})
	}
}
