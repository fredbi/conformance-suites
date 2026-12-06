> [!NOTE]
> 2026-12-03: archived, complete.
> Last revision: 2026-11-28. Opened on Fred's request: the report's size, before a sixth YAML parser and a JSON report.
> Fred chose all four remedies the same day; the case viewer is to be shared with the JSON report.
> 2026-11-28: all four built and committed (d6dca4c, d197db6, fdf369a). 142 MB in 17,195 files -> 38 MB in 787 files.

# Stream 8 -- a smaller consensus report

## Status board (2026-11-28)

- ✅ Done: one stylesheet (`d6dca4c`); the case viewer with its shards, statuses and facts listed once in
  `cases/meta.js` (`d197db6`); lists capped at 100 per tag or feature and 500 elsewhere, said at the top (`fdf369a`).
  142 MB in 17,195 files became 38 MB in 787.
- ⏸️ Parked: sharing `viewer.js` with a JSON consensus report, once one exists; it knows nothing of YAML already.
- ⛔ Won't do: left alignment by default and a shorter footer: once case pages were gone, they would save under 2 MB.

## Summary

The compact YAML report is 142 MB in 17,195 files (169 MB on disk), 8.4 MB as a tar.gz. Case pages are 106 MB, but the
case content (document and values) is only 6 MB: an inline stylesheet repeated on each page is 39.5 MB, markup
(`class="name"` alone is 10 MB) most of the rest. A sixth parser adds about 0.5 KB per case page and more case pages.
Goal: same information, a fraction of the bytes and files, with a case viewer the JSON report can reuse.

## Context

Measured 2026-11-28 on the drv6 results (28,279 cases, 5 sources):

| pages | files | size | average |
|---|---|---|---|
| case | 16,668 | 105.7 MB | 6.5 KB |
| feature lists | 206 | 23.6 MB | 117 KB |
| reason lists | 207 | 4.7 MB | 23 KB |
| tag lists | 104 | 3.6 MB | 36 KB |
| parser pages | 5 | 3.0 MB | 621 KB |
| summary, grids, round trip | 5 | 0.6 MB | |

A case page has a page when some parser differs from the corpus or from another parser (`judged.notable`): 59% of
cases today, up to all of them as parsers are added. Lists already stop at 500 cases (`capped`), with a note at the
bottom.

## Trajectory

1. ✅ **One stylesheet** (Fred: must have): `style.css` at the report's root, linked from every page.
2. ✅ **Leaner markup**, applied where the bytes were once case pages became data: statuses and repeated facts
   listed once in `cases/meta.js` and named by index; no raw verdict beside its status, only the stage that refused.
   ⛔ Left alignment by default: `class="name"` is 0.4 MB of the remaining 15.7 MB of HTML. ⛔ Footer: 1.6 MB was
   mostly case pages.
3. ✅ **Tighter list caps**: feature and tag lists stop at 100 cases; every capped list says so at the top ("the first
   100 of N"), parser pages included (500).
4. ✅ **One case viewer** instead of a page per case:
   - `case.html` and `viewer.js` at the root; `cases/<xx>.js`, one shard per first two hex digits of the case's short
     id, each holding the cases whose id starts with them;
   - links become `case.html#<short>`;
   - an entry holds a view, not the raw answer: name, subtitle, document, facts, answer groups, and one row of cells
     per parser (a status, a text, a muted remark, folded details). The viewer knows nothing of YAML, so the JSON
     report can use it as it is (`viewer.go`, `templates/viewer.js`);
   - shards are scripts (`consensusViewer.shard({...})`), not `.json` fetched: a report opened from disk (`file://`) still works,
     where `fetch` is refused;
   - the viewer builds DOM nodes with `textContent`, never `innerHTML`, since documents hold arbitrary text;
   - without JavaScript, `case.html` says the case pages need it.

## Actions

1. ✅ Built 1, 4, 3, 2 in that order.
2. ✅ Measure after each step on the drv6 results; compare the rendered case content with today's pages on a sample.
3. ✅ `consensus-runners.md` describes the layout, the viewer and the caps.

## Achievements

**2026-11-28 -- all four** (d6dca4c stylesheet, d197db6 viewer and leaner data, fdf369a caps), drv6 results:

| step | size | files | note |
|---|---|---|---|
| before | 142 MB | 17,195 | 169 MB on disk, 8.4 MB tar.gz |
| 1 stylesheet | 103 MB | 17,196 | |
| 4 case viewer | 64 MB | 787 | cases 30 MB in 256 shards |
| 3 caps (100 per tag or feature) | 46 MB | 787 | feature lists 24 -> 6.5 MB, tag lists 3.6 -> 1.6 MB |
| 2 interned statuses and facts | 38 MB | 787 | cases 22 MB, meta.js 10 KB, largest shard 124 KB; 40 MB on disk, 4.4 MB tar.gz |

- The viewer's text equals the old case pages on 42 cases (40 random, one with round-trip details, one with tag
  links), once the raw verdict is set aside. Rendered in headless Chromium from `file://`.
- Interning the features line grew meta.js to 875 KB (a case's features are nearly always its own combination): it
  stays inline.
- ⭐⭐ Left: 15.7 MB of HTML lists (feature 6.5, reason 4.3, parser 3.1, tag 1.6), 22 MB of case data.
