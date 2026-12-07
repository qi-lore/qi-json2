package bench

// native_test.go is the T013 gate for the new reflect-free encoder core
// (internal/encode): it benchmarks the new encoder against encoding/json and
// mailru/easyjson on the same inputs with allocations reported, and asserts the
// three codecs agree byte-for-byte. It lives in the nested bench module — the
// sole carve-out of constitution V — because the comparison needs encoding/json
// and easyjson, which the shipped module may not import.

import (
	"bytes"
	stdjson "encoding/json"
	"testing"

	easyjson "github.com/mailru/easyjson"

	"github.com/qi-lore/qi-json2/internal/encode"
)

// BenchmarkMarshalMessageNative encodes the representative message with the new
// reflect-free encoder and encodes it with both reference libraries for
// comparison.
func BenchmarkMarshalMessageNative(b *testing.B) {
	v := sampleMessage()
	runCodecs(b,
		func() error { _, err := stdjson.Marshal(&v); return err },
		func() error { _, err := easyjson.Marshal(&v); return err },
		func() error { _, err := encode.Marshal(&v); return err },
	)
}

// BenchmarkMarshalSmallNative encodes the small struct with the new reflect-free
// encoder and with both reference libraries.
func BenchmarkMarshalSmallNative(b *testing.B) {
	v := sampleSmall()
	runCodecs(b,
		func() error { _, err := stdjson.Marshal(&v); return err },
		func() error { _, err := easyjson.Marshal(&v); return err },
		func() error { _, err := encode.Marshal(&v); return err },
	)
}

// TestNativeCodecsAgree asserts that the new encoder, encoding/json and
// mailru/easyjson produce byte-identical output for every shared input, so a
// codec that silently diverges fails the gate instead of skewing the benchmark.
func TestNativeCodecsAgree(t *testing.T) {
	t.Run("message", func(t *testing.T) {
		v := sampleMessage()
		native, err := encode.Marshal(&v)
		if err != nil {
			t.Fatalf("qi-json2 native: %v", err)
		}
		std, err := stdjson.Marshal(&v)
		if err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		easy, err := easyjson.Marshal(&v)
		if err != nil {
			t.Fatalf("easyjson: %v", err)
		}
		assertAgree(t, native, std, easy)
	})
	t.Run("small", func(t *testing.T) {
		v := sampleSmall()
		native, err := encode.Marshal(&v)
		if err != nil {
			t.Fatalf("qi-json2 native: %v", err)
		}
		std, err := stdjson.Marshal(&v)
		if err != nil {
			t.Fatalf("encoding/json: %v", err)
		}
		easy, err := easyjson.Marshal(&v)
		if err != nil {
			t.Fatalf("easyjson: %v", err)
		}
		assertAgree(t, native, std, easy)
	})
}

// assertAgree fails when the new encoder's bytes differ from either reference.
func assertAgree(t *testing.T, native, std, easy []byte) {
	t.Helper()
	if !bytes.Equal(native, std) {
		t.Fatalf("native vs encoding/json:\n native=%s\n    std=%s", native, std)
	}
	if !bytes.Equal(native, easy) {
		t.Fatalf("native vs easyjson:\n native=%s\n   easy=%s", native, easy)
	}
}
