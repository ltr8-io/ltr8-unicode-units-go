# ltr8-unicode-units-go — Unicode's units

A Go library that counts and judges text in code points, UTF-8 octets and UTF-16 units, and quotes
text for a caller's message. The module is `ltr8.io/unicode-units` and the package `units`.

`scan.go` walks octets as maximal subparts by Table 3-7, and holds the counts, the bounds and the
check; `count.go` is the exports of those; `index.go` converts indexes; `quote.go` quotes, escapes
and names; `escaped.go` is the frozen set of escapes (generated); `errors.go` the refusals; and
`doc.go` the package's documentation. `examples/dearest` searches for the dearest input.

`README.md` is the account a consumer reads.

This repository is the Go port of the ltr8-unicode-units project, one library in several languages,
managed from its hub, `../ltr8-unicode-units`
([ltr8-io/ltr8-unicode-units](https://github.com/ltr8-io/ltr8-unicode-units)). The hub holds what
every port shares:

- the issues, for every port: this repository takes none and keeps no list of outstanding work;
- `conformance/` — the suite that says the ports agree;
- `docs/surface.md` — each question's name in each language;
- `docs/differences.md` — the differences that are deliberate, and each port's declarations.

Rules that are the project's:

- **No port is the reference.** The Unicode Standard is. Where two ports differ is settled by
  reading section 3.9 and Table 3-7, and never by what another port answers.
- **Where Go answers exactly, the port exports nothing**: `len(s)`, `utf8.Valid` and `string(b)` are
  the surface's rows. The four steps over UTF-16 indexes and the first lone surrogate have none, and
  the port declares `utf16_steps`, `first_lone_surrogate` and `lone_surrogates`.
- **A refusal holds nothing of the input, and is safe to log.** Its message states the reason, the
  index and a length, and holds no character and no octet of the text or octets refused, quoted or
  otherwise, and the refusal keeps no decoder's error, as its cause or otherwise, that names one.
  A caller that shows the input quotes it itself: `Quote` is the caller's tool, and no refusal uses
  it. An error that states an argument the caller gave, an index, a limit or a code point, is
  outside the rule: only the input text and octets are in it. A refusal is typed: a reason, an
  index and the length of a maximal subpart.
- **A change starts from an issue at the hub**, which a commit and a pull request name as
  `Refs ltr8-io/ltr8-unicode-units#N` and never close. No pull request is taken from outside the
  project (`CONTRIBUTING.md`).
- **There is no version in any file.** The version of a Go module is its tag. Its `MAJOR.MINOR` is
  the project's, the same in every port, and the patch is this port's own. The owner agreed 1.0.0 on
  2026-12-15, and its tag `v1.0.0` is made only on the owner's word.
- **No runtime dependency.** Every other ltr8 library comes to depend on this one.

## Build

**This list is the CI job, in order** (`.github/workflows/ci.yml`).

```bash
./scripts/fetch-references.sh    # the hub's suite, at its pinned commit
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
python3 -I scripts/generate-escapes.py --check    # escaped.go is the hub's table
go test ./...
go test -race ./...
go test -run '^$' -fuzz FuzzRead -fuzztime 30s -fuzzminimizetime 10x .
GOARCH=386 go test ./...    # an int of 32 bits; x86 only, so in CI and not on an Apple processor
```

CI runs the job on Go 1.26.0, the oldest `go.mod` admits, and on the newest 1.27.
`GOTOOLCHAIN=local` holds Go to the one installed. A toolchain is named in the environment to run
another: `GOTOOLCHAIN=go1.26.0 go test ./...`. The suite is pinned by its commit in
`scripts/fetch-references.sh`, and moving it is a change like any other. **A suite that is not
fetched fails the tests**, and is never skipped. `LTR8_HUB_UNICODE_UNITS` names another checkout of
the hub, so that the port is tested on a change to the suite before the pin moves.

`go test -race` is run, since no value is shared with a caller and the test of many goroutines is
held to it. The allocation test is of the build without the race detector, which changes what the
allocator does with a small object. `go run ./examples/dearest` takes 25 seconds and is run by
hand, before the README's figures change: **no test holds a clock.**
`python3 -I scripts/plant-breaks.py` plants each break in a copy of the tree and names the tests
that catch it.

## A change

All work goes through a pull request: a branch off `main`, a pull request against `main`, and
nothing committed to `main` directly. A pull request of code is reviewed by someone who did not
write it. Whoever writes a change does not merge it.

Before a pull request, run these and report the results:

1. **The CI job, every step and in its order** (Build), on both versions of Go. Count the tests
   that ran, and the suite's cases.
2. **A fix's test fails without the fix.** Undo the change in a copy, run the new test, watch it
   fail. `scripts/plant-breaks.py` has the breaks of the invariants below.
3. **Comments in every edited file say why, never what** (Conventions).
4. **`README.md` and `CHANGELOG.md` say what the library now does**, where a caller can see the
   change.
5. **Each invariant below still names the test that holds it.**
6. **A change to the surface** is a change to the hub's `docs/surface.md` too.

A commit ends with `Refs ltr8-io/ltr8-unicode-units#N`, then the co-author line. CI is matched to
the head commit: `gh run list --commit "$(git rev-parse HEAD)"`.

## Releasing

A release waits for the owner's word, and the tag is the release: in Go a tag is public and lasting
the moment it is pushed, and the module proxy keeps what it is asked for. The tag `v1.0.0` goes on
the merge commit of the change that gave the changelog its version and day and took from the README
that nothing is released (`release/1.0.0`), once CI is green for that commit, matched by SHA. It is
made on the owner's word, and pushing it is the owner's own act. A tag is never moved or used
again. After it, the proxy is asked once, `GOPROXY=proxy.golang.org go list -m
ltr8.io/unicode-units@v1.0.0`.
`docs/port-setup.md` of ltr8-io-standards, under Go, Release, lists the rest.

## Conventions

- No dependency, for the tests too. The library imports no package that reads a file, formats or
  reflects, and holds no `unsafe`; `guard_test.go` alone has it, for memory that faults
  (`TestNoDependency`).
- **A comment says why, never what.** Present tense, current contract: no dates, no "used to", no
  "no longer". The doc comment of a public name is the one place a comment says what.
- A behaviour is pinned by a test that asserts results exactly: the whole answer, not that it
  contains or is shorter than.
- No literal control, BOM, NEL, LS or PS character in source or tests: an escape
  (`TestNoLiteralControlCharacters`).
- Prose wraps at 100 columns, tables and URLs apart, in `CLAUDE.md`, `NOTICE` and the workflow too,
  and so does a comment in a source (`TestLinesAreWithin100Columns`). `gofmt` wraps no line.
- **The host answers what is UTF-8, and the library's own scan of Table 3-7 answers why.** `Check`,
  `CodePoints` and `UTF16Len` ask `utf8.Valid` first and answer text that is UTF-8 from it, with a
  tally of continuation octets for the counts; only text that is refused goes on to the scan, for
  the reason, the index, the length of the subpart and the count of subparts. The scan is held to
  the host over every sequence of one and two octets, of three led by 80 or more, and the edges of
  four, and in every window of a text, and the two paths to each other
  (`TestTheHostsPathAndTheScanAnswerAlike`).
- **The escaped set is never taken from the host.** `escaped.go` is written by
  `scripts/generate-escapes.py` and is not edited.
- A test sets no variable that the library reads, and the library has no hook for a test.

## Invariants

Each is easy to break silently; the test that holds it is named.

- **Every case of the hub's suite runs and passes, but the 2,993 that the port declares it lacks**
  (`lone_surrogates`, `utf16_steps`, `first_lone_surrogate`); a case that two declarations mark is
  skipped once (`TestTheSuitePasses`). The suite is asked by the reader of case format version 3 in
  `hubsuite/`, of package `hubsuite_test`, of tests alone. Its `adapter_test.go` is the one file of
  it that names this library: it states the library as the reader asks it, and the figures of the
  run at the pin, each entry point's questions exactly. Every other file of `hubsuite/` is the same
  in every Go port of the family, and names no library (`TestTheSharedFilesNameNoLibrary`). The
  library has no format: each function of a string is a read the reader asks of every case of its
  format, octets as their string among them, and each function of octets is the form of octets of
  its read, named by the read's `Named` (`CodePoints` beside `CodePointsInString`), and held as the
  read is, as the bounds and the quotation have their forms of octets read by the reader itself. The
  octets of a text's UTF-8 and their bounds are the host's, `len(s)`, as the hub's `docs/surface.md`
  says, and the adapter asks them so. The line states every figure (`TestTheLineStatesEveryFigure`).
  The figures are those a count of the case files makes (`TestTheFiguresAreCountedFromTheCases`),
  and a run is held to them exactly (`TestTheFiguresOfTheAdapterAreHeld`). The suite is at its pin,
  and a checkout at another commit or of none is a fault, never a skip; a git checkout is held by
  its HEAD and its status (`TestACheckoutAtAnotherCommitOrNoneIsAFault`,
  `TestAGitCheckoutIsHeldByItsCommitAndItsStatus`, `TestTheEnvironmentNamesACheckoutHeldToThePin`,
  `TestTheScriptFetchesThePin`, `TestNoTestIsSkipped`). The shared `TestMain` refuses a `-run` or a
  `-skip` that leaves out `TestTheSuitePasses`, and `-short`, so that one test is run beside it, as
  `go test -run 'TestTheSuitePasses|TestName' ./hubsuite/`
  (`TestASelectionThatLeavesOutTheSuiteIsRefused`). An allowed difference is judged both ways
  (`TestAnAllowedDifferenceIsJudgedBothWays`).
- **The reader fails what is wrong.** Each plant of the hub's own tool, of an answer, of a layout
  and of a write, fails it by the hold its note names (`TestEachPlantOfTheHubFailsByItsHold`), and
  so does each table of the README it reads, planted (`TestEachTableOfTheReadmeIsHeldBothWays`).
  Each entry point planted wrong, or left out, fails its case, and so does the library's refusal in
  place of the reader's caller refusal (`TestEachEntryPlantedWrongFails`,
  `TestEachEntryLeftOutFails`, `TestALibraryRefusalInPlaceOfACallersFails`). The reader's own tests
  ask a made-up library of `hubsuite/madeup_test.go` through a made-up hub, and plant a fault of
  each hold in it: an answer, a refusal held whole, nothing of the input in a refusal of a read or a
  write, a caller's refusal handed what the shape names, a spelling out of bounds and its read back,
  ranges and octets as Go has them, checks that agree, and a difference
  (`TestTheMadeUpSuitePasses`, `TestEachFaultOfTheLibraryFailsByItsHold`,
  `TestEveryPlantIsOfTheLibrary`, `TestAWritersReasonGivenAsALimitIsHeldByName`,
  `TestTheEntriesOfTheMadeUpLibraryAreHeld`, `TestTheMadeUpFiguresAreCountedFromTheCases`,
  `TestEachTableOfTheMadeUpReadmeIsHeldBothWays`, `TestTheListingIsHeldToTheReadmeBothWays`,
  `TestAMadeUpCheckoutAtAnotherCommitIsAFault`, `TestAMadeUpDifferenceIsHeldBothWays`,
  `TestEachExportIsAskedOrSetAside`, `TestWhatIsNotHeldIsListed`,
  `TestARefusalOfAnotherPackageIsAFault`, `TestTheSurroundingsOfARangeAreHeld`,
  `TestAQuestionTheShapeDoesNotAskIsAFault`, `TestEachArgumentTheShapeNamesIsHanded`,
  `TestAWriteThatIsAFunctionIsNamedForIt`, `TestARefusalThatWrapsIsHeldToWhatTheAdapterStates`,
  `TestACaseSkippedByTwoDeclarationsIsCountedOnce`,
  `TestAnAnswerPlantedOnASkippedCaseIsPlantedAgain`, `TestTheFormsOfAReadAreHeld`,
  `TestABoundHandedIsHeldThoughTheAdapterReadsItNot`, `TestTheFigureOfAnOptionIsHeld`,
  `TestContinuesAreHeldToCharactersTheFormatReads`, `TestAWriteWithNoSpellingIsListed`,
  `TestAFigureOfNoNameAskedIsAFault`, `TestOctetsAreCountedByMaximalSubparts`,
  `TestThePartsHiddenAreHeldOfAReadThatIsAFunction`, `TestAStringOfBase16IsReadAsOctets`,
  `TestAWriteThatIsAFunctionAnswersAText`, `TestTheProseOfTheLengthsIsHeldOfMaxLengthAlone`,
  `TestTheCountedFiguresHoldEachName`, `TestEachPartOfARefusalAndAValueIsHeld`,
  `TestALengthRowWithAnOptionHoldsTheCasesThatSetIt`,
  `TestALimitOfTwoEndsHoldsATextToTheEndItBreaks`, `TestTwoMapsOfJSONAreTheSameOnlyByEveryKey`,
  `TestALengthOfNeitherEndIsBrokenByAnyOtherCount`,
  `TestThePartnerOfACaseIsOfItsFormatOptionsAndBound`, `TestTheRefusalACaseAsksIsOfItsKind`,
  `TestTheSmallRulesOfAPortsRefusal`, `TestTheWordsOfARefusalAreHeldInEachForm`,
  `TestATextIsAlteredOnlyPastTheIndex`, `TestACapabilityIsKnownByEachThatNamesIt`,
  `TestTheFigureOfABoundIsOfItsOptionAndItsRow`,
  `TestARefusalInsideAnotherIsOfTheLibraryToADepth`, `TestTheToolsNoteOfNoPlantIsNoPlant`,
  `TestAWriteDeclinesOnlyForTheCauseStated`,
  `TestAWriteThatIsAFunctionTakesTheFormatOnlyWhereItsFirstParameterDoes`,
  `TestTheNotesAreOneLineOfEachKind`, `TestAConstraintInForceByARuleIsStated`,
  `TestAMemberOfATypeOfSeveralFormatsIsStatedOnce`, `TestACaseAskedInNoRangeIsListed`,
  `TestAnAnswerIsComparedByItsType`, `TestOneTypeMayBeTheRefusalOfSeveralKinds`,
  `TestAFigureOfSeveralValuesIsHeldByEach`, `TestAFigureOfTheReadmeIsReadWithItsUnit`,
  `TestTheDigitBoundOfAWriteIsHeld`, `TestARunIsJudgedByMovingItAndByTheWordsOfOtherCases`,
  `TestARunOfTheTextAWriteWouldWriteIsListed`, `TestARunOfAnOctetsCaseIsMovedInTheOctets`,
  `TestAFormatOfNoHiddenPartsIsListed`, `TestAReadWhoseReceiverTakesNoCallerIsStated`,
  `TestAFormIsNamedByItsFunction`, `TestAVariadicFunctionIsCalled`,
  `TestARefusalOfOptionsAtAStepIsStated`, `TestAWritersReasonGivenAsASyntaxRefusalIsStated`,
  `TestTheCaseOfAPlantThatNamesAFaultMayFail`, `TestACopyKeepsTheModeOfEachFile`,
  `TestEachWritePlantOfTheHubFailsTheMadeUpReaderByItsHold`, `TestARowOfNoIndexIsNoPlantOfAnIndex`,
  `TestAnEntryUnderNoOptionIsHeldToTheStandardFormat`,
  `TestAnAccessorOfFieldsIsCountedAndASetAsideNamesATest`). Each check of the suite's files and of
  its README, and each statement of the adapter, planted wrong in the made-up hub, is found
  (`TestEachFaultOfTheMadeUpSuiteIsFound`, `TestEachStatementOfTheMadeUpAdapterIsHeld`).
- **Ill-formed octets count one code point a maximal subpart, as Table 3-7 reads them**, over every
  sequence of one and two octets, of three led by 80 or more, and the edges of four, and in every
  window of a long text (`TestEverySequenceOfOneAndTwoOctetsIsReadAsTheTableReadsIt`,
  `TestEverySequenceOfThreeOctetsLedBy80OrMoreIsReadAsTheTableReadsIt`,
  `TestTheHostAgreesOnEverySequenceOfThreeOctets`,
  `TestSequencesOfFourOctetsAreReadAsTheTableReadsThem`,
  `TestEveryWindowOfALongTextIsReadAsItsOctetsAlone`). The model that holds them is `utf8.Valid`
  and a completion of each prefix, with no table.
- **A bound reads nothing where the length settles it, and otherwise no more than the code points
  before the one that decides**; an index, a refusal and a quotation read as far as their answer
  needs, and a count reads every octet (`TestAReadReadsNoFurtherThanItsAnswerNeeds`,
  `TestACheckReadsNoFurtherThanItsFault` (of the scan alone),
  `TestACheckReadsNoMoreThanFourWordsPastItsFault` (of `Check`, which asks the host first, and the
  host reads ahead of a fault by four words),
  `TestAQuotationReadsFortyCodePointsAndNoMore`,
  `TestAnIndexOfUTF16UnitsReadsAsFarAsTheCodePointThatHoldsIt`, `TestACountReadsEveryOctet`), by
  memory that faults and not by a clock, with the guard itself held
  (`TestTheGuardHoldsWhereATextIsReadPast`).
- **The bounds and the indexes agree with the count at every limit and every place**
  (`TestTheBoundsAgreeWithTheCountAtEveryLimit`, `TestTheIndexesAgreeWithWhereEachCodePointStarts`,
  `TestTheUTF16UnitsAgreeWithGoForTextThatIsUTF8`).
- **The escaped set is the hub's**, over every code point
  (`TestEveryCodePointIsEscapedWhereTheHubsSetSays`, `TestTheSurrogatesAreEscaped`,
  `TestTheTableIsSortedAndMerged`), the form of an escape (`TestTheFormOfAnEscape`), Go's own tables
  (`TestTheSetIsWhatTheHostsTablesHold`), and in CI `scripts/generate-escapes.py --check`.
- **A quotation shows 40 code points** and dots where more follow, and octets that are no UTF-8 are
  quoted by their subparts (`TestAQuotationShowsFortyCodePointsAndDotsWhereMoreFollow`,
  `TestOctetsThatAreNoUTF8AreQuotedAsTheirSubparts`).
- **A count, a bound, an index and a verdict allocate nothing, refused or not; a refused `Check`
  allocates its error alone, 24 bytes (16 on 32 bits); a quotation, an escape and a name allocate
  once, at the size they keep, and an escape holds at most six octets for each octet read**
  (`TestWhatTheLibraryReadsAllocatesNothing`, `TestARefusedDecodeAllocatesTheErrorAlone`,
  `TestWhatTheLibraryWritesAllocatesOnceAtItsSize`).
- **A refusal says what it says and holds nothing of the text.** Each message and each way of
  printing it is compared whole (`TestEachRefusalSaysWhatAndWhere`, `TestOutOfRangeSaysSo`,
  `TestTheNamesOfTheReasons`). `TestNoRefusalHoldsAnyOfTheInput` makes the 462 refusals of every
  path that refuses (`Check`, `CheckString`, a window of octets, the six index functions at three
  indexes outside a text, and `CodePointName`) from three surrounds of each fault, which differ in
  every character and octet outside it and beside it. It holds three things: each refusal prints
  as the message of its reason, index and length, in `Error` and in `%v`, `%+v`, `%s`, `%#v` and
  `%q`, so that anything added to it fails, an octet in any base or a neighbour of the fault among
  them; each prints the same from each surround; and none holds a marker word, a letter of one, a
  character beyond ASCII or a byte past 7F, and none has a cause, joined errors or a `Cause`.
  `TestTheCheckForTheInputSeesIt` holds that those words are found. A `*SyntaxError` holds three
  integers and no method but `Error`
  (`TestASyntaxErrorHoldsThreeIntegersAndNothingElse`). Every path that can answer an error,
  which is a function, a method of an exported type, or a variable that holds a function, with a
  result that is an error or a type that implements one, is asked
  (`TestEveryFunctionThatRefusesIsAsked`, over the types of the package, and
  `TestTheSearchForWhatRefusesFindsEachForm`, over each form of it). What the library returns is
  the caller's (`TestWhatTheLibraryReturnsIsNotTheCallers`). `ErrOutOfRange` is a constant, so no
  caller can assign it and make `errors.Is` false for the rest of the program
  (`TestErrOutOfRangeIsAConstantEveryRefusalAnswers`).
- **A caller's text stays on its caller's stack through every call**: a short `string(b)` and an
  array of its own cost no allocation, from another package as well. Every exported function that
  takes a text (a `string` or a `[]byte`) is marked `//go:noinline`, since inlined across a package
  it takes the text to the heap, and a build with a profile (PGO) inlines what the compiler leaves
  alone without one. The mark is held in the source
  (`TestEveryExportedFunctionThatTakesATextIsNotInlined`) and by allocations
  (`TestACallersTextStaysWhereItIs`, `TestAQuotationKeepsNoneOfACallersText`). A new exported
  function of the kind is marked and added to the allocation tests, and `go build -gcflags=-m` of a
  caller says `does not escape`.
- **No escaped code point is past U+FFFFF**, so an escape is of four digits or of five in braces
  (`TestNoEscapedCodePointIsPastUFFFFF`).
- **No value that a caller can reach is shared and changes**: the many goroutines of
  `TestTheLibraryIsSafeForManyGoroutines`, under `go test -race`.
- **The exports are exactly the surface, each of its kind**: no alias, the error a pointer's and
  returned itself, the fields of the refusal exactly, and no dependency
  (`TestThePublicSurface`, `TestTheKindOfEachName`, `TestNoDependency`).
- **The README's examples are run** (`TestReadmeExamplesAreRun`), and what it says of Go's own reads
  was run (`host_test.go`).
- **What a Go string that is no UTF-8 answers is the owner's decision of 2026-12-15**
  (`TestAStringThatIsNoUTF8`).
