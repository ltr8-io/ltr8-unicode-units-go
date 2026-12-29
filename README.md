# ltr8-unicode-units-go

Text counted and judged in Unicode's units, for Go: code points, UTF-8 octets and UTF-16 units. It
also quotes text, for a caller's message, with one frozen set of escapes.

It is the Go port of the ltr8-unicode-units project, one library in several languages, whose hub is
[ltr8-io/ltr8-unicode-units](https://github.com/ltr8-io/ltr8-unicode-units). This port's page is
https://ltr8.io/unicode-units/go.

The library holds no Unicode data that changes between versions, so it answers alike on every Go
and moves to no new version of Unicode. It depends on nothing outside Go's standard library, and
holds no `unsafe`.

## Requirements

Go 1.26.0 or later. The module is `ltr8.io/unicode-units` and the package is `units`, so an import
names it:

```
import units "ltr8.io/unicode-units"
```

```
go get ltr8.io/unicode-units@v1.0.1
```

## A first look

```go
// Octets that end inside a character: h, e acute, and half of a euro sign.
octets := []byte("h\xc3\xa9\xe2\x82")

// Each maximal subpart counts one code point, as one U+FFFD stands for it.
fmt.Println(units.CodePoints(octets), utf8.RuneCount(octets))

err := units.Check(octets)
if refusal, ok := errors.AsType[*units.SyntaxError](err); ok {
	fmt.Println(refusal.Reason, refusal.Index, refusal.Length)
}

// A caller whose own message shows what was refused quotes it itself, bounded and escaped. The
// refusal holds none of the octets.
fmt.Println(strconv.QuoteToASCII(units.QuoteBytes(octets)))
// Output:
// 3 4
// TRUNCATED 3 2
// "\"h\u00e9\ufffd\""
```

A text that a caller quotes is quoted at most 40 code points long, each escaped or as itself, with
three dots where more follow:

```go
fmt.Println(units.Quote("say \"hi\"\n"))
fmt.Println(units.Quote("\xe2\x80\xaeevil\x00"))
fmt.Println(units.Quote(strings.Repeat("0123456789", 5)))
// Output:
// "say \u0022hi\u0022\u000A"
// "\u202Eevil\u0000"
// "0123456789012345678901234567890123456789..."
```

A bound reads nothing where the length of the text settles it:

```go
// The length settles most: no octet of a long text is read to say that it is long.
long := strings.Repeat("\xf0\x9f\x98\x80", 1000)
fmt.Println(units.LongerThanCodePoints(long, 999), units.LongerThanCodePoints(long, 1000))
fmt.Println(units.ShorterThanCodePoints(long, 1001), units.ShorterThanCodePoints(long, 1000))
// Output:
// true false
// true false
```

## The public surface

A text is a `string`, with a function for `[]byte` beside each read of any length, as
`unicode/utf8` has. An index counts octets, or code points where its name says so. A `string` may
hold octets that are no UTF-8, as every Go string may, and every function reads it as the text a
decoder makes that writes one U+FFFD for each maximal subpart.

Where Go answers a question exactly, the library exports nothing, and the row names Go's own
expression. The suite holds that expression as it holds the library's.

| Question | Here |
|---|---|
| The code points in the text octets decode to, or in a string | `CodePoints(b []byte) int`, `CodePointsInString(s string) int` |
| The UTF-16 units in the text octets decode to | `UTF16Len(b []byte) int`, `UTF16LenInString(s string) int` |
| The octets of a string's UTF-8 | Go: `len(s)` |
| More than `max` code points | `LongerThanCodePoints(s string, max int64) bool`, `LongerThanCodePointsBytes(b []byte, max int64) bool` |
| Fewer than `min` code points | `ShorterThanCodePoints(s string, min int64) bool`, `ShorterThanCodePointsBytes(b []byte, min int64) bool` |
| More, or fewer, octets of UTF-8 | Go: `int64(len(s)) > max`, `int64(len(s)) < min` |
| Whether octets are UTF-8 | Go: `utf8.Valid(b)`, `utf8.ValidString(s)` |
| Octets that are no UTF-8, refused | `Check(b []byte) error`, `CheckString(s string) error`, which return a `*SyntaxError` |
| The refusal, its reason, its index, its maximal subpart | `SyntaxError{Reason, Index, Length}`; `Reason` is `InvalidStart`, `InvalidContinuation` or `Truncated`, and has `String()`. A minor version may add a reason; a caller that matches every reason keeps a default arm |
| The text octets encode | Go: `string(b)`, after `Check` |
| The quotation of a text or of octets | `Quote(s string) string`, `QuoteBytes(b []byte) string` |
| The escapes of a text or of octets | `Escape(s string) string`, `EscapeBytes(b []byte) string` |
| A code point's name | `CodePointName(codePoint rune) (string, error)` |
| A value that is no code point, an index outside its text | `ErrOutOfRange`, a constant, found by `errors.Is` and `==` |
| The UTF-16 index of a code point of a string | `UTF16Index(s string, cp int) (int, error)` |
| The code-point index of a UTF-16 unit of a string | `CodePointIndexOfUTF16(s string, i int) (int, error)` |
| The octet index of a code point of octets | `ByteIndex(b []byte, cp int) (int, error)`, `ByteIndexInString(s string, cp int) (int, error)` |
| The code-point index of an octet | `CodePointIndex(b []byte, i int) (int, error)`, `CodePointIndexInString(s string, i int) (int, error)` |
| The four steps over UTF-16 indexes | none: declared `utf16_steps` |
| The first lone surrogate of a text | none: a `string` holds none |

A limit is an `int64`, so that every limit of the suite to 2^53 - 1 is asked on a platform where an
`int` has 32 bits. A limit below zero is answered, as arithmetic answers it: every text is longer,
none is shorter. An index inside a character answers the start of the character it falls in. A
refusal holds nothing of the input, and is safe to log. Its message states the reason, the index and
a length, and holds no character and no octet of the text or octets refused, quoted or otherwise,
and the refusal keeps no decoder's error, as its cause or otherwise, that names one. A caller that
shows the input quotes it itself: `Quote` is the caller's tool, and no refusal uses it. An error
that states an argument the caller gave, an index, a limit or a code point, is outside the rule:
only the input text and octets are in it. Nothing is wrapped: `Check` returns the `*SyntaxError`
itself, which holds three integers, and an index or a code point out of range returns
`ErrOutOfRange` itself, which no caller can assign.

## Conformance

The hub's conformance suite is asked of the library case by case, by the reader of case format
version 3 in `hubsuite/`, at the commit that `scripts/fetch-references.sh` pins. Its
`adapter_test.go` states the library as the reader asks it; every other file of `hubsuite/` is the
same in every Go port of the family. The port declares that it lacks three capabilities, and the
hub's `docs/differences.md` says why:

| Declaration | Cases it marks | Why |
|---|---:|---|
| `lone_surrogates` | 2,342 | a Go `string` holds a lone surrogate only as the three octets `ED A0 80`, which are no UTF-8 and three maximal subparts |
| `utf16_steps` | 1,552 | the steps read a UTF-16 index, and an index here counts octets |
| `first_lone_surrogate` | 243 | a `string` holds none to find |

A case that two declarations mark is skipped once: 2,993 of 11,535 are skipped, 2,342 for
`lone_surrogates`, 548 more for `utf16_steps` and 103 more for `first_lone_surrogate`, counted for
the first that marks each, and 8,542 run. All 8,542 pass, 4,539 of them of octets. The port declares
no `negative_options`, since an `int` and an `int64` hold every option of the suite, and the cases
that state one below 0 run.

## Rules a newcomer meets

- **Ill-formed octets count one code point for each maximal subpart**, as section 3.9 of the Unicode
  Standard writes one U+FFFD for each. `E2 82 41` is two code points, the second `A`. Go's
  `utf8.RuneCount`, a `for range` over a string and `[]rune(s)` count one for each octet that is no
  UTF-8, which is three, and `bytes.ToValidUTF8` puts one U+FFFD for a run of bad octets of any
  length. `utf8.Valid` and the place where `utf8.DecodeRune` first gives a width of 1 are exact, and
  the reason and the length of the subpart are the library's own scan of Table 3-7.
- **A string that is no UTF-8 is read as its octets are.** The owner decided on 2026-12-15 what
  `utf8-octets` and the UTF-16 formats answer for such a string: the octets of its UTF-8 are its
  length, `len(s)`, and its UTF-16 units are those of the text a decoder that writes one U+FFFD for
  each maximal subpart makes. `UTF16LenInString("\xff")` is 1, and
  `UTF16LenInString("\xff\U0001F600")` is 3, since a character from U+10000 is two units.
- **The quotation is not `strconv.Quote` or `unicode.IsPrint`.** They escape every unassigned code
  point, and Go's `unicode` tables move with each Go: `strconv.Quote` escapes 959,060 code points
  that the frozen set writes as themselves on Go 1.26, which holds Unicode 15.0, and 948,445 on Go
  1.27, which holds 17.0. The escaped set is frozen: the controls, `"` and `\`, U+2028 and U+2029,
  the surrogates, the format characters of Unicode 16.0, the other default ignorable code points,
  and the ranges Unicode reserves for them. Every other code point is written as itself, so that
  every port and every Go quotes alike at one version. `escaped.go` is generated from the hub's
  table by `scripts/generate-escapes.py`, 30 ranges once those that touch are joined, and CI holds
  the file to the hub's table. A test holds the set to Go's own tables, so that a version of
  Unicode that assigns an invisible code point outside the reserved ranges is seen.
- **A quotation shows 40 code points**, then `...` where more follow, and reads no more of the text.
- **A bound reads no more than it needs.** A text of `max` octets or fewer is no longer than `max`
  code points, and one of more than `4 * max` octets is longer: the length settles both, and no
  octet is read. Any other is read as far as the code point before the one that decides. Tests of
  every bound, index and quotation read the text over memory that faults, and say how far each
  reads.
- **The host answers what it answers exactly, and the library asks it first.** `len(s)`,
  `utf8.Valid` and `string(b)` are exact, and are what the table names. `Check`, `CodePoints` and
  `UTF16Len` ask `utf8.Valid`; where the text is UTF-8 that is the whole of `Check`, and the counts
  add a tally of its continuation octets, eight at a time, which is faster than the host's
  `utf8.RuneCount` by itself. Only text that is refused is read again by the library's own scan of
  Table 3-7, to find the reason and the place of a refusal, or to count its maximal subparts. A
  caller who needs the verdict alone may ask `utf8.Valid`, and saves a call.
- **`encoding/json` gives U+FFFD** for an octet that is no UTF-8 in a string that it reads, so a
  text that a caller unmarshals reaches this library as another text than the one written. A caller
  who wants to refuse such text asks `Check` of the octets before they are unmarshalled.
- **Indexes count octets**, and `UTF16Index` and `CodePointIndexOfUTF16` convert to and from UTF-16
  units, which the Language Server Protocol counts by default.
- **A value that is no code point is refused** by `CodePointName` with `ErrOutOfRange`: a `rune`
  holds a surrogate, which is named as any other, and values past U+10FFFF or below 0, which are
  not.

## What it costs

Measured by `go run ./examples/dearest`, which searches each shape of input for the dearest: each
range of the escape set at both ends, each width of character, runs of each fault, and each width
with a fault at its end. Each figure is, of the dearest shape, the least of 30 samples of at least 2
ms, divided by the octets of the text and not by the octets a call reads. A bound and an index are
asked near the count of code points, where they read nearly all of the text, and not at a quarter of
it, which a bound settles without reading. The figures are of an Apple M-series machine, and a run
varies by a tenth and now and then by more. The program fails where any shape it tries is dearer
than twice the figure, so that another machine's clock does not fail it. A test asserts the
allocations, which are exact.

| Call | Time, at most | Dearest input | Allocates |
|---|---|---|---|
| `CodePoints` | 4 ns an octet | a run of `FF` or `F5`, the library's own scan | nothing |
| `UTF16Len` | 5 ns an octet | a run of `F5` or `FF` | nothing |
| `Check`, refused or not | 3 ns an octet | four-octet characters and a fault at the end: the host's pass and the scan | the error, 24 bytes (16 where an int has 32 bits), when it refuses |
| `LongerThanCodePoints`, `ShorterThanCodePoints` | 4 ns an octet | a run of `F5` or `FF`, asked at the count | nothing |
| `UTF16Index`, `ByteIndex` | 5 and 4 ns an octet | a run of `F5`, asked at the count | nothing |
| `CodePointIndex` | 4 ns an octet | a run of `F5` or `FF` | nothing |
| `CodePointIndexOfUTF16` | 5 ns an octet | a run of `F5` or `FF` | nothing |
| `Escape` | 30 ns an octet | a run of faults of one or two octets, `F4 90`, `F0 80`, `F5` | one `string` |
| `Quote` | 2,200 ns a call | any of the escaped: it reads 40 code points and writes at most 365 octets | one `string` |
| `CodePointName` | 20 ns a call | any | one `string` of 8 bytes |

Text that is UTF-8 is the cheap case: `Check` is `utf8.Valid`, which reads ASCII at tens of
gigabytes a second, and the counts add a tally of about 5 GB a second. Text that is refused is the
dear one, since it is read by the host to its first fault and then by the scan, so **a refusal costs
at most the host's pass to the fault plus the library's scan**, and not the same as an accepted
text. The scan reads no further than the fault, and the host's pass no further than four machine
words past it, which tests hold of each over memory that faults.

Memory is the `string` of `Escape` and nothing else, written in one allocation of the size counted
first: **at most six octets for each octet read**, at U+0000, one octet written as `\u0000`, and
Go's allocator rounds a size up to its next class, which for a small size is a good part more: a
quotation of 33 octets takes 48, and one of 9 takes 16. A quotation is at most 365 octets. A refused
`Check` allocates its error and nothing more. The allocation test asserts each figure of this table.

A call allocates nothing of a caller's text and holds it nowhere: a caller's short `string(b)`, or
an array of its own, stays on its stack through every call of the library, from another package as
well (`TestACallersTextStaysWhereItIs`). Each exported function that takes a text is not inlined, so
that it does not take the caller's text to the heap, in a build with a profile (PGO) as well. It
costs one call, up to about half a nanosecond, measured on a text of 8 octets and none that shows on
a text of 1,000.

## Building

```bash
./scripts/fetch-references.sh
test -z "$(gofmt -l .)"
go mod tidy -diff
go vet ./...
python3 -I scripts/generate-escapes.py --check
go test ./...
go test -race ./...
go test -run '^$' -fuzz FuzzRead -fuzztime 30s -fuzzminimizetime 10x .
GOARCH=386 go test ./...
```

`CLAUDE.md` lists them with what each holds. `LTR8_HUB_UNICODE_UNITS` names another checkout of the
hub, so that the library is tested on a change to the suite before the pin moves.
`scripts/plant-breaks.py` plants breaks in a copy of the library and names the tests that catch
each.

## Issues and contributions

This repository is the Go port of the ltr8-unicode-units project, whose hub is
[ltr8-io/ltr8-unicode-units](https://github.com/ltr8-io/ltr8-unicode-units). The ports agree on
`MAJOR.MINOR`, and the patch is each port's own. This port's page is
https://ltr8.io/unicode-units/go.

A problem with this library is reported at the hub's
[issues](https://github.com/ltr8-io/ltr8-unicode-units/issues); this repository takes no issues.
Pull requests are not accepted here: the ports must answer alike, so a change is made by the project
across every port at once, from an issue at the hub. The policy is the hub's
[CONTRIBUTING.md](https://github.com/ltr8-io/ltr8-unicode-units/blob/main/CONTRIBUTING.md).

## Origin

Written for [TSON](https://tson.io) (Typed Schema Object Notation), whose texts are bounded in code
points and UTF-8 octets. The TSON implementations for Java and TypeScript prepared the family of
ltr8 libraries, and this port was written from the hub's contract and its conformance suite, and
from what Go's own standard library answers. It knows nothing of TSON and is useful without it.

## Licence

Copyright (c) 2026, [Litterat Pty Ltd](https://litterat.io).

Apache License 2.0; see [LICENSE](LICENSE).
