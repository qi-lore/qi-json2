package encode

// writer_test.go is the white-box unit test of the Writer: the native-type
// write paths, the container framing, the sticky-error contract and Reset. It
// asserts literal output bytes; it never imports encoding/json (constitution V).
// The cross-library wire-parity check lives in the bench module instead.

import (
	"math"
	"testing"
)

// newEscapingWriter returns a Writer configured the way Marshal configures it:
// HTML escaping on, so WriteString and Key match encoding/json's Marshal.
func newEscapingWriter() *Writer {
	w := &Writer{}
	w.escapeHTML = true
	return w
}

// TestWriterScalars pins the JSON encoding of every native scalar the Writer
// writes, including the float 'f'/'e' cutoffs and the string escapes.
func TestWriterScalars(t *testing.T) {
	cases := []struct {
		name  string
		write func(w *Writer) error
		want  string
	}{
		{"null", func(w *Writer) error { return w.WriteNull() }, "null"},
		{"bool_true", func(w *Writer) error { return w.WriteBool(true) }, "true"},
		{"bool_false", func(w *Writer) error { return w.WriteBool(false) }, "false"},
		{"int_zero", func(w *Writer) error { return w.WriteInt(0) }, "0"},
		{"int_neg", func(w *Writer) error { return w.WriteInt(-42) }, "-42"},
		{"int_min", func(w *Writer) error { return w.WriteInt(math.MinInt64) }, "-9223372036854775808"},
		{"int_max", func(w *Writer) error { return w.WriteInt(math.MaxInt64) }, "9223372036854775807"},
		{"uint_zero", func(w *Writer) error { return w.WriteUint(0) }, "0"},
		{"uint_max", func(w *Writer) error { return w.WriteUint(math.MaxUint64) }, "18446744073709551615"},
		{"float64_simple", func(w *Writer) error { return w.WriteFloat64(9.75) }, "9.75"},
		{"float64_whole_f", func(w *Writer) error { return w.WriteFloat64(1e20) }, "100000000000000000000"},
		{"float64_big_e", func(w *Writer) error { return w.WriteFloat64(1e21) }, "1e+21"},
		{"float64_small_e", func(w *Writer) error { return w.WriteFloat64(1e-7) }, "1e-7"},
		{"float64_f_boundary", func(w *Writer) error { return w.WriteFloat64(1e-6) }, "0.000001"},
		{"float64_zero", func(w *Writer) error { return w.WriteFloat64(0) }, "0"},
		{"float64_neg_zero", func(w *Writer) error { return w.WriteFloat64(math.Copysign(0, -1)) }, "-0"},
		{"float64_max", func(w *Writer) error { return w.WriteFloat64(math.MaxFloat64) }, "1.7976931348623157e+308"},
		{"float64_denormal", func(w *Writer) error { return w.WriteFloat64(5e-324) }, "5e-324"},
		{"float32_simple", func(w *Writer) error { return w.WriteFloat32(3.5) }, "3.5"},
		{"float32_shortest", func(w *Writer) error { return w.WriteFloat32(0.1) }, "0.1"},
		{"float32_max", func(w *Writer) error { return w.WriteFloat32(math.MaxFloat32) }, "3.4028235e+38"},
		{"string_plain", func(w *Writer) error { return w.WriteString("hello") }, `"hello"`},
		{"string_html", func(w *Writer) error { return w.WriteString("hello <world> & friends") }, `"hello \u003cworld\u003e \u0026 friends"`},
		{"string_short_escapes", func(w *Writer) error { return w.WriteString("a\"b\\c\t\n\r\b\f") }, `"a\"b\\c\t\n\r\b\f"`},
		{"string_control", func(w *Writer) error { return w.WriteString("\x01") }, `"\u0001"`},
		{"string_invalid_utf8", func(w *Writer) error { return w.WriteString("a\xffb") }, `"a\ufffdb"`},
		{"string_line_separators", func(w *Writer) error { return w.WriteString("x\u2028y\u2029z") }, `"x\u2028y\u2029z"`},
		{"string_unicode", func(w *Writer) error { return w.WriteString("héllo ☃") }, `"héllo ☃"`},
		{"bytes", func(w *Writer) error { return w.WriteBytes([]byte("hello")) }, `"aGVsbG8="`},
		{"bytes_binary", func(w *Writer) error { return w.WriteBytes([]byte{0x00, 0xff}) }, `"AP8="`},
		{"bytes_empty", func(w *Writer) error { return w.WriteBytes([]byte{}) }, `""`},
		{"bytes_nil", func(w *Writer) error { return w.WriteBytes(nil) }, "null"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newEscapingWriter()
			if err := tc.write(w); err != nil {
				t.Fatalf("write: %v", err)
			}
			if got := string(w.Bytes()); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
			if err := w.Err(); err != nil {
				t.Fatalf("Err = %v, want nil", err)
			}
		})
	}
}

