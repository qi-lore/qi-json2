# T001 — Deep research: inner construction of `encoding/json` and `mailru/easyjson`

**Task:** T001 — deep research of the inner construction of `encoding/json` and
`mailru/easyjson` (reflect vs codegen, encoder/decoder state machines, buffer
handling, allocation strategy, streaming/token APIs) to inform our
implementation.

**Status:** research deliverable. No production code. TDD gate (§II) does not
apply to this task.

**Purpose.** Establish, from primary sources, exactly *how* the two reference
implementations work, so that T002 (API surface) and T003–T009 (encoder,
decoder, streaming, indent, benchmarks, allocation pass, parity gate) can be
designed against facts rather than folklore. The findings feed the *Speed First*
(§IV), *Minimal Reflection* (§VI) and *No External Dependencies* (§V)
principles of the constitution.

---

## 0. Method and sources

Primary sources inspected directly (unless noted):

- **Go standard library**, installed toolchain **go1.27.3 darwin/arm64**,
  `GOROOT=/Users/aiagent/.local/go`:
  - `encoding/json` (the classic, reflection-based implementation; guarded by
    `//go:build !goexperiment.jsonv2`): `encode.go`, `decode.go`, `scanner.go`,
    `stream.go`, `indent.go`, `fold.go`, `tags.go`, `tables.go`.
  - `encoding/json/jsontext` and `encoding/json/internal/jsonwire` — the new
    low-level JSON syntax layer, `//go:build goexperiment.jsonv2`.
  - `encoding/json/v2` — the new semantic layer (`arshal_default.go`,
    `fields.go`, `doc.go`), `//go:build goexperiment.jsonv2`.
- **`mailru/easyjson`**, upstream `master` (commit
  `89250dbfdd1c0f261addd23a80f255ea3573a3aa`): `README.md`, `helpers.go`,
  `raw.go`, `jwriter/writer.go`, `jlexer/lexer.go`, `jlexer/bytestostr.go`,
  `jlexer/bytestostr_nounsafe.go`, `jlexer/error.go`, `buffer/pool.go`,
  `gen/generator.go`, `gen/encoder.go`, `gen/decoder.go`.
- Normative JSON specs referenced in the code: RFC 4627 / 7159 / 7493 / 8259 /
  8785.

> **Versioning note (important for the plan).** Go 1.25+ ships a *second*
> implementation — `encoding/json/v2` plus the `jsontext` syntax package — behind
> `GOEXPERIMENT=jsonv2`. The current default `encoding/json` is still the classic
> v1 reflection implementation. Our behavioral contract (constitution §I) is the
> **v1 observable semantics**, but v2 is the direction of the standard library and
> its design choices are worth studying (§4). Everything in §1–§3 is v1/easyjson;
> §4 is the new stdlib.

---

## 1. `encoding/json` v1 — the classic, reflection-based baseline

### 1.1 Package layout

| File | Responsibility |
|---|---|
| `encode.go` | Marshal path: `encodeState`, `encoderCache`, per-type `encoderFunc`s, struct-field resolution (`typeFields`), string escaping. |
| `decode.go` | Unmarshal path: `decodeState`, `value`/`array`/`object`/`literalStore`, interface fast paths, `unquote`. |
| `scanner.go` | Byte-at-a-time JSON **syntax** state machine (`scanner`) used by both encode (compact/validate) and decode. |
| `stream.go` | Streaming: `Decoder` (buffer + token state machine), `Encoder`, `RawMessage`, `Token`/`Delim`. |
| `indent.go` | `Indent`, `Compact`, `HTMLEscape` — scanner-driven reformatting. |
| `fold.go` | Case-folding for struct-key matching (`foldName`). |
| `tags.go` | `json` struct-tag parsing. |
| `tables.go` | `safeSet` / `htmlSafeSet` ASCII escape lookup tables. |

### 1.2 Marshal path

**Entry point and buffers.** `Marshal` (encode.go:204) takes an `*encodeState`
from a `sync.Pool` (`encodeStatePool`, encode.go:312), serializes, copies the
result with `append([]byte(nil), e.Bytes()...)` so the pooled buffer can be
returned, and `Put`s it back. `encodeState` embeds a `bytes.Buffer` plus
`ptrLevel`/`ptrSeen` for **cycle detection** (only engaged after
`startDetectingCyclesAfter = 1000` nested pointer levels, encode.go:310).

