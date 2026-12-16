//go:build !race

// The race detector changes what the allocator does, so these counts are of the build without it.

package units_test

import (
	"testing"

	units "ltr8.io/unicode-units"
)

var sinkStr string

// What a caller holds, as a variable and not a constant, so that each read below makes its own
// string(b) or its own buffer.
var (
	callersText = []byte("abé€\U0001F600cdefgh")           // 17 octets and 11 code points.
	callersBad  = []byte("ab\xe2\x82cdefghijklmnopqrstuv") // 24 octets, and no UTF-8.
)

// A caller that writes string(b) of a short text has the string on its stack, as long as no call
// keeps it, and one that holds the octets in an array of its own has them there. A call that leaks
// its argument moves them to the heap, one allocation a read. The bounds are asked of a text
// between the limit and four times it, which they read, since a bound that the length settles reads
// nothing. The escape itself does not depend on a read, only on the shape of the call. The calls
// are made from this package and not the library's, so that a wrapper is inlined across the
// boundary, which is where the leak was.
func TestACallersTextStaysWhereItIs(t *testing.T) {
	good, bad := callersText, callersBad
	for name, f := range map[string]func(){
		"LongerThanCodePoints":    func() { sinkBool = units.LongerThanCodePoints(string(good), 8) },
		"ShorterThanCodePoints":   func() { sinkBool = units.ShorterThanCodePoints(string(good), 12) },
		"LongerThan, not UTF-8":   func() { sinkBool = units.LongerThanCodePoints(string(bad), 8) },
		"ShorterThan, not UTF-8":  func() { sinkBool = units.ShorterThanCodePoints(string(bad), 20) },
		"CodePointsInString":      func() { sinkInt = units.CodePointsInString(string(good)) },
		"CodePointsInString, bad": func() { sinkInt = units.CodePointsInString(string(bad)) },
		"UTF16LenInString":        func() { sinkInt = units.UTF16LenInString(string(good)) },
		"UTF16LenInString, bad":   func() { sinkInt = units.UTF16LenInString(string(bad)) },
		"CheckString":             func() { sinkErr = units.CheckString(string(good)) },
		"UTF16Index":              func() { sinkInt, _ = units.UTF16Index(string(good), 5) },
		"CodePointIndexOfUTF16":   func() { sinkInt, _ = units.CodePointIndexOfUTF16(string(good), 5) },
		"ByteIndexInString":       func() { sinkInt, _ = units.ByteIndexInString(string(good), 5) },
		"CodePointIndexInString":  func() { sinkInt, _ = units.CodePointIndexInString(string(good), 5) },
		"LongerThanCodePointsBytes": func() {
			var a [32]byte
			sinkBool = units.LongerThanCodePointsBytes(a[:copy(a[:], good)], 8)
		},
		"ShorterThanCodePointsBytes": func() {
			var a [32]byte
			sinkBool = units.ShorterThanCodePointsBytes(a[:copy(a[:], good)], 12)
		},
		"CodePoints": func() {
			var a [32]byte
			sinkInt = units.CodePoints(a[:copy(a[:], good)])
		},
		"UTF16Len": func() {
			var a [32]byte
			sinkInt = units.UTF16Len(a[:copy(a[:], good)])
		},
		"Check": func() {
			var a [32]byte
			sinkErr = units.Check(a[:copy(a[:], good)])
		},
		"ByteIndex": func() {
			var a [32]byte
			sinkInt, _ = units.ByteIndex(a[:copy(a[:], good)], 5)
		},
		"CodePointIndex": func() {
			var a [32]byte
			sinkInt, _ = units.CodePointIndex(a[:copy(a[:], good)], 5)
		},
	} {
		if n := testing.AllocsPerRun(100, f); n != 0 {
			t.Errorf("%s allocates %v times", name, n)
		}
	}
}

// A quotation and an escape write one string of their own and keep none of the caller's text, so
// that the one allocation is the answer's.
func TestAQuotationKeepsNoneOfACallersText(t *testing.T) {
	good := callersText
	for name, f := range map[string]func(){
		"Escape": func() { sinkStr = units.Escape(string(good)) },
		"Quote":  func() { sinkStr = units.Quote(string(good)) },
		"EscapeBytes": func() {
			var a [32]byte
			sinkStr = units.EscapeBytes(a[:copy(a[:], good)])
		},
		"QuoteBytes": func() {
			var a [32]byte
			sinkStr = units.QuoteBytes(a[:copy(a[:], good)])
		},
	} {
		if n := testing.AllocsPerRun(100, f); n != 1 {
			t.Errorf("%s allocates %v times, want 1", name, n)
		}
	}
}
