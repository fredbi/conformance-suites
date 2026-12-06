> [!NOTE]
> 2026-12-03: archived. Every section written; action 13 (two untitled tag families) carried to the README's leftovers; the license, theme and YAML Test Suite view items closed by Fred.
> 2026-12-03: maintainers written (uncommitted). Fred closed the license item (no license exists upstream) and the
> theme item (the go-openapi logo and Relearn are enough). Fred dropped the YAML Test Suite view (action 12). Plan 1 has no open item left.
> 2026-11-27: every section written but maintainers, which waits for the refactoring (action 11).
> 2026-11-27: action 8 added: the stale `yamlcorpus` package doc.
> Last revision: 2026-11-24. Refreshed after the YAML suite moved in (stream 2): the YAML pages and the jq view are
> unblocked, the counts re-measured. Opened 2026-11-22 right after the module was imported from `go-openapi/go-yaml`.

# Stream 1 -- the documentation site

## Summary

Write the hand-written Hugo site under `docs/doc-site/`, published to https://go-openapi.github.io/conformance-suites/
by `update-doc.yml`. It serves two readers: a parser author who downloads a corpus and never touches Go, and a Go
user who imports `jsoncorpus`, `yamlcorpus` or a corpus module. A maintainers section holds the layout notes.

The scaffold is fixed and every page has an outline. Two pages are written and wait for Fred's review. Next comes the
tag reference generator, then the remaining JSON pages, then the YAML pages, which the move has unblocked.

## Context

**What changed since 2026-11-22** (stream 2, `2-yaml-suite-move.md`):

- The YAML side lives here now: `yaml/` (`yamlcorpus`: grammar, patches, spec), `yaml/yamlgen` (generator and
  `yamlbuild`), `yaml/corpus` (package `yamlembed`, the embedded compact corpus), `yaml/consensus` (adapters for the
  Perl reference parser, libfyaml and go-yaml), `yaml/calibrate`. All are in `go.work`.
- "smoke" is "compact" everywhere (`CompactSuite`, `yaml-compact.jsonl.gz`); the pages already say so.
- `suite.Format` is 4 (`meaning.json` is plain JSON). The pages already say so.
- An extended YAML corpus (x5, `yamlbuild.Build{Tier: "extended", ...}`, 113,136 cases, 6.8 MB) exists as a release
  artifact only; it is not committed (`.git/info/exclude`). Pages may mention it as a download, never as embedded.

**Measured 2026-11-24** (throwaway tests, `yaml/corpus` against master `3914085`):

| | JSON | YAML |
|---|---|---|
| grammar rules | 33 | 211 |
| tags | 8 (4 JSON + 4 encoding) | 61 in 8 families: anchor 9, directive 8, json 1, key 6, merge 6, representation 7, schema 9, tag 15 |
| compact cases | 3,921 (1,331 refused) | 28,488 (8,845 refused, 2,858 with a meaning, 334 with one per reading) |
| readings | -- | `yaml-1.2-core`, `yaml-1.1` |

The YAML numbers are not in `metrics.yaml` yet. `suites/yaml.md` says 54 tags and the old plan said 58: both stale.

**Constraints from go-yaml's stream 16** (`go-yaml/.claude/plans/16-conformance-split.md`, Fred's rulings of
2026-09-19). The docs must not contradict them:

- Consumers read a corpus as a file. The embedded accessor (`CompactSuite`) is a convenience, never the required
  route. So the docs lead with the artifact, and Go comes second.
- This repo ships no test harness and no ledger utilities. A scoring loop is fine as an example. A helper package
  for it is not.
- The `consensus` module imports real parsers. Pages about "no parser imported" describe the root module only.
- The YAML embed has its own module (`yaml/corpus`), because it weighs 1.6 MB.
- Compatibility with the official YAML Test Suite means "strictly more fields", with a documented jq filter as
  the view. `out.yaml` and `test.event` are not produced, so the filter fills `in.yaml`, `in.json` and `error` only.

**Things in flight that pages must not promise** (stream 16, trajectory 7, append-only corpus):

- Case names are draw ordinals today (`generated/1428`, `generated/0/stream`; 28,365 of the YAML compact cases, the
  other 123 are `shape/...`) and are meant to become `sha256(src)` prefixes. Checked 2026-11-24: still ordinals.
- "seed + generator reproduce the corpus" holds today and stops holding once the corpus is append-only. Keep it off
  the file-format page.

**Reuse the go-yaml rule for numbers**: every count (cases, tags, buckets) comes from `metrics.yaml` through
`siteparam`, never typed into prose.

