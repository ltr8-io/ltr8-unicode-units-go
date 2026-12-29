# Changelog

What each version of `ltr8.io/unicode-units` changed. Its `MAJOR.MINOR` is the project's, the same
in every port; its patch is this port's own.

## Unreleased

- The hub's suite is asked by the shared reader of version 3 of the case format, in `hubsuite/`, of
  tests alone, and each function of octets is the form of octets of its read; the library is
  unchanged. Version 3 of the case format is ltr8-io/ltr8-io-standards#102.

## 1.0.1 - 2026-12-16

- Fixed: a caller's text no longer moves to the heap through any exported function that takes a
  text: the bounds, `CodePoints`, `CodePointsInString`, `UTF16Len`, `UTF16LenInString`, `Check`,
  `CheckString`, `UTF16Index`, `CodePointIndexOfUTF16`, `ByteIndex`, `ByteIndexInString`,
  `CodePointIndex`, `CodePointIndexInString`, `Escape`, `EscapeBytes`, `Quote` and `QuoteBytes`.
  Called from another package, each could be inlined into a call of a generic body whose escape
  facts that package lacks, so a short `string(b)` or an array on the caller's stack cost one
  allocation a call. Each is now a call, which costs up to about half a nanosecond, and no text of a
  caller escapes. This holds in a build with a profile (PGO) as well, which gives a hot call a
  larger inlining budget. The interface is unchanged. Refs ltr8-io/ltr8-unicode-units#31.

## 1.0.0 - 2026-12-15

The first release.

- Added: the first implementation, in the module `ltr8.io/unicode-units` and the package `units`:
  the code points and UTF-16 units of text and of UTF-8 octets, with each maximal subpart of
  octets that are no UTF-8 one code point; bounds that read no further than their answer needs;
  `Check`, which refuses octets that are no UTF-8 with a reason, an index and the length of the
  maximal subpart; the quotation of a text, for a caller's message, and its escapes, by one frozen
  set; a code point's name; and the conversions between code-point, octet and UTF-16 indexes. Refs
  ltr8-io/ltr8-unicode-units#15.
