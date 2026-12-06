> [!NOTE]
> 2026-12-03: archived, complete. HsYAML ran in CI for v0.0.5.
> Last revision: 2026-11-28. Opened on Fred's request: HsYAML as a sixth YAML source (plan 4 action 0b).
> Fred chose the same day: our own driver (GPL-2.0-or-later), and HsYAML in the published image with NOTICE.
> 2026-11-28: committed: 2f4e86b (source, driver, image, NOTICE), 0046d41 (driver fixes), 839e6f5 (stance, docs).
> Fred: HsYAML takes respectable positions, pragmatic Haskell over strict conformance; the triage needed no new tag
> or feature, which validates the classification and the consensus rule against an outside parser.

# Stream 9 -- HsYAML, a sixth YAML source

## Status board (2026-11-28)

- ✅ Done: `hsyaml-json`, the GPL-2.0-or-later driver, and the `hsyaml` source (`2f4e86b`); exceptions as refusals and
  closest float digits (`0046d41`); the stance file, 0 unexplained but one `!!omap` acceptance against a settled rule,
  and the docs (`839e6f5`); the round trip through `encodeNode` (`dec6661`), its 19 differences explained
  (`6519316`); NOTICE.
- ✅ Pending, done 2026-12-03: the v0.0.5 CI run, six sources, hsyaml 43 s (action 6).
- ⛔ Won't do: HsYAML's `yaml-test` program as the driver: its `yaml2json` changes the library's defaults; a stand
  declining `key/duplicate-after-resolution`, which hid four correct refusals.

## Summary

Add `hsyaml` to the YAML consensus: HsYAML 0.2.1.6 (Haskell), read through a small driver of ours that uses the
library's defaults, in the consensus image. Then learn its stance: a first run, its unexplained differences, a stance
file. Fred is interested in the stance itself: 5,724 lines of library code against go-yaml's tens of thousands.

## Context

Local clone: `/home/fred/src/github.com/fredbi/HsYAML` (tag v0.2.1.6, `e0e9dae`).

- **Where the code is.** `Token.hs` (1,786 lines) is Oren Ben-Kiki's 2007 tokenizer: the YAML 1.2 productions
  transcribed as operators that read like the spec's grammar notation (`+` one or more, `-` and not, `^` hijacked).
  Above it, Herbert Valerio Riedel's event parser (`Event.hs`, 825), loader (222) and schemas (`Schema/Internal.hs`,
  547).
- **Lineage, corrected.** Plan 4 called HsYAML "not of the perlref/yamlstar grammar lineage". For syntax it is a third
  transcription of the spec's productions (Ben-Kiki co-authored the spec), beside Ingy's generated grammar that perlref
  and yamlstar share. If it refuses the 1,737 cases perlref and yamlstar refuse, the refusal is likely the spec's
  own text; if not, one transcription departs. Above the tokenizer it is independent.
- **Library defaults.** Core, JSON and failsafe schemas; duplicate keys refused (`schemaResolverMappingDuplicates =
  False` in all three); no merge key (YAML 1.2 only).
