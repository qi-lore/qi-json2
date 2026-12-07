package bench

// parity_test.go is the T019 performance-parity gate: for every encode and
// decode case the harness benchmarks, it asserts that qi-json2 is faster than
// encoding/json (v1) and allocates no more, and that it stays within a loose
// margin of mailru/easyjson. It lives in the nested bench module — the sole
// carve-out of constitution V — because the comparison needs encoding/json and
// easyjson, which the shipped module may not import.
//
// The gate measures ns/op itself with a best-of-rounds timer (see measureCase),
// so it does not depend on the harness's -benchtime, and measures allocations
// deterministically with testing.AllocsPerRun. TestParityGateNegativeControl
// proves the comparison flags a regression.
//
// The facade decode path (qi.Unmarshal) is not benchmarked by the harness, so it
// is not gated here; facade_test.go covers its correctness.

import (
	stdjson "encoding/json"
	"fmt"
	"math"
	"testing"
	"time"

	easyjson "github.com/mailru/easyjson"

	qi "github.com/qi-lore/qi-json2"
	"github.com/qi-lore/qi-json2/internal/decode"
	"github.com/qi-lore/qi-json2/internal/encode"
)

const (
	// parityRounds is how many timing rounds each case is measured over. The
	// rounds are interleaved — every round times all three codecs — and the
	// fastest round per codec is kept, so a slow window (a GC pause, a busy
	// scheduler) hits all three codecs alike and cannot make a faster codec
	// look slower; more rounds give more chances to catch a clean window.
	parityRounds = 25
	// parityRoundTarget is the approximate duration of one timing round: long
	// enough that the per-op cost dominates timer resolution, short enough to
	// keep the whole gate fast.
	parityRoundTarget = 3 * time.Millisecond
	// parityMaxIters caps the calibrated iteration count so a pathological
	// closure cannot hang the gate.
	parityMaxIters = 1 << 22
	// easyJSONFactor bounds how much slower than mailru/easyjson qi-json2 may be
	// before the gate fails. easyjson is the aspirational reference, so the
	// bound is deliberately loose: it catches gross regressions, not
	// micro-benchmark noise.
	easyJSONFactor = 3.0
)

// parityCase is one operation measured across the three codecs. qi, std and easy
// run the same operation with qi-json2, encoding/json and mailru/easyjson
// respectively; the closures are built once, so only the codec's own cost is
// measured.
type parityCase struct {
	name string
	qi   func() error
	std  func() error
	easy func() error
}

// parityResult holds one case's measured numbers.
type parityResult struct {
	qiNS, stdNS, easyNS int64
	qiAllocs, stdAllocs float64
}

