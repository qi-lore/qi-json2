# Contributing to qi-json2

Thanks for your interest in `qi-json2` — a zero-dependency, speed-first JSON
library for Go. Contributions of every kind are welcome: bug reports, feature
requests, documentation fixes, and code.

By taking part you agree to follow our
[Code of Conduct](CODE_OF_CONDUCT.md). Please report unacceptable behavior to
the enforcement contact named there.

## Ways to contribute

- **Report a bug** — open an issue with the **Bug report** template. Include a
  minimal reproduction; the template asks for everything we need.
- **Request a feature** — open an issue with the **Feature request** template
  and describe the problem it solves.
- **Send a pull request** — for a bug fix, a feature, a test, or a docs
  improvement. For anything non-trivial, please open an issue first so we can
  agree on the approach before you write code.

## Toolchain

`qi-json2` requires **Go 1.24 or newer** (see `go.mod`). The module has **no
external dependencies** in its runtime path — the standard library only. Do not
add a dependency to the shipped module.

## Getting started

```bash
git clone https://github.com/qi-lore/qi-json2
cd qi-json2
make verify
```

## Make targets

The `Makefile` is the entry point for every routine task:

| Command | What it does |
|---|---|
| `make verify` | The required checks, in order: `test` → `fmt-check` → `vet` → `lint`. Run this before every push. |
| `make test` | Run the test suite (`go test ./... -count=1`). |
| `make race` | Run the test suite under the race detector. |
| `make bench` | Run the nested `bench/` module: benchmarks against `encoding/json` and `mailru/easyjson`. |
| `make generate` | Regenerate the code-generator fixture with `cmd/qi-json2-gen`. |
| `make fmt` | Format all Go files in place (`gofmt -w .`). |

`make verify` is the gate: it must pass with `0 issues` before any change is
accepted.

## Development workflow (TDD)

Test-Driven Development is **mandatory** — see the project constitution,
Principle II. The red-green-refactor cycle is not optional:

1. Write a failing test that expresses the requirement.
2. Confirm it fails for the expected reason (the **red** step).
3. Implement the minimum code required to make it pass (the **green** step).
4. Refactor without changing behavior.
5. Re-run all affected tests.

Tests must be fast, deterministic, and hermetic — no network access and no
external services — so the whole suite runs with `make test`.

### Benchmark gate

Any change that adds or alters encoding/decoding behavior **must** ship
benchmarks and **must** pass the mandatory comparison against **both**
`encoding/json` and `mailru/easyjson` (constitution Principle VII):

```bash
make bench
```

A performance regression against `encoding/json` blocks acceptance. Report the
allocation counts (`b.ReportAllocs()`), targeting zero — or fewer than
`encoding/json` — where this does not reduce speed.

## Branch model

Branches follow
[Conventional Branch](https://conventionalbranch.org/) — a type (`feature`,
`fix`, `chore`, …) and a short kebab-case summary, for example
`feature/streaming-decoder` or `fix/number-overflow`. Do not use AI-agent
prefixes (`ai/`, `copilot/`, `cursor/`, `claude/`, `codex/`).

- Branch off `dev` and **target `dev`** with your pull request.
- `dev` is the integration branch; `main` is the production mainline.
- Only the `dev` → `main` pull request may merge into `main`. Never open a
  feature branch against `main`.

## Commits

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/)
**with a full body** — what changed, why, and any non-obvious decision:

```
feat(decode): zero-copy unescaped string reads

Add a fast path that returns the input slice when a JSON string needs no
unescaping, avoiding the copy and the allocation on the common case. This
keeps decode at or below encoding/json's allocation count.
```

The header is `type(scope): description`; the body explains the change. An
empty body fails CI.

## Pull requests

Open your pull request against `dev`. Its description **must** contain a
concise problem statement and a solution summary, and the `.github`
pull request template will guide you. If the pull request closes an issue,
start the description with `Closes: #<issue-number>`.

- Open the pull request **without labels** — do not suggest or apply a label
  set.
- Make sure `make verify` passes; for codec changes, make sure `make bench`
  passes too.

Thanks again for contributing!