**Per-type encoder resolution.** `reflectValue` → `valueEncoder` → `typeEncoder`
(encode.go:387). Encoders are memoized in `encoderCache sync.Map`
(`map[reflect.Type]encoderFunc`). Recursive types are handled with an
`sync.OnceValue` "indirect" closure that is stored *before* the type is fully
built, so a self-referential type resolves to the indirect wrapper
(encode.go:392–411). `newTypeEncoder` (encode.go:420) first checks the
`Marshaler` / `encoding.TextMarshaler` interfaces (including the
pointer-receiver / `CanAddr` case via `condAddrEncoder`), then dispatches on
`reflect.Kind` to a specialized `encoderFunc`.

**The core insight:** the *dispatch* is reflective, but the *hot loop* is not —
each kind gets a hand-written function (`boolEncoder`, `intEncoder`,
`uintEncoder`, `floatEncoder`, `stringEncoder`, `structEncoder`, `mapEncoder`,
`sliceEncoder`, `arrayEncoder`, `ptrEncoder`, `interfaceEncoder`). Field/tag
parsing and interface checks happen **once per type** and are cached; steady
state is a tree of function calls over `reflect.Value`s.

**Structs.** `newStructEncoder` precomputes `cachedTypeFields(t)` (a `sync.Map`
cache, encode.go:1328) → `structFields{list, byExactName, byFoldedName}`. Each
`field` carries a precomputed `index []int` (walk path through embedded structs),
`nameNonEsc` and `nameEscHTML` (the fully-quoted `"name":` prefix, pre-escaped
for both modes), `omitEmpty`/`omitZero` flags and a per-field `encoder`
(encode.go:1067–1084, 1174–1189). `typeFields` (encode.go:1092) implements the
full Go embedding/dominance rules (BFS over anonymous fields, tag-vs-no-tag
tie-breaking, `dominantField`) and produces deterministic ordering.

**Maps.** `mapEncoder.encode` (encode.go:764) allocates a
`[]reflectWithString` of `v.Len()`, resolves each key (`resolveKeyName`:
string / `TextMarshaler` / integer→decimal), then **sorts** with
`slices.SortFunc` + `strings.Compare`, then emits. Key sorting is required to
match `encoding/json` output and is a measurable cost for large maps.

**Primitives.**
- bool/int/uint: `strconv.AppendBool` / `AppendInt` / `AppendUint` into
  `e.AvailableBuffer()` (encode.go:544–566).
- float: ES6-style formatting — `'f'` normally, `'e'` when `abs < 1e-6 ||
  abs >= 1e21`, with the `e-09`→`e-9` cleanup (encode.go:570–602).
- `[]byte`: base64 via `base64.StdEncoding.AppendEncode` (encode.go:823).
- strings: `appendString` (encode.go:998) — scans bytes, fast-paths the
  `safeSet`/`htmlSafeSet` tables, escapes control chars, `\<`,`\>`,`\&` (HTML
  mode), `U+2028`/`U+2029`, and coerces invalid UTF-8 to `\ufffd`.

**Errors.** Serialization errors abort via `panic(jsonError{err})`, caught by a
`recover` in `encodeState.marshal` (encode.go:332–349) — panic/recover as a
control-flow optimization to avoid `error` checks on every write.

### 1.3 Unmarshal path

**Two-pass design.** `Unmarshal` (decode.go:103) first runs `checkValid` over
the *whole* input with the scanner (decode.go:108) so it never builds a half
value before discovering a syntax error, then decodes.

**The scanner state machine** (`scanner.go`). A `scanner` is a single `step
func(*scanner, byte) int` pointer plus a `parseState []int` stack
(`parseObjectKey`/`parseObjectValue`/`parseArrayValue`) and a running byte
offset. Key facts:
- One state-transition function per grammar position (`stateBeginValue`,
  `stateInString`, `stateNeg`, `state1`, `state0`, `stateDot`, `stateE`, … ,
  `stateTru`, `stateFals`, `stateNul`, `stateEndValue`, `stateEndTop`).
  The code comment notes using a function pointer was ~10% faster than an
  integer-switch on the author's machine (scanner.go:69–73).
