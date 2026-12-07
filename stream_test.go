package json_test

// stream_test.go exercises the streaming Encoder and Decoder through the public
// facade: newline-terminated values, SetIndent, sequential Decode and the error
// mapping. It never imports encoding/json (constitution V).

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	json "github.com/qi-lore/qi-json2"
)

func TestEncoderStreaming(t *testing.T) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	if err := enc.Encode(point{X: 1, Y: "a"}); err != nil {
		t.Fatal(err)
	}
	if err := enc.Encode(point{X: 2, Y: "b"}); err != nil {
		t.Fatal(err)
	}
	const want = "{\"x\":1,\"y\":\"a\"}\n{\"x\":2,\"y\":\"b\"}\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func TestEncoderSetIndent(t *testing.T) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(point{X: 1, Y: "a"}); err != nil {
		t.Fatal(err)
	}
	const want = "{\n  \"x\": 1,\n  \"y\": \"a\"\n}\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func TestDecoderStreaming(t *testing.T) {
	dec := json.NewDecoder(strings.NewReader(`{"x":1,"y":"a"} {"x":2,"y":"b"}`))
	var first, second point
	if err := dec.Decode(&first); err != nil {
		t.Fatal(err)
	}
	if err := dec.Decode(&second); err != nil {
		t.Fatal(err)
	}
	if first != (point{X: 1, Y: "a"}) || second != (point{X: 2, Y: "b"}) {
		t.Fatalf("got %+v, %+v", first, second)
	}
	if err := dec.Decode(&first); !errors.Is(err, io.EOF) {
		t.Fatalf("third Decode = %v, want io.EOF", err)
	}
}

func TestDecoderEOFOnEmpty(t *testing.T) {
	dec := json.NewDecoder(strings.NewReader("   "))
	var p point
	if err := dec.Decode(&p); !errors.Is(err, io.EOF) {
		t.Fatalf("got %v, want io.EOF", err)
	}
}

func TestDecoderSyntaxError(t *testing.T) {
	dec := json.NewDecoder(strings.NewReader(`{"x":}`))
	var p point
	err := dec.Decode(&p)
	var se *json.SyntaxError
	if !errors.As(err, &se) {
		t.Fatalf("got %T (%v), want *SyntaxError", err, err)
	}
}

func TestDecoderTypeError(t *testing.T) {
	dec := json.NewDecoder(strings.NewReader(`{"x":"no"}`))
	var p point
	err := dec.Decode(&p)
	var te *json.UnmarshalTypeError
	if !errors.As(err, &te) {
		t.Fatalf("got %T (%v), want *UnmarshalTypeError", err, err)
	}
}

func TestDecoderNil(t *testing.T) {
	dec := json.NewDecoder(strings.NewReader(`{}`))
	err := dec.Decode(nil)
	var ie *json.InvalidUnmarshalError
	if !errors.As(err, &ie) {
		t.Fatalf("got %T (%v), want *InvalidUnmarshalError", err, err)
	}
}

// chunkReader returns its data one byte at a time, so the Decoder must refill
// across value boundaries.
type chunkReader struct {
	data []byte
}

func (r *chunkReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	p[0] = r.data[0]
	r.data = r.data[1:]
	return 1, nil
}

func TestDecoderRefills(t *testing.T) {
	dec := json.NewDecoder(&chunkReader{data: []byte(`{"x":7,"y":"z"}`)})
	var p point
	if err := dec.Decode(&p); err != nil {
		t.Fatal(err)
	}
	if p != (point{X: 7, Y: "z"}) {
		t.Fatalf("got %+v", p)
	}
}
