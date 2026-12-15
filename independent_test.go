package units_test

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
	"unicode/utf16"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// samples are texts of every kind that the reads are asked of beyond the suite: UTF-8, octets that
// are no UTF-8, and drawn at random from a fixed seed, with the octets that Table 3-7 cares about.
func samples() []string {
	out := []string{
		"", "a", "h\u00e9llo", "\u20ac", "\U0001F600", "a\u00e9\u20ac\U0001F600", "\xe2\x82A", "\xed\xa0\x80",
		"\xf0\x80\x80\x80", "\xc0\xaf", "\x80", "\xbf", "\xf0\x9f\x98", "ab\xf5\x80\x80\x80z", "\xef\xbf\xbd",
		"\xf4\x90\x80\x80", "\xe0\x80\xe0\x80", "\xe2\x82\xe2\x82\xac",
	}
	rng := rand.New(rand.NewPCG(7, 11))
	alphabet := []string{"a", "z", "\x00", "\u00e9", "\u20ac", "\U0001F600", "\xe2", "\x82", "\xf0", "\x9f", "\x98",
		"\xed", "\xa0", "\xc0", "\xff", "\xf4", "\x90", "\xe0", "\x80", "\xbf"}
	for range 400 {
		var b strings.Builder
		for range rng.IntN(12) {
			b.WriteString(alphabet[rng.IntN(len(alphabet))])
		}
		out = append(out, b.String())
	}
	return out
}

// The bounds are asked at every limit about the count, for each text, and agree with the count,
// which the model makes by decoding.
func TestTheBoundsAgreeWithTheCountAtEveryLimit(t *testing.T) {
	for _, text := range samples() {
		m := modelOf([]byte(text))
		count := int64(len(m.starts))
		b := []byte(text)
		for limit := -3 - count; limit <= count+3; limit++ {
			if got, want := units.LongerThanCodePoints(text, limit), count > limit; got != want {
				t.Fatalf("LongerThanCodePoints(%q, %d) is %v, the count is %d", text, limit, got, count)
			}
			if got, want := units.LongerThanCodePointsBytes(b, limit), count > limit; got != want {
				t.Fatalf("LongerThanCodePointsBytes(%q, %d) is %v, the count is %d", text, limit, got, count)
			}
			if got, want := units.ShorterThanCodePoints(text, limit), count < limit; got != want {
				t.Fatalf("ShorterThanCodePoints(%q, %d) is %v, the count is %d", text, limit, got, count)
			}
			if got, want := units.ShorterThanCodePointsBytes(b, limit), count < limit; got != want {
				t.Fatalf("ShorterThanCodePointsBytes(%q, %d) is %v, the count is %d", text, limit, got, count)
			}
		}
		for _, limit := range []int64{1<<31 - 1, 1 << 31, 1 << 32, 1<<53 - 1, 1<<63 - 1, -1 << 63, -(1<<53 - 1)} {
			if units.LongerThanCodePoints(text, limit) != (count > limit) ||
				units.ShorterThanCodePoints(text, limit) != (count < limit) {
				t.Fatalf("a limit of %d is judged wrongly of %q", limit, text)
			}
		}
	}
}

