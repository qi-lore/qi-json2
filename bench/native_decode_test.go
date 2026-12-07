package bench

// native_decode_test.go is the T014 gate for the new reflect-free decoder core
// (internal/decode): it benchmarks the new decoder against encoding/json and
// mailru/easyjson on the same inputs with allocations reported, and asserts the
// three codecs decode to identical values. It lives in the nested bench module —
// the sole carve-out of constitution V — because the comparison needs
// encoding/json and easyjson, which the shipped module may not import.

import (
	stdjson "encoding/json"
	"reflect"
	"testing"

	easyjson "github.com/mailru/easyjson"

	"github.com/qi-lore/qi-json2/internal/decode"
)

// BenchmarkUnmarshalMessageNative decodes the representative message with the
// new reflect-free decoder and with both reference libraries for comparison.
func BenchmarkUnmarshalMessageNative(b *testing.B) {
	data, err := stdjson.Marshal(sampleMessage())
	if err != nil {
		b.Fatal(err)
	}
	runCodecs(b,
		func() error { var v Message; return stdjson.Unmarshal(data, &v) },
		func() error { var v Message; return easyjson.Unmarshal(data, &v) },
		func() error { var v Message; return decode.Unmarshal(data, &v) },
	)
}

// BenchmarkUnmarshalSmallNative decodes the small struct with the new
// reflect-free decoder and with both reference libraries.
func BenchmarkUnmarshalSmallNative(b *testing.B) {
	data, err := stdjson.Marshal(sampleSmall())
	if err != nil {
		b.Fatal(err)
	}
	runCodecs(b,
		func() error { var v Small; return stdjson.Unmarshal(data, &v) },
		func() error { var v Small; return easyjson.Unmarshal(data, &v) },
		func() error { var v Small; return decode.Unmarshal(data, &v) },
	)
}

// TestNativeDecodeAgree asserts that the new decoder, encoding/json and
// mailru/easyjson decode the shared inputs to identical values, so a codec that
// silently diverges fails the gate instead of skewing the benchmark.
func TestNativeDecodeAgree(t *testing.T) {
	t.Run("message", func(t *testing.T) {
		data, err := stdjson.Marshal(sampleMessage())
		if err != nil {
			t.Fatalf("marshal sample: %v", err)
		}
		var std, easy, qi Message
		if err := stdjson.Unmarshal(data, &std); err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		if err := easyjson.Unmarshal(data, &easy); err != nil {
			t.Fatalf("easyjson: %v", err)
		}
		if err := decode.Unmarshal(data, &qi); err != nil {
			t.Fatalf("qi-json2 native: %v", err)
		}
		assertDecodeAgree(t, qi, std, easy)
	})
	t.Run("small", func(t *testing.T) {
		data, err := stdjson.Marshal(sampleSmall())
		if err != nil {
			t.Fatalf("marshal sample: %v", err)
		}
		var std, easy, qi Small
		if err := stdjson.Unmarshal(data, &std); err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		if err := easyjson.Unmarshal(data, &easy); err != nil {
			t.Fatalf("easyjson: %v", err)
		}
		if err := decode.Unmarshal(data, &qi); err != nil {
			t.Fatalf("qi-json2 native: %v", err)
		}
		assertDecodeAgree(t, qi, std, easy)
	})
}

// assertDecodeAgree fails when the new decoder's value differs from either
// reference.
func assertDecodeAgree(t *testing.T, qi, std, easy any) {
	t.Helper()
	if !reflect.DeepEqual(qi, std) {
		t.Fatalf("native vs encoding/json:\n native=%+v\n    std=%+v", qi, std)
	}
	if !reflect.DeepEqual(qi, easy) {
		t.Fatalf("native vs easyjson:\n native=%+v\n   easy=%+v", qi, easy)
	}
}
