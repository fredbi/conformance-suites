> [!NOTE]
> 2026-12-03: archived, complete: mechanism `b02f4d7`, report page `b0f6a8d`, counts `f26678a`, released in v0.0.5.
> Last revision: 2026-11-28. Opened on Fred's request, from a go-yaml session (go-yaml defect 223).
> 2026-11-28: the 1024-character implicit key added to the appendix (three cases), on Fred's ask.
> 2026-11-28, widened by Fred: a mechanism in the corpus builds to add prepared cases supplied from outside (go-yaml
> tests and fuzzing find cases not worth a generator change), for JSON and YAML alike.
> 2026-11-28, Fred answered the four questions (fail the build; JSON; Because and From in the corpus; drop observed
> answers). Mechanism built and seeded, not committed. Left: the report band.

# Stream 10 -- curated cases, supplied from outside the generators

## Summary

Give both corpus builds, `yamlbuild` and `jsoncorpus`, a hand-written file of prepared cases that each build adds to
its corpus, beside the enumerated shapes. Fred supplies the cases: go-yaml's tests and fuzzing find small documents
worth keeping that no generator change would produce, and some of them come with a verdict derived by hand from the
productions. Each case carries its source, its expected verdict, the derivation, and where it came from. The build
checks the expected verdict against our recognizer, so a curated case can never put a verdict in the corpus that the
grammar does not give, and a disagreement fails the build with the derivation in the message.

## Context

- **How a corpus is built today.** `yamlbuild.Build.cases()` puts the enumerated families first (`Patterns`,
  `Resolutions`, and eight `stance.Shape` families from `TagShapes` to `ReachShapes`, built by `shapeCases`), exempt
  from the quota, then the drawn documents and their mutants. `jsoncorpus.Build.cases()` does the same with
  `EncodingShapes` and `ValueShapes`. Shapes are Go literals; `WellFormed` always comes from the recognizer
  (`rec.Stream(src).OK`, `Describe` for JSON), never from the shape.
- **The stored compact corpora are regenerate-and-diff.** `TestTheStoredCorpusIsWhatTheOracleWouldSayNow`, in
  `yamlbuild` and in `json`, rebuilds and compares, and `TestRegenerate -args -yamlbuild.write` rewrites. A curated
  file is input to the build, so it lands in compact and extended alike, and editing it means regenerating.
- **The plan's first premise was wrong.** It said the corpus inherits perlref's leniencies. It does not: `WellFormed`
  comes from our recognizer over `yaml-spec-1.2.json`. Checked 2026-11-28 on the seven seed cases below (before the key-length cases were added): the
  recognizer gives the hand verdict on all seven, including `%TAG ! ,x`, which it rejects where perlref and libfyaml
  accept. So the seeds already agree with the oracle; they add regression cases, and a band where perlref and
  libfyaml are scored wrong.
- **The root module depends on testify only**, and `json/` lives in it, so a reader shared by both builds cannot parse
  YAML without a new dependency. Hence the JSON format below.
- **Seed cases** (2026-11-28, go-yaml defect 223): see the appendix.

## Trajectory

1. ✅ (`b0f6a8d`, a `curated.html` page) **The consensus report**: a "curated" band or filter, showing `because` and `from` on the case page, so a source
   wrong on a curated case stands out. Needs `Because` and `From` in the runner's `record`, and template work. A
   commit of its own, in `yaml/consensus`.
2. ✅ (`f26678a`, from the v0.0.5 assets: 28,289 cases, 2,868 meanings) Refresh `metrics.yaml` at the next release: `yaml_compact_cases` (28,279 -> 28,286) and
   `yaml_compact_meanings` (2,864 -> 2,866) are measured on v0.0.4 and say so, so they stay until then.
3. ✅ The file and its reader, `suite.ReadCurated`.
4. ✅ Both builds, the agreement check, the YAML generator bump, the regenerated compact corpus.
5. ✅ Supplying a case: the maintainers page `project/maintainers/curated-cases.md`, the file-format page. [📚]
6. ✅ Seeds: the seven YAML cases; `json/curated.json` starts empty.

## Actions

1. ✅ Mechanism committed, `b02f4d7`.
2. ✅ Report band (trajectory 1), `b0f6a8d`.

## Achievements

- ✅ `suite/curated.go`: `ReadCurated(data, vocabulary)` and `Curated`. It rejects an unknown field, a missing
  required field, a duplicate name, `src` with `srcBase64`, a stage name that is not one, a tag outside the vocabulary,
  `means` on an invalid document, and data after the object. ⭐⭐
- ✅ `Case.Because` and `Origin.From`, optional. **No `suite.Format` bump**: `format.go` bumps only when an older reader
  would misread a newer file, and an added field does not (Features, Meanings, Readings arrived the same way). That
  overrides the plan's earlier "4 to 5".
- ✅ `yamlbuild.Curated()`, `jsoncorpus.Curated()`; `cases()` now returns an error, and `Write` fails on a
  disagreement, with the derivation in the message. Encoding tags come from the bytes and merge with the entry's.
  JSON rejects `means` (the JSON corpus states no meanings).
- ✅ All seven seeds agree with the recognizer. Compact YAML corpus: 28,279 -> 28,286 cases, the seven added after the
  enumerated shapes, no drawn case changed. `yamlcorpus/49`. JSON corpus unchanged and `jsoncorpus/3` kept, because
  its `Generator` comment bumps only when the documents change, and an empty curated file changes none.
- ✅ Census tests count curated cases as written by hand.
- ✅ The extended run (`ext/run.sh`) builds its corpus from the checkout, so it picks the curated cases up.

