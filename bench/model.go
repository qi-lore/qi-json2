// Package bench is the cross-library benchmark harness for qi-json2. It is a
// separate, non-shipped Go module: the shipped github.com/qi-lore/qi-json2
// module stays dependency-free, and only this harness imports encoding/json and
// mailru/easyjson for comparison.
package bench

// Message is the representative payload every benchmark encodes: scalars, a
// []string, and a slice of nested objects. The json tags fix the member names
// all three codecs read and write, so the shared input is interpreted
// identically.
//
//easyjson:json
type Message struct {
	ID     int64    `json:"id"`
	Name   string   `json:"name"`
	Email  string   `json:"email"`
	Active bool     `json:"active"`
	Score  float64  `json:"score"`
	Tags   []string `json:"tags"`
	Items  []Item   `json:"items"`
	Note   string   `json:"note,omitempty"`
}

// Item is the nested element of Message.
//
//easyjson:json
type Item struct {
	SKU   string  `json:"sku"`
	Qty   int     `json:"qty"`
	Price float64 `json:"price"`
}

// Small is a small struct that isolates the fixed per-call encoder overhead.
//
//easyjson:json
type Small struct {
	A int    `json:"a"`
	B string `json:"b"`
	C bool   `json:"c"`
}
