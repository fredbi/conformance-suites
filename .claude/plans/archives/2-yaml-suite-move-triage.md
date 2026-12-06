> [!NOTE]
> 2026-12-03: archived, history only. The tests moved as proposed (plan 2, action 5).
> Last revision: 2026-11-23. Context for [2-yaml-suite-move.md](../2-yaml-suite-move.md), trajectory 2. A proposal for Fred.

# Stream 2 -- where each YAML test goes

Measured with a throwaway analyzer over go-yaml branch `test/conformance-suites-layout` (`b30499df`): for each `Test`
function, the go-yaml packages it reaches directly or through functions of its own directory. It matches calls by
identifier, so it can mark a test coupled that is not.

⚠️ The first run, on 2026-11-22, missed every call into go-yaml's root package: it took the import path's last element
(`go-yaml`) as the package name, which is `yaml`. Fixed and rerun on 2026-11-23. 23 tests went from move to coupled:
15 `TestFixed*` pins, 7 tag-resolution tests and `TestEmitterAgreesOnKnownDocuments`. Each calls `yaml.Unmarshal`.

| destination | meaning | tests |
|---|---|---|
| move | reaches no go-yaml package: moves with `yamlgen` or `yamlbuild` | 84 |
| stay | scores go-yaml: stays in go-yaml, importing `yaml/yamlgen` and `yamlbuild` | 126 |
| calibrate | holds `yamlgen`'s model to the library: the leaf module `yaml/calibrate` (Fred, 2026-11-23) | 17 |
| consensus | uses the `goyaml`, `libfyaml`, `perlref` adapters: the future `consensus` module here | 5 |
| here | reads the YAML Test Suite: moves, reading this repo's `internal/yamltestsuite` | 1 |
| drop | step 1's codec comparison: delete once codec is out of reach | 1 |
| total | | 234 |

Stream 16's rule for the files: a test that scores go-yaml stays; a test of the generator or corpus that needs *a*
parser goes to a `testintegration` module here; a test that needs no parser moves with its package.

## Module graph -- Fred, 2026-11-23

Fred's rule: building the corpus may depend on go-yaml, but go-yaml must consume the oracle and the built corpus without
that part. So every module go-yaml requires is go-yaml-free, tests included, and the go-yaml-dependent tests sit in a
leaf module that nothing requires.

| module | packages | requires | required by |
|---|---|---|---|
| root | `suite`, `stance`, `json`, `yaml` (oracle) | nothing | all |
| `yaml/yamlgen` | `yamlgen`, `yamlbuild`, the corpus writer (`artifact_test.go`) | root, `rapid` | go-yaml, `yaml/calibrate` |
| `yaml/corpus` | `yamlembed` | root | go-yaml |
| `consensus` | `goyaml`, `libfyaml`, `perlref` | `go.yaml.in/yaml/v3` | go-yaml, `yaml/calibrate` |
| `yaml/calibrate` (leaf) | tests only: the 16 calibrate tests, adapter tests that use `codec` | go-yaml, `yaml/yamlgen`, `consensus` | nobody |

Measured 2026-11-23:

- The corpus writer (`artifact_test.go`, flag `-yamlcorpus.write`) imports only `yamlcorpus`, so the corpus builds
  without go-yaml. The leaf module checks the model; it does not produce the artifact.
- The tests import only public go-yaml packages (root, `ast`, `codec`, `errors`, `parser`), plus
  `internal/yamltestsuite` in `census_test.go`, which moves here and reads this repo's copy. A module outside go-yaml
  can import all of them.
- The leaf requires go-yaml at some version, which itself requires `yaml/yamlgen`. MVS settles that, and `go.work`
  points both at the local tree. Not a cycle: no edge returns to the leaf.

## The "calibrate" group -- settled: `yaml/calibrate`

These test `yamlgen`'s model (key naming, readings, the reducer, the emitter), and use go-yaml as the reference. By
stream 16's rule they go to a `testintegration` module here, which imports go-yaml as a test dependency. Two cautions:

- `SameKey`'s own comment warns that a generator built from the library "would agree with the library wherever the
  library is wrong". A calibration test against one parser is evidence about that parser too.
- Several compare against both readings and fail when either side moves, so they score go-yaml as much as the model.

The alternative is to leave them in go-yaml. They would then guard the model only from there, where a change to
`yamlgen` here would be caught one repository late.

## calibrate (17)

