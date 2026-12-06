> [!NOTE]
> 2026-12-03: plans 4-design, 4-stance-file, 6, 7, 8 and 9 archived, all complete. The first CI run (v0.0.5) is done;
> trajectory 7 (docs) closed. Left: Fred's review of the parser pages and the case viewer; the parked items.
> Last revision: 2026-11-28, statuses reviewed (see the status board). First revision 2026-11-24. Opened on Fred's request; research done, Fred answered the questions the same day.
> Design note: [4-consensus-runner-design.md](archives/4-consensus-runner-design.md), reviewed 2026-11-24, when nothing was built.
> 2026-11-25: action 6 added, moved from go-yaml's plan 22 (the report ignores settled rules).
> 2026-11-25: action 6 built (stance files, reasons in the verdict table). Action 7 done (report readability). Action 8: round trip.
> 2026-11-26: everything on master and released as v0.0.3. Next: the yaml.v3 stance file.
> 2026-11-28: trajectory statuses brought up to date; the runner was redesigned in plan 7, HsYAML added in plan 9,
> the report shrunk in plan 8. Next here: round trip for more parsers (action 6).
> 2026-11-26: stance files for yaml.v3, yamlstar, perlref and libfyaml; index layout reworked (`c24fe1e`).
> 2026-11-26, later: value rejections split by reason, tag and feature grids explained and linked, settled rules checked
> before their stage, perlref's 24 unexplained cases reviewed, `[?]` ruled invalid (corpus changed). 19 commits since
> v0.0.3, not pushed; the corpus change needs v0.0.4.
> 2026-11-26, last: per-case timings dropped (`b3e6110`); go-yaml's reworded messages followed (`62d0816`); go-yaml
> pinned at `1aed2457` (`4804532`): go-yaml has 0 unexplained cases on every question. Released as v0.0.4.
> Trajectory 6 (CI publishes the image and the report) moved to plan 6, `6-consensus-report-site.md`; live since v0.0.4.
> 2026-11-26, last: action 0 added (Fred): rerun locally on the extended corpus to stress the classification.
> Action 0b added (Fred): HsYAML as a sixth source.

# Stream 4 -- a consensus runner in a container

## Status board (the whole runner, 2026-12-03)

The runner grew past this plan; four plans, now archived, took over parts of it: [6](archives/6-consensus-report-site.md) (CI and the doc
site), [7](archives/7-consensus-runner-commands.md) (drivers, speed, layout), [8](archives/8-consensus-report-size.md) (report size and
the case viewer), [9](archives/9-hsyaml-source.md) (HsYAML). Each has its own board; this one sums them up.

- ✅ **Done**
  - six YAML sources in one image: perlref, libfyaml, yamlstar, yaml.v3, go-yaml, hsyaml (plans 4, 9);
  - `consensus drive` processes with batch drivers, crash and timeout handling, sources in sequence (plan 7);
  - stance files for all six, with stands and departures on the verdict, the value and the round trip; every
    difference explained but hsyaml's `!!omap` acceptance against a settled rule, kept on purpose (actions 6
    and 8, plan 9);
  - the round trip on five encoders, with a documents band (action 8);
  - the report: summary tabs, grids, parser and reason pages, the case viewer, one stylesheet, capped lists,
    whole-suite times, `-home` (actions 7, plans 6 and 8);
  - CI: image on ghcr.io, results attached to each release, a daily schedule, the report on the doc site (plan 6);
  - docs: reference page, maintainers page on the consensus runners, NOTICE for HsYAML; the public package docs of `perlref`, `libfyaml`, `goyaml` in `doc.go`,
    from this repository's point of view (2026-11-28, `15e55f2`);
  - the first CI run, v0.0.5 (2026-12-03, run 47081386665): six sources, cold, 31 min, perlref 18m18s of it.
- 📝 **Ahead**
  - Fred's review of the parser pages and the case viewer (action 7); the summary's legend partly repeats the
    verdict tab's lead, to trim then;
- ⏸️ **Parked**
  - the extended corpus run, local only (action 0): it loads every core for about 30 minutes, and this host
    crashed twice under such load;
  - YAMLStar's library and its upstream message bug (plan 7, question 8);
  - go-yaml arenas and parser reuse (plan 7, retained by Fred);
  - an issue with yaml/yaml-spec on the `[:]` / `[?]` asymmetry (action 6), an outward action;
  - a consensus runner for JSON parsers: the case viewer is ready to share (plan 8), the rest lives in
    `yaml/consensus` today.
