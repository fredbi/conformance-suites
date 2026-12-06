> [!NOTE]
> 2026-12-03: status board added; the explicit-key merge defects checked against go-yaml v0.0.1 and closed.
> 2026-11-27: statuses re-checked. Trajectories 1, 2 and 4 done; 3 (check against last week's pins) still open.
> Every go-yaml fix listed here is on go-yaml's origin/master (rebased hashes noted below). Action 7 done (`8d65018`).
> 2026-11-27: action 7 added: `HoldsACollectionKey` misses alias and empty collection keys.
> Last revision: 2026-11-26. Calibrate pin done. Action 6 added (Fred): an XL corpus (x10) to rechallenge go-yaml.
> Opened 2026-11-24. Opened when Fred noticed that most of go-yaml's tag bugs of the past week (!!omap,
> !!merge, !!timestamp) came from outside the suite.

# Stream 3 -- the YAML corpus explores properties and the 1.1 types

## Status board (2026-12-03)

- ✅ **Done**
  - the placement census and its floors, all 22 placements drawn (trajectories 1, 2);
  - go-yaml re-ran its tests on the new corpora; every fix found is on go-yaml's master (trajectory 4, action 5);
  - the extended tier (x5), now `yamlbuild.Extended()` and a release asset (archived plan 5);
  - `HoldsACollectionKey` and `WritesACollectionKey` (action 7, `8d65018`);
  - the explicit-key merge defects: go-yaml v0.0.1 merges `? !!merge <<`, `? &k !!merge <<` and
    `? &k !<tag:yaml.org,2002:merge> <<` (checked 2026-12-03). An untagged `<<` merges in no form, implicit keys
    included: go-yaml's default, a position.
- 📝 **Ahead**
  1. Check against last week's pins (trajectory 3): for each of the ~20 fixes, find a case of the same combination
     in the corpus.
  2. An XL corpus (x10) to rechallenge go-yaml (action 6): first pick the variant by counting new signatures; check
     it draws a block scalar whose first line is `---` or `...` (go-yaml defect 219).

## Summary

go-yaml fixed about 80 defects between 2026-11-16 and 2026-11-23. About 20 involve a property (tag, anchor) or an
alias on a merge key, an `!!omap`, or a typed scalar, read by one of the three decode paths (walk, tree, `ToJSON`).
The compact YAML corpus holds almost none of those combinations, and none with a meaning. The generator cannot draw
them, and the census cannot see the gap. This stream makes the generator draw them, measures what it draws, and checks
the corpus against last week's fixes.

## Context

**Measured on the compact corpus** (21,579 cases, 3,228 drawn valid documents), 2026-11-23:

| construct | drawn | by hand | with a meaning | go-yaml fixes, week of 2026-11-16 |
|---|---|---|---|---|
| `!!merge` tag | 0 | 0 | 0 | |
| tag on a `<<` key | 1 | 0 | 0 | `da495525` |
| tagged `<<` value | 0 | 0 | 0 | `3c89f48a`, `ffd93027` |
| anchored `<<` value | 0 | 0 | 0 | `ffd93027` |
| aliased `<<` value | 1 | 4 | 0 | `ffd93027` |
| `!!omap` | 1 | 10 | 0 | `7edba756`, `1b0c8f52` |
| `!!omap` holding `<<` | 0 | 0 | 0 | `7b253c22`, `a5a4cc89`, `1b0c8f52` |
| `!!omap` with an alias | 0 | 1 | 0 | `7edba756`, `7b253c22` |
| `!!timestamp` | 20 | 2 | 12 | `b7c254c0`, `0f8e39f9` |
| local tag, for comparison | 212 | 10 | 170 | |

Probe: a regex per construct over each case's bytes (scratch `tagprobe.py`). Crude, but the zeros are zeros.

**Why the generator cannot draw them** (`yaml/yamlgen/value.go`):

1. `Values()` runs `withTags` before `withAliases`, and `withAliases` is where `<<` entries and their values are made.
   No property can land on a merge key or a merge value. The order is deliberate -- an `Alias` holds its value, so a
   tag added after aliasing would desynchronize it -- and the fix has to keep that invariant.
2. Keys are never tagged. `tagger.walk` holds the draw "until the parser reads them", citing
   `TestDefectATaggedKeyIsMishandled` and `TestDefectATagOnAKeyEmptiesAStructField`. Both are now `TestFixed*` pins in
   go-yaml's `fixed_test.go`: the gate is stale.
