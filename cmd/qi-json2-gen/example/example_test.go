package example

// example_test.go is the end-to-end gate for the build-time generator: it proves
// the committed generated accessors compile, satisfy the compile-time-enforced
// interfaces, and round-trip. It never imports encoding/json (constitution V).

import (
	"slices"
	"testing"

	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
)

// The compile-time interface checks: the generated pointer types satisfy both
// compile-time-enforced interfaces.
var (
	_ encode.Marshaler   = (*Model)(nil)
	_ decode.Unmarshaler = (*Model)(nil)
	_ encode.Marshaler   = (*Item)(nil)
	_ decode.Unmarshaler = (*Item)(nil)
)

// modelsEqual reports whether two Models carry the same values.
func modelsEqual(a, b Model) bool {
	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Active == b.Active &&
		a.Score == b.Score &&
		slices.Equal(a.Tags, b.Tags) &&
		slices.Equal(a.Items, b.Items) &&
		a.Note == b.Note
}

// TestModelRoundTrip encodes a fully populated Model and decodes it back,
// asserting both the exact wire bytes (HTML escaping on, as Marshal configures
// it) and the recovered value.
func TestModelRoundTrip(t *testing.T) {
	in := Model{
		ID:     5,
		Name:   "Ada <&> Lovelace",
		Active: true,
		Score:  9.75,
		Tags:   []string{"a", "b"},
		Items:  []Item{{SKU: "A-1", Qty: 2, Price: 1.5}},
		Note:   "n < & >",
	}
	data, err := encode.Marshal(&in)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	want := `{"id":5,"name":"Ada \u003c\u0026\u003e Lovelace","active":true,"score":9.75,"tags":["a","b"],"items":[{"sku":"A-1","qty":2,"price":1.5}],"note":"n \u003c \u0026 \u003e"}`
	if string(data) != want {
		t.Fatalf("encode:\n got %s\nwant %s", data, want)
	}

	var out Model
	if err := decode.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !modelsEqual(in, out) {
		t.Fatalf("round trip:\n got %+v\nwant %+v", out, in)
	}
}

// TestModelEncodeNilSlices pins that nil Tags and Items encode as JSON null and
// an empty Note (the ,omitempty path) is omitted.
func TestModelEncodeNilSlices(t *testing.T) {
	data, err := encode.Marshal(&Model{ID: 1})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	want := `{"id":1,"name":"","active":false,"score":0,"tags":null,"items":null}`
	if string(data) != want {
		t.Fatalf("got %s, want %s", data, want)
	}
}

// TestModelDecodeNullSlices pins that a JSON null for a slice member resets a
// pre-populated destination to nil.
func TestModelDecodeNullSlices(t *testing.T) {
	m := Model{Tags: []string{"x"}, Items: []Item{{SKU: "y"}}}
	if err := m.DecodeJSON(decode.NewReader([]byte(`{"tags":null,"items":null}`))); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m.Tags != nil {
		t.Fatalf("Tags = %#v, want nil", m.Tags)
	}
	if m.Items != nil {
		t.Fatalf("Items = %#v, want nil", m.Items)
	}
}

// TestModelDecodeCaseInsensitiveKey pins encoding/json v1's case-insensitive
// object-key fallback in the generated decoder: a key that differs from a field's
// JSON name only in letter case still populates the field.
func TestModelDecodeCaseInsensitiveKey(t *testing.T) {
	var m Model
	doc := `{"ID":7,"NAME":"Ada","ACTIVE":true,"SCORE":1.5,"TAGS":["x"],"ITEMS":[{"SKU":"A","QTY":2,"PRICE":1}],"NOTE":"n"}`
	if err := m.DecodeJSON(decode.NewReader([]byte(doc))); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := Model{
		ID:     7,
		Name:   "Ada",
		Active: true,
		Score:  1.5,
		Tags:   []string{"x"},
		Items:  []Item{{SKU: "A", Qty: 2, Price: 1}},
		Note:   "n",
	}
	if !modelsEqual(m, want) {
		t.Fatalf("folded-key decode:\n got %+v\nwant %+v", m, want)
	}
}

// TestDecodeTopLevelNull pins encoding/json's top-level null rule: a null
// document is a no-op that leaves a pre-populated destination untouched, for
// every generated struct type and with surrounding whitespace.
func TestDecodeTopLevelNull(t *testing.T) {
	in := Model{
		ID:     5,
		Name:   "kept",
		Active: true,
		Score:  1.5,
		Tags:   []string{"a"},
		Items:  []Item{{SKU: "A", Qty: 1, Price: 2.5}},
		Note:   "n",
	}
	got := in
	if err := decode.Unmarshal([]byte(" \nnull\t"), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !modelsEqual(got, in) {
		t.Fatalf("top-level null mutated Model:\n got %+v\nwant %+v", got, in)
	}

	item := Item{SKU: "A", Qty: 2, Price: 1.5}
	if err := decode.Unmarshal([]byte("null"), &item); err != nil {
		t.Fatalf("decode Item: %v", err)
	}
	if item != (Item{SKU: "A", Qty: 2, Price: 1.5}) {
		t.Fatalf("top-level null mutated Item: %+v", item)
	}

	fold := Fold{ID: 7, Upper: 8, Name: "kept", Kelvin: 9}
	if err := decode.Unmarshal([]byte("null"), &fold); err != nil {
		t.Fatalf("decode Fold: %v", err)
	}
	if fold != (Fold{ID: 7, Upper: 8, Name: "kept", Kelvin: 9}) {
		t.Fatalf("top-level null mutated Fold: %+v", fold)
	}
}

// TestModelDecodeNullScalarPreserved pins encoding/json's v1 null-vs-zero rule
// through the binding: a JSON null for the scalar id leaves a pre-populated
// target unchanged, while a value is decoded.
func TestModelDecodeNullScalarPreserved(t *testing.T) {
	m := Model{ID: 7}
	if err := m.DecodeJSON(decode.NewReader([]byte(`{"id":null}`))); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m.ID != 7 {
		t.Fatalf("ID = %d, want 7 (unchanged by null)", m.ID)
	}

	m = Model{}
	if err := m.DecodeJSON(decode.NewReader([]byte(`{"id":3}`))); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m.ID != 3 {
		t.Fatalf("ID = %d, want 3", m.ID)
	}
}