// run applies each step in order and fails the test at the first error.
func run(t *testing.T, w *Writer, steps ...func() error) {
	t.Helper()
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}
}

// TestWriterContainers pins the container framing and the automatic comma and
// key separation.
func TestWriterContainers(t *testing.T) {
	cases := []struct {
		name  string
		steps func(w *Writer) []func() error
		want  string
	}{
		{
			name: "empty_object",
			steps: func(w *Writer) []func() error {
				return []func() error{w.BeginObject, w.EndObject}
			},
			want: "{}",
		},
		{
			name: "empty_array",
			steps: func(w *Writer) []func() error {
				return []func() error{w.BeginArray, w.EndArray}
			},
			want: "[]",
		},
		{
			name: "object",
			steps: func(w *Writer) []func() error {
				return []func() error{
					w.BeginObject,
					w.key("a"), w.int(1),
					w.key("b"), w.str("x"),
					w.EndObject,
				}
			},
			want: `{"a":1,"b":"x"}`,
		},
		{
			name: "array",
			steps: func(w *Writer) []func() error {
				return []func() error{
					w.BeginArray,
					w.int(1), w.int(2), w.int(3),
					w.EndArray,
				}
			},
			want: `[1,2,3]`,
		},
		{
			name: "nested",
			steps: func(w *Writer) []func() error {
				return []func() error{
					w.BeginObject,
					w.key("items"),
					w.BeginArray,
					w.BeginObject,
					w.key("id"), w.int(7),
					w.EndObject,
					w.EndArray,
					w.EndObject,
				}
			},
			want: `{"items":[{"id":7}]}`,
		},
		{
			name: "object_in_array",
			steps: func(w *Writer) []func() error {
				return []func() error{
					w.BeginArray,
					w.BeginObject, w.key("n"), w.int(1), w.EndObject,
					w.BeginObject, w.key("n"), w.int(2), w.EndObject,
					w.EndArray,
				}
			},
			want: `[{"n":1},{"n":2}]`,
		},
		{
			name: "key_html_escape",
			steps: func(w *Writer) []func() error {
				return []func() error{
					w.BeginObject,
					w.key("a<b"), w.int(1),
					w.EndObject,
				}
			},
			want: `{"a\u003cb":1}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newEscapingWriter()
			run(t, w, tc.steps(w)...)
			if got := string(w.Bytes()); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
			if err := w.Err(); err != nil {
				t.Fatalf("Err = %v, want nil", err)
			}
		})
	}
}

// key, int and str are small adapters so the container table reads as a
// sequence of Writer calls.
func (w *Writer) key(name string) func() error {
	return func() error { return w.Key(name) }
}

func (w *Writer) int(v int64) func() error {
	return func() error { return w.WriteInt(v) }
}

func (w *Writer) str(v string) func() error {
	return func() error { return w.WriteString(v) }
}

// TestWriterMisuse pins the sticky-error contract for each API misuse.
func TestWriterMisuse(t *testing.T) {
	cases := []struct {
		name  string
		steps func(w *Writer) error
	}{
		{
			name:  "key_outside_object",
			steps: func(w *Writer) error { return w.Key("a") },
		},
		{
			name: "key_inside_array",
			steps: func(w *Writer) error {
				_ = w.BeginArray()
				return w.Key("a")
			},
		},
		{
			name: "value_without_key",
			steps: func(w *Writer) error {
				_ = w.BeginObject()
				return w.WriteInt(1)
			},
		},
		{
			name: "float_value_without_key",
			steps: func(w *Writer) error {
				_ = w.BeginObject()
				return w.WriteFloat64(1)
			},
		},
		{
			name: "key_without_value",
			steps: func(w *Writer) error {
				_ = w.BeginObject()
				_ = w.Key("a")
				return w.EndObject()
			},
		},
		{
			name: "two_keys_without_value",
			steps: func(w *Writer) error {
				_ = w.BeginObject()
				_ = w.Key("a")
				return w.Key("b")
			},
		},
		{
			name:  "end_object_without_begin",
			steps: func(w *Writer) error { return w.EndObject() },
		},
		{
			name:  "end_array_without_begin",
			steps: func(w *Writer) error { return w.EndArray() },
		},
		{
			name:  "end_object_closes_array",
			steps: func(w *Writer) error { _ = w.BeginArray(); return w.EndObject() },
		},
		{
			name: "multiple_roots",
			steps: func(w *Writer) error {
				_ = w.WriteInt(1)
				return w.WriteInt(2)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newEscapingWriter()
			if err := tc.steps(w); err == nil {
				t.Fatal("want an error, got nil")
			}
			if w.Err() == nil {
				t.Fatal("Err: want the sticky error, got nil")
			}
			if w.Bytes() != nil {
				t.Fatalf("Bytes after error: got %q, want nil", w.Bytes())
			}
		})
	}
}

// TestWriterStickyError pins that the first error is remembered and that every
// later call is a no-op returning that same error.
func TestWriterStickyError(t *testing.T) {
	w := newEscapingWriter()
	if err := w.Key("a"); err == nil {
		t.Fatal("Key outside object: want error")
	}
	first := w.Err()
	if err := w.WriteInt(1); err != first {
		t.Fatalf("WriteInt after error: got %v, want the sticky error %v", err, first)
	}
	if err := w.WriteString("x"); err != first {
		t.Fatalf("WriteString after error: got %v, want the sticky error %v", err, first)
	}
	if w.Err() != first {
		t.Fatalf("Err changed: got %v, want %v", w.Err(), first)
	}
}

// TestWriterFloatErrors pins that a non-finite float is rejected and that the
// message names the value.
func TestWriterFloatErrors(t *testing.T) {
	cases := []struct {
		name string
		v    float64
		want string
	}{
		{"nan", math.NaN(), "json: unsupported value: NaN"},
		{"pos_inf", math.Inf(1), "json: unsupported value: +Inf"},
		{"neg_inf", math.Inf(-1), "json: unsupported value: -Inf"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newEscapingWriter()
			err := w.WriteFloat64(tc.v)
			if err == nil {
				t.Fatal("want an error, got nil")
			}
			if err.Error() != tc.want {
				t.Fatalf("got %q, want %q", err.Error(), tc.want)
			}
		})
	}
}

// TestWriterReset pins that Reset clears the buffer, the error and the
// container state so the Writer can build a fresh document.
func TestWriterReset(t *testing.T) {
	w := newEscapingWriter()
	run(t, w, w.BeginArray, w.int(1), w.EndArray)
	if got := string(w.Bytes()); got != "[1]" {
		t.Fatalf("before reset: got %s, want [1]", got)
	}
	w.Reset()
	if w.Bytes() == nil || len(w.Bytes()) != 0 {
		t.Fatalf("after reset: Bytes = %q, want empty", w.Bytes())
	}
	run(t, w, w.str("x"))
	if got := string(w.Bytes()); got != `"x"` {
		t.Fatalf("after reset: got %s, want %q", got, `"x"`)
	}
}

// TestWriterResetClearsError pins that Reset clears a sticky error.
func TestWriterResetClearsError(t *testing.T) {
	w := newEscapingWriter()
	if err := w.EndArray(); err == nil {
		t.Fatal("want error before reset")
	}
	w.Reset()
	if err := w.Err(); err != nil {
		t.Fatalf("after reset: Err = %v, want nil", err)
	}
	if err := w.WriteInt(1); err != nil {
		t.Fatalf("after reset: WriteInt = %v, want nil", err)
	}
}

// TestWriterErrorPropagation pins that every method returns the sticky error
// unchanged once one is set.
func TestWriterErrorPropagation(t *testing.T) {
	w := newEscapingWriter()
	if err := w.EndArray(); err == nil {
		t.Fatal("EndArray on an empty Writer: want an error")
	}
	first := w.Err()

	methods := []struct {
		name string
		call func() error
	}{
		{"WriteNull", w.WriteNull},
		{"WriteBool", func() error { return w.WriteBool(true) }},
		{"WriteInt", func() error { return w.WriteInt(1) }},
		{"WriteUint", func() error { return w.WriteUint(1) }},
		{"WriteFloat32", func() error { return w.WriteFloat32(1) }},
		{"WriteFloat64", func() error { return w.WriteFloat64(1) }},
		{"WriteString", func() error { return w.WriteString("x") }},
		{"WriteBytes", func() error { return w.WriteBytes([]byte("x")) }},
		{"BeginObject", w.BeginObject},
		{"EndObject", w.EndObject},
		{"BeginArray", w.BeginArray},
		{"EndArray", w.EndArray},
		{"Key", func() error { return w.Key("k") }},
	}
	for _, m := range methods {
		if err := m.call(); err != first {
			t.Errorf("%s: got %v, want the sticky error %v", m.name, err, first)
		}
	}
}