- ⛔ **Won't do**
  - SnakeYAML Engine as a source, and a yaml-test-suite input mode (Settled 1 and 3);
  - `hs-reference-yeast`, the Haskell reference parser: same lineage as perlref (action 0b);
  - bands by expectation in the verdict table (action 6, step 4): superseded by reasons per cell;
  - a page per case (plan 8: the case viewer); event comparison in the report (plan 7, Settled 8).

## Summary

Build one Docker image that holds every reference parser the YAML corpus consults, and a Go program inside it that
runs a corpus file through them and writes a report of where they disagree. The report groups the disagreements by
our tags, with a layout like http://matrix.yaml.info but with fewer parsers. Anyone can run it with
`docker run`, with no perl, libfyaml or JVM on the host.

YAMLStar's native parser joins the consensus as a fourth reference, and go-openapi/go-yaml is scored against them.

## Context

**Today.** `yaml/consensus` holds three adapters: `goyaml` (go.yaml.in/yaml/v3, in-process), `libfyaml` (shells out
to the Python binding) and `perlref` (shells out to the Perl reference parser). `hack/conformance/install-*.sh`
installs the two external ones; `integration-test.yml` installs them in CI. There is no program that runs a corpus
through all of them: the comparisons made this month went through a scratch test (`cons.sh`/`probe4`), one document
at a time. The consensus rule (Fred, 2026-11-23: Perl alone never decides; libfyaml + v3 win) is written in plans
and memory only.

**What the YAML world already has** (researched 2026-11-24):

- `yaml/yaml-runtimes` (MIT): Alpine images per language group (`yamlio/alpine-runtime-static`, `-perl`, `-node`,
  ..., `-all`), a builder and a runtime Dockerfile each. Every library ships programs `/yaml/bin/<id>-<mode>`,
  reading YAML on stdin and writing events (`event`) or JSON (`json`), or native data. Driven by a Makefile and
  `list.yaml`. Its README lists `c-libfyaml`, `go-yaml` (v2), `perl-refparser`, no Java entry, although a
  `docker/java` directory exists.