3. `!!omap` is offered only when a drawn sequence happens to hold single-pair mappings, then 1 time in 8, among 5
   candidate tags. Nothing builds an `!!omap` on purpose, so an `!!omap` holding a `<<` or an alias never appears.

**Why the census cannot see it.** `TestTheGeneratedCorpusIsWiderThanTheSuite` asks for what the YAML Test Suite holds.
`!!merge`, `!!omap`, `!!pairs`, `!!set`, `!!timestamp` and `!!binary` are YAML 1.1 types (yaml.org/type), outside the
1.2 core schema, and the 1.2 suite barely uses them. "Wider than the suite" is no bar for them.

## Trajectory

1. ✅ **A property census with its own targets** -- not the YAML Test Suite. `yamlgen.Placements()` and
   `TestEveryPlacementIsDrawnWithAMeaning`, 2026-11-23 (see Achievements).
   - A list of combinations: property kind (tag by family, anchor, alias) x node role (key, value, merge key, merge
     value, `!!omap` / `!!pairs` / `!!set` entry, alias target) x context (block, flow).
   - Each with a floor of drawn documents *with a meaning*. A test reports the counts and fails below a floor.
   - The same combinations join `Constructs`, so `Build` keeps a document bringing a new one.
2. ✅ **The generator draws them** -- `776ae1f`, `384e13a`, 2026-11-23: all 22 placements over the floor of 50
   1. A property pass after `withAliases` for the nodes it creates: tag and anchor on merge values, `!!merge` on `<<`.
      The meaning must follow: `Decoded()` of a tagged or anchored merge value is the merged mapping.
   2. Turn on tagged keys (the stale gate), and re-measure go-yaml against them.
   3. Build `!!omap`, `!!pairs` and `!!set` on purpose, at a set weight, with `<<` and aliases inside entries and
      aliases to the whole collection.
   4. `!!timestamp`: the forms the yaml.org expression accepts (date only, `T`/`t`/space separator, fraction,
      `Z`/offset, single-digit hour), tagged and plain.
3. 📝 **Check against last week** (not done as of 2026-11-27): for each of the ~20 property fixes, take the document of its go-yaml pin and check
   the regenerated corpus holds a case of the same combination. A fix with no matching case names a missing target.
4. ✅ **go-yaml re-runs** its scoring tests on the new corpus; a new failure is a new defect, filed there. Done on
   go-yaml branches `fix/corpus-48`, `fix/extended-corpus` and `fix/x5-followups`, all merged and pushed.

## Actions

1. ✅ **Trajectory approved** -- Fred, 2026-11-23:
   - Floor: at least 50 drawn documents with a meaning, per combination.
   - The compact YAML corpus may grow x2 to x3 (21,579 cases today); x10 is too much.
   - Step 3: read go-yaml's pins once, by hand; no list kept here.

