package units

import "unicode/utf8"

// CodePointsInString is the code points in the text s: a text that is UTF-8 holds as many as its
// well-formed sequences, and where s holds octets that are no UTF-8, each maximal subpart of
// section 3.9 counts one, as one U+FFFD. Go's utf8.RuneCountInString counts one for each such
// octet.
//
// Text that is UTF-8 is counted by the host's verdict and a count of its continuation octets;
// text that is not is read again by the library's own scan of Table 3-7.
//
//go:noinline
func CodePointsInString(s string) int {
	if utf8.ValidString(s) {
		return wellFormedCount(s)
	}
	return count(s)
}

// CodePoints is the code points in the text that the UTF-8 octets b decode to, each maximal
// subpart of octets that are no UTF-8 one.
//
//go:noinline
func CodePoints(b []byte) int {
	if utf8.Valid(b) {
		return wellFormedCount(b)
	}
	return count(b)
}

// UTF16Len is the UTF-16 units in the text that the UTF-8 octets b decode to: two for a sequence
// of four octets, and one for every other sequence and each maximal subpart.
//
//go:noinline
func UTF16Len(b []byte) int {
	if utf8.Valid(b) {
		return wellFormedUnits(b)
	}
	return utf16Length(b)
}

// UTF16LenInString is the UTF-16 units in the text s, as UTF16Len counts them in octets: a string
// that holds octets that are no UTF-8 counts one for each maximal subpart.
//
//go:noinline
func UTF16LenInString(s string) int {
	if utf8.ValidString(s) {
		return wellFormedUnits(s)
	}
	return utf16Length(s)
}

// LongerThanCodePoints is whether the text s holds more than max code points, as
// CodePointsInString counts them. A max below 0 is answered, and every text is longer. It reads
// no octet where the length of s settles the answer, and otherwise no more than the first max code
// points.
//
//go:noinline
func LongerThanCodePoints(s string, max int64) bool { return longer(s, max) }

// LongerThanCodePointsBytes is LongerThanCodePoints of the text that the UTF-8 octets b decode to.
//
//go:noinline
func LongerThanCodePointsBytes(b []byte, max int64) bool { return longer(b, max) }

// ShorterThanCodePoints is whether the text s holds fewer than min code points. A min below 0 is
// answered, and no text is shorter. It reads no octet where the length of s settles the answer,
// and otherwise no more than the first min code points.
//
//go:noinline
func ShorterThanCodePoints(s string, min int64) bool { return shorter(s, min) }

// ShorterThanCodePointsBytes is ShorterThanCodePoints of the text that the UTF-8 octets b decode
// to.
//
//go:noinline
func ShorterThanCodePointsBytes(b []byte, min int64) bool { return shorter(b, min) }

// Check is nil where the octets b are UTF-8, and otherwise the *SyntaxError of the first sequence
// that is refused, which holds its reason, its index and the length of its maximal subpart. The
// host's utf8.Valid judges first, and the library's own scan finds the reason and the place of a
// refusal, so a refusal costs the host's pass to the fault and the scan to it.
//
//go:noinline
func Check(b []byte) error {
	if utf8.Valid(b) {
		return nil
	}
	return check(b)
}

// CheckString is Check of the octets of s.
//
//go:noinline
func CheckString(s string) error {
	if utf8.ValidString(s) {
		return nil
	}
	return check(s)
}
