package encode

// marshal_test.go is the white-box unit test of the Marshaler interface and the
// Marshal entry point. It asserts literal output bytes and never imports
// encoding/json (constitution V).

import (
	"errors"
	"strings"
	"testing"
)

// testPoint is a hand-written Marshaler, the shape the build-time generator
// (T016) will emit: it writes an object with the Writer's native-type methods.
type testPoint struct {
	X, Y int
}

// EncodeJSON implements Marshaler.
func (p *testPoint) EncodeJSON(w *Writer) error {
	if err := w.BeginObject(); err != nil {
		return err
	}
	if err := w.Key("x"); err != nil {
		return err
	}
	if err := w.WriteInt(int64(p.X)); err != nil {
		return err
	}
	if err := w.Key("y"); err != nil {
		return err
	}
	if err := w.WriteInt(int64(p.Y)); err != nil {
		return err
	}
	return w.EndObject()
}

// The compile-time interface check: testPoint is a Marshaler.
var _ Marshaler = (*testPoint)(nil)

// errTest is returned by testPoint's Marshaler to exercise the error path.
var errTest = errors.New("boom")

// failingMarshaler always fails.
type failingMarshaler struct{}

func (failingMarshaler) EncodeJSON(*Writer) error { return errTest }

// emptyMarshaler writes nothing.
type emptyMarshaler struct{}

func (emptyMarshaler) EncodeJSON(*Writer) error { return nil }

// htmlMarshaler writes a string that must be HTML-escaped by Marshal.
type htmlMarshaler struct{ s string }

func (h htmlMarshaler) EncodeJSON(w *Writer) error { return w.WriteString(h.s) }

