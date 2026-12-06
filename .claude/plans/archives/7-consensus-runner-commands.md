> [!NOTE]
> 2026-12-03: archived, complete. The v0.0.5 CI run took 31 min cold on six sources, perlref 18m18s of it.
> Last revision: 2026-11-28, statuses reviewed (see the status board). Opened 2026-11-27 on Fred's request: revisit
> the consensus runner's design. Built and committed in six pieces, e538889..4e36eba. Only the first CI run is
> pending.

# Stream 7 -- every parser behind one command, one process per source

## Summary

The runner calls five parsers in three ways: yaml.v3 in-process, go-yaml through `goyaml-json`, and Perl, Python and
YAMLStar through a process per document. An in-process panic stops the whole run, and the per-document start-up costs
most of the 25 minutes on CI. This plan puts every parser behind a command of the same shape, which reads the whole
corpus on stdin and writes one answer per case. The runner starts one such process per source, survives a crash, and records how long each source took over the whole suite. The parser drivers and
the stance files move under `yaml/consensus/internal/`, and package `consensus` stops being a public library.

## Status board (2026-11-28)

- ✅ Done: every parser behind `consensus drive <id>` (e538889..4e36eba); batch processes for perlref, libfyaml and
  go-yaml (`goyaml-json -lines`, parser reset); crash, timeout and 10-crash drop; sources in sequence, 4 perlref and 2
  yamlstar drivers on CI, 8 locally (`localDrivers`); events off by default; yamlstar once per document; layout under
  `internal/`, nine public re-exports; whole-suite time in the report; driver contract README.
- ✅ Pending, done 2026-12-03: the v0.0.5 CI run (47081386665), cold, six sources: 31 min; perlref 18m18s wall (4,355 s
  in the drivers), yamlstar 5m43s, hsyaml 43 s, libfyaml 32 s, go-yaml 6.7 s, yaml.v3 2.7 s.
- ⏸️ Parked:
  - the `--cpus 4 -e CI=true` local timing run: the host crashed twice under all-core load, and the CI run measures
    the same thing;
  - libyamlstar for YAMLStar's values, and reporting its `#object[*fmt.wrapError]` messages upstream (question 8,
    Fred's call);
  - go-yaml arenas and a `codec` parser reuse API (retained by Fred, to examine apart).
- ⛔ Won't do: a module of its own for the yaml.v3 driver (Settled 4); shards or parallel sources on CI (Settled 3);
  perlref on disputed cases only (Settled 9); event comparison in the report (Settled 8).

## Context

Measured 2026-11-27 on the `conformance-consensus:pin` image (go-yaml `1aed2457`), first 500 compact cases, one source at
a time, `-j 4` and `--cpus 4` as on a GitHub runner:

| source | how it runs now | 500 cases | whole corpus, extrapolated | start-up per call |
|---|---|---|---|---|
| perlref | `perl yaml-parser`, one process per document | 10.4 s | ~10 min | 72 ms on `a: 1`; `perl -e1` is 1 ms |
| libfyaml | `fy-tool --testsuite` and `python3`, two per document | 4.3 s | ~4 min | Python with the binding 18 ms; `fy-tool` under 1 ms |
| yamlstar | the native `yaml` binary, two per document (events, then values) | 2.3 s | ~2 min | 6 ms |
| go-yaml | `goyaml-json`, one per document | 0.5 s | ~30 s | 1 ms |
| yaml.v3 | in-process, `goyaml.Load` | 0.3 s | ~17 s | none |

- CI run `45903110815` (v0.0.4): "Run the corpus" took 23 min 31 s with a cold answer cache; building the image 48 s.
  A warm cache reruns only the sources whose version changed, usually go-yaml, so the cold run is the case to fix,
  and the extended tier (x4 the cases) makes it worse: about 1.5 hours cold.
- Almost all of perlref's cost is loading the parser: 70 of its 72 ms happen before the first byte is read.
- `goyaml.Load` and `goyaml.LoadJSON` call yaml.v3 with no `recover`. Only `marshal`, in the round trip, has one. A
  yaml.v3 panic on one document ends the run. `goyaml-json` recovers in its round trip only.
- A per-document timeout exists (`-timeout`, 10 s): the context kills the process. In-process, it cannot stop
  yaml.v3.
