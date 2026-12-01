// coverage_test.go is the white-box test of the internal/json facade: the error
// types' messages and mapping, the Number helper and its validNumber gate, the
// indentation reformatter and the streaming Encoder/Decoder error paths. It
// never imports encoding/json, reflect or unsafe (constitution V, VI).
package json

import (
	"errors"
	"testing"

	"github.com/qi-lore/qi-json2/internal/decode"
)

// namedStringer is a fmt.Stringer used to drive typeString's Stringer branch.
type namedStringer struct{ name string }

func (n namedStringer) String() string { return n.name }

// TestTypeString pins both arms of typeString: a fmt.Stringer is rendered by
// its String method and any other value by fmt.Sprint.
func TestTypeString(t *testing.T) {
	if got := typeString(namedStringer{name: "Widget"}); got != "Widget" {
		t.Fatalf("typeString(Stringer) = %q, want %q", got, "Widget")
	}
	if got := typeString(7); got != "7" {
		t.Fatalf("typeString(int) = %q, want %q", got, "7")
	}
}

// TestUnmarshalTypeErrorError pins both message forms: the struct-field form
// when Struct/Field are set and the plain form otherwise.
func TestUnmarshalTypeErrorError(t *testing.T) {
	field := &UnmarshalTypeError{Value: "string", Type: "int64", Struct: "Model", Field: "ID"}
	wantField := "json: cannot unmarshal string into Go struct field Model.ID of type int64"
	if got := field.Error(); got != wantField {
		t.Fatalf("field form Error() = %q, want %q", got, wantField)
	}

	plain := &UnmarshalTypeError{Value: "number", Type: "string"}
	wantPlain := "json: cannot unmarshal number into Go value of type string"
	if got := plain.Error(); got != wantPlain {
		t.Fatalf("plain form Error() = %q, want %q", got, wantPlain)
	}
}

// TestSyntaxErrorError pins that SyntaxError reports its stored message.
func TestSyntaxErrorError(t *testing.T) {
	e := &SyntaxError{msg: "invalid character '}'", Offset: 3}
	if got := e.Error(); got != "invalid character '}'" {
		t.Fatalf("Error() = %q", got)
	}
}

// TestInvalidUnmarshalErrorError pins both message forms of
// InvalidUnmarshalError: the nil type and the typed variant.
func TestInvalidUnmarshalErrorError(t *testing.T) {
	if got := (&InvalidUnmarshalError{}).Error(); got != "json: Unmarshal(nil)" {
		t.Fatalf("nil type Error() = %q", got)
	}
	if got := (&InvalidUnmarshalError{Type: "chan int"}).Error(); got != "json: Unmarshal(non-pointer chan int)" {
		t.Fatalf("typed Error() = %q", got)
	}
}

// TestMapErrorPassThrough pins that mapError returns nil for nil and leaves an
// unrelated error unchanged rather than rewriting it.
func TestMapErrorPassThrough(t *testing.T) {
	if got := mapError(nil); got != nil {
		t.Fatalf("mapError(nil) = %v, want nil", got)
	}
	sentinel := errors.New("plain")
	if got := mapError(sentinel); !errors.Is(got, sentinel) {
		t.Fatalf("mapError(sentinel) = %v, want the sentinel unchanged", got)
	}
}

// TestNumberInt64 pins Number.Int64 for an integral literal and for one that is
// not an integer.
func TestNumberInt64(t *testing.T) {
	v, err := Number("42").Int64()
	if err != nil || v != 42 {
		t.Fatalf("Int64() = %d, %v, want 42, nil", v, err)
	}
	if _, err := Number("1.5").Int64(); err == nil {
		t.Fatal("Int64(1.5) = nil error, want a parse error")
	}
}

// TestNumberDecodeErrors pins both DecodeJSON error paths: a reader that fails
// to yield a value and a raw token that is not a valid number literal.
func TestNumberDecodeErrors(t *testing.T) {
	var n Number
	if err := n.DecodeJSON(decode.NewReader(nil)); err == nil {
		t.Fatal("DecodeJSON on empty input = nil, want a read error")
	}
	err := n.DecodeJSON(decode.NewReader([]byte(`"abc"`)))
	var te *decode.TypeError
	if !errors.As(err, &te) {
		t.Fatalf("DecodeJSON on a string = %v (%T), want *decode.TypeError", err, err)
	}
}

