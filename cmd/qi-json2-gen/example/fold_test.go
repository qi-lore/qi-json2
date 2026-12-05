// fold_test.go is the runtime gate for the generated decoder's case-insensitive
// object-key fallback, using the Fold fixture built for it. It proves exact
// precedence, a folded match, first-declared-wins on a folded collision, the
// skip of an unknown key and a non-ASCII (Kelvin sign) match. It never imports
// encoding/json, reflect or unsafe (constitution V, VI); the differential
// comparison against encoding/json lives in the non-shipped bench/ module.
package example

import (
	"testing"

	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
)

// The compile-time interface checks: the generated Fold pointer type satisfies
// both compile-time-enforced interfaces.
var (
	_ encode.Marshaler   = (*Fold)(nil)
	_ decode.Unmarshaler = (*Fold)(nil)
)

// TestFoldCaseInsensitiveKey pins the fallback on every key shape.
func TestFoldCaseInsensitiveKey(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want Fold
	}{
		{"exact name", `{"id":1}`, Fold{ID: 1}},
		{"exact uppercase wins", `{"ID":9}`, Fold{Upper: 9}},
		{"folded", `{"Id":9}`, Fold{ID: 9}},
		{"folded mixed", `{"iD":9}`, Fold{ID: 9}},
		{"folded name", `{"NAME":"x"}`, Fold{Name: "x"}},
		{"kelvin sign folds to k", `{"\u212a":5}`, Fold{Kelvin: 5}},
		{"U+0130 does not fold to i", `{"\u0130":5}`, Fold{}},
		{"unknown key skipped", `{"unknown":[1,2],"Id":2}`, Fold{ID: 2}},
		{"exact beats folded", `{"ID":1,"Id":2}`, Fold{Upper: 1, ID: 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got Fold
			if err := got.DecodeJSON(decode.NewReader([]byte(tc.doc))); err != nil {
				t.Fatalf("decode %s: %v", tc.doc, err)
			}
			if got != tc.want {
				t.Fatalf("decode %s = %+v, want %+v", tc.doc, got, tc.want)
			}
		})
	}
}

// TestFoldRoundTrip encodes a populated Fold and decodes it back, pinning that
// the generated accessors satisfy both interfaces and agree on the wire form.
func TestFoldRoundTrip(t *testing.T) {
	in := Fold{ID: 1, Upper: 2, Name: "n", Kelvin: 3}
	data, err := encode.Marshal(&in)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var out Fold
	if err := decode.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out != in {
		t.Fatalf("round trip: got %+v, want %+v", out, in)
	}
}