- Returns opcodes (`scanContinue`, `scanBeginObject`, `scanObjectKey`,
  `scanEndObject`, `scanEnd`, `scanError`, …) so callers can drive
  validation, compaction and indentation from the same machine.
- `maxNestingDepth = 10000` guards stack overflow (scanner.go:148).
- Scanners are pooled (`scannerPool`) and *dropped* if `parseState` grew past
  1024 (scanner.go:103–109).

**decodeState** (decode.go:214) holds `data`, `off`, `opcode`, a `scanner`,
`errorContext`, `savedError`, and the `useNumber` / `disallowUnknownFields`
flags. The driver is `value` → `array`/`object`/`literalStore`.

- **`rescanLiteral`** (decode.go:323) — because syntax was already validated,
  literals are tokenized with a tight byte loop instead of the full scanner.
- **`indirect`** (decode.go:433) walks/allocates pointers and detects
  `Unmarshaler` / `encoding.TextUnmarshaler`, carefully preserving
  addressability (`haveAddr`).
- **Struct field lookup**: exact map hit first, then folded
  (`fields.byFoldedName[string(foldName(key))]`) — this is the **case-insensitive
  matching** documented as a security consideration (decode.go:36–40, 700–703).
  The `f.index` path is walked, allocating embedded pointers as needed.
- **Interface fast path**: decoding into `any` bypasses reflection entirely via
  `arrayInterface` / `objectInterface` / `literalInterface` (decode.go:1031–1161)
  building `[]any` / `map[string]any` directly.
- **Numbers**: `json.Number` (string) or `strconv.ParseFloat(s,64)`;
  integers/floats via `ParseInt`/`ParseUint`/`ParseFloat` with `Overflow*`
  checks (decode.go:1003–1026).
- **Strings**: `unquoteBytes` (decode.go:1194) avoids allocation when no escapes
  are present (returns a subslice of the input); otherwise decodes `\uXXXX`
  incl. UTF-16 surrogate pairs into freshly allocated bytes.
- **Errors are accumulated**, not fatal: first error saved
  (`saveError`), decoding continues "as best it can".

### 1.4 Streaming and token API (`stream.go`)

- **`Decoder`** buffers from an `io.Reader` and reads whole values:
  `readValue` (stream.go:103) scans until `scanEnd`, inventing a space byte to
  avoid blocking on `}`/`]`; `refill` slides consumed data down and grows the
  buffer by `2*cap+512`. `Decode` then runs `decodeState` over the slice.
- **Token API**: `Token()` (stream.go:382) is a separate `tokenState` machine
  (`tokenTopValue`, `tokenArrayStart/Value/Comma`, `tokenObjectStart/Key/Colon/
  Value/Comma`) layered on `peek`/`Decode`; returns `Delim`, `bool`, `float64`,
  `Number`, `string`, `nil`. `More`, `InputOffset`, `Buffered`, `UseNumber`,
  `DisallowUnknownFields` round out the surface.
- **`Encoder`** reuses `encodeState` from the pool, appends a `\n` per value,
  and supports `SetIndent` / `SetEscapeHTML`. `RawMessage` is the escape hatch
  for precomputed JSON.

### 1.5 Indentation (`indent.go`)

`appendIndent` (indent.go:128) re-scans with the *same* scanner and re-emits
semantically meaningful bytes, inserting whitespace by depth. Empty containers
are suppressed (`{}`/`[]`). `MarshalIndent` sizes its output with
`indentGrowthFactor = 2` (indent.go:107) to avoid reallocation. `Compact` and
`HTMLEscape` share the same scanner-driven skeleton.

### 1.6 Allocation strategy summary (v1)

- Pooled `encodeState` (`sync.Pool`) reused across `Marshal`/`Encode`.
- Pooled `scanner` (`sync.Pool`), dropped if oversized.
- Per-type caches: `encoderCache` and `fieldCache` (`sync.Map`).
- Pre-baked per-field name bytes (escaped and non-escaped).
- Map encoding **always allocates** a key slice and sorts.
- No `unsafe`.

### 1.7 Known cost centers (the things we must beat)

1. `reflect.Value` traversal + per-kind `encoderFunc` indirection on every value,
   plus `reflect.TypeAssert`/`Implements` work in interface paths.
