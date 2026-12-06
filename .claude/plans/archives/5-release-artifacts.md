> [!NOTE]
> 2026-12-03: archived, complete. One ♥️ item left (action 4), listed in the README's leftovers.
> Last revision: 2026-11-28. Everything is built and committed (`8d02cfe`..`8929d50`), not pushed, and nothing has
> run in CI. What is left: Fred pushes and cuts v0.0.5, then we check the first release carries its assets.
> 2026-11-28: Fred answered the three questions (see Settled), and asked for the job in `bump-release.yml` too. Plan 6
> had rejected that on a wrong premise: the shared `bump-release-monorepo.yml` waits for the release PR (30 min max),
> tags and creates the release in the same run. The daily schedules stay as a fallback.
> 2026-11-27: Fred: releases attach the extended tier for JSON too; `Full()` stays, built on demand, never released.
> 2026-11-26: opened on Fred's request. Trajectory 6 (results file as an asset) moved to plan 6, built in `a2f4524`.

# Stream 5 -- release artifacts

## Summary

Each release attaches six files: a copy of the official suite and our compact and extended (x5) corpora, for YAML and
for JSON. The extended tier becomes code in both languages, where today only YAML has one, as a struct literal in a
plan. A small command writes any tier, so the release job and a reader build the same bytes. The release job uploads
the files with a checksum list, beside the release the shared `go-openapi/ci-workflows` workflow creates.

## Context

What existed when the plan opened (2026-11-26, master `62d0816`). Superseded by the Achievements below.

- **Tiers.** `jsoncorpus.Compact()` (8,000 documents, 24 mutants each, 16 per signature: 3,922 cases, 201 KB) and
  `yamlbuild.Compact()` (3,000, 16, 16: 28,279 cases, 1.6 MB). Both packages also have a `Full()` (no minimizing)
  that nothing calls. YAML's x5 exists only as the literal in plan 3, action 5:
  `Build{Tier: "extended", Seed: 1, Documents: 15000, MutantsEach: 16, PerSignature: 16}`. Measured today on master:
  112,578 cases, 6.8 MB, in 24 s. The file beside the compact one (113,136 cases, listed in `.git/info/exclude`) dates
  from 2026-11-23 and is stale: the grammar fixes since then changed it.
- **JSON x5**, measured today: `Build{Tier: "extended", Seed: 1, Documents: 40000, MutantsEach: 24, PerSignature: 16}`
  writes 11,982 cases, 760 KB, in 8 s. Five times the documents gives three times the cases, because the quota keeps
  at most 16 refused documents per failure signature.
- **Writing a corpus.** Only tests write one: `TestRegenerate -args -yamlbuild.write` for YAML compact, and its JSON
  twin. Nothing writes an extended tier, and no `main` builds corpora.
- **Official suites**, vendored unmodified:
  - `internal/jsontestsuite/testdata`: nst/JSONTestSuite `test_parsing`, revision `1ef36fa` in `SOURCE.md`, MIT, 1.7 MB.
  - `internal/yamltestsuite/testdata`: yaml/yaml-test-suite, 350 cases (`in.yaml`, `in.json`, `error`, ...), MIT,
    5.3 MB. ❌ No `SOURCE.md`: the upstream revision is not recorded anywhere.
- **Release.** `tag-release.yml` runs on `v[0-9]+*` (the root tag only; module tags like `yaml/corpus/v0.0.3` do not
  match) and calls the shared `release.yml` with `is-monorepo: 'true'`. It attaches nothing.
- **Determinism.** Every build is seeded and consults no parser or clock; the compact tiers are regenerated and diffed
  on every test run (`TestTheStoredCorpusIsWhatTheOracleWouldSayNow`). An extended tier has no stored copy to diff.

## Trajectory

1. ✅ 🛠️ **Release job**: `release-assets.yml`, run by `tag-release.yml`, `bump-release.yml` and a daily schedule.
   First run on v0.0.5.
