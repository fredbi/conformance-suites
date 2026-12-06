> [!NOTE]
> Last revision: 2026-12-06 -- index opened, on go-yaml's model. Plans 1, 5 to 10 and the two design notes of plans 2
> and 4 archived, all complete. Released: v0.0.7 (2026-12-06), go-yaml pinned at v0.0.3 (`ec22113`, 2026-12-05).
> master `c24c5ec`, level with origin.

> 📌 **Next, ranked:** plan 2's §10.2.2 and the 1.1 resolve predicate; plan 3's check against last week's pins; Fred's
> review of the report's parser pages and case viewer (plan 4).

# conformance-suites -- the plans

Ten streams (1 to 10). Seven are archived; three are open. Each has one plan document with a status board at the top:
✅ done, 📝 ahead, 🔍 to measure, ⏸️ parked, ⛔ won't do. Finished plans and superseded design notes live in
[`archives/`](archives/).

| stream | document | where it stands (2026-12-03) |
|---|---|---|
| 1. The documentation site | [`archives/1-doc-site.md`](archives/1-doc-site.md) | 📦 archived 2026-12-03: every section written, maintainers last (`77e0f35`). License, theme and YAML Test Suite view closed by Fred. One leftover below |
| 2. The YAML suite moves in | [`2-yaml-suite-move.md`](2-yaml-suite-move.md) | ⏳ the move is done and released (v0.0.3 to v0.0.5). Open: 7 items carried over from go-yaml's stream 4: §10.2.2, a 1.1 resolve predicate, a rendering expectation, features for shapes, the spec walk, the lookahead audit, signature granularity. Parked: freezing the vocabularies |
| 3. The corpus explores properties | [`3-yaml-property-exploration.md`](3-yaml-property-exploration.md) | ⏳ census and floors done, every go-yaml fix merged, x5 released as `Extended()`. Open: the check against last week's pins, an XL (x10) corpus |
| 4. A consensus runner | [`4-consensus-runner.md`](4-consensus-runner.md) | ⏳ six sources, stance files, round trip, report, CI: done; first CI run on v0.0.5, 31 min cold. Open: Fred's review of the parser pages and the case viewer. Parked: the extended run, a JSON runner, YAMLStar's library |
| 5. Release artifacts | [`archives/5-release-artifacts.md`](archives/5-release-artifacts.md) | 📦 archived 2026-12-03: eight assets on v0.0.5, `corpus` command, `Extended()` in both languages. One leftover below |
| 6. The report on the doc site | [`archives/6-consensus-report-site.md`](archives/6-consensus-report-site.md) | 📦 archived 2026-12-03: `consensus.yml`, the daily schedule, the report under `/consensus/` with six parsers |
| 7. The runner's commands | [`archives/7-consensus-runner-commands.md`](archives/7-consensus-runner-commands.md) | 📦 archived 2026-12-03: `consensus drive`, batch drivers, crash handling; v0.0.5 CI timing recorded |
| 8. The report's size | [`archives/8-consensus-report-size.md`](archives/8-consensus-report-size.md) | 📦 archived 2026-12-03: 142 MB in 17,195 files down to 38 MB in 787, the case viewer |
| 9. HsYAML | [`archives/9-hsyaml-source.md`](archives/9-hsyaml-source.md) | 📦 archived 2026-12-03: the sixth source, GPL driver, NOTICE, first CI run |
| 10. Curated cases | [`archives/10-curated-grammar-cases.md`](archives/10-curated-grammar-cases.md) | 📦 archived 2026-12-03: `curated.json` for both grammars, the `curated.html` report page, released in v0.0.5 |

## Leftovers from archived plans

Small items that did not justify keeping a plan open.

1. 📝 😇 `reference/tags.md` shows two YAML families untitled, `### escape` and `### indentation`. `gentags.go` needs a
   title for each (plan 1, action 13).
2. ♥️ If the release PR's `go-test` ever nears the shared workflow's 30-minute wait, gate the `Extended()` tests
   behind a flag: they add about 64 s (plan 5, action 4).
3. ⏸️ "an explicit key whose own key is explicit" (`yaml/yamlgen/yamlbuild/keys.go`) still states
   `{"map[a:0]": "v"}`: the mapping key written as Go's `fmt` prints it. No parser can match that string (YAMLStar
   gives `{"{\"a\" 0}": "v"}`). Its sibling "two collection keys in one mapping" dropped the same kind of `Means`.
   Parked by Fred on 2026-12-06: keep the `Means` for now.

## How these documents work

Each plan follows the project-planning-conventions skill: Summary, Context, Trajectory, Actions, Achievements. An open
plan also carries a **status board** under its title, dated, which lists what is done and what is ahead. Update the
board and this table together.

A plan is archived when nothing is ahead in it. Its open leftovers move to the list above, or to another plan, with
a note saying where.

## Archives

- The streams above marked 📦.
- [`archives/2-yaml-suite-move-triage.md`](archives/2-yaml-suite-move-triage.md): where each go-yaml test went,
  the proposal behind plan 2, action 5.
- [`archives/4-consensus-runner-design.md`](archives/4-consensus-runner-design.md): the runner's first design,
  before plan 7 replaced its process model.
- [`archives/4-consensus-stance-file.md`](archives/4-consensus-stance-file.md): the stance file design, built in
  `cbda638` (v0.0.3).
