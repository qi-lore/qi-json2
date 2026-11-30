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
