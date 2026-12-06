> [!NOTE]
> 2026-12-03: archived, history only. Its 🔍 points were settled in plan 4.
> Last revision: 2026-11-24. Design note for [4-consensus-runner.md](../4-consensus-runner.md), for Fred's review.
> Revised the same day: the report observes routes, it does not count votes (Fred).
> ✅ 2026-11-28: built as v0.0.3, kept as history. Plan 7 replaced the adapters' process model (driver processes) and
> the layout; plan 9 added HsYAML; the open points below were all settled in plan 4.

# Consensus runner -- design

## 1. Sources and what each can answer

| source | id | how it runs | verdict | events | JSON value |
|---|---|---|---|---|---|
| Perl reference parser | `perlref` | external, `perl` | yes | yes, `test.event` form | no: it builds nothing |
| libfyaml | `libfyaml` | external, Python binding | yes | 🔍 via `fy-tool --testsuite` if Debian's package ships it | yes, `json_dumps` |
| YAMLStar | `yamlstar` | external, native `yaml` CLI | yes | yes, `yaml -e` (🔍 format to check) | yes, default output |
| go.yaml.in/yaml/v3 | `yamlv3` | in-process | yes | no public event API | yes |
| go-openapi/go-yaml | `goyaml` | in-process | yes | no event writer outside its tests | yes, `ToJSON` |
| HsYAML (later) | `hsyaml` | external, Haskell binary | yes | 🔍 | 🔍 |

All of them are implementations of the same specification, and the report treats them alike. The Perl reference
parser and YAMLStar come from the same author, by different routes (Perl generated from the spec's grammar, a
Clojure parser); the report shows that pairing, it does not merge them. HsYAML joins later as another
high-quality, independent implementation; the answer format below is what it has to produce.

## 2. The answer format

Every source answers one document with one record, the same in Go and on the wire:

```json
{"source":"libfyaml","version":"<as the source reports it>","verdict":"accept","docs":2,
 "events":["+STR","+DOC","=VAL :a","-DOC","-STR"],
 "json":["{\"a\":1}","null"],
 "error":"","refusedBy":"","elapsedMs":4}
```

- `verdict`: `accept`, `refuse`, `error` (crashed, timed out, or output it cannot read) or `n/i` (the source cannot
  take this input at all, such as a document in UTF-16 for a UTF-8-only binding).
- `refusedBy`: `parser` or `loader`, where the source tells them apart. libfyaml and yaml.v3 refuse in the loader
  for values they cannot build (an unhashable key, a boolean from an empty node), and that is not a syntax verdict.
  The adapter reads it from the message, as the package docs already describe.
- `events`: normalized `test.event` lines, absent when the source has none.
- `json`: one canonical JSON text per document (sorted keys, no insignificant whitespace), absent when the source
  builds no value or the value has no JSON form.

In the image an external source is a program on `PATH` taking the document on stdin, as in yaml-runtimes:
`perlref-event`, `libfyaml-event`, `libfyaml-json`, `yamlstar-event`, `yamlstar-json`. The Go adapters call these
programs inside and outside the container alike, and find them through the existing `*_HOME` variables when they
run on a host.

## 3. What is compared

For each case, three questions, each answered by every source that can:

1. **Verdict.** Accept or refuse, counting a loader refusal as `n/i` for the verdict (it is not a syntax verdict).
   Compared with the corpus's `wellFormed` too.
2. **Events.** The normalized event streams of the sources that have them.
3. **Value.** The JSON texts, compared as JSON values, and with the corpus's `meaning` under `yaml-1.2-core`
   where the case states one. A case with `meanings` is compared under each reading a source declares.

### Not a vote

The report is not a popularity contest. It observes how different implementations take different routes through
the same YAML puzzle, so it never elects a winning answer and never counts sources.

For each case and question it records the **answer groups**: the sources partitioned by the answer they give,
each group with its sources. A case is **unanimous** when every source that answered gives one answer, and **split**
otherwise. A split case is the finding, whatever the size of the groups.

Two references stay apart from the groups:

- **The corpus.** Our oracle's verdict, and the meaning the case states, are what each source is scored against.
  They are shown as their own row, not as a source in a group.
- **The ruling for go-yaml.** When go-yaml has to choose a reading, Fred's ruling of 2026-11-23 stands (the Perl
  parser alone never changes go-yaml; libfyaml and yaml.v3 agreeing win). That is a decision about our parser, and
  the report does not apply it: it shows the groups and leaves the decision to the reader.

### Status of a source on a case

Scored against the corpus, as matrix.yaml.info scores against yaml-test-suite:

