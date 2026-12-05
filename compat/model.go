// Package consumer is the external-module compile guard: its module path is NOT
// under github.com/qi-lore/qi-json2/, so Go's internal-package rule denies it
// access to the library's internal/ tree. The generator produced accessors in
// model_gen.go and item_gen.go therefore only compile if they import the public
// package; the round-trip test in compat_test.go drives the public facade.
package consumer

// Item is the nested element of Model; its pointer type implements the public
// interfaces through the generated accessors in item_gen.go.
type Item struct {
	SKU   string  `json:"sku"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
}

// Model is a representative bound struct: scalar fields of every supported kind,
// a slice of every supported scalar element type, a slice of nested Item values,
// and one ,omitempty string.
type Model struct {
	ID     int64     `json:"id"`
	Name   string    `json:"name"`
	Active bool      `json:"active"`
	Score  float64   `json:"score"`
	Count  uint64    `json:"count"`
	Ratio  float32   `json:"ratio"`
	Tags   []string  `json:"tags"`
	Flags  []bool    `json:"flags"`
	IDs    []int64   `json:"ids"`
	Counts []uint64  `json:"counts"`
	Scores []float64 `json:"scores"`
	Items  []Item    `json:"items"`
	Note   string    `json:"note,omitempty"`
}
