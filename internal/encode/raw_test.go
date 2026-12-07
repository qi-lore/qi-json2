package encode

// raw_test.go covers Writer.WriteRaw: the primitive that writes pre-encoded
// JSON bytes as a value, used by the facade's RawMessage and Number.

import (
	"errors"
	"testing"
)

// rawMarshaler writes a fixed raw value through WriteRaw.
type rawMarshaler struct{ raw []byte }

func (m rawMarshaler) EncodeJSON(w *Writer) error { return w.WriteRaw(m.raw) }

func TestWriteRawTopLevel(t *testing.T) {
	got, err := Marshal(rawMarshaler{raw: []byte(`{"a":1}`)})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"a":1}` {
		t.Fatalf("got %s", got)
	}
}

func TestWriteRawInArray(t *testing.T) {
	w := &Writer{}
	if err := w.BeginArray(); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteRaw([]byte(`1`)); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteRaw([]byte(`"x"`)); err != nil {
		t.Fatal(err)
	}
	if err := w.EndArray(); err != nil {
		t.Fatal(err)
	}
	if string(w.Bytes()) != `[1,"x"]` {
		t.Fatalf("got %s", w.Bytes())
	}
}

func TestWriteRawStickyError(t *testing.T) {
	w := &Writer{}
	if err := w.WriteNull(); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteRaw([]byte(`1`)); !errors.Is(err, errMultipleRoots) {
		t.Fatalf("got %v, want errMultipleRoots", err)
	}
}