| package | file | test | reaches |
|---|---|---|---|
| yamlcorpus | reading_library_test.go | `TestTheLibraryMeansWhatTheCorpusSaysUnderEachReading` | codec |
| yamlcorpus | reading_test.go | `TestEachReadingGetsItsOwnAnswer` | codec |
| yamlcorpus | stated_test.go | `TestEveryStatedMeaningIsWhatTheLibraryReads` | codec |
| yamlgen | intspelling_test.go | `TestATaggedIntegerDropsALeadingZeroItsDigitsCannotCarry` | codec |
| yamlgen | invariance_test.go | `TestEmitParses` | parser |
| yamlgen | invariance_test.go | `TestEmitterAgreesOnKnownDocuments` | ROOT (checks `Emit` against literal text and the oracle, then decodes with go-yaml) |
| yamlgen | keytext_test.go | `TestABinaryKeyIsNamedByTheCharactersTheDocumentWrote` | codec |
| yamlgen | keytext_test.go | `TestAFloatKeyIsNamedAsTheLibraryNamesIt` | codec |
| yamlgen | keytext_test.go | `TestATimestampKeyIsNamedAsTheLibraryNamesIt` | codec |
| yamlgen | keytext_test.go | `TestSameKeyAgreesWithTheDuplicateCheck` | codec,errors |
| yamlgen | reading_test.go | `TestAMergedKeyIsBeatenByTheOwnKeyThatResolvesToIt` | codec,parser |
| yamlgen | reading_test.go | `TestAnOrderedMapKeyIsWhatItResolvesTo` | ROOT,codec |
| yamlgen | reading_test.go | `TestTheLegacyNumbersMeanUnderElevenWhatTheLibraryReads` | ROOT,codec |
| yamlgen | reading_test.go | `TestTheNumberFormsMeanUnder11WhatTheLibraryReads` | ROOT |
| yamlgen | reduce_test.go | `TestAValueChangedBeforeRenderingIsNotReportedAsRendering` | codec,parser |
| yamlgen | reduce_test.go | `TestReducedReportIsUseful` | parser |
| yamlgen | tagresolution_test.go | `TestToJSONAgreesWithTheDecoderOnATaggedNumber` | codec |

## consensus (5)

| package | file | test | reaches |
|---|---|---|---|
| yamlcorpus | consensus_test.go | `TestConsensusOnAWholeValuedFloatKey` | codec,goyaml,libfyaml,perlref |
| yamlcorpus | consensus_test.go | `TestTheSourcesAgreeOnAnOrdinaryDocument` | codec,goyaml,libfyaml,perlref |
| yamlcorpus | key_collision_test.go | `TestTheOtherSourcesOnACollidingKey` | goyaml,libfyaml |
| yamlcorpus | key_model_test.go | `TestYAMLv3KeepsTheKeyType` | codec,goyaml |
| yamlcorpus | oracle_test.go | `TestEveryUncorroboratedMeaningIsNamed` | codec,goyaml,libfyaml |

## here (1)

| package | file | test | reaches |
|---|---|---|---|
| yamlcorpus | census_test.go | `TestTheGeneratedCorpusIsWiderThanTheSuite` | internal/yamltestsuite |

## drop (1)

| package | file | test | reaches |
|---|---|---|---|
| yamlgen | ordered_test.go | `TestAnOrderedMapAgreesWithCodec` | codec |

## stay (126)