5. ✅ **Extended corpus (x5)** (every go-yaml fix below merged and pushed by 2026-11-27; the local file is stale since
   the grammar fixes of 2026-11-26, and plan 5 turns the tier into code) -- Fred, 2026-11-23: release artifacts only; for now beside the compact one, not committed
   (`yaml/corpus/testdata/yaml-extended.jsonl.gz`, listed in `.git/info/exclude`). Build: `yamlbuild.Build{Tier:
   "extended", Seed: 1, Documents: 15000, MutantsEach: 16, PerSignature: 16}` -- 113,136 cases, 79,201 well-formed,
   14,226 with a meaning, 6.8 MB, 24 s. go-yaml master `705ace64` against it: testintegration green, root 12 tests fail,
   7 candidate defects: ast verbatim (seed/70584, ":" shares a line), replace (114 no longer parse), insert (2), indent
   renderings (5-8 per indent), codec empty `? !!float` key "0.0" vs "" (+ ToJSON), walk vs stream on `!!omap` big
   ints (maybe the comparator), parser `Reset` state. Golden seed aggregates drift (not a defect).

   - ✅ (merged, pushed) 2026-11-23, go-yaml branch `fix/extended-corpus` (worktree `.worktrees/fix/extended-corpus`, from master `c4e4fd63`),
     6 commits, each green on the compact corpus (root, testintegration, lint): `918d4ec5` tab before a key's
     properties; `fc9fc59c` local/verbatim tag before ':' (verbatim seed/70584, `TestDefectAPropertiedEmptyKey...`
     split); `2ea78eed` anchor + tag on an empty key (defect pin retired -> `TestFixedAnAnchorAndATag...`);
     `d117609c` "!!" tag ahead of an anchor on a key (insert 2 seeds); `db1d8bb1` block scalar last line at EOS
     (tab, leading empty lines); `c8ee9b38` '-' before a blank in a flow collection ("[- a]" was [[a]]).
   - ✅ Replace (114): NOT fixed by the other session's `6046ef22` (that one is the transform's ','). Own fix
     `a545f783`: writeComma skipped the ',' after a replaced pair in a flow sequence ("[a: 1, b: 2]" -> "[a: X b: 2]").
   - ✅ 2026-11-24 merged: branch rebased on master `6046ef22`, master fast-forwarded to `a545f783` (15 commits, not
     pushed). x5 after merge: only TestTheRendererWritesWhatItWroteBefore fails (golden aggregates of the compact
     corpus, not a defect).
   - ✅ 2026-11-24, same branch, 6 more (13 in all), each green on compact + pin failing without the fix:
     `884b6fbf` "%YAML #1.1" / "%TAG #x" accepted under WithComments (name matched via String() incl. the comment;
     seed/94678); `3e27aec1` plain scalar continued by a '-' was scanned as a header-less folded block (raw folded
     mode removed; ": " below it now a multi-line key error; 5 seeds leave, counts 16620->16615, 3564->3561, walk
     digest re-baselined for one suite span 37->36); `5e93ccb9` ':' after "[*m]" taken into the alias name (indent
     family B); `45824713` empty `? !!float`/`!!int`/`!!bool`/`!!timestamp` key named by the tag's default (seed
     53903); `efc85678` test-only: TestWalkMatchesTheStream compared *big.Int by address; `14596c16` walk Leave read a
     recycled token for a long flow collection or a tag (holdRun in parseFlowMap/parseFlowSequence/parseTag; Reset
     seeds 64174, 62544).
   - ✅ 2026-11-24 branch `fix/x5-followups` (from master `a545f783`; merged and pushed since): `0a4a9742` a token cut at a CR LF
     ends before the '\r' (was "a\r\n" -> "a\r"); `be976b53` the render golden names its seed set, and compares the
     seed aggregates only on it (x5 now green on the Test Suite lines).
   - ✅ calibrate `TestEmitParses`: go-yaml pushed, `yaml/calibrate` and `goyaml-json` pinned to `e9e562bb` (`9ba56f6`,
     2026-11-26). The `569e0d675ee1` pin rejected an explicit merge key `? !!merge <<`, so the test failed on some seeds.
   - ✅ `b9a75706` block mapping token (Fred 2026-11-24: option C, document it): MappingNode.Start and Visitor.Leave
     say a walk enters on the first key (or '?') and leaves on the ':'; pinned by
     TestAWalkLeavesABlockMappingOnItsFirstColon. Option B (key as the tree's token) left for later if wanted.
     Also: a tag at a line's end takes the break into its extent ("!t\n", "!t\r").
   - ✅ `ba5e648f` tag-led key after an empty nested value ("a:\n b:\n!!null : 1" was "tag is not allowed"), found
     by rapid `TestPresentationInvariance` 2026-11-24; golden re-recorded for one seed (now parses, decoder
     rejects its duplicate key as v3 does).
   - ✅ `98396c85` empty node under "!" or a local/verbatim tag decodes as "" (Fred 2026-11-24: "!" forces !!str by
     kind, a specific tag skips resolution); incl. yaml-test-suite syntax-character-edge-cases/02 ("!" -> "").
     Duplicate `{!a : x, "": y}` is now legit (same type, Fred).
   - ⚠️ `git stash` is shared by all go-yaml worktrees: a parallel session's stash and mine crossed (recovered, their
     change is in `0125bcd2`). Use patch files, never stash.

