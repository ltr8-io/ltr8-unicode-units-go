// Package units counts and judges text in Unicode's units, which are code points, UTF-8 octets and
// UTF-16 units, and quotes a text for a caller's message.
//
// It is the Go port of ltr8-unicode-units, whose hub is https://github.com/ltr8-io/ltr8-unicode-units.
// It holds no Unicode data that changes between versions, depends on nothing outside Go's
// standard library, and answers as every port does at one version.
//
// A text is a string, with a function for []byte beside each read of any length, as unicode/utf8
// has. An index counts octets, as Go's do, and where a function takes or answers a code point's
// index it says so. A string that holds octets that are no UTF-8, as every Go string may, is
// read as octets of UTF-8 are: each maximal subpart of Unicode section 3.9 is one U+FFFD.
//
// Go's own answers where they are exact are not wrapped. len(s) is the octets of a text's UTF-8,
// and utf8.Valid and utf8.ValidString say whether octets are UTF-8. Go's utf8.RuneCount and a range
// over a string count one code point for each octet that is no UTF-8, where this package counts
// one for each maximal subpart.
package units