2. Double scan on decode (validate, then decode) — safe but re-reads input.
3. Map key sorting allocation.
4. Per-field `reflect.Value.Field(i)` walks through `index` for embedded fields.
5. Interface boxing (`v.Interface()`) in several paths.

---

## 2. `mailru/easyjson` — codegen-based performance reference

### 2.1 Model

easyjson is **codegen-first**: a generator (`easyjson` binary) reads Go source,
reflects over the declared types **at build time**, and emits
`<file>_easyjson.go` containing straight-line marshal/unmarshal funcs with **no
runtime reflection**. README claims ~4–5× over `encoding/json` and 2–3× over
other packages.

### 2.2 Generation (`gen/`)

- `gen/generator.go` — `Generator` reflects over the target package's types
  (`Add`/`addType`), prints a header/imports, and drives per-type codegen.
  Options: `-all`, `-omit_empty`, `-omitzero`, `-snake_case`,
  `-lower_camel_case`, `-disallow_unknown_fields`, `-disable_members_unescape`,
  `-byte`, `-no_std_marshalers`, `-stubs`, `-build_tags`, and
  `easyjson:skip` / `easyjson:json` comment directives.
- `gen/encoder.go` — `genTypeEncoderNoCheck` emits `w.Int64(...)`,
  `w.String(...)`, etc., per statistic type; `genStructEncoder` /
  `genStructMarshaler` emit `MarshalEasyJSON`/`MarshalJSON`.
- `gen/decoder.go` — `genStructDecoder` (decoder.go:500) emits, per struct:

  ```go
  in.Delim('{')
  for !in.IsDelim('}') {
      key := in.UnsafeFieldName(false)
      in.WantColon()
      switch key {
      case "Field1":  ... in.Int64() ...
      case "Field2":  ... in.String() ...
      default:        in.SkipRecursive()
      }
      in.WantComma()
  }
  in.Delim('}')
  ```

  The field dispatch is a **`switch` on the key string** — no map, no
  case-folding (explicitly a non-goal; README notes case-insensitive matching
  is not provided "due to the significant performance hit").

### 2.3 Writer (`jwriter/writer.go`)

Append-oriented `Writer` over a `buffer.Buffer`. Notable:
- Primitive methods reserve exact capacity via `Buffer.EnsureSpace(n)` then
  `strconv.Append*` directly into `Buffer.Buf` (writer.go:112–286). `Str`
  variants wrap numbers in quotes (`"123"`).
- `String` escapes via `htmlEscapeTable` / `htmlNoEscapeTable` (128-entry bool
  tables built with `getTable`), appending non-escape spans as slices.
- Custom base64 for `[]byte`, ES6-ish float via `strconv.AppendFloat(..., 'g',
  -1, bits)` (note: `'g'`, not v1's `'f'`/`'e'` cutoff logic — a **semantic
  divergence** from `encoding/json`).
- Errors are **sticky** (`w.Error`) rather than panicking.

### 2.4 Lexer (`jlexer/lexer.go`)

Demand-driven, parser-aware `Lexer` over `Data []byte`:
- `FetchToken`/`scanToken` (lexer.go:~70) is the token state machine:
  `wantSep` (expecting `,`/`:`), `firstElement`, and token kinds
  (`TokenDelim/TokenString/TokenNumber/TokenBool/TokenNull`).
- `fetchString`/`findStringLen`/`unescapeStringToken` — computes exact length,
  unescapes only when needed.
- **Zero-copy**: `bytestostr.go` `bytesToStr` uses `unsafe.Pointer` to alias
  `[]byte`→`string` (with a `easyjson_nounsafe` fallback ~1.5× slower).
  `UnsafeString`/`UnsafeBytes`/`UnsafeFieldName` expose the aliasing for
  `switch`-statement matching.
- `StringIntern` uses `github.com/josharian/intern` to dedupe repeated field
  names.
- `SkipRecursive`, `Raw`, `Consumed`, `Delim`/`IsDelim`, typed getters
  (`Int64`, `Uint*`, `Float*`, `Bool`, `Bytes`).

> Note: the `jlexer` package imports `github.com/josharian/intern` and
> `encoding/json` (for fallbacks), i.e. easyjson's *runtime* is **not**
> dependency-free. Our constitution §V forbids this for us.

### 2.5 Buffers (`buffer/pool.go`)

