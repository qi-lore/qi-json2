package json_test

// facade_test.go exercises the public entry points through the typed API:
// Marshal, MarshalIndent, Unmarshal, RawMessage and Number, plus the error
// mapping. It never imports encoding/json (constitution V); the cross-library
// parity check lives in the nested bench module.

import (
	"bytes"
	"errors"
	"testing"

	json "github.com/qi-lore/qi-json2"
)

// point is a hand-written Marshaler and Unmarshaler, the shape the build-time
// generator (cmd/qi-json2-gen) emits.
type point struct {
	X int64  `json:"x"`
	Y string `json:"y"`
}

// EncodeJSON implements json.Marshaler.
func (p point) EncodeJSON(w *json.Writer) error {
	if err := w.BeginObject(); err != nil {
		return err
	}
	if err := w.Key("x"); err != nil {
		return err
	}
	if err := w.WriteInt(p.X); err != nil {
		return err
	}
	if err := w.Key("y"); err != nil {
		return err
	}
	if err := w.WriteString(p.Y); err != nil {
		return err
	}
	return w.EndObject()
}

// DecodeJSON implements json.Unmarshaler.
func (p *point) DecodeJSON(r *json.Reader) error {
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
			p.Y, err = r.ReadString()
		default:
			err = r.Skip()
		}
		if err != nil {
			return err
		}
	}
	return r.EndObject()
}

// The compile-time interface checks.
var (
	_ json.Marshaler   = point{}
	_ json.Unmarshaler = (*point)(nil)
)

