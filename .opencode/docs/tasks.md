# Task registry

The single source of truth for task state in this repository. Every task — done
or planned — appears here exactly once. The plan log (`.opencode/docs/plan.md`)
holds design rationale and history only; it does not carry task status or a
backlog.

## Format

- [X] <PREFIX><NNN> - <SHORT_DESCRIPTION>   completed
- [ ] <PREFIX><NNN> - <SHORT_DESCRIPTION>   planned

The prefix names the group/area (see the legend); the number is zero-padded to
three digits. Identifiers are stable: never renumber, never reuse a retired
identifier.

## Legend

| Prefix | Area |
|---|---|
| `T` | General tasks |

## Planned

### General

- [ ] T004 - Implement the decoder core for Go native types with limited/zero reflection, with benchmarks vs `encoding/json` and `mailru/easyjson`
- [ ] T005 - Implement the streaming and token API compatible with `encoding/json` (`Encoder`/`Decoder`, token/delimiter handling)
- [ ] T006 - Implement `MarshalIndent`-ish / indentation support with semantics identical or nearest to `encoding/json`
- [ ] T007 - Build the benchmark harness comparing against `encoding/json` and `mailru/easyjson` (throughput + allocation counts)
- [ ] T008 - Allocation reduction pass: drive allocations to zero or fewer than `encoding/json` without reducing speed
- [ ] T009 - Performance parity gate vs `mailru/easyjson` (and faster than `encoding/json`), with a benchmark report and network-serialization semantics parity validation

## Completed

### General

- [X] T010 - Restructure the module: move every `package main` to `cmd/`, the implementation logic to `internal/`, and leave only the public API at the root package
- [X] T003 - Implement the encoder core for Go native types with limited/zero reflection, with benchmarks vs `encoding/json` and `mailru/easyjson`
- [X] T002 - Define the core public API surface compatible with `encoding/json` (`Marshal`/`Unmarshal`, `MarshalIndent`-style methods) and package layout
- [X] T001 - Deep research of the inner construction of `encoding/json` and `mailru/easyjson` (reflect vs codegen, encoder/decoder state machines, buffer handling, allocation strategy, streaming/token APIs) to inform our implementation