// parityCases returns every encode and decode case the harness benchmarks:
// encode — Message and Small through the facade, the native encoder and the
// bind layer; decode — Message and Small through the native decoder and the
// bind layer. The shapes and bindings mirror bench_test.go, native_test.go,
// native_decode_test.go and bind_test.go so the gate covers the same paths the
// comparative benchmarks report.
func parityCases(t *testing.T) []parityCase {
	t.Helper()
	msg := sampleMessage()
	small := sampleSmall()
	msgData, err := stdjson.Marshal(&msg)
	if err != nil {
		t.Fatalf("marshal message sample: %v", err)
	}
	smallData, err := stdjson.Marshal(&small)
	if err != nil {
		t.Fatalf("marshal small sample: %v", err)
	}
	return []parityCase{
		{
			name: "encode/message/facade",
			qi:   func() error { _, err := qi.Marshal(&msg); return err },
			std:  func() error { _, err := stdjson.Marshal(&msg); return err },
			easy: func() error { _, err := easyjson.Marshal(&msg); return err },
		},
		{
			name: "encode/small/facade",
			qi:   func() error { _, err := qi.Marshal(&small); return err },
			std:  func() error { _, err := stdjson.Marshal(&small); return err },
			easy: func() error { _, err := easyjson.Marshal(&small); return err },
		},
		{
			name: "encode/message/native",
			qi:   func() error { _, err := encode.Marshal(&msg); return err },
			std:  func() error { _, err := stdjson.Marshal(&msg); return err },
			easy: func() error { _, err := easyjson.Marshal(&msg); return err },
		},
		{
			name: "encode/small/native",
			qi:   func() error { _, err := encode.Marshal(&small); return err },
			std:  func() error { _, err := stdjson.Marshal(&small); return err },
			easy: func() error { _, err := easyjson.Marshal(&small); return err },
		},
		{
			name: "encode/message/bind",
			qi:   func() error { _, err := encode.Marshal((*bindMessage)(&msg)); return err },
			std:  func() error { _, err := stdjson.Marshal(&msg); return err },
			easy: func() error { _, err := easyjson.Marshal(&msg); return err },
		},
		{
			name: "encode/small/bind",
			qi:   func() error { _, err := encode.Marshal((*bindSmall)(&small)); return err },
			std:  func() error { _, err := stdjson.Marshal(&small); return err },
			easy: func() error { _, err := easyjson.Marshal(&small); return err },
		},
		{
			name: "decode/message/native",
			qi:   func() error { var v Message; return decode.Unmarshal(msgData, &v) },
			std:  func() error { var v Message; return stdjson.Unmarshal(msgData, &v) },
			easy: func() error { var v Message; return easyjson.Unmarshal(msgData, &v) },
		},
		{
			name: "decode/small/native",
			qi:   func() error { var v Small; return decode.Unmarshal(smallData, &v) },
			std:  func() error { var v Small; return stdjson.Unmarshal(smallData, &v) },
			easy: func() error { var v Small; return easyjson.Unmarshal(smallData, &v) },
		},
		{
			name: "decode/message/bind",
			qi:   func() error { var v Message; return decode.Unmarshal(msgData, (*bindMessage)(&v)) },
			std:  func() error { var v Message; return stdjson.Unmarshal(msgData, &v) },
			easy: func() error { var v Message; return easyjson.Unmarshal(msgData, &v) },
		},
		{
			name: "decode/small/bind",
			qi:   func() error { var v Small; return decode.Unmarshal(smallData, (*bindSmall)(&v)) },
			std:  func() error { var v Small; return stdjson.Unmarshal(smallData, &v) },
			easy: func() error { var v Small; return easyjson.Unmarshal(smallData, &v) },
		},
	}
}