A **chain of `[]byte` chunks** instead of one growing slice:
- `PoolConfig{StartSize:128, PooledSize:512, MaxSize:32768}`; a size-classed
  `map[int]*sync.Pool` reuses chunks ≥512B (pool.go:450–497).
- `EnsureSpace` keeps the current chunk; on overflow the old chunk is pushed to
  `bufs` and a new chunk (`cap*2`, capped at `MaxSize`) is taken from the pool.
- `DumpTo` writes all chunks via `net.Buffers` (scatter-gather, no copy);
  `BuildBytes(reuse...)` flattens (reusing a caller slice when large enough);
  `ReadCloser()` yields a zero-copy reader over the chunks.

### 2.6 easyjson trade-offs (relative to `encoding/json`)

**Wins:** no runtime reflection; straight-line code; zero-copy lexer; chunked
pooled buffers; scatter-gather output.
**Costs:** mandatory codegen step and a Go build environment; **divergent
semantics** (float `'g'` formatting, no case-insensitive field match, different
tag options, `unsafe`); runtime package has third-party deps; no built-in
generic streaming-token API compatible with `encoding/json`'s
`Decoder.Token()`.

---

## 3. Side-by-side comparison

| Dimension | `encoding/json` v1 | `mailru/easyjson` |
|---|---|---|
| Dispatch | runtime reflection + per-type cached `encoderFunc` | **generated** per-type funcs |
| Runtime reflection | extensive (encode & decode) | none |
| Field lookup (decode) | exact map → case-folded map | generated `switch key` (case-sensitive) |
| Field name setup | precomputed per field, cached | baked into generated literals |
| Lexer/parser | byte-at-a-time `step` state machine, double pass | demand-driven token lexer, single pass |
| Buffers | one pooled `bytes.Buffer`-like `encodeState` | chunk chain + size-classed `sync.Pool`, scatter-gather out |
| `unsafe` | none | `[]byte`↔`string` aliasing |
| Streaming/token API | full `Decoder`/`Encoder`/`Token`/`Delim` | custom `MarshalEasyJSON`/`UnmarshalEasyJSON`; HTTP helpers |
| Float format | ES6 (`'f'`/`'e'` cutoffs) | `'g'` — **differs** |
| Case-insensitive keys | yes (security-documented) | no |
| External deps | none | `josharian/intern` (runtime) |
| API compatibility | the contract itself | not drop-in |

---

## 4. The new stdlib: `encoding/json/v2` + `jsontext` (Go 1.25+)

Worth studying because it is where the standard library is heading and it
**separates syntax from semantics**:

- **`jsontext`** — pure syntax. `Encoder`/`Decoder` stream `Token`/`Value`,
  with a bit-packed 64-bit `stateEntry` stack (`state.go`) and an
  `objectNameStack` for duplicate-name detection and namespace tracking; token
  kinds; `Options`. Buffers are three distinct `sync.Pool`s
  (`bufferedEncoderPool`, `streamingEncoderPool`, `bytesBufferEncoderPool`)
  with **utilization statistics** (`bufferStatistics.strikes`) to avoid pinning
  large buffers (`pools.go`). `jsonwire` is the stateless helpers layer
  (`QuoteRune`, `CompareUTF16` for RFC 8785 canonical ordering, invalid-UTF-8
  detection).
- **`encoding/json/v2`** — semantics. Per-type `arshaler`s built once
  (`makeDefaultArshaler`, `makeStructArshaler`, `makeMapArshaler`, …) and cached
  (`arshal_default.go`). Still reflective, but the type logic is compiled into
  closures with `uintSet64`/`uintSet` bitsets for field-membership tests, and it
  **fixes** v1 quirks (deterministic map ordering, `case:strict|ignore`,
  duplicate-name handling, no HTML escaping by default, no case-insensitive
  matching unless requested).

**Takeaways:** (a) the syntax/semantics split is a clean architecture we can
mirror; (b) utilization-aware buffer pooling is a refinement over a naive
`sync.Pool`; (c) v2 keeps reflection but pushes all type logic to build-once
closures — a middle ground between v1 and full codegen.

---

## 5. Implications for qi-json2

Constraints from the constitution: **API- and semantics-compatible with
`encoding/json`** (§I), **faster than `encoding/json` and comparable to
easyjson** (§IV), **no external runtime dependencies** (§V), **minimal
reflection** (§VI), **benchmarks vs both libs** (§VII).

