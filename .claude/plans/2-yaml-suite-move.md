> [!NOTE]
> 2026-12-03: open 1 (freeze the vocabularies) described as a decision, a written promise and a test, and parked
> for a later release, after the labels are trusted.
> 2026-12-03: status board added; the triage note archived. Everything ahead is in "Carried over", Open.
> 2026-11-27: v0.0.4 released and adopted by go-yaml master (`fd6a49c2`, pushed): action 2 closed. The codec nil-key
> panic is fixed in go-yaml (action 4). Open items re-checked: 3, 4 and 10 measured on the v0.0.4 compact corpus, 9
> corrected (13 patches, not 3). The doc site now documents the YAML suite (plan 1).
> 2026-11-26: `patchPlainQuestionMark` dropped (`bb2288a`) and a `{?}` reach shape added (`478024d`): the compact corpus
> changed (28,279 cases), so action 2b, v0.0.4, is due.
> 2026-11-26: go-yaml's stream 4 (test suite generator and oracle) merged in, section "Carried over from go-yaml's
> stream 4". Its go-yaml half stays in go-yaml's stream 22.
> Last revision: 2026-11-26. Tagged v0.0.3 (action 2).
> Opened 2026-11-23. Opened when Fred asked to start moving go-yaml's `yamlcorpus` and `yamlgen` into `yaml/`.
> Step 1 done on go-yaml branch `test/conformance-suites-layout` (`b30499df`). Fred settled both open questions the same day.

# Stream 2 -- the YAML suite moves in

## Status board (2026-12-03)

- ✅ **Done**
  - the move: `yaml/` (oracle), `yaml/yamlgen` (generator, `yamlbuild`), `yaml/corpus` (embedded corpus),
    `yaml/consensus`, `yaml/calibrate`; go-yaml's tests sorted (actions 1, 3, 5, 6);
  - releases v0.0.3 to v0.0.5; go-yaml requires the released modules (action 2);
  - the doc site documents the YAML suite (archived plan 1).
- 📝 **Ahead**, from "Carried over from go-yaml's stream 4", ranked:
  1. Settle §10.2.2 and the JSON schema's answers (open 6): about an hour, decides five rows.
  2. Export a "does YAML 1.1 resolve this text" predicate from `yamlgen` (open 5): asked for by go-yaml.
  3. A rendering expectation in `suite.Case` (open 2): it changes the wire form.
  4. Features for the enumerated shapes (open 4): all 131 `shape/` cases carry none.
  5. The spec walk (open 7) and the indicator lookahead audit (open 8).
- ⏸️ **Parked** for a future release: freeze the vocabularies (open 1), once the labels are trusted.
- 🔍 **To measure**: signature granularity over a `Full()` draw (open 10); which byte mutations keep a feature
  (open 3).
- ❌ **Known limits**, no action planned: the 13 grammar patches are ours alone (open 9); semantic properties have no
  oracle for the hardest cases (open 11).

## Summary

Move the YAML corpus builder (`yamlcorpus`, 10,275 lines) and the YAML generator (`yamlgen`, 16,415 lines) from
`go-yaml/internal/testintegration` into `yaml/` here, so the YAML suite sits beside the JSON one and ships from this
repo. This continues go-yaml's stream 16 (`go-yaml/.claude/plans/16-conformance-split.md`), whose five rulings of
2026-09-19 still hold. The hard rule: nothing moved here imports go-yaml, tests included.

The move cannot be a `git mv`. `yamlgen`'s non-test code imports go-yaml's `codec` and `token`, and 33 of the 51 test
files import go-yaml. Each needs a decision before it moves.

## Context

**Coupling, measured with `go list` on 2026-11-22.**

| package | non-test code imports | test files importing go-yaml |
|---|---|---|
| `yamlcorpus` | `yamlgen`, this repo's `stance`, `suite`, `yaml` -- clean | 26 of 27 by grep, see the table below |
| `yamlgen` | **`codec`, `token`**, `rapid`, this repo's `stance` | 24 of 24 by grep |