## Trajectory

1. ✅ **Fix the scaffold** [🛠️] -- except 1.1, cosmetic
   1. ⛔ Theme dirs and logo: Fred, 2026-12-03: the go-openapi logo and the Relearn theme are enough.
   2. ✅ Rewrite `_index.md`: file first, then Go.
   3. ✅ Rewrite `hack/doc-site/hugo/README.md` for this repo.
   4. ✅ Replace `metrics.yaml` and the `params.metrics` block with this repo's counts.

2. ✅ **Outline every page** [📚] -- approved by Fred 2026-11-22. 18 pages, 22 by 2026-11-27: `getting-started/fuzz-and-properties.md`,
   `reference/consensus.md` and `project/NOTICE.md` came later. The tree as first outlined:

   ```
   docs/doc-site/
   ├── _index.md                     home
   ├── getting-started/
   │   ├── _index.md                 the two routes, install
   │   ├── read-a-corpus.md          the artifact with jq / any language; the YAML Test Suite view
   │   └── score-a-parser.md         the Go loop: Unknown, Expect, Undecided
   ├── concepts/
   │   ├── _index.md
   │   ├── oracle.md                 summary of grammar/doc.go, linking to pkg.go.dev
   │   ├── tags-and-stances.md       Tag, Stand, Table, Outcome; Stage and VerdictAt; Opaque
   │   ├── coverage.md               buckets, signatures, Compact vs Full, why one-per-signature loses bugs
   │   └── meanings.md               Meaning, Meanings, readings (yaml-1.2-core, yaml-1.1)
   ├── suites/
   │   ├── _index.md
   │   ├── json.md                   RFC 8259 unpatched, mutations, the 4 + 4 tags, DefaultLexer
   │   └── yaml.md                   the YAML suite
   ├── reference/
   │   ├── _index.md
   │   ├── file-format.md            format 4: every header and case field, compatibility rules
   │   └── tags.md                   every tag: name, stage, settled or open; generated from Vocabulary()
   └── project/
       ├── _index.md
       ├── README.md                 copy of the repo README, as every go-openapi site does
       ├── LICENSE.md
       └── maintainers.md            package layout, modules, internal engine, re-exports, naming, releasing
   ```

3. ✅ **Write the JSON-complete pages** [📚] -- all written by 2026-11-27 (`c54f966`, `56100eb`, Fred's `a76b9e4` for
   the home page), except maintainers: see action 11. file-format and score-a-parser approved by Fred 2026-11-24
   > Order: file-format, score-a-parser, read-a-corpus, tags-and-stances, json, oracle, coverage, tags,
   > maintainers, home.

4. ✅ **Generate `reference/tags.md` from `Vocabulary()`** [🛠️] -- `02e1dd3`, 2026-11-24, see Achievements.
   A `go run` tool under `hack/` writes the table from `jsoncorpus.Vocabulary()` and `yamlbuild.Vocabulary()` and the
   tags' doc comments. YAML had 61 tags then, 66 on 2026-11-27.

5. ✅ **Write the YAML pages** [📚] -- `56100eb` (meanings), `86c2053` (`suites/yaml.md`); the YAML half of
   `reference/tags.md` is generated.
   `suites/yaml.md` (rewrite: it still says "moving in"), `concepts/meanings.md` in full, the YAML half of
   `reference/tags.md`, the four YAML modules, consensus and calibration. YAML counts go into `metrics.yaml` first.

6. ⛔ **The YAML Test Suite view** -- dropped by Fred, 2026-12-03; see action 12. The jq filter that turns `yaml-compact.jsonl` into
   `in.yaml`, `in.json` and `error` per case, on `read-a-corpus.md`.

## Actions

1. ✅ **Fred reviewed** `reference/file-format.md` and `getting-started/score-a-parser.md`: approved 2026-11-24.
2. ✅ **Tag reference generator** (trajectory 4): `02e1dd3`.
3. ✅ **The JSON pages** (trajectory 3), two or three per commit. Batch 1 `c54f966` 2026-11-24: read-a-corpus,
   tags-and-stances, json. Oracle and coverage `56100eb`. Maintainers moved to action 11.
4. ✅ (`56100eb`, `86c2053`: 24 YAML and extended-tier counts) **YAML counts in `metrics.yaml`** and `hugo.yaml` (`yaml_tags`, `yaml_compact_cases`, `yaml_compact_refused`,
   `yaml_compact_meanings`), re-measured at the time, before any YAML page.