Direct consequences:

1. **We cannot be 100% codegen with divergent semantics.** easyjson's speed comes
   partly from semantics we are forbidden to change. Our generated paths must
   reproduce v1's observable behavior (float `'f'`/`'e'` cutoffs, HTML escaping
   default-on for `Marshal`, case-insensitive field matching, `,string`,
   `omitempty`/`omitzero`, map key sorting).
2. **Hybrid is the realistic architecture.** Adopt easyjson's *build-time code
   generation* for speed (no runtime `reflect.Value` traversal on hot paths),
   but (a) generate code that mirrors v1 semantics exactly, and (b) keep a
   **reflection fallback** (`reflect`-based generic path) for types/modes without
   a generated specialization and for the `any`-interface cases. Reflection
   must be *outside* the steady-state hot path and measured (§VI).
3. **Reuse the good ideas, not the code.**
   - Byte-at-a-time `step` state machine for validation/compaction/indent
     (scanner.go) — simple, well-tested, already minimal-alloc; but consider a
     single-pass decode to remove v1's double scan cost (with a fast pre-validate
     only where cheap).
   - easyjson's chunked, size-classed pooled buffers + `net.Buffers`
     scatter-gather output (buffer/pool.go) — directly portable and dependency-free.
   - v2's utilization-aware pooling (pools.go) as a refinement to avoid pinning
     huge buffers.
   - Precomputed per-field name literals + a `switch key` decode dispatch — but
     we must add a **folded** match to preserve case-insensitivity.
4. **Streaming/token parity is non-negotiable** (§I). We must implement
   `Decoder.Token()`/`Delim`/`More`/`UseNumber`/`DisallowUnknownFields`,
   `Encoder` + `SetIndent`/`SetEscapeHTML`, `RawMessage`, `Compact`/`Indent`/
   `HTMLEscape` — the v1 surface is the contract pinned by tests.
5. **Allocation budget.** v1's map sort allocates; easyjson avoids reflection but
   its lexer still allocates on escaped strings. Our targets: pooled
   encoder/decoder state (zero steady-state alloc), no allocation for
   unescaped strings (subslice), optional key-sort avoidance where semantics
   allow, and `sync.Pool` buffers with size classes.
6. **Benchmark harness (T007) is load-bearing.** It must run **both**
   `encoding/json` and `mailru/easyjson` on identical inputs (twitter-status-like
   corpus, big marshaling, small request) and report throughput **and**
   `b.ReportAllocs()` counts, so T008/T009 gates (§VII) are objective.

### Risks / open questions

- **Codegen vs the "no external deps" rule**: a generator is a *build-time*
  tool. §V constrains the *runtime path*; confirm the generator may use
  `go/ast` + `reflect` at build time. (Likely yes — stdlib only.)
- **API compatibility depth**: how far must `encoding/json` quirks be reproduced
  (HTML-escaping defaults, `,string`, embedded-field dominance, `Number`
  handling)? T002 must pin this with tests before T003.
- **Reflection-fallback boundary**: which types/modes are "generated" vs
  "reflected", and does the boundary cost a branch on the hot path?
- **Concurrency**: is the runtime expected to be goroutine-safe like
  `encoding/json` (stateless `Marshal`/`Unmarshal`)? Pools are already
  concurrency-safe; confirm.
- **Does v2 adoption change our contract?** If the repo later targets
  `GOEXPERIMENT=jsonv2`, semantics shift (map ordering, case matching). Assume
  v1 semantics for now.

---

## 6. References

- Go stdlib (go1.27.3): `encoding/json/{encode,decode,scanner,stream,indent,fold,tags,tables}.go`;
  `encoding/json/jsontext/{doc,state,encode,token,pools}.go`;
  `encoding/json/internal/jsonwire/wire.go`; `encoding/json/v2/{doc,arshal_default,fields}.go`.
- `mailru/easyjson` (master `89250db`): `README.md`, `helpers.go`, `raw.go`,
  `jwriter/writer.go`, `jlexer/lexer.go`, `jlexer/bytestostr.go`,
  `buffer/pool.go`, `gen/{generator,encoder,decoder}.go`.
- RFCs: 4627, 7159, 7493, 8259, 8785.
