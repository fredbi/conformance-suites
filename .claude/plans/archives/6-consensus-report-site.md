> [!NOTE]
> 2026-12-03: archived, complete. The first CI run on v0.0.5 published the six-parser report.
> Last revision: 2026-11-28, statuses reviewed (see the status board). Earlier: 2026-11-26. Opened on Fred's request: publish the consensus report verbatim on the doc site.
> Takes over plan 4's trajectory 6 (CI publishes the report) and plan 5's trajectory 6 (results as a release asset).
> Fred answered the three questions the same day (see Settled). Trajectories 1, 2 and 5 committed (`4804532`, `d995baa`)
> and the workflows (`a2f4524`), all in v0.0.4. ✅ The consensus job that did not run for v0.0.4 (trajectory 3) now
> runs from a daily schedule (`38e179f`). 2026-11-28: `-home` committed (`ceecb9b`).

# Stream 6 -- the consensus report on the doc site

## Status board (2026-11-28)

- ✅ Done: `consensus-report.sh` renders into the site (`d995baa`); the `reference/consensus` page; `consensus.yml`
  builds and publishes the image, runs the corpus, attaches the results to the release (`a2f4524`); a daily schedule
  fills a release cut by `bump-release.yml` (`38e179f`); `update-doc.yml` renders the report from the latest release;
  `-home` links each report page back to the reference page (`ceecb9b`); the go-yaml pin (`4804532`).
- ✅ Pending, done 2026-12-03: the v0.0.5 release ran `consensus.yml` (run 47081386665) and `update-doc.yml`; the live
  report shows the six parsers.