func TestMarshalTyped(t *testing.T) {
	got, err := json.Marshal(point{X: 1, Y: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"x":1,"y":"a"}` {
		t.Fatalf("got %s", got)
	}
}

func TestMarshalIndent(t *testing.T) {
	cases := []struct {
		name           string
		prefix, indent string
		want           string
	}{
		{"two-space", "", "  ", "{\n  \"x\": 1,\n  \"y\": \"a\"\n}"},
		{"empty", "", "", "{\n\"x\": 1,\n\"y\": \"a\"\n}"},
		{"tab-prefix", ">", "\t", "{\n>\t\"x\": 1,\n>\t\"y\": \"a\"\n>}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.MarshalIndent(point{X: 1, Y: "a"}, tc.prefix, tc.indent)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMarshalIndentNested(t *testing.T) {
	got, err := json.MarshalIndent(listOfPoints{}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	const want = "[\n  {\n    \"x\": 1,\n    \"y\": \"a\"\n  },\n  {\n    \"x\": 2,\n    \"y\": \"b\"\n  }\n]"
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// listOfPoints is a Marshaler that writes a JSON array of two points, to
// exercise nested indentation.
type listOfPoints struct{}

func (listOfPoints) EncodeJSON(w *json.Writer) error {
	if err := w.BeginArray(); err != nil {
		return err
	}
	first := point{X: 1, Y: "a"}
	if err := first.EncodeJSON(w); err != nil {
		return err
	}
	second := point{X: 2, Y: "b"}
	if err := second.EncodeJSON(w); err != nil {
		return err
	}
	return w.EndArray()
}

func TestUnmarshalTyped(t *testing.T) {
	var p point
	if err := json.Unmarshal([]byte(`{"x":5,"y":"b"}`), &p); err != nil {
		t.Fatal(err)
	}
	if p != (point{X: 5, Y: "b"}) {
		t.Fatalf("got %+v", p)
	}
}

func TestUnmarshalSyntaxError(t *testing.T) {
	var p point
	err := json.Unmarshal([]byte(`{"x":}`), &p)
	var se *json.SyntaxError
	if !errors.As(err, &se) {
		t.Fatalf("got %T (%v), want *SyntaxError", err, err)
	}
	if se.Offset != 6 {
		t.Fatalf("Offset = %d, want 6", se.Offset)
	}
}

func TestUnmarshalTypeError(t *testing.T) {
	var p point
	err := json.Unmarshal([]byte(`{"x":"no"}`), &p)
	var te *json.UnmarshalTypeError
	if !errors.As(err, &te) {
		t.Fatalf("got %T (%v), want *UnmarshalTypeError", err, err)
	}
	if te.Value != "string" || te.Type != "int64" {
		t.Fatalf("got Value=%q Type=%v", te.Value, te.Type)
	}
}

func TestUnmarshalNil(t *testing.T) {
	err := json.Unmarshal([]byte(`{}`), nil)
	var ie *json.InvalidUnmarshalError
	if !errors.As(err, &ie) {
		t.Fatalf("got %T (%v), want *InvalidUnmarshalError", err, err)
	}
}

func TestRawMessageRoundTrip(t *testing.T) {
	got, err := json.Marshal(json.RawMessage(`{"a":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"a":1}` {
		t.Fatalf("got %s", got)
	}

	var m json.RawMessage
	if err := json.Unmarshal([]byte(`[1, 2]`), &m); err != nil {
		t.Fatal(err)
	}
	if string(m) != `[1, 2]` {
		t.Fatalf("got %s", m)
	}
}

func TestRawMessageNilAndInvalid(t *testing.T) {
	got, err := json.Marshal(json.RawMessage(nil))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "null" {
		t.Fatalf("got %s", got)
	}
	if _, err := json.Marshal(json.RawMessage("")); err == nil {
		t.Fatal("expected an error for an empty RawMessage")
	}
}

func TestNumberRoundTrip(t *testing.T) {
	got, err := json.Marshal(json.Number("1.5e3"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "1.5e3" {
		t.Fatalf("got %s", got)
	}

	var n json.Number
	if err := json.Unmarshal([]byte(`123.45`), &n); err != nil {
		t.Fatal(err)
	}
	if n.String() != "123.45" {
		t.Fatalf("got %s", n)
	}
	f, err := n.Float64()
	if err != nil || f != 123.45 {
		t.Fatalf("Float64 = %v, %v", f, err)
	}
}

// TestNumberNullPreserved pins encoding/json's v1 rule for a top-level null
// decoded into a string-kinded value: null is a no-op, not an error, and the
// value is left unchanged. A literal of any other non-number kind still errors.
func TestNumberNullPreserved(t *testing.T) {
	n := json.Number("7.5")
	if err := json.Unmarshal([]byte("null"), &n); err != nil {
		t.Fatalf("Unmarshal(null) = %v, want nil", err)
	}
	if n.String() != "7.5" {
		t.Fatalf("Number = %q, want %q (unchanged by null)", n, "7.5")
	}

	var s json.Number
	err := json.Unmarshal([]byte(`"x"`), &s)
	if err == nil {
		t.Fatal("expected an error for a string literal decoded into Number")
	}
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("error = %T (%v), want *json.UnmarshalTypeError", err, err)
	}
}

func TestNumberInvalidLiteral(t *testing.T) {
	if _, err := json.Marshal(json.Number("abc")); err == nil {
		t.Fatal("expected an error for an invalid Number literal")
	}
}

// failingMarshaler is a Marshaler whose EncodeJSON returns a fixed error, used
// to exercise the facade's MarshalerError wrapping.
type failingMarshaler struct{ err error }

func (m failingMarshaler) EncodeJSON(*json.Writer) error { return m.err }

// TestMarshalWrapsMarshalerError pins that Marshal wraps an EncodeJSON error in
// a *json.MarshalerError that errors.As matches and Unwrap chains to.
func TestMarshalWrapsMarshalerError(t *testing.T) {
	sentinel := errors.New("boom")
	_, err := json.Marshal(failingMarshaler{err: sentinel})
	var me *json.MarshalerError
	if !errors.As(err, &me) {
		t.Fatalf("Marshal: got %T (%v), want *json.MarshalerError", err, err)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("Marshal: Unwrap chain does not reach the sentinel: %v", err)
	}
}

// TestMarshalIndentWrapsMarshalerError pins the same wrapping through
// MarshalIndent.
func TestMarshalIndentWrapsMarshalerError(t *testing.T) {
	sentinel := errors.New("boom")
	_, err := json.MarshalIndent(failingMarshaler{err: sentinel}, "", "  ")
	var me *json.MarshalerError
	if !errors.As(err, &me) {
		t.Fatalf("MarshalIndent: got %T (%v), want *json.MarshalerError", err, err)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("MarshalIndent: Unwrap chain does not reach the sentinel: %v", err)
	}
}

// TestEncoderEncodeWrapsMarshalerError pins the same wrapping through the
// streaming Encoder.
func TestEncoderEncodeWrapsMarshalerError(t *testing.T) {
	sentinel := errors.New("boom")
	var buf bytes.Buffer
	err := json.NewEncoder(&buf).Encode(failingMarshaler{err: sentinel})
	var me *json.MarshalerError
	if !errors.As(err, &me) {
		t.Fatalf("Encode: got %T (%v), want *json.MarshalerError", err, err)
	}
	if !errors.Is(err, sentinel) {
		t.Fatalf("Encode: Unwrap chain does not reach the sentinel: %v", err)
	}
}

// TestRawMessageInvalidWrappedOnce pins that an invalid RawMessage error is
// wrapped exactly once, with no duplicated "json: error calling" prefix.
func TestRawMessageInvalidWrappedOnce(t *testing.T) {
	_, err := json.Marshal(json.RawMessage(""))
	var me *json.MarshalerError
	if !errors.As(err, &me) {
		t.Fatalf("got %T (%v), want *json.MarshalerError", err, err)
	}
	if got, want := err.Error(), "json: error calling EncodeJSON: invalid JSON"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

// TestNumberInvalidWrappedOnce pins that an invalid Number error is wrapped
// exactly once, with no duplicated "json: error calling" prefix.
func TestNumberInvalidWrappedOnce(t *testing.T) {
	_, err := json.Marshal(json.Number("abc"))
	var me *json.MarshalerError
	if !errors.As(err, &me) {
		t.Fatalf("got %T (%v), want *json.MarshalerError", err, err)
	}
	if got, want := err.Error(), `json: error calling EncodeJSON: invalid number literal "abc"`; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}
