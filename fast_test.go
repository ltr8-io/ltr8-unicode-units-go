package units_test

import (
	"math/rand/v2"
	"testing"
	"unicode/utf8"

	units "ltr8.io/unicode-units"
)

// CodePoints, UTF16Len and Check answer UTF-8 by the host's verdict and a tally of octets by the
// word, and anything else by the library's own scan. Each answer is the scan's, over texts of
// every length to 70 octets, at every alignment, of every width, and with octets changed.
func TestTheHostsPathAndTheScanAnswerAlike(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	runes := []rune{'a', 0x7F, 0x80, 0xE9, 0x7FF, 0x800, 0x20AC, 0xD7FF, 0xE000, 0xFFFD, 0xFFFF, 0x10000, 0x1F600, 0x10FFFF}
	faults := []byte{0x80, 0xBF, 0xC0, 0xC1, 0xC2, 0xE0, 0xED, 0xEF, 0xF0, 0xF4, 0xF5, 0xF8, 0xFF}
	var valid, refused int
	for range 20000 {
		var text []byte
		// The length is drawn once, so that every length to 70 is reached and not the short ones.
		length := rng.IntN(71)
		for len(text) < length {
			text = utf8.AppendRune(text, runes[rng.IntN(len(runes))])
		}
		for range rng.IntN(3) {
			if len(text) > 0 && rng.IntN(2) == 0 {
				text[rng.IntN(len(text))] = faults[rng.IntN(len(faults))]
			} else {
				text = append(text, faults[rng.IntN(len(faults))])
			}
		}
		for from := 0; from < min(len(text), 9); from++ {
			b := text[from:]
			s := string(b)
			if utf8.Valid(b) {
				valid++
			} else {
				refused++
			}
			if got, want := units.CodePoints(b), units.ScanCodePoints(b); got != want || units.CodePointsInString(s) != want {
				t.Fatalf("CodePoints(%q) is %d, the scan %d", b, got, want)
			}
			if got, want := units.UTF16Len(b), units.ScanUTF16Len(b); got != want || units.UTF16LenInString(s) != want {
				t.Fatalf("UTF16Len(%q) is %d, the scan %d", b, got, want)
			}
			want := units.ScanCheck(b)
			if got := units.Check(b); (got == nil) != (want == nil) || got != nil && *got.(*units.SyntaxError) != *want.(*units.SyntaxError) {
				t.Fatalf("Check(%q) is %v, the scan %v", b, got, want)
			}
		}
	}
	if valid < 5000 || refused < 5000 {
		t.Errorf("the texts are %d UTF-8 and %d that are not, and each has to be many", valid, refused)
	}
}
