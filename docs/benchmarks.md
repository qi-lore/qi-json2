# qi-json2 benchmark report

Comparative measurements of qi-json2 against `encoding/json` (the standard
library) and [`mailru/easyjson`](https://github.com/mailru/easyjson), taken on
the same documents with all three codecs.

## Purpose and rationale

Speed is qi-json2's first and primary value (constitution §IV): the library MUST
be faster than `encoding/json` and comparable to `mailru/easyjson`, with zero or
fewer allocations than `encoding/json` where that does not cost speed. §VII makes
this a gate: every task that adds or changes encoding/decoding behaviour MUST
ship benchmarks and MUST pass a mandatory comparison against **both** libraries
before it is done, with allocation counts reported.

This document is the committed report that accompanies the **T019
performance-parity gate**. The gate itself is `bench/parity_test.go` in the
nested, non-shipped `bench/` module — the sole carve-out of constitution §V,
because the comparison needs `encoding/json` and `mailru/easyjson`, which the
shipped module may not import.

## Environment and method

- **Codec versions.** qi-json2 (this repository), the Go standard library
  `encoding/json` (v1), and `mailru/easyjson` v0.9.2.
- **Build.** `GOEXPERIMENT=nojsonv2`, pinning the classic `encoding/json` v1
  semantics that qi-json2 implements (applied by the `bench` target of the root
  `Makefile`).
- **Harness.** The nested `github.com/qi-lore/qi-json2/bench` module — its own
  `go.mod`/`go.sum`, so the shipped module keeps zero external dependencies.
- **Invocation.** From the repository root:

  ```
  make bench
  ```

  `make bench` runs the parity gate first, then the comparative benchmarks with
  `-benchmem`. The two shapes are `Message` (scalars, a `[]string`, and a slice
  of nested `Item` objects) and `Small` (the fixed per-call encoder overhead in
  isolation); see `bench/README.md` for the shapes, the bindings, and the
  fairness invariants (identical input across codecs, a committed easyjson
  marshaller generated with `-no_std_marshalers`).

- **Numbers below.** A single verified `make bench` run on Go 1.27.x, Apple M1,
  `-benchtime=1s`. Micro-benchmark timing is machine- and load-sensitive, so
  publishable numbers come from the reproducible multi-sample `benchstat`
  procedure documented in `bench/README.md` (`GOMAXPROCS=8`, `-count=5`,
  aggregated with `benchstat`) rather than from one run.

## Encode

`ns/op` lower is better; `B/op` and `allocs/op` lower is better. `qi` = qi-json2,
`std` = `encoding/json`, `easy` = `mailru/easyjson`.

| case | qi ns/op | std ns/op | easy ns/op | qi B/op | std B/op | easy B/op | qi allocs | std allocs | easy allocs |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| MarshalMessage (facade) | 613.6 | 678.2 | 612.9 | 320 | 320 | 1008 | 1 | 1 | 5 |
| MarshalSmall (facade) | 76.59 | 110.0 | 82.48 | 32 | 32 | 240 | 1 | 1 | 2 |
| MarshalMessageNative | 618.5 | 685.9 | 610.5 | 320 | 320 | 1008 | 1 | 1 | 5 |
| MarshalSmallNative | 75.97 | 109.4 | 83.26 | 32 | 32 | 240 | 1 | 1 | 2 |
| MarshalMessageBind | 623.1 | 687.4 | 611.0 | 320 | 320 | 1008 | 1 | 1 | 5 |
| MarshalSmallBind | 76.53 | 108.8 | 82.26 | 32 | 32 | 240 | 1 | 1 | 2 |

## Decode

| case | qi ns/op | std ns/op | easy ns/op | qi B/op | std B/op | easy B/op | qi allocs | std allocs | easy allocs |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| UnmarshalMessageNative | 1422 | 3593 | 1068 | 464 | 912 | 376 | 13 | 24 | 12 |
| UnmarshalSmallNative | 194.7 | 483.1 | 121.2 | 37 | 256 | 5 | 2 | 6 | 1 |
| UnmarshalMessageBind | 1421 | 3584 | 1033 | 464 | 912 | 376 | 13 | 24 | 12 |
| UnmarshalSmallBind | 194.9 | 478.3 | 120.8 | 37 | 256 | 5 | 2 | 6 | 1 |

## Findings

qi-json2 is **faster than `encoding/json` on every case** the harness measures —
encode at roughly 0.89–0.70× the standard library's time and decode at roughly
0.40× — with **allocations at or below `encoding/json`** (equal on encode; about
half or fewer on decode, e.g. 13 vs 24 allocs/op for `Message`). Against
`mailru/easyjson` it is **comparable**: qi-json2 trails the codegen reference on
decode (the largest ratio is about 1.6× on decode/`Small`) and is roughly level
with it on encode, while allocating far fewer bytes on encode (320 vs 1008 B/op
for `Message`). This satisfies constitution §IV (speed first) and §VII (the
mandatory benchmark gate against both libraries).

## The gate: assertions and limitations

`TestParityGate` (in `bench/parity_test.go`) asserts, for each of the ten cases
above:

- qi-json2 `ns/op` **<** `encoding/json` `ns/op`;
- qi-json2 `allocs/op` **≤** `encoding/json` `allocs/op`, measured
  deterministically with `testing.AllocsPerRun`;
- qi-json2 `ns/op` **≤ 3.0×** `mailru/easyjson` `ns/op` — a deliberately loose
  bound that catches gross regressions only, since easyjson is the aspirational
  reference rather than a pass/fail target.

Timing is self-measured by the gate (a best-of-25 interleaved, order-rotating
timer), so the assertion does not depend on the harness's `-benchtime`.
`TestParityGateNegativeControl` is the gate's own RED evidence: it proves the
comparison rejects a synthetic case that is slower than `encoding/json`,
allocates more, or is grossly slower than easyjson.

**Known limitations.**

- The gate is **timing-based** and therefore subject to machine noise; the
  easyjson bound is intentionally loose and the timing method is designed to be
  fair across codecs, but the numbers are not deterministic.
- The **encode-message margin** against `encoding/json` is thin (about 0.89×), so
  a small encode regression could flip the `<` assertion; this is by design — the
  gate is meant to catch exactly that.
- The **facade decode path** (`qi.Unmarshal`) is not benchmarked by the harness
  and therefore **not gated** here; `bench/facade_test.go` covers its correctness.