- **Who imports the consensus packages** besides `cmd/consensus`:
  - `yaml/calibrate` (tests): `goyaml.Load`, `goyaml.LoadJSON`, `goyaml.ErrNotJSON`, `libfyaml.Load`,
    `libfyaml.Available`, `libfyaml.Home`, `perlref.Events`, `perlref.Available`, `perlref.Home`.
  - go-yaml `internal/testintegration/yamlgen/strictness_test.go`: `perlref.Available`, `perlref.Events`,
    `perlref.Home`.
  - Nobody outside the module uses the root package `consensus` (`Answer`, `SameValue`, `Groups`, `RoundTrip`, ...),
    `goopenapi` or `yamlstar`.
- `goyaml-json` is a module of its own (`yaml/consensus/docker/goyaml-json`) because it requires go-yaml, and go-yaml
  requires this repo's modules. The stance files are `cmd/consensus/stances/*.yaml`, embedded with `go:embed`.

## Trajectory

1. ✅ **One command shape for every parser** [🛠️]
   > The contract, written once, that every driver follows.

   1. A driver reads cases on stdin, one JSON line each (`sha`, `src` in base64), and writes one answer line per case
      on stdout, in order, in the shape of today's `consensus.Answer`. A first line names the source and its version.
   2. A driver recovers from what its language lets it recover from (a Go `recover`, a Perl `eval`, a Python
      `try`), per case, and answers `error` with the message. The runner handles the rest (step 2).
   3. Each driver measures its own time per case, sums it, and writes the total in a last line: CPU seconds spent on
      the documents, without start-up.

2. ✅ **The runner drives processes** [🛠️]
   1. One process per source, the sources one after another (Settled 3), except perlref: 3 processes, each taking
      every third case (Settled 5). `-j` goes.
   2. A watchdog per process: no answer within `-timeout` kills it. The case answers `error: timed out`, and the
      runner restarts the driver at the next case.
   3. A process that dies answers `error: crashed` for its case, and restarts at the next one. After 10 crashes,
      the runner drops the source and the results header says so.
   4. The answer cache stays as it is: keyed by `sha256(src)` per `source@version`, checked before a case is sent.

3. ✅ **The drivers** [🛠️], under `yaml/consensus/internal/parsers/<id>/`
   1. ✅ `go-yaml`: `goyaml-json -lines` batch loop, one parser reset between streams; the program moved to
      `internal/parsers/goopenapi/goyaml-json`, still a module of its own (2026-11-28).
   2. ⛔ `yaml.v3`: a new Go command in a module of its own (Settled 4, reversed): it runs inside `consensus drive`.
   3. ✅ `perlref`: a Perl script that loads the reference parser once and loops (`batch.pl`).
   4. ✅ `libfyaml`: a Python script that imports the binding once (`batch.py`); `fy-tool` still runs per case.
   5. ✅ `yamlstar`: the native `yaml` binary, once per document with `-j` (twice before), plus `-y` and `-j` for the
      round trip since dec6661. ⏸️ libyamlstar, the shared library, could batch it (question 8).

4. ✅ **Whole-suite time in the report** [📚] (2026-11-28: "time over the corpus" adds up `elapsedMs`, cached
   answers included; "this run" shows `runStats.Summary`)
   - The results header records, per source: cases answered, wall time, the driver's CPU total, crashes, timeouts.
   - The report's summary shows them once, with a sentence that says what they are: the time each driver took over
     the corpus, start-up excluded, which depends on the driver's language and its JSON work. Not a benchmark.

5. ✅ **Layout and API** [😇] (2026-11-28: `internal/consensus`, `internal/parsers/{perlref,libfyaml,goopenapi,
   yamlstar,yamlv3}` with adapter and batch client together, `internal/stances`; public `goyaml`, `libfyaml`,
   `perlref` hold the long package docs and the nine re-exports)
   1. Stances move to `yaml/consensus/internal/stances/`, a package that embeds them; `cmd/consensus` imports it.
   2. The root package `consensus` and every adapter move to `internal/`.
   3. The symbols other modules use today stay exported, re-exported from public packages over the internal ones,
      and nothing more: `perlref.Available`, `Events`, `Home`; `libfyaml.Available`, `Home`, `Load`;
      `goyaml.Load`, `LoadJSON`, `ErrNotJSON`.

6. ✅ **Measure, then switch CI** [⚡] (local cold runs identical; CI switched; first CI run on v0.0.5: 31 min cold): rerun the 500-case timing per source, then a cold run of the compact corpus. Results must be identical to today's file case for case (same answers), except the new header fields.

## Actions

1. ✅ (2026-11-27, see Achievements: the gain is in CPU, not in wall time) 🔍 **Prototype the Perl driver first**, outside the runner: a script that loads the reference parser once and
   reads JSON lines. Time 500 cases against 10.4 s today. If the gain is not there, the plan changes shape.
