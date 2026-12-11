package consumer

// compat_test.go round-trips Model through the public facade. It compiles only
// if the generated accessors import the public package, because this module
// cannot see github.com/qi-lore/qi-json2/internal.

import (
	"slices"
	"testing"

	json "github.com/qi-lore/qi-json2"
)

// The compile-time interface checks: the generated pointer types satisfy the
// public interfaces.
var (
	_ json.Marshaler   = (*Model)(nil)
	_ json.Unmarshaler = (*Model)(nil)
	_ json.Marshaler   = (*Item)(nil)
	_ json.Unmarshaler = (*Item)(nil)
)

// TestRoundTrip encodes a fully populated Model through json.Marshal and decodes
// it back through json.Unmarshal, asserting the recovered value.
func TestRoundTrip(t *testing.T) {
	in := Model{
		ID:     5,
		Name:   "Ada <&> Lovelace",
		Active: true,
		Score:  9.75,
		Count:  42,
		Ratio:  1.5,
		Tags:   []string{"a", "b"},
		Flags:  []bool{true, false},
		IDs:    []int64{-1, 2},
		Counts: []uint64{3, 4},
		Scores: []float64{0.5, 2.5},
		Items:  []Item{{SKU: "A-1", Qty: 2, Price: 1.5}},
		Note:   "n < & >",
	}
	data, err := json.Marshal(&in)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var out Model
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !modelsEqual(in, out) {
		t.Fatalf("round trip:\n got %+v\nwant %+v", out, in)
	}
}

// TestTopLevelNull pins encoding/json's top-level null rule through the public
// facade from an external module: decoding null into a generated struct is a
// no-op, so the generated guard must not depend on module-internal helpers.
func TestTopLevelNull(t *testing.T) {
	in := Model{
		ID:     5,
		Name:   "kept",
		Active: true,
		Score:  1.5,
		Count:  42,
		Ratio:  1.5,
		Tags:   []string{"a"},
		Flags:  []bool{true},
		IDs:    []int64{-1},
		Counts: []uint64{3},
		Scores: []float64{0.5},
		Items:  []Item{{SKU: "A", Qty: 2, Price: 1.5}},
		Note:   "n",
	}
	got := in
	if err := json.Unmarshal([]byte("null"), &got); err != nil {
		t.Fatalf("Unmarshal(null) = %v, want nil", err)
	}
	if !modelsEqual(got, in) {
		t.Fatalf("top-level null mutated Model:\n got %+v\nwant %+v", got, in)
	}
}

// modelsEqual reports whether two Models carry the same values.
func modelsEqual(a, b Model) bool {
	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Active == b.Active &&
		a.Score == b.Score &&
		a.Count == b.Count &&
		a.Ratio == b.Ratio &&
		slices.Equal(a.Tags, b.Tags) &&
		slices.Equal(a.Flags, b.Flags) &&
		slices.Equal(a.IDs, b.IDs) &&
		slices.Equal(a.Counts, b.Counts) &&
		slices.Equal(a.Scores, b.Scores) &&
		slices.Equal(a.Items, b.Items) &&
		a.Note == b.Note
}
