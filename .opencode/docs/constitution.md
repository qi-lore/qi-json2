# qi-json2 Constitution

A zero-external-dependency Go library for JSON serialization/deserialization (marshaling/unmarshaling) with a **compile-time-enforced, reflection-free** API. **SPEED is the first and primary value and goal**: faster than `encoding/json` and comparable in performance to `mailru/easyjson`, with zero (or fewer than `encoding/json`) allocations when this does not reduce speed. Wire semantics should match `encoding/json` where that does not cost speed. The shipped runtime uses no `reflect`, no `unsafe`, and no `encoding/json`; struct binding is compile-time accessor code, hand-written or generated at build time.

## Preamble

This constitution defines the non-negotiable engineering, protocol, quality, and workflow principles for qi-json2. Every specification, plan, task, pull request, and implementation MUST comply with it. When a proposed change conflicts with this constitution, the constitution prevails unless it is formally amended.

## Core Principles

### I. Spec First

The wire format is JSON (RFC 8259). The exposed API is **compile-time enforced**: the entry points take typed interfaces (`Marshaler`/`Unmarshaler`), not `any`, so the compiler — not runtime reflection — decides what can be encoded or decoded. `encoding/json` is a **reference for wire semantics only**, not an API contract; observable wire semantics SHOULD match it where doing so does not cost speed. The test suite pins the API shape and the observable semantics; the implementation follows the contract those tests enforce. Any intentional divergence MUST be documented and justified.

### II. Test-Driven Development (NON-NEGOTIABLE)

Tests MUST be written before production code. The red-green-refactor cycle is mandatory:

1. Write or update a failing test that expresses the requirement.
2. Confirm the test fails for the expected reason.
3. Implement the minimum code required to make the test pass.
4. Refactor without changing behavior.
5. Re-run all affected tests.

Critical paths MUST have integration tests. Wire-format compatibility with `encoding/json` MUST be covered by the differential tests in the non-shipped `bench/` module (the sole carve-out, §V); the shipped module's tests MUST NOT import `encoding/json`.

### III. Go Coding Standard (NON-NEGOTIABLE)

All Go code MUST follow the `qi-lore-go-style` skill
(`~/.config/opencode/skills/qi-lore-go-style`), which takes precedence over the
Uber Go Style Guide wherever they disagree. See that skill for the full rules.

### IV. Speed First (NON-NEGOTIABLE)

Speed is the project's first and primary value and goal. The library MUST be
faster than `encoding/json` and comparable in performance to `mailru/easyjson`.
Correctness is a prerequisite: speed MUST NOT be obtained by silently changing
wire semantics. Where a design choice only trades speed, the faster option wins
unless it violates a higher principle.

### V. No External Dependencies (NON-NEGOTIABLE)

The library and its runtime path MUST have **no external dependencies** (standard
library only). `mailru/easyjson` is a benchmark/comparison reference only and
MUST NOT be imported by the library's runtime code; it may appear only in
benchmark/test dependencies. No dependency may be added to the runtime path.

`encoding/json` MUST NOT be imported by the shipped module — **including its
tests and benchmarks**. The nested, non-shipped `bench/` module is the sole
carve-out: it exists only to compare against `encoding/json` and
`mailru/easyjson`, and nothing in the shipped module may import it.

### VI. No Reflection in the Runtime (NON-NEGOTIABLE)

The shipped runtime MUST NOT use `reflect` or `unsafe`. Struct binding is
achieved by compile-time accessor code — hand-written or emitted by the
build-time generator (`cmd/qi-json2-gen`). Reflection MAY appear **only** in the
generator, which runs at build time and is never imported by the runtime path.

### VII. Benchmark Gates (MANDATORY)

Every task that adds or changes encoding/decoding behavior MUST ship benchmarks
and MUST NOT be marked done until they pass the mandatory comparison against
**both** `encoding/json` and `mailru/easyjson` (invocations of both libraries are
required). Benchmarks MUST run as part of each task's verification. A performance
regression against `encoding/json` blocks acceptance. Allocation counts MUST be
reported, targeting zero — or fewer than `encoding/json` — when this does not
reduce speed.

### VIII. Task Iteration Protocol (MANDATORY)

All agents MUST obey the Task Iteration Protocol defined in the
`qi-iteration-protocol` skill: one task per iteration, a concise report, then
stop and wait for the user. Do not begin the next task or open a pull request on
your own initiative.

### IX. Git Policy (MANDATORY)

All git and GitHub operations MUST follow the `qi-git-policy` skill. In
particular, pull requests MUST follow its **Pull requests** section (the PR
format). Feature/fix branches target `dev`; only the `dev` → `main` integration
PR may merge into `main`.

### X. Simplicity

Start simple (YAGNI). Justify complexity; prefer the smallest correct change.
Optimizations MUST be driven by measured hot paths, not speculation.

### XI. Versioning & Breaking Changes

Semantic Versioning. Pre-1.0: a backward-compatible fix or documentation change
is a patch; a new or changed capability is a minor. Breaking changes (including
any divergence from `encoding/json` semantics) MUST be called out explicitly.

### XII. The Inherit v1 Trap (NON-NEGOTIABLE)

The predecessor project, `qi-json` v0.5.5, is a reference for the reflection-free,
compile-time-enforced *model* only — never a source of design decisions to copy.
Carrying v1's implementation decisions into qi-json2 is the **"Inherit v1 trap"**
and MUST be avoided. It is a known dead end that has already been hit more than
once.

In particular:

- qi-json2's API and struct-binding layer are **interface-based and non-generic**:
  `Marshaler`/`Unmarshaler` with `EncodeJSON(*Writer)`/`DecodeJSON(*Reader)`.
  Go generics are not used in the API or the binding layer.
- v1's generic `Field[T]`/`Schema[T]` binding table — accessor closures keyed by a
  generic struct type — is a dead end. Do not reproduce it.
- Struct binding is compile-time accessor code built directly on the non-generic
  interfaces, hand-written or emitted by the build-time generator.

When a v1 design looks tempting, treat it as a warning, not a template. If a
decision is genuinely needed, record it in the plan and confirm it with the user;
never silently inherit v1's choice.

## Security Requirements

- Never commit or expose secrets (`.env*`, `*.key`, `*.pem`, credentials).
- Validate at boundaries; fail fast; make illegal states unrepresentable.

## Development Workflow

- Tests → format → vet → lint must pass before work is accepted (`make verify`).
- Benchmarks against `encoding/json` and `mailru/easyjson` must pass before any
  encoding/decoding work is accepted (Principle VII).
- Documentation and plans belong to Keeper; executors MUST NOT create or edit
  `README.md`, `AGENTS.md`, `.opencode/docs/**`, or `.opencode/plan/**`.
- Prefer references to skills over duplicated prose in docs and code comments.
- Reviews verify compliance with this constitution.

## Governance

This constitution supersedes all other practices. Amendments require
documentation, approval, and a migration note. Any pull request or review MUST
verify compliance with it. Complexity must be justified.

### Amendment 2.1.0 — The Inherit v1 Trap (2026-12-01)

Added §XII: qi-json2 MUST NOT inherit qi-json v1's design decisions. The API and
struct-binding layer are interface-based and non-generic; v1's generic
`Field[T]`/`Schema[T]` binding table is a dead end. No code migration is required
(the frozen API is already non-generic); this is a governance rule for future
work.

**Version**: 2.1.0 | **Ratified**: 2026-11-30 | **Last Amended**: 2026-12-01