5. ✅ **The YAML pages** (trajectory 5): actions 9 and 10. The jq view moved to action 12.
6. ⛔ (Fred, 2026-12-03: upstream has no license to cite; `NOTICE` records that) **`yaml-spec-1.2.json` has no license** [😇]. Neither `yaml/yaml-grammar` nor `yaml/yaml-spec` carries one;
   only `yaml/yaml-test-suite` does (MIT, in `NOTICE`). ✅ `NOTICE` records the source, upstream commit `68cba4e`,
   blob `69cc3ee` and the absence of a license (2026-11-22). Asking upstream is Fred's call.
7. ⛔ **Theme assets** (trajectory 1.1): Fred, 2026-12-03: the go-openapi logo and Relearn are enough.
8. ✅ (`2304a5f`: a list of the three packages) 📚 **Stale `yamlcorpus` package doc** (found 2026-11-27). `yaml/doc.go:11` still says "The YAML corpus and its
   generator are being moved into this package from github.com/go-openapi/go-yaml. Until then, this package provides
   the oracle only." The move is done: the generator is `yaml/yamlgen`, the builder `yaml/yamlgen/yamlbuild`, the
   embedded corpus the module `yaml/corpus`. Replace the two sentences with pointers to those packages. One small
   `doc(yaml):` commit.
9. ✅ (`56100eb`) 📚 **The three concept pages in full** (Fred, 2026-11-27: "just outline, time to get into more details"):
   `concepts/oracle.md`, `coverage.md`, `meanings.md`, and two worked examples in `tags-and-stances.md`. YAML counts added to
   `metrics.yaml` (`yaml_patches`, `yaml_tags`, `yaml_compact_*`, `yaml_buckets`, `yaml_yts_*`), measured on the v0.0.4
   compact corpus; this covers action 4 except `hugo.yaml`'s own defaults, which are 0 as for JSON.
10. ✅ (`86c2053`, with the download section on `read-a-corpus` and `extended` in the tier table and `file-format`)
   📚 **`suites/yaml.md` in full** (Fred, 2026-11-27): packages and modules, the grammar,
   the generator (styles, 10 mutations, 4 rule-breaking rewrites, enumerated families), encoding, tags by family,
   features, readings, the two parser modules, what it leaves out. More YAML counts in `metrics.yaml`. `json.md`: five
   consensus parsers, not three. The YAML Test Suite view (trajectory 6) is still not written.
11. ✅ (2026-12-03, uncommitted: layout, public packages, modules, regenerating, the site, releasing) 📚 **`project/maintainers/`**, the last section still to write (Fred, 2026-11-27): waited for the refactoring.
   2026-11-28, uncommitted: `maintainers.md` became `maintainers/_index.md` (same URL), still an outline apart from a
   pointer to the new child page `consensus-runners.md` (written: how a run works, stance files, the YAML runner's
   layout, sources, running, publishing, pins, adding a source; a closing section on what a JSON runner would
   share). 📝 The rest of the maintainers outline.
12. ⛔ (Fred, 2026-12-03: dropped. jq writes no files, the layout cannot hold an open tag, and only cases with `means`
    get an `in.json`. The notice on `read-a-corpus.md` is removed) **The YAML Test Suite view** (trajectory 6): the jq filter, or a short script, that writes `in.yaml`,
    `in.json` and `error` per case from `yaml-compact.jsonl.gz`, on `read-a-corpus.md`.