// TestValidNumberEdges pins the grammar edges of validNumber: the empty string,
// a lone minus, a lone zero, an unfinished exponent and a leading zero.
func TestValidNumberEdges(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"", false},
		{"-", false},
		{"0", true},
		{"0.5", true},
		{"1e+", false},
		{"1e+3", true},
		{"01", false},
		{"123", true},
	}
	for _, tc := range cases {
		if got := validNumber(tc.in); got != tc.want {
			t.Errorf("validNumber(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// TestMarshalIndentEdges pins the indentation reformatter through MarshalIndent:
// whitespace in the input is dropped, an escaped backslash inside a string is
// preserved and an empty object or array is left compact.
func TestMarshalIndentEdges(t *testing.T) {
	cases := []struct {
		name string
		in   RawMessage
		want string
	}{
		{"whitespace", RawMessage("[1, 2]"), "[\n  1,\n  2\n]"},
		{"escaped", RawMessage(`{"a":"x\\ty"}`), "{\n  \"a\": \"x\\\\ty\"\n}"},
		{"empty object", RawMessage("{}"), "{}"},
		{"empty array", RawMessage("[]"), "[]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MarshalIndent(tc.in, "", "  ")
			if err != nil {
				t.Fatalf("MarshalIndent: %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// failingWriter is an io.Writer whose Write always fails, to drive the
// Encoder's write-error and sticky-error paths.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// TestEncoderWriteError pins that a failed Write is returned and remembered: a
// later Encode reports the same error without writing again.
func TestEncoderWriteError(t *testing.T) {
	enc := NewEncoder(failingWriter{})
	if err := enc.Encode(RawMessage("null")); err == nil {
		t.Fatal("Encode = nil, want the write error")
	}
	if err := enc.Encode(RawMessage("null")); err == nil {
		t.Fatal("second Encode = nil, want the remembered write error")
	}
}

// failingReader is an io.Reader whose Read always fails with a non-EOF error.
type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

// TestDecoderReadError pins that a read error is returned and remembered.
func TestDecoderReadError(t *testing.T) {
	dec := NewDecoder(failingReader{err: errors.New("read failed")})
	var m RawMessage
	if err := dec.Decode(&m); err == nil {
		t.Fatal("Decode = nil, want the read error")
	}
	if err := dec.Decode(&m); err == nil {
		t.Fatal("second Decode = nil, want the remembered read error")
	}
}

// partialReader yields data once, then a non-EOF error, so a value cut off by
// the first read triggers a refill that fails.
type partialReader struct {
	data []byte
	err  error
	done bool
}

func (r *partialReader) Read(p []byte) (int, error) {
	if !r.done {
		r.done = true
		return copy(p, r.data), nil
	}
	return 0, r.err
}

// TestDecoderTruncatedRefillError pins that a truncated value followed by a
// failing refill surfaces the refill error.
func TestDecoderTruncatedRefillError(t *testing.T) {
	dec := NewDecoder(&partialReader{data: []byte("[1"), err: errors.New("boom")})
	var m RawMessage
	if err := dec.Decode(&m); err == nil {
		t.Fatal("Decode = nil, want the refill error for a truncated value")
	}
}

// TestRawMessageDecodeError pins that RawMessage.DecodeJSON returns the
// reader's error when there is no value to read.
func TestRawMessageDecodeError(t *testing.T) {
	var m RawMessage
	if err := m.DecodeJSON(decode.NewReader(nil)); err == nil {
		t.Fatal("DecodeJSON on empty input = nil, want an error")
	}
}

// TestScanValueNonEndError pins that a syntax error before the end of the
// buffer is reported as a hard error rather than a truncation.
func TestScanValueNonEndError(t *testing.T) {
	raw, end, truncated, err := scanValue([]byte("[1 2]"))
	if err == nil {
		t.Fatal("scanValue = nil error, want a syntax error")
	}
	if truncated || raw != nil || end != 0 {
		t.Fatalf("scanValue = (%q, %d, %v), want (nil, 0, false)", raw, end, truncated)
	}
}

// TestRefillAfterEOF pins that refill is a no-op once end of input is recorded.
func TestRefillAfterEOF(t *testing.T) {
	dec := &Decoder{eof: true}
	if err := dec.refill(); err != nil {
		t.Fatalf("refill after EOF = %v, want nil", err)
	}
}