2. ✅ (2026-11-28) Write the contract (trajectory 1) as a short doc in `yaml/consensus/internal/parsers/README.md`, with one line
   of JSON per message type.
3. ✅ (2729ba9) The runner side (trajectory 2), with a fake driver in tests that panics, hangs and exits on given cases:
   `drive.go`, `driver.go`, `internal/jsonlines`, `driver_test.go`; `-j` removed; `run` header field per source.
4. ✅ The five drivers (trajectory 3). perlref, libfyaml and go-yaml batch processes (ee92947); yamlstar runs once
   per case (01f3404); yaml.v3 runs in `drive`.
5. ✅ The header fields and the report line (trajectory 4).
6. ✅ The moves (trajectory 5). Commit them on their own.
7. ✅ (only the goyaml-json path changed; `consensus.yml` passes `-e CI`) Dockerfile: build the two Go drivers from `internal/parsers`, copy the Perl and Python scripts; CI unchanged
   otherwise.

### Parked

8. ⏸️ **YAMLStar's library cannot replace the CLI yet** (parked 2026-11-28: yamlstar takes 2 min 29 s on CI without
   the round trip, 4 min 18 s with it; Fred's call on the upstream report). libyamlstar 0.1.28 (from the release's Python wheel, MIT, 24 MB)
   loads 500 cases in 0.17 s with the reference parser plugin, and agrees with the CLI's verdict on 498. But every
   error comes back as an object name, `#object[*fmt.wrapError]`, where the CLI prints `Error: parse: Parser
   finished before end of input`; the stance file matches those messages, and the corpus has 4,679 yamlstar loader
   refusals. It has no event API either, so `-D parse` stays a CLI run per case. Options:
   - (a) the CLI for events (one start per case), the library for the values of what it accepts, the CLI `-j` again
     only for a loader refusal (about 17% of cases): about 40% off yamlstar;
   - (b) the CLI as today, 2 shards (Fred's order): about 3.7 min;
   - (c) both: about 2.3 min. And report the message bug upstream (Fred's call: an outward action).
## Settled

Fred, 2026-11-27:

1. **Public surface: option (a), the minimum.** Re-export the internal symbols other modules use today, nothing else:
   `perlref.Available`, `perlref.Events`, `perlref.Home`, `libfyaml.Available`, `libfyaml.Home`, `libfyaml.Load`,
   `goyaml.Load`, `goyaml.LoadJSON`, `goyaml.ErrNotJSON`. No library for building a consensus.
2. **A crash restarts the driver at the next case**, and 10 crashes drop the source.
3. **No shards, no parallel runs.** CI runners are short of CPU and memory; parallel drivers would be slower and could
   kill the container. Read here as: one driver process at a time, the sources in sequence. Settled 7 and 10 then
   set the driver counts of the two slow sources.
4. ~~The yaml.v3 driver gets a module of its own~~ -- reversed the same day: keeping `goyaml.Load`, `LoadJSON` and
   `ErrNotJSON` public (Settled 1) means the consensus module requires yaml.v3 anyway, and Fred chose to keep them.
   The yaml.v3 driver stays in the consensus module.
5. ~~perlref runs 3 batch processes~~ (superseded by 7: 4), every other source one, the sources in sequence (option (a), after the
   prototype showed one perlref process takes about 19 minutes cold). Peak memory about 70 MB for the three.

6. **Drivers are a subcommand**, `consensus drive <id>`, one process per driver; each parser's code lives under
   `internal/parsers/<id>`. perlref and libfyaml keep a long-lived Perl or Python child. go-yaml stays a binary of its
   own, in its own module, under `internal/parsers/go-yaml`.
7. **Order, Fred 2026-11-27:** perlref on 4 procs; then yamlstar, batched if possible, maybe 2 shards (memory);
   then the fast sources, one process each. 25 minutes cold is not acceptable: larger corpora must stay workable.
8. **Events are not collected for the report** (Fred, 2026-11-27): no page shows them (checked: none of the 16,668 case
   pages of the published report holds an event stream). The drivers keep the feature behind `run -events`. The
   report's event question (`eventStatus`, six statuses) goes. The event runs stay where they give the verdict:
   perlref (its only output) and fy-tool (under 1 ms). YAMLStar runs `-j` once, and `-D parse` only to count the
   documents of an answer written as a JSON array (1,489 of 11,219 accepted cases). `-j` prints the same message as
   `-D parse` on 300 of 300 sampled parser refusals, and every parser message starts "Error: parse".
9. **perlref answers every case** (Fred, 2026-11-28). Running it only where the others split would assume the
   outcome before the run and skew the test. The compact run keeps its 11 to 12 min on CI and must not grow further.
10. **Driver counts depend on CI** (Fred, 2026-11-28): with the `CI` variable set, perlref 4 and yamlstar 2, as
    measured on a 4-CPU runner. Without it, perlref 8 (Fred: 16, then 12, then 8 after two crashes of this host under all-core load) and yamlstar 8, capped at the host's CPU count
    (`sideBySide` in `sources.go`). `consensus.yml` passes `-e CI` to `docker run`.

## Achievements

**2026-11-28 -- layout moves, report times, 12 perlref drivers locally** (e538889..4e36eba): **7 min 21 s cold**, image drv6

- perlref 6 min 0 s on 12 drivers (5 min 19 s on 16), yamlstar 49 s on 8, libfyaml 26 s, go-yaml 3.9 s (parser
  reset), yaml.v3 1.6 s. Answers identical to drv4 on all 28,279 cases x 5 sources.
- Public packages keep only `perlref.{Available,Events,Home}`, `libfyaml.{Available,Home,Load}`,
  `goyaml.{Load,LoadJSON,ErrNotJSON}`. The libfyaml doc no longer links `LoadMode` and `YAML11`, which went internal.
- ✅ Committed 2026-11-28 in six pieces, each built and tested: e538889 (layout), 2729ba9 (drive processes),
  ee92947 (batch drivers), 01f3404 (events off, yamlstar once), 779a5ee (CI driver counts, `localDrivers` = 8),
  4e36eba (report times).
- ⛔ Not needed: the v0.0.5 CI run measured it. Was: a `--cpus 4` run with `CI=true` of the final image, once the host is stable (two crashes on
  2026-11-28, machine check errors under all-core load).

**2026-11-28 -- why go-yaml takes 5 s where yaml.v3 takes 1 s** (scratch benchmarks, nothing kept)

- The driver is not the bottleneck: in-process, `read` alone takes 2.9 s over the corpus. yaml.v3's whole answer is
  about 1.1 s (`Load` 0.39 s, `LoadJSON` 0.38 s, `RoundTrip` 0.71 s). JSON lines and pipes add about 1 s to go-yaml.
- go-yaml accepts 18,865 cases, yaml.v3 11,917, so go-yaml runs its JSON and round trip on 7,000 more documents.
- The rest is fixed cost per call, from arenas sized for large documents. On `a: 1\nb: [x, y]\n`:
  `parser.ParseBytes` 15 µs, 36 KB, of which 16 KB is the first `pathSlab` (512 x 32-byte `ast.PathNode`, zeroed);
  `WithOmitNodePaths` makes it 13.7 µs, 18 KB. `codec.Unmarshal` 20 µs, 34 KB; yaml.v3's 8 µs, 8.5 KB. The
  decoder's `codecutils.Arena` takes an 8 KB text chunk and a 256-header slab per decode. `checkRoundTrip` 80 µs.
- Over the corpus, `nextPathSlab` makes 56% of the parser's allocated bytes, and GC work about 20% of its CPU.
- ✅ `parser.Parser.Reset` (Fred's question): one parser reset between streams parses the tiny document in 6.2 µs and
  361 B, against 15.5 µs and 36 KB for `ParseBytes`; the corpus in 0.44-0.54 s instead of 0.78 s, same verdicts and
  messages on all cases. `goyaml-json` now reuses its parser (a new one after a recovered panic). Whole driver: 5.0 s
  to 4.6 s, same answers: `codec.ToJSON`, `NewDecoder` and `Unmarshal` build their own parser per call, and `codec`
  has no way to pass one in.
- ⏸️ Retained by Fred (2026-11-28), to examine apart from this plan, not filed in go-yaml's plan 22 yet: arenas that
  start small and grow, and a way for `codec` to reuse a parser (a decoder `Reset`, or a pool inside `codec`).
  2026-12-03: the parser pool is filed in go-yaml's plan 22, section 3 (codec). The small arenas are not.
- Original note: start each arena small and grow it, so a small
  document pays for what it uses. Our 28,279 small documents are the worst case for the present sizes.

**2026-11-28 -- local run, 16 perlref and 8 yamlstar drivers** (committed in e538889..4e36eba): **6 min 41 s cold**, image drv4, no CPU cap

- perlref 5 min 19 s (16 procs; 5,014 s in the drivers, against 2,843 s on 4 procs: this host has 8 cores with two
  threads each, so past 8 drivers each one runs slower), yamlstar 46 s (8 procs), libfyaml 27 s, go-yaml 6 s,
  yaml.v3 2 s.
- Answers identical to drv3's on all 28,279 cases x 5 sources, timings aside. No crash, no timeout.
- Estimate on CI (4 procs, 2 procs): about 15 min, now that go-yaml takes 6 s instead of 53 s.

**2026-11-28 -- go-yaml batched** (ee92947): 53 s down to **6.3 s wall** (5.0 s in the driver), 28,279 cases, run
locally outside docker

- `goyaml-json -lines` reads `{"src"}` lines and answers each on a line; a panic answers `error` with `panic: ...`.
  The single-document mode stays for the public `goopenapi.Read`. `internal/parsers/goopenapi.Reader` drives it.
- Answers identical to drv3's go-yaml answers on all 28,279 cases, timings aside. The Dockerfile needs no change: it
  builds the same directory.

**2026-11-27 -- no events, YAMLStar once per case, perlref on 4 procs** (01f3404): **15 min 49 s cold**, `--cpus 4`

- perlref 11 min 54 s (4 procs, 2,843 s in the drivers), yamlstar 2 min 29 s (2 procs, was 7 min 29 s), go-yaml 53 s,
  libfyaml 30 s, yaml.v3 2 s. Results file 29 MB (was 39 MB).
- Same answers as the pin image's full run on every field the report reads, 28,279 cases x 5 sources. The one
  difference: `docs` is 1 instead of absent on 1,629 yamlstar acceptances of documents holding non-ASCII bytes, whose
  events the old path could not read and so counted no document. Nothing reads `docs`.
- What is left: perlref is 75% of the run. go-yaml's 53 s is `goyaml-json` started per case (batch it with the move).

**2026-11-27 -- drivers as processes, perlref and libfyaml batched** (2729ba9, ee92947)

- 500 cases, `--cpus 4`, sources in sequence: 18 s, against 20 s for today's image at `-j 4`. perlref 7.0 s wall (3
  procs), libfyaml 0.7 s (was 26 s with a Python process per document inside `drive`), yamlstar 8.3 s, go-yaml 0.8 s,
  yaml.v3 26 ms. yamlstar is now the slowest source.
- Answers identical to today's image on the 500 cases, all five sources, timings aside. An empty document first
  differed: Go writes an empty `[]byte` as `null`; both scripts read a missing `src` as empty now.
- ✅ **Full compact corpus, cold, `--cpus 4`: identical answers** to the pin image's full run (`cw-rep/results-pin.jsonl`),
  28,279 cases x 5 sources, timings aside. No crash, no timeout.
- ❌ **But no faster: 24 min 11 s.** perlref 15 min 25 s wall with 3 procs (2,738 s in the drivers: 97 ms per case,
  median 47 ms, p90 249 ms, p99 580 ms, max 2.1 s), yamlstar 7 min 29 s, go-yaml 47 s, libfyaml 27 s, yaml.v3 2 s.
  The 500-case estimate (7 min for perlref) was wrong: the first 500 cases are the short enumerated shapes, and the
  generated documents later in the corpus parse two to five times slower. Start-up was 65 of about 160 ms per case,
  so batching saves about 40% of perlref's CPU, not most of it.

**2026-11-27 -- Perl driver prototype** (scratch only, nothing committed)

- A script that loads the reference parser once, reads `{id, src}` JSON lines, and writes `{id, ok, events, error,
  seconds}`. No new Perl module: `JSON::PP`, `MIME::Base64` and `Time::HiRes` are in the image.
- Loading the parser costs about 65 ms; parsing `a: 1` 23 ms. On the first 500 compact cases: 20 s in one process,
  median 29 ms, p90 80 ms, max 0.26 s (anchor shapes); about 1.5 s per KB of YAML. No slowdown over the run (the first
  100 cases took 7.4 s, the last 100 3.4 s). Peak memory 22 MB.
- Per-document processes cost about 105 ms of CPU per case, batch about 40 ms: 2.6x less CPU. But today's 4 workers
  finish the 500 cases in 10.4 s, and one batch process needs 20 s. Without parallelism, perlref gets slower.
- ✅ Same answers as today on the 500 cases: no verdict and no event stream differs. One case differed until the script
  encoded its output as UTF-8 (`JSON::PP->new->utf8`): an escape past U+10FFFF gave one replacement character instead
  of today's four. Script kept in the session scratch dir as `perl-batch/perlref-batch`.