| status | meaning |
|---|---|
| `ok` | the source's answer is the corpus's: same verdict, and the same value where the case states a meaning |
| `diff` | the source answers otherwise |
| `error` | it crashed, timed out, or wrote output the adapter cannot read |
| `n/i` | it cannot answer this question (no events, a loader-only refusal for the verdict) |
| `unscored` | the corpus states nothing to compare with (no meaning, no events) |

On a case the corpus refuses, `ok`/`diff` show as `refused-correctly` / `accepted-wrongly`, as the matrix's
`invalid_correct` / `invalid_incorrect`.

Events are never scored against the corpus, which holds none: for events the report shows the answer groups only.

A source **alone** in its group on a split case is marked so. That is an observation about the route it took,
not a verdict on it.

## 4. The runner

```
consensus run    [-sources perlref,libfyaml,...] [-j N] [-timeout 10s] [-cache DIR] corpus.jsonl.gz > results.jsonl
consensus report [-o DIR] results.jsonl
consensus check  -sources ...      # which sources are available, with versions
```

- `run` reads a corpus with `suite.NewReader`, checks the format and length, and runs each case through each
  source in a worker pool. The first line of `results.jsonl` names the corpus (digest, tier, cases) and each
  source's version.
- **Cache.** Results are keyed by `sha256(src)` and the source's id and version, so a rerun after a corpus change
  only runs the new documents. The extended corpus has 113,136 cases, and the Perl parser takes a process per
  document: the cache keeps that a one-time cost.
- `report` reads the results and writes the site. Splitting the two lets the report change without a rerun.

## 5. The report

Static HTML, no JavaScript needed, plus `results.jsonl` beside it.

1. **Summary** (`index.html`): the corpus (tier, digest, cases) and the source versions, then one table per
   question (verdict, events, value) with a row per source and the counts per status, and totals, as
   matrix.yaml.info lays out its event and JSON tables.
2. **By tag** (`tags.html`): a row per tag of the corpus vocabulary, grouped by family as on the tags page; a
   column per source, each cell its `diff` count against the corpus, linking to the cases; a column with the
   number of split cases. A last row for cases with no tag.
3. **By feature** (`features.html`): the same grid by feature, to find a construct a source misreads.
4. **Per source** (`source/<id>.html`): its version and every case it disagrees on, grouped by tag.
5. **Per case** (`case/<sha>.html`), only for cases with a `diff` or a split: the document
   (escaped, with a byte view when it is not UTF-8), the corpus's verdict, tags, features and meaning, then each
   source's verdict, events and JSON side by side, and the answer groups for each question.

Writing a page for every case would make about 28,000 pages on the compact corpus; only disagreements get one.

## 6. The image

One Dockerfile in `yaml/consensus/docker/`, Debian slim, multi-stage:

- **build stage:** Go toolchain, builds `consensus` with yaml.v3 and go-yaml compiled in.
- **runtime stage:**
  - `perl` and the reference parser, as `install-reference-parser.sh` installs it today;
  - `python3` and libfyaml's binding, as `install-libfyaml.sh` installs it (the manylinux wheel carries the C
    library);
  - YAMLStar's release archive for linux-x64, pinned by version and checksum;
  - the `*-event` / `*-json` wrapper scripts;
  - `consensus` as the entry point.

```cmd
docker build -t conformance-consensus yaml/consensus/docker
docker run --rm -v "$PWD:/work" conformance-consensus run /work/yaml-compact.jsonl.gz > results.jsonl
docker run --rm -v "$PWD:/work" conformance-consensus report -o /work/report /work/results.jsonl
```

Versions of every source are pinned in the Dockerfile and printed by `consensus check`, and into the results.

## 7. Open points

1. ✅ **One grammar family?** No (Fred, 2026-11-24): the sources are not votes, so nothing is merged. The report shows
   the Perl parser and YAMLStar as the two sources they are.
2. 🔍 **go-yaml in `yaml/consensus`'s `go.mod`.** The runner compiles go-yaml in, so `yaml/consensus` requires
   go-openapi/go-yaml. go-yaml's `internal/testintegration` already requires `consensus`; the root module does not,
   so there is no cycle, but every go-yaml change needs a pin bump here, and local master is not pushed. Option:
   build go-yaml into a separate small program `goyaml-json` in the image, from a `replace` at build time, and keep
   `consensus` free of go-yaml.
3. 🔍 **libfyaml events**: check whether Debian's `libfyaml-utils` ships `fy-tool --testsuite`, or emit events
   through the Python binding.
4. 🔍 **YAMLStar's `-e` format**: check it against `test.event`, and normalize.
5. 📝 **HsYAML** later: find its CLI or write a small Haskell program for the answer format; a build stage in the
   image.
6. **Adapter docs**: the three package docs get rewritten from this repo's point of view while the adapters are
   touched (trajectory 7 of the plan).