- `perlpunk/yaml-test-matrix` (MIT): runs every yaml-test-suite case through those images and compares events with
  `test.event` and loaded data with `in.json`. matrix.yaml.info shows:
  - a summary: one table for event processors, one for JSON processors; a row per processor with counts of `ok`,
    `n/i` (not implemented), `diff`, `error` on valid cases, then `invalid_correct`, `invalid_incorrect`, and totals;
  - a per-processor page (id, language, name, version, run time);
  - a per-case sheet (input, expected JSON, expected events, the case's yaml-test-suite tags) and a details page
    per case with each processor's output;
  - a "which processors do not implement which features" list, keyed by yaml-test-suite tags.
- SnakeYAML Engine: Java, YAML 1.2, JVM 11+, Apache-2.0, `org.snakeyaml:snakeyaml-engine`; its README says it runs
  the yaml-test-suite. No CLI wrapper found.
- YAMLStar (`yaml/yamlstar`, MIT, 0.1.28): pure Clojure YAML 1.2 loader by ingy, derived from YAMLScript, bindings
  in 32 languages. Its default parser is `org.yamlstar/yaml-parser` (yaml/yaml-reference-parser-clj), generated from
  the spec's machine-readable grammar, as the Perl reference parser is. `snakeyaml-engine 2.7` is declared in
  `core/project.clj` for an optional `snakeyaml` parser plugin, selected by name and off the default path. The
  released `yaml` CLI is native (Glojure), no JVM: stdin to compact JSON by default, `-e` events, `-E` events with
  metadata. Release archives `yamlstar-<v>-linux-x64.tar.xz` on GitHub.

**What our corpus adds over yaml-test-suite**: our cases carry tags (61 YAML), features, a stage and per-reading
meanings, so the report can say which open question a disagreement is about, which the matrix cannot.

## Settled

Fred, 2026-11-24:

1. **YAMLStar's native parser**, not SnakeYAML Engine: YAMLStar does not parse with SnakeYAML by default, so the
   consensus compares with its own parser. SnakeYAML Engine is not added.
2. **go-openapi/go-yaml is scored** in the report.
3. **Input is our corpus**, which normally strictly contains the official suite. No yaml-test-suite input mode.
4. **Debian** (slim) base image.
5. **Local image** for now; CI publishes it later.
6. **The runner is `cmd/consensus`** (in `yaml/consensus`).
7. **Our own image**, inspired by yaml-runtimes but independent work.
8. **Not a popularity contest.** The sources are not votes; the report shows how implementations take different
   routes through the same puzzle. The Perl parser and YAMLStar are both ingy's, and stay two sources.
9. **HsYAML** (Haskell) joins later, as another high-quality implementation.

## Trajectory

1. ✅ **A uniform adapter contract** (v0.0.3; since plan 7, the `consensus drive` JSON lines protocol,
   `internal/parsers/README.md`) -- every source answers the same three questions for one document:
   - verdict: accepted, or refused with a message, and whether the refusal came from the parser or the loader
     (the libfyaml and goyaml docs already separate the two);
   - events, in yaml-test-suite `test.event` form, where the source has them (perlref, libfyaml, SnakeYAML Engine);
   - the value as JSON per document, where the source builds one (goyaml, libfyaml, SnakeYAML Engine, YAMLStar).
   In the image each external source is a program on `PATH`, stdin in, stdout out, the yaml-runtimes way, so the
   Go adapters shell out the same way inside and outside the container.
2. ✅ **YAMLStar adapter** (v0.0.3; now `internal/parsers/yamlstar`, one `yaml -j` run per document) -- `consensus/yamlstar` beside the other three, calling the native `yaml` CLI: JSON by
   default, events with `-e`.
3. ✅ **The runner** (v0.0.3; driver processes since plan 7) -- `cmd/consensus` in `yaml/consensus`: reads a corpus file (our format, any tier), runs every case through every available source with a timeout each, and
   writes the raw results as JSON Lines, then the report.
4. ✅ **The report** (v0.0.3; stance files, the case viewer of plan 8) -- static HTML plus the JSON it was built from:
   - summary: a row per source, counts per status (`agree`, `diff`, `error`, `n/i`, refused-correctly,
     refused-wrongly), as the matrix does;
   - by tag: a row per tag, a column per source, the disagreement count in each cell, linking to the cases;
   - per case: the document, our verdict, tags and meaning, then each source's verdict, events and JSON, with the
     consensus and which rule decided it;
   - per case and question, the answer groups: which sources give which answer. Not a vote (Fred, 2026-11-24):
     the report observes the routes implementations take, and scores each source against the corpus only.
5. ✅ **The image** (v0.0.3; GHC stage for HsYAML since plan 9) -- one Dockerfile, multi-stage, Debian slim, in this repo: Perl reference parser, libfyaml and
   its Python binding, the YAMLStar CLI, the runner (with yaml.v3 and go-yaml compiled in). `docker run -v $PWD:/work image report corpus.jsonl.gz`.
6. ✅ **CI** -- moved to plan 6: built in `a2f4524` and `38e179f`; first run for v0.0.4, the report is live.
7. ✅ **Docs** (2026-12-03: package docs `15e55f2`; `yamlv3.Version` says v3.0.6) -- ✅ a consensus page on the site (`reference/consensus`, plan 6), ✅ `goyaml.Version` says v3.0.6,
   ✅ maintainers page `project/maintainers/consensus-runners`. 📝 Left: rewrite the three package docs from this repo's point of view (they
   still speak from go-yaml: "this library", the register, the ledger, `yamlgen.Strict`); fix `goyaml.Version`
   (says v3.0.5, `go.mod` requires v3.0.6).

## Pinned versions

The latest release of each, looked up 2026-11-24; pinned in `yaml/consensus/docker/Dockerfile`:

| component | version | released / note |
|---|---|---|
| Debian | `debian:trixie-20261123-slim` (stable) | 2026-11-23 |
| Go | `golang:1.27.4-trixie` | 1.27.4 is the latest Go |
| yaml-reference-parser | `main` d58347b, `ext-perl` ff50c26 | 2026-06-14, 2021-12-28; `REFPARSER_MAIN`/`REFPARSER_EXT` pins in the install script |
| libfyaml C (fy-tool) | v1.0.0-rc2, sha256 8a88775e... | 2026-11-11, the latest (1.0 has no final release yet) |
| libfyaml binding (PyPI) | 1.0.0rc2 | the latest; `LIBFYAML_VERSION` pin in the install script |
| YAMLStar | v0.1.28, linux-x64, sha256 97562b66... | 2026-10-28 |
| go.yaml.in/yaml/v3 | v3.0.6 | in the runner; `goyaml.Version` fixed (said v3.0.5) |
| go-openapi/go-yaml | `v0.0.0-20261123092944-569e0d675ee1` (origin/master) | or `--build-context goyaml=<checkout>` |

## Findings while building

- **YAMLStar's native build parses with Go by default.** The release binary has a `go_yaml` parser plugin
  (`pkg/yamlstar/plugin/parser/go_yaml`) and uses it unless asked: `yaml` refuses "[a" with "go-yaml load error in
  parser". The adapter always passes `--plugin yaml-parser=reference` (YAMLStar's own Clojure parser, error "Parser
  finished before end of input").
- **YAMLStar 0.1.28 reads a double-quoted escape as decimal digits**: `"\u00e9"` is "233", `"\x41\u263A"` is
  "659786" (in `-j` too). The default go_yaml plugin reads them right. A real defect; the report shows it.
