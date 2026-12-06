> [!NOTE]
> 2026-12-03: archived, built. Design note for plan 4, action 6.
> Last revision: 2026-11-25. Design for plan 4, action 6. ✅ Built and committed (`cbda638`, v0.0.3).
> ✅ 2026-11-28: `differs: roundtrip` added (`6519316`); stance files for all six sources, every difference explained
> but hsyaml's one `!!omap` acceptance and perlref's one unexplained acceptance (plan 4, action 6).
> 2026-11-26: scoring step 2 gains the settled rule checked before its stage (`1927159`).

# Consensus: a stance file per parser, and reasons in the verdict table

## What changes

The verdict table keeps its grammar bands ("valid documents", "invalid documents"). Two of its cells today hide
several different things:

- **rejected valid**: a defect, a settled rule the grammar does not encode, a declared position, or a known departure;
- **accepted invalid**: a defect, or a known leniency (perlref and encodings).

The report splits each of these cells by reason, the way "rejected by the composer" is split off already. The
reasons come from two places:

1. the corpus header: settled rules and tag stages (`TagSpec.Settled`, `TagSpec.Stage`);
2. a stance file per parser, read by `consensus report` (not `run`), so editing a reason needs no rerun.

## The stance file

One YAML file per parser, in `yaml/consensus/cmd/consensus/stances/<id>.yaml`, embedded in the runner. `report -stances DIR`
reads another directory instead. A parser with no file gets an empty stance: its stage, nothing declared.

```yaml
parser: go-yaml
at: construct            # how far the parser takes a document: parse, compose or construct
because: reads with parser.ParseBytes, then writes JSON with codec.ToJSON

# Positions on the open questions, as in stance.Table.Stands: refuses, accepts or either.
# The three entries are examples; the real list comes from go-yaml's GoYAML table (28 entries).
# A settled tag accepts only "either", which declines the rule and leaves the case unscored.
stands:
  anchor/cyclic-meaning: refuses
  key/not-a-scalar: refuses
  encoding/bom: refuses

# Known departures from the corpus that no tag covers. Each needs a match and a reason.
departures:
  - id: merge-key-ruling
    rejects: valid       # or "accepts: invalid"
    match:
      message: 'could not find merge key'   # a regexp on the parser's first message line
    kind: position       # position, leniency or defect
    because: >-
      go-yaml reads !!merge only where a mapping or a sequence of mappings follows;
      the corpus mutant truncates the value.
```

```yaml
parser: perlref
at: parse
because: the YAML 1.2 reference parser, generated from the grammar

departures:
  - id: bytes-not-utf8
    accepts: invalid
    match: {tags: [encoding/not-utf8]}
    kind: leniency
    because: the parser does not check that its input is UTF-8.
  - id: bom-anywhere
    accepts: invalid
    match: {tags: [encoding/bom]}
    kind: leniency
    because: the parser takes a byte-order mark wherever one appears.
  - id: escape-unchecked
    accepts: invalid
    match: {src: '\\(x[0-9A-Fa-f]?[^0-9A-Fa-f]|u[0-9A-Fa-f]{0,3}[^0-9A-Fa-f])'}
    kind: leniency
    because: the parser takes a double-quoted escape without checking its digits.
  - id: yaml-directive-unchecked
    accepts: invalid
    match: {src: '(?m)^%YAML(?![ \t]+[0-9]+\.[0-9]+[ \t\r\n#])'}
    kind: leniency
    because: the parser does not check the version number of a %YAML directive.
```

A match holds any of `tags` (all present), `features` (all present), `message` and `src` (regexps). All the keys
given must match. Go's `regexp` has no lookahead, so the last `src` above needs rewriting; it shows the intent.

## How a case is scored

For each parser, in this order:

1. **Error**: as today.
2. **Expectation**: `stance.Table.Expect` with the file's `at` and `stands`, and the header's rules. A tag past
   `at` is not the parser's question, with one exception (2026-11-26, `1927159`): a settled reject past `at` still
   explains a rejection, as "rejected, settled", unless the stance declines it with `either`. It never changes an
   acceptance.
3. **Outcome**: a rejection at any stage up to `at`, the loader's included. Today the loader's rejection counts as
   accepting, which turns go-yaml's 2,075 `key/duplicate` rejections in `ToJSON` into acceptances.
4. **Cell**: the grammar's verdict picks the band, and the first matching reason picks the column.

| grammar | parser | reason, first match wins | column |
|---|---|---|---|
| valid | accepts | `Expect` says reject (settled rule) | accepted, against a settled rule ❌ |
| valid | accepts | otherwise | accepted |
| valid | rejects | `Expect` says reject: settled rule | rejected, settled |
| valid | rejects | `Expect` says reject: declared `refuses` | rejected, as declared |
| valid | rejects | composer, mutant claimed for parsing only | rejected by the composer |
| valid | rejects | a departure matches | rejected, explained |
| valid | rejects | an unsettled tag, nothing declared | rejected, tagged |
| valid | rejects | otherwise | rejected ❌ |
| invalid | rejects | | rejected |
| invalid | accepts | a departure matches | accepted, explained |
| invalid | accepts | otherwise | accepted ❌ |

A cell marked ❌ is a defect until someone explains it. A departure of kind `defect` counts in "explained" but keeps
the red colour, so a known bug stays visible.

## Where the reasons show

- **Index**: the split columns, with tooltips. Under each parser's row group, nothing more: the counts stay readable.
- **Source page**: a "Reasons" section first, listing each departure and each declared stand with its count and its
  `because`. Then the unexplained cases, uncapped, then the explained ones by reason.
- **Case page**: the grammar's verdict, the expectation with `Expect`'s reason, and the departure that matched.

## Open points

- ✅ (2026-12-03: the v0.0.5 report counts them under "rejected, settled"; go-yaml has 0 unexplained) go-yaml rejects 135 valid cases carrying `directive/reserved`, a settled accept. A case carries several tags, so
  check these before calling them defects.
- A departure matched by `src` is brittle against corpus changes. The report should count each departure's matches,
  and warn about a departure that matches nothing.
- go-yaml's `GoYAML` table describes the decoder into `any`. The file above describes `ParseBytes` plus `ToJSON`,
  so the two can differ; the go-yaml side may later generate this file from a table of its own.