**What `yamlgen` takes from go-yaml** (code lines only):

| symbol | where | used for |
|---|---|---|
| `codec.MapSliceSeq`, `MapItem`, `NewMapSliceSeq` | `value.go` (`orderedMapDecoded`), `reading.go` (`legacyOrderedMap`), `target.go` (`jsonNumbers`) | the expected value of an `!!omap`, kept in order |
| `codec.Base64` | `value.go:308` (`Binary.Decoded`), `value.go:532` | the expected value of a `!!binary` |
| `token.KeyKind`, `token.Key*` | `value.go:623` (`keyKind`) | key identity, for duplicate-key detection |

`Value.Decoded()` feeds `Written.Means`, which `MeaningJSON` writes into the corpus. So these types shape the
artifact, but only through their JSON form. Replacing them with `yamlgen`'s own types is safe if the regenerated corpus
is byte-identical.

This is stream 16 trajectory 1, which listed only `value.go` and `reading.go` on 2026-09-19; `target.go` has been added
since. In `yamlcorpus`, the non-test imports of go-yaml found then are gone.

**Test files, by what they import from go-yaml** (excluding `yamlcorpus` and `yamlgen` themselves):

| imports | files | likely destination |
|---|---|---|
| nothing | 18 | move with the package |
| `codec` only | 7 (`stated`, `reduce`, `samevalue`, `key_naming`, `stream`, `reading_library`, `intspelling`) | re-check after step 1: some only compare against codec types |
| `parser`, root, `ast`, `errors` | 20 (`fixed_test.go` alone is 3,479 lines) | mostly score go-yaml: stay in go-yaml |
| `goyaml`, `libfyaml`, `perlref` | 5 (`key_collision`, `oracle`, `consensus`, `key_model`, `strictness`) | the future `consensus` module |
| go-yaml `internal/yamltestsuite` | 1 (`census`) | here, reading this repo's `internal/yamltestsuite` |

Stream 16 gives the rule for each file: tests that score go-yaml stay there; tests of the generator or corpus that need
*a* parser go to a `testintegration` module here; tests that need no parser move with the package.

**What go-yaml needs afterwards.** The tests that stay in go-yaml still drive `yamlgen` (rapid generators, `Value`,
`Write`) and read the corpus. So `yamlgen` must be public here, at `yaml/yamlgen`, and go-yaml must require this module
by version.

## Trajectory

1. ✅ **Cut `yamlgen`'s imports of `codec` and `token`** -- in go-yaml, before anything moves
   - `yamlgen` gets its own ordered map (ordered pairs, `All()`, a `MarshalJSON` writing keys in order), its own
     base64 string type, and its own key-kind enum.
   - The tests that compare `Decoded()` with go-yaml's decoder convert at the comparison, in go-yaml.
   - Gate: `go list` shows no go-yaml import in `yamlgen`'s non-test code, and the regenerated `yaml-smoke.jsonl.gz` is
     byte-identical.
2. ✅ **Sort the 51 test files** into move, stay, consensus -- a table in this plan, reviewed by Fred.
3. ✅ **Move** `yamlgen` to `yaml/yamlgen`, and merge go-yaml's `yamlcorpus` into `yaml/` (package `yamlcorpus`, which
   already holds the oracle). One import commit, as for the first import.
4. ✅ **go-yaml consumes this module**: the tests that stay import `yaml`, `yaml/yamlgen`, and read the corpus.
   Needs a tag here to drop the `replace`.
5. ✅ **The embedded YAML corpus** (1.1 MiB) goes to its own module, `yaml/corpus` -- Fred, 2026-11-22. This repo
   becomes a monorepo: tracked `go.work`, CI through `go-test-monorepo.yml`.
6. ✅ **`yaml/yamlgen` gets its own module** for `rapid` -- Fred, 2026-11-22. The root module (`suite`, `stance`,
   both oracles, `jsoncorpus`) keeps no non-test dependency.

> **Target layout** -- Fred, 2026-11-22. go-yaml's `yamlcorpus` splits: six of its files import `yamlgen` (`build`,
> `generate`, `breaking`, `duplicates`, `representation`, `stance`), so merging it whole into the oracle package would
> make every oracle user build against `rapid`.

