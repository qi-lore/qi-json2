package bench

// facade_test.go is the T017 gate for the public facade: it asserts that the
// typed entry points (Marshal, MarshalIndent, Unmarshal) and the streaming
// Encoder/Decoder agree with encoding/json on the same inputs, and that a
// round-trip through qi-json2 preserves the value. It lives in the nested bench
// module — the sole carve-out of constitution V — because the comparison needs
// encoding/json, which the shipped module may not import.

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"io"
	"reflect"
	"testing"

	qi "github.com/qi-lore/qi-json2"
)

// TestFacadeMarshalIndentAgree asserts that qi.MarshalIndent produces the same
// bytes as encoding/json's MarshalIndent for the shared inputs.
func TestFacadeMarshalIndentAgree(t *testing.T) {
	t.Run("message", func(t *testing.T) {
		v := sampleMessage()
		got, err := qi.MarshalIndent(&v, "", "  ")
		if err != nil {
			t.Fatalf("qi-json2: %v", err)
		}
		std, err := stdjson.MarshalIndent(&v, "", "  ")
		if err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		if !bytes.Equal(got, std) {
			t.Fatalf("qi vs std:\n qi=%s\nstd=%s", got, std)
		}
	})
	t.Run("small", func(t *testing.T) {
		v := sampleSmall()
		got, err := qi.MarshalIndent(&v, ">", "\t")
		if err != nil {
			t.Fatalf("qi-json2: %v", err)
		}
		std, err := stdjson.MarshalIndent(&v, ">", "\t")
		if err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		if !bytes.Equal(got, std) {
			t.Fatalf("qi vs std:\n qi=%s\nstd=%s", got, std)
		}
	})
}

// TestFacadeRoundTrip asserts that a value encoded by qi.Marshal decodes back to
// the same value with qi.Unmarshal.
func TestFacadeRoundTrip(t *testing.T) {
	t.Run("message", func(t *testing.T) {
		v := sampleMessage()
		data, err := qi.Marshal(&v)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var got Message
		if err := qi.Unmarshal(data, &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if !reflect.DeepEqual(got, v) {
			t.Fatalf("round-trip mismatch:\n got=%+v\nwant=%+v", got, v)
		}
	})
	t.Run("small", func(t *testing.T) {
		v := sampleSmall()
		data, err := qi.Marshal(&v)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var got Small
		if err := qi.Unmarshal(data, &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got != v {
			t.Fatalf("round-trip mismatch: got=%+v want=%+v", got, v)
		}
	})
}

// TestFacadeEncoderAgree asserts that the streaming Encoder writes the same
// bytes as encoding/json's Encoder for the same sequence of values, with and
// without indentation.
func TestFacadeEncoderAgree(t *testing.T) {
	values := []*Message{msgPtr(sampleMessage()), msgPtr(sampleMessage())}
	t.Run("plain", func(t *testing.T) {
		var got, std bytes.Buffer
		enc := qi.NewEncoder(&got)
		stdEnc := stdjson.NewEncoder(&std)
		for _, v := range values {
			if err := enc.Encode(v); err != nil {
				t.Fatalf("qi encode: %v", err)
			}
			if err := stdEnc.Encode(v); err != nil {
				t.Fatalf("std encode: %v", err)
			}
		}
		if got.String() != std.String() {
			t.Fatalf("qi vs std:\n qi=%q\nstd=%q", got.String(), std.String())
		}
	})
	t.Run("indent", func(t *testing.T) {
		var got, std bytes.Buffer
		enc := qi.NewEncoder(&got)
		enc.SetIndent("", "  ")
		stdEnc := stdjson.NewEncoder(&std)
		stdEnc.SetIndent("", "  ")
		for _, v := range values {
			if err := enc.Encode(v); err != nil {
				t.Fatalf("qi encode: %v", err)
			}
			if err := stdEnc.Encode(v); err != nil {
				t.Fatalf("std encode: %v", err)
			}
		}
		if got.String() != std.String() {
			t.Fatalf("qi vs std:\n qi=%q\nstd=%q", got.String(), std.String())
		}
	})
}

// TestFacadeDecoderAgree asserts that the streaming Decoder reads a sequence of
// values the same way encoding/json's Decoder does, including the trailing
// io.EOF.
func TestFacadeDecoderAgree(t *testing.T) {
	// A whitespace-separated stream of two objects, as encoding/json's Encoder
	// would write them.
	first, err := stdjson.Marshal(msgPtr(sampleMessage()))
	if err != nil {
		t.Fatalf("marshal first: %v", err)
	}
	second, err := stdjson.Marshal(msgPtr(sampleMessage()))
	if err != nil {
		t.Fatalf("marshal second: %v", err)
	}
	stream := append(append(append([]byte{}, first...), ' '), second...)

	dec := qi.NewDecoder(bytes.NewReader(stream))
	stdDec := stdjson.NewDecoder(bytes.NewReader(stream))
	for i := 0; i < 2; i++ {
		var got, std Message
		if err := dec.Decode(&got); err != nil {
			t.Fatalf("qi decode %d: %v", i, err)
		}
		if err := stdDec.Decode(&std); err != nil {
			t.Fatalf("std decode %d: %v", i, err)
		}
		if !reflect.DeepEqual(got, std) {
			t.Fatalf("decode %d mismatch:\n qi=%+v\nstd=%+v", i, got, std)
		}
	}
	var got Message
	if err := dec.Decode(&got); err != io.EOF {
		t.Fatalf("qi final Decode = %v, want io.EOF", err)
	}
}

// msgPtr returns a pointer to a copy of v, the receiver the native encoder and
// decoder methods are declared on.
func msgPtr(v Message) *Message { return &v }

// failingMarshaler implements both encoding/json's Marshaler and qi-json2's
// Marshaler, returning a fixed error from each, so the parity test can compare
// how the two libraries wrap a Marshaler's error.
type failingMarshaler struct{ err error }

func (m failingMarshaler) MarshalJSON() ([]byte, error) { return nil, m.err }
func (m failingMarshaler) EncodeJSON(*qi.Writer) error  { return m.err }

// TestFacadeMarshalerErrorParity asserts that both encoding/json and qi-json2
// wrap a Marshaler's error in their own MarshalerError type, so errors.As
// matches and Unwrap chains to the original error. The Go type name in the
// message cannot be compared without reflection, so only the type identity is
// checked.
func TestFacadeMarshalerErrorParity(t *testing.T) {
	sentinel := errors.New("boom")
	m := failingMarshaler{err: sentinel}

	_, qiErr := qi.Marshal(m)
	var qiME *qi.MarshalerError
	if !errors.As(qiErr, &qiME) {
		t.Fatalf("qi-json2: got %T (%v), want *qi.MarshalerError", qiErr, qiErr)
	}
	if !errors.Is(qiErr, sentinel) {
		t.Fatalf("qi-json2: Unwrap chain does not reach the sentinel: %v", qiErr)
	}

	_, stdErr := stdjson.Marshal(m)
	var stdME *stdjson.MarshalerError
	if !errors.As(stdErr, &stdME) {
		t.Fatalf("encoding/json: got %T (%v), want *stdjson.MarshalerError", stdErr, stdErr)
	}
	if !errors.Is(stdErr, sentinel) {
		t.Fatalf("encoding/json: Unwrap chain does not reach the sentinel: %v", stdErr)
	}
}