| package | file | test | reaches |
|---|---|---|---|
| yamlcorpus | blind_test.go | `TestBlindReplay` | codec,parser |
| yamlcorpus | breaking_test.go | `TestTheLibraryCatchesTheBreaks` | codec |
| yamlcorpus | k_test.go | `TestMeasureK` | codec,parser |
| yamlcorpus | k_test.go | `TestTheCorpusNoLongerAccusesACorrectParser` | codec |
| yamlcorpus | key_collision_test.go | `TestFixedAPositiveInfinityIsOneKeyHoweverItIsSpelled` | codec |
| yamlcorpus | key_collision_test.go | `TestFixedATypedKeyStandsBesideTheStringThatSpellsIt` | codec |
| yamlcorpus | key_model_test.go | `TestFixedTheDecoderKeepsTheKeyType` | codec |
| yamlcorpus | key_model_test.go | `TestFixedUseStringKeysReadsEveryKeyAsText` | codec |
| yamlcorpus | key_model_test.go | `TestToJSONStringifies` | codec |
| yamlcorpus | key_naming_test.go | `TestATagIsNoLaxerThanTheBareSpelling` | codec |
| yamlcorpus | key_naming_test.go | `TestAnIntegerTagReadsTheBaseTheSchemaTyped` | codec |
| yamlcorpus | key_naming_test.go | `TestFixedAKeyIsNamedByItsType` | codec |
| yamlcorpus | key_naming_test.go | `TestFixedAnExplicitFloatTagOnAKeyKeepsItsFloatness` | codec |
| yamlcorpus | key_naming_test.go | `TestFixedAnExplicitIntTagOnAKeyKeepsItsBase` | codec |
| yamlcorpus | key_naming_test.go | `TestFixedTwoKeysOfOneTypeAndNameConflict` | codec |
| yamlcorpus | key_naming_test.go | `TestFixedTwoTypesAreTwoKeys` | codec |
| yamlcorpus | library_test.go | `TestEveryValueDepartureStillDeparts` | codec |
| yamlcorpus | library_test.go | `TestTheCycleIsRefusedRatherThanNilled` | ROOT |
| yamlcorpus | library_test.go | `TestTheLibraryHonoursTheTagRule` | codec |
| yamlcorpus | library_test.go | `TestTheLibraryMatchesItsDeclaredStance` | codec |
| yamlcorpus | library_test.go | `TestTheParserAgreesWithEveryPattern` | parser |
| yamlcorpus | merge_test.go | `TestTheMergeStandsAreMeasuredUnderBothVersions` | codec |
| yamlcorpus | refusals_test.go | `TestARefusalSignatureKeepsTheParserAndDropsTheDocument` | parser |
| yamlcorpus | refusals_test.go | `TestEveryRefusalSaysWhy` | parser |
| yamlcorpus | refusals_test.go | `TestTheCorpusDrawsEveryComplaint` | parser |
| yamlcorpus | schema_test.go | `TestALeadingZeroIsOctalUnderYAML11` | ROOT |
| yamlcorpus | schema_test.go | `TestALeadingZeroKeepsItsQuantity` | ROOT |
| yamlcorpus | schema_test.go | `TestTheSchemaPositionIsWhatItWas` | ROOT |
| yamlcorpus | schema_test.go | `TestTheSchemaPositionUnderYAML11` | ROOT |
| yamlcorpus | typed_test.go | `TestTheEnumeratedShapesReadIntoAGoType` | ROOT |
| yamlcorpus | version_directive_test.go | `TestADirectiveIsStillDeclaredOnce` | parser |
| yamlcorpus | version_directive_test.go | `TestAQuotedRootScalarIsUntouched` | codec |
| yamlcorpus | version_directive_test.go | `TestAVersionDirectiveReachesEverywhereElse` | codec |
| yamlcorpus | version_directive_test.go | `TestFixedADocumentCarriesMoreThanOneDirective` | codec,parser |
| yamlcorpus | version_directive_test.go | `TestFixedAVersionDirectiveReachesTheRootScalar` | codec |
| yamlcorpus | version_directive_test.go | `TestTheOptionReachesTheRootScalar` | parser |
| yamlcorpus | vocabulary_test.go | `TestTheParserVocabularyGapIsMeasured` | parser |
| yamlgen | cost_test.go | `TestNestingCostStaysLinear` | parser |
| yamlgen | defects_test.go | `TestDefectACommentAboveABlankLineAddsALeadingBreak` | codec,parser |
| yamlgen | defects_test.go | `TestDefectAPropertiedEmptyKeyIsMishandled` | codec |
| yamlgen | defects_test.go | `TestDefectTwoBareColonLinesInARowAreRefused` | codec |
| yamlgen | invariance_test.go | `TestPresentationInvariance` | codec |
| yamlgen | invariants_test.go | `TestInvariantEveryPresentationReadsAsTheValue` | codec |
| yamlgen | invariants_test.go | `TestInvariantRenderingPreservesTheValue` | codec,parser |
| yamlgen | invariants_test.go | `TestInvariantRenderingSettles` | parser |
| yamlgen | laxity_test.go | `TestEveryDocumentTheGrammarRefusesIsRefused` | parser |
| yamlgen | laxity_test.go | `TestWronglyAcceptedDocumentsAreStillWronglyAccepted` | perlref |
| yamlgen | roundtrip_test.go | `TestRenderKeepsEveryComment` | parser |
| yamlgen | roundtrip_test.go | `TestRenderPreservesValue` | codec,parser |
| yamlgen | roundtrip_test.go | `TestRenderReachesAFixedPoint` | parser |
| yamlgen | roundtrip_test.go | `TestRenderWritesValidYAML` | parser |
| yamlgen | samevalue_test.go | `TestSameValueLooksInsideAnOrderedMap` | codec |
| yamlgen | stream_test.go | `TestAStreamDecodesIntoAGoTypePerDocument` | codec |
| yamlgen | stream_test.go | `TestAStreamReadsBackAsItsDocuments` | codec |
| yamlgen | strictness_test.go | `TestValidDocumentsTheLibraryRefusesAreStillRefused` | parser,perlref |
| yamlgen | typed_test.go | `TestDecodingIntoAGoTypeGivesTheSameValue` | ROOT,codec |
| yamlgen | tagresolution_test.go | 7 tests: `TestTheNamedTagResolutionsHold` and others, read through `asValue`, `asKey`, `asQuoted` | ROOT |
| yamlgen | fixed_test.go | all 63 `TestFixed*` pins | parser, codec, ast, root |