2. ✅ **Extended tier as code**, both languages: `Extended()` beside `Compact()` in `json` and `yamlbuild`.
3. ✅ 🛠️ **A corpus command** that writes `{yaml,json}` x `{compact,extended,full}` to a file or stdout.
4. ✅ **Official suites as artifacts**, unmodified tarballs with their licenses; the YAML copy gains a `SOURCE.md`.
5. ✅ 📚 **Docs**: `read-a-corpus` names the downloads and their stable URLs; `coverage` shows `Extended()`.
6. ✅ **The consensus results file** as an asset: moved to plan 6, built in `a2f4524`.
7. ⛔ Remove `Full()`: Fred kept it (2026-11-27), built on demand and never released.

## Actions

1. ✅ 🏁 v0.0.5 (2026-12-03): `bump-release.yml` ran on to `tag`, `assets` and `consensus`; the release carries all eight
   assets; `sha256sum --check` passes; `releases/latest/download/` links return 200. The four corpora match local builds
   byte for byte. ❌ The tarballs did not: same content, but a local checkout under umask 002 gives 0664 modes. Fixed
   with `tar --mode=go-w` in `release-assets.yml` (local pack then matches the release), `9767a58`.
2. ✅ The `--mode=go-w` fix pushed as `9767a58`.
3. ✅ 📚 `metrics.yaml` (2026-12-03, from the v0.0.5 assets): `yaml_compact_cases` 28,289, `yaml_compact_refused` 8,766,
   `yaml_compact_meanings` 2,868, `json_extended_cases` 11,981, `yaml_extended_cases` 112,588. Pushed as `f26678a`.
4. ♥️ If the release PR's `go-test` ever nears the shared workflow's 30-minute wait, gate the `Extended()` tests
   behind a flag (they add about 64 s; `go-test.yml` passes no `-short`).

## Settled (2026-11-28)

1. Asset names are stable: `releases/latest/download/<name>` always works.
2. The official suites ship as unmodified tarballs only.
3. The local `yaml/corpus/testdata/yaml-extended.jsonl.gz` stays (excluded), rebuilt with the command for go-yaml runs.

## Achievements

1. ✅ 🛠️ Release job ⭐⭐, first run on v0.0.5 (2026-12-03), all eight assets:
   - `release-assets.yml` (`9176af1`): a `pick` job as in `consensus.yml` (on schedule, the latest release runs when it
     lacks `SHA256SUMS` and its tree has `cmd/corpus`, so v0.0.4 is skipped); four corpora, two reproducible tarballs
     (same checksum twice locally), `SHA256SUMS`, `gh release upload --clobber`. `tag-release.yml` calls it.
   - `bump-release.yml` (`932c21a`): a `tag` job reads the latest release's tag after the shared workflow and passes
     it to `release-assets.yml` and `consensus.yml`.
   - actionlint clean. Immutable releases are off on the repository, so uploads to a published release work.
2. ✅ `Extended()` in `json` and `yamlbuild` (`8d02cfe`) ⭐⭐: YAML 112,588 cases, 6.8 MB; JSON 11,981, 760 KB. A test
   per language builds it twice, compares the bytes and caps the size (8 MB, 1 MB); it skips under `-short` (48 s,
   16 s). `Full()` comments no longer claim a release ships it.
3. ✅ `go run ./yaml/yamlgen/cmd/corpus [-lang] [-tier] [-o]` (`cb750f2`) ⭐⭐: writes to a temp file and renames;
   tested against the stored JSON compact corpus.
4. ✅ YAML `SOURCE.md` (`2130079`) ⭐⭐⭐: the copy matches all 1,028 files at the `data` branch tip `6ad3d2c`
   (2022-01-17), one commit after the tag `data-2022-01-17`; `===`, `test.event` and `emit.yaml` are left out.
5. ✅ Docs (`8929d50`) ⭐⭐: `read-a-corpus` lists the six assets with `releases/download/${tag}` and `latest/download`
   links and the checksum step; `coverage` shows `Extended()` and the command.