| module | package | holds |
|---|---|---|
| root | `yaml` (`yamlcorpus`) | the oracle |
| `yaml/yamlgen` | `yamlgen` | the generator |
| `yaml/yamlgen` | `yamlbuild` | `tags`, `build`, `generate`, `breaking`, `duplicates`, `representation`, `mutate`, and the hand-enumerated families (`anchors`, `directives`, `keys`, `merge`, `refusals`, `schema`, `separation`, `constructs`, `reach`) |
| `yaml/corpus` | `yamlembed` | the embedded corpus and its accessor |
| `yaml/consensus` | `goyaml`, `libfyaml`, `perlref`, then `yamlstar`, `goopenapi` and `cmd/consensus` | the reference adapters (`goyaml` wraps upstream `go.yaml.in/yaml/v3`); five sources and the report command by 2026-11-26 |
| `yaml/calibrate` | tests only | leaf: tests that need go-yaml to check the model; requires go-yaml, nothing requires it |
| go-yaml | -- | `stance.go`: `GoYAML`, `GoYAML11`, `GoYAMLParser`, `Departures`; `Reading11` becomes `"yaml-1.1"` |

## Actions

1. ✅ **go-yaml's copy of the corpus** -- Fred, 2026-11-23: option A. The copy stays for `internal/fuzzseeds`, whose
   4 internal users (`codec`, `yamlpath`, `scanner` x2) cannot move. `TestTheCorpusCopyIsTheEmbeddedOne` (go-yaml
   `6c84f4da`) compares it with `yamlembed.Bytes()` (here `5cde103`); `-yamlcorpus.write` rewrites it.
2. ✅ **Tag this repo** -- v0.0.3, 2026-11-26, with every module (`yaml/corpus`, `yaml/yamlgen`, `yaml/calibrate`,
   `yaml/consensus`, `yaml/consensus/docker/goyaml-json`).
   - ✅ go-yaml requires the v0.0.3 modules on branch `chore/conformance-suites-v0.0.3` (`75f2c7f9`, not merged), corpus
     copy rewritten. Its `replace` lines were already gone.
   - ✅ **v0.0.4**, released 2026-11-26 (`0479374`); go-yaml requires the v0.0.4 modules on master (`fd6a49c2`,
     pushed). Before: the corpus changed since v0.0.3. `[?]: b` turned invalid and `{?}` was added; 171
     mutants changed only their refusal signature. go-yaml and `yaml/calibrate` pick it up from the tag, and go-yaml's
     corpus copy needs rewriting with it.
3. ✅ `integration-test.yml` installs both reference parsers and runs `yaml/consensus`, `yaml/calibrate` (`8f1dd0b`).
5. ✅ **Sort the tests** (trajectory 2) -- proposal in [2-yaml-suite-move-triage.md](archives/2-yaml-suite-move-triage.md), per
   test function, not per file: 84 move, 126 stay, 17 calibrate, 5 consensus, 1 here, 1 drop; 19 files split.
   Fred, 2026-11-23: calibrate tests go to a leaf module `yaml/calibrate` that nothing requires; every module go-yaml
   requires stays go-yaml-free, tests included. `fixed_test.go` stays whole.
   All 7 `codec`-only files decode with go-yaml, so none became movable.
6. ✅ **The word "smoke"** -- renamed to "compact", Fred 2026-11-23 (here `d155e77`, go-yaml `83e3022b`). Cases unchanged.
4. ✅ (go-yaml defect 207, `002acbaa`, 2026-11-24) **go-yaml bug found on the way**: `codec.Marshal(map[any]any{nil: 1})` panics in YAML and JSON mode.
   `encodeMap` passes `reflect.ValueOf(nil)` to `MapIndex` (`codec/encode.go:765`). A mapping keyed by `null` decodes
   to exactly that value. Belongs in go-yaml's own tracker.

## Carried over from go-yaml's stream 4

