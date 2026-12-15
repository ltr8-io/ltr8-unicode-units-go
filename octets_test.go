package units_test

import (
	"errors"
	"math/rand/v2"
	"testing"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// The model of Table 3-7 that the library is held to is written another way: by the host's
// utf8.Valid, with no table. A prefix of octets is admitted where it can be completed to the one
// well-formed sequence, and the maximal subpart at a fault is the longest admitted prefix.

// admitted is whether p, of one to three octets, is a proper prefix of a well-formed sequence. The
// completions try a second octet of 80, 90 and A0, which every row's range holds one of, and
// third and fourth octets of 80.
func admitted(p []byte) bool {
	for total := len(p) + 1; total <= 4; total++ {
		for _, second := range []byte{0x80, 0x90, 0xA0} {
			c := append([]byte(nil), p...)
			if len(c) == 1 {
				c = append(c, second)
			}
			for len(c) < total {
				c = append(c, 0x80)
			}
			if utf8.Valid(c) && utf8.RuneCount(c) == 1 {
				return true
			}
		}
	}
	return false
}

// modelSubpart is the octets of the maximal subpart at the start of rest, which begins no
// well-formed sequence.
func modelSubpart(rest []byte) int {
	for l := min(3, len(rest)); l >= 1; l-- {
		if admitted(rest[:l]) {
			return l
		}
	}
	return 1
}

// modelReason is why the subpart at the start of rest, of length l, is refused.
func modelReason(rest []byte, l int) string {
	switch {
	case !admitted(rest[:1]):
		return "INVALID_START"
	case l == len(rest):
		return "TRUNCATED"
	}
	return "INVALID_CONTINUATION"
}

// model is what the octets b are: the code points and UTF-16 units of the text with each maximal
// subpart one U+FFFD, the starts of each code point, and the first refusal.
type model struct {
	starts []int // The octet where each code point starts.
	units  []int // The UTF-16 units of each.
	peeks  []int // 1 for a subpart that ends where the next octet is not a continuation: it is read too.
	first  *units.SyntaxError
}

func modelOf(b []byte) model {
	var m model
	for i := 0; i < len(b); {
		r, w := utf8.DecodeRune(b[i:])
		u, peek := 1, 0
		if r == utf8.RuneError && w == 1 {
			w = modelSubpart(b[i:])
			if modelReason(b[i:], w) == "INVALID_CONTINUATION" {
				peek = 1
			}
			if m.first == nil {
				reason := map[string]units.Reason{"INVALID_START": units.InvalidStart,
					"INVALID_CONTINUATION": units.InvalidContinuation, "TRUNCATED": units.Truncated}[modelReason(b[i:], w)]
				m.first = &units.SyntaxError{Reason: reason, Index: i, Length: w}
			}
		} else if r >= 0x10000 {
			u = 2
		}
		m.starts = append(m.starts, i)
		m.units = append(m.units, u)
		m.peeks = append(m.peeks, peek)
		i += w
	}
	return m
}

// agrees holds every read of the octets to the model, and fails the test where one differs.
func agrees(t *testing.T, b []byte) {
	t.Helper()
	m := modelOf(b)
	if got := units.CodePoints(b); got != len(m.starts) {
		t.Fatalf("% X: CodePoints %d, want %d", b, got, len(m.starts))
	}
	if got := units.CodePointsInString(string(b)); got != len(m.starts) {
		t.Fatalf("% X: CodePointsInString %d, want %d", b, got, len(m.starts))
	}
	total := 0
	for _, u := range m.units {
		total += u
	}
	if got := units.UTF16Len(b); got != total {
		t.Fatalf("% X: UTF16Len %d, want %d", b, got, total)
	}
	err := units.Check(b)
	if (err == nil) != (m.first == nil) || (err == nil) != utf8.Valid(b) {
		t.Fatalf("% X: Check %v, model %v, host valid %v", b, err, m.first, utf8.Valid(b))
	}
	if err != nil {
		var got *units.SyntaxError
		if !errors.As(err, &got) || *got != *m.first {
			t.Fatalf("% X: Check %v, want %+v", b, err, *m.first)
		}
		if again := units.CheckString(string(b)); again.(*units.SyntaxError) == nil || *again.(*units.SyntaxError) != *m.first {
			t.Fatalf("% X: CheckString %v", b, again)
		}
	}
}

// Every sequence of one octet and of two, which the table's first two columns and every pair of
// leading and second octet reach.
func TestEverySequenceOfOneAndTwoOctetsIsReadAsTheTableReadsIt(t *testing.T) {
	for a := range 256 {
		agrees(t, []byte{byte(a)})
		for b := range 256 {
			agrees(t, []byte{byte(a), byte(b)})
		}
	}
}

// edges are the octets either side of every range of the table, and in the middle of each.
var edges = []byte{0x00, 0x41, 0x7F, 0x80, 0x8F, 0x90, 0x9F, 0xA0, 0xBF, 0xC0, 0xC2, 0xE0, 0xED, 0xEF, 0xF0, 0xF4, 0xF5, 0xFF}

// Every leading octet from 80 with every second octet, and a third at each edge and at random: the
// table is held by an input for each of its rows, and for each of its places.
func TestEverySequenceOfThreeOctetsLedBy80OrMoreIsReadAsTheTableReadsIt(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for lead := 0x80; lead < 0x100; lead++ {
		for second := range 256 {
			for _, third := range edges {
				agrees(t, []byte{byte(lead), byte(second), third})
			}
			agrees(t, []byte{byte(lead), byte(second), byte(rng.IntN(256))})
		}
	}
}

// The host agrees on all 8,388,608 sequences of three octets led by 80 or more: whether they are
// UTF-8, the first fault where they are not, and the count the host makes where the text is UTF-8.
func TestTheHostAgreesOnEverySequenceOfThreeOctets(t *testing.T) {
	var b [3]byte
	valid := 0
	for lead := 0x80; lead < 0x100; lead++ {
		for second := range 256 {
			for third := range 256 {
				b[0], b[1], b[2] = byte(lead), byte(second), byte(third)
				err := units.Check(b[:])
				if ok := utf8.Valid(b[:]); ok != (err == nil) {
					t.Fatalf("% X: host valid %v, Check %v", b, ok, err)
				}
				if err == nil {
					valid++
					if units.CodePoints(b[:]) != utf8.RuneCount(b[:]) {
						t.Fatalf("% X: counts differ", b)
					}
					continue
				}
				// The index is where the host's decoder first gives a width of 1 that is no U+FFFD.
				want := 0
				for want < 3 {
					r, w := utf8.DecodeRune(b[want:])
					if r == utf8.RuneError && w == 1 {
						break
					}
					want += w
				}
				if got := err.(*units.SyntaxError).Index; got != want {
					t.Fatalf("% X: index %d, want %d", b, got, want)
				}
			}
		}
	}
	// Those led by 80 or more that are UTF-8: a character of three octets, 61,440 of them beside
	// the 2,048 surrogates, or one of two octets and an ASCII octet, 1,920 times 128.
	if valid != 61440+1920*128 {
		t.Fatalf("%d of the sequences are UTF-8", valid)
	}
}

// Sequences of four octets: the leading octets that the table gives a narrower range or ends, with
// each later octet at the edges.
func TestSequencesOfFourOctetsAreReadAsTheTableReadsThem(t *testing.T) {
	for _, lead := range []byte{0xE0, 0xED, 0xEF, 0xF0, 0xF1, 0xF4, 0xF5} {
		for _, second := range edges {
			for _, third := range edges {
				for _, fourth := range edges {
					agrees(t, []byte{lead, second, third, fourth})
				}
			}
		}
	}
}

// A text is read in every window of it, as a range of a larger text is: what stands outside a
// window changes no answer, and a window that cuts a sequence reads the octets inside it alone.
func TestEveryWindowOfALongTextIsReadAsItsOctetsAlone(t *testing.T) {
	text := []byte("a\u00e9\u20ac\U0001F600\xe2\x82A\xf0\x9f\x98\xed\xa0\x80\xc0\xaf\xf5\x80\x80\x80\xf4\x90\x80\x80z")
	for from := 0; from <= len(text); from++ {
		for to := from; to <= len(text); to++ {
			agrees(t, text[from:to])
		}
	}
}
