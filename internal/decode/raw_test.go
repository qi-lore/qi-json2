package decode

// raw_test.go covers Reader.ReadRaw: the primitive that returns the raw bytes of
// the next JSON value, used by the facade's RawMessage and Number.

import "testing"

func TestReadRawTopLevel(t *testing.T) {
	r := NewReader([]byte(` {"a": [1, 2]} `))
	got, err := r.ReadRaw()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"a": [1, 2]}` {
		t.Fatalf("got %q", got)
	}
	if err := r.finish(); err != nil {
		t.Fatalf("finish: %v", err)
	}
}

func TestReadRawInArray(t *testing.T) {
	r := NewReader([]byte(`[1, "x"]`))
	if err := r.BeginArray(); err != nil {
		t.Fatal(err)
	}
	first, err := r.ReadRaw()
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != `1` {
		t.Fatalf("first = %q", first)
	}
	second, err := r.ReadRaw()
	if err != nil {
		t.Fatal(err)
	}
	if string(second) != `"x"` {
		t.Fatalf("second = %q", second)
	}
	if err := r.EndArray(); err != nil {
		t.Fatal(err)
	}
}

func TestReadRawSyntaxError(t *testing.T) {
	r := NewReader([]byte(`{`))
	if _, err := r.ReadRaw(); err == nil {
		t.Fatal("expected a syntax error")
	}
}

func TestReaderOffset(t *testing.T) {
	r := NewReader([]byte(` 12 `))
	if r.Offset() != 0 {
		t.Fatalf("initial offset = %d, want 0", r.Offset())
	}
	if _, err := r.ReadInt(); err != nil {
		t.Fatal(err)
	}
	if r.Offset() != 3 {
		t.Fatalf("offset after value = %d, want 3", r.Offset())
	}
}