6. 📝 🏁 **XL corpus (x10) to rechallenge go-yaml** -- Fred, 2026-11-26. The generator's tail: shapes and mutants
   that compact and extended draw rarely or never. Local only, like the x5 was at first; not a release tier (releases
   carry compact and extended, plan 5).
   - Build: `Build{Tier: "xl", Seed: 1, Documents: 30000, MutantsEach: 16, PerSignature: 16}`. Estimate from x5
     (4x the compact cases for 5x the documents): about 200,000 cases, 12 MB, 50 s. Measure before relying on it.
   - What "tail" means, to settle first: x10 documents with the same quota adds valid documents, but refused ones stay
     capped at 16 per signature. To reach rare signatures, raise `PerSignature` too, or try a second seed. 🔍 Pick by
     counting new signatures per variant before running go-yaml.
   - go-yaml runs its scoring tests (testintegration, root) on it, as for the x5 on 2026-11-23 (7 candidate defects).
     New failures go to go-yaml's plan 22; this repo keeps only the counts.
   - Optional, after plan 4 action 0: the consensus run on it, if the extended run's report stays readable.
   - Check whether it draws a block scalar whose first line is `---` or `...` (go-yaml defect 219). If not, add a
     `shape/reach` case for it: the builder's byte mutations rarely write three dashes at a line start, and the
     corpus does not use `yamlgen.Mutate`, which found it.