// TestMarshal pins the Marshal entry point: a Marshaler's output is returned as
// a fresh slice.
func TestMarshal(t *testing.T) {
	got, err := Marshal(&testPoint{X: 1, Y: 2})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if want := `{"x":1,"y":2}`; string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// TestMarshalHTML pins that Marshal HTML-escapes strings, matching
// encoding/json's Marshal default.
func TestMarshalHTML(t *testing.T) {
	got, err := Marshal(htmlMarshaler{s: "<a> & <b>"})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if want := `"\u003ca\u003e \u0026 \u003cb\u003e"`; string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// TestMarshalFreshCopy pins that the returned slice does not alias the pooled
// buffer: mutating one result must not corrupt a later one.
func TestMarshalFreshCopy(t *testing.T) {
	first, err := Marshal(&testPoint{X: 1, Y: 2})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	for i := range first {
		first[i] = 'X'
	}
	second, err := Marshal(&testPoint{X: 1, Y: 2})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if want := `{"x":1,"y":2}`; string(second) != want {
		t.Fatalf("second Marshal got %s, want %s", second, want)
	}
}

// TestMarshalNil pins that a nil Marshaler is reported rather than panicking.
func TestMarshalNil(t *testing.T) {
	if _, err := Marshal(nil); err == nil {
		t.Fatal("Marshal(nil): want an error, got nil")
	}
}

// TestMarshalMarshalerError pins that an error from EncodeJSON is propagated.
func TestMarshalMarshalerError(t *testing.T) {
	if _, err := Marshal(failingMarshaler{}); !errors.Is(err, errTest) {
		t.Fatalf("Marshal: got %v, want %v", err, errTest)
	}
}

// TestMarshalWrapsEncodeError pins that an error returned by EncodeJSON is
// wrapped in a *MarshalerError that errors.As matches and Unwrap chains to,
// matching encoding/json's behaviour.
func TestMarshalWrapsEncodeError(t *testing.T) {
	_, err := Marshal(failingMarshaler{})
	var me *MarshalerError
	if !errors.As(err, &me) {
		t.Fatalf("Marshal: got %T (%v), want *MarshalerError", err, err)
	}
	if me.Type != "" {
		t.Fatalf("Type = %v, want empty", me.Type)
	}
	if got := me.Unwrap(); got != errTest {
		t.Fatalf("Unwrap = %v, want %v", got, errTest)
	}
	if !errors.Is(err, errTest) {
		t.Fatalf("errors.Is: %v does not reach %v", err, errTest)
	}
}

// nestedErrorMarshaler returns a fixed error from EncodeJSON.
type nestedErrorMarshaler struct{ err error }

func (m nestedErrorMarshaler) EncodeJSON(*Writer) error { return m.err }

// TestMarshalNoDoubleWrap pins that a *MarshalerError returned by EncodeJSON is
// passed through unchanged rather than wrapped a second time.
func TestMarshalNoDoubleWrap(t *testing.T) {
	inner := &MarshalerError{Err: errTest}
	_, err := Marshal(nestedErrorMarshaler{err: inner})
	var me *MarshalerError
	if !errors.As(err, &me) {
		t.Fatalf("Marshal: got %T (%v), want *MarshalerError", err, err)
	}
	if me != inner {
		t.Fatalf("Marshal re-wrapped: got %p, want %p", me, inner)
	}
}

// TestMarshalCoreErrorsNotWrapped pins that the core errors — a nil Marshaler,
// an incomplete write and a sticky Writer error — are not wrapped as a
// *MarshalerError; they are not errors the Marshaler returned.
func TestMarshalCoreErrorsNotWrapped(t *testing.T) {
	cases := []struct {
		name string
		v    Marshaler
	}{
		{"nil", nil},
		{"incomplete", emptyMarshaler{}},
		{"sticky", misuseMarshaler{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Marshal(tc.v)
			if err == nil {
				t.Fatal("want an error, got nil")
			}
			var me *MarshalerError
			if errors.As(err, &me) {
				t.Fatalf("got *MarshalerError (%v), want a core error", err)
			}
		})
	}
}

// TestMarshalerErrorMessage pins the rendered message with and without a Type.
func TestMarshalerErrorMessage(t *testing.T) {
	if got, want := (&MarshalerError{Err: errTest}).Error(), "json: error calling EncodeJSON: boom"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if got, want := (&MarshalerError{Type: "json.RawMessage", Err: errTest}).Error(), "json: error calling EncodeJSON for type json.RawMessage: boom"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

// TestMarshalIncomplete pins that a Marshaler that writes no value is reported.
func TestMarshalIncomplete(t *testing.T) {
	if _, err := Marshal(emptyMarshaler{}); err == nil {
		t.Fatal("Marshal(empty): want an error, got nil")
	}
}

// misuseMarshaler sets a Writer error and returns nil, so a test can check that
// Marshal surfaces the sticky error itself.
type misuseMarshaler struct{}

func (misuseMarshaler) EncodeJSON(w *Writer) error {
	// Key outside an object sets the Writer's sticky error.
	_ = w.Key("a")
	return nil
}

// TestMarshalStickyError pins that a Writer error set by the Marshaler is
// returned even when the Marshaler itself returns nil.
func TestMarshalStickyError(t *testing.T) {
	if _, err := Marshal(misuseMarshaler{}); err == nil {
		t.Fatal("Marshal(misuse): want an error, got nil")
	}
}

// TestMarshalLargeDocument pins that a document larger than the pool's retention
// cap is still encoded and that the pool recovers for the next call.
func TestMarshalLargeDocument(t *testing.T) {
	huge := strings.Repeat("x", 100*1024)
	got, err := Marshal(htmlMarshaler{s: huge})
	if err != nil {
		t.Fatalf("Marshal large: %v", err)
	}
	if want := `"` + huge + `"`; string(got) != want {
		t.Fatalf("large document: got %d bytes, want %d", len(got), len(want))
	}
	// The oversized buffer was dropped from the pool; a normal Marshal still
	// works.
	got2, err := Marshal(&testPoint{X: 1, Y: 2})
	if err != nil {
		t.Fatalf("Marshal after large: %v", err)
	}
	if want := `{"x":1,"y":2}`; string(got2) != want {
		t.Fatalf("got %s, want %s", got2, want)
	}
}
