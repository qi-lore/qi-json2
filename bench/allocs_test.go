package bench

// allocs_test.go is the T018 allocation-parity gate: it asserts that qi-json2's
// decode path allocates no more than encoding/json (v1) on the covered cases. It
// lives in the nested bench module — the sole carve-out of constitution V —
// because the comparison needs encoding/json, which the shipped module may not
// import.

import (
	stdjson "encoding/json"
	"testing"

	"github.com/qi-lore/qi-json2/internal/decode"
)

// TestDecodeAllocsParity asserts that decoding the shared inputs with qi-json2
// allocates no more per call than encoding/json (v1) does. It is the T018 gate:
// the object-key dispatch must be allocation-free and the decode state pooled,
// so a regression that reintroduces a per-key or per-call allocation fails here.
func TestDecodeAllocsParity(t *testing.T) {
	messageData, err := stdjson.Marshal(sampleMessage())
	if err != nil {
		t.Fatalf("marshal message sample: %v", err)
	}
	smallData, err := stdjson.Marshal(sampleSmall())
	if err != nil {
		t.Fatalf("marshal small sample: %v", err)
	}

	cases := []struct {
		name string
		data []byte
		// qi and std decode the same data into a fresh value; their allocation
		// counts are compared.
		qi  func(data []byte) error
		std func(data []byte) error
	}{
		{
			name: "message/native",
			data: messageData,
			qi:   func(data []byte) error { var v Message; return decode.Unmarshal(data, &v) },
			std:  func(data []byte) error { var v Message; return stdjson.Unmarshal(data, &v) },
		},
		{
			name: "message/bind",
			data: messageData,
			qi:   func(data []byte) error { var v Message; return decode.Unmarshal(data, (*bindMessage)(&v)) },
			std:  func(data []byte) error { var v Message; return stdjson.Unmarshal(data, &v) },
		},
		{
			name: "small/native",
			data: smallData,
			qi:   func(data []byte) error { var v Small; return decode.Unmarshal(data, &v) },
			std:  func(data []byte) error { var v Small; return stdjson.Unmarshal(data, &v) },
		},
		{
			name: "small/bind",
			data: smallData,
			qi:   func(data []byte) error { var v Small; return decode.Unmarshal(data, (*bindSmall)(&v)) },
			std:  func(data []byte) error { var v Small; return stdjson.Unmarshal(data, &v) },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			qiAllocs := testing.AllocsPerRun(100, func() {
				if err := tc.qi(tc.data); err != nil {
					t.Fatalf("qi-json2: %v", err)
				}
			})
			stdAllocs := testing.AllocsPerRun(100, func() {
				if err := tc.std(tc.data); err != nil {
					t.Fatalf("encoding/json: %v", err)
				}
			})
			t.Logf("qi-json2 %.1f allocs/op, encoding/json %.1f allocs/op", qiAllocs, stdAllocs)
			if qiAllocs > stdAllocs {
				t.Fatalf("qi-json2 allocates %.1f/op > encoding/json %.1f/op", qiAllocs, stdAllocs)
			}
		})
	}
}