- ⛔ Won't do: option (b) and (c) of action 2 (a job in `bump-release.yml`, a token change in the shared workflows);
  a manual run on v0.0.3 (it would score an old corpus with today's stance files).

## Summary

The doc site at https://go-openapi.github.io/conformance-suites/ serves the HTML report that `consensus report` writes,
unchanged, under `/consensus/`. Running five parsers over the corpus is slow and needs the consensus image; rendering
the report from a results file is pure Go and takes seconds. So the plan splits the two: one workflow runs the image
and keeps the results file, and `update-doc.yml` renders the report from that file into Hugo's `static/` before Hugo
builds. A hand-written page introduces the report and links to it.

## Context

What exists (2026-11-26, master `62d0816`):

- **The report** (`report-62d`, from `results-62d.jsonl`): 17,198 files, 169 MB. Case pages are 16,668 files and
  132 MB; `feature/` 25 MB, `reason/` 5.2 MB, `tag/` 3.9 MB, `source/` 3.1 MB. The templates link relatively, so the
  report works under any path.
- **The results file**: 39 MB as JSON Lines, 4.1 MB gzipped. `consensus report` reads it with the stance files only;
  it needs no parser installed.
- **A run**: 28,279 cases x 5 sources took 10m50s with `-j 16` on 2026-11-24. A GitHub runner has 4 CPUs, so expect
  about 45 minutes cold. `-cache` keys answers by `<source>@<version>`, so a warm cache reruns only the sources whose
  version changed (usually go-yaml alone).
- **The image** (`yaml/consensus/docker/Dockerfile`, 235 MB) pins every parser. go-yaml is pinned at `e9e562bb`, which
  predates the reworded messages: against that pin, 26 cases fall unexplained until it moves. go-yaml's fix for the lone
  `?` (`1aed2457`) is on its local master only, not pushed.
- **`update-doc.yml`** sparse-checks out `hack/` and `docs/` only, has no Go step, and runs Hugo `v0.153.3` with
  `--source hack/doc-site/hugo`. GitHub Pages accepts a site up to 1 GB.
- **`integration-test.yml`** installs perlref and libfyaml on the runner and tests the adapters. It does not build the
  image.

## Trajectory

1. ✅ 🛠️ **Local first.** A script renders the report from a results file into `hack/doc-site/hugo/static/consensus/`
   (gitignored), so a local Hugo build shows it. No CI yet.
2. ✅ 📚 **The introduction page** (approved by Fred), `reference/consensus.md`: what the report scores, the five sources and their
   versions, the corpus revision, how to read the summary, tag and feature pages, and a link to `/consensus/`. A menu
   shortcut beside "GitHub".
3. ✅ 🛠️ **The results workflow** -- first run by hand for v0.0.4 (25 minutes, every step green). v0.0.4 was cut with `bump-release.yml`, whose tag push
   triggers no other workflow, so neither `tag-release.yml` nor its `consensus` job ran. The release has no assets.
   Fix in Actions 1 and 2. Original description:, `consensus.yml`: builds the image, publishes it to `ghcr.io` as a repository package, runs it on the compact corpus with the cache kept
   by `actions/cache`, and attaches `consensus-results.jsonl.gz` to the release.
4. ✅ 🛠️ **`update-doc.yml` renders the report**: checks out `yaml/` too, sets up Go, downloads the results file of the
   latest release, runs `consensus report`, then Hugo. With no results file, the build goes on and the page says the
   report is not published yet.
5. ✅ **go-yaml pin** (`1aed2457`, 2026-11-26): bump the Dockerfile and `yaml/calibrate` pin once go-yaml pushes its master, so the first
   published report scores the reworded messages and the `?` fix (plan 22, item 7.11 closes).
6. ✅ 🎨 **A way back**: an optional `-home URL` flag on `consensus report` adds a link to the doc site in the report's
   header.

## Actions

1. ✅ **Fill v0.0.4 by hand** -- run `45903110815`, 25 minutes, asset 3.9 MB; the doc rebuild it started published the report: `gh workflow run consensus.yml -f tag=v0.0.4` (Fred's call: it pushes the image to
   ghcr.io and uploads to the release). This is the first real test of `consensus.yml` and `update-doc.yml`; expect
   about 45 minutes with a cold cache. Then check the ghcr.io package visibility.
2. ✅ 🛠️ **A trigger that survives `bump-release.yml`** -- Fred chose (a). Committed in `38e179f`: `schedule`
   `17 4 * * *`, a `pick` job (a given tag always runs; on schedule the latest release runs only without the asset;
   dry-run against the repo picks `v0.0.4`), `concurrency: consensus`. A tag pushed by a workflow's `GITHUB_TOKEN` starts no other
   workflow; only `workflow_dispatch`, `repository_dispatch` and `schedule` always fire. Options:
   - (a) ♥️ a `schedule` in `consensus.yml` (daily): find the latest release, and run only when it lacks
     `consensus-results.jsonl.gz`. Self-healing, no change to the shared workflows, at most a day late.
   - (b) a job in `bump-release.yml` after the shared workflow. ❌ 2026-11-28: the premise below is wrong. The shared
     workflow's `wait-for-merge` job waits for the PR, then tags and creates the release in the same run. Built in plan 5.
     Old text: But the monorepo flow opens a release PR and the tag
     comes later (`v0.0.4` was tagged by `bot-go-openapi[bot]` on the prepare commit), so there is no tag to pass yet.
   - (c) in `go-openapi/ci-workflows`: push the tag with the bot app's token, so `push: tags` fires. Touches every
     go-openapi repo.
   I lean towards (a). `tag-release.yml`'s `consensus` job stays, for a tag pushed by hand.

3. ✅ 🎨 `-home URL` on `consensus report`, a link back to the doc site (trajectory 6). 2026-11-28, `ceecb9b`: a
   "Documentation" link first in every page's nav; `consensus-report.sh` takes it as a second argument;
   `update-doc.yml` passes Hugo's `baseURL` + `reference/consensus/`.

### Done

1. ✅ `hack/doc-site/consensus-report.sh` (`d995baa`): renders into `hack/doc-site/hugo/consensus/`, mounted on
   `static/consensus`; writes `hugo/data/consensus.json`.
2. ✅ `reference/consensus.md`, shortcode `consensus`, menu shortcut, maintainers section (`d995baa`).
3. ✅ `consensus.yml` and the `consensus` job in `tag-release.yml` (`a2f4524`): see Achievements for what changed from
   the first sketch (reusable workflow, `tag` input, ghcr.io push, `gh workflow run update-doc.yml`, 90 minutes).
4. ✅ `update-doc.yml` (`a2f4524`): full checkout, `setup-go`, download from the latest release, notice without one.
5. ✅ The pin bump (`4804532`): `goyaml-json` and `yaml/calibrate` at `v0.0.0-20261126182158-1aed24577d00`.

## Settled

Fred, 2026-11-26:

1. **Results come from a release asset.** CI also builds the image and publishes it on `ghcr.io` as a repository
   package (Fred wrote "gcr.io"; read as GitHub's registry). No report until a release carries one is acceptable:
   once the corpus stabilizes, one refresh per release is enough.
2. **go-yaml is the Dockerfile pin**, bumped by hand.
3. **`reference/consensus`** is the place.
4. **The report keeps its own style.** Hugo copies it as static files; the relearn layout would make the wide tables
   hard to read.

## Achievements

**2026-11-26 -- the report is live** at https://go-openapi.github.io/conformance-suites/consensus/ ⭐⭐

- `consensus.yml` by hand on v0.0.4: image built, `check`, pushed to ghcr.io, corpus run, asset attached, doc
  rebuild started; 22:11 to 22:35 UTC. `update-doc.yml` (dispatch): report rendered, 31 pages, 17,196 static files.
- The live page shows tier compact, 28,279 cases, and go-yaml `v0.0.0-20261126182158-1aed24577d00`.

**2026-11-26 -- released in v0.0.4** (cut with `bump-release.yml`); the consensus job did not run, the release has
no assets (Actions 1 and 2).

**2026-11-26 -- local rendering and the page** (trajectories 1 and 2), `d995baa`

- `hack/doc-site/consensus-report.sh`: gunzips, runs `consensus report` into `hack/doc-site/hugo/consensus/`, writes
  the header without the vocabulary to `hugo/data/consensus.json`. Both gitignored. 7 s on `results-62d`.
- `hugo.yaml`: mounts `consensus` on `static/consensus` and `data` on `data`; missing sources are ignored, so a build
  without a report works (30 pages). With it: 31 pages, 17,199 static files, 2.1 s, no warnings, 173 MB; the copy is
  byte-identical to the report. Shortcut "Consensus report" (weight 5) points at the page.
- Shortcode `consensus`: corpus facts and the parser table from the data file, a link to `consensus/index.html`, or a
  notice when there is no data file.
- `reference/consensus.md`, after Fred's review: one paragraph announcing the content, then the shortcode (one corpus
  line: tier, cases, grammar; the parser table). How it is produced moved to `project/maintainers.md`, section
  "The consensus report". Approved 2026-11-26.

**2026-11-26 -- go-yaml pin bumped to `1aed2457`** (trajectory 5), `4804532`

- Image rebuilt from the working tree, compact corpus rerun (cache: only go-yaml ran). go-yaml: 0 unexplained
  rejections, 0 unexplained acceptances (was 1, `{?}`), 0 unexplained values. `{?}` moved to rejected-invalid.
  Plan 22 item 7.11 in go-yaml can close. `yaml/calibrate` tests pass.

**2026-11-26 -- the workflows** (trajectories 3 and 4), `a2f4524`, actionlint clean, not run yet

- `consensus.yml`: `workflow_call` and `workflow_dispatch`, input `tag`. Checks out the tag, builds the image with the
  `org.opencontainers.image.source` label, `check`, pushes `ghcr.io/go-openapi/conformance-suites/consensus:<tag>` and
  `:latest` with `docker login` (no third-party action), restores `.consensus-cache` (`actions/cache` v6.1.0, key per
  run, restore by prefix), runs the compact corpus, `gh release upload --clobber`, then `gh workflow run
  update-doc.yml`. Timeout 90 minutes.
- `tag-release.yml`: job `consensus`, `needs: gh-release`, calls it with `github.ref_name`.
- `update-doc.yml`: `workflow_dispatch`; full checkout; `setup-go`; `gh release download` of the latest release,
  else a notice and no report (checked against the repo today: v0.0.3 has no asset, the fallback runs); fires on
  `yaml/consensus/cmd/consensus/**` too, since templates and stances change the report.
- `.dockerignore`: the rendered report and its data file (173 MB) stay out of the image context.
- ❌ A manual run on v0.0.3 would score v0.0.3's corpus and go-yaml pin, then classify them with master's stance files.
  The stances have moved since (reworded go-yaml messages, lone `?`), so cases would show unexplained. The first
  published report should come with v0.0.4, after the pin bump.
