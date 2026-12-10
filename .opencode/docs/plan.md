# Plan

Implementation decisions and plans for this project. Task status lives in
`.opencode/docs/tasks.md`, not here.

## 2026-11-30 — Bootstrap qi-json2 and define the implementation approach

**Goal.** Build `qi-json2` — a Go library for JSON serialization/deserialization
(marshaling/unmarshaling) that is SPEED-first and exposes an `encoding/json`-
compatible API.

**Source.** `description.md`. The file is deleted after this plan and the task
registry captured its requirements; the requirements are reproduced below so
nothing is lost.

### Requirements captured from `description.md`

- **No external dependencies** (standard library only for the runtime path).
- **`encoding/json`-compatible exposed API.**
- **SPEED is the first and primary value and goal:**
  - must be **faster than `encoding/json`**;
  - **comparable in performance to `mailru/easyjson`**;
  - **less (or zero) allocations** — or fewer than `encoding/json` — when this
    does not decrease speed;
  - **benchmarks with the called/comparison libraries are required** in testing,
    and must move with each task implementation.
- **Semantics identical or nearest to `encoding/json`** — streaming,
  `MarshalIndent`-ish methods, use for network data serialization/deserialization.
- **No `reflect` usage, or a very limited one**, if compatible with the speed goal.

### Approach

- Treat `encoding/json` as the behavioral contract: mirror its public surface
  (`Marshal`/`Unmarshal`, `MarshalIndent`-style methods, `Encoder`/`Decoder`,
  token/streaming API) and its observable semantics.
- Reach the speed goal with static, generated code paths over reflection:
  - start from a **deep study of the reference implementations** (see research
    targets below) before writing any code;
  - exploit Go 1.24+ standard-library capabilities (e.g. type/escape analysis
    friendly layouts, buffer pooling with `sync.Pool`, unsized/pre-sized
    buffers) rather than external helpers;
  - minimize (ideally eliminate) reflection on hot paths.
- **Benchmark gates at every task**: every encode/decode task ships benchmarks
  comparing against both `encoding/json` and `mailru/easyjson`, plus allocation
  counts. `mailru/easyjson` is a benchmark/test-only reference and must never be
  imported by the library's runtime code.
- Verification order: `make verify` (test → fmt-check → vet → lint) plus the
  task's benchmarks.

### Research targets (the "two libs" from the description)

- **`encoding/json`** — the standard-library baseline (semantics + API contract).
- **`mailru/easyjson`** — the performance reference (codegen-based approach).

### Actions

- Scaffolded the project tree and state files (constitution, README, Makefile,
  `.gitignore`, `.qi-project.yaml`, `go.mod`).
- Recorded the requirement-derived task registry in `.opencode/docs/tasks.md`.
- Deleted `description.md` after capture.

List of tasks: T001, T002, T003, T004, T005, T006, T007, T008, T009.

## 2026-11-30 — Detailed plan for T002–T009 (informed by T001)

**Source.** `docs/research/t001-json-internals.md` (T001, completed). This section
sequences T002–T009; task status stays in `.opencode/docs/tasks.md` (this log
carries rationale only).

### Architecture decision — codegen vs reflection (from T001 §5)

**Hybrid: generated fast paths + reflection fallback.** Adopt build-time code
generation (à la easyjson) for the steady-state hot paths of user types, but
(a) generated code reproduces `encoding/json` **v1** observable semantics
exactly, and (b) a `reflect`-based generic path remains the fallback for types
without a generated specialization and for `any`-interface decoding (§VI:
reflection stays off the hot path and its residual cost is measured). The
generator is a **build-time** tool using stdlib `go/ast`/`go/types` only; §V
constrains the runtime path, not the generator. Rationale: T001 §2/§5.1 —
easyjson's speed comes partly from semantics we are forbidden to change (float
`'g'` formatting, case-sensitive keys, `unsafe`, third-party runtime deps), so
pure codegen-with-divergence is not viable; T001 §4 — the stdlib v2 itself keeps
reflection but pushes type logic into build-once closures, a middle ground.

### Dependency / ordering summary

- **Sequential spine:** T002 → (T003 ∥ T004) → T005 → T008 → T009.
- **T002 blocks everything:** it pins the v1 API + semantics contract (tests)
  that T003–T009 implement and measure.
- **T003 (encoder) and T004 (decoder) are parallelizable** after T002 (disjoint
  encode/decode code); the shared writer/scanner/buffer types must land first
  (defined in T002's layout) to avoid merge conflicts.
- **T007 (benchmark harness) is load-bearing** (§VII): a minimal harness must
  land with T003 so each encode/decode task can ship its mandatory gate
  (benchmarks vs **both** libs); T007 consolidates it and can proceed in
  parallel with T003/T004.
- **T005 (streaming) depends on** T003 + T004; **T006 (indent) depends on** T003
  + the scanner/reformat layer.
- **T008 depends on** T003–T006 complete + the T007 harness; **T009 depends on**
  T008.

```
T002 ─┬─ T003 ─┬─ T005 ─┐
      │        ├─ T006 ─┤
      ├─ T004 ─┘        ├─ T008 ─ T009
      └─ T007 ──────────┘
```

> **Gap found.** `Makefile` lists `bench`, `fuzz`, `generate` in `.PHONY` but
> defines **no recipes** for them, so `make bench`/`make generate` currently
> fail. T007 must add the `bench` target; the codegen work in T003/T004 must add
> `generate`.

### T002 — Public API surface & package layout

1. **Objective.** Pin the `encoding/json`-compatible public API and package
   layout in tests, and fix the codegen-vs-reflection boundary.
2. **In scope.** Signatures for `Marshal`/`Unmarshal`/`MarshalIndent`, `Encoder`/
   `Decoder`, `RawMessage`, `Number`, `Token`/`Delim`, `Compact`/`Indent`/
   `HTMLEscape`, `Marshaler`/`Unmarshaler`/`TextMarshaler`/`TextUnmarshaler`;
   package split (syntax/scanner, encode, decode, stream, indent, codegen).
   **Out of scope.** Any performance tuning.
3. **Dependencies.** None; blocks T003–T009. Must resolve T001 §5 open questions
   on how far v1 quirks are reproduced.
4. **Deliverable.** An API-freeze test suite + `doc.go` + package skeleton; a
   written decision on the generated-vs-reflected boundary.
5. **Acceptance criteria.** Tests express v1 semantics: HTML-escaping default-on
   for `Marshal`, `,string`, embedded-field dominance, `Number`, float `'f'`/`'e'`
   cutoffs, case-insensitive field match, map-key sorting; the exported surface
   compiles and is drop-in shaped; no reflection on the generated hot path.
6. **Verification.** `make verify`; `go doc github.com/qi-lore/qi-json2`.
7. **Risks / notes.** T001 §5.2/§5.3: must NOT adopt easyjson's divergences
   (float `'g'`, no case-fold, `unsafe`). Open question: the reflection-fallback
   boundary and whether it costs a hot-path branch (T001 §5 Risks).

### T003 — Encoder core for Go native types

1. **Objective.** Implement the generated (plus fallback) encoder core for Go
   native types.
2. **In scope.** bool/int/uint/float/string/`[]byte`/slice/array/map/struct/ptr/
   interface via an append-oriented writer; v1 float `'f'`/`'e'` cutoffs;
   `safeSet`/`htmlSafeSet` escaping; precomputed per-field name literals; map-key
   sorting; cycle detection. **Out of scope.** Indentation (T006) and streaming
   (T005).
3. **Dependencies.** T002; shared writer/buffer types; a minimal T007 harness for
   the §VII gate.
4. **Deliverable.** An encoder producing byte-identical output to
   `encoding/json` for the covered type set, with a generated specialization and
   a reflect fallback.
5. **Acceptance criteria.** Differential tests vs `encoding/json` on the harness
   corpus pass; benchmarks vs **both** libs exist and beat `encoding/json`;
   `b.ReportAllocs()` is reported; map output ordering matches v1.
6. **Verification.** `make verify`; `go test -bench=. -benchmem`.
7. **Risks / notes.** Reuse easyjson's chunked/size-classed buffers (T001 §2.5)
   but NOT its `'g'` float format; map-key sort is a known allocation cost
   (T001 §1.2).

### T004 — Decoder core for Go native types

1. **Objective.** Implement the generated (plus fallback) decoder core for Go
   native types.
2. **In scope.** Single-pass decode with scanner validation; literal rescan;
   zero-copy unescaped strings; generated `switch key` dispatch **plus a folded
   match** for case-insensitivity; `any`-interface fast paths; `Number`; overflow
   checks; accumulated (non-fatal) errors. **Out of scope.** Streaming token API
   (T005).
3. **Dependencies.** T002; the scanner package; a minimal T007 harness.
4. **Deliverable.** A decoder that accepts v1-valid input identically to
   `encoding/json` and rejects invalid input identically.
5. **Acceptance criteria.** Differential + negative tests vs `encoding/json`
   pass; benchmarks beat `encoding/json`; allocations reported;
   case-insensitive field matching preserved.
6. **Verification.** `make verify`; `go test -bench=. -benchmem`.
7. **Risks / notes.** v1's double scan is removed (T001 §1.3/§5.3) but invalid
   input must still be rejected; folded matching adds cost vs easyjson's
   case-sensitive switch.

### T005 — Streaming and token API

1. **Objective.** Implement the v1-compatible `Encoder`/`Decoder`/`Token`/`Delim`
   surface.
2. **In scope.** `Decoder` buffering/refill, `Token()`/`More`/`InputOffset`/
   `Buffered`/`UseNumber`/`DisallowUnknownFields`; `Encoder` with `SetIndent`/
   `SetEscapeHTML` and newline-per-value; `RawMessage`. **Out of scope.** No
   net-new surface beyond v1.
3. **Dependencies.** T003 and T004.
4. **Deliverable.** Streaming/token behaviour identical to `encoding/json`.
5. **Acceptance criteria.** Differential tests over token streams and
   `json.Decoder` usage pass; `net/http`-style `Decode`/`Encode` round-trips
   match.
6. **Verification.** `make verify`; `go test -run 'Stream|Token'`.
7. **Risks / notes.** T001 §5.4 — the v1 surface is the pinned contract;
   easyjson has no compatible generic token API, so parity here is our own.

### T006 — MarshalIndent / indentation

1. **Objective.** Implement `MarshalIndent`, `Indent`, `Compact`, `HTMLEscape`.
2. **In scope.** Scanner-driven reformatting, depth-inserted whitespace,
   empty-container suppression, growth heuristic. **Out of scope.** —
3. **Dependencies.** T003 (+ the scanner/reformat layer).
4. **Deliverable.** Byte-identical formatting to `encoding/json`.
5. **Acceptance criteria.** Differential formatting tests (nested, and empty
   `{}`/`[]` suppressed) pass.
6. **Verification.** `make verify`; targeted indent tests
   (`go test -run 'Indent|Compact|HTMLEscape'`).
7. **Risks / notes.** Must match v1's `indentGrowthFactor`/empty-container rules
   (T001 §1.5).

### T007 — Benchmark harness vs encoding/json and mailru/easyjson

1. **Objective.** Build a reproducible harness comparing against **both**
   `encoding/json` and `mailru/easyjson` on identical inputs.
2. **In scope.** Corpora (twitter-status-like, big marshal, small request);
   throughput + `b.ReportAllocs()`; adding the missing `bench` recipe to the
   `Makefile`. **Out of scope.** Perf tuning (T008).
3. **Dependencies.** T002; runs in parallel with T003/T004.
4. **Deliverable.** `bench_test.go` + a working `make bench`; `mailru/easyjson`
   as a **test-only** dependency (§V), never imported by runtime code.
5. **Acceptance criteria.** Runs both reference libs; reports ns/op and
   allocs/op for all three; identical input data across libs.
6. **Verification.** `make bench`; `go test -bench=. -benchmem`.
7. **Risks / notes.** easyjson needs its own codegen for its bench types (an
   extra build step); keep it entirely in test scope. T001 §5.6 — this harness
   makes T008/T009 gates objective.

### T008 — Allocation reduction pass

1. **Objective.** Drive allocations to zero (or fewer than `encoding/json`)
   without reducing speed.
2. **In scope.** Pooled encoder/decoder state; size-classed `sync.Pool` buffers;
   no allocation for unescaped strings; map-sort avoidance where semantics allow;
   utilization-aware pooling. **Out of scope.** Any semantics change.
3. **Dependencies.** T003–T006 complete + the T007 harness.
4. **Deliverable.** Measured allocation reduction with no throughput regression.
5. **Acceptance criteria.** Zero steady-state allocation on the covered encode
   paths; ≤ `encoding/json` elsewhere; no ns/op regression vs the pre-pass
   baseline.
6. **Verification.** `make verify`; `go test -bench=. -benchmem` before/after.
7. **Risks / notes.** T001 §1.6/§5.5; naive pooling can pin large buffers — adopt
   v2's utilization/strike logic (T001 §4).

### T009 — Performance parity gate & report

1. **Objective.** Prove faster than `encoding/json` and comparable to easyjson,
   and validate network-serialization semantics parity.
2. **In scope.** A committed benchmark report (throughput + allocations) and
   semantics-parity validation (streaming/network encode–decode round-trips).
   **Out of scope.** New features.
3. **Dependencies.** T008.
4. **Deliverable.** Committed benchmark report + parity-validation tests.
5. **Acceptance criteria.** Faster than `encoding/json` on every harness case;
   within a comparable margin of easyjson; allocations ≤ `encoding/json`; the
   §VII gate passes.
6. **Verification.** `make verify`; `make bench`.
7. **Risks / notes.** T001 §5 — easyjson's residual edge (zero-copy lexer,
   chunked buffers) is documented as a gap rather than closed by diverging from
   v1 semantics.