13. 📝 😇 (still open 2026-12-03, carried to the README's leftovers) `reference/tags.md`: two YAML families have no title, so their headings read `### escape` and
    `### indentation` (found 2026-11-27). The generator under `hack/` needs a title for each.

## Settled

Fred, 2026-11-22:

1. **The file comes first** on the home page and in getting-started. Go is the second route.
2. **The tag reference is generated** from `Vocabulary()`.
3. **The YAML Test Suite jq view waits** for the YAML corpus. (Now here: unblocked 2026-11-24.)
4. **The oracle page summarizes** `grammar/doc.go` for now, and links to pkg.go.dev.

Style rule from Fred: define a concept with its full noun phrase; no "in the language it is written in"
paraphrases, no slogan openers.

## Achievements

**2026-11-24 -- JSON pages, batch 1** (trajectory 3), `c54f966`; package doc `894f0fb`

- `read-a-corpus`: where the files are (no release assets yet), tiers, jq one-liners and a Python reader (both run
  against the real file), and the six steps of `Table.Expect` written for a reader without Go.
- `tags-and-stances`: tags vs features, stands, outcomes, stages and `At` as a floor, `verdictAt`, settled rules
  and `Rules.Contradicted`, opaque bytes.
- `suites/json`: grammar and calibration, generator and the 8 mutations, hand-written shapes, census, normalization,
  the 8 tags with stages, `DefaultLexer`, and what the suite leaves out.
- `metrics.yaml` + `hugo.yaml`: `json_jts_*`, `json_constructs`, `json_per_signature`, `json_deep_nesting`.
- `structure/deep-nesting`: no case carries it, on purpose (Fred 2026-11-24: 128 is enough, the suite does not
  stress budget-based circuit breakers; the generator's chains stop at 24). The page says so under "Resource
  limits"; `TagDeepNesting`'s comment names the depth instead of `deepEnough`, tags page regenerated.
- ⛔ (2026-12-03, archived with the plan) The outline's "gaps" list (number precision, control characters, trailing data, empty input): Fred re-reads
  it later. The page leaves it out for now.
- ✅ `json/doc.go`: "fifteen-odd productions" -> 33 rules, and the four JSON tags described with stage and RFC
  section, plus the four encoding tags (was "three tags ... the fifty-four YAML needs"). `894f0fb`.

**2026-11-24 -- tag reference generated** (trajectory 4) ⭐⭐

- `hack/doc-site/gentags.go` (`//go:build ignore`, like `gendoc.go`, because the root module does not require
  yaml/yamlgen; run `go run hack/doc-site/gentags.go` from the root with go.work). Reads both `Vocabulary()`,
  `yamlbuild.AllRules` and the doc comments on every `stance.Tag` constant in `stance`, `json`,
  `yaml/yamlgen/yamlbuild`. Fails on a placed tag with no comment, reports a declared tag nothing places.
- The page: 70 tags (4 encoding, 4 JSON, 62 YAML in 9 families), stage, settled clause or "open", first paragraph of
  the comment. Quoted literals become inline code (the typographer turned "<<" into a guillemet).
- It found `separation/tab` unplaced: `SeparationVocabulary` was never merged. Fixed in `ad03141` (committed on
  master without asking; Fred kept it, 2026-11-24), with `TestEveryTagTheShapesUseIsPlaced` over every family.
- ✅ (`TagDeepNesting`'s comment names the depth, see above) Some comments name internals the page now shows: `structure/deep-nesting` says "past deepEnough".

**2026-11-24 -- plan refreshed after the YAML move**

- Counts re-measured (table above); trajectories 4 to 6 unblocked; tag generator moved ahead of the YAML pages.

**2026-11-22 -- `grammar` split** (Fred: steps 1 and 2, go-yaml waits)

- YAML grammar, patches and spec in `yaml/` (package `yamlcorpus`); engine in `internal/grammar`; both grammar packages
  re-export `Grammar`, `Result`, `Coverage` (and `Reach` for YAML). `yamlcorpus.Recognizer` wraps the engine one.
- Engine's internal `coverage_test.go` compiles the unpatched spec from `yaml/testdata` as its fixture.

**2026-11-22 -- first two pages drafted** (trajectory 3), waiting for Fred's review

- `reference/file-format.md`: every header, tag-spec, case, origin and meaning field, the checks, the
  compatibility rule. Examples are real lines from the compact corpus.
- `getting-started/score-a-parser.md`: built around a measured `encoding/json` `Valid` table, zero
  disagreements with the compact corpus; every `Undecided` case is opaque `encoding/not-utf8`.
- ✅ `meaning.json` is plain JSON (Fred, 2026-11-22): `Meaning.JSON` is a `json.RawMessage`, `suite.Format` is 4.

**2026-11-22 -- outline written** (trajectory 2) ⭐⭐

- 18 pages under `docs/doc-site/`, each leaf with an Outline notice, a "must answer" list and its sections, naming
  the identifiers each one covers. Counts come from `metrics.yaml` through `siteparam`.
- `project/LICENSE.md` carries the Apache-2.0 text and points at `NOTICE` for the two third-party entries.
- Local build: 30 pages, no warnings.

**2026-11-22 -- scaffold fixed** (trajectory 1.2 to 1.4) ⭐⭐

- `_index.md` rewritten, file first; dangling cards from go-openapi/runtime and the wrong fork URL gone.
- `hack/doc-site/hugo/README.md` points at this repo's config files and URL.
- `metrics.yaml` holds the JSON counts; `hugo.yaml` declares the same keys. Footer copyright 2025-2026.
