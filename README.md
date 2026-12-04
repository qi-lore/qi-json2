# qi-json2

[![CI](https://github.com/qi-lore/qi-json2/actions/workflows/ci.yml/badge.svg)](https://github.com/qi-lore/qi-json2/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/qi-lore/qi-json2.svg)](https://pkg.go.dev/github.com/qi-lore/qi-json2)
[![Go Version](https://img.shields.io/github/go-mod/go-version/qi-lore/qi-json2)](go.mod)
[![Coverage](https://img.shields.io/badge/coverage-97.0%25-green)](https://github.com/qi-lore/qi-json2/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/qi-lore/qi-json2)](LICENSE)

A zero-dependency JSON library on Go with an `encoding/json`-compatible API.

```go
import "github.com/qi-lore/qi-json2"
```

Requires **Go 1.24**+.

## Version

v0.1.3

## Why

`qi-json2` takes a different stance from the original `qi-json` (now it is deleted). 

- **Compatibility and speed come first; purity comes second**.
- **Drop-in API**. `Marshal`, `Unmarshal`, `MarshalIndent`, `Encoder`, `Decoder` — the surface you already know from `encoding/json`. Switching is mostly an import change.
- **Faster than encoding/json**. Comparable to `mailru/easyjson` on the same documents, with fewer allocations than `encoding/json` where it does not cost throughput.
- **Zero external dependencies**. The shipped module imports only the standard library. Dependencies are allowed only in the non-shipped benchmark harness, which lives in its own module..
- **Reflection is limited, not banned**. It is used only where avoiding it would hurt speed or compatibility. The hot paths are reflection-free.
- **Optional code generation**. Write normal struct tags and let `qi-json2-gen` generate a faster binding — or skip it and use the reflection-based facade.

The benchmark harness lives in a separate, non-shipped module (`bench/`) because it must import `encoding/json` and `mailru/easyjson` for comparison. That is the only exception to the dependency rule.

## Install

```bash
go get github.com/qi-lore/qi-json2
```

## Usage

The API mirrors `encoding/json`:

```go
b, err := qijson2.Marshal(v)
err = qijson2.Unmarshal(data, &v)
b, err = qijson2.MarshalIndent(v, "", "  ")
```

## Streaming works the same way

```go
enc := qijson2.NewEncoder(w)
err := enc.Encode(v)

dec := qijson2.NewDecoder(r)
err = dec.Decode(&v)
```

## Code generation (optional)

If the reflection path is not fast enough for a hot type, generate a binding:

```go
//go:generate go run github.com/qi-lore/qi-json2/cmd/qi-json2-gen -type=Config
type Config struct {
    Name    string `json:"name"`
    Timeout int    `json:"timeout"`
}
```

Generated code is deterministic and checked in. `go generate ./...` keeps it in sync. The generator is a build-time tool; the runtime module stays dependency-free.

## Performance

Benchmarks run on an `Apple M1 16GB RAM, Go 1.27.x, -benchtime=1s`. Lower is better.

The benchmark harness lives in a separate, non-shipped module (`bench/`) because it must import `encoding/json` and `mailru/easyjson` for comparison. Keeping it out of the shipped module is what keeps the runtime dependency-free.

| Case | qi-json2 | encoding/json | easyjson |
| :--- | :--- | :--- | :--- |
| **MarshalMessage ns/op** | 613.6 | 678.2 | 612.9 |
| **MarshalMessage allocs** | 1 | 1 | 5 |
| **MarshalSmall ns/op** | 76.59 | 110.0 | 82.48 |
| **MarshalSmall allocs** | 1 | 1 | 2 |


The full report is in `docs/benchmarks.md`. A parity gate (`bench/parity_test.go`) asserts that all three codecs produce identical bytes before any number is trusted.

Micro-benchmarks are **sensitive to load and scheduler settings**. Run make bench on your own hardware; the numbers above are a reference, not a guarantee.

## Development

```bash
make verify   # test, gofmt, vet, lint
make race     # race detector
make bench    # parity gate + comparative benchmarks
```

The benchmark module is nested under `bench/` with its own `go.mod`, so the shipped module stays dependency-free.

## Status

v0.1.3. **Not recommended for production use.** The **facade**, **streaming**, **indent**, and **generator** are implemented and benchmarked. The API may still change before 1.0.

## License

See LICENSE.
