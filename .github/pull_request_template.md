<!--
Thanks for your contribution. Please follow the project git policy:
Conventional Commits with a full body, and a branch off `dev` that targets
`dev`.
-->

> When this pull request closes an issue, start the description with
> `Closes: #<issue-number>`.

## Problem

<!-- What problem does this change solve? Link the issue with `Closes: #N`. -->

## Solution

<!-- What does this change do, and how? Note any non-obvious decisions. -->

## Verification

<!-- The commands you ran and their results, for example: -->

- `make verify` — passes with `0 issues`.
- `make bench` — for codec changes, the comparison against `encoding/json` and
  `mailru/easyjson` passes with no regression.

## Checklist

- [ ] Commits follow Conventional Commits with a full body (what and why).
- [ ] The branch is based on `dev` and targets `dev`.
- [ ] `make verify` passes (`0 issues`).
- [ ] Benchmarks were run for any encoding/decoding change (`make bench`).
- [ ] This pull request is opened without a label set.