> go-yaml's stream 4 built the oracle, the generator and the corpus, and always called itself a temporary tenant. The
> code moved here with this stream; its open items followed on 2026-11-26, each re-checked against `87b8735`. The full
> history (context, achievements, the defect registers) stays archived in go-yaml as
> `.claude/plans/archives/4-test-suite-generator.md`, with its evidence in go-yaml's `.claude/plans/reference/`
> (`generator-gaps-log.md`, `conformance-lessons.md`, `conformance-toolkit.md`).
>
> go-yaml keeps what scores go-yaml: the fuzz targets, the visitor and JSON-renderability properties, the stance
> families outside the merge family. Those are go-yaml stream 22 section 5.

### Open

The artifact (`suite`, `stance`, `yamlbuild`):

1. ⏸️ **Freeze the vocabularies.** Parked 2026-12-03 for a future release. Not code yet: a decision, a written
   promise, and a test that holds us to it.
   - *What is frozen*: the names a consumer types into a stance table. The tag names that `header.vocabulary` lists
     (`encoding/bom`, `string/lone-surrogate`), the feature names a `features` selection matches, and the reading
     names. The Go API is a separate question.
   - *Why*: a `stance.Table` is keyed on these strings. Renaming `encoding/bom` breaks every table with a position on
     it, and nothing fails: the tag's cases just go unscored. v0.0.2 to v0.0.5 shipped with no rule either way.
   - *The work*: decide that names are never renamed or removed, only added; say so in the README and on the doc
     site; add a test that compares the vocabulary with the previous release's and fails on a missing name.
   - *Unpark when*: the labels are as good as the oracle (see Settled, and ⛔ below). Open 3 (the 22,567 byte mutants
     carry no feature) and open 4 (the 131 `shape/` cases carry none) are part of that.
   - *Ship with* open 2 if both are ready: the rendering field bumps the format anyway, so consumers adapt once.
2. 📝 **A rendering expectation.** `suite.Case` holds a verdict and a meaning, and nothing about the text a document is
   written back as. Format 4 (`suite/format.go`) has no such field. 8 of the 11 go-yaml fixes the corpus could not
   reach were about that text. Needs a `Case` field, a format bump and the generator stating what it expects. It
   changes the wire form: if the freeze (open 1) is ready by then, ship both in one release.
3. 🔍 **What a byte mutant carries.** Mutants are the bulk of the corpus and carry no features.
   `yamlbuild/generate.go` documents that as the honest answer: the mutation may have deleted the bracket the document
   was labeled for. Open: whether some mutations (a substitution away from any indicator, say) provably keep a feature.
   Measured 2026-11-27 on v0.0.4 compact: 2,300 mutant cases carry features, exactly the four rule-breaking rewrites
   (`breaking.go`: 803 + 803 + 471 + 223), which rewrite a value and keep its labels. The 22,567 byte mutants carry none.
4. 📝 **Features for the enumerated shapes.** `stance.Shape` has `Intent` and no `Has`. Reading the hand-written
   documents back with a scanner is the unsound step `TestEveryMarkInTheBytesIsLabeled` guards against. A
   hand-written `Has []Feature` is the obvious fix, and carries `Shape.Intent`'s drift risk. Still so on 2026-11-27:
   all 131 `shape/` cases of v0.0.4 compact carry no feature, so a `features` selection never returns one.

The generator (`yaml/yamlgen`):

5. 📝 **Export a "does YAML 1.1 resolve this text" predicate.** Asked for by go-yaml's parser work:
   `legacyBooleans` (16 spellings) and `legacyNumbers` (9) in `reading.go` are unexported, and `reading.go` exports no
   function. Export a predicate, not the maps: a drifted copy of the spellings looks authoritative.

The grammar (`internal/grammar`, `yaml/`):

6. 📝 **Settle §10.2.2 and the JSON schema's answers.** `yamlbuild/schema.go` writes `JSONSchema: "str"` for `0x1A`,
   `0o17`, `.inf`, `-.Inf` and `.nan` (lines 109-118). §10.2.2 seems to end plain-scalar resolution with an error, a
   verdict no `Meaning` can express. About an hour, and it decides five rows. The doc site (`concepts/meanings.md`)
   says the corpus leaves the question open.