// TestParityGate asserts, for every encode and decode case the harness
// benchmarks, that qi-json2 beats encoding/json on both speed and allocations
// and stays within easyJSONFactor of mailru/easyjson. It is the T019 gate: a
// change that makes qi-json2 slower or more allocation-hungry than
// encoding/json fails here.
func TestParityGate(t *testing.T) {
	for _, c := range parityCases(t) {
		t.Run(c.name, func(t *testing.T) {
			r := measureCase(t, c)
			t.Logf("ns/op: qi-json2=%d encoding/json=%d easyjson=%d (qi/std=%.2f, qi/easy=%.2f); allocs/op: qi-json2=%.1f encoding/json=%.1f",
				r.qiNS, r.stdNS, r.easyNS,
				float64(r.qiNS)/float64(r.stdNS), float64(r.qiNS)/float64(r.easyNS),
				r.qiAllocs, r.stdAllocs)
			if err := checkParity(c.name, r); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestParityGateNegativeControl proves the gate's comparison flags a
// regression: a synthetic case that is slower or allocates more than
// encoding/json, or grossly slower than easyjson, must be rejected, and a case
// within the bounds must be accepted. It is the gate's own RED evidence — it
// fails if checkParity ever stops rejecting a regression.
func TestParityGateNegativeControl(t *testing.T) {
	cases := []struct {
		name    string
		r       parityResult
		wantErr bool
	}{
		{
			name:    "slower than encoding/json",
			r:       parityResult{qiNS: 1000, stdNS: 100, easyNS: 50, qiAllocs: 1, stdAllocs: 1},
			wantErr: true,
		},
		{
			name:    "more allocations than encoding/json",
			r:       parityResult{qiNS: 50, stdNS: 100, easyNS: 40, qiAllocs: 2, stdAllocs: 1},
			wantErr: true,
		},
		{
			name:    "grossly slower than easyjson",
			r:       parityResult{qiNS: 500, stdNS: 1000, easyNS: 100, qiAllocs: 1, stdAllocs: 1},
			wantErr: true,
		},
		{
			name:    "within bounds",
			r:       parityResult{qiNS: 80, stdNS: 100, easyNS: 60, qiAllocs: 1, stdAllocs: 1},
			wantErr: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := checkParity(tc.name, tc.r)
			if tc.wantErr && err == nil {
				t.Fatalf("checkParity accepted a regression: %s", tc.name)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("checkParity rejected a passing case: %v", err)
			}
		})
	}
}

// measureCase times each codec and counts qi-json2's and encoding/json's
// allocations for one case. Timing is interleaved — every round times all three
// codecs, in a rotating order so no codec is always timed first — and the
// fastest round per codec is kept, so a slow window affects all three codecs
// alike and the comparison stays fair. Iterations per round are calibrated so a
// round runs for about parityRoundTarget.
func measureCase(t *testing.T, c parityCase) parityResult {
	t.Helper()
	codecs := []struct {
		name  string
		f     func() error
		iters int
	}{
		{"qi-json2", c.qi, calibrateIters(t, c.name+"/qi-json2", c.qi)},
		{"encoding/json", c.std, calibrateIters(t, c.name+"/encoding/json", c.std)},
		{"easyjson", c.easy, calibrateIters(t, c.name+"/easyjson", c.easy)},
	}

	var best [3]int64
	for i := range best {
		best[i] = math.MaxInt64
	}
	for round := 0; round < parityRounds; round++ {
		for k := range codecs {
			i := (round + k) % len(codecs)
			ns := timeIters(t, c.name+"/"+codecs[i].name, codecs[i].f, codecs[i].iters)
			if ns < best[i] {
				best[i] = ns
			}
		}
	}

	return parityResult{
		qiNS:      best[0],
		stdNS:     best[1],
		easyNS:    best[2],
		qiAllocs:  measureAllocs(t, c.name+"/qi-json2", c.qi),
		stdAllocs: measureAllocs(t, c.name+"/encoding/json", c.std),
	}
}

// calibrateIters doubles the iteration count until one round takes at least
// parityRoundTarget, and returns it. The doubling also warms the codec up.
func calibrateIters(t *testing.T, name string, f func() error) int {
	t.Helper()
	iters := 1
	for {
		if runIters(t, name, f, iters) >= parityRoundTarget || iters >= parityMaxIters {
			return iters
		}
		iters *= 2
	}
}

// timeIters runs f iters times and returns the average per-operation cost in
// nanoseconds.
func timeIters(t *testing.T, name string, f func() error, iters int) int64 {
	t.Helper()
	return runIters(t, name, f, iters).Nanoseconds() / int64(iters)
}

// runIters calls f iters times and returns how long the round took, failing the
// test on the first error.
func runIters(t *testing.T, name string, f func() error, iters int) time.Duration {
	t.Helper()
	start := time.Now()
	for i := 0; i < iters; i++ {
		if err := f(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	return time.Since(start)
}

// measureAllocs returns the average allocations per call of f, measured
// deterministically with testing.AllocsPerRun.
func measureAllocs(t *testing.T, name string, f func() error) float64 {
	t.Helper()
	return testing.AllocsPerRun(100, func() {
		if err := f(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	})
}

// checkParity returns a non-nil error when qi-json2 is not faster than
// encoding/json, allocates more than it, or is more than easyJSONFactor times
// slower than mailru/easyjson for one case.
func checkParity(name string, r parityResult) error {
	if r.qiNS >= r.stdNS {
		return fmt.Errorf("%s: qi-json2 %d ns/op is not faster than encoding/json %d ns/op", name, r.qiNS, r.stdNS)
	}
	if r.qiAllocs > r.stdAllocs {
		return fmt.Errorf("%s: qi-json2 allocates %.1f/op > encoding/json %.1f/op", name, r.qiAllocs, r.stdAllocs)
	}
	if float64(r.qiNS) > easyJSONFactor*float64(r.easyNS) {
		return fmt.Errorf("%s: qi-json2 %d ns/op is %.1fx slower than easyjson %d ns/op (limit %.1fx)",
			name, r.qiNS, float64(r.qiNS)/float64(r.easyNS), r.easyNS, easyJSONFactor)
	}
	return nil
}
