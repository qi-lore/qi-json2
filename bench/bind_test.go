package bench

// bind_test.go is the T015 gate for the struct binding helper layer
// (internal/bind): it benchmarks the bind-based codecs of the model types
// against encoding/json and mailru/easyjson on the same inputs with allocations
// reported, and asserts the three codecs agree — byte-identical output on encode
// and identical values on decode. It lives in the nested bench module, the sole
// carve-out of constitution V.

import (
	"bytes"
	stdjson "encoding/json"
	"reflect"
	"testing"

	easyjson "github.com/mailru/easyjson"

	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
)

// BenchmarkMarshalMessageBind encodes the representative message with the
// internal/bind-based codec and with both reference libraries for comparison.
func BenchmarkMarshalMessageBind(b *testing.B) {
	v := sampleMessage()
	bv := (*bindMessage)(&v)
	runCodecs(b,
		func() error { _, err := stdjson.Marshal(&v); return err },
		func() error { _, err := easyjson.Marshal(&v); return err },
		func() error { _, err := encode.Marshal(bv); return err },
	)
}

// BenchmarkMarshalSmallBind encodes the small struct with the internal/bind-based
// codec and with both reference libraries.
func BenchmarkMarshalSmallBind(b *testing.B) {
	v := sampleSmall()
	sv := (*bindSmall)(&v)
	runCodecs(b,
		func() error { _, err := stdjson.Marshal(&v); return err },
		func() error { _, err := easyjson.Marshal(&v); return err },
		func() error { _, err := encode.Marshal(sv); return err },
	)
}

// BenchmarkUnmarshalMessageBind decodes the representative message with the
// internal/bind-based codec and with both reference libraries.
func BenchmarkUnmarshalMessageBind(b *testing.B) {
	data, err := stdjson.Marshal(sampleMessage())
	if err != nil {
		b.Fatal(err)
	}
	runCodecs(b,
		func() error { var v Message; return stdjson.Unmarshal(data, &v) },
		func() error { var v Message; return easyjson.Unmarshal(data, &v) },
		func() error { var v Message; return decode.Unmarshal(data, (*bindMessage)(&v)) },
	)
}

// BenchmarkUnmarshalSmallBind decodes the small struct with the
// internal/bind-based codec and with both reference libraries.
func BenchmarkUnmarshalSmallBind(b *testing.B) {
	data, err := stdjson.Marshal(sampleSmall())
	if err != nil {
		b.Fatal(err)
	}
	runCodecs(b,
		func() error { var v Small; return stdjson.Unmarshal(data, &v) },
		func() error { var v Small; return easyjson.Unmarshal(data, &v) },
		func() error { var v Small; return decode.Unmarshal(data, (*bindSmall)(&v)) },
	)
}

// TestBindCodecsAgree asserts that the internal/bind-based codec, encoding/json
// and mailru/easyjson agree for every shared input: byte-identical output on
// encode and identical values on decode.
func TestBindCodecsAgree(t *testing.T) {
	t.Run("message/encode", func(t *testing.T) {
		v := sampleMessage()
		got, err := encode.Marshal((*bindMessage)(&v))
		if err != nil {
			t.Fatalf("bind: %v", err)
		}
		std, err := stdjson.Marshal(&v)
		if err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		easy, err := easyjson.Marshal(&v)
		if err != nil {
			t.Fatalf("easyjson: %v", err)
		}
		assertBindBytesAgree(t, got, std, easy)
	})
	t.Run("small/encode", func(t *testing.T) {
		v := sampleSmall()
		got, err := encode.Marshal((*bindSmall)(&v))
		if err != nil {
			t.Fatalf("bind: %v", err)
		}
		std, err := stdjson.Marshal(&v)
		if err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		easy, err := easyjson.Marshal(&v)
		if err != nil {
			t.Fatalf("easyjson: %v", err)
		}
		assertBindBytesAgree(t, got, std, easy)
	})
	t.Run("message/decode", func(t *testing.T) {
		data, err := stdjson.Marshal(sampleMessage())
		if err != nil {
			t.Fatalf("marshal sample: %v", err)
		}
		var std, easy, got Message
		if err := stdjson.Unmarshal(data, &std); err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		if err := easyjson.Unmarshal(data, &easy); err != nil {
			t.Fatalf("easyjson: %v", err)
		}
		if err := decode.Unmarshal(data, (*bindMessage)(&got)); err != nil {
			t.Fatalf("bind: %v", err)
		}
		assertBindValuesAgree(t, got, std, easy)
	})
	t.Run("small/decode", func(t *testing.T) {
		data, err := stdjson.Marshal(sampleSmall())
		if err != nil {
			t.Fatalf("marshal sample: %v", err)
		}
		var std, easy, got Small
		if err := stdjson.Unmarshal(data, &std); err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		if err := easyjson.Unmarshal(data, &easy); err != nil {
			t.Fatalf("easyjson: %v", err)
		}
		if err := decode.Unmarshal(data, (*bindSmall)(&got)); err != nil {
			t.Fatalf("bind: %v", err)
		}
		assertBindValuesAgree(t, got, std, easy)
	})
}

// assertBindBytesAgree fails when the bind codec's bytes differ from either
// reference.
func assertBindBytesAgree(t *testing.T, got, std, easy []byte) {
	t.Helper()
	if !bytes.Equal(got, std) {
		t.Fatalf("bind vs encoding/json:\n bind=%s\n  std=%s", got, std)
	}
	if !bytes.Equal(got, easy) {
		t.Fatalf("bind vs easyjson:\n bind=%s\n easy=%s", got, easy)
	}
}

// assertBindValuesAgree fails when the bind codec's decoded value differs from
// either reference.
func assertBindValuesAgree(t *testing.T, got, std, easy any) {
	t.Helper()
	if !reflect.DeepEqual(got, std) {
		t.Fatalf("bind vs encoding/json:\n bind=%+v\n  std=%+v", got, std)
	}
	if !reflect.DeepEqual(got, easy) {
		t.Fatalf("bind vs easyjson:\n bind=%+v\n easy=%+v", got, easy)
	}
}