## Appendix: seed cases (2026-11-28)

Flow continuation lines inside a block collection. `s-l+flow-in-block(n)` puts the flow content at n+1, and a
continuation line is `s-flow-line-prefix(n+1)` = `s-indent(n+1) s-separate-in-line?`. `s-indent` is spaces only, so a
tab ends the indentation (section 6.1: tabs must not be used in indentation).

| document | verdict | recognizer | perlref | libfyaml | yaml.v3 |
|---|---|---|---|---|---|
| `key: [a,\n\t b]\n` | invalid: tab where `s-indent(1)` needs a space | rejects | refuses | refuses | accepts |
| `- [a,\n\t b]\n` | invalid, same reason | rejects | refuses | refuses | accepts |
| `key: {a: 1,\n\t b: 2}\n` | invalid, same reason | rejects | refuses | refuses | accepts |
| `key:\n  [a,\n\t   b]\n` | invalid: still `s-l+flow-in-block(0)`, n=1, same reason | rejects | refuses | refuses | accepts |
| `key: [a,\n \tb]\n` | valid: one space, then the tab is separation | accepts | accepts | accepts | accepts |
| `[a,\n\tb]\n` | valid: a bare document is `s-l+block-node(-1, …)`, so `s-indent(0)` is empty | accepts | accepts | accepts | accepts |

Tag directive prefix. `ns-tag-directive` takes `ns-tag-prefix` = `c-ns-local-tag-prefix | ns-global-tag-prefix`. A
global prefix is `ns-tag-char ns-uri-char*`, and `ns-tag-char` excludes `!` and the flow indicators.

| document | verdict | recognizer | perlref | libfyaml | yaml.v3 |
|---|---|---|---|---|---|
| `%TAG ! ,x\n--- !a b\n` | invalid: `,` cannot open a global prefix | rejects | accepts | accepts | accepts |

Implicit key length. `ns-s-implicit-yaml-key(c)` carries the comment "At most 1024 characters altogether", and 7.4.2
says "the ':' indicator must appear at most 1024 Unicode characters beyond the start of the key". `k×n` is a plain
key of n characters. Added 2026-11-28 on Fred's ask.

| document | verdict | recognizer | perlref | libfyaml | yaml.v3 |
|---|---|---|---|---|---|
| `k×1024: v\n` | valid: the `:` stands 1024 characters past the key's start | accepts | accepts | accepts | accepts |
| `k×1025: v\n` | invalid: the `:` stands past the 1024-character bound (7.4.2 prose, production comment) | rejects | accepts | accepts | refuses |
| `? k×1025\n: v\n` | valid: an explicit key carries no bound | accepts | | | |

Correction, 2026-11-28: the bound is in the productions. `yaml-spec-1.2.json` writes `ns-s-implicit-yaml-key` as
`(all) [(max) 1024, ns-flow-yaml-node, s-separate-in-line?]`, our engine applies `(max)`, and perlref, generated from
the same file, ignores it. go-yaml reads the 1025 key by ruling (Fred, 2026-09-15: the bound caps
lookahead, so go-yaml applies it to non-scalar keys only) and pins that departure in
`internal/testintegration/yamlgen/keybound_test.go`. For the corpus the case is `wellFormed: false`: a consumer
that reads it departs from the grammar, and its stance has to say so.

The perlref, libfyaml and yaml.v3 columns were observed by go-yaml on 2026-11-28 (libfyaml through its Load path).
The recognizer column was checked here the same day. The `%TAG` case was flagged for a second look at its
derivation. The recognizer agrees with it, though perlref is generated from the same spec grammar and accepts it, so
the derivation still deserves that look.

### All six parsers on the ten curated cases (2026-11-28, image `conformance-consensus:drv8`, go-yaml pin `1aed24577d00`)

| case | corpus | perlref | libfyaml | yamlstar | yaml.v3 | go-yaml | hsyaml |
|---|---|---|---|---|---|---|---|
| four tab-continuation cases | invalid | refuses | refuses | refuses | accepts | accepts | refuses |
| two tab-as-separation controls | valid | accepts | accepts | accepts | accepts | accepts | accepts |
| `%TAG ! ,x` | invalid | accepts | accepts | refuses | accepts | refuses | refuses |
| implicit key, 1024 | valid | all accept |||||
| implicit key, 1025 | invalid | accepts | accepts | accepts | refuses | accepts | refuses |
| explicit key, 1025 | valid | all accept |||||

The go-yaml pin predates the defect 223 fix, so its tab answers are the old ones. Every wrong answer is unexplained:
no stance file has a departure for any of them yet.

Mechanism committed as b02f4d7 (2026-11-28). Next: departures for the curated cases. Fred: the 1025 key acceptance is
a **leniency**, not a defect (go-yaml, perlref, libfyaml, yamlstar).
Departures committed as a177065 (2026-11-28): check long-implicit-key; implicit-key-past-1024 (leniency: go-yaml,
perlref, libfyaml, yamlstar), tag-prefix-opens-with-flow-indicator (leniency: perlref, libfyaml, yaml.v3),
tab-indents-flow-continuation (defect: yaml.v3). They match nothing until the refresh runs the curated cases.
Left: the report band (trajectory 1), metrics at release.
Report band built (2026-11-28, not committed): record gains because and from; curated.html lists every curated case;
nav link and facts-sheet line when the corpus has any; the case viewer shows "curated from" and "derivation".
Curated cases are found by the "curated/" name prefix, so older results work too. The image must be rebuilt for a
run to carry because and from.
