# AGENTS.md — qi-json2

Project-specific instructions for AI agents working in this repository. The
project constitution (`.opencode/docs/constitution.md`) is authoritative and
prevails over this file; read it first.

## The Inherit v1 trap (MUST avoid)

The predecessor project, `qi-json` v0.5.5, is a reference for the reflection-free,
compile-time-enforced *model* only — never a source of design decisions to copy.
Carrying v1's implementation decisions into qi-json2 is the **"Inherit v1 trap"**
and is a known dead end. It has already been hit more than once.

- The API and struct-binding layer are **interface-based and non-generic**
  (`Marshaler`/`Unmarshaler` with `EncodeJSON(*Writer)`/`DecodeJSON(*Reader)`).
- Do not reproduce v1's generic `Field[T]`/`Schema[T]` binding table.
- Struct binding is compile-time accessor code built directly on the non-generic
  interfaces, hand-written or emitted by the build-time generator.
- When a v1 design looks tempting, treat it as a warning, not a template. If a
  decision is genuinely needed, record it in the plan and confirm it with the
  user.

## Core constraints

- Zero external dependencies in the runtime path; standard library only.
- No `reflect` or `unsafe` in the shipped runtime; reflection only in the
  build-time generator (`cmd/qi-json2-gen`).
- No `encoding/json` in the shipped module, tests included; the nested `bench/`
  module is the sole carve-out.
- Speed first: faster than `encoding/json`, comparable to `mailru/easyjson`,
  zero/fewer allocations where it does not cost speed.
- Wire semantics follow `encoding/json` where it does not cost speed.

## Workflow

- TDD is mandatory: write the failing test first, then the implementation.
- `make verify` (test → gofmt → vet → golangci-lint) must pass before work is
  accepted.
- Benchmarks against `encoding/json` and `mailru/easyjson` must pass for any
  encode/decode change.
- One task per iteration; report and stop.
- Documentation and plans belong to Keeper; executors do not edit
  `README.md`, `AGENTS.md`, `.opencode/docs/**`, or `.opencode/plan/**`.
- Every completed task is recorded in its own pull request: mark it done in
  `.opencode/docs/tasks.md` and add the plan entry to `.opencode/docs/plan.md`
  before the PR is opened.
- Git: feature branches off `dev`, target `dev`; Conventional Commits with a full
  body; the agent never merges; PRs are opened without labels.
