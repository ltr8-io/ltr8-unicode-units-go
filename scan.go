package units

import "math/bits"

// Each exported function that takes a text is marked //go:noinline. Inlined into another package, a
// call of a generic body becomes a call of the body's shape, whose escape facts that package does
// not have, so the text leaks: a caller's string(b) of a short text then moves from its stack to
// the heap, one allocation a call. A build with a profile (PGO) gives a hot call a larger inlining
// budget, so the compiler's own limit is no guard. Marked, a call is a call of the wrapper and a
// call of the same body, and the text stays where it is. TestACallersTextStaysWhereItIs holds that
// by allocations, and TestEveryExportedFunctionThatTakesATextIsNotInlined holds the mark in the
// source, whatever the compiler or the profile.

// octets is what the library reads: a string or a slice of bytes, which hold the same octets.
type octets interface{ ~string | ~[]byte }

// sequence reads the sequence or the maximal subpart at s[i], with i inside s. It answers the
// octets of it and, where they are no UTF-8, why: the zero Reason where they are well-formed.
//
// It is Table 3-7 of the Unicode Standard, section 3.9, one octet at a time from the left, each
// against the range that the table gives it there. Go's unicode/utf8 answers whether octets are
// UTF-8 and where the first fault is, and no more: its decoder gives a width of 1 at every fault.
func sequence[S octets](s S, i int) (n int, reason Reason) {
	lead := s[i]
	var need int
	lo, hi := byte(0x80), byte(0xBF) // The range of the second octet.
	switch {
	case lead < 0x80:
		return 1, 0
	case lead < 0xC2: // 80 to BF only continue a sequence, and C0 and C1 are overlong.
		return 1, InvalidStart
	case lead < 0xE0:
		need = 2
	case lead == 0xE0:
		need, lo = 3, 0xA0
	case lead == 0xED:
		need, hi = 3, 0x9F
	case lead < 0xF0:
		need = 3
	case lead == 0xF0:
		need, lo = 4, 0x90
	case lead < 0xF4:
		need = 4
	case lead == 0xF4:
		need, hi = 4, 0x8F
	default: // F5 to FF.
		return 1, InvalidStart
	}
	for k := 1; k < need; k++ {
		if i+k >= len(s) {
			return k, Truncated
		}
		if c := s[i+k]; c < lo || c > hi {
			return k, InvalidContinuation
		}
		lo, hi = 0x80, 0xBF // The third and the fourth octet.
	}
	return need, 0
}

// next reads the code point at s[i], with i inside s, and the octets it takes: a maximal subpart
// is one U+FFFD.
func next[S octets](s S, i int) (r rune, n int) {
	n, reason := sequence(s, i)
	if reason != 0 {
		return replacement, n
	}
	switch n {
	case 1:
		return rune(s[i]), 1
	case 2:
		return rune(s[i]&0x1F)<<6 | rune(s[i+1]&0x3F), 2
	case 3:
		return rune(s[i]&0x0F)<<12 | rune(s[i+1]&0x3F)<<6 | rune(s[i+2]&0x3F), 3
	}
	return rune(s[i]&0x07)<<18 | rune(s[i+1]&0x3F)<<12 | rune(s[i+2]&0x3F)<<6 | rune(s[i+3]&0x3F), 4
}

// replacement is U+FFFD, which stands for each maximal subpart.
const replacement = '\ufffd'

// units16 is the UTF-16 units of the code point that a sequence of n octets is, or a subpart is:
// two for a well-formed sequence of four, and one for every other.
func units16(n int, reason Reason) int {
	if n == 4 && reason == 0 {
		return 2
	}
	return 1
}

// count is the code points of the text that s decodes to, one for each maximal subpart.
func count[S octets](s S) int {
	n := 0
	for i := 0; i < len(s); n++ {
		if s[i] < 0x80 {
			i++
			continue
		}
		w, _ := sequence(s, i)
		i += w
	}
	return n
}