- **Its test program misreports the library.** `yaml-test yaml2event` is faithful (events, then exit 1 and "Parsing
  error near byte offset N (msg)"). `yaml-test yaml2json` turns duplicates on, names keys by Haskell's `show`, `""` for
  a null key, JSON text for a collection key, and an unknown tag as a plain string (`-- HACK`).
- **License.** GPL-2.0-or-later. Our driver links it, so the driver is GPL-2.0-or-later too, in a directory of its
  own with the license text. The Apache-2.0 code does not link it; the runner talks to the driver over a pipe.

## Trajectory

1. ✅ **The driver, `hsyaml-json`** (Haskell, GPL-2.0-or-later), in
   `yaml/consensus/internal/parsers/hsyaml/hsyaml-json/`:
   - JSON lines in and out, one process for the corpus, like `goyaml-json -lines`: `{"src": base64}` in, an answer out
     (`verdict`, `refusedBy`, `docs`, `json`, `message`, and `events` in test.event form);
   - verdict from `parseEvents` (parser stage), then `decodeNode coreSchemaResolver` with the library's defaults: a
     failure there is the composer's (alias, duplicate key) or the loader's (a tag the schema cannot resolve), told
     apart by its message, to be checked on real failures;
   - values named as the corpus names keys (`KeyText`: `null`, `true`, decimal integers, floats with `.0`, `.inf`); a
     collection key leaves the document without a JSON form, as for yaml.v3 and go-yaml;
   - dependencies kept small: HsYAML, base64-bytestring, and boot packages; JSON written by hand, since microaeson
     holds numbers as Double;
   - an exception is caught per document; since `0046d41` it is a refusal by the parser whose message starts
     "exception: ", since the report keeps `error` for a runner that got no answer.
2. ✅ **The Go side**: `internal/parsers/hsyaml` (adapter and batch client over `jsonlines.Child`), the `hsyaml` source
   in `sources.go` (events, values; the round trip through `encodeNode` since `dec6661`), found through
   `HSYAML_JSON`.
3. ✅ **The image**: a GHC build stage, pinned GHC image and Hackage index state, HsYAML 0.2.1.6 by checksum; only the
   static binary goes into the runtime stage. Measure build time and image size.
4. ✅ **NOTICE** (and the doc site's NOTICE page): HsYAML's license and the pinned source; the driver's own license.
5. ✅ **First run and stance**: run the six sources, read hsyaml's unexplained differences, write
   `internal/stances/hsyaml.yaml`; check whether it shares perlref's and yamlstar's 1,737 refusals.
6. ✅ **Docs**: the maintainers page's source table, the reference page's "five parsers".

## Actions

1. ✅ Prototype the driver in a `haskell` container (`docker run --cpus 4`, the host is unstable under all-core load),
   on a few documents, against `yaml-test yaml2event` for the verdict.
2. ✅ Then trajectory 2 and 3, then a run on the compact corpus (hsyaml alone, merged into the drv6 results).
3. ✅ The stance file. 4. ✅ NOTICE (in 2f4e86b). 5. ✅ Docs: metric `yaml_consensus_parsers`, maintainers page.
6. ✅ The first CI run after a push: v0.0.5 (2026-12-03, run 47081386665), six sources, cold, hsyaml 43 s.

## Achievements

**2026-11-28 -- the stance** (839e6f5) ⭐⭐⭐

- `internal/stances/hsyaml.yaml`: 5 stands, 17 departures. Every difference explained but one: `!!omap [{x: 1},
  {x: 2}]`, accepted against the settled duplicate-after-resolution rule (HsYAML has no ordered map), left counted.
- Verdict: valid 19,519 = 15,732 accepted, 2,545 settled, 8 as declared, 381 after the parse, 852 explained, 0
  unexplained; invalid 8,760 all rejected (the only parser besides go-yaml that accepts no invalid document).
  Values: 2,321 same, 435 explained differences.
- Defects (rejects valid, consensus checked: libfyaml and yaml.v3 mostly accept): indicator counted from 0 (as
  libfyaml and yaml.v3), block scalar's last line at EOF without a break, properties on lines apart (anchor then
  tag, or tag then anchor), directive names starting YAML/TAG, flow "?" glued to a plain scalar, whitespace-only
  block scalar, compact mapping right after an explicit ":", block header at EOF. Positions: no merge, no !!omap, no
  !!timestamp, Double floats, a collection tag on an empty node kept as text, %YAML 1.1 read as 1.2, no JSON form.
- Driver changes during triage: an exception is a refusal by the parser ("exception: ..."), not an error, since the
  report reserves error for runner failures; floats print the closest shortest digits (Haskell's floatToDigits gave
  159612.36157226563 for ...562).

**2026-11-28 -- driver, source, image, first report** (uncommitted) ⭐⭐

- `hsyaml-json` builds in 46 s in `haskell:9.14.1-slim-bookworm` (cabal store cached), 3.4 MB, needs libgmp10.
  Image drv7: 239 MB (drv6 236 MB), build 51 s with the other stages cached. `cabal.project` pins the index at
  2026-11-20.
- The whole compact corpus in one process: 25 s, 18 MB. One driver is enough.
- HsYAML throws on invalid UTF-8 (about 1,460 cases, "UTF-8 input contains invalid first byte", ...) and on an escape
  past U+10FFFF (`Prelude.chr: bad argument`): exceptions, not `Left`. The driver answers `error`: 1,552 cases, all
  invalid documents. A stance departure (defect) to write.
- First numbers, no stance file: valid 19,519: accepted 15,732, settled 2,541, after the parse 381, tagged 146,
  unexplained 714, accepted against the rules 1. Invalid 8,760: rejected 7,212, none accepted, 1,552 errors. Value:
  same 2,320, different 134 + 302 tagged, 71 unexplained without value.
- **Lineage answered.** Of 3,667 valid documents both perlref and yamlstar's parser refuse, hsyaml accepts 2,640
  (1,447 untagged): those refusals belong to Ingy's grammar, not to the spec text, since Ben-Kiki's transcription of
  the same productions accepts them. Of hsyaml's 1,150 parser refusals of valid documents, perlref shares 333.
- Groups to triage (parser refusals of valid documents): "Unexpected ' '" 429 (lone-CR line breaks among them),
  "Parse failure near BeginHandle token" 184 tagged (undefined tag handle), "near Indicator token" 142 tagged,
  "near BeginComment token" 159 (a comment after node properties), "Expected start of line" 69 (properties on lines of
  their own before a key), "Lexical error near ..." about 100.
