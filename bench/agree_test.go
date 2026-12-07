package bench

// agree_test.go is the harness parity gate: it asserts that qi-json2,
// encoding/json and mailru/easyjson produce byte-identical output for every
// shared input. If a codec ever diverged, the comparative numbers would not be
// comparable, so this fails loudly instead of skewing the benchmark.

import (
	"bytes"
	stdjson "encoding/json"
	"testing"

	easyjson "github.com/mailru/easyjson"

	qi "github.com/qi-lore/qi-json2"
)

// TestCodecsAgree encodes each shared input with all three codecs and asserts
// the encoded bytes are identical. The qi-json2 entry point takes the typed
// Marshaler interface, so each case passes the pointer whose EncodeJSON method
// the native encoder supplies; encoding/json and easyjson encode the same
// pointer their own way.
func TestCodecsAgree(t *testing.T) {
	t.Run("message", func(t *testing.T) {
		v := sampleMessage()
		assertCodecsAgree(t, &v)
	})
	t.Run("small", func(t *testing.T) {
		v := sampleSmall()
		assertCodecsAgree(t, &v)
	})
}

// assertCodecsAgree encodes v with all three codecs and fails when the bytes
// differ. v must satisfy qi.Marshaler (its EncodeJSON method) and
// easyjson.Marshaler, which the model types do.
func assertCodecsAgree(t *testing.T, v qi.Marshaler) {
	t.Helper()
	got, err := qi.Marshal(v)
	if err != nil {
		t.Fatalf("qi-json2: %v", err)
	}
	std, err := stdjson.Marshal(v)
	if err != nil {
		t.Fatalf("encoding/json: %v", err)
	}
	if !bytes.Equal(got, std) {
		t.Fatalf("qi-json2 vs encoding/json:\n qi=%s\nstd=%s", got, std)
	}
	ej, err := easyjson.Marshal(v.(easyjson.Marshaler))
	if err != nil {
		t.Fatalf("easyjson: %v", err)
	}
	if !bytes.Equal(got, ej) {
		t.Fatalf("qi-json2 vs easyjson:\n qi=%s\nej=%s", got, ej)
	}
}
