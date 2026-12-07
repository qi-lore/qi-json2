package bench

// bench_test.go measures qi-json2's Marshal against encoding/json and
// mailru/easyjson on identical inputs and reports allocations. It lives in the
// nested bench module so the shipped qi-json2 module keeps zero dependencies;
// easyjson is a test-only dependency of this harness and is never imported by
// the library's runtime code.

import (
	stdjson "encoding/json"
	"testing"

	easyjson "github.com/mailru/easyjson"

	qi "github.com/qi-lore/qi-json2"
)

// sampleMessage returns the representative payload every marshal benchmark
// encodes: scalars, a []string, and a slice of nested objects. The values are
// small and deterministic so a single number is stable across runs.
func sampleMessage() Message {
	return Message{
		ID:     123456789,
		Name:   "Ada Lovelace",
		Email:  "ada@example.com",
		Active: true,
		Score:  9.75,
		Tags:   []string{"math", "pioneer", "analytical-engine"},
		Items: []Item{
			{SKU: "A-1", Qty: 2, Price: 19.99},
			{SKU: "B-2", Qty: 5, Price: 3.5},
			{SKU: "C-3", Qty: 1, Price: 1234.5},
		},
		Note: "hello <world> & friends",
	}
}

// sampleSmall returns the small struct that isolates the fixed per-call encoder
// overhead.
func sampleSmall() Small {
	return Small{A: 7, B: "hello", C: true}
}

// runCodecs registers the three sub-benchmarks for one operation and reports
// allocations for each. std, easy and qi run the same operation with
// encoding/json, mailru/easyjson and qi-json2 respectively; the closures are
// built once outside the timed loop, so only the codec's own cost is measured.
func runCodecs(b *testing.B, std, easy, qi func() error) {
	b.Run("qi-json2", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if err := qi(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("encoding/json", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if err := std(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("easyjson", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if err := easy(); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkMarshalMessage encodes the representative message with each codec.
func BenchmarkMarshalMessage(b *testing.B) {
	v := sampleMessage()
	runCodecs(b,
		func() error { _, err := stdjson.Marshal(&v); return err },
		func() error { _, err := easyjson.Marshal(&v); return err },
		func() error { _, err := qi.Marshal(&v); return err },
	)
}

// BenchmarkMarshalSmall encodes the small struct with each codec.
func BenchmarkMarshalSmall(b *testing.B) {
	v := sampleSmall()
	runCodecs(b,
		func() error { _, err := stdjson.Marshal(&v); return err },
		func() error { _, err := easyjson.Marshal(&v); return err },
		func() error { _, err := qi.Marshal(&v); return err },
	)
}