7. ✅ (Fred, 2026-11-27: option (a); `8d65018`: `WritesACollectionKey` keeps the emitter meaning and feeds
   `WritesAnExplicitKey`; `HoldsACollectionKey` looks through aliases and takes empty collections; pinned by
   `TestACollectionKeyIsFoundBehindAnAliasOrEmpty`) **`HoldsACollectionKey` misses two collection keys** (found 2026-11-27 while writing the rapid examples for
   the doc site's getting-started page). Its doc says it reports "whether a mapping's key is a collection anywhere in
   v", but it tests the key with `isCollection` (`yaml/yamlgen/emit.go:630`), which answers an emitter question: does
   the key write as a block collection? So it returns false for:
   - an alias to a collection, written `*a` on one line (`isCollection` returns false for an `Alias` on purpose);
   - an empty `{}` or `[]` key, written in flow on one line.

   A parser that refuses collection keys (go-yaml, decoding into `any`) refuses both, so a property that skips on
   `HoldsACollectionKey` fails on them. The example on the page no longer uses it: it skips when both styles refuse.
   `WritesAnExplicitKey` (`divergence.go:316`) relies on the emitter meaning, so changing the predicate would change
   which documents count as writing a `?`. 🔍 Choose one:
   - (a) ♥️ keep the behaviour, rename it after what it tests (for example `WritesACollectionKey`) and fix its doc;
     add a separate `HoldsACollectionKey` that also looks through aliases and empty collections;
   - (b) keep the name and correct the doc only.

## Achievements

**2026-11-27 -- go-yaml has every fix of this stream on origin/master**

- The branches `fix/corpus-48`, `fix/extended-corpus` and `fix/x5-followups` are merged and pushed. An autosquash
  rebase changed some hashes: `14596c16` is `67cb34ea`, `b14c63d4` is `403777f2`, `4ae7e171` is `b80bd6b3`.
- go-yaml master requires the v0.0.4 modules (`fd6a49c2`), so it scores the 28,279-case compact corpus.

**2026-11-27 -- a rapid property finds a go-yaml defect the compact corpus misses** ⭐

- `TestNoMutantIsAccepted`, written for the doc site's page `getting-started/fuzz-and-properties.md` (`b0a7b4e`),
  failed after 3,596 draws on mutation `a-document-marker-inside`: go-yaml read `"|\n---\n"` as `"---\n"`.
  go-yaml filed it as stream 2 defect 219 and fixed it in `73e941ad` (`scanMultiLineHeader` skipped the marker check
  on the header's line break), merged and pushed to go-yaml's master the same day.
- The compact corpus holds no block scalar whose first line is `---` or `...`. Action 6 (XL) may draw one; if not, a
  shape for it is worth adding (action 6).

**2026-11-23 -- the defects the new corpus copy reaches, branch `fix/corpus-48`** (go-yaml worktree, not merged) ⭐⭐

Each commit is checked on the old corpus copy (root, probe, lint clean); the new copy stays uncommitted in the worktree.

- `4ae7e171` reject "!!merge" on anything but "<<" (Fred's ruling). `bcb1ff49` anchored tagged flow key alone keeps its tag (B).
- `78511d4a` tagged key its tag cannot read: refused into a struct and a map, walk and tree (A).
- `7be1dff1` ToJSON refuses a repeat inside a merged mapping read whole (C). `b6fbcdbd` ToJSON writes "a: !!omap" as null.
- `d0eb4255` sequence entry after a blank line hangs by the marker width (indents 1, 3, 4, 8).
- `65400868` plain "?" key ending in ':' is quoted ("{? a:: 1}").
- `bffec208` the walk hands "? !!merge <<" over as its "?" (yamlpath walk vs tree).
- `0c91c5d7` scanner: "}" or "]" ends a plain scalar in any flow collection ("[b}]" was ["b}"]; v3 refuses).
- `1adee0cb` "!!se q: 1" / "!!map q: 1" tag the key, not the mapping (v3, spec). Fixed the insertion that broke.
- `d46eb9a1` comment on a "?" line over a commented key kept (D).
- `c681917a` comment below an empty block scalar stays off its header; `0ef519c5` its removal takes the line.
- ⚠️ **Left for Fred**, with the new copy in place, `ast` only:
  1. E -- `TestTheVerbatimDescentFollowsTheDocument`: 80 documents read backwards, ceiling 32 (2 suite, 78 seeds).
     Shapes: an anchor or tag on an explicit key's node ("? &a", "? ! '? a'", "? !<!foo> bas"), an anchored flow
     key alone ("{&a1 ''}", 17), "- *m1" (3), "? []: x" (2). The two recorded shapes, drawn far more now that keys
     take tags. Raise with an accounting by shape, or fix the descent for properties on keys.
  2. `TestInsertingIntoTheCorpus`: unreadable 0 everywhere; disturbed 88 / 260 / 455 of 3,565 (recorded
     64 / 81 / 192 of 1,812). Back and middle ratios rose (10.6% -> 12.8%, 4.5% -> 7.3%): needs reading.
  3. The render golden's seed aggregates: re-record with the corpus commit.
- Then cherry-pick `c00b34b1` (copy, complaints, stateLedger -- the ledger counts moved in `0c91c5d7`, so re-measure).
- ✅ E done: `b14c63d4` (one walk defect, not two tree shapes; ceiling -> `require.Zero`).
- ✅ Insertion, checked against perlref and libfyaml over 10,695 insertions: `50a09ae3` own line break, `69154819`
  "- a: 1" front insert, `fc089950` after a block scalar's trailing lines. conformance-suites `ed16ca8`: perlref.parse
  read the echoed source as events.
- Reference divergences found (go-yaml on the spec's side): Perl -- lone-CR blank line refused, "|+" at EOS keeps one
  break too many, a column-0 line taken as content of an empty nested block scalar; libfyaml -- tab after "?" then an
  implicit key refused.
- ✅ `6befbdaa`: a collection tag ending its line takes the collection below only where an untagged value could stand
  ("k: !!map" / "b: 1" at one column was {k: {b: 1}}; "- !!seq" / "- b" was [[b]]). The pin `668bc5cb` wrote had
  asserted the wrong reading.
- ✅ `98b03054`: "? a" / ":: False" stays {a: null, ":": false}, with v3 and libfyaml. Fred, 2026-11-23: follow the
  consensus over the Perl reference parser, whose output grows more and more bizarre. Perl reads {a: {null: False}}.
- **Perl reference parser, known divergences** (consensus wins): lone-CR blank line refused; "|+" at EOS keeps one
  break too many; a column-0 line taken as content of an empty nested block scalar; a ':' with no space after an
  explicit key opens the value when a compact collection follows.
- ✅ Insertion keeps the decoded value (`d6c44f43`); corpus yamlcorpus/48 adopted with golden re-recorded after a
  seed-by-seed comparison (`e6499d71`: 56 seeds, each traced to a branch fix).
- ✅ Tolerated counts, all now zero (hashes after the autosquash rebase):
  `e1b60ca8` offsets (2 real off-by-one Invalid tokens; 14 misses were the harness), `74b60c02` blank block content
  extent, `16205ece` ':' and '}' before a comment reach a transform, `7b31bd74` indentNum, `ad80874f` mustHold gone.
- Left alone: two `modernize` findings in internal/probe/probe_on.go (yamlprobe build only, not touched by the branch).
- ✅ 2026-11-23: `fix/corpus-48` rebased onto master (8 new ast commits, one conflict on the `Start` doc comment, now in
  `ast/mapping.go`) and fast-forwarded: go-yaml master at d9e08e7e. Nothing pushed.

**2026-11-23 -- the go-yaml defects fixed, on go-yaml master** (not pushed) ⭐⭐

- `2f23645c` fix(parser): explicit "? <<" with an anchor or a tag merges (`Feed` records the token before the
  properties; `explicitMergeKey` sees through them, resolving the tag). Pin
  `TestFixedAMergeKeyWrittenTheLongWayMergesUnderItsProperties`.
- `fb4e7c9c` fix(codec): "a: !!merge" panicked into a map[string]any and gave `{"a":}` in ToJSON: IsMergeKey was
  asked of values. Pin `TestFixedAMergeTagOnAnEmptyValueIsNoMergeKey`. A fuzz seed of the new corpus found it.
- ⚠️ **Corpus adoption held back**: branch `test/yamlcorpus-48` (`c00b34b1`: copy, complaints, stateLedger). With the
  new copy, go-yaml's root tests reach four pre-existing defects (all also fail on master with the new copy):
  1. `TestEveryRootAgreesOnBothPathsOverTheSeeds`: a "!!float" key whose text is no float -- the walk reads it as
     a string key, the tree refuses it (3 seeds).
  2. `TestWalkMatchesTheStream`: `! {&a1 !!str TRUE}` -- the walk keys `true`, the stream `"TRUE"`.
  3. `TestRenderingKeepsTheCommentsItWasGiven`: 1 of 9,340 documents changes its comment count (recorded 0).
  4. `TestTheVerbatimDescentFollowsTheDocument`: 82 documents read backwards, ceiling 32 -- mostly anchored
     explicit keys, the known "{&a1 \"x\"}" shape, now drawn far more.
  Meanwhile go-yaml's testintegration (reading yaml/corpus through its replace) fails its copy and complaint pins.
- ✅ "a: !!merge" is refused, as "a: !!merge x" is: pin `TestFixedAMergeTagOnAnEmptyValueIsNoMergeKey` (go-yaml `4ae7e171`).

**2026-11-23 -- step 2, the generator draws them** (`776ae1f`, `384e13a`) ⭐⭐

- All 22 placements over 50 (least: an `!!omap` entry holding a merge, 54). Compact corpus 21,579 -> 28,488 cases
  (x1.32), 1.08 -> 1.60 MB (x1.49). Generator `yamlcorpus/48`.
- Families (`families.go`): merge, `!!omap`/`!!pairs`/`!!set`, typed scalars, about 15% of documents. Tagged but not
  aliased: the aliaser replaced "item" with an alias and orphaned "again: *m2" on the first build.
- rapid's IntRange leans to the small end: "n < 8" of 0..99 drew 39%, not 8%. Shares come from the flat top band.
- Tagged keys on (the gate was stale). Merge key and value take properties in `aliaser.merge`.
- Meaning: `!!merge <<` merges under core; `mergedMappings` looks through a tag; an `!!omap` entry `{<<: *m}` merges
  first under 1.1; `Written.Refused` and a core-only `Meanings` for `!!int 0o143` / `!!int 099`, which 1.1 refuses.
- Emitter: a key's tag now reaches the scalar (`keyWith`), and a tagged string key no longer counts as a 1.1 spelling.
- ✅ (2026-12-03: the tagged forms merge in go-yaml v0.0.1; an untagged `<<` never merges, by default) **go-yaml defects found**, explicit-key merges only (implicit keys all fine, yaml.v3 merges every one):
  - `? !!merge <<` / `? &k !!merge <<` -> "could not find merge key";
  - `? &k <<` and `? &k !<tag:yaml.org,2002:merge> <<` -> no merge, a key named "<<".
  Plus go-yaml's corpus pins drift: `TestTheCorpusDrawsEveryComplaint`, the corpus copy.

**2026-11-23 -- step 1, the placement census** ⭐⭐

- `yamlgen.Placements()`: 22 combinations read from the Value tree. `TestEveryPlacementIsDrawnWithAMeaning` (yamlbuild)
  counts the compact build's drawn documents with a meaning and fails under 50.
- Baseline, 2,428 drawn documents with a meaning: 18 of 22 under the floor, 12 at zero. Over: a merge key 57, a
  merge value written in place 56, a tag and an anchor on one node 128. Under, not zero: `!!timestamp` 45,
  `!!binary` 45, `!!null` 36, a merge sequence 34, a time of day 21, `!!pairs` 19, `!!set` 17, `!!omap` 3, an
  aliased merge value 2.
- The compact build draws 3,000 documents whatever the odds, so meeting the floors redistributes draws and cannot
  grow the drawn set.