✅ Two "stay" tests reach `perlref`: `TestWronglyAcceptedDocumentsAreStillWronglyAccepted` and
`TestValidDocumentsTheLibraryRefusesAreStillRefused`. No cycle after all: the adapters' non-test code imports no
go-openapi/go-yaml package (`goyaml` wraps upstream `go.yaml.in/yaml/v3`), so go-yaml can require `consensus`. My first
version of this note assumed the `goyaml` adapter wraps our go-yaml. It does not.

## Files to split

Files holding tests with more than one destination. The rest move or stay whole.

| package | file | destinations |
|---|---|---|
| yamlcorpus | breaking_test.go | move 5, stay 1 |
| yamlcorpus | key_collision_test.go | consensus 1, stay 2 |
| yamlcorpus | key_model_test.go | consensus 1, stay 3 |
| yamlcorpus | library_test.go | move 1, stay 5 |
| yamlcorpus | merge_test.go | move 3, stay 1 |
| yamlcorpus | reading_library_test.go | calibrate 1, move 1 |
| yamlcorpus | reading_test.go | calibrate 1, move 3 |
| yamlcorpus | schema_test.go | move 3, stay 4 |
| yamlcorpus | stated_test.go | calibrate 1, move 1 |
| yamlgen | invariance_test.go | calibrate 2, move 2, stay 1 |
| yamlgen | invariants_test.go | move 1, stay 3 |
| yamlgen | laxity_test.go | move 1, stay 2 |
| yamlgen | reading_test.go | calibrate 4, move 5 |
| yamlgen | reduce_test.go | calibrate 2, move 4 |
| yamlgen | tagresolution_test.go | calibrate 1, stay 7 |

✅ `fixed_test.go` stays whole, as stream 16 counted it. I read the 15 pins the first run marked movable: each decodes a
literal document with `yaml.Unmarshal` and checks the Go value or the error text. They pin go-yaml fixes.

## move (84)

| package | file | tests |
|---|---|---|
| yamlcorpus | anchors_test.go | 9 |
| yamlcorpus | artifact_test.go | 5 |
| yamlcorpus | breaking_test.go | 5 |
| yamlcorpus | build_test.go | 8 |
| yamlcorpus | declining_test.go | 3 |
| yamlcorpus | directives_test.go | 3 |
| yamlcorpus | features_test.go | 2 |
| yamlcorpus | library_test.go | 1 |
| yamlcorpus | merge_test.go | 3 |
| yamlcorpus | reading_library_test.go | 1 |
| yamlcorpus | reading_test.go | 3 |
| yamlcorpus | representation_test.go | 2 |
| yamlcorpus | schema_test.go | 3 |
| yamlcorpus | stage_test.go | 6 |
| yamlcorpus | stated_test.go | 1 |
| yamlgen | collision_test.go | 3 |
| yamlgen | draws_test.go | 2 |
| yamlgen | features_test.go | 4 |
| yamlgen | invariance_test.go | 2 |
| yamlgen | invariants_test.go | 1 |
| yamlgen | laxity_test.go | 1 |
| yamlgen | nankey_test.go | 1 |
| yamlgen | pins_test.go | 2 |
| yamlgen | reading_test.go | 5 |
| yamlgen | reduce_test.go | 4 |
| yamlgen | runes_test.go | 3 |
| yamlgen | tally_test.go | 1 |
