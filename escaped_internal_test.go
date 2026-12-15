package units

import (
	"strings"
	"testing"
	"unicode"
)

// The table is sorted, and no two ranges overlap or touch, which the search relies on.
func TestTheTableIsSortedAndMerged(t *testing.T) {
	if len(escapedRanges) != 30 {
		t.Errorf("the table holds %d ranges", len(escapedRanges))
	}
	for i, r := range escapedRanges {
		if r.low > r.high || r.high > unicode.MaxRune {
			t.Errorf("range %d is %X to %X", i, r.low, r.high)
		}
		if i > 0 && r.low <= escapedRanges[i-1].high+1 {
			t.Errorf("range %d, %X to %X, follows %X to %X too close", i, r.low, r.high,
				escapedRanges[i-1].low, escapedRanges[i-1].high)
		}
	}
}

// The surrogates are escaped, which no public read reaches: a Go string holds none, and each octet
// of an encoded one is a maximal subpart written as U+FFFD.
func TestTheSurrogatesAreEscaped(t *testing.T) {
	for r := rune(0xD7FF); r <= 0xE000; r++ {
		if want := r != 0xD7FF && r != 0xE000; escaped(r) != want {
			t.Errorf("escaped(%U) is %v", r, escaped(r))
		}
	}
}

// The set is the invisible code points of the host's Unicode tables, as the hub's second means
// holds it too: the controls, format characters, surrogates, line and paragraph separators, the
// other default ignorable code points and the variation selectors, beside the quote and the
// backslash, and the ranges Unicode reserves for default ignorable code points. A version of
// Unicode that assigns one outside those ranges fails this test where the table has to change,
// which the hub's contract says a minor release does.
func TestTheSetIsWhatTheHostsTablesHold(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		host := unicode.In(r, unicode.Cc, unicode.Cf, unicode.Cs, unicode.Zl, unicode.Zp,
			unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector) ||
			r == '"' || r == '\\' || r == 0x2065 || 0xFFF0 <= r && r <= 0xFFF8 || 0xE0000 <= r && r <= 0xE0FFF
		if host != escaped(r) {
			t.Fatalf("%U: escaped %v, and the host's tables say %v", r, escaped(r), host)
		}
	}
}

// An escape is four upper-case digits to U+FFFF and five digits in braces beyond, up to U+FFFFF,
// and each width is the bytes written.
func TestTheFormOfAnEscape(t *testing.T) {
	for r, want := range map[rune]string{
		0: `\u0000`, 0x1F: `\u001F`, 0x22: "\\u0022", 0xFEFF: `\uFEFF`, 0xFFFF: `\uFFFF`,
		0x10000: `\u{10000}`, 0x110BD: `\u{110BD}`, 0xE0020: `\u{E0020}`, 0xE0FFF: `\u{E0FFF}`,
		0xFFFFF: `\u{FFFFF}`,
	} {
		var out strings.Builder
		writeEscape(&out, r)
		if got := out.String(); got != want || len(got) != escapeWidth(r) {
			t.Errorf("%U: %q of width %d, want %q", r, got, escapeWidth(r), want)
		}
	}
}

// No escaped code point is past U+FFFFF, so an escape is of four digits or of five in braces, and
// escapeWidth and writeEscape have no form for six. A set that reaches the last planes is a change
// to those, and this is where it is seen.
func TestNoEscapedCodePointIsPastUFFFFF(t *testing.T) {
	if top := escapedRanges[len(escapedRanges)-1].high; top >= 0x100000 {
		t.Errorf("the set reaches %#x, which an escape of five digits cannot write", top)
	}
}
