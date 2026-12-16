package units

import (
	"strings"
	"unicode/utf8"
)

// quoted is how many code points a quotation keeps before it writes its dots.
const quoted = 40

// escaped is whether a quotation escapes the code point r, by the set that the hub's contract
// freezes. The table is generated from it, and asks the host's Unicode tables nothing.
func escaped(r rune) bool {
	if r < 0x80 { // The common case, with no search.
		return r < 0x20 || r == '"' || r == '\\' || r == 0x7F
	}
	lo, hi := 0, len(escapedRanges)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		switch {
		case r > escapedRanges[mid].high:
			lo = mid + 1
		case r < escapedRanges[mid].low:
			hi = mid
		default:
			return true
		}
	}
	return false
}

const upperHex = "0123456789ABCDEF"

// escapeWidth is the bytes that the escape of r takes: \uXXXX for a code point up to U+FFFF, and
// \u{ with five digits and } beyond. No escaped code point is past U+FFFFF, which a test holds, so
// there is no escape of six digits.
func escapeWidth(r rune) int {
	if r <= 0xFFFF {
		return 6
	}
	return 9
}

// writeEscape writes the escape of r: \u and four upper-case digits up to U+FFFF, and \u{, five
// digits and } beyond.
func writeEscape(out *strings.Builder, r rune) {
	if r <= 0xFFFF {
		out.WriteString(`\u`)
		for shift := 12; shift >= 0; shift -= 4 {
			out.WriteByte(upperHex[r>>shift&0xF])
		}
		return
	}
	out.WriteString(`\u{`)
	for shift := 16; shift >= 0; shift -= 4 {
		out.WriteByte(upperHex[r>>shift&0xF])
	}
	out.WriteByte('}')
}

// write is the escape of the first limit code points of s, or of every one where limit is below 0,
// with the quotes and the dots of a quotation where quoted is set. It makes one allocation, of the
// size of its answer: a first pass reads the code points to find it, and a second writes them. It
// reads the first limit code points and no octet of the next: the dots need to know only that
// octets remain.
func write[S octets](s S, limit int, quote bool) string {
	size, end, more := 0, 0, false
	for n := 0; end < len(s); n++ {
		if n == limit {
			more = true
			break
		}
		r, w := next(s, end)
		if escaped(r) {
			size += escapeWidth(r)
		} else {
			size += utf8.RuneLen(r)
		}
		end += w
	}
	if quote {
		size += 2
		if more {
			size += 3
		}
	}
	var out strings.Builder
	out.Grow(size)
	if quote {
		out.WriteByte('"')
	}
	for i := 0; i < end; {
		r, w := next(s, i)
		switch {
		case escaped(r):
			writeEscape(&out, r)
		case r < 0x80:
			out.WriteByte(byte(r))
		default:
			out.WriteRune(r)
		}
		i += w
	}
	if quote {
		if more {
			out.WriteString("...")
		}
		out.WriteByte('"')
	}
	return out.String()
}

// Escape is the escapes that a quotation writes of the text s, with no quotes and no bound: each
// code point written as itself, or as \uXXXX, or as \u{X} beyond U+FFFF, by the set that the hub
// freezes, the controls, the quote and the backslash and the invisible characters among them.
// Where s holds octets that are no UTF-8, each maximal subpart is one U+FFFD, written as itself.
//
//go:noinline
func Escape(s string) string { return write(s, -1, false) }

// EscapeBytes is Escape of the text that the UTF-8 octets b decode to.
//
//go:noinline
func EscapeBytes(b []byte) string { return write(b, -1, false) }

// Quote is the quotation of a text for a caller's message: a double quote, the escapes of the
// first 40 code points of s, three dots where more follow, and a double quote. It reads no more of
// s than those 40 code points, so that a message quotes a text of any length at a cost that does
// not depend on it.
//
//go:noinline
func Quote(s string) string { return write(s, quoted, true) }

// QuoteBytes is Quote of the text that the UTF-8 octets b decode to.
//
//go:noinline
func QuoteBytes(b []byte) string { return write(b, quoted, true) }

// CodePointName is the name that the Unicode Standard writes a code point by: U+ and its
// upper-case hexadecimal digits, at least four, as U+0041, U+1F600 and U+10FFFF. A surrogate is
// named as any other is. A value below 0 or past U+10FFFF is no code point, and is refused with
// ErrOutOfRange.
func CodePointName(codePoint rune) (string, error) {
	if codePoint < 0 || codePoint > 0x10FFFF {
		return "", ErrOutOfRange
	}
	var digits [8]byte
	n := len(digits)
	for v := codePoint; v > 0 || len(digits)-n < 4; v >>= 4 {
		n--
		digits[n] = upperHex[v&0xF]
	}
	return "U+" + string(digits[n:]), nil
}
