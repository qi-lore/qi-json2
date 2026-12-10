# Task registry

The single source of truth for task state in this repository. Every task — done
or planned — appears here exactly once. The plan log (`.opencode/docs/plan.md`)
holds design rationale and history only; it does not carry task status or a
backlog.

## Format

- [X] <PREFIX><NNN> - <SHORT_DESCRIPTION>   completed
- [ ] <PREFIX><NNN> - <SHORT_DESCRIPTION>   planned
- [~] <PREFIX><NNN> - <SHORT_DESCRIPTION>   retired (superseded; identifier never reused)

The prefix names the group/area (see the legend); the number is zero-padded to
three digits. Identifiers are stable: never renumber, never reuse a retired
identifier.

## Legend

| Prefix | Area |
|---|---|
| `T` | General tasks |

## Planned

### Phase 2 — Semantics

- [ ] T037 - Populate `UnmarshalTypeError.Struct` and `Field` like `encoding/json`

### Phase 3 — Expressiveness

- [ ] T028 - Support `,omitempty` for non-string field kinds (numbers, booleans, slices, maps and pointers)
- [ ] T032 - Add the `,string` struct-tag option to the generator
- [ ] T030 - Add pointer-field support to the binding layer and the generator
- [ ] T031 - Add embedded-field (promotion) support to the generator
- [ ] T029 - Add `map` support to the encoder and decoder cores and the generator

### Phase 4 — Performance & docs

- [ ] T036 - Reduce streaming `Decoder` allocations: reuse the `Tokenizer` and remove the double parse
- [ ] T039 - Rewrite README for the compile-time, reflection-free model with a generator-first framing

## Deferred

- [ ] T033 - Unify the JSON grammar into one scanner backing both `Valid` and the `Tokenizer` — deferred indefinitely (2026-12-06); see the plan entry for why (option 1 breaks Principle IV).

## Completed

### General

- [X] T027 - Match `encoding/json`'s top-level JSON `null` semantics: a `null` document is a no-op that leaves a generated struct unchanged, and `Number` keeps its value
- [X] T035 - Enforce `encoding/json`'s 10000-level nesting-depth limit in the scanner
- [X] T034 - Remove `fmt` from the shipped runtime so no `reflect` is linked, and make the error `Type` fields `string`
- [X] T026 - Match `encoding/json`'s case-insensitive object-key fallback in the generated decoder
- [X] T038 - Keep the shipped module at Go 1.24.0 and scope `GOEXPERIMENT=nojsonv2` to the bench target
- [X] T025 - Emit generator accessors against the public `json` package: re-export the binding helpers and add an external-module compile test
- [X] T024 - Add GitHub community health files: Code of Conduct (Contributor Covenant v2.1), Contributing guide, issue templates, and a pull request template
- [X] T023 - Increase test coverage to above 96%
- [X] T022 - Rewrite README.md
- [X] T019 - Performance parity gate vs `encoding/json` and `mailru/easyjson` with a benchmark report
- [X] T018 - Reduce the decode path's allocations to at or below `encoding/json` (v1): allocation-free object-key dispatch (`Reader.Key` returns `[]byte`, the binding dispatches with `switch string(key)`), pooled `Reader`/`Tokenizer` state (`Tokenizer.Reset`), and slice preallocation in the `bind` helpers and the generated accessors
- [X] T017 - Implement the facade (`Marshal`/`Unmarshal`/`MarshalIndent`/`Encoder`/`Decoder`) plus streaming and indent; switch the entry points to the typed API and delete the legacy reflection encoder (`internal/json/encode_core.go`, `encode_fields.go`, `encode_gen.go`, `encode_generated.go`) and the `encoding/json`-importing tests (`internal/json/encode_gen_test.go`, root `encode_test.go`), completing §V/§VI compliance
- [X] T016 - Implement the build-time code generator `cmd/qi-json2-gen`
- [X] T015 - Implement the struct binding layer (compile-time accessor closures)
- [X] T014 - Implement the reflection-free decoder core (`Reader` + `Unmarshaler` + native types) with benchmarks
- [X] T013 - Implement the reflection-free encoder core (`Writer` + `Marshaler` + native types) with benchmarks vs `encoding/json` and `mailru/easyjson`
- [X] T021 - Add the forbidden-imports CI guard and scope the legacy T003 encoder removal
- [X] T012 - Implement the reflection-free syntax layer: single-pass `Valid` and the tokenizer
- [X] T020 - Add the CI workflow (verify, commit-message, branch-flow)
- [X] T011 - Amend the constitution, record the architecture pivot, and reset the task registry
- [X] T001 - Deep research of the inner construction of `encoding/json` and `mailru/easyjson`

## Retired

### General

- [~] T002 - Define the core public API surface (superseded by the compile-time-enforced API frozen in T011)
- [~] T003 - Implement the encoder core (superseded: reflection-first; replaced by T013)
- [~] T004 - Implement the decoder core (superseded: replaced by T014)
- [~] T005 - Implement the streaming and token API (superseded: folded into T017)
- [~] T006 - Implement indentation support (superseded: folded into T017)
- [~] T007 - Build the benchmark harness (superseded: folded into T013/T019)
- [~] T008 - Allocation reduction pass (superseded: replaced by T018)
- [~] T009 - Performance parity gate (superseded: replaced by T019)
- [~] T010 - Restructure the module (superseded: the layout is redefined by the pivot)