// The indexes are asked at every place of each text, both ways, and agree with where the model
// finds each code point to start.
func TestTheIndexesAgreeWithWhereEachCodePointStarts(t *testing.T) {
	for _, text := range samples() {
		m := modelOf([]byte(text))
		b := []byte(text)
		count := len(m.starts)
		for cp := -2; cp <= count+2; cp++ {
			want := len(text)
			if 0 <= cp && cp < count {
				want = m.starts[cp]
			}
			for name, f := range map[string]func() (int, error){
				"ByteIndex":         func() (int, error) { return units.ByteIndex(b, cp) },
				"ByteIndexInString": func() (int, error) { return units.ByteIndexInString(text, cp) },
			} {
				got, err := f()
				if cp < 0 || cp > count {
					if err != units.ErrOutOfRange || got != 0 {
						t.Fatalf("%s(%q, %d) is %d, %v", name, text, cp, got, err)
					}
				} else if err != nil || got != want {
					t.Fatalf("%s(%q, %d) is %d, %v, want %d", name, text, cp, got, err, want)
				}
			}
			unitsBefore := 0
			for k := 0; k < min(max(cp, 0), count); k++ {
				unitsBefore += m.units[k]
			}
			got, err := units.UTF16Index(text, cp)
			if cp < 0 || cp > count {
				if err != units.ErrOutOfRange || got != 0 {
					t.Fatalf("UTF16Index(%q, %d) is %d, %v", text, cp, got, err)
				}
			} else if err != nil || got != unitsBefore {
				t.Fatalf("UTF16Index(%q, %d) is %d, %v, want %d", text, cp, got, err, unitsBefore)
			}
		}
		// An octet index rounds down to the start of the code point that holds it, and the end is
		// the count.
		for i := -1; i <= len(text)+1; i++ {
			want := 0
			for k, start := range m.starts {
				if start <= i {
					want = k
				}
			}
			if i == len(text) {
				want = count
			}
			for name, f := range map[string]func() (int, error){
				"CodePointIndex":         func() (int, error) { return units.CodePointIndex(b, i) },
				"CodePointIndexInString": func() (int, error) { return units.CodePointIndexInString(text, i) },
			} {
				got, err := f()
				if i < 0 || i > len(text) {
					if err != units.ErrOutOfRange || got != 0 {
						t.Fatalf("%s(%q, %d) is %d, %v", name, text, i, got, err)
					}
				} else if err != nil || got != want {
					t.Fatalf("%s(%q, %d) is %d, %v, want %d", name, text, i, got, err, want)
				}
			}
		}
		// A UTF-16 index rounds down too, between a pair's halves, and the end is the count.
		total := 0
		for _, u := range m.units {
			total += u
		}
		for i := -1; i <= total+1; i++ {
			want, at := count, 0
			for k, u := range m.units {
				if i < at+u {
					want = k
					break
				}
				at += u
			}
			got, err := units.CodePointIndexOfUTF16(text, i)
			if i < 0 || i > total {
				if err != units.ErrOutOfRange || got != 0 {
					t.Fatalf("CodePointIndexOfUTF16(%q, %d) is %d, %v", text, i, got, err)
				}
			} else if err != nil || got != want {
				t.Fatalf("CodePointIndexOfUTF16(%q, %d) is %d, %v, want %d", text, i, got, err, want)
			}
		}
	}
}

// The UTF-16 units of a text that is UTF-8 are those of Go's own encoder, and an index is that of
// the units before it. The host answers these exactly, and no case of the suite asks it of Go's
// own functions.
func TestTheUTF16UnitsAgreeWithGoForTextThatIsUTF8(t *testing.T) {
	for _, text := range samples() {
		if !utf8.ValidString(text) {
			continue
		}
		points := []rune(text)
		if got, want := units.UTF16LenInString(text), len(utf16.Encode(points)); got != want {
			t.Errorf("UTF16LenInString(%q) is %d, want %d", text, got, want)
		}
		if got, want := units.CodePointsInString(text), utf8.RuneCountInString(text); got != want {
			t.Errorf("CodePointsInString(%q) is %d, want %d", text, got, want)
		}
		for cp := 0; cp <= len(points); cp++ {
			want := len(utf16.Encode(points[:cp]))
			if got, err := units.UTF16Index(text, cp); err != nil || got != want {
				t.Errorf("UTF16Index(%q, %d) is %d, %v, want %d", text, cp, got, err, want)
			}
			if back, err := units.CodePointIndexOfUTF16(text, want); err != nil || back != cp {
				t.Errorf("CodePointIndexOfUTF16(%q, %d) is %d, %v, want %d", text, want, back, err, cp)
			}
			if at, err := units.ByteIndexInString(text, cp); err != nil || at != len(string(points[:cp])) {
				t.Errorf("ByteIndexInString(%q, %d) is %d, %v", text, cp, at, err)
			}
		}
	}
}