List of tasks: T002, T003, T004, T005, T006, T007, T008, T009.

## 2026-11-30 — T002 executed: frozen public API surface (reduced core)

**Task.** T002 — core public API surface & package layout. Branch
`feature/t002-public-api-surface` (from `dev`).

**Decision — surface scope.** The exposed API is an `encoding/json`-compatible
*core*, deliberately **not** an entity-for-entity duplicate of the standard
library. Frozen surface: `Marshal`, `MarshalIndent`, `Unmarshal`, `Valid`; the
interfaces `Marshaler`, `Unmarshaler`, `TextMarshaler`, `TextUnmarshaler`;
`Encoder` (`NewEncoder`/`Encode`/`SetIndent`) and `Decoder`
(`NewDecoder`/`Decode`); `RawMessage` and `Number`; and the error types
`MarshalerError`, `UnmarshalTypeError`, `SyntaxError`, `InvalidUnmarshalError`.
Omitted on purpose (not stubbed): the token API (`Token`/`Delim` and the
secondary `Decoder`/`Encoder` methods) and the reformat helpers
`Compact`/`Indent`/`HTMLEscape`; they are added only if a concrete need arises.

**Decision — implementation.** T002 is a compilable skeleton: the exported
symbols exist with stub bodies (zero value plus an unexported sentinel error),
and `api_test.go` pins the surface with compile-time shape assertions only (no
behavioural tests). No `encoding/json` import anywhere, production or test.

**Open item.** The error-type `Type` fields are declared `any` (reflection
avoided on request); exact standard-library parity for those fields later means
`reflect.Type` — reconcile before T004.

**Verification.** `go build ./...`, `gofmt -l`, `go vet`, and
`golangci-lint run` (v2.15.0; the v1.64.8 on `PATH` cannot decode go1.27 export
data) all pass; the `encoding/json` grep is empty.

## 2026-11-30 — T003 executed: encoder core + nested benchmark module

**Task.** T003 — encoder core for Go native types. Branch
`feature/t003-encoder-core`, commit `405e985`
(`feat(encode): implement the encoder core and isolate the benchmark harness`).

**What shipped.** `Marshal` now produces output byte-identical to
`encoding/json` (v1) for the covered Go type set, via a reflection-driven generic
encoder plus a build-time code-generated specialization (`internal/codegen` →
`encode_generated.go`). `MarshalIndent` remains a stub (T006); decoding remains
T004.

**Decision — v1 contract pinned via `GOEXPERIMENT=nojsonv2`.** `encoding/json` is
the behavioural contract and the plan pins its **v1** semantics. go1.27 enables
the jsonv2 implementation by default (verified: the `encoding/json` v1 files
carry `//go:build !goexperiment.jsonv2`, and the go directive in `go.mod` does
NOT select the implementation — only the build-time experiment does). The root
`Makefile` therefore exports `GOEXPERIMENT=nojsonv2` (overridable) so the
differential tests and the benchmark baseline stay on v1. The tests also pass
under the jsonv2 default: the three cases where v1 and v2 diverge (invalid
UTF-8, `MarshalerError` type name, empty `RawMessage`) assert the pinned v1
expectation behind a `v1EncodingJSON` guard. Known risk: `nojsonv2` is a
*negative* experiment flag and would break if a future Go removes the v1
implementation.

**Decision — benchmark harness in a nested module.** The cross-library harness
lives in its own nested module `github.com/qi-lore/qi-json2/bench` (its own
`go.mod`/`go.sum`), so the shipped `github.com/qi-lore/qi-json2` module keeps
**zero external dependencies** (`go list -deps` shows no easyjson; the root
`go.sum` is gone). `mailru/easyjson` is imported only by the bench module.
`bench/` holds `model.go`, a committed generated `model_easyjson.go`
(`-no_std_marshalers`), `bench_test.go`, an `agree_test.go` parity gate, and a
`README.md`. `make bench` runs the nested module; `make verify`/`test` stay
root-module only.

**Note for T007.** The bench harness seed now exists in `bench/` (marshal-only,
two shapes). T007 should extend it (more shapes, both directions) rather than
create it from scratch, and the `bench` Makefile recipe is already present.

## 2026-11-30 — T010 executed: cmd/ + internal/ + root facade restructure

**Task.** T010 — restructure the module into the idiomatic layout. Branch
`chore/t010-package-restructure`, commit `c373823`
(`refactor(layout): move implementation to internal/json and reduce the root to a facade`).

**What shipped.** Every `package main` now lives under `cmd/`, the
implementation lives under `internal/`, and the root package `json` is a thin
facade over it. Pure structural refactor: no behavioural change.

- **`internal/json` (package `json`)** — the former root package, moved
  verbatim. The package is deliberately named `json` (not `encode`) so that
  `reflect`-rendered type names in `encoding/json`-compatible error messages
  read `json.X` exactly like the standard library's own types; the moved files
  are byte-identical to their previous versions.
- **`cmd/codegen` (package `main`)** — the build-time generator, moved from
  `internal/codegen`. It emits `package json` and the header
  `// Code generated by cmd/codegen from internal/json/encode_gen.go`.
- **`json.go` (root)** — the public facade: type aliases for the twelve exported
  types and one-line wrappers for the six exported functions, re-exporting
  `internal/json`. Aliases preserve type identity, method sets and
  `errors.As`/`errors.Is` across the boundary.
- **`doc.go` (root)** — rewritten package-layout section; `internal/json/doc.go`
  added. **`Makefile`** `generate` target repointed at `cmd/codegen` and
  `internal/json`.

**Decision — the whole public surface moves to `internal/json`; the root is a
pure facade.** The earlier sketch kept the not-yet-implemented surface
(`Unmarshal`, `Valid`, `MarshalIndent`, the `Encoder`/`Decoder` stubs) declared
at the root. That was superseded: because the facade imports `internal/json`,
the internal package cannot import the root, so every symbol the implementation
references must live internally. All of package `json` therefore moved to
`internal/json`, and the root is only aliases, wrappers and docs. The stubs
travel with it and will be relocated to their own internal packages by
T004/T005/T006.

**Decision — the internal package is named `json`, not `encode`.** A type alias
preserves identity and method sets but not the declaring package name that
`reflect` reports. With the implementation in a package named `encode`,
`MarshalerError` for an empty `RawMessage` rendered `encode.RawMessage` instead
of the standard library's `json.RawMessage`. Naming the internal package `json`
makes `reflect` render `json.X` by construction, so no name-rewriting machinery
is needed and the message stays byte-identical to `encoding/json`. (Verified: a
`package json` may import another `package json`; the facade imports it as
`impl`.)

**Constraint.** Pure refactor: no behavioural change. `api_test.go` compiles
unchanged (the API freeze gate); the T003 differential/parity tests and
benchmarks pass identically.

**Verification.** `make verify` passes (`0 issues`); `api_test.go` unchanged;
the differential and codegen tests pass; `make generate` is idempotent; `make
bench` shows qi-json2 still faster than `encoding/json`; the root module keeps
zero external dependencies and `internal/json` does not import `encoding/json`.

**Branch.** `chore/t010-package-restructure`, stacked on
`feature/t003-encoder-core` (not yet merged into `dev`), because the restructure
operates on T003's code.

## 2026-11-30 — Architecture pivot: compile-time-enforced, reflection-free (supersedes the T002–T009 plan)

**Decision.** qi-json2 abandons the `encoding/json`-compatible, `any`-based API
and adopts the **compile-time-enforced, reflection-free** model (the model used
by both `mailru/easyjson` and the frozen first project `qi-json` v0.5.5). The
entry points take typed interfaces (`Marshaler`/`Unmarshaler`), not `any`; there
is no runtime fallback.

**Why.** `Marshal(v any)` erases the static type, so the only way to walk an
arbitrary value at runtime is reflection — and reflection is exactly what makes
`encoding/json` slow. `any` and "no reflection" are mutually exclusive. Speed is
the first goal, so the API is constrained to typed interfaces and the compiler
enforces what can be encoded or decoded.

**Evidence (verified against sources).**

- `mailru/easyjson` v0.9.2 `helpers.go`: `Marshal(v Marshaler)` and
  `Unmarshal(data []byte, v Unmarshaler)` — typed interfaces, no runtime
  fallback, no reflection in the dispatch; reflection lives only in `gen/`.
- frozen `qi-json` v0.5.5: zero `reflect`/`unsafe`/`encoding/json` imports in the
  shipped module; dispatch by generics + interface assertions.

**Consequences.**

- Constitution amended (v2.0.0): §I (the API is compile-time-enforced, not
  `encoding/json`-compatible), §IV (correctness, not `encoding/json`
  compatibility, is the prerequisite), §V (`encoding/json` forbidden in the
  shipped module, tests included), §VI (no `reflect`/`unsafe` in the runtime).
- T002–T010 retired (superseded). T003's reflection-first encoder is superseded.
  T001 (research) remains valid.
- New task sequence: T011–T019.

**API surface (frozen by this pivot; exact shapes settled in T013/T014).**

- Interfaces: `Marshaler`, `Unmarshaler` (writer/reader-based).
- Entry points: `Marshal(v Marshaler) ([]byte, error)`,
  `Unmarshal(data []byte, v Unmarshaler) error`,
  `MarshalIndent(v Marshaler, prefix, indent string) ([]byte, error)`.
- Streaming: `Encoder`/`Decoder` (or `Writer`/`Reader`).
- Types: `RawMessage`, `Number`. Syntax: `Valid(data []byte) bool`.
- Errors: `SyntaxError`, `UnmarshalTypeError`, `MarshalerError`,
  `InvalidUnmarshalError`.