- **YAMLStar `-D parse` prints each character as one byte** (é as 0xE9, past U+00FF cut): events of a non-ASCII
  document are `n/i`. `-e` prints right but resolves tags first and refuses "!local x".
- **YAMLStar writes a stream as one JSON array**, like one document holding a sequence; the adapter counts
  `DOCUMENT-START` events. ".inf" comes out as `Infinity` (not JSON: no value).
- **libfyaml's Python binding has no event API**: events come from `fy-tool --testsuite`, built from the same tag.
  The rc2 sources need `m4` and `-D_GNU_SOURCE` on trixie (GCC 14 refuses `posix_memalign` undeclared): an upstream
  build bug, worked around in the Dockerfile.
- **libfyaml binding errors**: "ValueError: Failed to parse YAML/JSON" for a syntax error and for `!!bool` on an
  empty node alike; `TypeError` for an unhashable key. With fy-tool's verdict first, a binding failure is the loader's.

## Actions

0. ⏸️ 🏁 **Stress the classification with the extended corpus** -- Fred, 2026-11-26. Parked 2026-11-28: the host
   crashed twice under all-core load; the report-size worry below is solved by plan 8. Local only: no CI, no release
   asset, nothing published.
   - 📝 Prepared 2026-11-28, to launch when Fred says (after his go-openapi/yaml push): `scratchpad/ext/run.sh` with
     steps `corpus` (generator in `ext/gen`, `GOMAXPROCS=4`), `image` (`conformance-consensus:ext` from HEAD,
     `GOYAML=` for a local go-yaml), `run` (`--cpus 4 -e CI=true`, cache in `ext/cache`), `report`, `compare` (the
     compact baseline, checked). Counted: the stale file holds 99,247 distinct documents, 25,162 shared with compact,
     so the extended tier is compact plus 74,085. Cold estimate at 4 cores: about 70 minutes, perlref 60 of them.
   - Rebuild `yaml-extended.jsonl.gz` first: the local copy (113,136 cases, 2026-11-23) is stale; master writes
     112,578 cases, 6.8 MB, in 24 s (plan 5). Run the image on it with the compact run's `-cache`; answers are keyed
     by `sha256(src)` per `source@version`, so documents the two tiers share come free (how many: 🔍 count first).
     Expect up to 45 minutes with `-j 16`.
   - Questions: how many unexplained cases per parser, compared with the compact run (go-yaml 0/0, perlref 0/1,
     yamlstar 0/0, libfyaml 33/7, yaml.v3 42/13); do stance patterns written against the compact corpus over-match
     (a departure explaining cases it should not) or under-match (new unexplained cases of a known departure); does
     settled-early or the tag split still hold; new departures or corpus defects, triaged as for perlref's 24.
   - ❌ The report's size: compact gives 16,668 case pages and 169 MB. Extended may give four times that. A page per
     notable case may need a cap (first N per reason) before the report is usable.
   - Outcome: stance fixes here, go-yaml defects to go-yaml's plan 22, corpus defects to plan 3.

0b. ✅ **HsYAML, a sixth source** -- Fred, 2026-11-26 (Settled 9 said "later"; now planned).
   ✅ 2026-11-28: done in its own plan, [9-hsyaml-source.md](archives/9-hsyaml-source.md); the lineage note below is corrected there.
   - What it is: `haskell-hvr/HsYAML`, "YAML 1.2 implementation in pure Haskell", 0.2.1.6 on Hackage, last push
     2026-08-13. An independent implementation, not of the perlref/yamlstar grammar lineage, so a third voice beside
     libfyaml and yaml.v3.
   - CLI: `HsYAML.cabal` has `executable yaml-test` behind the manual flag `exe` (default off). yaml-runtimes builds it
     as `hsyaml-parser` with modes `yaml2event` and `yaml2json` (`docker/haskell/testers/hs-hsyaml-{event,json}`), so
     it answers events and values; no round trip.
   - Adapter `consensus/hsyaml`, like `perlref` (events) and `yamlstar` (values): a program on `PATH`, stdin in.
   - Image: a GHC + cabal build stage (heavy, size not measured yet; only the static binary goes into the runtime
     stage). Pin the GHC image and the HsYAML version; check the image size and build time.
   - A stance file `hsyaml.yaml`, triaged as for the other four: first run, unexplained cases, departures.
   - 😇 ❌ HsYAML is GPL-2.0-or-later. Running it in the image is fine; publishing the image on ghcr.io distributes a
     GPL binary, so the image must point at the source (the pinned Hackage tarball) and `NOTICE` should say so. Our
     code does not link it, so the Apache-2.0 license here is unaffected. ✅ Fred, 2026-11-28: ship it, with NOTICE.
   - Also in yaml-runtimes: `hs-reference-yeast` (`yaml2yeast`), the Haskell reference parser generated from the spec.
     Same lineage as perlref, so it adds little; left out unless Fred wants it.