// The owner decided on 2026-12-15 what a string that is no UTF-8 answers for the octets of its
// UTF-8 and for its UTF-16 units. It answers its length for the first, as len does, and for the
// second the units of the text that a decoder writing one U+FFFD for each maximal subpart makes,
// where a character from U+10000 is two.
func TestAStringThatIsNoUTF8(t *testing.T) {
	for _, tc := range []struct {
		text         string
		octets       int
		codePoints   int
		utf16        int
		hostRuneCout int
	}{
		{"\xff", 1, 1, 1, 1},
		{"\xe2\x82A", 3, 2, 2, 3},
		{"\xed\xa0\x80", 3, 3, 3, 3},
		{"\xf0\x80\x80\x80", 4, 4, 4, 4},
		{"\xf0\x9f\x98", 3, 1, 1, 3},
		{"\U0001F600\xff", 5, 2, 3, 2},
		{"\xff\U0001F600", 5, 2, 3, 2},
		{"a\xe0\x80b", 4, 4, 4, 4},
		{"\xe0\x80\xe0\x80", 4, 4, 4, 4},
	} {
		if got := len(tc.text); got != tc.octets {
			t.Errorf("len(%q) is %d", tc.text, got)
		}
		if got := units.CodePointsInString(tc.text); got != tc.codePoints {
			t.Errorf("CodePointsInString(%q) is %d, want %d", tc.text, got, tc.codePoints)
		}
		if got := units.UTF16LenInString(tc.text); got != tc.utf16 {
			t.Errorf("UTF16LenInString(%q) is %d, want %d", tc.text, got, tc.utf16)
		}
		if got := utf8.RuneCountInString(tc.text); got != tc.hostRuneCout {
			t.Errorf("the host counts %q as %d, not the %d that the table says", tc.text, got, tc.hostRuneCout)
		}
	}
}

// Every function is asked from many goroutines of the same texts at once, which the race detector
// watches, and each answers as it does alone: nothing in the library is shared and changes.
func TestTheLibraryIsSafeForManyGoroutines(t *testing.T) {
	texts := samples()
	call := func(text string) string {
		b := []byte(text)
		u, uerr := units.UTF16Index(text, 1)
		x, xerr := units.CodePointIndexOfUTF16(text, 1)
		name, nerr := units.CodePointName(rune(len(text)))
		return fmt.Sprint(units.CodePoints(b), units.CodePointsInString(text), units.UTF16Len(b),
			units.UTF16LenInString(text), units.LongerThanCodePoints(text, 3),
			units.ShorterThanCodePointsBytes(b, 3), units.Check(b), units.CheckString(text),
			units.Quote(text), units.QuoteBytes(b), units.Escape(text), units.EscapeBytes(b),
			u, uerr, x, xerr, name, nerr)
	}
	want := make([]string, len(texts))
	for i, text := range texts {
		want[i] = call(text)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i, text := range texts {
				if got := call(text); got != want[i] {
					t.Errorf("%q: %q, alone %q", text, got, want[i])
					return
				}
			}
		})
	}
	wg.Wait()
}

// What the library returns is the caller's: a text it makes does not alias the octets it read, and
// an error holds no slice of them, so that a caller who reuses a buffer changes no answer it gave.
func TestWhatTheLibraryReturnsIsNotTheCallers(t *testing.T) {
	b := []byte("h\u00e9llo\xe2\x82")
	quote, escape, refusal := units.QuoteBytes(b), units.EscapeBytes(b), units.Check(b).Error()
	wantQuote, wantEscape := quote, escape
	for i := range b {
		b[i] = 'X'
	}
	if quote != wantQuote || escape != wantEscape || units.Check([]byte("h\u00e9llo\xe2\x82")).Error() != refusal {
		t.Error("an answer changed with the octets that were read")
	}
	if strings.Contains(quote, "X") || strings.Contains(escape, "X") || strings.Contains(refusal, "X") {
		t.Error("an answer holds the new octets")
	}
}