7. 📝 **The spec walk.** Read YAML 1.2 for its "it is an error" and "must" statements, and classify each into the four
   rule rows. The one item whose output cannot be estimated in advance.
8. 📝 **Audit every indicator for a missing lookahead.** The reference parser's list covered only the five it patched.
   A verdict oracle cannot score these; the measurement is the coverage signature.
9. ❌ **The grammar patches are ours alone** (`yaml/yaml_patch.go`, `yamlPatches`): 13 on 2026-11-27, each resting on
   the spec's prose since `patchPlainQuestionMark` was dropped, and listed on the doc site (`concepts/oracle.md`).
   Each is asserted so it cannot lapse silently, but the assertion checks that the shape is recognized, not that the
   reasoning holds. The yaml-reference-parser patch file is the only second opinion, and the comments in
   `yaml_patch.go` record where we differ from it.
10. ⏳ **Signature granularity may not transfer.** JSON produced 104 failure signatures over 146,000 refused documents.
    YAML has six times the contexts, so signatures may become nearly unique and group nothing.
    Measured 2026-11-27 on v0.0.4 compact: 8,760 refused cases share 4,652 signatures; 3,637 hold one case, 929 hold
    2 to 15, and 86 reach the quota of 16. So YAML signatures do group, but most are singletons. The compact tier is
    already selected; the unselected draw is not measured. 🔍 Count signatures over a `Full()` draw to settle it.
11. ❌ **Semantic properties have no oracle for the hardest cases.** Alias resolution, key distinctness and tag meaning
    are outside the grammar. `yamlbuild`'s tags, rules and stances answer them, and they are hand-written:
    enumerated, not crossed.

### Settled, so nobody re-derives them

- ⛔ Bucket indexing in the recognizer's memo table: 80% of its time, and throughput never bound anything.
- ⛔ A fuzzer taking part in building the artifact: a suite that must be reproducible and parser-neutral has no place
  for it. The fuzzer pairs with the tools.
- ⛔ Go's fuzzer driving grammar coverage: reachable, not worth it.
- ⛔ Coverage gated on `n`/`m` values: unbounded, and needs a coarse binning nobody has designed.
- ⛔ Freezing anything before the labels are as good as the oracle: a frozen wrong label costs as much as a frozen
  wrong verdict and is harder to notice.
- ⛔ A ledger of indentation defects before a corpus exists to produce one.
- ⛔ A grammar patch resting on what implementations do: `patchPlainQuestionMark` read a lone "?" before a flow
  indicator as a plain scalar on the evidence of libfyaml, PyYAML and go-yaml. Fred, 2026-11-26: follow the letter;
  dropped in `bb2288a`. Every remaining patch rests on the spec's prose.

### Working notes

- 📌 Run the property tests deep before believing them. go-yaml's `!!str` render defect needed 50,000 draws. rapid
  seeds from the clock and replays a persisted failure: `failed after 0 tests` is a replay, not a fresh find.
- 📌 The last few coverage numbers jitter. Read a move of one or two buckets as a reshuffle and a move of four as a
  loss; `Coverage.Unmatched` logs the names. The lever for the last buckets is a bigger sample or a targeted shape.
- 📌 Where a new axis gets its answers: `perlref` says whether a document is YAML at all, `libfyaml` and `goyaml` say
  what it means, `grammar.NewRecognizer` says what 1.2 admits. A parser's refusal that all four reject is a
  strictness question; one they accept is a defect. Keep the two apart.

## Achievements

**2026-11-27 -- the YAML suite documented, two fixes** ⭐

- The doc site describes the YAML suite (`suites/yaml.md`, `86c2053`), its concepts (oracle, coverage, meanings:
  `56100eb`) and a fuzz and rapid page for Go consumers (`b0a7b4e`).
- `8d65018`: `HoldsACollectionKey` now finds aliased and empty collection keys; `WritesACollectionKey` keeps the
  emitter's question. `2304a5f`: the `yamlcorpus` package doc no longer says the move is in progress.