- No `any` entry points.

**Package layout.** Root package = thin facade; `internal/scanner` (syntax),
`internal/encode`, `internal/decode`; `cmd/qi-json2-gen` (build-time generator;
reflection allowed only here).

**Task sequence.**

- T011 — amend the constitution, record this decision, reset the registry.
- T012 — reflection-free syntax layer (`Valid` + tokenizer).
- T013 — reflection-free encoder core (`Writer` + `Marshaler` + native types) + benchmarks.
- T014 — reflection-free decoder core (`Reader` + `Unmarshaler` + native types) + benchmarks.
- T015 — struct binding (compile-time accessor closures).
- T016 — build-time code generator (`cmd/qi-json2-gen`).
- T017 — facade + streaming + indent.
- T018 — allocation reduction pass.
- T019 — performance parity gate vs `encoding/json` and `mailru/easyjson`.

**Branch.** `chore/t011-replan-reflection-free` (from `dev`).

## 2026-11-30 — CI added (verify + policy checks); branch protection deferred

**Task.** T020 — add the CI workflow. Branch `chore/ci-workflows`, PR #1
(`chore/ci-workflows` → `dev`).

**What shipped.** `.github/workflows/ci.yml` with three jobs:

- `verify` — `make verify` (test → gofmt → vet → golangci-lint) on Go 1.27.x
  (the toolchain the root Makefile's `GOEXPERIMENT=nojsonv2` requires). Runs on
  every push and on pull requests to `main` and `dev`.
- `commit-message` — rejects pull-request commits whose subject is not a
  Conventional Commit or whose body is empty (qi-git-policy). Runs on pull
  requests.
- `branch-flow` — enforces the two-branch integration model: only `dev` may
  target `main`, and `main` may never target `dev`. Runs on pull requests.

All three jobs pass on PR #1 (verified via the Actions run).

**Decision — required status checks (when protection is enabled).** `verify`,
`commit-message`, and `branch-flow` are the intended required status checks on
`main` and `dev`.

**Blocker — branch protection deferred.** Branch protection cannot be enabled
yet: the `qi-lore` org is on the free plan and `qi-json2` was private, and both
branch-protection rules and rulesets require GitHub Team (or Pro) for private
repositories. The user is switching the repository to public and will apply
protection later ("CI only for now"). Separately, the current fine-grained PAT
lacks the `Administration` permission, so branch-protection writes are not
possible from the tooling until that is granted.

**Branch-protection spec to apply later** (on `main` and `dev`): require a pull
request before merging; require the status checks `verify`, `commit-message`,
`branch-flow`; require conversation resolution; disallow force pushes; disallow
deletions.

## 2026-11-30 — T012 executed: reflection-free syntax layer

**Task & branch.** T012 — reflection-free syntax layer: single-pass `Valid` and
the tokenizer. Branch `feature/t012-reflection-free-syntax-layer` (from `dev`).

**What shipped.** New `internal/scanner` (package `scanner`): `valid.go`
(`Valid` plus the internal `validate` core); `scan.go` (the single-pass validator
state machine, scalar scanners, whitespace/string-stop lookup tables, a SWAR
word-at-a-time string fast path, and an `Error` type carrying `Offset int64` plus
a message); `token.go` (a pull-based `Tokenizer`: `NewTokenizer`/`Peek`/`Read*`/
`Begin*`/`End*`/`Skip`/`Offset`/`Err`, with a `Kind` taxonomy and an inline +
overflow frame stack); `doc.go`. `internal/json/valid.go` now delegates `Valid`
to `scanner.Valid`, and a new root `valid_test.go` exercises it through the
facade.

**Decisions.** The validator is single-pass with an explicit container stack held
inline (32 levels) and grown on the heap beyond; `Valid` imposes no nesting depth
limit and does not validate UTF-8 (a documented divergence from
`encoding/json`). `Tokenizer` is slice-backed only; `io.Reader` streaming/refill
is deferred to T017. `scanner.Error` (offset + message) is mapped to the public
`SyntaxError` by T014/T017.

**§VI compliance fix (rework round).** The first cut imported `encoding/binary`
for the SWAR word load; because `encoding/binary` imports `reflect`, that pulled
`reflect` into the linked runtime (verified: `reflect.init`/`inittask`/type
descriptors retained), violating constitution §VI. Replaced with an in-package
`load64` byte-assembly helper; the scanner's only direct import is now `strconv`,
and the linked binary retains no `reflect` symbols.

**Verification.** `make verify` passes (`0 issues`); `internal/scanner` coverage
98.1%; `go test -fuzz FuzzValid` passes; randomized differential tests pin the
SWAR fast path to byte-at-a-time references; no `reflect`/`unsafe`/`encoding/json`
in the package; `go list -deps ./internal/scanner` has no `reflect`.

**Out of scope / notes.** The legacy `internal/json` reflection encoder (T003)
and its tests still use `reflect`/`encoding/json`; their removal belongs to
T013/T014/T017. No benchmarks shipped (T012 adds syntax validation, not
encode/decode; §VII's comparison targets are inadmissible in the shipped module)
— performance measurement stays with T018/T019.
## 2026-11-30 — T021 executed: forbidden-imports CI guard + legacy-removal scoping

**Task.** T021 — add the forbidden-imports CI guard and scope the removal of the
superseded T003 reflection encoder.

**Gap found.** The architecture pivot (see the 2026-11-30 pivot section) marked
T003 "superseded" but never explicitly assigned the *removal* of its reflection
encoder or of its `encoding/json`-importing tests. Those artifacts therefore
survived as live §V/§VI violations: `internal/json/encode_core.go`,
`encode_fields.go`, `encode_gen.go`, `encode_generated.go` (all `reflect`) and
the `encoding/json`-importing tests `internal/json/encode_gen_test.go` (also
`reflect`) and the root `encode_test.go` (also `encoding/json`). T012 (syntax
layer) correctly stayed in scope and did not touch them.

**Decision — scope the removal.** The legacy reflection encoder
(`internal/json/encode_core.go`, `encode_fields.go`, `encode_gen.go`,
`encode_generated.go`) and the `encoding/json`-importing tests
(`internal/json/encode_gen_test.go`, root `encode_test.go`) are deleted by
**T017** — not T013 — because the legacy encoder is still the live `Marshal(any)`
implementation until the facade switches to the typed API at T017; T013/T014
provide the reflection-free replacements that make the old code removable.
`cmd/codegen/main.go`'s `reflect` import is **allowed** by §VI (build-time
generator, never imported by the runtime).

**Decision — CI guard.** A new job `forbidden-imports` in
`.github/workflows/ci.yml` runs `scripts/check-forbidden-imports.sh` (pure shell
+ awk, no toolchain). It scans every tracked shipped `.go` file (excluding the
nested `bench/` module) for import specs of `reflect`, `unsafe` or
`encoding/json` and fails on any file not in a **transitional allowlist**. The
allowlist currently holds `cmd/codegen/main.go` (generator, §VI-permitted) and
the six legacy T003 files (removed by T017). It is **self-shrinking**: a stale
entry (file gone, or no longer importing a forbidden package) fails the check, so
the list cannot silently rot. The job is added to the intended required status
checks (`verify`, `forbidden-imports`, `commit-message`, `branch-flow`).

**Note.** T016 renames the generator to `cmd/qi-json2-gen`; the stale-entry check
will then force the allowlist's generator path to be updated.

**Verification.** The guard passes on the current tree; a synthetic `reflect`
import fails it (exit 1); a stale allowlist entry fails it (exit 1); the `doc.go`
comment that merely mentions `encoding/json` does not false-positive; the
workflow YAML parses with jobs `verify, forbidden-imports, commit-message,
branch-flow`.

## 2026-11-30 — T013 executed: reflection-free encoder core

**Task & branch.** T013 — reflection-free encoder core (`Writer` + `Marshaler` +
native types). Branch `feature/t013-reflection-free-encoder-core` (from `dev`).

**What shipped.** New shipped package `internal/encode` (package `encode`), the
reflection-free successor to the superseded T003 reflection encoder:

- `writer.go` — the append-oriented `Writer`: the native-type write paths
  (`WriteNull`, `WriteBool`, `WriteInt`, `WriteUint`, `WriteFloat32`/`WriteFloat64`,
  `WriteString`, `WriteBytes`), container framing (`BeginObject`/`EndObject`/
  `BeginArray`/`EndArray`/`Key`) with automatic comma and key separation, a sticky
  error, and v1 float `'f'`/`'e'` cutoffs.
- `escape.go` — `appendQuoted`: encoding/json-matching string escaping
  (`safeSet`/`htmlSafeSet`, short escapes, `\u00XX` control bytes, U+2028/U+2029,
  invalid-UTF-8 → `\ufffd`).
- `marshal.go` — the `Marshaler` interface and `Marshal(v Marshaler) ([]byte, error)`
  over a `sync.Pool` of Writers; a fresh copy is returned.
- `doc.go` — package doc.

The T013 gate lives in the nested, non-shipped `bench/` module: hand-written
reflect-free `EncodeJSON` accessors (`bench/native.go`, the shape T016 will
generate), benchmarks against `encoding/json` and `mailru/easyjson` with
`b.ReportAllocs()`, and `TestNativeCodecsAgree` asserting byte-identical output
across all three codecs.

**Decision — the `Marshaler` method is `EncodeJSON(*Writer) error`, not
`MarshalJSON`.** `go vet`'s `stdmethods` check rejects a `MarshalJSON` whose
signature is not `MarshalJSON() ([]byte, error)`, and `make verify` must pass. The
pivot froze the interface name (`Marshaler`), not the method name; `EncodeJSON`
also pairs with the forthcoming `DecodeJSON` (T014). The interface is
compile-time enforced, so no reflection is involved.

**Scope.** Native-type encoding plus container framing only. Struct binding
(T015), the generator (T016), and the facade wiring (T017) — plus maps, cycle
detection, `,string`, indent and streaming — are out of scope. The legacy
`internal/json` reflection encoder and its `encoding/json`-importing tests remain
in place; their removal belongs to T017. `internal/encode` is not yet imported by
the shipped facade — only by the bench module — until T017.

**Verification.** `make verify` passes (`0 issues`); `internal/encode` is at 100.0%
statement coverage and is `-race` clean; no `reflect`/`unsafe`/`encoding/json`
import in the new source (`scripts/check-forbidden-imports.sh` green);
`go list -deps ./internal/encode` shows no `reflect` and no `encoding/json` (the
`unsafe` entry matches the pre-existing `internal/scanner` baseline). `make bench`
passes: on the covered cases qi-json2 is faster than `encoding/json` (Message 606
vs 678 ns/op; Small 77 vs 107 ns/op) and on par with `easyjson` (Message 599,
Small 81) with fewer allocations (1 vs 5/2).

## 2026-12-01 — T014 executed: reflection-free decoder core

**Task & branch.** T014 — reflection-free decoder core (`Reader` + `Unmarshaler` +
native types). Branch `feature/t014-reflection-free-decoder-core` (from `dev`).

**What shipped.** New shipped package `internal/decode` (package `decode`), the
reflection-free successor to the superseded reflection decoder:

- `reader.go` — the `Reader` mirroring the `Writer`: native-type readers
  (`ReadNull`, `ReadBool`, `ReadInt`/`ReadUint` with range checks,
  `ReadFloat32`/`ReadFloat64`, `ReadString`), container framing
  (`BeginObject`/`EndObject`/`BeginArray`/`EndArray`) with key/value validation,
  member iteration (`Key`, `More`), `IsNull`, `Skip`, `Reset` and a sticky error.
  It drives `internal/scanner`'s `Tokenizer` for single-pass, syntax-validated
  parsing and adds a frame stack giving the same misuse contract as `Writer`.
- `unquote.go` — string unescaping matching `encoding/json` (short escapes,
  `\uXXXX`, surrogate pairs, lone/unpaired surrogates → U+FFFD, invalid UTF-8 →
  U+FFFD) with a plain-string fast path.
- `unmarshal.go` — the `Unmarshaler` interface (`DecodeJSON(*Reader) error`,
  pairing with T013's `EncodeJSON`) and `Unmarshal(data, v)` (nil check, sticky
  error, exact-consume of one top-level value).
- `errors.go` — `TypeError{Value,Target,Offset}`, the decode counterpart to
  `UnmarshalTypeError`; the facade maps it and fills in the Go type.
- `doc.go` — package doc.

The T014 gate lives in the nested, non-shipped `bench/` module: hand-written
reflect-free `DecodeJSON` accessors (`bench/native_decode.go`, the shape T016
generates), `BenchmarkUnmarshal{Message,Small}Native` vs `encoding/json` and
`mailru/easyjson` with `b.ReportAllocs()`, and `TestNativeDecodeAgree` asserting
identical decoded values across all three codecs.

**Decision — `Unmarshaler`'s method is `DecodeJSON(*Reader) error`,** pairing with
`EncodeJSON` and avoiding `go vet`'s `stdmethods` check on a non-standard
`UnmarshalJSON` signature (the pivot froze the interface name, not the method
name). Compile-time enforced, so no reflection.

**Decision — error mapping deferred to T017.** `Reader` does not import
`internal/json` (avoids the T017 cycle), so syntax errors surface as
`scanner.Error` and type mismatches as `decode.TypeError`; T017 maps both to the
public error types.

**Scope.** Native-type decoding plus container framing. Struct binding (T015),
the generator (T016), facade/streaming (T017), indent, maps, cycle detection and
`,string` are out of scope. The legacy `internal/json` reflection decoder and its
`encoding/json`-importing tests remain; their removal belongs to T017.

**Known deviation — null-as-zero for pre-populated targets.** A scalar `Read*`
treats JSON `null` as the zero value (matching `encoding/json` for a fresh
target); for a pre-populated target this differs from `encoding/json`'s "leave
unchanged". The binding layer (T015) can use `IsNull` if exact preservation is
needed.

**Verification.** `make verify` passes (`0 issues`); `internal/decode` is at
91.5% statement coverage and is `-race` clean; no `reflect`/`unsafe`/
`encoding/json` import in the new source (`scripts/check-forbidden-imports.sh`
green); `go list -deps ./internal/decode` shows no `reflect` and no
`encoding/json`. `make bench` passes: qi-json2 decodes faster than
`encoding/json` (Message 1710 vs 3561 ns/op; Small 304 vs 478 ns/op) and the
cross-codec agreement test passes. Allocations exceed `encoding/json` on decode
(Message 36/1728 B vs 24/912 B), deferred to the T018 allocation pass.

## 2026-12-01 — T015 executed: reflection-free struct binding helper layer

**Task & branch.** T015 — struct binding layer (compile-time accessor closures).
Branch `feature/t015-struct-binding-layer` (from `dev`), commit `320abaf`.

**What shipped.** New shipped package `internal/bind` (package `bind`), the
non-generic, reflection-free helper layer that hand-written struct accessors and
the build-time generator (T016) share on top of `internal/encode`'s `Writer` and
`internal/decode`'s `Reader`:

- `write.go` — value-only encode helpers: `WriteStringSlice`, `WriteBoolSlice`,
  `WriteInt64Slice`, `WriteUint64Slice`, `WriteFloat64Slice` (nil → `null`, else
  `[` … `]`), and `WriteStructSlice(nilSlice bool, length int, at func(int)
  encode.Marshaler)` for nested `[]T`.
- `read.go` — value-only decode helpers: `ReadStringSlice`, `ReadBoolSlice`,
  `ReadInt64Slice`, `ReadUint64Slice`, `ReadFloat64Slice` (`null` → nil, `[]` →
  non-nil empty, wrong kind → `*decode.TypeError`), and `ReadStructSlice(reset
  func(null bool), elem func() decode.Unmarshaler)` for nested `[]T`.
- `null.go` — `IfNotNull`, the null-vs-zero binding path.
- `doc.go` — package doc.

Each helper writes or reads exactly one JSON value (an array or `null`); the
object key stays with the caller (`Writer.Key` / `Reader.Key` + `switch`), so a
helper is never tied to a member name.

Hand-written reference accessors using the helpers (the shape T016 emits) live in
`internal/bind/accessor_test.go`: a representative `record` (scalars + `[]string`
+ `[]item` + one `,omitempty`-style string) implementing `encode.Marshaler` and
`decode.Unmarshaler`, with round-trip, nil/empty/null and error-path tests.

**Decision — non-generic leaf helpers with compile-time accessor closures
(§XII).** The package takes no type parameters and uses no `reflect`, `unsafe` or
`encoding/json`; it imports only `internal/encode` and `internal/decode`. A
non-generic helper cannot name a nested element type, so the nested-slice helpers
take caller-supplied closures — `at func(int) encode.Marshaler` to write element
`i`, and `reset func(null bool)` / `elem func() decode.Unmarshaler` to prepare and
append decoded elements. These are compile-time accessors resolved by the
compiler, not a runtime type switch, and no v1 `Field[T]`/`Schema[T]` binding
table is used — the §XII dead end is avoided.

**Decision — null-vs-zero at the binding layer, not the core.** `Reader.Read*`
yields the zero value on JSON `null` (T014's documented divergence); `IfNotNull`
restores `encoding/json` v1's "null leaves a non-pointer scalar/struct member
unchanged" semantics at the binding layer, using `Reader.IsNull`. Slices and the
nested-struct slice reset to nil on `null` (`ReadStructSlice` `reset(true)`).

**Scope.** The helper layer only. The generator (T016), the public facade and
streaming/indent (T017), maps, cycle detection and `,string` are out of scope.
The legacy `internal/json` reflection encoder/decoder and its
`encoding/json`-importing tests remain (removed by T017).

**Verification.** `make verify` passes (`0 issues`); `internal/bind` is at 82.8%
statement coverage and `-race` clean; `scripts/check-forbidden-imports.sh` green;
`go list -deps ./internal/bind` shows no `reflect` and no `encoding/json`. The
§VII gate lives in the nested `bench/` module: an `internal/bind`-based codec
(`bench/bind.go`) with encode and decode benchmarks vs `encoding/json` and
`mailru/easyjson` (`b.ReportAllocs`) and a three-way agreement test
(`TestBindCodecsAgree`). `make bench` passes with no regression vs
`encoding/json` (Marshal Message 761 vs 834 ns/op; Unmarshal Message 1732 vs 3574
ns/op); decode allocations match the T014 native baseline (36/1728 B) and remain
deferred to the T018 allocation pass.

**Note for T016.** The `bind` helpers are the leaf layer the generator should emit
against; the closures it synthesises for `[]T` members carry a small indirection
cost vs the fully inlined `bench/native.go` accessor (Marshal Message ≈ +145 ns/op
in a single-run sample), so the generator may inline scalar/slice paths and
reserve the closures for nested `[]T`.

## 2026-12-01 — T016 executed: build-time code generator

**Task & branch.** T016 — build-time code generator. Branch
`feature/t016-build-time-code-generator` (from `dev`), commit `cc94ebd`
(`feat(cmd): add the build-time code generator cmd/qi-json2-gen`). PR #9
(`feature/t016-build-time-code-generator` → `dev`).

**What shipped.** New `cmd/qi-json2-gen` (package `main`): CLI
`-src FILE -type NAME -out FILE`; parses with `go/parser`, finds the named struct,
emits `EncodeJSON(*encode.Writer) error` and `DecodeJSON(*decode.Reader) error`
built on `internal/encode`, `internal/decode` and `internal/bind`, formats with
`go/format`. It reproduces the hand-written reference shape in
`internal/bind/accessor_test.go` and `bench/bind.go`.

**Scope of the emitted accessors.** Exported fields; `json` tag name, `-`,
`,omitempty`; scalars (string, bool, the int/uint families, float32/float64);
scalar slices; nested `[]T` whose pointer type implements the interfaces.
Unsupported constructs (maps, arrays, pointers, interfaces, embedded fields,
`,string`, unknown tag options, nested non-slice structs, `[]int`/`[]float32`/
`[]byte`, `,omitempty` on non-strings) are a clear error and a non-zero exit — no
silent fallback.

**Decision — the generator is the only place `reflect` is allowed.** It uses
`go/parser`, `go/format` and `reflect` (struct-tag parsing only); constitution §VI
permits reflection in the build-time generator, which is never imported by the
runtime path. The generated code and the fixture import only
`internal/{encode,decode,bind}`.

**Decision — all scalar decodes go through `bind.IfNotNull`.** The reference's
`id` member is the template: a JSON null leaves a pre-populated scalar unchanged
(encoding/json v1 null-vs-zero), uniformly for every scalar.

**Decision — the fixture lives under `cmd/`, not `internal/`.** The committed
fixture package `cmd/qi-json2-gen/example` (a `Model` with scalars, `[]string`,
`[]Item` and one `,omitempty` string, plus the nested `Item`) proves the generated
accessors compile, satisfy the compile-time-enforced interfaces and round-trip. It
is deliberately kept out of the shipped library tree (`internal/`).

**Decision — the legacy generator is replaced.** `cmd/codegen`, which targeted the
superseded T003 reflection encoder removed by T017, is deleted; the `Makefile`
`generate` target is repointed to `cmd/qi-json2-gen`; the forbidden-imports
allowlist drops `cmd/codegen/main.go` and adds `cmd/qi-json2-gen/main.go`. The
guard's scan now also covers untracked files (and skips a tracked file deleted
from the working tree) so a new file is guarded before it is committed; this is a
no-op in CI.

**Verification.** `make verify` passes (`0 issues`); `go build ./...` passes;
`make generate` is idempotent (hash-identical before/after); the golden test
asserts generation equals the committed fixture byte-for-byte;
`scripts/check-forbidden-imports.sh` is green; `go test ./cmd/... ./internal/bind/...`
passes; `make bench` passes with no regression vs `encoding/json`.

**Note for T017.** Residual `cmd/codegen` mentions remain in the root `doc.go` and
in `internal/json/encode_gen.go`/`encode_generated.go`; all are part of the
superseded T003 stack that T017 deletes/rewrites (`doc.go` still describes the
pre-pivot reflection architecture). The generator hard-codes the module's
`internal/...` import paths; T017's facade may generalize that.

## 2026-12-01 — T017 executed: facade, streaming, indent, and the typed-API switch

**Task & branch.** T017 — implement the facade (`Marshal`/`Unmarshal`/`MarshalIndent`/`Encoder`/`Decoder`) plus streaming and indent; switch the entry points to the typed API and delete the legacy reflection encoder. Branch `feature/t017-facade-streaming-indent` (from `dev`).

**What shipped.** The public facade is now the pivot's compile-time-enforced, reflection-free API. `internal/json` was rewritten to delegate to the cores, and the root `json.go` is pure aliases plus one-line wrappers; there are no `any` entry points.

- Entry points: `Marshal(v Marshaler) ([]byte, error)`, `Unmarshal(data []byte, v Unmarshaler) error`, `MarshalIndent(v Marshaler, prefix, indent string) ([]byte, error)`, `Valid(data []byte) bool`; streaming `Encoder` (`NewEncoder`/`Encode`/`SetIndent`, newline-per-value) and `Decoder` (`NewDecoder`/`Decode`, buffering/refill, `io.EOF`); `RawMessage` and `Number`.
- New primitives: `internal/encode` `Writer.WriteRaw`; `internal/decode` `Reader.ReadRaw` and `Reader.Offset`; `internal/json/indent.go` (`indentBytes`, a byte-for-byte reproduction of `encoding/json`'s `Indent`).
- Error mapping (T014 deferred this to T017): `scanner.Error` → `*SyntaxError`, `*decode.TypeError` → `*UnmarshalTypeError`.
- `MarshalerError` moved to `internal/encode` (so `Marshal` can wrap without an import cycle) and re-exported through `internal/json` as a type alias. `Marshal`/`MarshalIndent`/`Encoder.Encode` now wrap the `EncodeJSON` error in a `*MarshalerError` (no double-wrap; the core errors — a nil Marshaler, an incomplete write, a sticky Writer error — are not wrapped). The message omits the `for type X` clause, since the concrete type is unavailable without reflection. `RawMessage`/`Number` return plain errors so the wrapping prefix appears exactly once.
- Deleted the legacy T003 reflection stack: `internal/json/{encode_core,encode_fields,encode_gen,encode_generated,encode_gen_test,encode_string,encode_compact}.go` and the root `encode_test.go`.
- `scripts/check-forbidden-imports.sh` allowlist shrank to only `cmd/qi-json2-gen/main.go`.
- `api_test.go` re-pinned to the typed surface; `facade_test.go` and `stream_test.go` added; the nested `bench/` module gained `facade_test.go` (MarshalIndent/round-trip/Encoder/Decoder parity and a `MarshalerError` wrapping parity check).

**Decision — `TextMarshaler`/`TextUnmarshaler` dropped.** The pivot's frozen surface lists only `Marshaler`/`Unmarshaler`; the text interfaces are not part of it.

**Verification.** `make verify` passes (`0 issues`); `go build ./...` OK; `scripts/check-forbidden-imports.sh` green; `make bench` passes with no regression vs `encoding/json` (Marshal Message 608 vs 680 ns/op; Small 76 vs 108 ns/op), comparable to easyjson. No `reflect`/`unsafe`/`encoding/json` in the shipped module.

## 2026-12-01 — T018 executed: allocation reduction pass

**Task & branch.** T018 — allocation reduction pass. Branch
`feature/t018-allocation-reduction-pass` (from `dev`).

**What shipped.** The decode path's allocations were brought to or below
`encoding/json` (v1). `internal/decode`'s `Reader.Key` now returns `[]byte` (the
decoded key, aliasing the Reader's input when no unescaping is needed); the
binding dispatches with `switch string(key)`. `internal/scanner` gained an
in-place `Tokenizer.Reset`, and `decode.Unmarshal` now pools `*Reader`s. The
`bind` slice helpers and the generated nested-slice accessor start slices at
`sliceInitCap = 4`. `cmd/qi-json2-gen` emits `switch string(key)` and the fixture
was regenerated. A new `bench/allocs_test.go` `TestDecodeAllocsParity` gate
asserts qi-json2 decodes with no more allocations than `encoding/json`.

**Decision — allocation-free key dispatch.** A Go string conversion escapes when
it is returned from a function, so a `Key() string` cannot avoid a per-key
allocation. Returning the key bytes and switching on `switch string(key)` lets
the compiler compile the conversion to a byte comparison with no allocation
(verified: `0 allocs/op`). Numbers were already allocation-free (`strconv` does
not retain the `string(b)` it is passed). The `Key()` return type is the one API
change; it is internal and pre-1.0.

**Results (`GOEXPERIMENT=nojsonv2`, `make bench`).** Unmarshal Message: 36 → 13
allocs/op (encoding/json 24), ~1716 → ~1450 ns/op. Unmarshal Small: 4 → 2
allocs/op (encoding/json 6), ~304 → ~192 ns/op. Marshal unchanged at 1 alloc/op
with no ns/op regression.

**Deviation.** An escaped string still costs two allocations (the unescape
buffer plus the string copy); the optional single-allocation escaped path was
not implemented, since the target was already met and it would add complexity.

**Verification.** `make verify` passes (`0 issues`); `go test ./... -race`
passes; `scripts/check-forbidden-imports.sh` is green; `make generate` is
idempotent; the codec-agreement tests, the generator golden test and
`TestDecodeAllocsParity` pass. A pre-existing transitive `reflect` in
`internal/encode` (via `fmt` → `internal/fmtsort`) is unchanged by T018, and the
direct-import guard stays green.

## 2026-12-01 — T019 executed: performance-parity gate

**Task & branch.** T019 — performance parity gate vs `encoding/json` and
`mailru/easyjson` with a benchmark report. Branch
`feature/t019-performance-parity-gate` (from `dev`).

**What shipped.** `bench/parity_test.go`, the T019 gate in the nested,
non-shipped `bench/` module (the sole carve-out of §V). For every encode and
decode case the harness benchmarks — ten cases: encode `Message`/`Small` ×
facade/native/bind, decode `Message`/`Small` × native/bind — `TestParityGate`
asserts qi-json2 `ns/op` < `encoding/json` `ns/op`; qi-json2 `allocs/op` ≤
`encoding/json` `allocs/op` (deterministic, `testing.AllocsPerRun`); and qi-json2
≤ 3.0× `mailru/easyjson` `ns/op` (a deliberately loose bound that catches gross
regressions only). The committed report is `docs/benchmarks.md` (three-way
throughput and allocation tables for all ten cases, the method, and the
findings).

**Decision — self-measured timing.** The gate times each codec itself with a
best-of-25 interleaved, order-rotating timer (every round times all three codecs;
the fastest round per codec is kept), so the assertion does not depend on the
harness's `-benchtime` and a slow window (a GC pause, a busy scheduler) hits all
three codecs alike. Iterations per round are calibrated to a fixed round target.

**Decision — RED evidence for the gate.** `TestParityGateNegativeControl` proves
`checkParity` rejects a synthetic case that is slower than `encoding/json`,
allocates more, or is grossly slower than easyjson — the gate's own failing test,
so it cannot silently stop rejecting regressions.

**Known limitation.** The gate is timing-based and therefore subject to machine
noise; the easyjson bound is loose on purpose. The encode-message margin against
`encoding/json` is thin (≈ 0.89×), so a small encode regression could flip the
`<` assertion — which is the point of the gate. The facade decode path
(`qi.Unmarshal`) is not benchmarked by the harness and therefore not gated;
`bench/facade_test.go` covers its correctness.

**Headline numbers (`GOEXPERIMENT=nojsonv2`, Go 1.27.x, Apple M1,
`-benchtime=1s`).** qi-json2 is faster than `encoding/json` on every case — encode
≈ 0.89–0.70× (Message 613.6 vs 678.2 ns/op; Small 76.59 vs 110.0 ns/op) and
decode ≈ 0.40× (Message 1422 vs 3593 ns/op; Small 194.7 vs 483.1 ns/op) — with
allocations at or below `encoding/json` (equal on encode, 1 vs 1; about half or
fewer on decode, 13 vs 24 and 2 vs 6). Against easyjson it is comparable: the
largest qi/easy ratio is ≈ 1.6 (decode/small), and on encode it matches easyjson's
time while allocating far fewer bytes (320 vs 1008 B/op for `Message`). This
satisfies §IV (speed first) and §VII (the mandatory benchmark gate against both
libraries).

**Verification.** `make verify` passes (`0 issues`); `make bench` passes (the
parity gate plus the comparative benchmarks);
`scripts/check-forbidden-imports.sh` is green; the diff is limited to
`bench/parity_test.go` (plus this documentation).

## 2026-12-01 — T022 executed: rewrite the README

**Task & branch.** T022 — rewrite `README.md`. Branch
`chore/t022-rewrite-readme`.

**What shipped.** `README.md` rewritten as a concise, badge-led document with
sections: intro/import, Version, Why, Install, Usage, Streaming, Code generation
(optional), Performance (three-way table), Development, Status, License. A
five-badge row sits directly under the `# qi-json2` heading, mirroring the
predecessor `qi-json` v1: CI (`.github/workflows/ci.yml`), Go Reference
(pkg.go.dev), Go Version (`go.mod`), Coverage (static, 81.6%), and License.

**Decision — add `LICENSE`.** A new `LICENSE` file (Apache-2.0, copied from
`qi-json` v1, copyright `2026 Alexey Matveev`) was added so the License badge and
the README's "See LICENSE." resolve. Content is documented in `README.md` and
`LICENSE`; this entry records only the decision.

**Verification.** Documentation-only change: no code, `bench/**` or other files
touched. Files changed: `README.md` (rewritten) and `LICENSE` (added). No
`make verify` required (no code path changed); no commit made.

## 2026-12-01 — Release v0.1.0 preparation

**What.** First release, tag `v0.1.0`, dated 2026-12-01. `CHANGELOG.md` created
(Keep a Changelog 1.1.0): an empty `[Unreleased]` section and a `[0.1.0]`
section summarizing the shipped surface (Added: the compile-time-enforced
`Marshaler`/`Unmarshaler` API, the facade/streaming/indent, the
`internal/{scanner,encode,decode,bind}` cores, `cmd/qi-json2-gen`, the
non-shipped `bench/` parity harness with `docs/benchmarks.md`, the CI workflows
and guard, and `README.md`/`LICENSE`/docs; Changed: the performance result).
Link references target `github.com/qi-lore/qi-json2`.

**Consistency.** `README.md` `## Version` already reads `v0.1.0`, matching the
release tag; left unchanged.

**Note.** Documentation-only; no code touched. Committing, tagging and pushing
belong to the TeamLead's release flow.

## 2026-12-01 — T023 executed: whole-module coverage above 96%

**Task & branch.** T023 — increase test coverage to above 96%. Branch
`chore/t023-increase-coverage` (from `dev`), commit `106c896`
(`test(coverage): raise whole-module statement coverage above 96%`).

**Decision — the acceptance measure.** Coverage is measured whole-module with
`go test ./... -coverpkg=./...` (every package instrumented, cross-package
call paths counted), not the per-package `go test ./...` total. Under the plain
per-package measure `internal/json` read 0% because its tests live in the root
package; `-coverpkg=./...` gives the honest figure and is the agreed target.

**What shipped.** Seven new, test-only files — no production code changed:

- `internal/json/coverage_test.go` — error types' messages (`typeString`,
  `UnmarshalTypeError`/`SyntaxError`/`InvalidUnmarshalError.Error`), `mapError`,
  `Number.Int64`/`DecodeJSON`, `validNumber` grammar edges, `indentBytes`, and
  the streaming `Encoder`/`Decoder` write/read/sticky/refill error paths.
- `internal/decode/reader_coverage_test.go` — classified-but-malformed token
  reads, truncated nulls, value-kind mismatch and container misuse.
- `internal/decode/unquote_coverage_test.go` — the `getu4` uppercase-hex arm.
- `internal/bind/bind_coverage_test.go` — slice reader/writer error paths and
  nested-struct-slice failures.
- `internal/scanner/coverage_test.go` — malformed object keys, `grow` from an
  empty stack, tokenizer `Err` arms.
- `cmd/qi-json2-gen/example/coverage_test.go` — `Model`/`Item` `DecodeJSON`
  error exits, unknown-key skip, sticky-`Writer` encode error.
- `cmd/qi-json2-gen/coverage_test.go` — every supported field kind, a non-type
  declaration, a multi-name field, a tag without a `json` key, read/parse errors.

**Results.** Whole-module coverage 89.9% → 97.0% (uncovered statements
175 → 52). The 52 remaining uncovered statements are unreachable defensive
branches — `main()` (optional), the generated accessors' intermediate
write-failure returns (a sticky `Writer` fails at `BeginObject` first), the
slice readers' close-array error after `More` already reported the end, dead
`kindValue`/`IsNull`/`finish`/`consumedValue` guards — left as-is rather than
padded. The README coverage badge was updated to the new measure (97.0%).

**Verification.** `go test ./... -coverpkg=./...` total 97.0% (> 96%);
`make verify` passes (`0 issues`); `go test ./... -race` passes;
`scripts/check-forbidden-imports.sh` green (no `encoding/json`/`reflect`/
`unsafe` in the new tests); the diff is seven `_test.go` files only.

## 2026-12-01 — Release v0.1.1 preparation

**What.** Second release, tag `v0.1.1`, dated 2026-12-01. Patch release: the
only change integrated into `dev` since `v0.1.0` is T023 (test-only, plus the
task/plan records). `CHANGELOG.md`'s `[Unreleased]` was promoted to
`[0.1.1] - 2026-12-01` with an `### Added` entry for the white-box test suite
that raised whole-module statement coverage from 89.9% to 97.0%, and an empty
`[Unreleased]` section reopened above it; the compare links now read
`v0.1.1...HEAD` with a new `[0.1.1]` link. `README.md` `## Version` reads
`v0.1.1`. `.opencode/docs/tasks.md` already marks T023 completed.

**Consistency.** Documentation-only; no code touched; `make verify` unaffected.

**Note.** Committing on `dev`, opening the `dev` → `main` pull request, and
tagging the merge commit belong to the TeamLead's release flow; the merge itself
is the user's.

## 2026-12-01 — T024 planned: GitHub community health files

**Task & branch.** T024 — add the GitHub community health files. Branch
`chore/t024-community-health-files` (from `dev`).

**Why.** The repository's GitHub community profile
(https://github.com/qi-lore/qi-json2/community) lists none of the standard
health files: there is no code of conduct, no contributing guide, no issue
template and no pull request template (only `.github/workflows/ci.yml` exists).
Adding them raises the community profile and gives contributors a clear process.

**Deliverables (one task).**

- `CODE_OF_CONDUCT.md` — the Contributor Covenant v2.1 (GitHub's standard,
  recognized text); the enforcement contact is `qi.lore.dev@gmail.com`.
- `CONTRIBUTING.md` — the development workflow: the `make` targets
  (`make verify` = test → fmt-check → vet → lint, `make test`, `make bench`),
  the mandatory TDD loop, Conventional Commits with a full body, the
  Conventional-Branch model (feature branches off `dev`, targeting `dev`), and
  the PR format (constitution Principle IX).
- `.github/ISSUE_TEMPLATE/` — a bug report and a feature request as GitHub
  **YAML issue forms**, plus a `config.yml` (blank-issue/link behaviour).
- `.github/pull_request_template.md` — the PR checklist mirroring the git
  policy (problem statement, solution summary, verification, no labels).

**Decisions / defaults.** Contributor Covenant v2.1 for the code of conduct;
GitHub YAML issue forms (the current recommended template format) for the issue
templates; a single Markdown file for the pull request template. Docs-only task:
no Go code changes, so `make verify` semantics are unaffected, but Conventional
Commits and the branch model still apply.

## 2026-12-01 — T024 executed: GitHub community health files

**Task & branch.** T024 — add the GitHub community health files. Branch
`chore/t024-community-health-files` (from `dev`), commit `95e5c11`
(`docs(community): add the GitHub community health files`); PR #18
(`chore/t024-community-health-files` → `dev`).

**What shipped.** Six documentation files, none on the Go build path:
`CODE_OF_CONDUCT.md` (Contributor Covenant v2.1, enforcement contact
`qi.lore.dev@gmail.com`); `CONTRIBUTING.md` (the `make` targets, the mandatory
TDD loop, the benchmark gate, the `dev`-targeted Conventional-Branch model,
Conventional Commits with a full body, and the PR format); the two GitHub YAML
issue forms `.github/ISSUE_TEMPLATE/bug_report.yml` and `feature_request.yml`;
`.github/ISSUE_TEMPLATE/config.yml` (`blank_issues_enabled: false`); and
`.github/pull_request_template.md` (problem / solution / verification /
checklist).

**Review rework (first cut rejected).** TeamLead review found and fixed two
defects before acceptance: an `id` on the `type: markdown` element of both issue
forms, which GitHub's form schema forbids (an `id` is valid "except when `type`
is set to `markdown`"); and unrelated boilerplate in `CONTRIBUTING.md` (a
Qdrant / inference-server / Telegram sentence) replaced with a hermetic-suite
statement.

**Verification.** `make verify` passes (`0 issues`); the three YAML files parse
and the issue forms satisfy the form schema (no `id` on `markdown` elements,
unique field ids); `git status --porcelain` shows only the six new files and no
tracked file is modified. Documentation-only: no Go code, no `make verify`
semantics change.

**Standing rule.** Every completed task is recorded in its own pull request: the
task is marked done in `.opencode/docs/tasks.md` and the plan entry is added to
this file **before** the PR is opened (see `AGENTS.md` → Workflow).

## 2026-12-01 — Release v0.1.2 preparation

**What.** Third release, tag `v0.1.2`, dated 2026-12-01. Patch release: the
only change integrated into `dev` since `v0.1.1` is T024 (the GitHub community
health files plus the `AGENTS.md` workflow rule). `CHANGELOG.md`'s
`[Unreleased]` was promoted to `[0.1.2] - 2026-12-01` with an `### Added` entry
and an empty `[Unreleased]` reopened above it; the compare links now read
`v0.1.2...HEAD` with a new `[0.1.2]` link. `README.md` `## Version` reads
`v0.1.2`. `.opencode/docs/tasks.md` already marks T024 completed.

**Consistency.** Documentation-only; no code touched; `make verify` unaffected.

**Note.** Committing on `dev`, opening the `dev` → `main` pull request, and
tagging the merge commit belong to the TeamLead's release flow; the merge itself
is the user's.

## 2026-12-01 — Release v0.1.3 preparation

**What.** Fourth release, tag `v0.1.3`, dated 2026-12-01. Patch release: the
only change integrated into `dev` since `v0.1.2` is the README tagline wording
fix (PR #20, `chore/readme-wording`): "A zero-dependency JSON library **for** Go"
→ "…**on** Go". Documentation-only; no code touched. `CHANGELOG.md`'s
`[Unreleased]` was promoted to `[0.1.3] - 2026-12-01` with a `### Changed` entry
and an empty `[Unreleased]` reopened above it; the compare links now read
`v0.1.3...HEAD` with a new `[0.1.3]` link. `README.md` `## Version` reads
`v0.1.3`. No task-registry change (the fix was a direct documentation edit, not a
registered task).

**Consistency.** Documentation-only; no code touched; `make verify` unaffected.

**Note.** Committing on `dev`, opening the `dev` → `main` pull request, and
tagging the merge commit belong to the TeamLead's release flow; the merge itself
is the user's.

## 2026-12-05 — Review remediation: register T025–T039

**Context.** A full architecture/implementation/efficiency review of `main` @
`573d42c` (v0.1.3) produced a set of remediation tasks. This entry records the
decision set and the task breakdown; task status stays in `tasks.md`.

**Critical findings.**

- **C1 (adoption blocker).** `cmd/qi-json2-gen` emits accessors importing
  `github.com/qi-lore/qi-json2/internal/{encode,decode,bind}`. Go forbids
  importing another module's `internal/` tree, so the generated code does not
  compile for any external consumer; the golden fixture passes only because it
  lives inside the module. Fix: **T025**.
- **C2 (docs).** `README.md` describes a pre-pivot, reflection-based,
  `encoding/json`-drop-in library that does not exist. Fix: **T039**.

**Semantic divergences from `encoding/json` (confirmed by probe).**

- No case-insensitive object-key fallback (`{"ID":7}` decodes to zero) — T026.
- Top-level JSON `null` into a struct errors instead of being a no-op — T027.
- `,omitempty` supported only on strings — T028.
- No `map` / pointer / embedded-field / `,string` support — T029–T032.

**Architecture, efficiency, integrity.**

- Two independent grammar implementations (`validator.run` and `Tokenizer`) —
  T033.
- `fmt` is the sole source of a transitive `reflect` link in the runtime; §VI is
  enforced only at the direct-import level — T034.
- No nesting-depth limit (DoS amplification ~4× input; `encoding/json` caps at
  10000) — T035 (confirmed not previously done).
- Streaming `Decoder` builds a fresh `Tokenizer` per value and parses twice —
  T036.
- `UnmarshalTypeError.Struct`/`Field` always empty — T037.
- `go.mod` declares 1.24.0 while the Makefile exports `GOEXPERIMENT=nojsonv2`
  globally; the shipped module builds and tests without it — T038.

**Decisions (confirmed with the user).**

1. **T025 — the binding helpers are re-exported in the public `json` package**,
   so generated code imports only `github.com/qi-lore/qi-json2`; `internal/`
   stays as-is. An external-module compile test is added to CI — the only guard
   that catches this class of bug.
2. **T034 — the error `Type` fields become `string`.** A reflection-free library
   cannot produce a `reflect.Type`; the payload is a type name (the decode core
   already uses `Target string`). This deletes `typeString` and `fmt`. The
   forbidden-imports guard is upgraded to check transitive `reflect` via
   `go list -deps` plus a link-time symbol check.
3. **map / pointer / embedded-field / `,string` are four separate tasks**
   (T029–T032), one coherent objective each.
4. **Toolchain (T038):** keep `go 1.24.0`; scope `GOEXPERIMENT=nojsonv2` to the
   `bench` target only; CI runs `verify` on Go 1.24 and `bench` on a toolchain
   that supports the experiment.
5. **First execution: T025.**

**Ordering.** Phase 1 (unblock + hygiene): T025, T038, T034, T033 → T035.
Phase 2 (semantics): T027, T026, T037. Phase 3 (expressiveness): T028, T032,
T030, T031, T029. Phase 4 (perf + docs): T036, T039.

**Branch.** `chore/register-t025-t039` (from `dev`).

## 2026-12-05 — T025 executed: emit generator accessors against the public `json` package

**Task & branch.** T025 — emit generator accessors against the public `json`
package: re-export the binding helpers and add an external-module compile test.
Branch `feature/t025-public-binding-helpers` (from `dev`) — not yet committed.

**Problem (finding C1, adoption blocker).** `cmd/qi-json2-gen` emitted accessors
importing `github.com/qi-lore/qi-json2/internal/{encode,decode,bind}`. Go forbids
importing another module's `internal/` tree, so generated code could not compile
for any external consumer; the golden fixture passed only because it lived inside
the module.

**What shipped.**

- New root `bind.go` (package `json`): re-exports the 13 struct-binding helpers
  (`WriteStringSlice`/`WriteBoolSlice`/`WriteInt64Slice`/`WriteUint64Slice`/
  `WriteFloat64Slice`/`WriteStructSlice`, `ReadStringSlice`/`ReadBoolSlice`/
  `ReadInt64Slice`/`ReadUint64Slice`/`ReadFloat64Slice`/`ReadStructSlice`,
  `IfNotNull`) as one-line delegates over `internal/bind`, with signatures
  expressed via the public `Writer`/`Reader`/`Marshaler`/`Unmarshaler` aliases
  (identical types, no conversion).
- `cmd/qi-json2-gen/main.go`: `emit()` now writes
  `import json "github.com/qi-lore/qi-json2"` and references only public symbols;
  no `/internal/` path is emitted. Package doc updated.
- `cmd/qi-json2-gen/main_test.go`: new RED-first `TestGenerateUsesPublicPackage`
  (asserts the public import and absence of `/internal/`). `coverage_test.go`
  expected substrings updated `bind.` → `json.`.
- `cmd/qi-json2-gen/example/{model_gen.go,item_gen.go}` regenerated to the public
  import; `example/model.go` doc comment updated.
- New nested module `compat/` (`module example.com/qi-json2-consumer`, `require` +
  `replace` the library): `model.go`, generator-produced
  `model_gen.go`/`item_gen.go`, and `compat_test.go` round-tripping through the
  public facade with compile-time `json.Marshaler`/`json.Unmarshaler` assertions.
  Its module path is deliberately **outside** `github.com/qi-lore/qi-json2/`, so
  Go's internal rule denies it the library's `internal/` tree — it compiles only
  if the generated accessors use the public package.
- `Makefile`: `generate` now also regenerates `compat/`; new `external` target;
  `.PHONY` updated.
- `.github/workflows/ci.yml`: new `external` job running `make external`.

**Decisions.** (1) Re-export the helpers on the public facade; `internal/` stays
as-is (plan decision #1). (2) The guard is an external module whose path is
outside the library module — the only test that catches this bug class. (3) Added
`compat/` regeneration to `make generate` so the committed accessors stay in sync
with the generator. (4) The `external` CI job does not need
`GOEXPERIMENT=nojsonv2`.

**TDD.** RED: the unit test failed pre-change (`generated source does not import
the public package`) and `cd compat && go build ./...` failed with `use of
internal package github.com/qi-lore/qi-json2/internal/bind not allowed`; both
GREEN after.

**Verification (TeamLead, independently re-run).** `make verify` passes
(`0 issues`); `make external` / `compat` test + vet pass; `make generate`
idempotent (hash-identical); `./scripts/check-forbidden-imports.sh` green;
generated files contain no `/internal/`; `TestGenerateUsesPublicPackage` PASS;
negative control confirms an external module importing `…/internal/bind` is denied
(exit 1); CI YAML parses with jobs
`verify, forbidden-imports, external, commit-message, branch-flow`; no
Keeper-owned docs touched; `example/model.go` change is comment-only.

## 2026-12-05 — Release v0.2.0 preparation

**What.** Sixth release, tag `v0.2.0`, dated 2026-12-05. Minor release: the only
change integrated into `dev` since `v0.1.4` is T025 (PR #24), a new public
capability — the 13 struct-binding helpers (`WriteStringSlice`, `WriteBoolSlice`,
`WriteInt64Slice`, `WriteUint64Slice`, `WriteFloat64Slice`, `WriteStructSlice`,
`ReadStringSlice`, `ReadBoolSlice`, `ReadInt64Slice`, `ReadUint64Slice`,
`ReadFloat64Slice`, `ReadStructSlice`, `IfNotNull`) are re-exported on the public
`json` package, and `cmd/qi-json2-gen` now emits accessors that import only
`github.com/qi-lore/qi-json2` instead of the module's
`internal/{encode,decode,bind}` tree, so generated code now compiles for an
external consumer. A nested external module (`compat/`, exercised by `make
external` and a CI `external` job) guards external usability. Classified minor
(not patch) because T025 adds new public API surface.

**Docs.** `CHANGELOG.md`'s `[Unreleased]` was promoted to `[0.2.0] - 2026-12-05`
with an `### Added` entry for the re-exported helpers and an `### Fixed` entry
for the generator's public-only imports; an empty `[Unreleased]` section was
reopened above it, and the compare links now read `v0.2.0...HEAD` with a new
`[0.2.0]` link. `README.md` `## Version` reads `v0.2.0`. `.opencode/docs/tasks.md`
already marks T025 completed.

**Branch.** Prepared on the short-lived branch `chore/release-v0.2.0` (from
`dev`), not directly on `dev`, because the `protect-main-dev` ruleset makes `dev`
PR-protected; it opens a pull request **into `dev`**.

**Consistency.** Documentation-only; no code touched; `make verify` unaffected.

**Note.** Committing, the `dev` → `main` pull request, and tagging the merge
commit belong to the TeamLead's release flow; the merge itself is the user's.

## 2026-12-05 — T038 executed: scope `GOEXPERIMENT=nojsonv2` to the bench target

**Task & branch.** T038 — keep the shipped module at Go 1.24.0 and scope
`GOEXPERIMENT=nojsonv2` to the `bench` target only. Branch
`chore/t038-scope-nojsonv2-to-bench` (from `dev`) — not yet committed.

**Problem.** `go.mod` declares `go 1.24.0`, but the `Makefile` exported
`GOEXPERIMENT=nojsonv2` globally, so every target ran with the experiment — and
`nojsonv2` is unknown to Go 1.24 (`go: unknown GOEXPERIMENT jsonv2`, exit 2). The
shipped module never imports `encoding/json` (constitution §V) and needs no
experiment; only the nested `bench/` module pins the classic `encoding/json` v1
semantics, and that requires a toolchain that knows the experiment (Go 1.27.x).

**What shipped.**

- `Makefile`: removed the global `GOEXPERIMENT ?= nojsonv2` + `export`; the
  experiment is now applied only to the `bench` target via an overridable
  `BENCH_GOEXPERIMENT ?= nojsonv2`. The explanatory comment was rewritten.
- `.github/workflows/ci.yml`: the `verify` job now runs on Go `1.24.x` (the
  declared version); a new `bench` job runs `make bench` on Go `1.27.x`; the
  header comment was updated. `external` stays on `1.27.x`.
- `go.mod`: unchanged, still `go 1.24.0`.

**Decision.** The shipped module is verified on its declared Go 1.24 without any
experiment; only the `bench` module (the §V carve-out) needs `nojsonv2`, on a
1.27 toolchain. This makes the declared toolchain the tested one (plan decision
#4, 2026-12-05).

**TDD.** RED: `GOTOOLCHAIN=go1.24.0 make test` → `go: unknown GOEXPERIMENT
jsonv2` / `make: *** [test] Error 2`. GREEN: `GOTOOLCHAIN=go1.24.0 make verify`
→ all packages ok, `0 issues`.

**Verification.** `GOTOOLCHAIN=go1.24.0 make verify` and `make verify` pass
(`0 issues`); `make bench` passes (`PASS`, ~48s); `make external` passes;
`make generate` is idempotent; `grep GOEXPERIMENT Makefile` shows it only on the
`bench` target; the CI YAML parses with jobs `verify` (1.24.x), `bench` (1.27.x),
`forbidden-imports`, `external` (1.27.x), `commit-message`, `branch-flow`.

**Open item.** The new `bench` job is deliberately **not** listed among the
intended required status checks: it runs the timing-based parity gate, which can
flake on shared runners. A policy decision for the TeamLead/user.

**Docs.** Corrected the stale "exported by the root `Makefile`" phrasing in
`bench/README.md` and `docs/benchmarks.md`.

## 2026-12-05 — T026 executed: case-insensitive object-key fallback in the generated decoder

**Task & branch.** T026 — match `encoding/json`'s case-insensitive object-key fallback in the generated decoder. Branch `feature/t026-case-insensitive-key-fallback` (from `dev`) — not yet committed.

**Problem.** `encoding/json` v1 dispatches an object member by exact name first, then by a case-insensitive folded match; the generated decoder emitted only `switch string(key)` with `default: r.Skip()`, so `{"ID":7}` decoded to the zero value for a field tagged `json:"id"`.

**What shipped.**
- New `internal/bind/fold.go`: `FoldKey([]byte) []byte`, a line-for-line mirror of `encoding/json` v1's `foldName` (ASCII `a`–`z` → `A`–`Z`; a non-ASCII rune folded to the smallest rune in its `unicode.SimpleFold` orbit — the Unicode simple fold, not `unicode.ToLower`). Re-exported on the public `json` package (`bind.go`) so generated code still imports only `github.com/qi-lore/qi-json2` (T025).
- `cmd/qi-json2-gen` (`emitDecode`): the decoder now emits the exact-name switch and, in its `default`, a nested `switch string(json.FoldKey(key))` over the folded field names. Exact (byte-equal) matches win; the first declared field wins a folded collision (mirroring `encoding/json`'s `foldedNameIndex`); unmatched keys still `r.Skip()`. The generator folds field names with the same `bind.FoldKey`, so generator and runtime cannot diverge.
- Tests: generated-runtime gate (`cmd/qi-json2-gen/example/fold_test.go` plus a `Fold` fixture), generator structural test (`TestGenerateFoldFallback`), helper unit (`internal/bind/fold_test.go`), and the differential gate vs `encoding/json` v1 in the non-shipped `bench/` carve-out (`bench/fold_test.go`). Fixtures and `compat/` regenerated; `make generate` idempotent.

**Decision — the folding rule is `unicode.SimpleFold`, pinned against GOROOT.** The rule must make `FoldKey(x) == FoldKey(y)` exactly when `bytes.EqualFold(x, y)`; the generator and runtime share one implementation. The differential test pins the Kelvin sign (U+212A → "K", matches) and U+0130 (folds to itself, no match), which distinguishes it from `unicode.ToLower`.

**Non-generic, reflection-free (§XII).** The fallback is generated compile-time code plus a non-generic helper; no v1 `Field[T]`/`Schema[T]` runtime binding table. No `reflect`/`unsafe`/`encoding/json` in the shipped module.

**Verification.** `make verify` passes (`0 issues`); `make bench` passes (parity gate plus comparative benchmarks; no ns/op or allocs/op regression — decode bind Message 1417 vs 3578 ns/op, 13 vs 24 allocs); `TestFoldMatchesEncodingJSON` (10 subtests) and `TestParityGate`/`NegativeControl` PASS in `bench/`; `make generate` idempotent; `go test ./... -race` passes; `scripts/check-forbidden-imports.sh` green; `make external` (`compat/`) passes.

**Deviation.** The transitive `reflect` in `internal/bind`'s dependency graph is pre-existing (`fmt` in `internal/encode/errors.go`), the known T034 item; T026 adds no forbidden import.

## 2026-12-05 — T034 executed: remove `fmt` from the runtime and make the error `Type` fields `string`

**Task & branch.** T034. Branch `chore/t034-remove-fmt-reflect` (from `dev`) — not yet committed.

**Problem.** Constitution §VI forbids `reflect` in the shipped runtime, but it was enforced only at the direct-import level. `fmt` (used by `internal/encode/errors.go`, `internal/json/errors.go`, `internal/json/decode.go`) transitively links `reflect` via `internal/fmtsort`, so the runtime linked reflection despite passing the direct-import guard. The public error `Type` fields were held as `any` only to avoid declaring a concrete type.

**What shipped.**

- `internal/encode/errors.go`: `MarshalerError.Type` `any` → `string`; `Error()` gates on `e.Type == ""`; `fmt` dropped.
- `internal/json/errors.go`: `UnmarshalTypeError.Type` and `InvalidUnmarshalError.Type` `any` → `string`; the `typeString` helper deleted; `fmt` dropped.
- `internal/json/decode.go`: `Number.EncodeJSON`'s invalid-literal error is now `errors.New("invalid number literal " + strconv.Quote(string(n)))` (byte-identical output); `fmt` dropped.
- Tests: `api_test.go` shape assertions `any` → `string`; `internal/encode/marshal_test.go` `Type != nil` → `!= ""`; the now-dead `typeString` coverage test deleted.
- `scripts/check-forbidden-imports.sh`: kept the direct-import scan + allowlist; added a transitive-`reflect` check (`go list -deps` over every shipped package except the generator `cmd/qi-json2-gen`) and a link-time symbol check (new `scripts/linkcheck/main.go`, built by explicit path, inspected with `go tool nm` for retained `reflect.*` symbols).
- `.github/workflows/ci.yml`: the `forbidden-imports` job now runs on Go 1.27.x (like `bench` and `external`), because the transitive/link checks are only meaningful on a toolchain whose standard library does not itself link `reflect` (on Go 1.24, `encoding/base64` → `encoding/binary` → `reflect`); the guard script fails with a clear message on an older toolchain.

**Decision.** The error `Type` fields become `string` (a reflection-free library cannot produce a `reflect.Type`; the payload is a type name — the decode core already used `Target string`). This removes the last `fmt` consumer in the runtime.

**Verification (TeamLead, independently re-run).** `make verify` passes (`0 issues`); `go test ./... -race` passes; whole-module coverage 96.0% (the `dev` baseline is also 96.0%, so no regression); no shipped package except `cmd/qi-json2-gen` has `reflect` in `go list -deps`; `fmt` remains only in the generator; the guard exits 0 on the fixed tree and 1 on both negative controls (blank `_ "fmt"` transitive import; blank `_ "reflect"` direct import); `make bench` passes with no regression; `make generate` is idempotent; `make external` passes; error messages are byte-identical to before.

**Note.** The stale `README.md` coverage badge (97.0% vs the measured 96.0%) is a pre-existing documentation inconsistency, out of T034's scope; it belongs to the T039 README rewrite.

**CI rework (first push was red).** The first push (commit `74909c5`) failed two CI jobs. `verify` failed because `internal/encode/errors.go` carried a stray trailing blank line that Go 1.24's `gofmt` strips (the local run used Go 1.27, where the file was clean); the blank line was removed and the file is now `gofmt`-clean under both 1.24 and 1.27. `forbidden-imports` failed because the job ran on Go 1.24.x, whose standard library itself links `reflect` (`encoding/base64` → `encoding/binary` → `reflect`), so the new transitive/link checks flagged the stdlib rather than our code; the job was re-pinned to Go 1.27.x and a toolchain probe was added to the guard so it reports this condition plainly instead of producing false positives. Both fixes are folded into the task branch commit, which was force-pushed with lease.

## 2026-12-06 — Sync the planned task order with the remediation phases

**Decision.** The `## Planned` section of `.opencode/docs/tasks.md` is reordered to
follow the execution order fixed in the 2026-12-05 remediation entry (Phase 1
unblock + hygiene → Phase 2 semantics → Phase 3 expressiveness → Phase 4
performance + docs) and grouped under matching phase headings, so the registry and
the plan agree on which task is next.

**Rationale.** `tasks.md` listed the planned tasks in numeric order, so the next
task read as T027 while the plan's order makes T033 next. The plan is the source of
execution order.

**Actions.** Reordered the planned list (T033, T035, T027, T037, T028, T032, T030,
T031, T029, T036, T039) and added Phase 1–4 headings. No task ID was added,
retired or renumbered, and no task status changed.

**Branch.** `chore/sync-task-order` (from `dev`).

List of tasks: (none — documentation sync).

## 2026-12-06 — T033 deferred indefinitely: unifying the grammar would break §IV

**Task & branch.** T033 — unify the JSON grammar into one scanner backing both
`Valid` and the `Tokenizer`. Branch `chore/defer-t033` (from `dev`).

**Finding.** `internal/scanner` holds two container/delimiter state machines: the
fast structured-loop validator (`validator.run`, backing `Valid`) and the
pull-based `Tokenizer` (backing the decode layer). The scalar scanners
(string/number/literal/whitespace) are already shared; the duplication is the
container/delimiter grammar.

**Options considered.** (1) Make `Valid` drive the `Tokenizer` — one grammar,
small diff. (2) Rewrite into a single stdlib-style push step-scanner backing both.
(3) Extract shared, inlinable container-transition primitives that both drive.

**Evidence (measured, Apple M1, 0 allocs in every case).**

| doc | current `Valid` (`validator.run`) | `Valid` via `Tokenizer` (opt 1) | `encoding/json.Valid` |
|---|---|---|---|
| Small | 105.6 ns | 316.5 ns | 158.2 ns |
| Message | 220.4 ns | 532.1 ns | 350.5 ns |
| Pretty | 90.3 ns | 275.5 ns | 142.3 ns |

**Decision.** Option 1 is disqualified: it makes `Valid` ~2x slower than
`encoding/json.Valid`, violating Principle IV (Speed First, NON-NEGOTIABLE); it
would also slow `RawMessage.EncodeJSON`, which calls `Valid`. Option 2 is the only
choice that literally yields one scanner but is a large, risky rewrite that
touches the decoder's perf-gated hot path (§VII). Option 3 does not collapse to a
single scanner. Confirmed with the user: **T033 is set aside for an indefinite
period**; the two grammar implementations stay as-is and `Valid` remains on the
fast `validator.run` loop. Revisit only if the decoder is restructured.

**Actions.** No code change. Moved T033 from the planned queue to a new
`## Deferred` section in `tasks.md`.

List of tasks: T033.

## 2026-12-11 — T035 executed: enforce the 10000-level nesting-depth limit in the scanner

**Task & branch.** T035 — enforce `encoding/json`'s 10000-level nesting-depth limit
in the scanner. Branch `feature/t035-nesting-depth-limit` (from `dev`).

**Decision.** `internal/scanner` now rejects a document that nests deeper than
10000 container levels, matching `encoding/json`: exactly 10000 levels is valid,
opening the 10001st container is an error. The limit is enforced once in the two
container-open paths — `validator.push` (backing `Valid`) and `tokenizer.push`
(backing the `Tokenizer`, and through it the decode `Reader`) — so every consumer
inherits it. `const maxNestingDepth = 10000` is declared next to `nestingInline`
in `scan.go`. The check is a single `int` comparison and adds no allocation; the
shallow-document zero-allocation test still passes.

**Error message.** The depth error is emitted through the validator's `fail`
path, so it follows the scanner's uniform `invalid character <c> <context>`
convention and matches `encoding/json` v1 (this project's pinned comparison
reference, `GOEXPERIMENT=nojsonv2` in the bench gate): arrays fail with
`invalid character '[' exceeded max depth`, objects with
`invalid character '{' exceeded max depth`. The 1-based offset is the position of
the opening byte that exceeds the limit (10001 for the array case, 50001 for the
`{"a":`-style object case), which equals `encoding/json`'s `SyntaxError.Offset`
for both v1 and v2. The jsonv2 wording (`exceeded max depth` verbatim) was
rejected in review for breaking the scanner's message convention and the v1
reference; it was reworked to the v1 form.

**Actions.**
- `internal/scanner/scan.go`: added `maxNestingDepth`; `validator.push` now takes
  the opening byte's index, returns `bool`, and records the depth error via `fail`.
- `internal/scanner/token.go`: `tokenizer.push` mirrors the check and returns the
  error; `begin`, `skip`, `consumeAny` propagate it through the existing sticky
  failure mechanism.
- `internal/scanner/doc.go`: package comment now states the 10000-level limit
  instead of "no nesting depth limit is imposed".
- Tests: `TestValidDeepNesting` rewritten to the boundary (arrays and objects at
  10000 = valid, 10001 = invalid); new `TestTokenizerMaxNestingDepth` pins the
  exact message and offset per kind; new `TestReaderRejectsExceedingMaxNestingDepth`
  proves the error surfaces unchanged through the decode `Reader`.

**Verification (TeamLead, independently re-run).** TDD RED→GREEN captured for the
boundary tests. `make verify` passes (`0 issues`); `go test ./...` passes (all 8
packages); `TestValidDoesNotAllocate` still 0 allocations; `make bench` passes with
no regression (e.g. MarshalSmall 75.5 vs encoding/json 107.8 ns/op; Unmarshal
193 vs 485 ns/op; comparable to easyjson); `./scripts/check-forbidden-imports.sh`
reports "no direct or transitive forbidden imports and no linked reflect
symbols"; no `encoding/json`/`reflect`/`unsafe` import in `internal/scanner`.

List of tasks: T035.

## 2026-12-11 — T027 executed: a top-level JSON null is a no-op

**Task & branch.** T027 — match `encoding/json`'s top-level JSON `null`
semantics. Branch `feature/t027-top-level-null-semantics` (from `dev`).

**Problem.** A document that is exactly `null` failed to decode into a generated
struct ("expected object, found null"). `encoding/json` v1 instead treats it as a
no-op: the destination keeps its values, and the call returns a nil error.

**Decision — where the guard lives.** The guard belongs to the generated decoder,
not to `Unmarshal`: `Unmarshal` cannot classify the destination without
reflection, and a hand-written `DecodeJSON` must keep seeing the `null` token so
`RawMessage` can store it. So the generator now opens every `DecodeJSON` with

```go
null, err := r.BeginObjectOrNull()
if err != nil {
    return err
}
if null {
    return nil
}
```

before `BeginObject` and before any field is touched. The emitted shape is pinned
by `TestGenerateTopLevelNullGuard`, which also rejects a decoder that still calls
`BeginObject` directly.

**Decision — `Reader.BeginObjectOrNull` instead of `IsNull` + `BeginObject`.**
The first implementation peeked with `IsNull()` and then called `BeginObject()`,
which ran the value-position bookkeeping twice and regressed `UnmarshalSmallBind`
from 195.2 to ~197 ns/op for no semantic gain. The combined method peeks once
(the tokenizer caches the kind, so `BeginObject` reuses it), and the same
benchmark measured 192.8 ns/op after the change with the allocation counts
unchanged; `UnmarshalMessageBind` stays ~1.4 µs/op. Speed is the project's first
value (§VII), so the no-overhead form was kept.

**Scope — what is deliberately deferred.** The task description also names slice,
map and pointer destinations, which do not exist as decode targets yet (T029/T030).
When they land, their decoder paths must set the destination to nil on `null`
rather than no-op; that obligation is recorded here so the semantics are not
lost. Only struct and `Number` destinations exist today.

**`Number`.** `Number.DecodeJSON` now returns nil for a `null` literal and leaves
the value unchanged — a string-kinded destination is a no-op in `encoding/json` v1
— while a literal of any other non-number kind still surfaces as
`*UnmarshalTypeError`.

**Actions.**
- `internal/decode/reader.go`: new `BeginObjectOrNull`, documented against
  `BeginObject`.
- `cmd/qi-json2-gen/main.go`: `emitDecode` emits the guard.
- Regenerated fixtures with `make generate` (never hand-edited):
  `cmd/qi-json2-gen/example/{model,item,fold}_gen.go`, `compat/{model,item}_gen.go`.
- `internal/json/decode.go`: `Number.DecodeJSON` null arm; `Unmarshal`'s doc
  states that a `null` document reaches `DecodeJSON` and that hand-written
  decoders decide for themselves.
- Tests: `TestDecodeTopLevelNull` (generated `Model`, `Item`, `Fold`, including
  surrounding whitespace, pre-populated destination), `TestReaderBeginObjectOrNull`
  (object, null, non-object, sticky error, empty input; 100% of the new method),
  `TestGenerateTopLevelNullGuard`, `TestNumberNullPreserved`, and
  `TestTopLevelNull` in the external `compat` module.

**Verification (TeamLead, independently re-run).** TDD RED captured first
(`expected object, found null` from the generated decoder; the same error through
`compat`; `Number` reporting a type error). `make generate` is byte-identical on a
second run. `make verify` passes (`0 issues`), `make external` passes, `make bench`
passes with no parity failure. Coverage stays at the `dev` baseline of 93.6%
overall, and the new method is 100% covered. No `reflect`, `unsafe`,
`encoding/json` or `fmt` added to the runtime path (only the build-time generator
uses `reflect`/`fmt`, as §V/§VI allow).

List of tasks: T027.