1. ✅ **Questions answered** by Fred, 2026-11-24 (see Settled).
2. ✅ **Design note** reviewed: [4-consensus-runner-design.md](archives/4-consensus-runner-design.md). Fred: separate
   `goyaml-json` program in the image; note the latest releases.
3. ✅ **Built** (first on branch `feat/consensus-runner`, now on master, released in v0.0.3): `consensus` package (answer format, canonical JSON,
   groups), `yamlstar` and `goopenapi` adapters, `libfyaml.Events` (fy-tool) and context variants, `cmd/consensus`
   (check, run with cache and `-limit`, report), `docker/goyaml-json` module, `docker/Dockerfile`, `.dockerignore`,
   pins in both install scripts. Image builds (235 MB); `check` sees all five sources.
4. ✅ **First full run**, compact corpus in the image, 2026-11-24: 28,488 cases x 5 sources in 10m50s (`-j` = CPUs),
   0 errors, 12,910 case pages (112 MB). Verdict against the corpus, untagged diffs: perlref 1,737, libfyaml 811,
   yamlstar 1,737, yaml.v3 4,273, go-yaml 385. Value diffs, untagged: go-yaml 2, libfyaml 110, yaml.v3 154,
   yamlstar 223. Split cases: verdict 10,137, value 6,575, events 2,238.
   - perlref and yamlstar refuse exactly the same 1,737 untagged cases the corpus accepts (one grammar lineage);
     1,076 of them libfyaml, yaml.v3 and go-yaml all accept: a mutated `%TAG` line then its handle ("No %TAG
     entry"), lone-CR breaks, `[?]: b`.
   - ✅ go-yaml's 385 untagged verdict diffs: worked through with go-yaml's plan 22; go-yaml has 0 unexplained
     differences since its stance file.
6. ✅ 🛠️ **The report applies settled rules** -- planned 2026-11-25, built the same day as stance files (v0.0.3).
   Today `judge` in `cmd/consensus/report.go` scores a verdict against the grammar alone, so a refusal of a case
   carrying a settled reject (`escape/past-unicode`, `directive/yaml-major-version`) shows as "rejected, tagged"
   instead of a correct rejection. Found while triaging go-yaml's diffs (go-yaml plan 22).
   1. **Rules from the file.** Build `stance.Rules` and `stance.Vocabulary` from the results header's vocabulary
      (`Settled`, `Stage` through `suite.StageOf`), as `Header.Spec` promises a consumer can. No import of
      `yamlbuild`: the report scores the corpus it was given.
   2. **A table per parser.** Each source gets a `stance.Table` with `Requires`, `Speaks`, an `At` and no `Stands`.
      Proposed `At`: perlref Parse, libfyaml Parse (its verdict is fy-tool's), yamlstar Construct, yaml.v3
      Construct, go-yaml Construct (goyaml-json reads with `parser.ParseBytes`, then `codec.ToJSON`).
   3. **Expect, then compare.** The expected outcome is `Table.Expect(doc)`: accept, reject or undecided, with its
      reason. The parser's outcome is a rejection at any stage up to its `At`, the loader's included.
      ❌ Today a loader rejection counts as accepting. That is right against the grammar and wrong against a settled
      rule: go-yaml rejects 2,075 `key/duplicate` documents in `ToJSON` (marked "loader", `mapping key "base" already
      defined`), and read as accepting they would become 2,075 false "accepted wrongly". yaml.v3 has 1,582 of the
      same. The risk on the other side: a loader rejection of a valid untagged document becomes a diff. Measure it.
   4. **Bands by expectation.** The verdict table's bands become "should accept", "should reject" and "undecided"
      in place of "valid" and "invalid". Undecided takes today's "rejected, tagged" and "rejected by the composer":
      an unsettled tag with no declared stand, a mutant beyond its `VerdictAt`, a declined rule. The case page
      shows the grammar's verdict, the expectation and `Expect`'s reason.
   5. **Declared stances**, a second step. go-yaml's table (`GoYAML` in go-yaml's
      `internal/testintegration/yamlcorpus`) cannot be imported: it is internal, in another module, and it describes
      the decoder into `any`, not `ParseBytes` plus `ToJSON`. With stances, undecided splits into "as declared" and
      "against its declaration", and go-yaml's 490 tagged rejections stop showing as open questions.
   - Estimate on the `798bfa3` run, go-yaml at Construct: 2,546 cases the grammar accepts carry a settled reject
     go-yaml must apply (2,083 `key/duplicate`, 224 `anchor/alias-undefined`, 216 `tag/undeclared-handle`, 23 others).
     go-yaml rejects all of them once the loader's rejections count.
   - ✅ **Fred, 2026-11-25:** (1) the `At` per parser above; (2) each parser's declared stands go in a config file;
     (3) keep the verdict table, and explain its cells from the stance file: why perlref accepts invalid documents,
     why go-yaml rejects valid ones, split out the way the composer's rejections already are.
   - ✅ **Built** on `fix/consensus-report`, 2026-11-25, committed in `cbda638` (v0.0.3): [4-consensus-stance-file.md](archives/4-consensus-stance-file.md).
     It supersedes step 4 above: the grammar bands stay, and each cell splits by reason. `classify.go`,
     `stancefile.go`, `stances/*.yaml`, `report -stances DIR`; case pages are named after the case name, because a
     seed and a mutant can hold the same bytes and the second page overwrote the first.
     - go-yaml: 0 unexplained (23 merge-key rejections and 65 `ToJSON` rejections are departures of kind position),
       24 open questions (23 tagged value diffs, 1 `encoding/bom`).
     - perlref: 1,234 of its 1,242 wrong acceptances explained by 4 leniencies; 8 left (bare CR with block scalars).
     - ✅ yaml.v3 stance file, 2026-11-26: 10 stands, 27 departures (10 defects, 3 leniencies, 14 positions).
       On the `results-ms` run with yaml.v3 re-run: rejected unexplained 4,016 → 368, accepted invalid 219 → 13,
       value unexplained 155 → 11. Each departure's example checked against yaml.v3 v3.0.6.
       - ✅ Adapter fix (committed before v0.0.4): `yamlv3Stage` labels the decoder's errors ("cannot decode", "!!binary ...
         base64", "map merge requires", "value contains itself") as the loader's; they were the parser's. Moves 634
         rejections of parse-only mutants to "rejected after the parse". `cacheFormat` 3 → 4: the next run re-asks all.
       - ✅ Top-level indentation indicator, Fred 2026-11-26: settled by the spec, not by consensus. [207] gives the
         root n = -1, [170] sets n+m, example 9.5 needs the -1. Departure `indicator-counted-from-0` (defect) for
         yaml.v3 (298) and libfyaml (396), `7b8756a`. yaml.v3 unexplained 368 → 95, libfyaml 664 → 318.
       - ✅ Committed: `32234b3` (adapter stages), `f396822` (stance file), `7b8756a` (indicator), `340831e` (indicator, value:
         yaml.v3 11, libfyaml 7; yaml.v3 value unexplained 11 → 2).
       - ✅ yamlstar stance file, 2026-11-26, committed: 4 stands (key/duplicate declined), 12 departures. Rejected
         unexplained 1,798 → 16, accepted invalid 30 → 6, value unexplained 224 → 14. Lone-CR breaks (1,545 cases), BOM
         before content, escapes written as decimal ("\u00e9" → "233"), 0x/0o left as strings. 🔍 perlref shares the
         lone-CR and BOM shapes.
       - ✅ perlref, 2026-11-26: `lone-cr-break`, `bom-before-content` (source match only), `27dcb07`; yamlstar's
         note on "..." narrowed, `597009c`. perlref rejected unexplained 1,662 → 18, tagged 1,790 → 13.
       - ✅ libfyaml, 2026-11-26, `c1e3108`: tabs after '?' and '-', block scalar at the node's column, indented
         indicator headers, 5 leniencies, 5 binding positions. Rejected unexplained 318 → 57, accepted invalid
         336 → 7, value 276 → 2. The YAML Test Suite confirms the corpus on tabs (`-\t-` error, `-\t-1` valid).
       - ✅ yaml.v3 `f401ba7`: indented indicator header, `\/` escape, '#' in tags, ':'-led flow entries; 95 → 43.
       - ✅ libfyaml `d0bfe1c`: line-start tabs, plain value continued by '?', two `either` stands; 57 → 47.
       - Unexplained now (compact corpus with `{?}`, 28,279 cases), rejections / accepted invalid: go-yaml 0 / 1
         (`{?}`, go-yaml plan 22, 7.11), perlref 0 / 1, yamlstar 0 / 0, libfyaml 33 / 7, yaml.v3 42 / 13. Value: no
         parser has an unexplained value rejection.
       - ✅ perlref review, 2026-11-26 (`23e0d45`): `lone-cr-break` widened to any lone CR (Fred: hides other defects in
         such documents, accepted), `json-key-properties-adjacent-value`, `lone-cr-in-block-scalar`, and
         `explicit-value-compact-key` (`? a\n:?`, invalid by intent, Fred) in perlref and yamlstar. perlref 16 / 8 →
         1 / 1, yamlstar 16 / 6 → 1 / 0.
       - ✅ `[?]`, Fred 2026-11-26, after a spec review: invalid by the letter ([126], [142], [150], 7.3.3). The only gap
         found is an asymmetry: [147] makes `[:]` valid, where `[?]` has no reading. `patchPlainQuestionMark` dropped
         (`bb2288a`), `{?}` reach shape added (`478024d`), leniencies for libfyaml and yaml.v3 (`0d8a98e`). Upstream
         issue on the asymmetry with yaml/yaml-spec: ⏸️ not filed (an outward action, Fred's call).
       - ✅ perlref's `generated/441/outdent a line/15`, minimized 2026-11-28 (`43f66b5`): `auto_detect` in
         `Parser.pm` returns a negative m unchanged, so a block scalar with m <= -2 takes an outdented line:
         `- - >-\nx\n` accepted. Departure `block-scalar-content-outdented` in perlref, matched by a Go check, `outdented-block-scalar` in `checks.go` (Fred: no regexp); yamlstar's parser shares it
         (comment only, its loader rejects the corpus case on `!foo`). perlref invalid accepted 1 → 0.
       ✅ yamlstar (3,362 rejected after the parse, 899 accepted against the rules) and yaml.v3 (4,018 rejected
       unexplained) had stance files with their stage only; both have full stance files since, 0 unexplained.
     - ✅ The report grew from 112 to 159 MB: explained cases now get pages. 167 MB on 2026-11-26. Solved by plan 8:
       38 MB.
     - ✅ A page per reason (first 50 cases), the count's tooltip shows the first document.
     - ✅ Value split by reason the same way (`differs: value` departures, `value` regexp match). go-yaml: 17
       unexplained, all `representation/float-out-of-range` (go-yaml plan 22, 7.10).
     - ✅ Native ranges, Fred 2026-11-25: the corpus states the exact value of a number past float64 or int64, which
       is right (10.2.1.4 leaves range to the implementation). Departures of kind position for the parsers that
       decode into native types: yaml.v3 (wide integers through float64, out-of-range floats as 0 or a string),
       libfyaml (both as strings), yamlstar (0 or Infinity). go-yaml gets none: no drift is expected of it.
     - ✅ Events dropped from the index and the case page: yaml.v3 and go-yaml write none. The runner still records them.
8. ✅ 🏁 **Round trip** (2026-11-25, same branch): `consensus.RoundTrip`, `SameValue` (types kept, NaN equals NaN,
   `time.Time` by instant and offset), `HasCycle`. yaml.v3 in the runner, go-yaml in goyaml-json (a copy of the two
   functions: that module requires go-yaml alone). A cached accepted answer without a round trip is asked again.
   Compact corpus: yaml.v3 10,937 same, 1,108 different (`226.0` comes back `226`), 12 unreadable; go-yaml 14,843 same,
   112 different, 668 unreadable (go-yaml plan 22, 7.9).
   - ✅ Committed 2026-11-25: `5f9d915` (yaml.v3 prefix), `cbda638` (stance files, report), `1633058` (round trip).
   - ✅ Committed after them: `c8af2b5` (goyaml-json counted a directive-only `DocumentNode` as a document and wrote
     a `*big.Float` as a string), `3a69a53` (`SameValue`: big numbers by `Cmp`, keys by value, a `Canonical()` text
     by its canonical form, Fred's `!!binary` ruling). go-yaml value diffs 23 → 0; with go-yaml `bdf864c3`, round
     trip 15,435 same, 0 different, 0 unreadable.
   - ✅ `2f362db`: the reasons table holds one group per non-zero verdict or value cell, with the cell's count in a
     merged cell and every reason behind it; each summary cell links to its group.
   - ✅ Merged `fix/consensus-report` into master (fast-forward, 798bfa3..2f362db), 2026-11-25. Not pushed.
   - ✅ 2026-11-28 (dec6661): libfyaml (`batch.py`: `dumps`, `loads_all`, compared in the binding's types),
     yamlstar (`yaml -y`, then `-j`, compared as JSON: the CLI shows no native types) and hsyaml (`encodeNode`,
     `decodeNode`, compared in HsYAML's types) run the round trip. Compact corpus, same / different / cannot write /
     cannot read back: go-yaml 15,292/0/0/0, hsyaml 15,714/1/0/18, libfyaml 14,462/611/63/126, yaml.v3
     10,799/1,106/0/12, yamlstar 10,404/814/0/1. Cost on CI: yamlstar 4 min 18 s instead of 2 min 29 s (two more
     command runs per accepted document); libfyaml and hsyaml unchanged.
     Leads: libfyaml writes -7.0 as -7 (an int back), a tag as "!!" alone, a block scalar on the "---" line, and
     cannot write a few tags; yamlstar writes .nan as NaN (a string back) and a string of line breaks as "|+" with
     extra ones; hsyaml writes tag characters unescaped ("!!i[nt") and a %-escape decoded to NUL.
   - ✅ Committed e5a664f (buildPages split) and dec6661 (round trip for libfyaml, yamlstar, hsyaml).
   - ✅ Round-trip departures in stance files, as for value (committed 6519316): `differs: roundtrip`, matching
     message against the encoder's or decoder's error and value against the YAML written; status "differs,
     explained", its own column, reasons in the round-trip tab (groupReasons no longer skips it). hsyaml: 2
     departures explain all 19.
   - ✅ Round-trip triage (9f64f10; documents band on the round-trip table 614cf65): every round trip explained. libfyaml 800 by 6 departures
     (a string starting "---" written plain, .nan/.inf written nan/inf, integral floats written as ints, tags it
     cannot emit, !<!!foo> written "!!"); yamlstar 815 by 6 (.nan/.inf written NaN/Infinity, \U escapes read back
     as decimal, top-level indentation indicator written from column 0, "|+" with extra breaks, U+2028 written as a
     break, a quoted "<<" written plain then merged); yaml.v3 1,118 by 3 (integral floats and 08 written as ints, a
     block scalar's indicator mismatched in a sequence, a tagged key's map[any]any coming back as map[string]any).
     ⚠️ The float and tag departures match on the source broadly, so a second round-trip defect in such a document
     would be hidden; the same trade-off as lone-cr-break for verdicts.
7. ✅ 🛠️ **Report readability**, branch `fix/consensus-report`, 2026-11-25, merged into master:
   - source pages list every untagged difference, then the tagged ones capped at 500 (go-yaml showed 22 of its
     25 untagged diffs before);
   - the yaml.v3 adapter prefixes its errors `yaml.v3:` instead of `go-yaml:`;
   - index: a corpus table (documents, valid and invalid, stated values, tags, size, digest, and the
     conformance-suites ref through the new `run -corpus-ref`), "Tested parsers", bands with counts and a
     tooltip on every column, value scored only on the documents with a stated value, events placed against
     the majority. Case page: an events column, "message" for "said".
   - ✅ Index layout, Fred's review 2026-11-26, `c24fe1e`: verdict, value and round trip as CSS tabs; the corpus
     facts sheet and each reasons table fold (closed); a script opens the tab and fold a `#` link points into. A
     legend under the parsers table defines settled, as declared, after the parse, explained, tagged and
     unqualified. Round-trip counts other than same, rejected and error link to `roundtrip/<parser>-<status>.html`
     (first 500 cases; yaml.v3: 1,106 different, 12 cannot read back). `underTest` dropped: it only labelled go-yaml.
     ✅ Fred checked the summary page, 2026-11-26. 🔍 The legend partly repeats the verdict tab's lead.
   - ✅ Value table, `2a1f433`: "rejected" split by the verdict's reason (settled, as declared, after the parse,
     explained, tagged, unexplained); go-yaml's 5 are 4 declared cyclic anchors and 1 json-cannot-write. `27361a7`:
     `labelIn` labels value groups "different", not "rejected".
   - ✅ Tag and feature grids, Fred's review, `d041973`: intro per kind, tooltips on every heading and on tag names
     (stage, rule), a top-10 table by split, each non-zero count linked to `<kind>/<parser>/<row>-verdict.html` or
     `-value.html`. A cell counts unexplained and open-tag differences only, not explained ones (said on the page).
     `TestWriteReportRendersEveryPage` renders the templates.
   - ✅ Settled rules past the stage, `1927159`: a parse-only parser rejecting under a settled compose rule
     (`%YAML 1.2` twice) was unexplained; now "rejected, settled", unless the stance declines the rule. perlref
     216 → 287 settled, libfyaml 215 → 240.
   - 📝 Next in Fred's review: the parser pages and the case viewer (case pages became the viewer in plan 8).
5. ✅ Left-overs, all settled: ✅ perlref's refusal message (dec6b93: `batch.pl` strips Perl's " at ... line N."
   suffix; `cacheFormat` 5); ✅ the report's size (plan 8); ✅ a long-running libfyaml worker (plan 7, `batch.py`);
   ✅ HsYAML (plan 9); ✅ docs (trajectory 7); ✅ CI (plan 6).