// utf16Length is the UTF-16 units of the text that s decodes to.
func utf16Length[S octets](s S) int {
	n := 0
	for i := 0; i < len(s); {
		if s[i] < 0x80 {
			i++
			n++
			continue
		}
		w, reason := sequence(s, i)
		i += w
		n += units16(w, reason)
	}
	return n
}

// check finds the first octet that is no UTF-8, or answers nil.
func check[S octets](s S) error {
	for i := 0; i < len(s); {
		if s[i] < 0x80 {
			i++
			continue
		}
		w, reason := sequence(s, i)
		if reason != 0 {
			return &SyntaxError{Reason: reason, Index: i, Length: w}
		}
		i += w
	}
	return nil
}

// longer is whether s decodes to more than max code points. A text of n octets holds from n/4,
// rounded up, to n of them, which settles the answer without a read where max is outside that;
// otherwise it reads until the count is past max, and no further.
func longer[S octets](s S, max int64) bool {
	n := int64(len(s))
	switch {
	case max < 0:
		return true
	case n <= max:
		return false
	case (n+3)/4 > max:
		return true
	}
	var seen int64
	for i := 0; i < len(s); {
		seen++
		if seen > max {
			return true
		}
		if s[i] < 0x80 {
			i++
			continue
		}
		w, _ := sequence(s, i)
		i += w
	}
	return false
}

// shorter is whether s decodes to fewer than min code points. It reads until the count is min,
// and no further, where the length does not settle it.
func shorter[S octets](s S, min int64) bool {
	n := int64(len(s))
	switch {
	case min <= 0:
		return false
	case n < min:
		return true
	case (n+3)/4 >= min:
		return false
	}
	var seen int64
	for i := 0; i < len(s); {
		if seen++; seen == min {
			return false
		}
		if s[i] < 0x80 {
			i++
			continue
		}
		w, _ := sequence(s, i)
		i += w
	}
	return true
}

// load is the eight octets of s from i, as one little-endian word. The compiler makes one load of
// it, for a string and for a slice alike.
func load[S octets](s S, i int) uint64 {
	_ = s[i+7]
	return uint64(s[i]) | uint64(s[i+1])<<8 | uint64(s[i+2])<<16 | uint64(s[i+3])<<24 |
		uint64(s[i+4])<<32 | uint64(s[i+5])<<40 | uint64(s[i+6])<<48 | uint64(s[i+7])<<56
}

// tally is the octets of s that continue a sequence (80 to BF) and the octets that lead one of
// four octets (F0 to FF), a word of eight at a time. Of octets that are UTF-8 they are all there
// is to know: the code points are the octets less the first, and the UTF-16 units are those and
// the second. Of octets that are not UTF-8 they say nothing, so the caller has judged them first.
func tally[S octets](s S) (continuations, fours int) {
	const high = 0x8080808080808080
	i := 0
	for ; i+8 <= len(s); i += 8 {
		x := load(s, i)
		// A continuation has bit 7 set and bit 6 clear. A lead of four has bits 7, 6, 5 and 4 set,
		// which no octet of UTF-8 above F4 has.
		continuations += bits.OnesCount64(x & ^(x << 1) & high)
		fours += bits.OnesCount64(x & (x << 1) & (x << 2) & (x << 3) & high)
	}
	for ; i < len(s); i++ {
		c := s[i]
		if c&0xC0 == 0x80 {
			continuations++
		}
		if c >= 0xF0 {
			fours++
		}
	}
	return continuations, fours
}

// wellFormedCount is the code points of octets that are UTF-8.
func wellFormedCount[S octets](s S) int {
	continuations, _ := tally(s)
	return len(s) - continuations
}

// wellFormedUnits is the UTF-16 units of octets that are UTF-8.
func wellFormedUnits[S octets](s S) int {
	continuations, fours := tally(s)
	return len(s) - continuations + fours
}
