package example

// coverage_test.go drives the error and edge branches of the generated accessors
// in model_gen.go and item_gen.go that example_test.go does not reach: the
// BeginObject/More/Key/Skip/decode failures on the way in and the BeginObject
// failure on an already-failed Writer on the way out. It never imports
// encoding/json, reflect or unsafe.

import (
	"testing"

	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
)

// TestModelDecodeErrors pins every error exit of Model.DecodeJSON against a
// malformed or mistyped document.
func TestModelDecodeErrors(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"not an object", `1`},
		{"unterminated object", `{"id":1`},
		{"malformed key", `{"\q":1}`},
		{"mistyped member", `{"id":"x"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var m Model
			if err := m.DecodeJSON(decode.NewReader([]byte(tc.in))); err == nil {
				t.Fatalf("DecodeJSON(%s) = nil, want an error", tc.in)
			}
		})
	}
}

// TestModelDecodeSkipsUnknownKey pins that an unknown member is skipped rather
// than treated as an error.
func TestModelDecodeSkipsUnknownKey(t *testing.T) {
	var m Model
	if err := m.DecodeJSON(decode.NewReader([]byte(`{"unknown":[1,2],"id":3}`))); err != nil {
		t.Fatalf("DecodeJSON: %v", err)
	}
	if m.ID != 3 {
		t.Fatalf("ID = %d, want 3", m.ID)
	}
}

// TestItemDecodeErrors pins every error exit of Item.DecodeJSON against a
// malformed or mistyped document.
func TestItemDecodeErrors(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"not an object", `1`},
		{"unterminated object", `{"sku":"a"`},
		{"malformed key", `{"\q":1}`},
		{"mistyped member", `{"sku":1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var it Item
			if err := it.DecodeJSON(decode.NewReader([]byte(tc.in))); err == nil {
				t.Fatalf("DecodeJSON(%s) = nil, want an error", tc.in)
			}
		})
	}
}

// TestItemDecodeSkipsUnknownKey pins that an unknown member is skipped.
func TestItemDecodeSkipsUnknownKey(t *testing.T) {
	var it Item
	if err := it.DecodeJSON(decode.NewReader([]byte(`{"unknown":true,"sku":"A"}`))); err != nil {
		t.Fatalf("DecodeJSON: %v", err)
	}
	if it.SKU != "A" {
		t.Fatalf("SKU = %q, want %q", it.SKU, "A")
	}
}

// TestGeneratedEncodeStickyWriter pins that each generated EncodeJSON surfaces
// the Writer's error when the Writer has already failed.
func TestGeneratedEncodeStickyWriter(t *testing.T) {
	newFailed := func() *encode.Writer {
		w := &encode.Writer{}
		if err := w.WriteNull(); err != nil {
			t.Fatalf("WriteNull: %v", err)
		}
		return w
	}
	if err := (&Model{ID: 1}).EncodeJSON(newFailed()); err == nil {
		t.Fatal("Model.EncodeJSON on a failed Writer = nil, want the sticky error")
	}
	if err := (&Item{SKU: "A"}).EncodeJSON(newFailed()); err == nil {
		t.Fatal("Item.EncodeJSON on a failed Writer = nil, want the sticky error")
	}
}
