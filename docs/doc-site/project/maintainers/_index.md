---
title: Maintainers
weight: 40
description: |
  Package layout, modules, regenerating a corpus, and how a release is cut.
---

This section is for people who change the repository. A reader who only scores a parser needs
[Getting started](../../getting-started/) instead.

## Layout

| path | package | holds |
|---|---|---|
| `suite` | `suite` | the corpus file format: `Header`, `Case`, the reader and the writer, curated cases |
| `stance` | `stance` | a parser's positions on open tags, `Table.Expect`, stages, encoding marks |
| `internal/grammar` | `grammar` | the engine: compiles a published grammar into a recognizer, and records coverage |
| `json` | `jsoncorpus` | RFC 8259, the JSON generator and mutations, the JSON corpus builds |
| `yaml` | `yamlcorpus` | the YAML 1.2 grammar with its patches, the oracle and its readings |
| `yaml/yamlgen` | `yamlgen` | the YAML document generator |
| `yaml/yamlgen/yamlbuild` | `yamlbuild` | the YAML corpus builds and the tag vocabulary |
| `yaml/yamlgen/cmd/corpus` | `main` | the `corpus` command, which writes any tier of either corpus |
| `yaml/corpus` | `yamlembed` | the stored YAML compact corpus, embedded |
| `yaml/consensus` | | the consensus runner: see [Consensus runners](./consensus-runners/) |
| `yaml/calibrate` | | tests only: they check the generator's model against go-openapi/go-yaml |
| `internal/jsontestsuite`, `internal/yamltestsuite` | | the vendored official suites, unmodified, with a `SOURCE.md` each |
| `hack/conformance` | | scripts that install the YAML reference parser and libfyaml |
| `hack/doc-site` | | this site: Hugo configuration, `metrics.yaml`, `gentags.go`, `consensus-report.sh` |

A new grammar gets a directory of its own at the root, beside `json` and `yaml`. Its package name carries the
grammar, as `jsoncorpus` and `yamlcorpus` do, so that a caller can import two of them without renaming either.

## Public packages

`suite` and `stance` are public because a consumer needs both: `suite` reads a corpus file, and `stance` declares
the parser's positions and turns a case into an expected outcome.

The engine stays in `internal/grammar`. Each grammar package re-exports the engine types it returns, with an alias
in its `types.go`:

```go
type Result = grammar.Result
```

A caller sees `jsoncorpus.Result` and `yamlcorpus.Result`, and the engine can change without breaking them.

## Modules

The root module requires only `github.com/go-openapi/testify/v2`. It imports no parser, in its tests either. A
package moves to a module of its own when it needs a dependency or a large embedded file that the root module
should not carry.

| module | why it is separate |
|---|---|
| `yaml/yamlgen` | it requires `pgregory.net/rapid`, and `yamlbuild`'s tests read the stored corpus |
| `yaml/corpus` | it embeds the 1.6 MB compact corpus, which an importer of the root module does not want |
| `yaml/consensus` | it requires `go.yaml.in/yaml/v3`, and runs parsers |
| `yaml/consensus/internal/parsers/goopenapi/goyaml-json` | it requires `github.com/go-openapi/go-yaml`, the parser under test |
| `yaml/calibrate` | it requires `github.com/go-openapi/go-yaml` |

Only the last two require go-openapi/go-yaml, so go-yaml can require `yaml/yamlgen` and `yaml/corpus` in its own
tests without a cycle.

A module that requires a sibling has a `replace` to it in its `go.mod`, and `go.work` at the root lists every
module. Run the tests
of one module from its directory, or of all of them with the workspace in place.

## Regenerate a corpus

The compact corpora are stored in the repository:

| grammar | file | regenerate with |
|---|---|---|
| JSON | `json/testdata/json-compact.jsonl.gz` | `go test ./json/ -run TestRegenerate -args -jsoncorpus.write` |
| YAML | `yaml/corpus/testdata/yaml-compact.jsonl.gz` | `go test ./yaml/yamlgen/yamlbuild/ -run TestRegenerate -args -yamlbuild.write` |

`TestTheStoredCorpusIsWhatTheOracleWouldSayNow` builds the compact corpus on every test run and compares it with the
stored file. It fails when a change to a grammar, a generator or the curated cases changes the corpus. Regenerate
the file in the same commit as the change.

When the corpus changes, raise `Generator` in `json/build.go` or `yaml/yamlgen/yamlbuild/build.go`, such as
`yamlcorpus/49` to `yamlcorpus/50`. The header carries it, so a reader can tell two corpora apart.

Every build is seeded and reads no clock and no parser, so the same commit always writes the same bytes. The
`extended` and `full` tiers are not stored. Build them with the `corpus` command:

```sh
go run ./yaml/yamlgen/cmd/corpus -lang yaml -tier extended -o yaml-extended.jsonl.gz
```

To add a hand-written document without changing a generator, see [Curated cases](./curated-cases/).

## Update the site

Pages never type a count. They read it from `hack/doc-site/hugo/metrics.yaml` with `siteparam`. When a corpus
changes, measure the new counts and update the file. Its comments record where each count came from: keep them
true.

`reference/tags.md` is generated. After changing a tag or its doc comment, run `go run hack/doc-site/gentags.go`
from the root and commit the page with the change.

`hack/doc-site/hugo/README.md` describes how to run the site locally.

## Release

Run the **Bump Release** workflow, `bump-release.yml`, with the bump type. It calls the shared
`bump-release-monorepo.yml` from go-openapi/ci-workflows, which:

1. opens a pull request that updates the requirements between the repository's modules;
2. waits up to 30 minutes for the pull request to merge;
3. tags the root module and each sub-module with the same version, such as `v0.0.5` and `yaml/corpus/v0.0.5`;
4. creates the GitHub release with its release notes.

A tag pushed by the workflow starts no other workflow, so `bump-release.yml` then runs two more jobs itself:

- `release-assets.yml` attaches the four corpora, the two official suites and `SHA256SUMS` to the release;
- `consensus.yml` builds the consensus image, runs it on the compact YAML corpus, attaches
  `consensus-results.jsonl.gz`, and starts `update-doc.yml`, which renders the report into this site.

`tag-release.yml` does the same for a release tag `vX.Y.Z` pushed by hand. Both `release-assets.yml` and
`consensus.yml` also run every day, and fill in the latest release when its assets are missing.

The consensus job takes about 30 minutes on a cold cache. A release is complete once its page lists eight assets.

## Consensus runners

[Consensus runners](./consensus-runners/) describes how `consensus run` drives each parser, how the report is
published, and how to add a parser or bump a pin.

## Curated cases

[Curated cases](./curated-cases/) describes how to add a document found by a parser's tests or by fuzzing to a
corpus, without changing a generator.
