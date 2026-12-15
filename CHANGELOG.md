# Changelog

What each version of `ltr8.io/unicode-units` changed. The versions are the project's, the same in
every port.

## 1.0.0 - 2026-12-15

The first release.

- Added: the first implementation, in the module `ltr8.io/unicode-units` and the package `units`:
  the code points and UTF-16 units of text and of UTF-8 octets, with each maximal subpart of
  octets that are no UTF-8 one code point; bounds that read no further than their answer needs;
  `Check`, which refuses octets that are no UTF-8 with a reason, an index and the length of the
  maximal subpart; the quotation of a text, for a caller's message, and its escapes, by one frozen
  set; a code point's name; and the conversions between code-point, octet and UTF-16 indexes. Refs
  ltr8-io/ltr8-unicode-units#15.