- A rapid property on the new page found a go-yaml defect the compact corpus misses (go-yaml defect 219, fixed in
  `73e941ad`): see plan 3.

**2026-11-26 -- v0.0.4 released and adopted** ⭐

- The release carries the corpus without `patchPlainQuestionMark` and with the `{?}` reach shape: 28,279 cases.
- go-yaml master requires the v0.0.4 modules (`fd6a49c2`, pushed).

**2026-11-23 -- step 4, go-yaml consumes this repo** (go-yaml `059a6dd1`, here `3674d32` `AllRules` exported) ⭐⭐

- go-yaml's `yamlgen` and `yamlcorpus` hold tests only, plus `stance.go`; the adapters are gone. 127 pass, 7 skip
  (flag-gated; invariants and laxity checked with their flags). Lint clean, root `go.mod` untouched.
- `yamlgen/ledger_test.go` holds `ledger`, `lax`, `strict`. README "What is where" points here.

**2026-11-23 -- step 3 committed** (`02865fb` import, `ca644fd` go.work tracked, `go-test-monorepo.yml`) ⭐⭐

- Fred: the defect lists go to go-yaml; `Known`, `Entries`, `KnownlyAccepted` take the list. `hack/conformance` install
  scripts copied here. Each sub-module also builds with `GOWORK=off`. Not pushed.

**2026-11-23 -- step 3, the move, in the working tree**

- Modules: `yaml/yamlgen` (`yamlgen`, `yamlbuild`), `yaml/corpus` (`yamlembed`), `yaml/consensus` (`goyaml`,
  `libfyaml`, `perlref`), `yaml/calibrate` (tests only; requires go-yaml `v0.0.0-20261122211517-e3188123aaae`). Only
  `yaml/calibrate` lists go-yaml in its `go.mod`. The root `go.mod` is unchanged.
- Tests placed by a split tool (scratch, `lay-tests.sh`): each Test plus the helpers it reaches, imports rewritten.
  Here: 77 move + 1 here, 21 calibrate (6 + 14, plus the adapter test `goyaml_test.go`), 1 consensus.
- All pass with the workspace, including the stored-corpus comparison: the corpus built here equals the copy in
  `yaml/corpus/testdata`. The writer flag is now `-yamlbuild.write`.
- Departures from the triage, found by compiling:
  - `tags.go` stays with the builder: `TagShapes` uses `TagDuplicateAfterResolution` from `keys.go`, and the vocabulary
    spans ten family files. The root package keeps only the oracle.
  - 5 "move" tests and 1 calibrate test use go-yaml's `GoYAML`, `GoYAML11` or `Departures` tables: stay.
  - 4 of the 5 consensus tests reach `codec`: calibrate.
  - `TestEveryLedgerEntryNamesItsPin`, `TestNoRetiredPinSitsWithTheLiveOnes`, `TestEveryShapePinNamesATest` read
    go-yaml's pin files: stay.

**2026-11-22 -- step 1, `yamlgen` drops `codec` and `token`** (go-yaml `b30499df`) ⭐⭐

- `yamlgen.Base64`, `yamlgen.OrderedMap` and an unexported key class replace `codec.Base64`, `codec.MapSliceSeq` and
  `token.KeyKind`. `go list` shows no go-yaml import in `yamlgen`'s non-test code.
- Regenerated `yaml-smoke.jsonl.gz` byte-identical. ⚠️ Weak evidence for the ordered map: the corpus holds three
  `!!omap` meanings, all `{}`. So `TestAnOrderedMapAgreesWithCodec` (20,000 rapid draws) holds key names, order and
  duplicate rule to codec.
- That property found two old defects inside `!!omap` meanings, both from going through go-yaml's JSON encoder: the
  float 0 written `0.0`, and `1e+330` written as a string (the defect `0c61baf` fixed everywhere else). Both gone.
- The scoring tests pair the new types with codec's in `sameValue` and `toCodec`; they stay in go-yaml.
