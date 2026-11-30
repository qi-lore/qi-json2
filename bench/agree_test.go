// agree_test.go is the harness parity gate: it asserts that qi-json2,
// encoding/json and mailru/easyjson produce byte-identical output for every
// shared input. If a codec ever diverged, the comparative numbers would not be
// comparable, so this fails loudly instead of skewing the benchmark.
package bench

import (
	"bytes"
	stdjson "encoding/json"
	"testing"

	easyjson "github.com/mailru/easyjson"

	qi "github.com/qi-lore/qi-json2"
)

// TestCodecsAgree encodes each shared input with all three codecs and asserts
// the encoded bytes are identical.
func TestCodecsAgree(t *testing.T) {
	cases := []struct {
		name string
		v    any
	}{
		{"message", sampleMessage()},
		{"small", sampleSmall()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := qi.Marshal(tc.v)
			if err != nil {
				t.Fatalf("qi-json2: %v", err)
			}
			std, err := stdjson.Marshal(tc.v)
			if err != nil {
				t.Fatalf("encoding/json: %v", err)
			}
			if !bytes.Equal(got, std) {
				t.Fatalf("qi-json2 vs encoding/json:\n qi=%s\nstd=%s", got, std)
			}
			ej, err := easyjson.Marshal(tc.v.(easyjson.Marshaler))
			if err != nil {
				t.Fatalf("easyjson: %v", err)
			}
			if !bytes.Equal(got, ej) {
				t.Fatalf("qi-json2 vs easyjson:\n qi=%s\nej=%s", got, ej)
			}
		})
	}
}
