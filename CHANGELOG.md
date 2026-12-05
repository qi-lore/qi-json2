# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-12-05

### Added

- Public re-exports of the struct-binding helpers (`WriteStringSlice`,
  `WriteBoolSlice`, `WriteInt64Slice`, `WriteUint64Slice`, `WriteFloat64Slice`,
  `WriteStructSlice`, `ReadStringSlice`, `ReadBoolSlice`, `ReadInt64Slice`,
  `ReadUint64Slice`, `ReadFloat64Slice`, `ReadStructSlice`, `IfNotNull`) on the
  `json` package, as thin delegates over `internal/bind`.

### Fixed

- The build-time generator (`cmd/qi-json2-gen`) now emits accessors that import
  only the public `github.com/qi-lore/qi-json2` package instead of the module's
  `internal/{encode,decode,bind}` tree. Generated code previously could not
  compile for an external consumer, because Go forbids importing another
  module's `internal/` tree. A nested external module (`compat/`, exercised by
  `make external` and a CI job) now guards that generated accessors compile and
  round-trip outside the library module.

## [0.1.4] - 2026-12-05

### Added

- Registered the review remediation plan: planned tasks T025–T039 in
  `.opencode/docs/tasks.md`, and the findings, decisions and execution ordering
  in `.opencode/docs/plan.md`. Documentation-only; no runtime change.

### Changed

- README `Status` version corrected to the released version and a "Not
  recommended for production use" warning added. Documentation-only.

## [0.1.3] - 2026-12-01

### Changed

- README opening tagline reworded from "A zero-dependency JSON library for Go
  with an `encoding/json`-compatible API." to "…on Go…". Documentation-only; no
  runtime change.

## [0.1.2] - 2026-12-01

### Added

- GitHub community health files: `CODE_OF_CONDUCT.md` (Contributor Covenant
  v2.1), `CONTRIBUTING.md`, YAML issue forms for bug reports and feature
  requests under `.github/ISSUE_TEMPLATE/`, and a pull request template
  (`.github/pull_request_template.md`). Documentation-only; no runtime change.
- `AGENTS.md` records the workflow rule that every completed task is marked done
  in `.opencode/docs/tasks.md` and logged in `.opencode/docs/plan.md` before its
  pull request is opened.

## [0.1.1] - 2026-12-01

### Added

- White-box tests for the error, misuse and edge branches of the shipped
  packages, raising whole-module statement coverage from 89.9% to 97.0%
  (test-only; no runtime behaviour change). The README coverage badge now
  reports 97.0%.

## [0.1.0] - 2026-12-01

### Added

- Reflection-free, compile-time-enforced API: the `Marshaler`/`Unmarshaler`
  interfaces (`EncodeJSON`/`DecodeJSON`), with no `any` entry points.
- Public facade: `Marshal`, `Unmarshal`, `MarshalIndent`, `Valid`; streaming
  `Encoder`/`Decoder`; `RawMessage` and `Number`.
- Reflection-free syntax layer (`internal/scanner`): single-pass `Valid` and a
  pull tokenizer.
- Reflection-free encoder core (`internal/encode`) and decoder core
  (`internal/decode`).
- Struct binding helper layer (`internal/bind`) and the build-time code
  generator `cmd/qi-json2-gen`.
- A non-shipped comparative benchmark harness (`bench/`) against
  `encoding/json` and `mailru/easyjson`, with a performance-parity gate
  (`bench/parity_test.go`) and a committed report (`docs/benchmarks.md`).
- CI workflows (verify, forbidden-imports, commit-message, branch-flow) and the
  forbidden-imports guard.
- `README.md`, the Apache-2.0 `LICENSE`, and the project documentation.

### Changed

- Performance: faster than `encoding/json` on every benchmarked case,
  comparable to `mailru/easyjson`, with decode allocations at or below
  `encoding/json`.

[Unreleased]: https://github.com/qi-lore/qi-json2/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/qi-lore/qi-json2/compare/v0.1.4...v0.2.0
[0.1.4]: https://github.com/qi-lore/qi-json2/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/qi-lore/qi-json2/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/qi-lore/qi-json2/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/qi-lore/qi-json2/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/qi-lore/qi-json2/releases/tag/v0.1.0
