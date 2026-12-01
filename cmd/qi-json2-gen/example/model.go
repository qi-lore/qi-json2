// Package example holds the committed fixture that proves the build-time
// generator (cmd/qi-json2-gen) emits working accessors: a representative struct
// with scalars, a []string, a nested []Item and one ,omitempty string, plus the
// nested element type. The accessors in model_gen.go and item_gen.go are
// generated; regenerate them with `make generate`.
//
// The generated code is reflection-free and imports only internal/encode,
// internal/decode and internal/bind (constitution V, VI); the round-trip test in
// example_test.go pins that the accessors compile, satisfy the interfaces and
// agree with the reference shape.
package example

// Model is the representative bound struct: scalars, a []string, a slice of
// nested Item values, and one ,omitempty string.
type Model struct {
	ID     int64    `json:"id"`
	Name   string   `json:"name"`
	Active bool     `json:"active"`
	Score  float64  `json:"score"`
	Tags   []string `json:"tags"`
	Items  []Item   `json:"items"`
	Note   string   `json:"note,omitempty"`
}

// Item is the nested element of Model; its pointer type implements the
// interfaces through the generated accessors in item_gen.go.
type Item struct {
	SKU   string  `json:"sku"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
}
