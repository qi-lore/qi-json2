# qi-json2 comparative benchmark

A **separate, non-shipped Go module** that benchmarks qi-json2 against
`encoding/json` (the standard library) and
[`mailru/easyjson`](https://github.com/mailru/easyjson) on the same documents, so
the three-way numbers are reproducible.

It is the sole carve-out to the repository's "standard library only" rule: a
comparative harness must import `encoding/json` and a third-party codec, which
the shipped `github.com/qi-lore/qi-json2` module may not. Nothing here is part of
the published module — the shipped packages do not import it, and the main
module's `make verify` gate does not traverse into it (it has its own `go.mod`).

## What it measures

Two shapes, each encoded three ways and reported for Marshal:

| Benchmarks | Shape | What it exercises |
|---|---|---|
| `BenchmarkMarshalMessage` | `Message` | scalars, a `[]string`, and a slice of nested `Item` objects |
| `BenchmarkMarshalSmall` | `Small` | the fixed per-call encoder overhead in isolation |

The types live in `model.go`; the shapes are deliberately small and
deterministic so a single number is stable across runs.

The three codecs and their bindings:

| codec | binding |
|---|---|
| `encoding/json` | reflection over the struct's `json` tags |
| `easyjson` | the committed `model_easyjson.go`, generated from the same tags |
| `qi-json2` | the library's `Marshal` |

Every shape is measured with sub-benchmarks named `qi-json2`, `encoding/json`
and `easyjson`, so one `go test -bench` run reports all three side by side.

### Fairness invariants

- The marshal benchmarks encode one value reused across iterations, so all three
  encoders write the same data.
- `TestCodecsAgree` (in `agree_test.go`) encodes every shared input with all
  three codecs and asserts the bytes are identical, so a codec that silently
  diverges fails the harness instead of skewing the comparison.
- The `easyjson` marshallers are generated with `-no_std_marshalers`, so
  `encoding/json` does **not** pick up `MarshalJSON` / `UnmarshalJSON` from them
  and its benchmark stays reflection-based.
- All three codecs run with the same `GOEXPERIMENT=nojsonv2` (applied by the
  `bench` target of the root `Makefile`), pinning the classic `encoding/json` v1
  semantics that qi-json2 implements.

## Running it

From the repository root:

```
make bench
```

Or directly, with a short per-benchmark budget:

```
cd bench
go test ./... -bench=. -benchmem
```

`make bench` also runs the parity gate (`TestCodecsAgree`) before the
benchmarks. The output is one line per sub-benchmark, e.g.:

```
BenchmarkMarshalMessage/qi-json2-8     ... ns/op    ... B/op    ... allocs/op
```

### Reproducible procedure

Micro-benchmark timing is sensitive to how many OS threads the Go scheduler uses
and to anything else running on the machine, so publishable numbers come from a
fixed procedure:

1. Run on an otherwise **idle** machine — no build, no test job, no editor
   indexing.
2. Pin the scheduler: set `GOMAXPROCS` explicitly rather than letting it track
   the host, so a run on a machine with a different core count is comparable.
3. Take several samples and aggregate with `benchstat` rather than trusting a
   single run:

```
cd bench
GOMAXPROCS=8 go test ./... -run='^$' -bench=. -benchmem -count=5 | tee bench-count5.txt
go run golang.org/x/perf/cmd/benchstat@latest bench-count5.txt
```

To compare a change against a baseline, capture the baseline with the same
command and run `benchstat baseline.txt candidate.txt`.

## Regenerating the easyjson marshaller

`model_easyjson.go` is committed so the harness builds without a codegen step.
After editing `model.go` (every type carries `//easyjson:json`), regenerate it
from the `bench` directory:

```
cd bench
go run github.com/mailru/easyjson/easyjson@v0.9.2 -no_std_marshalers model.go
```

`-no_std_marshalers` is required: it keeps `encoding/json` reflection-based by
omitting the `MarshalJSON` / `UnmarshalJSON` methods, so its benchmark measures
reflection rather than the generated code.
